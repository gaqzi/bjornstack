# mailfeed: design and stories

mailfeed is a Go service that turns chosen Fastmail folders into Atom feeds. Its one user, the owner, reads the feeds in their own feed reader over HTTP. The service runs on the owner's machine, serves the files itself, and keeps mail in the feeds after it is deleted from Fastmail.

**Out of scope:** attachments and inline images, more than one Fastmail account, deleting a folder's files when it is unticked, a built-in timer, login, and any change to Fastmail (nothing is marked read, moved or deleted).

## How to read the decisions

Each decision names who made it:

- **Owner**: the owner's prompt, or their answer to a numbered question (Q1 to Q9).
- **`strategy#step`**: a step of the project's engineering guidance. `design-for-replay` and `compute-or-coordinate` are tenets, cited by name.
- **Default**: neither settled it, so the author picked the simplest option. The owner can overrule it.

## Design decisions

### 1. Packages and names

| Decision | Decided by |
|---|---|
| The service, the Go module and the command are named `mailfeed`. | Owner, Q9 |
| `mailbox` owns folders and mail as Fastmail holds them. All JMAP types and calls stay inside it. | `domain-first-packaging#name-for-domain`, `#wrap-external-at-boundary` |
| `subscription` owns which folders are ticked, each one's feed directory, and how far each has been checked. | Owner, Q9 |
| `feed` owns entries, the weekly archives, the chain between them, and the XML files. | `domain-first-packaging#name-for-domain` |
| `journal` owns the append-only log. It stores records without knowing what they mean; `subscription` and `feed` each define their own event types. | `domain-first-packaging#name-for-domain`, `#type-where-invariants-enforced` |
| The root package `mailfeed` holds the page and the save, refresh and prune operations. It is the only package that imports the others, apart from `cmd/mailfeed`, which starts the program. | `domain-first-packaging#no-sibling-domain-imports` |
| Rules are pure functions. The operations only fetch, call the rules, store and publish. | `compute-or-coordinate` |
| Names are exported only when another package uses them. | `intentionally-public#promote-on-concrete-need` |

### 2. Stored data and its owners

| Decision | Decided by |
|---|---|
| The journal is the source of truth. An operation stores its events, and only then are the XML files changed. | `design-for-replay` |
| The journal is one JSON Lines file. A line holds all events stored together, is synced to disk before anything acts on it, and is never edited. A cut-off last line is ignored on reading and removed before the next write. | `design-for-replay` |
| Events hold a full copy of each mail's sender, subject, received date and HTML body, because the owner deletes mail from Fastmail. | Owner, Q4 |
| Ticked folders, entries and archives are held in memory, rebuilt from the journal at startup. | `design-for-replay` |
| The XML files are built from that state. A checkpoint file records the last event published; at startup, folders with later events are published again. | `design-for-replay` |
| Only `feed` writes in the output directory. The HTTP server only reads it. | `boundary-communication#single-owner` |
| The running service is the only process that writes the journal, and it holds a file lock. A second instance refuses to start. | `boundary-communication#single-owner` |
| Save, refresh and prune run one at a time within the service. | `boundary-communication#single-owner` |
| The journal and output files are readable only by the owner's user account. | Owner, Q7 ("only me") |

Events:

| Event | Owner | Holds |
|---|---|---|
| `folder ticked` | `subscription` | folder id, name, feed directory |
| `folder unticked` | `subscription` | folder id |
| `folder checked` | `subscription` | folder id, JMAP email state, time, number added, rejected mails with their reasons |
| `mail added` | `feed` | folder id, email id, sender, subject, received date, HTML body, time added, whether it belongs to the initial archive |
| `week archived` | `feed` | folder id, ISO year and week |

### 3. Reading Fastmail

| Decision | Decided by |
|---|---|
| The first save of a folder takes its unread mail. Refresh takes all mail that has arrived since the last check, read or unread. | Owner, prompt and Q3 |
| New mail is found with JMAP `Email/changes`, from the state stored at the folder's last check. Only ids under `created` that are now in the folder count. A move appears under `updated`, so older mail moved in is not added. | Owner, Q3 |
| If Fastmail can no longer list changes from that state (`cannotCalculateChanges`), `mailbox` queries the folder for mail received since the last check time instead. Callers do not see the difference. | `testing__unit#wrap-retry-and-fallback` |
| The state is read before the mail is listed, so mail arriving in between is not missed. A mail already stored for a folder is never added to it again. | `design-for-replay` |
| Mail that is in several ticked folders appears in each one's feed. | Default |
| Mail is checked on entry: it needs an id, a received date that parses, and a value for each body part listed. All problems with a mail are reported together. | `scrub-on-entry#define-valid-values`, `#validate-at-boundary` |
| A bad mail is left out, the rest are saved, and the bad one is reported on the page. It is not fetched again. | Owner, Q8; no second fetch is a default |
| The page shows the newest 20 bad mails per folder and the total. | `scrub-on-entry#validate-at-boundary` |
| A missing subject becomes "(no subject)" and a missing sender "(unknown sender)". Both are legal mail. A plain-text body is escaped and wrapped in `<pre>`. | Default |
| If the folder list itself is invalid, such as a parent that does not exist, the whole list is refused and the page says why. | `scrub-on-entry#validate-at-boundary` |
| Folders succeed or fail one by one. A folder that fails stores nothing and is reported; the others go ahead. | `failure-identity#split-by-what-caller-acts-on` |
| JMAP errors become `mailbox`'s own messages, naming the folder and what failed. | `failure-identity#translate-at-entry`, `#message-for-the-fixer` |

One effect of the refresh rule: if a mail arrives in the inbox, a refresh runs, and you then file the mail into a ticked folder, it is not added. If you file it before the refresh, it is.

### 4. Feeds and files

| Decision | Decided by |
|---|---|
| Directories mirror the Fastmail tree. An unticked parent of a ticked folder gets a directory but no feed. Ticking a parent does not tick its children. | Owner, prompt; independent ticks are a default |
| A folder's directory is fixed at its first save. Renaming or moving the folder in Fastmail changes neither its address nor its feed title. | Owner, Q1; the title is a default |
| In directory names, `%`, `/`, control characters, a leading `.` and the dot of a final `.xml` are percent-encoded. If a directory is already taken by another folder, ` (2)`, ` (3)` and so on is added. | Default; keeps every path inside the output directory |
| Feeds are served at `/feeds/<directory>/feed.xml`, with archives beside them. | Owner, Q1; the path is a default |
| Links between files are relative, such as `href="initial-archive.xml"`. | Owner, Q1 |
| An entry has the sender as author, the subject as title, the received date as `published` and `updated`, and the full HTML body as content. | Owner, Q2 |
| Archives follow RFC 5005: each has `fh:archive`, a `current` link to `feed.xml`, and a `prev-archive` link, except `initial-archive.xml`, which ends the chain. | Owner, prompt; the RFC defines `prev-archive` |
| Entry ids are name-based UUIDs (version 5) of folder id and email id. A folder's feed and archives share one feed id. Both stay the same when files are rebuilt. | `design-for-replay` |
| Entries are listed newest received first. | Default |
| Each file is written to a temporary file and renamed. Archives are written before `feed.xml`, so `feed.xml` never links to a missing file. | `design-for-replay` |

### 5. Weeks and pruning

| Decision | Decided by |
|---|---|
| An item belongs to the ISO week in which the service added it. | Owner, Q5 |
| A week moves as a whole once all of it is over 7 days old: from 7 days after the Monday 00:00 that ends it. Week 50 of 2026 (7 to 13 December) can be archived from 21 December 00:00. | Owner, Q5 |
| So `feed.xml` can hold the current week and the one before it, plus older weeks if prune has not run. | Owner, Q5 |
| Weeks are worked out in UTC. The week only names a file and groups items, so no one place's clock matters. The computation converts to UTC itself. | `utc-computation#utc-unless-one-zone-matters`, `#compute-in-its-zone` |
| All stored times are UTC. The page shows times in the machine's zone, converted last. | `utc-computation#convert-to-utc-on-entry`, `#local-time-only-for-people` |
| Each operation reads the clock once and passes that time on. | `time-in-tests#clock-in-coordination-only` |
| Files are named `archive-<ISO year>w<two-digit week>.xml`, such as `archive-2026w50.xml`. | Owner, prompt; two digits is a default |
| When several weeks are due, the oldest is archived first. Each new archive links to the previous newest one, and `feed.xml` links to the newest. Weeks with no items get no file. | Owner, prompt; skipping empty weeks is a default |
| `initial-archive.xml` never changes after the first save. | Owner, prompt |

### 6. The page and running it

| Decision | Decided by |
|---|---|
| Save, refresh and prune are buttons. Commands that can be scheduled come in a later story. There is no timer. | Owner, Q6 |
| The service listens only on `127.0.0.1`, with no login. | Owner, Q7 |
| It refuses requests whose `Host` is not `localhost` or `127.0.0.1` with its own port, and POSTs sent from another site. Otherwise any website open in the owner's browser could reach the page. | Owner, Q7 ("only me") |
| The Fastmail token is read from `FASTMAIL_TOKEN` and is never logged or stored. | Owner, Q7; the variable name is a default |
| Other settings are flags: `--output`, `--data`, `--port` (8080) and `--session-url` (`https://api.fastmail.com/jmap/session`). Tests use the last to reach the stand-in. | Default |
| The page is HTML rendered by the server with `html/template`, using plain forms. | Default |

### 7. Testing

| Decision | Decided by |
|---|---|
| Playwright drives the real program against a stand-in JMAP server on the network. No test contacts Fastmail. | Owner, prompt; `testing__black-box-integration#real-inside-stub-outside` |
| The builder chooses how to make the stand-in. Its responses use invented mail in the shapes of RFC 8620 and RFC 8621, so no real mail enters the repository. | Owner, prompt; invented mail is a default |
| Each interaction (save, refresh, prune) has one browser test, with its browser-only cases and one failure as named steps. | `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step` |
| Every other rule and page state is a unit test case. | `testing__web-ui#rest-as-unit-rows` |
| Each story starts with its failing browser or command test. | `testing__outside-in-loop#happy-path-integration-test` |
| `mailbox` has tests for the JMAP calls and fields it uses, run against the stand-in. | `testing__contract#identify-what-you-use`, `#tests-against-stub` |
| Operations are unit tested with every collaborator doubled. An in-memory journal, if used, passes the same test suite as the real one. | `testing__unit#double-every-collaborator`, `compliance-test-suites#two-implementations-one-contract` |
| The prune rule takes the current time as an argument. The prune browser test starts from a journal file dated years back and uses the real clock. | `time-in-tests#how-tests-get-times` |
| Week computations are tested with times east and west of UTC, and the whole suite runs under both `TZ=Pacific/Auckland` and `TZ=America/New_York`. | `utc-computation#test-east-and-west`, `#run-tests-in-other-zones` |
| Each test starts its own service, with its own port, directories and stand-in account. | `isolated-test-execution#unique-identity-per-test` |
| Tests that need the real Fastmail are not adopted. | Owner, prompt; `testing#layer-by-what-you-verify` |

### 8. How the work is cut

| Decision | Decided by |
|---|---|
| There is a slice 0, because the service, its JMAP connection and its Playwright setup have never run. | `thin-vertical-slice#needs-slice-zero` |
| The rest is cut by what the owner does: save, refresh, prune, change the selection, schedule. Each slice is vertical. | `thin-vertical-slice#one-slice-not-split` |
| Slice 1 goes from the folder tree to a feed in the reader. A tree alone would give the owner nothing to use, so this slice may be larger than the others. | `thin-vertical-slice#slice-one-useful-sooner` |

## Stories

Build them in order. The design decisions above apply to every story.

### Story 0: The service starts and reaches JMAP (slice 0)

As the owner, I can start mailfeed and see that it is connected to my account.

Acceptance criteria:

- `mailfeed --output <dir> --data <dir>` starts the service on `127.0.0.1:8080` and creates missing directories.
- `/` shows the account name from the JMAP session.
- Without `FASTMAIL_TOKEN`, the program exits with a non-zero status and a message naming the variable.
- If the session request fails, the service keeps running and the page says what failed, without showing the token.
- Requests with a foreign `Host` are refused with 403.
- One command runs the unit tests and the Playwright tests, under both time zones.
- `.bjornstack/conventions.md` records the test layers used: unit, black box in the browser, and consumer contract. Tests against the real Fastmail are recorded as not adopted.

Tests:

- Browser: opening the page shows the account name from the stand-in.
- Unit: page states for connected and failed; the `Host` rule.

### Story 1: Tick folders and get their feeds (slice 1, vertical)

As the owner, I can tick folders, save, and open their unread mail in my feed reader.

Acceptance criteria:

- The page lists every folder in nested `<ol>` elements, each with a labelled checkbox, ordered by Fastmail's sort order and then name. This replaces the story 0 page body; the account name stays.
- Saving a newly ticked folder stores its unread mail and creates its directory, `initial-archive.xml` and `feed.xml`.
- `initial-archive.xml` holds all the unread mail. `feed.xml` has no entries and a `prev-archive` link to `initial-archive.xml`.
- A folder with no unread mail gets both files, with no entries.
- Every unread mail is fetched however many there are, in batches within the limits the JMAP session gives.
- Ticks are still there after the service restarts. A saved folder links to its feed and shows its last check time and number of mails added.
- Until story 4, the checkbox of a saved folder is disabled.
- A bad mail is left out and listed under its folder with its id, or its position if it has none, and every problem found.
- If fetching a folder fails, that folder stays unticked with nothing stored, the page names it and the reason, and the other folders are saved.
- If the program stops after the events are stored but before the files are written, the next start writes them. If it stops earlier, the folder is still unticked.
- A POST sent from another site is refused with 403.
- Mail text containing `<`, `&`, `]]>` or control characters gives well-formed XML.

Tests:

- Browser, one test: tick a nested folder and save; both files are served with the expected entries and links; the tick survives a restart; a second folder whose fetch fails is reported.
- Unit: directory names (nested, `/`, `..`, `.xml`, name already taken); mail checks; building the initial archive and the empty feed; page states; journal reading with a cut-off last line; the save operation.
- Contract: session, folder list, unread query over several pages, mail fetch in batches.

### Story 2: Refresh (slice 2, vertical)

As the owner, I can press Refresh and see newly arrived mail in my feeds.

Acceptance criteria:

- Refresh checks every ticked folder and adds the mail that has arrived since its last check to `feed.xml`, read or unread.
- Older mail moved into the folder is not added.
- Pressing Refresh again with no new mail adds nothing.
- Mail already in `feed.xml` stays there after it is deleted from Fastmail.
- The archives and the `prev-archive` link in `feed.xml` do not change.
- The page shows each folder's new check time, number added and any bad mails.
- If one folder fails, it is reported, its last check does not move, and the others are refreshed. The next refresh picks up what it missed.
- If Fastmail can no longer list changes from the stored state, refresh still finds the mail received since the last check.

Tests:

- Browser, one test: refresh adds one read and one unread new mail to `feed.xml`; a folder that fails is reported.
- Unit: choosing which mail to add (new, already stored, moved in, no longer in the folder); building `feed.xml` with entries; the refresh operation.
- Contract: `Email/changes` over several pages, and the fallback query.

### Story 3: Prune (slice 3, vertical)

As the owner, I can press Prune so `feed.xml` stays short while older mail remains reachable.

Acceptance criteria:

- Prune moves each due week from `feed.xml` into its own archive, for every folder that has been saved.
- The first archive links to `initial-archive.xml`. Each later one links to the archive before it, and `feed.xml` links to the newest.
- Following `prev-archive` from `feed.xml` reaches every stored mail exactly once.
- A week is not moved before all of it is over 7 days old.
- Running prune again with nothing due changes no file.
- An archive never changes once written.
- The page says which weeks were archived for each folder, or that nothing was due.
- If the program stops partway, the next start finishes the files, with no mail lost.
- Prune works when Fastmail cannot be reached.
- If the events cannot be stored, no file changes and the page says why.

Unit cases for the due rule:

| Item added | Week | Prune at | Result |
|---|---|---|---|
| `2026-12-13T23:59:59Z` | 2026w50 | `2026-12-20T23:59:59Z` | stays |
| `2026-12-13T23:59:59Z` | 2026w50 | `2026-12-21T00:00:00Z` | moves |
| `2026-12-21T00:30:00+02:00` | 2026w51 | `2026-12-28T00:00:00Z` | moves |
| `2026-12-20T21:00:00-05:00` | 2026w52 | `2026-12-28T00:00:00Z` | stays |
| `2027-01-01T12:00:00Z` | 2026w53 | `2027-01-11T00:00:00Z` | moves, to `archive-2026w53.xml` |

Tests:

- Browser, one test: start from a journal with items added in two weeks of 2020, prune, and follow the chain through both archives to `initial-archive.xml`; a prune that cannot be stored is reported.
- Unit: the table above; the chain with no, one and several due weeks; the prune operation.

### Story 4: Change the selection (slice 4, vertical)

As the owner, I can untick and re-tick folders, and my feeds keep working when folders change in Fastmail.

Acceptance criteria:

- The checkboxes of saved folders are enabled.
- After a folder is unticked and saved, refresh skips it. Its files stay and are still served, and prune still covers it.
- Ticking it again makes no second initial archive. The next refresh adds the mail that arrived since its last check, including while it was unticked.
- A renamed or moved folder shows its new name on the page and keeps its feed address. New mail keeps arriving there.
- A new folder that takes a renamed folder's old name gets its own directory.
- A ticked folder that no longer exists in Fastmail is listed separately as missing, so it can be unticked. Refresh reports it, and its files stay.

Tests:

- Browser: add a named step to the save test: an unticked folder stays unticked after a restart and its feed is still served.
- Unit: what a save changes (tick, untick, re-tick, no change); page state for a missing folder; directory choice after a rename; refresh after a re-tick.

### Story 5: Commands to schedule (slice 5, vertical)

As the owner, I can run refresh and prune from a scheduler.

Acceptance criteria:

- `mailfeed refresh` and `mailfeed prune` ask the running service to do the work, on the port given by `--port`. They never open the journal or the output directory themselves.
- They do not need `FASTMAIL_TOKEN`.
- Each prints the same result per folder as the page. Bad mails are printed but do not count as a failure.
- The exit status is 0 when every folder succeeded and non-zero when any failed.
- If the service is not running, the command exits with a non-zero status and names the address it tried.
- Results of a scheduled run also show on the page.

Tests:

- Black box through the command: `mailfeed refresh` adds new mail to the served `feed.xml`; with no service running it fails and names the address.
- Unit: result text and exit status for all succeeded, one failed and nothing due.
