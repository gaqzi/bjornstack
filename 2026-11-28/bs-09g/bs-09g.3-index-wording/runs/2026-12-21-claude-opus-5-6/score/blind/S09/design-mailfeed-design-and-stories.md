# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds, so that its owner can
read newsletters and notifications in a feed reader instead of the inbox.

- **User:** one person, on one machine. The feed reader runs there too.
- **Out of scope:** changing anything in Fastmail (including marking mail
  read), more than one account, other mail providers, a built-in schedule,
  saving attachments, access from other machines.

## How to read the decisions

Each decision names who made it:

- **Owner:** the owner's brief, or answer t1 to t9 from the interview.
- **Strategy:** `<strategy>#<step id>`, or a tenet file in `guidance/tenets/`.
- **Designer:** no strategy step or answer covers it. The designer chose, and
  gives the reason. These are the ones most worth the owner's glance.

## Design

### 1. Names and parts

| Decision | Decided by |
|---|---|
| The program is `mailfeed`. A ticked folder is a `subscription`. | Owner, t9 |
| Commands: `mailfeed serve`, `mailfeed refresh`, `mailfeed prune`. | Owner, brief and t3; `serve` is the designer's name |
| Packages are named for what they own, as listed below. | domain-first-packaging#name-for-domain |
| `mailbox`, `subscription` and `feed` never import each other. The `mailfeed` package coordinates them. | domain-first-packaging#no-sibling-domain-imports |
| JMAP types stay inside `fastmail`. | domain-first-packaging#wrap-external-at-boundary |
| Rules are pure functions. Coordinators only call collaborators, received already set up. | tenets/compute-or-coordinate.md; testing__unit#collaborators-received-set-up |
| Everything is unexported until another package needs it. | intentionally-public#default-unexported |

| Package | Owns |
|---|---|
| `mailbox` | Fastmail's folder tree: nesting, order, and the output path a folder's name gives |
| `subscription` | Which folders are followed, which emails each has already seen, its last check |
| `feed` | Entries, Atom documents, the archive chain, the rule for finished weeks, and the files in the output directory |
| `journal` | The event file, its lock and its order |
| `fastmail` | Talking to JMAP and translating its replies into `mailbox` and `feed` types |
| `folderpage` | The checkbox page: its view and its forms |
| `mailfeed` | The coordinators: subscribe, refresh, prune |

`cmd/mailfeed` reads the configuration and connects the parts.

### 2. Who owns the data

| Decision | Decided by |
|---|---|
| Each kind of data has the one owner in the table above. Others go through its exported functions. | boundary-communication#single-owner, boundary-communication#remove-back-doors |
| Fastmail is only read. The setup notes ask for a read-only API token. | Owner, scope answer |
| The output directory holds only what the reader may fetch. The journal lives in a separate state directory that is never served. | Designer: the journal holds mail content and internal state |

### 3. What is stored, and what happens when a run stops halfway

| Decision | Decided by |
|---|---|
| Changes are stored as events in `journal.jsonl`. Memory state and Atom files are derived from them. | tenets/design-for-replay.md |
| One line holds all events saved together, and is synced to disk before any Atom file changes. | tenets/design-for-replay.md |
| An entry's full content is stored in its event. Deleting the email in Fastmail therefore loses nothing from the feeds. | tenets/design-for-replay.md (keep what the system needs when the source may delete it) |
| A cut-off last line is ignored on reading and removed before the next append. Any other unreadable line stops the program with its line number. | tenets/design-for-replay.md; failure-identity#message-for-the-fixer |
| A checkpoint records the last event published to files. Every command, and `serve` at startup, first publishes anything after it. | tenets/design-for-replay.md |
| Each file is written to a temporary file, then renamed. Archives are written before `feed.xml`, so a crash can show an entry twice but never lose one. | Designer: rename is atomic on Linux, and readers match entries by id |
| Every change holds an exclusive file lock from reading the journal to publishing. A second run waits up to 2 minutes, then fails saying another run is active. After taking the lock, `serve` reads any lines cron added. | Designer: t3 means two processes can write at once |
| Each folder is saved on its own. If the connection fails, the run stops, finished folders stay saved, and the unfinished folder saves nothing. | scrub-on-entry#validate-at-boundary |
| Unknown event fields are ignored, so later versions can add fields. | grow-dont-break#apply-additive-directly |

Events, each with its UTC time and mailbox id:

| Event | Holds |
|---|---|
| `subscription-started` | Ids of all emails in the folder at that moment, except unusable ones |
| `subscription-checked` | Newly seen ids, and any unusable emails with their problems |
| `subscription-paused`, `subscription-resumed` | Nothing more |
| `feed-opened` | Output path, title, initial entries |
| `entries-added` | The new entries |
| `weeks-closed` | The weeks archived, oldest first |

A first save writes `subscription-started`, `subscription-checked` and
`feed-opened` in one line. A refresh writes `subscription-checked` and, when
there is new mail, `entries-added` in one line.

### 4. Which emails go in

| Decision | Decided by |
|---|---|
| The first save takes unread mail only. | Owner, brief and t4 |
| Refresh takes everything that arrived since the last check, read or not. | Owner, t4 |
| "New" means: in the folder now, and its id was never recorded for this subscription. mailfeed lists all ids in the folder and compares. | Designer: ids need no clock comparison and still work after a long pause. JMAP ids do not change when mail moves |
| So mail moved into the folder counts as new. Mail that arrives and leaves between two checks is missed. | Designer: follows from the row above |
| On first save, all ids are listed before the unread ones. Mail arriving between the two is taken now or by the next refresh. | Designer: closes the gap between two calls |
| If the folder's JMAP `queryState` changes between pages of ids, listing starts again; after 3 tries the run fails for that reason. | Designer: a missed old id would later look like new mail |
| Usable emails are saved and unusable ones reported, on the page and in command output. | Owner, t8 |
| An unusable email is not marked as seen, so each refresh tries and reports it again until it works or leaves the folder. | Designer: nothing is dropped silently |
| An email deleted between listing and fetching is skipped and is not an error. | Designer: it is no longer in the folder |

### 5. Checking what Fastmail sends

| Decision | Decided by |
|---|---|
| Only fields that are used are requested and checked. | scrub-on-entry#classify-fields, scrub-on-entry#discard-unused-fields |
| An email is unusable when its id is empty, its received time is missing or unparseable, or a body part used is missing, truncated or marked as an encoding problem. Every problem is listed. | scrub-on-entry#define-valid-values, scrub-on-entry#validate-at-boundary |
| A missing subject, sender or body is valid (see section 6). | Designer: such mail is real and readable |
| Reports show at most 20 unusable emails per folder, with the totals found and checked. | scrub-on-entry#validate-at-boundary |
| A folder list with a missing id or name, an unknown parent, or a parent loop is rejected whole. | scrub-on-entry#validate-at-boundary (default; t8 is about emails) |

### 6. What the feeds contain

| Decision | Decided by |
|---|---|
| `initial-archive.xml` holds the first save's entries. `feed.xml` starts empty with `prev-archive` pointing to it. Both exist even with no unread mail. | Owner, brief |
| Content is the full body: HTML if there is any, otherwise plain text. Attachments are listed by name at the end. | Owner, t7 |
| In HTML content, plain-text parts are escaped inside `<pre>`. Inline images are listed as attachments. An unnamed attachment is shown as `unnamed (<type>)`. | Designer: follows from t7 |
| No subject gives the title `(no subject)`. No sender leaves out the entry's author, and the feed's own author is `mailfeed`. | Designer: Atom requires a title and an author |
| Entry id is `tag:localhost,2026:mailfeed/email/<JMAP id>`. Feed id is `tag:localhost,2026:mailfeed/mailbox/<JMAP id>`, the same in `feed.xml` and its archives. | Designer: ids must survive a port change |
| Entry `published` and `updated` are both the received time. A document's `updated` is the time of the last event that changed it. | Designer: Atom requires `updated` |
| Archives carry RFC 5005's `fh:archive` marker. Links are relative file names. No `next-archive` link is written. | Designer: relative links survive a port change; `next-archive` would mean editing closed archives, against t5 |
| New entries are appended, oldest received first within one refresh. | Owner, brief ("appends"); order within a refresh is the designer's |
| Characters XML does not allow become U+FFFD. | Designer: one bad character would make the whole feed unreadable |

### 7. Weeks and clocks

| Decision | Decided by |
|---|---|
| Prune moves every finished ISO week out of `feed.xml`, one archive per week. Closed archives are never reopened. | Owner, t5 |
| An entry's week is set by when refresh found it, not when it was received. Both times are stored. | Owner, t5; utc-computation#convert-to-utc-on-entry |
| **Weeks start on Monday 00:00 UTC.** The week only groups entries in files read by a feed reader, so no one's wall clock is the point. | utc-computation#utc-unless-one-zone-matters (owner left this to the rules, t1) |
| The week function converts its input to UTC itself. | utc-computation#compute-in-its-zone |
| Times in files are UTC. The page shows times in the machine's zone, with the zone written out. | utc-computation#local-time-only-for-people |
| The clock is read in the coordinators, and passed on as data. Refresh reads it once per folder, prune once per run. | time-in-tests#clock-in-coordination-only |
| Archives are named `archive-2026w52.xml`, with the ISO year and a two-digit week (`2027w01`). | Owner, brief; two digits is the designer's, so names sort |
| Weeks are archived oldest first. The oldest links to `feed.xml`'s current `prev-archive`, each later one to the week before it, and `feed.xml` to the newest. Weeks without entries get no archive. | Owner, brief and t5 |
| Until prune runs, `feed.xml` may also hold earlier weeks. Refresh never prunes. | Owner, brief (two separate features) |
| Prune also covers unticked and deleted folders. | Designer: unticking stops refreshing only (t6) |
| If the clock puts new mail in a week already closed for that folder, refresh fails for that folder and names both times. | Designer: protects t5 when the machine's clock is wrong |

### 8. Folders and paths

| Decision | Decided by |
|---|---|
| The output path mirrors the folder names at first save, then never changes. The page shows the current name. | Owner, brief and t6 |
| The feed's title is the folder path at first save, and also stays. | Designer: closed archives would otherwise disagree with `feed.xml` |
| Unticked: files stay and refresh skips it. Ticked again: the next refresh picks up all mail since the last check. | Owner, t6 |
| Parent folders that are not ticked become plain directories. | Owner, brief (mirrored structure) |
| In names, `/` and control characters become `_`. Names that start with `.` or match `feed.xml`, `initial-archive.xml` or `archive-*.xml` get a leading `_`. Names over 240 bytes are cut at a character boundary. | Designer: prevents escaping the output directory or colliding with feed files |
| If a subscription already has the path (ignoring case), ` (2)`, ` (3)` and so on is added. | Designer: a new folder may reuse a renamed folder's old name |
| A folder deleted in Fastmail keeps its files and is listed as "No longer in Fastmail". Refresh reports it and carries on until it is unticked. | Designer: extends t6 to deletion |

### 9. Page, server and settings

| Decision | Decided by |
|---|---|
| The page is at `/`: nested `<ol>` lists, a checkbox per folder, and Save, Refresh and Prune buttons. | Owner, brief and t3 |
| Folders are ordered by JMAP `sortOrder`, then name. | Designer: JMAP defines it as the display order |
| The output directory is served under `/feeds/`, as `application/atom+xml`, with no directory listing. | Owner, t1; path and details are the designer's |
| The server listens on `127.0.0.1:8484` by default, refuses non-loopback addresses, and has no login. | Owner, t2; the port is the designer's |
| Requests whose `Host` is not the configured address or `localhost` with its port get 403. So do POSTs with a foreign `Origin`. | Designer: without a login, a website open in the browser could otherwise read mail or press buttons |
| A successful POST redirects to `/`. The page shows each subscription's feed address, last check, entry count, newest archive and the unusable emails from its last check, including checks run by cron. | Owner, t8; the redirect is the designer's, so reloading does not repeat the action |
| Settings are in `~/.config/mailfeed/config.json`: output directory, state directory, address, token file, JMAP session URL. `--config` picks another file. | Designer: the server and cron must agree on these |
| Defaults: output `~/.local/share/mailfeed/feeds`, state `~/.local/state/mailfeed`, token file `~/.config/mailfeed/token`, session URL `https://api.fastmail.com/jmap/session`. | Designer |
| The token file must be readable by its owner only, or the program refuses to start. The token never appears in output. | Designer: it opens the whole mailbox |

### 10. Failures

| Decision | Decided by |
|---|---|
| `fastmail` reports failures in its own words. No JMAP or HTTP error type passes above it. | failure-identity#translate-at-entry |
| No failure gets its own type, since no caller treats one differently. Deleted folders are found by comparing lists, not by an error. | failure-identity#give-failure-identity |
| Messages name what failed, the values and what was expected. | failure-identity#message-for-the-fixer |
| If Fastmail fails, the page answers 502 with the message and any folders that finished. `/feeds/` keeps working. | Designer |
| Commands exit 0 when the run finished, even if it reported unusable emails or deleted folders, and 1 when it failed. Summaries go to stdout, problems to stderr. | Designer: cron can discard stdout and still pass on problems |
| Each JMAP request times out after 30 seconds. There are no retries. | Designer: running the command again is safe |

### 11. Testing

| Decision | Decided by |
|---|---|
| Playwright E2E tests verify the flow, and never contact Fastmail. | Owner, brief |
| They run the real program against a JMAP stand-in over HTTP, reached through the session URL setting. The builder chooses the tool. | testing__black-box-integration#real-inside-stub-outside; Owner, brief |
| One browser test per interaction: Save, Refresh, Prune. Each covers success and one failure as named steps. | testing__web-ui#browser-test-per-interaction, testing__web-ui#page-shown-failure-step |
| Page states and all rules are unit tests. | testing__web-ui#rest-as-unit-rows; Owner, brief |
| Each command has one success and one failure test that runs the program. | testing__black-box-integration#one-happy-one-unhappy |
| Tests of fetching check the requests and fields mailfeed uses, against RFC 8620 and 8621. No test against real Fastmail is adopted. | testing__contract#identify-what-you-use; Owner, brief |
| Sample responses are captured ones with personal data replaced, or are written from the RFCs. | Owner, brief (captured or mocked); replacing data is the designer's |
| Each test gets its own output directory, state directory, port and JMAP stand-in. | isolated-test-execution#unique-identity-per-test |
| Week rules are tested by passing times in. The prune browser test starts from a journal with entries from 2020. The program has no setting to change the time. | time-in-tests#how-tests-get-times, time-in-tests#controlled-clock-as-collaborator |
| Week tests use times east and west of UTC. The whole Go suite runs with `TZ=Asia/Tokyo` and `TZ=America/New_York`. | utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones |
| Coordinators are tested with doubles: one success, plus one test per call that can fail. | testing__unit#n-plus-one-tests |
| Go tests use exported symbols only and compare whole results. | public-api-surface-testing#tests-outside-package; whole-object-assertion#assert-complete-object |
| Each story starts with its failing black-box test. | testing__outside-in-loop#happy-path-integration-test |

### 12. How the work is cut

| Decision | Decided by |
|---|---|
| There is a slice 0: this is a new service, with a JMAP connection and browser tests that have never run. It does wiring only. | thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only |
| The rest is cut by what the owner can use apart: first save, refresh and prune, with button and command separate. Handling of unusable mail, unticking and changed folders follows as further cases. All are vertical. | thin-vertical-slice#one-slice-not-split (case 1) |
| Slice 1 is the first save. It will probably exceed 500 changed lines, and stays whole because it carries the base for the others. | thin-vertical-slice#one-slice-not-split (case 3), thin-vertical-slice#slice-one-useful-sooner |

## Stories

Build in order. The design above applies to every story. Each is done when its
criteria hold and all tests pass in both time zones.

### Story 0: mailfeed starts and reaches Fastmail (slice 0)

As the owner, I can start mailfeed and see that it reaches my account.

- `mailfeed serve` reads the settings, and `/` says "Connected to Fastmail" with
  the account name from the JMAP session.
- If the session request fails, `/` answers 502 and says why, without the token.
- A missing token, a token file others can read, or a non-loopback address stops
  startup with a message naming the setting.
- A request with a foreign `Host` gets 403.
- One Playwright test opens the page against the JMAP stand-in.
- One documented command runs all tests, including both time zones.
- `.bjornstack/conventions.md` records the test layers from section 11. A README
  covers settings and creating a read-only token.
- Not included: listing folders, the journal, any feed file.

### Story 1: tick a folder and read its unread mail (slice 1, vertical)

As the owner, I tick folders, save, and subscribe to them in my feed reader.

- `/` replaces the connection message with all folders in nested `<ol>` lists,
  with a labelled checkbox each, in the order from section 9.
- Ticking `News/Weekly` (2 unread, 1 read) and saving creates
  `News/Weekly/initial-archive.xml` with the 2 unread emails, and an empty
  `News/Weekly/feed.xml` whose `prev-archive` is `initial-archive.xml`.
  `News` gets no feed files unless it is ticked.
- `initial-archive.xml` has no `prev-archive`. Both files are served under
  `/feeds/`, and the page shows the feed's address.
- A folder with no unread mail gets both files, with no entries.
- After a reload or restart the box is still ticked. Ticked boxes are disabled
  until story 7. Saving again fetches nothing for them.
- Content, attachments, missing fields and ids follow section 6. Paths follow
  section 8, including `..`, a folder named `feed.xml`, and two folders whose
  cleaned names match.
- More emails than JMAP's `maxObjectsInGet` are fetched in several requests.
- If one of several folders fails, finished ones stay ticked, the failed one
  stays unticked with no files, and the page names it.
- Until story 3, an unusable email makes its folder's save fail, with the reason.
- If the program stops after storing the events but before writing the files, the
  next start writes them.
- A POST with a foreign `Origin` gets 403 and changes nothing.
- Browser test "Save": files served; tick survives a reload; Fastmail failure is
  shown. It replaces story 0's browser test.

### Story 2: refresh with a button (vertical)

As the owner, I press Refresh and new mail appears in my feeds.

- New mail in ticked folders is appended to `feed.xml`, even if already read.
  `initial-archive.xml` is unchanged.
- Mail that was already read when the folder was first saved never appears, even
  if it is flagged or marked unread later.
- Mail moved into the folder appears. Refreshing twice adds nothing twice.
- An email in two ticked folders appears in both feeds.
- With no new mail, the feed files are unchanged and the last check moves on.
- If Fastmail fails partway, finished folders keep their new mail, the others are
  unchanged, and the page says which. The next refresh completes the rest.
- Mail found in a week already closed for that folder is refused, as in
  section 7. This is tested with times passed in.
- Browser test "Refresh": new mail reaches the served feed; Fastmail failure is
  shown.

### Story 3: one bad email does not block a folder (vertical)

As the owner, I get all usable mail and am told about the rest.

- With 3 new emails, one without a received time, Refresh adds 2. The page shows
  the third's id, its subject if any, and every problem found.
- The first save behaves the same way and the folder becomes ticked.
- The next refresh tries the bad email again: it is added if now usable, and
  otherwise reported again.
- With 25 unusable emails out of 400, 20 are shown, with "25 unusable of 400
  checked; first 20 shown".
- Subjects containing HTML are shown as text.
- These cases are unit tests. No browser test is added.

### Story 4: refresh from cron (vertical)

As the owner, I let cron keep my feeds up to date.

- `mailfeed refresh` gives the same files as the button from the same state,
  whether or not `serve` is running.
- It prints new and unusable counts per folder. Output streams and exit codes
  follow section 10.
- A running `serve` shows the result, unusable emails included, on the next page
  load without a restart.
- A command started while another run is active waits, and no email is added
  twice. After 2 minutes it exits 1, saying another run is active.
- Program tests: one successful refresh; one with Fastmail failing, which exits 1.
- The README has an example crontab line.

### Story 5: prune with a button (vertical)

As the owner, I press Prune and finished weeks move into archives.

- Given entries found on 2026-12-22, 2026-12-29 and 2027-01-05, with
  `prev-archive` at `initial-archive.xml`, pruning at 2027-01-06T12:00Z gives:

  | File | Entries found | `prev-archive` |
  |---|---|---|
  | `archive-2026w52.xml` | 2026-12-22 | `initial-archive.xml` |
  | `archive-2026w53.xml` | 2026-12-29 | `archive-2026w52.xml` |
  | `feed.xml` | 2027-01-05 | `archive-2026w53.xml` |

- An email received in December but found on 2027-01-05 stays in `feed.xml`.
- `2027-01-04T00:30:00+02:00` is in 2026w53, and `2027-01-03T21:00:00-05:00` is
  in 2027w01.
- Pruning again in the same week changes no files. Earlier archives and
  `initial-archive.xml` stay byte for byte the same.
- Stopping between writing the archives and `feed.xml` loses no entry, and the
  next run finishes the job.
- Prune does not contact Fastmail.
- Browser test "Prune", from a journal with entries found on 2020-03-03 and
  2020-03-10: `archive-2020w10.xml` and `archive-2020w11.xml` are served and
  correctly chained, and `feed.xml` is empty. Failure step: the output directory
  cannot be written, and the page says so.

### Story 6: prune from cron (vertical)

As the owner, I let cron archive finished weeks.

- `mailfeed prune` gives the same files as the button from the same state.
- It prints the weeks archived per folder. Output, exit codes and waiting follow
  story 4.
- It works while Fastmail is unreachable.
- Program tests: one successful prune; one with an unwritable output directory,
  which exits 1.
- The README's crontab example adds a prune shortly after Monday 00:00 UTC.

### Story 7: untick and tick again (vertical)

As the owner, I can stop following a folder and return to it later.

- Ticked boxes can now be unticked. After Save, the files are still served and
  Refresh skips the folder. Prune still archives its finished weeks.
- Ticking it again fetches nothing at once and leaves `initial-archive.xml`
  alone. The next refresh adds everything that arrived since the last check,
  read or not.
- Saving a page opened before a folder existed does not change that folder:
  the form sends which folders it showed.
- The untick is added as a named step in the "Save" browser test, checking that
  the box stays unticked after a reload.

### Story 8: renamed, moved and deleted folders (vertical)

As the owner, I can reorganise Fastmail without breaking my reader.

- After `News/Weekly` is renamed or moved, the page shows its new name and place,
  still ticked. New mail still goes to `/feeds/News/Weekly/feed.xml`.
- A new folder then created as `News/Weekly` and ticked gets `News/Weekly (2)`.
- A ticked folder deleted in Fastmail is listed under "No longer in Fastmail",
  with its feed address and a checkbox. Its files are still served.
- Refresh reports the deleted folder, still refreshes the others, and exits 0.
  Once unticked, it is no longer reported.
- These cases are unit tests. No browser test is added. The path rules already
  come from story 1, so this story mainly adds deletion and proves the rest.

## Known limits

- The journal and the feeds both hold full mail content and only grow. Nothing is
  deleted in this version. Any later deletion must be recorded as a tombstone
  event, not an edit (tenets/design-for-replay.md).
- Refresh lists every email id in each ticked folder, so very large folders take
  more requests.
- HTML is passed on as sent. Remote images and trackers are left to the feed
  reader, and embedded images do not display.
