# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds, so newsletters and
mailing lists can be read in a feed reader, with older items kept as linked
archives.

- **User:** the owner alone, on their own machine.
- **Reader's path:** the feed reader fetches the files over HTTP from a static
  web server the owner already runs on the output directory.
- **Out of scope:** serving the feeds, login, attachments, changing anything in
  Fastmail (including marking email read), a built-in schedule, sending email.

## How to read the decisions

The "Decided by" column holds one of these:

- `strategy#step`: the project guidance settles it.
- **Owner**: the first request ("request") or an interview answer (t1 to t8).
- **Proposed**: neither settles it. This is the default to build, and the
  owner may change it.

"Owner, review" marks an answer given after reading the first version. One
assumption is still unverified; see [To verify](#to-verify).

## Design choices

### Parts and names

| # | Decision | Decided by |
|---|---|---|
| 1 | The program is `mailfeed`. Its domains are `mailbox`, `feed` and `subscription`. | Owner, t8 |
| 2 | `mailbox` owns Fastmail folders and their emails. It is the only package that speaks JMAP, and no JMAP type leaves it. | `domain-first-packaging#wrap-external-at-boundary` |
| 3 | `feed` owns entries, `feed.xml`, the archive chain, the week rule, HTML sanitizing and the Atom format. | `domain-first-packaging#type-where-invariants-enforced` |
| 4 | `subscription` owns which folders are checked, each folder's output directory, and which email ids have been seen. | `boundary-communication#single-owner` |
| 5 | The three domains never import each other. A coordinating package, `mailfeed`, imports them, converts between their types, and holds the event log, the page and the operations (save, refresh, prune, rebuild, remove). | `domain-first-packaging#no-sibling-domain-imports` |
| 6 | Deciding which emails are new, which weeks to archive and what a file contains are pure functions. Operations only fetch, call them, store and write. | `compute-or-coordinate`, logic-apart-from-collaborators |
| 7 | All packages sit under `internal/`; `cmd/mailfeed` only reads configuration and wires. The page's buttons and the CLI commands call the same operations. | `intentionally-public#default-unexported` |

### Stored history

| # | Decision | Decided by |
|---|---|---|
| 8 | Changes are stored as events in one append-only JSON Lines file, before any feed file is written. | Owner confirmed; `design-for-replay`, act-only-after-stored |
| 9 | Each `email added` event stores the email's content, because the owner deletes emails. Feeds can be rebuilt without Fastmail. | Owner, t5 |
| 10 | The stored content is the original body. Sanitizing happens when a feed file is written, so a fix to the sanitizer reaches old entries through a rebuild. | `design-for-replay` ("Relying on another system", case 2) |
| 11 | Everything one operation learns about one folder is stored in one write, as one line synced to disk. A cut-off last line is ignored on reading and removed before the next append. | `design-for-replay` ("Small systems too") |
| 12 | Feed files are derived state. Only the code that applies stored events writes them, and a checkpoint records the last event whose files are complete. Each operation, and `serve` at startup, first finishes files left behind by an interrupted run. | `design-for-replay`, state-only-from-projectors |
| 13 | A removal is a stored tombstone, which then takes that email's content out of the log. | `design-for-replay`, events-unedited-tombstone-removal |

Events, each with its UTC time:

| Event | Holds |
|---|---|
| `folder checked` | account id, folder id, folder name, output directory |
| `folder unchecked` | folder id |
| `folder opened` | folder id, ids of all emails in the folder at that moment, except invalid ones (choice 30) |
| `email added` | folder id, email id, thread id, subject, sender, received time, body parts with their types, and whether it goes in the initial archive or the feed |
| `week archived` | folder id, ISO year and week, entry ids, new file name, the file its `prev-archive` points to |
| `email removed` | account id, email id, reason |

A log line can be very large, since a first save may hold thousands of emails.
Reading must have no line length limit.

### Choosing folders

| # | Decision | Decided by |
|---|---|---|
| 14 | The page shows all mailboxes as nested `<ol>` elements with a checkbox each. | Owner, request |
| 15 | A checkbox stands for that folder only. Checking a parent does not check its children. | Owner, review |
| 16 | Save stores the checked state first, then opens each folder that has never been opened. If opening fails, the folder stays checked and the next refresh opens it. | `design-for-replay`, act-only-after-stored |
| 17 | Unchecking stops refresh and keeps the files. Checking again resumes: emails that arrived in between are added by the next refresh, and there is no second initial archive. | Owner, t7 |
| 18 | The output path mirrors the folder path, such as `Lists/golang-nuts/`. An unchecked parent becomes a plain directory with no feed files. | Owner, request |
| 19 | Names that are unsafe as directories are percent-escaped: `/`, `%`, control characters, a leading `.`, and the dot in a final `.xml`, so a child folder cannot collide with a feed file. | `scrub-on-entry#validate-at-boundary` |
| 20 | A folder keeps the directory from its first save, even if it is renamed or moved in Fastmail, because the feed reader is subscribed to that URL. | `grow-dont-break#deprecate-external-contracts`; Owner, review |
| 21 | If a new folder's path already belongs to another folder, checking it fails with a message naming both. | Proposed |
| 22 | A checked folder that no longer exists in Fastmail is listed separately on the page, so it can be unchecked. Its files stay. | Proposed |

### Finding emails

| # | Decision | Decided by |
|---|---|---|
| 23 | The first save puts all unread emails in `initial-archive.xml`. An empty folder still gets the file. | Owner, request |
| 24 | Refresh adds every email new in the folder since the last check, read or unread. | Owner, t3 |
| 25 | "New" means the folder lists an email id that this folder has not seen. Seen ids are those present at opening, added, or removed. This finds old emails moved into the folder, and still works after a long pause, when a server may no longer be able to report changes from an old sync state. | Owner, t3, t6 and t7 |
| 26 | On opening, list all ids first and the unread ids second. An email that arrives between the two is in the initial archive and counts as seen. | `design-for-replay` (no input lost) |
| 27 | A listing that spans pages must have the same JMAP `queryState` on every page. If it changes, start the listing again; after three tries, fail that folder. | Proposed |
| 28 | An email deleted between listing and fetching is left out, without an error. | Owner, t5 (deletions are normal) |
| 29 | Checked fields are email id, thread id, received time, and that no body part is truncated. A missing subject or sender is valid and shown as `(no subject)` or `(unknown sender)`. Other fields are discarded. | `scrub-on-entry#classify-fields` |
| 30 | An invalid email does not block its folder: the valid ones are saved. The invalid one is not counted as seen, so every refresh fetches and reports it again until it is valid, and then added to the feed, or gone from the folder. | Owner, review |
| 31 | Folders succeed or fail separately, and the others continue. Every failed folder and invalid email is reported. | `failure-identity#split-by-what-caller-acts-on` |
| 31a | A report of invalid emails gives each one's id, subject if known, and every problem with it, and names the emails that were saved. It shows at most 20 invalid emails per folder and says how many were found among how many checked. | `scrub-on-entry#validate-at-boundary` |
| 31b | `refresh` exits with 1 if any folder failed or any email was invalid, so cron can notice; the valid emails are saved all the same. | Proposed |

### Feed files

| # | Decision | Decided by |
|---|---|---|
| 32 | An entry has the subject as title, the sender as author, the received time as `published` and `updated`, the full body, and a link to the email in Fastmail. Attachments are left out. | Owner, t4 |
| 33 | HTML is sanitized: scripts, styles, forms, embedded frames and event attributes are removed. | Owner, t4 |
| 34 | Remote `http` and `https` images stay, since newsletters depend on them. `cid:` images are dropped with the attachments. | Images: Owner, review. Attachments: Owner, t4 |
| 35 | A plain text part is escaped and keeps its line breaks. JMAP's `htmlBody` lists the plain text part when there is no HTML, so choose the treatment by each part's type. | Owner, t4 |
| 36 | Characters not allowed in XML are removed from every text value. | `scrub-on-entry#construct-domain-object` |
| 37 | Entry ids are `urn:uuid:` version 5 values made from account id and email id. Feed ids are made the same way from account id and folder id, and a folder's archives share its feed id. Changing the base URL changes no id, so the reader does not show old items as new. | `grow-dont-break#deprecate-external-contracts` |
| 38 | Links between files are relative. The base URL is a setting, used for each file's absolute `self` link. | Owner, t1 |
| 39 | Archives follow RFC 5005: each has the `fh:archive` marker, a `current` link to `feed.xml` and, except the initial archive, a `prev-archive` link. | Owner, request (`prev-archive`); RFC 5005 |
| 40 | A file's `updated` is the time of the last event that changed it, so a rebuild gives the same file. Entries are listed newest first. | `design-for-replay`, state-only-from-projectors; order: Proposed |
| 41 | Each file is written beside its target, synced and renamed into place. New archives are written before `feed.xml`, so an entry may briefly appear twice but is never missing. | `design-for-replay`, rule 5; ordering: Proposed |

### Pruning and time

| # | Decision | Decided by |
|---|---|---|
| 42 | An item's age and week come from when it was added to the feed, not when the email was received. | Owner, t6 |
| 43 | A week moves to an archive once every item in it is more than 7 days old. Exactly 7 days is not enough. `feed.xml` holds one to two weeks. | Owner, t6 |
| 44 | Each week with items gets its own archive, oldest first, also after skipped prunes. Each new archive points to what `feed.xml` pointed to, then `feed.xml` points to the new archive. | Owner, request and t6 |
| 45 | Weeks are ISO weeks in **UTC**. The week only groups items into files that a feed reader fetches, so nobody needs a different answer in another zone. | `utc-computation#utc-unless-one-zone-matters`; Owner, review |
| 46 | File names use the ISO year and a two-digit week, such as `archive-2026w50.xml` and `archive-2027w01.xml`. | Owner, request; two digits: Proposed |
| 47 | All instants become UTC on entry, and feed files show UTC. The received time is JMAP's `receivedAt`, not the sender's `Date` header. | `utc-computation#convert-to-utc-on-entry`; Owner, t4 |
| 48 | Each operation reads the clock once and passes that time on. | `time-in-tests#clock-in-coordination-only` |
| 49 | An operation fails if the clock is earlier than the newest stored event. Otherwise an item could be added to a week already archived. | `say-it-once#enforce-rule-in-code` |

Example: `feed.xml` holds items added on Wed 9 Dec 2026 (week 50) and Tue
15 Dec (week 51). A prune on Mon 21 Dec moves only week 50. The 15 Dec item
stays until a prune more than 7 days after the last item of week 51.

### Running

| # | Decision | Decided by |
|---|---|---|
| 50 | Commands are `serve` (the page), `refresh` and `prune`. The page has a button for refresh and one for prune. There is no internal schedule. | Owner, t2 |
| 51 | `rebuild` writes every feed file again from the log, without contacting Fastmail. | Owner, t5 |
| 52 | `remove <entry id> --reason <text>` takes one email out of the feeds and the log. | `design-for-replay` ("Small systems too": deletions from the start); built last: Owner, review |
| 53 | The page binds to localhost with no login. A listen address that is not loopback is refused at startup. | Owner, t2; `say-it-once#enforce-rule-in-code` |
| 54 | Requests whose `Host` is not the page's own address, and form posts from another origin, are refused. Without this, any website open in the browser could post to the page. | Proposed |
| 55 | Cron and the page may run at once, so one operation at a time holds a file lock from reading the log until its files are written. Another waits up to 5 minutes, then fails and says why. The operating system releases the lock if a run crashes. | One writer: `boundary-communication#single-owner`; wait: Proposed |
| 56 | `serve` reads newly stored events before each answer, so it shows what cron has done. | `boundary-communication#single-owner` |
| 57 | Failures are not retried; the next cron run tries again. Each request to Fastmail times out after 60 seconds. | Proposed |
| 58 | Messages say what failed, the values involved and what was expected. The only failure given an identity is "unknown folder" on save, which the page answers with 400. | `failure-identity#give-failure-identity`, `failure-identity#message-for-the-fixer` |

Configuration is a JSON file, by default `~/.config/mailfeed/config.json`, or
the path given with `--config` (Proposed):

| Setting | Meaning |
|---|---|
| `token` | Fastmail API token; a read-only one is enough. The program refuses a config file that other users can read. |
| `session_url` | JMAP session address, default `https://api.fastmail.com/jmap/session`. Tests point it at their stand-in. |
| `output_dir` | Where feed files go. |
| `state_dir` | Event log, checkpoint and lock. Refused if inside `output_dir`, which is published. |
| `base_url` | Public address of `output_dir`. Run `rebuild` after changing it. |
| `listen` | Page address, default `127.0.0.1:8080`. |

If the token's account differs from the account in the log, every operation
that contacts Fastmail fails before storing anything.

### Testing

| # | Decision | Decided by |
|---|---|---|
| 59 | Playwright tests verify the full flow and never contact Fastmail. They use captured or mocked JMAP responses; the building agent picks the tool. | Owner, request |
| 60 | The stand-in answers at the network, so mailfeed's own JMAP client makes real requests. Everything else is real. | `testing__black-box-integration#real-inside-stub-outside` |
| 61 | There is one browser test per interaction (save, refresh, prune), each with named steps and one failure step. Other cases are unit tests. | `testing__web-ui#browser-test-per-interaction` |
| 62 | The browser tests for time passing start a test-only program. It uses the same wiring as `cmd/mailfeed`, but with a clock the test moves. The shipped program has no setting for the time. | `time-in-tests#controlled-clock-as-collaborator` |
| 63 | CLI tests run the shipped binary. The prune test starts from a stored log dated years back. | `time-in-tests#how-tests-get-times` |
| 64 | Unit tests cover feed construction, the archive chain, the week rule, finding new emails, directory names and event application. | Owner, request; `testing#push-tests-down` |
| 65 | Week tests use times from zones east and west of UTC. The suite also runs with the machine's zone set to each side. | `utc-computation#test-east-and-west`, `utc-computation#run-tests-in-other-zones` |
| 66 | If operation tests use an in-memory event log, it and the file log pass one shared test suite. | `compliance-test-suites#two-implementations-one-contract` |
| 67 | Contract tests cover only the JMAP calls and fields mailfeed uses, checked against RFC 8620 and RFC 8621. No test runs against real Fastmail. | `testing__contract#identify-what-you-use`; Owner, request |
| 68 | Each test has its own output directory, state directory and mail account. | `isolated-test-execution#unique-identity-per-test` |

### Delivery

| # | Decision | Decided by |
|---|---|---|
| 69 | There is a slice 0, because this is a new program. It only builds, starts and answers a health check. | Owner confirmed; `thin-vertical-slice#needs-slice-zero` |
| 70 | The rest is cut by what the owner can use apart: follow folders, refresh, prune, buttons, rebuild, remove. All are vertical. No cut was made only for size. | `thin-vertical-slice#one-slice-not-split` |
| 71 | Slice 1 may be larger than the usual review size. It carries the base for the others, and a smaller cut would leave nothing to read. | `thin-vertical-slice#one-slice-not-split`, case 3 |
| 72 | There are no feature flags: everything is new, and each command is used only when the owner runs it. | `flag-your-changes#decide-what-needs-flag` |

## To verify

**The Fastmail link format.** Build
`https://app.fastmail.com/mail/<folder name>/T<thread id>.M<email id>`. It has
**not been verified**. The owner chose to keep it for now and correct it later
if it is wrong (Owner, review). The link is made in one place, when a feed file
is written, so a correction needs only that change and a `rebuild`.

## Stories

Build them in order. Every story includes the unit tests for its own rules.

### Slice 0: the program runs

As the owner, I can start mailfeed and see that it is up.

- `mailfeed serve --config <file>` starts, and `GET /health` answers 200.
- A missing or invalid setting stops startup, and one message lists every
  problem. This covers a non-loopback `listen`, a `state_dir` inside
  `output_dir`, and a config file other users can read.
- One command runs all tests, including a Playwright test that starts the
  program and opens `/health`.
- `.bjornstack/conventions.md` records which test layers the project uses
  (choices 59 to 67).
- It does not contact Fastmail.

### Slice 1 (vertical): follow folders and read their unread email

As the owner, I check folders on a page and get feed files for them.

- The page shows every mailbox in nested `<ol>` elements matching Fastmail's
  hierarchy, siblings ordered by JMAP `sortOrder`, then name.
- After Save, a reload shows the same boxes checked, also after a restart.
- Given `Lists/golang-nuts` with 2 unread emails and 1 read, when I check only
  that folder and save, then:
  - `Lists/golang-nuts/initial-archive.xml` holds the 2 unread emails;
  - `Lists/golang-nuts/feed.xml` has no entries and its `prev-archive` is
    `initial-archive.xml`;
  - `Lists/` holds no feed files of its own.
- Entries and files follow choices 32 to 41. Unit cases cover HTML with a
  script, plain text only, no body, no subject, no sender, and a character not
  allowed in XML.
- A folder with no unread email gets an empty `initial-archive.xml`.
- Saving again without changes stores no event and changes no file.
- Unchecking and saving keeps the folder's files. Checking it again does not
  fetch or change `initial-archive.xml`.
- Unread emails beyond the server's limit for one request are all fetched.
- Directory names follow choices 19 to 21.
- If Fastmail refuses the token, the page says so and shows no folder list.
- If opening one folder fails, the page names it and the reason, its box stays
  checked, and other folders are still opened.
- If one of a folder's unread emails is invalid, such as one with a truncated
  body, the folder is still opened with the valid ones, and the page reports
  the invalid one (choices 30 and 31a).
- If the run stops after storing events but before writing files, the next
  start writes them.
- A post from another origin is refused and stores nothing.
- Browser test "save folders" has these steps: the nested list is shown, saved
  boxes survive a reload, the files exist with the right content, and a failed
  fetch is shown.

### Slice 2 (vertical): refresh from cron

As the owner, I run `mailfeed refresh` and new email appears in my reader.

- Every email new in a checked folder since the last check is added to
  `feed.xml`, read or unread, including old emails moved into the folder.
- Emails that were already read at the first save are not added.
- A second refresh with nothing new stores no event and changes no file.
- An email that leaves the folder and comes back is not added twice.
- Emails deleted in Fastmail stay in the feed files.
- An unchecked folder is not refreshed. After checking it again, the next
  refresh adds what arrived in between.
- A checked folder whose first fetch failed is opened by refresh and gets its
  initial archive.
- Given 3 new emails of which 1 is invalid, refresh adds the other 2, reports
  the invalid one and exits with 1. The next refresh reports it again and adds
  nothing twice. Once it is valid, refresh adds it to `feed.xml`, also when it
  was first found while opening the folder. Once it is gone from the folder,
  it is no longer reported.
- If a folder fails or no longer exists in Fastmail, the others are still
  refreshed, the message names it, and the command exits with 1.
- With no failed folder and no invalid email, the command exits with 0.
- The page lists checked folders missing from Fastmail and lets me uncheck
  them.
- A refresh started while another operation runs waits for it (choice 55).
- CLI tests: one refresh that adds an email, and one where a folder fails.

### Slice 3 (vertical): prune from cron

As the owner, I run `mailfeed prune` and older weeks move into archives.

- In the 21 Dec 2026 example, `archive-2026w50.xml` holds the 9 Dec item and
  points to `initial-archive.xml`. `feed.xml` keeps the 15 Dec item and points
  to `archive-2026w50.xml`.
- When weeks 50 and 51 are both due, two archives are made: `feed.xml` points
  to week 51, week 51 to week 50, and week 50 to the initial archive.
- A week moves only when all its items are more than 7 days old. Unit cases:
  the newest item is exactly 7 days old (stays), and 7 days and 1 second
  (moves).
- Weeks with no items get no archive. With nothing due, no event is stored and
  no file changes.
- An item added on 1 Jan 2027 goes in `archive-2026w53.xml`.
- Unit cases for UTC: `2026-12-14T00:30:00+02:00` is in week 50, and
  `2026-12-13T21:00:00-05:00` is in week 51.
- Unchecked folders are pruned too, since their files are still published.
  (Owner, review)
- Prune does not contact Fastmail.
- If the run stops between writing the archive and `feed.xml`, the next
  operation completes it, and no entry is lost.
- CLI tests: one prune from a stored log dated years back, and one that fails
  on an unreadable log and changes no file.

### Slice 4 (vertical): refresh and prune from the page

As the owner, I press a button instead of waiting for cron.

- The page has a Refresh and a Prune button. They give the same files as the
  commands.
- Afterwards the page shows, per folder, how many emails were added or which
  archives were made, and any failure or invalid email with its reason.
- The buttons act on saved folders, not on boxes changed but not saved.
- Browser test "refresh" has these steps: a new email reaches `feed.xml` and
  the page shows the count, and a Fastmail failure is shown.
- Browser test "prune" runs the full flow with a clock the test moves: save,
  refresh, move past the week, press Prune, then follow the chain from
  `feed.xml` to `initial-archive.xml`. It ends with a step where prune fails
  and the page shows it.

### Slice 5 (vertical): rebuild the feeds

As the owner, I can recreate all feed files without Fastmail.

- After deleting the output directory's contents, `mailfeed rebuild` with
  Fastmail unreachable gives the same files as before, with the same settings
  and program version.
- Emails since deleted in Fastmail are included.
- After changing `base_url`, a rebuild changes the `self` links and no ids.
- Files in the output directory that mailfeed did not make are left alone.
- `rebuild` stores no events.
- CLI tests: one rebuild with Fastmail unreachable, and one that fails on a
  corrupt line before the end of the log, naming the line and changing no file.

### Slice 6 (vertical): remove one email for good

As the owner, I can take an email out of the feeds and the stored history.

- `mailfeed remove <entry id> --reason <text>` removes the entry from every
  folder's feed files. The entry id is the `<id>` value in the file.
- Its content is no longer in the event log. The tombstone keeps the email id,
  the reason and the time.
- Later refreshes do not add it again, and a rebuild does not bring it back.
- The archive chain is unchanged, even if an archive becomes empty.
- An unknown entry id or a missing reason fails and stores nothing.
- If the run stops after storing the tombstone, the next operation completes
  the removal.
- CLI tests: one removal of an archived email, and one with an unknown id.
