# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds, so newsletters and
mailing lists can be read in a feed reader. It has one user, its owner. It runs
on the owner's home server and writes files that a separate static web server
serves.

**Out of scope**

- Serving the feeds over HTTP.
- Changing anything in Fastmail, including read status.
- A built-in schedule.
- A password.
- Attachments, and images embedded in an email. Linked images work as usual.
- Erasing an item once it is stored.

## How to read "Decided by"

- `strategy#step` is a step in the project's guidance.
- **Brief** is the owner's first request.
- **R1 Qn** and **R2 Qn** are the owner's answers to question n in interview
  rounds 1 and 2.
- **R1 table** and **R2 table** are decisions listed as settled in that round,
  which the owner confirmed.
- **Default** marks a detail that neither the guidance nor the owner settles.
  The designer picked it. All of these are in section 8.

## Design choices

Each section depends only on the ones before it.

### 1. Purpose and names

| # | Decision | Decided by |
|---|---|---|
| 1.1 | The feeds are for a normal feed reader that polls `feed.xml` and can follow `prev-archive`. | R1 Q1 |
| 1.2 | The service and its command are called `mailfeed`. | R2 Q1 |
| 1.3 | The packages are `mailbox`, `subscription`, `feed`, `fastmail` and `journal`. | R2 Q2; `domain-first-packaging#name-for-domain` |
| 1.4 | A root package, `mailfeed`, coordinates them and holds the page and the command handling. | `domain-first-packaging#no-sibling-domain-imports` |

| Package | Owns | Does not own |
|---|---|---|
| `mailbox` | Folders and emails as Fastmail has them: the nested tree, and what makes an email readable | What the owner ticked |
| `subscription` | Which folders are ticked, each folder's fixed output path, and which emails its feed has already taken | Feed files |
| `feed` | Entries, ISO weeks, the archive chain and the Atom documents | Where entries come from |
| `fastmail` | All JMAP traffic, translated into `mailbox` types | Any decision about feeds |
| `journal` | The stored events, their order and their times | What an event means to a domain |

`mailbox`, `subscription`, `feed` and `journal` never import each other.
`fastmail` imports only `mailbox`. JMAP types never leave `fastmail`
(`domain-first-packaging#wrap-external-at-boundary`).

### 2. Who runs and who writes

| # | Decision | Decided by |
|---|---|---|
| 2.1 | `mailfeed serve` runs the page and does all the work. It is the only process that writes the journal and the feed files. | `boundary-communication#single-owner`; R2 table |
| 2.2 | Refresh and prune start from buttons on the page, or from `mailfeed refresh` and `mailfeed prune`. The commands ask the running service to do the work, and fail with a clear error if it isn't running. | R1 Q3; R2 table |
| 2.3 | Work runs one job at a time, in the order asked. A second request waits its turn. | `boundary-communication#single-owner` |
| 2.4 | The page is reachable from other devices at home, with no password. | R2 Q7 |
| 2.5 | Requests that change something are refused when a page on another website sent them. The home network is the protection, and the owner's browser is inside it. | R2 Q7, applied to requests from outside pages |
| 2.6 | The journal and the Fastmail token are kept outside the output directory. The service refuses to start if its data directory is inside the output directory, or the reverse. | R2 table; `say-it-once#enforce-rule-in-code` |

### 3. What is stored

| # | Decision | Decided by |
|---|---|---|
| 3.1 | Every accepted change is stored as an event in an append-only journal before anything acts on it. | `design-for-replay#act-only-after-stored`; R1 table |
| 3.2 | Checkbox state, taken emails and all XML files are derived from the journal. Deleting the XML files and restarting the service recreates them with the same content. | `design-for-replay#state-only-from-projectors` |
| 3.3 | The journal is one JSON Lines file, synced to disk before anything reacts. A cut-off last line is ignored. | `design-for-replay`, "Small systems too" |
| 3.4 | Events keep the full content of each email, because the owner sometimes deletes newsletters from Fastmail. An item stays in its feed after that. | R1 Q7 |
| 3.5 | There is no way to erase an item, and stored content is kept forever. This gives up the tombstones the tenet asks for and makes the journal simpler. The owner said: "I accept that there will be no way to do it and that stored content is kept forever." | R2 Q8 |

The events, each about one folder:

| Event | Holds | Stored when |
|---|---|---|
| folder ticked | Folder id; on the first tick, also its fixed output path | Save, for each newly ticked box |
| folder unticked | Folder id | Save, for each newly unticked box |
| folder opened | Ids of every email in the folder, and which of them are unread | The first fetch starts |
| email added | Email id, subject, sender, received time, HTML body, time added, and whether it goes in the initial archive or `feed.xml` | An email is taken into the feed |
| email unreadable | Email id and what is wrong with it | An email can't be used, unless the same problem is already stored |
| email gone | Email id | An email due to be fetched no longer exists |
| first fetch finished | Folder id | Every unread email found at opening is added, unreadable or gone |
| folder checked | Time of the check | A refresh of the folder finishes |
| week archived | ISO year and week, file name, and the file its `prev-archive` names | Prune, once per past week |

### 4. Folders and checkboxes

| # | Decision | Decided by |
|---|---|---|
| 4.1 | All mailboxes appear as nested `<ol>` lists with one checkbox each. | Brief |
| 4.2 | A checkbox covers only its own folder. Ticking a parent does not tick its children. | R1 table |
| 4.3 | Save applies only the boxes changed on that page. A page left open on the phone can't undo what was ticked on the laptop. | R2 Q7: several devices are used; `design-for-replay#fact-not-request-recorded` |
| 4.4 | The output directory mirrors the folder tree. A ticked folder's parents exist as directories even when they are not ticked. | Brief |
| 4.5 | A folder's output path is fixed at its first tick. Renaming or moving the folder in Fastmail doesn't change it, or the feed's title. | R2 Q4 |
| 4.6 | If a different folder later needs a path already in use, it gets the next free name, such as `News (2)`. | R2 Q4: existing feed URLs keep working. The suffix is a Default. |
| 4.7 | Characters that can't safely be used in a directory name are percent-encoded: `/`, `\`, `%`, control characters, a leading `.`, and the dot of a final `.xml`. This keeps a folder from escaping the output directory or colliding with a feed file. | `scrub-on-entry#define-valid-values` |
| 4.8 | Unticking stops refresh and prune for the folder and leaves its files in place. | R2 Q3 |
| 4.9 | After re-ticking, the next refresh adds everything that arrived in between to `feed.xml`. | R2 Q3 |
| 4.10 | A ticked folder that no longer exists in Fastmail keeps its files. The page lists it separately so it can be unticked, and refresh reports it. | `failure-identity#split-by-what-caller-acts-on`; R1 Q7: items stay |

### 5. Which emails are taken

| # | Decision | Decided by |
|---|---|---|
| 5.1 | The first tick notes every email in the folder. Unread ones go into the initial archive. Those already read stay out. | Brief; R2 table |
| 5.2 | The full list is read before the unread list, and an email in either list counts as noted. An email that arrives between the two is therefore never lost. | R1 Q4: everything that arrives counts |
| 5.3 | On refresh, an email is new when it is in the folder and was neither noted nor added before. Read status doesn't matter, and older emails moved into the folder count. | R1 Q4 |
| 5.4 | An email appears at most once per folder's feed, even if it is moved out and back. The same email in two ticked folders appears in both feeds. | R2 table |
| 5.5 | An email is usable when it has an id, a received time and a text or HTML body that arrived complete. | R2 Q5; `scrub-on-entry#define-valid-values` |
| 5.6 | An email without a subject or sender is still usable. The entry says `(no subject)` or `(unknown sender)`. | `scrub-on-entry#classify-fields`: neither decides anything. The wording is a Default. |
| 5.7 | When some emails are unusable, the good ones are added. Each bad one is reported and tried again on every refresh until it works or is gone. | R2 Q5 |
| 5.8 | An unusable email from the first fetch that later works goes into `feed.xml`. The initial archive is never reopened. | R1 Q6 |
| 5.9 | The first fetch runs in the background, and the page shows its progress. The largest folder has about 2,000 unread. | R2 Q6 |
| 5.10 | Emails are stored batch by batch. A fetch that stops continues from the last stored batch when the service starts, at the next Save, or at the next refresh. | `design-for-replay#outside-effect-once-per-event` |
| 5.11 | If Fastmail is unreachable or refuses the token, the job stops at once and reports that one failure. A problem with one folder is reported for that folder, and the others continue. | `scrub-on-entry#validate-at-boundary`; `failure-identity#split-by-what-caller-acts-on` |

### 6. Feeds, weeks and archives

| # | Decision | Decided by |
|---|---|---|
| 6.1 | When the first fetch finishes, the folder gets `initial-archive.xml` with all its unread emails, then an empty `feed.xml` whose `prev-archive` names it. With no unread emails, the initial archive has no entries. | Brief |
| 6.2 | An entry holds the subject, sender, received date and full HTML body. Plain-text emails are converted to simple HTML. | R1 Q1; R2 table |
| 6.3 | The date shown is the time Fastmail received the email. The time it was added is stored separately and only decides its week. | R1 Q6; R2 table; `utc-computation#convert-to-utc-on-entry` |
| 6.4 | An entry's week is the ISO week in which it was added, so a finished archive never changes. | R1 Q6 |
| 6.5 | Weeks are computed in UTC. No one zone's clock matters yet, because the owner has not settled on one. | `utc-computation#utc-unless-one-zone-matters`; R1 table |
| 6.6 | Prune moves every entry from before the current ISO week out of `feed.xml`. | R1 Q5 |
| 6.7 | Prune writes one archive per past week that has entries, oldest first. Each new archive's `prev-archive` is what `feed.xml` pointed to, and `feed.xml` then points to the new archive. | Brief; R1 table |
| 6.8 | Archive names use a two-digit week, as ISO 8601 does: `archive-2027w01.xml`. The year is the ISO year. | Brief; the two digits are a Default |
| 6.9 | Refresh doesn't prune. Last week's entries stay in `feed.xml` until prune runs. | R2 table |
| 6.10 | `prev-archive` links are relative file names. | R2 table |
| 6.11 | Archives carry the RFC 5005 archive marker, so a reader that follows the chain knows they are archives. | R1 Q1: the reader follows `prev-archive` |
| 6.12 | An entry's Atom id never changes, including when it moves to an archive, so the reader doesn't show it twice. | R1 Q1 |
| 6.13 | Each file is replaced in one step, and archives are written before the `feed.xml` that points to them. A reader never sees half a file or a link to a missing one. | R1 Q1: the reader polls at any time |
| 6.14 | A job reads the clock once. If the clock is behind the newest stored event, that event's time is used, so a clock set back can't add to a finished week. | `time-in-tests#clock-in-coordination-only`; R1 Q6 |

Example of prune on Tuesday 5 January 2027 (2027w01), when `feed.xml` holds
entries added in 2026w52, 2026w53 and 2027w01:

| File | `prev-archive` before | `prev-archive` after | Entries after |
|---|---|---|---|
| `initial-archive.xml` | none | none | unchanged |
| `archive-2026w52.xml` | did not exist | `initial-archive.xml` | from 2026w52 |
| `archive-2026w53.xml` | did not exist | `archive-2026w52.xml` | from 2026w53 |
| `feed.xml` | `initial-archive.xml` | `archive-2026w53.xml` | from 2027w01 |

### 7. Testing and delivery

| # | Decision | Decided by |
|---|---|---|
| 7.1 | Playwright drives the real service. Only Fastmail is replaced, at the network, with captured or mocked JMAP responses. No test contacts Fastmail. The builder chooses the mocking tool. | Brief; `testing__black-box-integration#real-inside-stub-outside` |
| 7.2 | There is one browser test per interaction: Save, Refresh and Prune. Each has named steps, including one failure the page must show. The Prune test runs the full flow from first tick to archive. | Brief; `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step` |
| 7.3 | Playwright's own test runner is used, because it has named steps. | `testing__web-ui#browser-test-per-interaction` |
| 7.4 | Rules are pure functions with unit tests: the tree, output paths, what is new, readability, weeks, the archive chain, Atom documents and page states. | Brief; `compute-or-coordinate#logic-apart-from-collaborators`; `testing#push-tests-down` |
| 7.5 | The `fastmail` package has consumer contract tests for only the JMAP calls and fields it uses. Captured responses contain no real mail. | `testing__contract#identify-what-you-use`, `#tests-against-stub` |
| 7.6 | Tests that cross into a new week start the service with a clock the test controls, passed in when it is built by a test-only program. The shipped program has no setting that changes the time. | `time-in-tests#controlled-clock-as-collaborator` |
| 7.7 | Week tests use times from zones east and west of UTC that fall on different dates. Tests that read the clock also run with the machine set to a zone on each side. | `utc-computation#test-east-and-west`, `#run-tests-in-other-zones` |
| 7.8 | An in-memory journal used in tests passes the same test suite as the real one. | `compliance-test-suites#two-implementations-one-contract` |
| 7.9 | Each test uses its own output directory, data directory, port and Fastmail stand-in. | `isolated-test-execution#unique-identity-per-test` |
| 7.10 | No feature flags. Everything is new, and no existing behaviour changes. | `flag-your-changes#decide-what-needs-flag` |
| 7.11 | There is a slice 0, because a new service is a path the codebase has never run. | `thin-vertical-slice#needs-slice-zero`; R1 table |
| 7.12 | The rest is cut into seven vertical slices along what the owner does. The whole is too large to review as one: it covers a JMAP client, a journal, a page, feeds and commands. Nothing is cut by layer. | `thin-vertical-slice#one-slice-not-split`, `#slice-one-useful-sooner` |

### 8. Defaults the designer chose

Neither the guidance nor the owner settles these. Change any of them before the
story that uses it is built.

| Detail | Default | First used in |
|---|---|---|
| Fastmail token | `MAILFEED_FASTMAIL_TOKEN`, required | Story 1 |
| Fastmail session address | `MAILFEED_FASTMAIL_URL`, default `https://api.fastmail.com/jmap/session` | Story 1 |
| Output directory | `MAILFEED_OUTPUT_DIR`, required | Story 0 |
| Data directory, for the journal | `MAILFEED_DATA_DIR`, required | Story 0 |
| Listen address | `MAILFEED_LISTEN`, default `:8080` | Story 0 |
| Service address used by the commands | `MAILFEED_URL`, default `http://localhost:8080` | Story 6 |
| Emails per stored batch | 50, or Fastmail's own limit if lower | Story 1 |
| Progress update interval | At most 2 seconds behind | Story 2 |
| Times on the page | UTC, labelled "UTC" | Story 3 |
| Path already in use | Add ` (2)`, ` (3)` and so on | Story 7 |
| Missing subject or sender | `(no subject)`, `(unknown sender)` | Story 1 |
| Week number in file names | Two digits | Story 5 |

## Stories

Build them in order. Numbers in brackets refer to the design choices above. In
every story, start with its black-box or browser test, then write the unit tests
underneath (`testing__outside-in-loop#happy-path-integration-test`).

### Story 0: The service starts (slice 0)

As the owner, I can start mailfeed on my server and see that it is running.

**Acceptance criteria**

- `mailfeed serve` starts the service, and `GET /health` answers 200.
- If a required directory setting is missing, the service exits with a non-zero
  code and a message naming that setting.
- If the data directory is inside the output directory, or the reverse, it exits
  with a non-zero code and a message naming both paths. [2.6]
- One documented command runs the Go tests, and one runs the Playwright tests.
- `.bjornstack/conventions.md` records the test layers in use: unit, black-box
  integration (including Playwright) and consumer contract tests, with no tests
  against the real Fastmail.
- The README says how to configure and start the service.

**Tests**

- Black box: start the program and call `/health`.
- Unit: a table of valid and invalid settings.

**Not included:** any contact with Fastmail, the journal, or the page.

### Story 1: Tick a folder and read its unread emails (slice 1, vertical)

As the owner, I can tick a folder, save, and subscribe to a feed that leads to
everything unread in it.

**Acceptance criteria**

*The page*

- Opening `/` lists every Fastmail mailbox in nested `<ol>` elements, one
  checkbox each, in Fastmail's sort order and then by name. [4.1]
- Saved ticks are shown after a reload and after a service restart.
- Ticking a parent leaves its children unticked. [4.2]
- Save applies only the boxes changed on that page. If page A ticks `News` and
  page B, opened earlier, ticks `Lists`, both end up ticked. [4.3]
- A save sent from a page on another website is refused, and nothing is
  stored. [2.5]
- If Fastmail can't be reached or refuses the token, the page says which.

*The first fetch*

- Save answers without waiting for the fetch. After a reload, each ticked folder
  shows one state: waiting, fetching, done, or failed with the reason. [5.9]
- When the fetch is done, the folder's output directory holds
  `initial-archive.xml` with every email that was unread at the first tick, and
  an empty `feed.xml` whose `prev-archive` is `initial-archive.xml`. [6.1]
- Emails already read at the first tick are in neither file, now or later. [5.1]
- A ticked folder `Lists/Go` is written to `Lists/Go/` even when `Lists` is not
  ticked. Unsafe characters in names are encoded. [4.4, 4.7]
- Each entry has the subject, sender, received date and full HTML body.
  Plain-text emails become HTML that keeps their line breaks and shows `<` and
  `&` as written. [6.2, 6.3]
- Both files are valid Atom, even when an email contains characters XML doesn't
  allow. Those characters are dropped.
- If the service stops during a fetch, it continues after a restart, and each
  email appears once. No feed files exist until the fetch is done. [5.10]
- An email deleted from Fastmail before it is fetched is skipped, and the fetch
  still finishes.
- Until story 4, an unusable email stops that folder's fetch. The page names the
  email and what is wrong with it.
- Unticking a folder is saved and leaves its files in place. Ticking it again
  doesn't repeat a finished first fetch. [4.8]
- Nothing in Fastmail is changed. The stand-in receives only read calls.

**Tests**

- Browser, "Save", with these named steps:
  - the nested list is shown
  - a ticked folder's files appear
  - ticks survive a reload
  - a refused token is shown on the page
- Contract: listing mailboxes, listing a folder's emails, listing its unread
  emails and fetching emails, including lists longer than one page and a folder
  that changes while it is being listed.
- Unit:
  - tree building, output paths and which boxes changed
  - what the first tick takes, including an email arriving between the two lists
  - readability and plain text to HTML
  - the initial archive and the empty feed
  - page states
- Shared suite: the real and in-memory journals, including a cut-off last line.

This story may exceed the usual review size, because it carries the path the
later stories build on (`thin-vertical-slice#one-slice-not-split`).

### Story 2: Watch the first fetch progress (vertical)

As the owner, I can see how far a large first fetch has come.

**Acceptance criteria**

- While a folder is being fetched, the page shows how many emails are done and
  the total, such as `450 of 2,000`. [5.9]
- The count changes without a reload and is at most 2 seconds behind.
- The folder changes to done or failed without a reload.
- Boxes ticked but not yet saved stay ticked while progress updates.
- After a restart, the count continues from what was stored rather than from
  zero. [5.10]

**Tests**

- Browser: new named steps in "Save": the count rises without a reload, and
  unsaved ticks survive an update.
- Unit: progress worked out from stored events, and the page rows for each state.

### Story 3: Refresh to get new emails (vertical)

As the owner, I can press Refresh and get everything new in my ticked folders.

**Acceptance criteria**

- Refresh adds each new email in every ticked folder to that folder's
  `feed.xml`. The entries already there and the `prev-archive` link stay the
  same. [5.3]
- An email read elsewhere before the refresh is added. So is an older email
  moved into the folder. [5.3]
- An email already added, or already read at the first tick, is not added again,
  even if it was moved out and back. [5.4]
- An entry stays in its feed after its email is deleted from Fastmail. [3.4]
- Unticked folders are not refreshed. After re-ticking, the next refresh adds
  what arrived in between. [4.8, 4.9]
- A folder whose first fetch is unfinished completes that first, and is then
  checked for new emails. [5.10]
- When the job finishes, the page shows for each folder how many emails were
  added, or what went wrong, and when it was last checked.
- Pressing Refresh while another job is running queues it. [2.3]
- If Fastmail becomes unreachable, the job stops, the page says so, and emails
  already stored stay in the feed. The next refresh adds the rest. [5.11]

**Tests**

- Browser, "Refresh", with these named steps: a new email reaches `feed.xml` and
  the page, and an unreachable Fastmail is shown on the page.
- Unit: a table of what counts as new, adding entries to a feed, and page rows
  for results.

### Story 4: One bad email doesn't block a folder (vertical)

As the owner, I get all the good emails, and I'm told about the bad ones.

**Acceptance criteria**

- An unusable email no longer stops a first fetch or a refresh. All usable
  emails are added. [5.7]
- The page lists each unusable email under its folder with its id, its subject
  if it has one, and everything wrong with it.
- Every refresh tries it again. If it is now usable, it is added to `feed.xml`
  and leaves the list. [5.7]
- That also applies when it came from the first fetch. `initial-archive.xml`
  doesn't change. [5.8]
- If the email no longer exists in Fastmail, it leaves the list.
- An unchanged problem is stored once, not on every refresh.

**Tests**

- Unit:
  - mixed good and bad emails, and an email with two problems
  - retries that succeed, fail again, or find the email gone
  - page rows
- No new browser test, because the story adds no interaction
  (`testing__web-ui#story-adds-interaction`).

### Story 5: Prune past weeks into archives (vertical)

As the owner, I can press Prune so that `feed.xml` holds only the current week,
with older entries still reachable through the chain.

**Acceptance criteria**

- Every entry added before the current ISO week, in UTC, moves from `feed.xml`
  to the archive for its week. [6.4, 6.5, 6.6]
- An entry added last Friday moves out when prune runs on Monday, although it is
  less than seven days old. [6.6]
- An old email added this week stays in `feed.xml`. [6.4]
- With several past weeks, the files and links match the example in section 6.
  [6.7]
- Weeks around New Year use the ISO year: 1 January 2027 belongs to
  `archive-2026w53.xml`. [6.8]
- With nothing to move, no file changes and no archive is created.
- Existing archives, including `initial-archive.xml`, are never changed.
- Entries keep their Atom id and content when they move. [6.12]
- If the service stops during a prune, a restart completes it. No entry is lost
  or duplicated, and `feed.xml` never names a missing file. [6.13]
- Unticked folders, and folders whose first fetch is unfinished, are not pruned.
  [4.8]
- Prune doesn't contact Fastmail.
- The page shows which archives were created for each folder, or what went wrong.

**Tests**

- Browser, "Prune", with a clock the test controls [7.6] and these named steps:
  - tick and save
  - refresh adds an email
  - a new week starts and prune creates the archive
  - following `prev-archive` from `feed.xml` reaches every entry exactly once
  - an output directory that can't be written is shown on the page
- Unit:
  - week of an instant, with zones east and west of UTC and at New Year
  - what moves and what stays
  - the chain for zero, one and several past weeks
  - a clock set back

### Story 6: Refresh and prune from cron (vertical)

As the owner, I can run refresh and prune from cron.

**Acceptance criteria**

- `mailfeed refresh` and `mailfeed prune` do the same as the buttons. They wait
  until the job is done and print one line per folder with its result. [2.2]
- They exit with 0 when every folder succeeded. If any folder failed, they exit
  with a non-zero code after the others are done, and the failure is on stderr.
- Unusable emails are printed on stderr but don't change the exit code, because
  the good emails were added.
- If the service isn't running, they exit with a non-zero code and a message
  naming the address they tried. Nothing is written. [2.2]
- The commands don't need the Fastmail token.
- The README has an example crontab that runs `refresh` hourly and `prune` early
  on Monday, UTC.

**Tests**

- Black box: `mailfeed refresh` against a running service adds an email, and
  `mailfeed refresh` with no service running fails.
- Unit: a table from job results to printed lines and exit code.

### Story 7: Folders that change in Fastmail (vertical)

As the owner, I can rename, move or delete folders in Fastmail without breaking
my feeds.

**Acceptance criteria**

- After a ticked folder is renamed or moved, the page shows its new name and
  place, still ticked. Its files stay at the original path and keep being
  updated there. [4.5]
- If another folder is then ticked whose path is already in use, it gets the
  next free name, such as `News (2)`. Neither folder's files are mixed or
  overwritten. [4.6]
- A ticked folder deleted from Fastmail appears in a separate list, "No longer
  in Fastmail", where it can be unticked. Its files stay. [4.10]
- Refresh reports a deleted folder as a failure for that folder and still
  refreshes the others. [5.11]
- Prune still works for a deleted folder that is ticked, because it needs
  nothing from Fastmail.
- The page shows a folder's output path when it differs from its current place.

**Tests**

- Unit:
  - output paths after a rename or a move, and when a path is taken
  - the tree with a ticked folder missing
  - refresh results with one folder missing
  - page rows
- No new browser test, because the story adds no interaction.

## Known consequence

`initial-archive.xml` holds every unread email in full, as the brief asks. For
the folder with about 2,000 unread, the file could be very large, and some
readers may be slow to follow the chain that far. `feed.xml`, the file the reader
polls, starts empty and is not affected.
