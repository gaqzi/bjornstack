# mailfeed: design and stories

## What it is

`mailfeed` turns chosen Fastmail folders into Atom feeds, so the owner can read newsletters and other folder mail in a feed reader.

- **User:** the owner alone, on their own machine. It is not reachable from outside.
- **Form:** one Go program with a web page, a feed server, and commands for cron.

**Out of scope**

- Changing anything in Fastmail, including marking mail as read.
- Saving attachments.
- A timer inside the service.
- Accounts, logins or more than one user.
- Deleting feeds or erasing single emails from mailfeed (2.8).

## How to read the decisions

**Decided by** is one of:

- **Owner Qn** or **Owner Fn**: the owner's answer to interview question n or follow-up question n (both listed at the end), or **Owner, request**: the first prompt.
- `strategy#step`: the engineering guidance settles it.
- **Agent, from a fact**: no strategy step or answer covers it; the fact that settles it is given. The owner may correct any of these.

## Design choices

### 1. Parts and names

| # | Decision | Decided by |
|---|---|---|
| 1.1 | The program is `mailfeed`. Its domain packages are `mailbox`, `subscription` and `feed`. | Owner Q9 |
| 1.2 | `mailbox` owns Fastmail's folder tree and emails. JMAP types stay inside it; it returns its own `Folder` and `Email`. | `domain-first-packaging#wrap-external-at-boundary` |
| 1.3 | `subscription` owns which folders are ticked and which emails each folder has been checked for. | Owner Q9; `boundary-communication#single-owner` |
| 1.4 | `feed` owns entries, `feed.xml`, the archives, the links between them, and each feed's directory. | Owner Q9; `boundary-communication#single-owner` |
| 1.5 | The three never import each other. The main package imports all three, copies values between their types, and holds the save, refresh and prune coordinators, the page and the commands. | `domain-first-packaging#no-sibling-domain-imports` |
| 1.6 | Rules are pure functions: which emails are new, which weeks to archive, the chain, entry content, directory names, the page's view. Coordinators only call and pass on. | `testing__unit#classify-code-under-test`, `#excess-tests-signal-mixing` |

### 2. Stored data

| # | Decision | Decided by |
|---|---|---|
| 2.1 | Changes are stored as events in append-only JSON Lines files. The Atom files and the ticks shown on the page are derived from them. | Tenet Design for Replay |
| 2.2 | Two directories, both required flags: `--data` for the event logs, `--out` for the Atom files. Only `--out` is served. The program refuses to start if either is inside the other. | Owner Q2 (serve the output directory); Agent, from a fact: the logs hold private mail |
| 2.3 | `subscription` writes `subscriptions.jsonl`. `feed` writes `feeds/<mailbox id>.jsonl`, one per folder, so a run reads only the folders it works on. Neither package reads the other's log. | `boundary-communication#single-owner`, `#remove-back-doors` |
| 2.4 | Each package has its own small log code. Two cases are too few to share. | `earned-abstraction#keep-duplication-under-three` |
| 2.5 | Entry content is stored in the event, already sanitized. The owner may delete a mail in Fastmail, so Fastmail cannot be relied on to supply it again. | Tenet Design for Replay ("Relying on another system", case 2) |
| 2.6 | Event shapes only gain optional fields, so old logs stay readable. | `grow-dont-break#classify-additive-or-subtractive` |
| 2.7 | Files and directories are readable by the owner only (0600, 0700). | Owner Q1 (just me) |
| 2.8 | There is no way to erase an email from mailfeed. Mail deleted in Fastmail may stay in the logs and archives, and written archives stay as they are. This gives up the removal of stored data that the Design for Replay tenet asks for. | Owner F2 |

**Events**

| Log | Event | Holds |
|---|---|---|
| `subscriptions.jsonl` | folder ticked, folder unticked | mailbox id |
| | folder checked | mailbox id, whether it is the first check, ids to add, other ids present |
| `feeds/<id>.jsonl` | feed opened | directory, title (the folder's path of names) |
| | entries added | whether they are initial, the entries |
| | emails gone | ids that Fastmail no longer had when they were fetched |
| | emails skipped | ids of malformed emails, each with everything wrong with it |
| | initial archive completed | nothing more |
| | weeks archived | the ISO weeks |

Every line carries an increasing id and a UTC time, and holds all events stored in that write. It is synced to disk before anything acts on it. A cut-off last line is ignored on reading, and removed before the next append.

### 3. Fastmail

| # | Decision | Decided by |
|---|---|---|
| 3.1 | Only JMAP `get` and `query` methods are called, never `set`. The README tells the owner to create a read-only API token. | Owner Q4 |
| 3.2 | The token comes from the environment variable `MAILFEED_FASTMAIL_TOKEN`. It is never logged or shown. | Agent, from a fact: command-line flags are visible in process lists |
| 3.3 | `--jmap-session-url` sets the session address and defaults to `https://api.fastmail.com/jmap/session`. Tests point it at the stand-in. | `testing__black-box-integration#real-inside-stub-outside` |
| 3.4 | An email is new when its id is in the folder now and was not in any earlier check, whether read or unread. Mail moved into the folder counts as arriving. Mail moved out and back is not added twice. | Owner Q4 |
| 3.5 | Each check lists all ids in the folder and removes the ones already seen. JMAP's change lists are not used: they expire, and they report flag changes that are not arrivals. | Agent, from a fact: RFC 8620 lets a server answer `cannotCalculateChanges` |
| 3.6 | The first check lists **all** ids first, then **unread** ids. Mail arriving between the two lands in the initial archive; mail arriving after both is found by the next refresh. The other order could lose mail. | Owner, request (all unread); Agent, from the order of the calls |
| 3.7 | Id lists are read page by page. If `queryState` changes between pages, the list restarts, at most 3 times, and then the folder fails. | Agent, from a fact: a deletion shifts later pages, so ids could be missed |
| 3.8 | `mailbox` checks the fields it uses: ids match JMAP's id format, names are not empty, parents exist, received times parse. Other fields are not modelled. | `scrub-on-entry#classify-fields`, `#validate-at-boundary`, `#discard-unused-fields` |
| 3.9 | A malformed email is skipped and the valid ones are saved. The skip is stored as an event and logged with the email's id and everything wrong with it. The folder shows a warning, such as "1 email skipped", with those details. An id in an invalid format is skipped the same way, without being fetched. | Owner F1 |
| 3.10 | A skipped email is not tried again, and its warning stays on the folder's row. It counts as handled, so it does not hold back the initial archive or make the run fail. | Agent, from Owner F1 (one bad email shouldn't block the rest) |
| 3.11 | A malformed folder in the folder list rejects the whole list, reporting at most 20 bad folders, since a tree with missing parents cannot be shown correctly. | `scrub-on-entry#validate-at-boundary` default; F1 covers emails only |

### 4. Folders and directories

| # | Decision | Decided by |
|---|---|---|
| 4.1 | Each checkbox stands for that folder alone. Ticking a parent does not tick its children. | Agent, from a fact: a JMAP mailbox does not contain its children's mail |
| 4.2 | A ticked folder's directory mirrors its path in Fastmail. Unticked ancestors become plain directories with no feed files. | Owner, request |
| 4.3 | In directory names, `/`, `\`, `%`, control characters and a leading `.` are percent-encoded. A name equal to `feed.xml` or `initial-archive.xml`, or matching `archive-*.xml`, gets its first character encoded, so it cannot clash with a feed file. Links escape the name again: `%2F` on disk is `%252F` in a URL. | Agent, from a fact: folder names may hold any of these |
| 4.4 | The directory is fixed at the first tick, so renaming or moving a folder in Fastmail does not break the address in the feed reader. The page shows the current name. If another feed already has the directory, the new one gets ` (2)`, then ` (3)`. | `grow-dont-break#classify-additive-or-subtractive` (the address is a contract) |
| 4.5 | Unticking stops refresh and prune for the folder and keeps its files as they are. After re-ticking, the next refresh continues from the last check. | Owner Q6 |
| 4.6 | A ticked folder that is gone from Fastmail is listed under "No longer in Fastmail", where it can be unticked. Refresh reports it but does not count it as a failure. Its files stay. | Agent, from Owner Q6 (keep the files) |

### 5. Feeds

| # | Decision | Decided by |
|---|---|---|
| 5.1 | An entry holds the HTML body, sanitized. With no HTML, it holds the plain text, escaped, with line breaks kept. | Owner Q5 |
| 5.2 | A maintained sanitizer library with an allowlist is used. Scripts, styles, forms, frames and event handlers go. Links keep `http`, `https` and `mailto`. Remote `http`/`https` images stay, so opening an entry may tell the sender. Images embedded in the mail (`cid:`) become their alt text. | Owner Q5 (sanitized; attachments not saved) |
| 5.3 | Attachment names are listed after the body. One without a name shows as "unnamed" and its type. | Owner Q5 |
| 5.4 | `published` is when Fastmail received the email (`receivedAt`, not the sender's `Date` header). `updated` is when mailfeed added it. | Owner Q8; `utc-computation#convert-to-utc-on-entry` |
| 5.5 | All times in files are UTC, written with `Z`. No sender offset is kept. | `utc-computation#local-time-only-for-people`, `#keep-offset-people-read` |
| 5.6 | The title is the subject, or "(no subject)". The author is the sender's name and address, or "(unknown sender)", because Atom requires an author. | Agent, from a fact: RFC 4287 |
| 5.7 | Entry ids are `tag:mailfeed.local,2026:email/<email id>`. `feed.xml` and all its archives share the id `tag:mailfeed.local,2026:folder/<mailbox id>`. | Agent, from a fact: RFC 5005 treats them as one feed |
| 5.8 | Archives carry `<fh:archive/>` and a `current` link to `feed.xml`. There is no `next-archive`, since adding it later would change a written archive. | Owner Q8 (a written archive never changes); RFC 5005 |
| 5.9 | Links between the files are relative, such as `href="initial-archive.xml"`, so changing the port breaks no archive. | Owner Q8 |
| 5.10 | Entries are in the order they were added; within one refresh, oldest received first. | Owner, request (append) |
| 5.12 | The owner subscribes to `feed.xml` alone, since their reader follows `prev-archive` links. The README has a short note for readers that don't. | Owner F3 |
| 5.11 | The feed's own `updated` is the latest `updated` of its entries, or, with no entries, the time of the event that last changed the file. Never the time of writing, so a rebuild gives the same files. | Tenet Design for Replay |

### 6. Weeks and prune

| # | Decision | Decided by |
|---|---|---|
| 6.1 | Prune moves every entry whose ISO week is before the current ISO week, one archive per week. This replaces "older than 1 week" in the request. | Owner Q7 |
| 6.2 | An entry's week is the week it was added to the feed. | Owner Q8 |
| 6.3 | Weeks are computed in UTC. The function converts its inputs to UTC itself. | Owner (UTC rule accepted); `utc-computation#utc-unless-one-zone-matters`, `#compute-in-its-zone` |
| 6.4 | Files are named `archive-<ISO year>w<two-digit week>.xml`, such as `archive-2026w09.xml`. The ISO year can differ from the calendar year: 1 January 2027 is in `2026w53`. | Owner, request; Agent, from a fact: ISO 8601 writes weeks with two digits |
| 6.5 | Several past weeks are archived oldest first. The oldest links to what `feed.xml` linked to before; each later one links to the one before it; `feed.xml` links to the newest. Weeks with no entries get no file. | Owner, request |
| 6.6 | Until prune runs, `feed.xml` may still hold past weeks. Refresh does not prune. | Owner Q3 (separate buttons and commands) |
| 6.7 | Refresh refuses to add entries to a week that is already archived, naming both weeks. This happens only if the machine's clock was set back. | Owner Q8 |
| 6.8 | The clock is read once per run, after the lock is taken, and passed to every rule that needs it. | `time-in-tests#clock-in-coordination-only` |

### 7. Runs that overlap or stop halfway

| # | Decision | Decided by |
|---|---|---|
| 7.1 | Save, refresh and prune each hold one operating-system file lock on the data directory, whether started by page or command. The system releases it if the program dies. | `boundary-communication#find-shared-data`; Owner Q3 (page and cron) |
| 7.2 | A run waits up to 60 seconds for the lock, then fails with "another run is in progress": status 409 on the page, exit code 1 for a command. | `failure-identity#give-failure-identity` |
| 7.3 | The order is: store "folder checked" with the ids to add; fetch those emails in batches; store each batch as entries; write the files. | Tenet Design for Replay (store before acting) |
| 7.4 | Every save and refresh first finishes what an earlier run left: ids recorded as to add that `feed` has neither added nor recorded as gone or skipped. No valid email still in Fastmail is lost or added twice. | Tenet Design for Replay (each reaction skips recorded work) |
| 7.5 | A folder's `initial-archive.xml` and `feed.xml` appear only once every email of the first check is added, gone or skipped, so the initial archive is never partial. | Owner, request (all unread) |
| 7.6 | Files are written to a temporary file in the same directory, synced, then renamed. Archives are written before `feed.xml`, so an entry may briefly be in both but never in neither. | Agent, from a fact: a rename replaces a file in one step |
| 7.7 | `feed` keeps, per folder, the id of the last event written out as files. Each run first writes out any later events. If that record is missing, all of the folder's files are written again from the log. | Tenet Design for Replay |
| 7.8 | A ticked folder's failure does not stop the others. Each folder reports its own result. | `failure-identity#split-by-what-caller-acts-on` |
| 7.9 | Messages name the folder, what failed and what was expected. | `failure-identity#message-for-the-fixer` |

### 8. Page and server

| # | Decision | Decided by |
|---|---|---|
| 8.1 | `/` is the page: folders as nested `<ol>` lists with checkboxes, and Save, Refresh and Prune buttons. `/feeds/` serves the output directory, without directory listings. `/health` answers `ok`. | Owner, request, Q2, Q3; `thin-vertical-slice#slice-zero-wires-only` |
| 8.2 | The page is plain HTML forms rendered by the server. A button waits for its run and answers with the page and the results. Reposting is safe (7.4). | Agent, from a fact: nothing asked for needs browser code |
| 8.3 | It listens on `127.0.0.1:8080`. `--listen` changes the port, and accepts loopback addresses only. | Owner Q1 |
| 8.4 | Requests whose `Host` is not `localhost` or a loopback address are refused, and so are POSTs from another site. | Owner Q1; Agent, from a fact: any website open in the owner's browser can send requests to local ports |
| 8.5 | Save can only untick folders that were on the submitted page, so a stale page cannot untick a folder it never showed. | Agent, from a fact: browsers do not send unticked boxes |
| 8.6 | Siblings are ordered by Fastmail's sort order, then by name. | Agent, from a fact: this is the order JMAP defines |

### 9. Tests

| # | Decision | Decided by |
|---|---|---|
| 9.1 | Playwright tests run the real program against a stand-in JMAP server. They never contact Fastmail. The builder chooses the tool. (The guidance calls these black box tests.) | Owner, request; `testing__black-box-integration#real-inside-stub-outside` |
| 9.2 | The stand-in fails the test on any `set` method and on any request the test did not expect. Tests use a dummy token. | Owner Q4; Owner, request |
| 9.3 | Its responses follow RFC 8620 and 8621, or are captured from Fastmail with all names, addresses, ids and text replaced. Only the methods and fields mailfeed uses are covered. | `testing__contract#identify-what-you-use`, `#tests-against-stub` |
| 9.4 | One browser test for each interaction (save, refresh, prune), with named steps, one of which is a failure. Page states and rules are unit test cases. | `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step`, `#rest-as-unit-rows` |
| 9.5 | Each command gets one happy and one unhappy black box test. | `testing__black-box-integration#one-happy-one-unhappy` |
| 9.6 | Each test has its own data directory, output directory, port and stand-in, and tests run in parallel. | `isolated-test-execution#unique-identity-per-test`, `#validate-parallel-safety` |
| 9.7 | Week rules are unit tested with "now" passed in, using times east and west of UTC. | `time-in-tests#how-tests-get-times`; `utc-computation#test-east-and-west` |
| 9.8 | The prune browser and command tests start from event logs with entries added in 2020, and the program uses the real clock. No setting overrides the time. | `time-in-tests#how-tests-get-times`, `#fixed-times-far-from-boundaries` |
| 9.9 | The full suite runs twice, with `TZ=Asia/Tokyo` and `TZ=America/New_York`. | `utc-computation#run-tests-in-other-zones` |
| 9.10 | No automated test uses the real Fastmail. Story 0 records the chosen layers (unit, black box, JMAP contract) in `.bjornstack/conventions.md`. | Owner, request; `testing#layer-by-what-you-verify` |

### 10. The cut

| # | Decision | Decided by |
|---|---|---|
| 10.1 | There is a slice 0, because this program has never been built or run. | `thin-vertical-slice#needs-slice-zero`; accepted by the owner |
| 10.2 | The business work is cut by what the owner does: choose folders, get the first feeds, refresh, prune, run from cron. All are vertical. | `thin-vertical-slice#one-slice-not-split`, case 1 |
| 10.3 | Choosing folders and getting their first feeds are separate, because together they would be well over 500 lines. Story 1 ends with the choice saved and the page saying the first fetch is still to come. | `thin-vertical-slice#one-slice-not-split`, case 2; `#slice-one-useful-sooner` |
| 10.4 | Story 2 stays whole at an estimated 500 lines. Leaving the HTML body for later would fill initial archives, which are never rewritten, with poorer entries. | `thin-vertical-slice#one-slice-not-split`, case 4 |
| 10.5 | No feature flags: each story adds something new and changes nothing already in use. | `flag-your-changes#decide-what-needs-flag` |

## Stories

Build them in order. Start each with its failing black box test (`testing__outside-in-loop#happy-path-integration-test`). All tests from earlier stories keep passing.

### Story 0: The program runs (slice 0)

As the owner, I can build and start `mailfeed` and see that it is up.

- [ ] `mailfeed serve --data <dir> --out <dir>` starts, creates missing directories, and logs its address.
- [ ] `GET /health` answers 200 with `ok`.
- [ ] A missing `--data` or `--out`, one directory inside the other, or a non-loopback `--listen` address makes it exit with code 1 and a message naming the flag and value.
- [ ] A request with `Host: example.com` is refused with 403.
- [ ] One documented command runs the unit tests and Playwright, under both time zones of 9.9. One Playwright test starts the program and opens `/health`.
- [ ] `.bjornstack/conventions.md` records the test layers. The README says how to build, start and test.
- [ ] Nothing contacts Fastmail yet.

### Story 1: Choose folders (slice 1, vertical)

As the owner, I see my Fastmail folders and tick the ones I want, and my choice is kept.

- [ ] `/` lists every folder in nested `<ol>` elements, ordered as in 8.6, each with a labelled checkbox.
- [ ] Save stores the ticks. They are still there after a reload and after a restart.
- [ ] Ticking a parent leaves its children unticked.
- [ ] A ticked folder shows "First fetch not done yet".
- [ ] A ticked folder missing from Fastmail appears under "No longer in Fastmail" and can be unticked.
- [ ] Saving from a page that did not show a ticked folder leaves that folder ticked.
- [ ] Saving with no changes stores no event.
- [ ] With no token set, `serve` exits with code 1 and names `MAILFEED_FASTMAIL_TOKEN`.
- [ ] If Fastmail refuses the token or cannot be reached, the page says which, and never shows the token.
- [ ] A POST from another site is refused with 403.
- [ ] The lock of 7.1 and 7.2 is in place for Save.

**Tests**

- Browser, save: "ticks survive a reload", "ticks survive a restart", "page says the choice was not saved" (the log cannot be written).
- Unit: building the tree, ordering, each page state, ticks compared with stored state, reading a log with a cut-off last line, checking JMAP fields.

### Story 2: First feeds for a ticked folder (slice 2, vertical)

As the owner, when I tick a folder and save, I get a feed address and an archive of all its unread mail.

- [ ] Saving runs the first check (3.6) for every ticked folder that has not finished one, including folders ticked in story 1.
- [ ] For `Newsletters/Go Weekly`, the files are `<out>/Newsletters/Go Weekly/initial-archive.xml` and `feed.xml`. If `Newsletters` is not ticked, it has no feed files of its own.
- [ ] `initial-archive.xml` holds every valid unread email, with entries as in 5.1 to 5.7. With no unread mail, it is a valid feed with no entries.
- [ ] `feed.xml` has no entries and has `<link rel="prev-archive" href="initial-archive.xml"/>`.
- [ ] Both are served under `/feeds/` as `application/atom+xml` with `X-Content-Type-Options: nosniff`, and the folder's row links to its `feed.xml`.
- [ ] Nothing under `--data` can be fetched over HTTP.
- [ ] If fetching fails, the tick is kept, the row gives the reason, neither file appears, and other folders still finish. The next save completes it.
- [ ] If the program is killed between two batches, the next save completes the archive with every email exactly once.
- [ ] An email deleted in Fastmail before its content is fetched is left out without a warning, and the rest finish.
- [ ] With one malformed email among valid ones, the valid ones are in the archive, the log names the bad one and what is wrong with it, and the row shows "1 email skipped" with the same details. The warning is still there after a reload.
- [ ] The README says to subscribe to `feed.xml`, with a short note for readers that don't follow `prev-archive` links: also subscribe to `initial-archive.xml`, and let the reader poll between a refresh and the next prune.
- [ ] Unticking a folder leaves its files unchanged and still served.
- [ ] Renaming the folder in Fastmail leaves its feed address unchanged.
- [ ] Deleting the output directory and the record of 7.7 makes the next save write identical files.

**Tests**

- Browser, save (extends story 1's test): "row links to the new feed", with both files then fetched and checked; "first fetch failure keeps the tick and shows the reason". The latter replaces the unwritable-log step, which becomes a coordinator unit test.
- Unit, entries: HTML, plain text, no subject, no sender, named and unnamed attachments, script and event handler removed, `cid:` image, characters not allowed in XML.
- Unit, malformed emails: a batch with one bad email gives the valid ones and the skipped one with every problem in it; an invalid id; the row's warning.
- Unit, directories: each encoding rule in 4.3, and a taken directory.
- Unit, feed: empty and filled initial archive, `feed.xml`'s link, which recorded ids are still to fetch.

### Story 3: Refresh from the page (slice 3, vertical)

As the owner, I press Refresh, and mail that arrived since the last check appears in my feeds.

- [ ] Refresh checks every ticked folder and adds new emails (3.4), read or unread, to the end of `feed.xml`.
- [ ] Mail that was already in the folder and read at the first check is never added, even if it is later marked unread or flagged.
- [ ] Refreshing again with no new mail changes no feed file.
- [ ] `initial-archive.xml` never changes.
- [ ] The page shows a result per folder, such as "Newsletters/Go Weekly: 3 new", and the time of its last check.
- [ ] One folder's failure shows on its row, and the others are still refreshed.
- [ ] A malformed new email is skipped with a warning on its folder, as in story 2, and the folder's other new mail is added. The next refresh does not try it again.
- [ ] Refresh first completes unfinished first fetches and unfinished refreshes.
- [ ] A folder that is unticked, gets mail, and is re-ticked receives that mail at the next refresh, with its earlier entries kept.
- [ ] A refresh that would add to an already archived week fails for that folder, naming both weeks.

**Tests**

- Browser, refresh: "new mail is counted and in the feed", "a failed folder shows its reason while another is refreshed".
- Unit: new ids from listed and seen ids, order within one refresh, the archived-week refusal, each page result.

### Story 4: Prune from the page (slice 4, vertical)

As the owner, I press Prune, and past weeks move out of `feed.xml` into their own archives.

- [ ] Every entry from before the current ISO week (UTC) moves to its week's `archive-<year>w<week>.xml`. Entries from the current week stay.
- [ ] Starting from `feed.xml` → `initial-archive.xml`, with entries from 2020w10 and 2020w12, the chain becomes `feed.xml` → `archive-2020w12.xml` → `archive-2020w10.xml` → `initial-archive.xml`. There is no file for w11.
- [ ] A later prune links its first new archive to the archive `feed.xml` linked to before.
- [ ] Archives already written stay byte for byte the same.
- [ ] With nothing to move, no event is stored and no file changes.
- [ ] Unticked folders are left alone.
- [ ] If the program is killed after the event is stored and before the files are written, the next run completes them.
- [ ] Prune does its work without contacting Fastmail. If the folder list cannot be loaded afterwards, the page still shows prune's results.
- [ ] The page shows a result per folder, such as "Newsletters/Go Weekly: 5 moved to 2 archives".

**Tests**

- Browser, prune, starting from logs dated 2020: "past weeks are in linked archives", "a folder whose files cannot be written shows its reason".
- Unit, weeks and chain: one week, several weeks, a week without entries, nothing to move, a second prune, and these cases for entries added on 1 January 2027 (`2026w53`):

| Now | In UTC | Result |
|---|---|---|
| `2027-01-04T00:30:00+02:00` | Sunday, 2026w53 | They stay |
| `2027-01-03T21:00:00-05:00` | Monday, 2027w01 | They move to `archive-2026w53.xml` |

### Story 5: Refresh and prune from cron (slice 5, vertical)

As the owner, I can put refresh and prune in cron, whether or not the server is running.

- [ ] `mailfeed refresh` and `mailfeed prune`, with the same `--data` and `--out`, do exactly what the buttons do.
- [ ] Both work while `serve` is running, and the page and feeds then show the new state without a restart.
- [ ] Each prints one result line per folder. Failures and warnings about emails skipped in this run go to standard error.
- [ ] The exit code is 0 when every folder succeeded and 1 when any failed. A skipped email or a folder gone from Fastmail is reported but does not make it 1.
- [ ] `prune` needs no token.
- [ ] If another run holds the lock for more than 60 seconds, the command exits with 1 and says another run is in progress.
- [ ] The README has a cron example that sets the token and runs `mailfeed refresh` and then `mailfeed prune`.

**Tests**

- Black box, `refresh`: new mail reaches `feed.xml` as served by a running server; one failing folder gives exit code 1 while the other is refreshed.
- Black box, `prune`: past weeks are archived without a token; files that cannot be written give exit code 1.
- Unit: result lines, exit code from results, the lock timeout with a short limit passed in.

## The owner's answers

No questions are open.

| Q | Answer |
|---|---|
| 1 | Only the owner, reading newsletters and other folder mail in a feed reader. Runs on their own machine, not reachable from outside. |
| 2 | The service serves the output directory over HTTP. |
| 3 | Buttons on the page, plus commands for cron. No timer inside the service. |
| 4 | Everything that arrived since the last check, read or not. Never change anything in Fastmail. |
| 5 | Full HTML body, sanitized, falling back to plain text. Attachments listed by name, not saved. |
| 6 | On untick: stop refreshing, keep the files, continue from the last check on re-tick. |
| 7 | Whole ISO weeks, one archive per week. |
| 8 | The week is set by the date refresh added the email, so a written archive never changes. The received date still shows on the entry. |
| 9 | Packages `mailbox`, `subscription`, `feed`. Program `mailfeed`. |
| Calls made in the interview | All accepted. The owner's time zone is undecided, so weeks stay in UTC. |
| F1 | Save the valid emails, skip the malformed one, log it and show a warning on the folder. One bad email shouldn't block the rest. |
| F2 | No way to erase an email is fine. Written archives stay as they are, and mail deleted in Fastmail can remain in mailfeed's files. |
| F3 | The reader follows `prev-archive` links, so subscribing to `feed.xml` alone is enough. Keep a short README note for readers that don't. |
