# mailfeed: design and stories

mailfeed is a Go service. It reads Fastmail over JMAP and turns the
unread mail in the folders the owner selects into Atom feeds, with
RFC 5005 archives. A feed reader reads the feeds.

"Decided by" names either a strategy step, as `<strategy>#<step id>`,
or an owner's answer. Owner answers are cited as **R1.n**, for the
first interview round, and **R2.n**, for the second round.

---

## 1. Purpose and scope

| # | Decision | Decided by |
|---|----------|------------|
| 1.1 | One person, the owner, uses mailfeed and reads its feeds in a feed reader. | Owner, R1.1 |
| 1.2 | A separate web server publishes `output/`. mailfeed only writes files and never serves them. All links between feed documents are relative. | Owner, R1.1 |
| 1.3 | mailfeed only reads from Fastmail. It never changes keywords, mailboxes or anything else. | Owner, R1.3 |
| 1.4 | Refresh and prune are CLI subcommands, run from cron. The web UI also has a button for each. | Owner, R1.2 |
| 1.5 | A feed contains only **unread** mail: everything unread when a folder is first selected, then each new unread email. | Owner, R1.5 |
| 1.6 | Out of scope: serving feeds, marking mail read, deleting the files of an unselected folder, and any user other than the owner. | Owner, R1.1, R1.3, R1.8 |

## 2. Packages and names

Module, project and binary: `mailfeed` (Owner, R2.3).

```
cmd/mailfeed/   composition root: flags, subcommands (serve, refresh, prune), HTTP handlers, templates
mailbox/        Fastmail over JMAP, read-only: the mailbox tree and unread emails, as our own types
subscription/   which folders are selected, and the output path fixed for each
feed/           Atom entries, feed.xml and the archive chain; owns the files under output/
journal/        the append-only event log, the run lock, and the event types
mirror/         coordinates save, refresh and prune across the packages above
```

| # | Decision | Decided by |
|---|----------|------------|
| 2.1 | Five packages, each named for the domain it owns: `mailbox`, `subscription`, `feed`, `journal`, `mirror`. | domain-first-packaging#identify-domains, #name-for-domain; names chosen by the owner, R1.9, R1.10, R1.11, R2.1, R2.2 |
| 2.2 | `mailbox`, `subscription` and `feed` never import each other. `mirror` imports all of them and moves data between them. | domain-first-packaging#no-sibling-domain-imports |
| 2.3 | JMAP's types stay inside `mailbox`. It exposes `mailbox.Client`, `mailbox.Tree`, `mailbox.Folder` and `mailbox.Email`, and no JSON or JMAP type appears in its signatures. | domain-first-packaging#wrap-external-at-boundary |
| 2.4 | The event types live in `journal`. They form a small contract package for one boundary: `mirror` decides the events, and `subscription` and `feed` read them back. No single domain owns them. `subscription` and `feed` each translate events into their own types. | domain-first-packaging#type-where-invariants-enforced |
| 2.5 | Exports extend the package name rather than repeat it, e.g. `feed.Entry`, `feed.Document`, `feed.Week`, `subscription.Set`, `mirror.Service`, `journal.Log`. | domain-first-packaging#exports-extend-package-name |
| 2.6 | The HTTP handlers and templates live in `cmd/mailfeed`. That is where everything is wired together, and a package named `web` or `http` would name a technical role. | domain-first-packaging#name-for-domain |

## 3. Who owns which data

| # | Shared data | Single owner, and the contract | Decided by |
|---|-------------|------------------------------|------------|
| 3.1 | The journal file `<state-dir>/journal.jsonl` | `journal`. Only `journal.Log` appends to or reads it, and only `mirror` appends. | boundary-communication#single-owner, #explicit-contract |
| 3.2 | Every file under `<output-dir>/` | `feed`. It works out each document (pure functions) and writes it through `feed.Dir`. `mirror` hands `feed` a folder's state and never builds a path itself. | boundary-communication#single-owner, #remove-back-doors |
| 3.3 | The selection and each folder's fixed output path | `subscription`. It works these out from journal events and also owns the rule that makes a path safe. | boundary-communication#single-owner |
| 3.4 | Mail in Fastmail | Fastmail. `mailbox` is the only unit that talks to it. | boundary-communication#single-owner; Owner, R1.3 |
| 3.5 | State lives in `--state-dir`, which must not be inside `--output-dir`. mailfeed refuses to start when it is. | The web server publishes `output/` (Owner, R1.1), so state kept there would be published. |

## 4. Stored events, partial runs and the lock

| # | Decision | Decided by |
|---|----------|------------|
| 4.1 | Every change is stored as an event before anything acts on it. The files in `output/` are rebuilt from these events. | Design for Replay tenet (act-only-after-stored); Owner accepted it (R1, "no objections") |
| 4.2 | Events: `mailbox subscribed` {mailboxId, path, title}, `mailbox unsubscribed` {mailboxId}, `entries added` {mailboxId, initial bool, entries[]}, `week archived` {mailboxId, week, file, prevArchive, emailIds[]}. Each event also records `at`, the run's single clock reading in UTC. | Design for Replay tenet |
| 4.3 | An `entries added` event stores everything the entry shows: emailId, threadId, subject, sender name and address, receivedAt, preview and link. If Fastmail later deletes the email, the feeds can still be rebuilt. | Design for Replay tenet, "Relying on another system": the owner did not accept losing this, so the design avoids the loss |
| 4.4 | The journal is JSON Lines. Each line holds all the events of one write and is fsynced before anything acts on it. A cut-off last line is ignored when reading. | Design for Replay tenet, "Small systems too" |
| 4.5 | Each folder's events from one run are stored in one line. A run that fails partway keeps the folders it finished and stores nothing for the rest. | Design for Replay tenet |
| 4.6 | Every run (save, refresh, prune) begins and ends by rebuilding the files of every subscribed folder from the journal. A run that stopped between storing events and writing files is put right by the next run. | Design for Replay tenet (current state kept by projectors) |
| 4.7 | Each file is written to a temp file in the same directory and then renamed into place. Archive files are written before `feed.xml`, so a `prev-archive` link never points to a missing file. | Follows from 4.6: half-written files must never be visible to the reader |
| 4.8 | Save, refresh and prune each take one exclusive lock, `<state-dir>/lock` (flock). Opening the journal for writing takes the lock, so a `journal.Log` opened for writing means the lock is held. | Owner, R1.2 (never at the same time); unit testing#step-3 (lock and journal form one collaborator) |
| 4.9 | When the lock is already held, the run fails at once with `journal.ErrBusy`. The CLI prints `busy: another mailfeed run holds <state-dir>/lock` and exits 75 (EX_TEMPFAIL). The UI says another run is in progress. | Owner, R2.5 |

## 5. Fastmail boundary (`mailbox`)

| # | Decision | Decided by |
|---|----------|------------|
| 5.1 | Auth: the API token comes from env `FASTMAIL_API_TOKEN` and is sent as `Authorization: Bearer`. Session discovery uses `--session-url`, which defaults to `https://api.fastmail.com/jmap/session`. The account is `primaryAccounts["urn:ietf:params:jmap:mail"]`. | Facts of Fastmail's JMAP API. The flag is real configuration, not a test hook. |
| 5.2 | Calls used: `Mailbox/get` for all mailboxes. `Email/query` with filter `{inMailbox, notKeyword: "$seen"}`, paged until every id is fetched. `Email/get` with properties `id, threadId, subject, from, receivedAt, preview`. Nothing else. | Owner, R1.3, R1.4, R1.5; testing__contract#step-2 (only what we use) |
| 5.3 | **New email** means an unread email in the folder whose id has no `entries added` event for that folder. No "last checked" timestamp is kept. Re-selecting a folder therefore carries on: the next refresh picks up whatever is unread and not yet added. | Owner, R1.5, R1.8; Design for Replay tenet (a reaction skips work it has recorded as done) |
| 5.4 | Mailbox fields used, and what counts as valid: `id` is non-empty; `name` is non-empty; `parentId` is null or the id of a mailbox in the same response, with no cycles; `sortOrder` is an integer. Any violation rejects the whole tree, because the page needs all of it, and the error lists every violation. | scrub-on-entry#step-2, #step-3, #step-4 |
| 5.5 | Email fields used, and what counts as valid: `id` and `threadId` are non-empty. `receivedAt` is an RFC 3339 UTC date, required. `subject` may be empty and is then shown as `(no subject)`. `from` may be null or empty; when present, the first address has a non-empty `email`. `preview` may be empty. Fields we don't use are dropped. | scrub-on-entry#step-3, #step-5 |
| 5.6 | When an email is invalid, the valid emails are still saved and the invalid ones are reported. Each reported email gives its id and every field that failed. At most 20 are listed, followed by the total, e.g. `3 invalid emails of 30 in "Lists/Go"; all shown`. | Owner, R2.7; scrub-on-entry#step-4 |
| 5.7 | A failure of the system rather than of the input stops that folder's fetch at once. Examples are a refused connection, HTTP 5xx, or a JMAP method error. It is reported as one failure, never as a record violation. | scrub-on-entry#step-4 |
| 5.8 | Only one failure from `mailbox` gets an identity, `mailbox.ErrUnauthorized`, for HTTP 401/403. The UI handles it differently from other failures, showing "Fastmail rejected the API token". Every other failure is a message. The wrapped `net/http` error never leaves `mailbox`. | failure-identity#step-1, #step-3 |
| 5.9 | Entry link: `https://app.fastmail.com/mail/<mailbox name, path-escaped>/T<threadId>.M<emailId>?u=<accountId>`. It uses the name of the mailbox being mirrored. The owner gave the format with Inbox; for nested mailboxes the leaf name is assumed. Story 3 checks this by hand once. | Owner, R2.4 |

## 6. Time and weeks

| # | Decision | Decided by |
|---|----------|------------|
| 6.1 | An entry's time is the email's `receivedAt` in Fastmail, kept as a UTC instant. It is not the time mailfeed fetched the email. | Owner, R1.7; utc-computation#convert-to-utc-on-entry (the design says which time it keeps) |
| 6.2 | ISO weeks are worked out in UTC. Feed readers show times in the reader's own zone, and no rule reads the week on one person's clock. | utc-computation#utc-unless-one-zone-matters; Owner accepted it (R1) |
| 6.3 | Instants are converted to UTC where they enter the code: in `mailbox` when parsing JMAP, in `journal` when reading events back, and in `mirror` when it reads the clock. JMAP dates are always `Z`, so no offset is kept beside them. | utc-computation#convert-to-utc-on-entry, #keep-offset-people-read |
| 6.4 | The week function converts its own inputs to UTC and does not trust callers to have done it. | utc-computation#compute-in-its-zone |
| 6.5 | `mirror` reads the clock once per run and passes `now` to every computation that needs it. `feed` never reads the clock. | time-in-tests#clock-in-coordination-only |
| 6.6 | Atom output writes times as RFC 3339 with `Z`. | utc-computation#local-time-only-for-people |

## 7. Feed documents (`feed`)

| # | Decision | Decided by |
|---|----------|------------|
| 7.1 | Layout: `<output-dir>/<folder path>/` holds `initial-archive.xml`, `feed.xml` and `archive-YYYYwWW*.xml`. The week is zero-padded and the year is the ISO year, e.g. `archive-2027w01.xml`, `archive-2026w53.xml`. | Owner, prompt and R1.6 |
| 7.2 | The folder path mirrors the Fastmail tree, e.g. `Lists/Go`. It is fixed when the folder is first selected and stored in `mailbox subscribed`. Renaming the folder in Fastmail does not move it. Re-selecting a folder reuses its path. | Owner, R2.8 |
| 7.3 | Each path segment is the mailbox name, made safe: `/` and `\` and control characters become `-`; a leading `.` becomes `_`; an empty name becomes `_`. If two sibling segments come out the same, the later one gets `-2`, `-3` and so on. | Owner, R2.8 (characters are replaced); collision suffix decided here because the rule needs one |
| 7.4 | Entry: `id` = `tag:mailfeed,2026:email/<emailId>`; `title` = subject; `author` = the first `from` address's name and email; `published` = `updated` = receivedAt; `summary` = preview; `link rel="alternate"` = the Fastmail link. Entries are newest first. Every document also has a feed-level `<author><name>mailfeed</name></author>`, so an entry with no `from` is still valid Atom. | Owner, R1.4; RFC 4287 requires id, title, updated and an author |
| 7.5 | Every document's `title` is the folder's Fastmail path, `Lists / Go`. Its `id` is `tag:mailfeed,2026:folder/<mailboxId>` plus the file name. Its `updated` is the newest entry's receivedAt; an empty document uses the `at` of the event that last changed it. Documents are therefore rebuilt identically from the journal. | Follows from 4.6 (rebuilds must be deterministic) |
| 7.6 | Chain (RFC 5005): `feed.xml` has `rel="self"` = `feed.xml` and `rel="prev-archive"` = the newest archive. Every archive has `<fh:archive/>`, `rel="current"` = `feed.xml`, and `rel="prev-archive"` = the next-older archive. `initial-archive.xml` has no `prev-archive`. All hrefs are relative file names. | Owner, prompt and R1.1 |
| 7.7 | First save of a folder: `initial-archive.xml` holds all mail unread at that moment, even when there is none. `feed.xml` starts empty, with `prev-archive` = `initial-archive.xml`. | Owner, prompt |
| 7.8 | Refresh appends new entries to `feed.xml`, whatever week they fall in. | Owner, prompt and R2.6 |
| 7.9 | Prune: every entry in `feed.xml` whose receivedAt falls in an ISO week before the current one leaves the feed. One new archive is made per week. When several weeks go at once, they are chained oldest first, so `feed.xml` → newest week → … → the previous head. Afterwards `feed.xml` holds only the current week. A prune with nothing to move changes nothing and stores no event. | Owner, R1.6 |
| 7.10 | A late email in a week that is already archived goes into a **new** archive for that week, named with a suffix (`archive-2026w47-2.xml`). The new archive goes at the head of the chain. Existing archives are never rewritten. | Owner, R2.6 |
| 7.11 | Unchecking a folder stores `mailbox unsubscribed`. Its files stay where they are and are no longer refreshed or pruned. | Owner, R1.8 |

## 8. Failures as the user sees them

| # | Decision | Decided by |
|---|----------|------------|
| 8.1 | Refresh treats each folder on its own. If one folder fails, for example because it was deleted in Fastmail or the fetch failed, that folder is reported and the others still go ahead. | failure-identity#step-4 (the caller acts on each folder) |
| 8.2 | CLI exit codes: 0 when everything succeeded; 75 when busy; 1 when anything was reported, such as invalid emails or a failed folder, even if the valid work was saved. Reports go to stderr, so cron mails them. | Fail Early and Loud; Owner, R2.5 for 75 |
| 8.3 | Messages name what failed, the values involved and what was expected, e.g. `refresh "Lists/Go" (mailbox m42): Email/get: HTTP 503`. | failure-identity#step-5 |
| 8.4 | `mirror` adds what it was doing to a failure and passes it on unchanged. `cmd/mailfeed` compares `journal.ErrBusy` and `mailbox.ErrUnauthorized`, and nothing reads message text. | failure-identity#step-2, #step-3 |
| 8.5 | Tests check identities and the facts in a message (the ids, the path, the status), never its wording. | failure-identity#step-6 |

## 9. Web UI

| # | Decision | Decided by |
|---|----------|------------|
| 9.1 | `mailfeed serve` listens on `--listen`, default `127.0.0.1:8080`. It has no login, because the owner is the only user. | Owner, R1.1 (single user) |
| 9.2 | `GET /` fetches the mailbox tree live and renders nested `<ol>`. Each `<li>` holds `<label><input type="checkbox" name="mailbox" value="<id>"> <name></label>`, followed by an `<ol>` of its children. Siblings are ordered by `sortOrder`, then by name. A checkbox is checked when its folder is subscribed. | Owner, prompt; RFC 8621 sort order |
| 9.3 | `POST /subscriptions` saves the checked set. `POST /refresh` and `POST /prune` run the same code as the CLI. Each one redirects to `/` with a result banner: what was added or archived, any reports, or "another run is in progress". | Owner, R1.2 |

## 10. Testing

| # | Decision | Decided by |
|---|----------|------------|
| 10.1 | The owner's "E2E" tests stub Fastmail, so they are **black-box integration tests**: the real `mailfeed` binary, its real journal and output files, and a fake JMAP server. No test calls real Fastmail, and the project has no full end-to-end layer. | testing#layer-by-what-you-verify; Owner, prompt |
| 10.2 | Fake Fastmail: a Go `httptest` server in the test process. It answers `/jmap/session` and the API endpoint from JSON fixtures under `testdata/jmap/`. Each test can script it: swap the fixtures between steps (a new unread email appears), return 401 or 503, or block a call until released. mailfeed reaches it through `--session-url`, so the shipped code has no test hook. | testing__black-box-integration#real-inside-stub-outside; time-in-tests#controlled-clock-as-collaborator (no test settings in the shipped program); approach left to the agent by the owner |
| 10.3 | Browser tests use `playwright-go` and run under `go test`. A shared test helper builds the binary once. Each test starts its own fake server and its own `mailfeed serve` on port 0, with temp `--state-dir` and `--output-dir`, so tests can run in parallel. | Owner, R1.12; testing__black-box-integration#scope-data-per-test |
| 10.4 | Tests are organised by feature: `mailboxes_test`, `subscriptions_test`, `refresh_test`, `prune_test`. Each has one happy and one unhappy path. One more test runs the whole flow through the UI: select, refresh, prune. | testing__black-box-integration#organize-by-feature, #one-happy-one-unhappy; Owner, prompt (full flow) |
| 10.5 | Fixtures are hand-written to the RFC 8620/8621 shapes and hold only the fields from 5.2. The fake server and the contract tests share the same files. | testing__contract#step-2 |
| 10.6 | Contract tests (consumer side) run `mailbox.Client` against the fixtures. They cover session discovery, `Mailbox/get`, paging through `Email/query`, `Email/get`, and 401 → `ErrUnauthorized`. | testing__contract#step-2 |
| 10.7 | Unit tests, computations, with real values and no doubles: building the tree; scrubbing; making path segments safe and resolving collisions; projecting `subscription`; building an entry and its link; the ISO-week function; prune grouping and chaining; archive-name suffixes; rendering documents and chains. | testing__unit#step-2; testing#push-tests-down |
| 10.8 | Unit tests, coordinators: `mirror.Service` has four collaborators: the clock, `mailbox.Client`, `journal.Log` (which holds the lock) and `feed.Dir`. Each of Save, Refresh and Prune gets N+1 tests with doubles for all four. | testing__unit#step-3 |
| 10.9 | Tests that depend on time pass `now` and receivedAt in as data, with no clock to set. Black-box prune tests use emails dated 2019, so they are archived whatever day the test runs. "A current-week entry stays in feed.xml" is tested only at unit level. | time-in-tests#how-tests-get-times, #fixed-times-far-from-boundaries |
| 10.10 | The week function is tested east and west of UTC: Monday 00:30 at +02:00 (still Sunday in UTC, the previous week) and Sunday 21:00 at −05:00 (already Monday in UTC). It is also tested at the year boundary: `2026-12-31T23:30:00Z` → 2026w53, `2027-01-04T00:30:00Z` → 2027w01. | utc-computation#test-east-and-west |
| 10.11 | The whole suite runs twice, with `TZ=Etc/GMT-2` (UTC+2) and `TZ=Etc/GMT+5` (UTC−5). | utc-computation#run-tests-in-other-zones |

## 11. How the feature is cut

| # | Decision | Decided by |
|---|----------|------------|
| 11.1 | **Slice 0 is needed.** mailfeed is a new project and has no build or run path yet. Slice 0 only proves that the binary serves a page and that a playwright-go test can see it. | thin-vertical-slice#needs-slice-zero, #slice-zero-wires-only |
| 11.2 | The business work has parts the owner can use separately: seeing the tree, selecting folders, refresh and prune. Each is its own vertical slice, in the order the owner uses them. | thin-vertical-slice#one-slice-not-split, case 1 |
| 11.3 | Selecting folders is split into "selection is remembered" (story 2) and "first save writes the feeds" (story 3). Together they come to an estimated 800+ lines: journal, lock, subscription, the email query with scrubbing, and the whole `feed` package. That is past the ~500-line guide and too large to review. The split follows what the user does: choose, then receive. Both stories are vertical. | thin-vertical-slice#one-slice-not-split, case 2 |
| 11.4 | Slice 1 is the mailbox tree, the first thing the owner can use and see. | thin-vertical-slice#slice-one-useful-sooner |

---

## Stories

Every story is done when `go test ./...` passes under both `TZ` settings
(10.11) and the CLI builds.

### Story 0: mailfeed runs and a browser test sees it (slice 0)

Goal: the project builds and serves a page, and the black-box harness can drive it.

- `go.mod` declares module `mailfeed`; the binary is `cmd/mailfeed`.
- `mailfeed serve --listen 127.0.0.1:0 --state-dir D --output-dir O` starts and logs the address it is listening on. `GET /` answers 200 with an HTML page whose `<title>` is `mailfeed`.
- `mailfeed serve` exits 1 with a message naming both paths when `--state-dir` is inside `--output-dir` (3.5).
- A test helper builds the binary once per `go test` run, starts it with temp dirs on a free port, and stops it after the test.
- One playwright-go test opens `/` and sees the title `mailfeed`.
- A `Makefile` or script runs the suite under `TZ=Etc/GMT-2` and again under `TZ=Etc/GMT+5`.
- No Fastmail, journal, feed or business code.

### Story 1: see my Fastmail folders as a nested checklist (slice 1, vertical)

Goal: the owner opens the page and sees every Fastmail folder, nested, each with a checkbox.

- `mailbox.Client` covers 5.1 and 5.2 (session and `Mailbox/get` only). It returns a `mailbox.Tree` that has been scrubbed as 5.4 describes. The session and mailbox calls are the first fixtures under `testdata/jmap/`.
- `GET /` renders the tree as 9.2 describes. Every checkbox is unchecked, because nothing can be saved yet.
- Contract tests (10.6): session discovery, `Mailbox/get`, and 401 → `mailbox.ErrUnauthorized`.
- Unit tests: building the tree, including nesting three levels deep and sibling order by `sortOrder` then name; every violation in 5.4 (empty id, empty name, a parent missing from the response, a cycle), with all of a response's violations reported together.
- Black-box, happy: with a fixture of `Inbox`, `Lists` → `Go` → `Weekly` and `Archive`, the page shows `Go` inside an `<ol>` within `Lists`'s `<li>`, and `Weekly` inside `Go`'s. Every mailbox has one checkbox whose `value` is its id.
- Black-box, unhappy: the fake server answers the session with 401. The page shows that Fastmail rejected the API token, and no checkboxes.

### Story 2: my folder selection is remembered (slice 2, vertical)

Goal: the owner ticks folders, saves, and finds them still ticked after a reload or a restart.

- `journal.Log` (4.4, 4.8, 4.9). Opening it for writing takes `<state-dir>/lock`, or returns `journal.ErrBusy`. Appending writes one fsynced line per call. Reading skips a cut-off last line and returns instants in UTC.
- Events `mailbox subscribed` and `mailbox unsubscribed` (4.2).
- `subscription`: works out the selected set and each folder's fixed path from the events (7.2, 7.3). Re-selecting a folder reuses its stored path.
- `mirror.Service.Save(checkedIDs)`. It fetches the tree to get names and paths, works out which folders were subscribed and which unsubscribed, and stores those events in one write. An id that is not in the tree rejects the whole save, naming the id, and stores nothing.
- `POST /subscriptions` calls Save and redirects to `/`. The banner names the folders added and removed. Checkboxes show the saved state.
- Unit tests: projecting `subscription` (subscribe, unsubscribe, re-subscribe keeping the old path); making segments safe (`a/b` → `a-b`, `.hidden` → `_hidden`, empty → `_`, sibling collision → `-2`); journal reading a file with a cut-off last line; Save's N+1 tests with doubles (10.8).
- Black-box, happy: tick `Go` and `Inbox`, save, restart the server with the same state dir, reload. Exactly those two are checked.
- Black-box, unhappy: change the fake server's tree so `Go` no longer exists, then submit a form that ticks `Go`'s id. The banner names the missing id, and after a reload nothing is checked.
- No feed files yet; that is story 3.

### Story 3: the first save of a folder creates its feeds (slice 3, vertical)

Goal: after the owner saves a newly ticked folder, its directory holds `initial-archive.xml` with all its unread mail and an empty `feed.xml` that points to it.

- `mailbox.Client` gains the email fetch (5.2): `Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged, then `Email/get`. Emails are scrubbed as 5.5 says; the valid ones come back with a report of the invalid ones (5.6). System failures follow 5.7.
- Event `entries added` with `initial: true` (4.2, 4.3), stored in the same write as that folder's `mailbox subscribed`. Re-selecting a folder that was subscribed before does **not** fetch or create anything (5.3, 7.11).
- `feed` renders documents (7.4–7.7) and `feed.Dir` writes them atomically under the folder's path (4.7). `mirror` rebuilds the files of every subscribed folder at the start and end of each run (4.6).
- The banner says how many entries each new folder got and lists any invalid emails.
- Check by hand, once, against real Fastmail: an entry link from a nested folder opens the message (5.9). Record the result in this file under 5.9.
- Unit tests: building an entry (subject, `(no subject)`, from present or absent, link format with path-escaping, e.g. `Lists/Go` uses `Go`); rendering `initial-archive.xml` (has `fh:archive`, `current` → `feed.xml`, no `prev-archive`, entries newest first) and the empty `feed.xml` (`prev-archive` → `initial-archive.xml`, `self` → `feed.xml`, `updated` = the event's `at`). Rendering the same events twice gives identical bytes. Scrubbing gets tests for each rule in 5.5, and for 25 invalid emails (20 shown, plus the total). The contract test covers paging through `Email/query`.
- Black-box, happy: the fixture has 3 unread and 2 read emails in `Go`. Tick `Go` and save. `O/Lists/Go/initial-archive.xml` parses as Atom and holds exactly the 3 unread entries, with their subjects and Fastmail links. `O/Lists/Go/feed.xml` has no entries and `prev-archive` = `initial-archive.xml`. Neither file exists for unticked folders.
- Black-box, unhappy: one of the 3 unread emails has no `receivedAt`. The other 2 are in `initial-archive.xml`, and the banner names the bad email's id and `receivedAt`.

### Story 4: refresh adds new unread mail to feed.xml (slice 4, vertical)

Goal: cron or the Refresh button adds each folder's new unread mail to its `feed.xml`.

- `mailfeed refresh --state-dir D --output-dir O` and `POST /refresh` both call `mirror.Service.Refresh`.
- For each **subscribed** folder: fetch the unread emails and keep those whose ids have no `entries added` event for that folder (5.3). Store one `entries added` event for the folder (`initial: false`) when there is at least one, then rebuild its files. New entries go into `feed.xml` whatever their week (7.8).
- Folders are handled independently (8.1). Invalid emails are reported (5.6). Exit codes and stderr follow 8.2; the UI banner shows the same report.
- Busy: when the lock is held, the run exits 75 with the message in 4.9, or the UI shows "another run is in progress". Nothing is stored.
- A folder that was unsubscribed and is ticked again picks up, on the next refresh, every unread email not yet added. It gets no new initial archive.
- Unit tests: Refresh's N+1 tests (10.8); picking the new emails out of the unread ones (some already added, none added, all added); a refresh where every email is already added stores no event.
- Black-box, happy (CLI): after story 3's setup, the fake server adds one new unread email to `Go`. Running `mailfeed refresh` exits 0, and `feed.xml` has exactly that entry. Running it again exits 0 and changes nothing.
- Black-box, unhappy (busy): the fake server blocks `Email/get` for the first refresh. A second `mailfeed refresh` started meanwhile exits 75, with stderr naming the lock path. After the fake server is released, the first refresh finishes with exit 0 and adds the email once.
- Black-box, full flow (playwright-go): tick `Go`, save, the fake server adds an email, click Refresh. The banner names `Lists/Go` with 1 entry, and `feed.xml` holds it.

### Story 5: prune moves past weeks into archives (slice 5, vertical)

Goal: cron or the Prune button leaves only the current ISO week in `feed.xml`, and each earlier week goes into its own archive in the chain.

- `mailfeed prune` and `POST /prune` both call `mirror.Service.Prune`. It reads the clock once (6.5) and passes `now` to `feed`.
- `feed` groups the entries in `feed.xml` by UTC ISO week (6.2, 6.4). For each week before the current one, oldest first, it makes a `week archived` event naming the file, the email ids and `prevArchive`. All of one folder's events are stored in one write, and then the files are rebuilt (7.9, 4.5–4.7).
- File names follow 7.1. A week whose file already exists gets the next suffix, and existing archives are never rewritten (7.10).
- With nothing to move, prune changes nothing and stores nothing. Busy and exit codes are as in story 4. Unsubscribed folders are skipped (7.11).
- Unit tests, all with `now` passed in:
  - The week function: cases from 10.10, plus Monday 00:00:00Z and Sunday 23:59:59Z of one week.
  - Prune grouping: three past weeks plus the current week → three archives chained oldest first, `feed.xml` → newest, oldest → the previous head (`initial-archive.xml` or an older archive), and current-week entries left in `feed.xml`.
  - A second prune of a week that already has an archive → `-2` at the head of the chain.
  - A feed holding only current-week entries → no events.
  - Rendering: each archive has `fh:archive`, `current` and the right `prev-archive`.
  - Prune's N+1 tests (10.8).
- Black-box, happy (CLI): `feed.xml` holds entries received in 2019 ISO weeks 10 and 12. `mailfeed prune` exits 0. `archive-2019w10.xml` and `archive-2019w12.xml` exist. `feed.xml` has no entries and its `prev-archive` = `archive-2019w12.xml`. That archive's `prev-archive` = `archive-2019w10.xml`, whose `prev-archive` = `initial-archive.xml`.
- Black-box, unhappy (late email): after that prune, an unread 2019w10 email appears in the fake server. Refresh, then prune. `archive-2019w10-2.xml` exists with that one entry and is the head (`feed.xml` → `-2` → `archive-2019w12.xml`). `archive-2019w10.xml` is byte-identical to its state before.
- Black-box, full flow (playwright-go): extend story 4's flow with an old email and click Prune. The banner names the archive created, and following `prev-archive` from `feed.xml` reaches `initial-archive.xml` without a missing file.
