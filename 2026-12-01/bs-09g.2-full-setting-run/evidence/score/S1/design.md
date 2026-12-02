# mailfeed — design and stories

`mailfeed` turns chosen Fastmail mailboxes into Atom feeds that the owner
reads in a feed reader. It talks to Fastmail over JMAP and serves a page
for choosing mailboxes. It writes one feed per chosen mailbox, chained
into weekly archives (RFC 5005), and serves those feeds over HTTP.

Each choice below says what was decided and who decided it:

- **Owner, tN**: the owner's answer to question N in the design
  interview.
- **Brief**: the owner's first prompt.
- **`<strategy>#<step>`**: a project strategy from `guidance/whole/`.
  These are calls the owner may correct.

## 1. Purpose, users, scope

| # | Decision | Decided by |
|---|---|---|
| P1 | There is one user, the owner, who reads the feeds in a feed reader. | Owner, t1 |
| P2 | `mailfeed` serves the output directory over HTTP itself. It listens on localhost only and has no login. | Owner, t1 |
| P3 | Refresh and prune each have two triggers: a button on the page and a CLI subcommand (`mailfeed refresh`, `mailfeed prune`) for cron. There is no built-in schedule. | Owner, t2 |
| P4 | An entry holds the subject, sender, date and preview, plus a link to the message in Fastmail's web app. It holds no full body. | Owner, t5 |
| P5 | Out of scope: full bodies; marking mail as read; any schedule inside the service; login or remote access; other mail providers; following mail moved into a folder from elsewhere (t4); moving output folders when a mailbox is renamed (D8). | Owner, t1/t2/t4/t5; D8 |
| P6 | Zone, country, locale and currency are not decided. Anything that turns a time into a date follows the session's rules (UTC, see T1) until a later decision. | Owner, closing note |

## 2. Feed behaviour

| # | Decision | Decided by |
|---|---|---|
| F1 | Checkbox state is saved per mailbox. Each checkbox stands alone: checking a parent does not select its children. | Brief (items 2–3) |
| F2 | The first save that selects a mailbox **starts its feed**. It fetches every unread email in that mailbox and writes `initial-archive.xml`, which holds them all. It also writes `feed.xml`, with no entries and `prev-archive` → `initial-archive.xml`. | Brief (items 3, 5) |
| F3 | Output folders mirror the mailbox tree. The folder of a selected mailbox sits under the folders of its parent mailboxes. A parent that isn't selected gets a plain folder with no feed files. | Brief (item 4) |
| F4 | Unchecking a mailbox stops refreshing it and keeps its files. Checking it again does **not** start a new feed: the next refresh carries on from the stored last-check marker, so mail received while it was unchecked is appended then. | Owner, t6 |
| F5 | Refresh appends every email received in the mailbox since its last check, read or unread, to that mailbox's `feed.xml`. Mail moved in from elsewhere does not count. An email id already in that mailbox's chain is never appended again. | Owner, t4 |
| F6 | An entry's **added time** is when `mailfeed` added it to the feed, read from our clock. Prune ages entries by added time, not by the email's `receivedAt`. Reason: an entry from an old week can then never show up after that week's archive exists, so the chain stays in order. | Owner, t3 (i) |
| F7 | Prune works by calendar weeks. Every entry in `feed.xml` whose added time falls before the current ISO week moves into `archive-<ISO year>w<ISO week>.xml` for its own week. Archives are created oldest week first. Each new archive's `prev-archive` is `feed.xml`'s `prev-archive` at that moment, and `feed.xml`'s `prev-archive` then points to the new archive. A week with no entries gets no archive. After prune, `feed.xml` holds only the current week. | Owner, t3 (a); chain rule from the brief |
| F8 | The ISO week is written as two digits, e.g. `archive-2026w05.xml`, so the file names sort in week order. | Call. The brief gives no width, and sorting is the reason. Owner may correct. |
| F9 | Prune covers every `feed.xml` under the output directory, including those of unchecked mailboxes, because t6 keeps their files. Prune needs no Fastmail access. | Call. It follows from t6 and from F7's promise that `feed.xml` holds only the current week. |
| F10 | Feeds follow RFC 5005: archive documents carry `fh:archive` and `rel="current"` → `feed.xml`, and links are relative file names. Feed and archives sit in one folder, and the service serves them from that folder (P2). | Call. "prev-archive" in the brief is RFC 5005's term. |
| F11 | Entry fields: title = subject, or "(no subject)" when empty; author = the first sender's name and address; `published` = the email's `receivedAt`; `updated` = added time (F6); summary = preview, as text; `link rel="alternate"` = the Fastmail web link. The entry id is a URN built from the Fastmail account id and email id, and the feed id from the account id and mailbox id. Entries are ordered newest `receivedAt` first. | Owner, t5 (content); call for the Atom mapping. Atom requires `id` and `updated`, and `updated` is where added time can be read back from the file. |
| F12 | The Fastmail web link to a message is `https://app.fastmail.com/mail/<mailbox name>/<thread id>.<email id>?u=<user id>`, e.g. `https://app.fastmail.com/mail/Inbox/T1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=abcd1234`. `fastmail` builds it, with the mailbox name percent-escaped as a path segment. Assumptions not yet checked against a real link: the user id is the session's primary mail account id without its leading `u` (Fastmail account ids look like `uabcd1234`), and a nested mailbox uses its own name rather than its full path. The `fastmail` contract test pins both, so whichever proves wrong is a one-place fix. | Owner, F12 answer (form); call (where the user id and mailbox name come from) |

## 3. Structure and names

| # | Decision | Decided by |
|---|---|---|
| S1 | Binary: `mailfeed`, with subcommands `serve` (the page plus the feeds over HTTP), `refresh` and `prune`. | Owner, t8 (name), t2 (refresh/prune). `serve` is a call, since the service needs a command to start it. |
| S2 | Package `fastmail` wraps JMAP. It exports the session, the mailbox tree and messages as its own types (`fastmail.Mailbox`, `fastmail.Message`), and no JMAP wire types leave it. | Owner, t8 (name); domain-first-packaging#wrap-external-at-boundary |
| S3 | Package `subscription` owns which mailboxes are selected. For each mailbox that has ever been started, it also owns the output path, the last-check marker and whether the feed is started. | Owner, t8 (name); boundary-communication#single-owner |
| S4 | Package `feed` owns the Atom documents in an output folder: their entries, the archive chain and prune's split into weeks. It imports neither `fastmail` nor `subscription`. | Call: domain-first-packaging#identify-domains and #name-for-domain. "Feed" is the business noun, and no other name competed. |
| S5 | Package `mirror` coordinates. Its operations are saving a selection (and starting feeds), refreshing, and pruning. It is the only package that imports `fastmail`, `subscription` and `feed`, and it converts `fastmail.Message` to `feed.Entry`. | Owner, t8 (name); domain-first-packaging#no-sibling-domain-imports |
| S6 | HTTP handlers, page templates, flags and wiring live in `cmd/mailfeed`. There is no `web` or `http` package. | Call: domain-first-packaging#identify-domains. The page delivers `mirror`'s operations and is not a domain. |
| S7 | Each package exports only what `mirror` or `cmd/mailfeed` calls today. Tests use `_test` packages and the exports only. | intentionally-public#step-1, #step-2; public-api-surface-testing#step-1 |
| S8 | Configuration: `--output` (published folder), `--state` (subscription state and run lock), `--port` (the bind address is always 127.0.0.1), `--jmap-session-url` (default `https://api.fastmail.com/jmap/session`), and the token from env `FASTMAIL_API_TOKEN`. State lives outside `--output` so it is never published. | Call. P2 requires localhost and serving the output folder; the session URL is ordinary configuration, and it is also how tests point at the stub. |
| S9 | No abstractions or shared helpers ahead of need. Nothing goes into `.bjornstack/patterns.md`. | earned-abstraction#step-2 |
| S10 | Design-doc content: this file keeps feature reasoning only. Implementation reasons go in the code. | say-it-once#step-2, #step-3 |

## 4. Data ownership and partial runs

| # | Decision | Decided by |
|---|---|---|
| O1 | Shared data and its owners: selection and markers belong to `subscription`, the feed files to `feed`, and mail to Fastmail through `fastmail`. Only `mirror` crosses between them, through their exports. | boundary-communication#find-shared-data, #single-owner, #remove-back-doors |
| O2 | One run at a time. Page actions and CLI runs can overlap (P3), so `cmd/mailfeed` holds an exclusive lock file in `--state` around every `mirror` operation. A second run waits for the lock. | Call, from P3 |
| O3 | Every file is written whole: written to a temporary file, then renamed in the same folder. | Call. A reader must never see a half-written feed. |
| O4 | Starting a feed writes `initial-archive.xml`, then `feed.xml`, and records the mailbox as started with its marker last. If a run stops before that last step, the mailbox is not started, and the next save starts it again from scratch. Nothing has been appended yet, so nothing is lost. | Call, from F2 |
| O5 | Refresh appends to `feed.xml` first and advances the marker after. If a run stops between the two, the next run fetches those emails again, and F5's dedupe by id drops them. | Call, from F5 |
| O6 | Prune writes the new archives oldest first, then rewrites `feed.xml`. If a run stops part way, `feed.xml` is unchanged, and running prune again writes the same archives with the same contents. | Call, from F7 |
| O7 | Marker: the newest `receivedAt` the mailbox has seen, plus the ids received at that instant, because JMAP's `after` filter includes the boundary. On start, the marker covers both the unread emails and the newest email in the mailbox, so no email in `initial-archive.xml` is appended again by refresh. | Call, from F5 |
| O8 | The output path is fixed when a feed starts and recorded in `subscription`. A later rename in Fastmail does not move it, because the feed reader is subscribed to that URL. | Call, from P1. Owner may correct. |
| O9 | Mailbox names become folder names through an escaping that never yields `.`, `..`, a `/`, or a name that clashes with `feed.xml`, `initial-archive.xml` or `archive-*.xml`. Two different sibling names never map to one folder. | Call, from F3 |
| O10 | Mailboxes are listed in Fastmail's `sortOrder`, then by name, at each level. | Call. This matches what the owner sees in Fastmail. |

## 5. Time

| # | Decision | Decided by |
|---|---|---|
| T1 | ISO weeks (prune, archive names) are worked out in UTC. No single person's clock is the point, and no zone is decided (P6). | utc-computation#utc-unless-one-zone-matters; owner's closing note |
| T2 | Every instant is turned into UTC where it enters: JMAP `receivedAt`, `updated` read back from feed files, and the clock. No offset is kept. Times are written to feeds as UTC with `Z`, and readers show local time. | utc-computation#convert-to-utc-on-entry, #local-time-only-for-people |
| T3 | `mirror` reads the clock once per operation and passes that instant on. It is used as the added time of every entry in the run and as "now" for prune. No computation reads the clock itself. | time-in-tests#clock-in-coordination-only |
| T4 | Each computation that splits by week converts its inputs to UTC itself and does not trust its callers. | utc-computation#compute-in-its-zone |
| T5 | Week tests use a moment east of UTC (Monday 00:30 at +02:00, still Sunday in UTC) and one west (Sunday 21:00 at −05:00, already Monday in UTC). | utc-computation#test-east-and-west |
| T6 | The Go suite and the Playwright suite each run twice: once with `TZ=Etc/GMT-2` (UTC+2) and once with `TZ=America/New_York` (UTC−5). | utc-computation#run-tests-in-other-zones |

## 6. Input from outside and failures

| # | Decision | Decided by |
|---|---|---|
| I1 | Boundaries: JMAP responses, entering through `fastmail`, and feed files read back from disk, entering through `feed`. | scrub-on-entry#step-1 |
| I2 | Fields acted on are checked in full. Session: API URL and primary mail account id. Mailbox: id and name non-empty; parent id is null or names a listed mailbox, with no cycles; `sortOrder` is a whole number. Message: id and thread id non-empty (both go into the F12 link), `receivedAt` a valid date and time. Subject, sender and preview may be empty, and are shown as "(no subject)" or left out. Feed files read back: valid Atom, with each entry's id and `updated` present and parseable. All other fields are dropped. | scrub-on-entry#step-2, #step-3, #step-5 |
| I3 | Bad records: valid records are saved and the skipped ones are listed, each with every violation it has, up to 20 shown plus a count. For mailboxes, the valid ones are shown on the page and the skipped ones listed. A mailbox whose parent is skipped is skipped too. | Owner, t7 (emails); call to extend t7 to the mailbox list, which is shown, not saved. Cap: scrub-on-entry#step-4 default. |
| I4 | A failure of the system rather than of a record (Fastmail unreachable, token rejected, disk unwritable) stops checking at once and is reported alone. | scrub-on-entry#step-4 |
| I5 | Refresh and prune report per mailbox: one mailbox failing (e.g. deleted in Fastmail, or a corrupt `feed.xml`) does not stop the others. The run report lists each mailbox's outcome, and the CLI exits non-zero if any mailbox failed. | failure-identity#step-4, since the owner acts on each mailbox |
| I6 | No failure identities: every caller only shows the message (on the page, or on stderr with a non-zero exit). | failure-identity#step-1 |
| I7 | `fastmail` turns HTTP and JMAP errors into its own messages and passes on no outside identity. Each layer above adds what it was doing. Messages name the mailbox, path, email id or file involved. | failure-identity#step-3, #step-5 |
| I8 | Feed text is cleaned of characters XML 1.0 forbids, and escaped. | Call. One bad subject must not make a whole feed unreadable. |

## 7. Testing

| # | Decision | Decided by |
|---|---|---|
| X1 | Test layers: unit tests, black-box integration tests, and consumer-side contract tests for JMAP. The owner's "Playwright E2E that must not hit Fastmail" are, in this project's terms, black-box integration tests: the real `mailfeed` binary is driven through the browser and CLI, with Fastmail stubbed. No E2E layer against real Fastmail. Recorded in `.bjornstack/conventions.md` (story 0). | Brief (no Fastmail in tests); testing#layer-by-what-you-verify |
| X2 | JMAP stub: a small HTTP server inside the Playwright suite, started per test on its own port, that answers the session, `Mailbox/get`, `Email/query` and `Email/get` from JSON fixtures in `testdata/jmap/`. Each test picks or edits its own fixtures. The same fixtures feed the Go contract tests of `fastmail` through `httptest`. The fixtures follow RFC 8620/8621 response shapes, with all personal data invented. | Call, as the brief leaves the tool open. testing__black-box-integration#real-inside-stub-outside; testing__contract#step-2 |
| X3 | Isolation: each Playwright test makes its own temporary `--output` and `--state` folders, starts its own `mailfeed serve` and stub on free ports, and runs CLI subcommands against the same folders. No test shares files or ports. | isolated-test-execution#step-1, #step-2; testing__black-box-integration#scope-data-per-test |
| X4 | Budget: one happy and one unhappy black-box test per story's boundary (listed in each story). Everything else is pushed down to unit tests. | testing#budget-each-layer, #push-tests-down; testing__black-box-integration#one-happy-one-unhappy |
| X5 | Outside-in: each story starts with its failing Playwright test, then `mirror` coordinator tests with every collaborator doubled (`fastmail` client, `subscription` store, `feed` folder, clock: four), then computation tests. | testing__outside-in-loop#step-1–#step-3; testing__unit#step-3 |
| X6 | Time in tests: week splitting and prune decisions are computations tested with "now" passed in as data. The black-box prune test seeds the output folder before the service starts with Atom files whose entries were added in 2019, and the service reads the real clock. No clock override exists in the shipped binary. | time-in-tests#how-tests-get-times (1.1, 1.2), #fixed-times-far-from-boundaries, #controlled-clock-as-collaborator |
| X7 | Builders: one entry point package `a` (`a.Message(...)`, `a.Mailbox(...)`, `a.Entry(...)`) with realistic defaults. Each declares its edge cases: an empty subject; no sender; a sender with only an address; a subject with `<`, `&` and a forbidden control character; a non-ASCII subject; mailbox names `a/b`, `..`, `feed.xml`, `archive-2020w01.xml` and a non-ASCII name; a nesting five levels deep; added times on each side of a Monday 00:00 UTC. | test-data-builders#step-1, #step-2, #step-6 |
| X8 | Assertions compare parsed feeds and whole structs (go-cmp), never XML strings. The clock is injected in `mirror` tests. | whole-object-assertion#step-1, #step-2 |
| X9 | Three or more cases of one operation (week splitting, name escaping, scrubbing) are table tests with every field in every case. | parameterized-test-structure#step-1, #step-2 |
| X10 | No compliance suites: no interface has two implementations, and no double is stateful. | compliance-test-suites#step-1 |

## 8. Delivery

| # | Decision | Decided by |
|---|---|---|
| D1 | No feature flags. It is a new service with no consumers, and each story adds a capability nobody depends on yet. | flag-your-changes#step-1; grow-dont-break skip (early prototyping) |
| D2 | Once a feed URL is in the owner's reader, file names and the URL layout (`/feeds/<path>/feed.xml`) are a contract, and later changes are additive. | grow-dont-break#step-1 |
| D3 | **Slice 0 exists**: a new binary, a Playwright harness and a JMAP stub, none of which the codebase has run before. | thin-vertical-slice#needs-slice-zero |
| D4 | The cut: vertical slices along what the owner does (choose, then start), then by trigger (button, CLI) for refresh and prune, and finally the owner's t7 handling of malformed records as its own part. Before story 7, a malformed record fails that mailbox's run with a message (mechanical propagation). Story 2 is near the 500-line mark; it is kept whole because no cut leaves something usable. Button before CLI is a call (the page is what slices 1–2 already use); the owner may swap them. | thin-vertical-slice#one-slice-not-split (case 1: parts and triggers; case 2: user actions), #slice-one-useful-sooner; testing__outside-in-loop#step-5 |
| D5 | Each story is a behavioural change. Any tidy found on the way lands as its own commit first. | tidy-or-change#step-3, #step-4 |

## 9. Stories

Every story's black-box tests run under both zones (T6), with per-test
folders and a stub (X3).

### Story 0: slice 0, the service starts and reaches Fastmail

*Slice 0 (wiring only).*

- `go build ./cmd/mailfeed` produces `mailfeed`. `mailfeed serve --output O --state S --port N` listens on 127.0.0.1:N only.
- With a JMAP session URL from `--jmap-session-url` and a token from `FASTMAIL_API_TOKEN`, `GET /` shows "Connected to Fastmail as `<username>`", from the session response, scrubbed per I2.
- If `FASTMAIL_API_TOKEN` is missing, `serve` exits non-zero with a message naming the variable.
- Playwright harness: per-test stub and service (X2, X3), and an `npm test` that runs the suite under both zones (T6).
- `.bjornstack/conventions.md` records the test layers from X1.
- BB happy: the page shows the stub's username.
- BB unhappy: the stub answers 401, and the page says Fastmail rejected the token, naming the session URL.

### Story 1: choose mailboxes (vertical)

- `GET /` lists every mailbox as nested `<ol>` elements. Each mailbox is an `<li>` with a checkbox and its name, and its children are an `<ol>` inside that `<li>`. Order follows O10.
- "Save" stores the checked set in `subscription` under `--state`. After a reload or a service restart, the same boxes are checked.
- Checkboxes are independent (F1).
- A malformed mailbox list fails the page with a message (I3 arrives in story 7).
- Unit: building the tree from a flat list (`fastmail`), with mailbox edge cases from X7; `subscription` save and load.
- BB happy: a stub with three levels of nesting renders in the right nesting and order. The test checks two boxes, saves, reloads, and sees them still checked.
- BB unhappy: `--state` is read-only. Save shows an error naming the path, and after a reload the earlier selection is still shown.

### Story 2: first save starts the feed (vertical)

- Saving with a newly checked mailbox starts its feed (F2) in the folder given by F3 and O9: `initial-archive.xml` has every unread email as an entry (F11), and `feed.xml` has no entries and `prev-archive` → `initial-archive.xml` (F10).
- If a selected nested mailbox's ancestors aren't selected, they get plain folders.
- The files are served at `/feeds/<path>/…` with `Content-Type: application/atom+xml`.
- The page shows each started mailbox with a link to its `feed.xml` URL.
- Saving again does not touch an already started feed. Unchecking keeps its files and its record (F4).
- Partial runs behave per O3, O4 and O7.
- Each entry's `link rel="alternate"` follows F12. Given the stub's account id `uabcd1234`, mailbox `Inbox`, thread `T1a2b3c4d5e6f7a8` and email `M9f8e7d6c5b4a3210`, the link is `https://app.fastmail.com/mail/Inbox/T1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=abcd1234`. This assumes the `u` value is the account id without its leading `u` (F12).
- Unit: message → entry mapping, Atom writing with entry edge cases (I8), path escaping table (O9), web link building in the `fastmail` contract tests (including a mailbox name with a space and a `/`), and `mirror` save coordination (N+1 over its four collaborators).
- BB happy: the stub has a nested mailbox with 3 unread and 2 read emails. After a save, the test fetches `feed.xml` and `initial-archive.xml` over HTTP and checks the 3 entries (whole parsed entries) and the chain links.
- BB unhappy: the stub fails `Email/query` for that mailbox. No files exist for it, the page shows it as not started with a message naming the mailbox, and a later save with the stub healthy starts it.

### Story 3: refresh button (vertical)

- A "Refresh" button runs refresh for every selected, started mailbox (F5). New emails, read or unread, are appended to `feed.xml` with added time = this run's instant (T3), the marker advances (O5, O7), and duplicates are dropped by id.
- Unchecked mailboxes are skipped (F4). A re-checked mailbox catches up from its marker.
- The page shows a report: entries added per mailbox, and failures per mailbox (I5).
- Unit: `mirror` refresh coordination; dedupe at the marker instant.
- BB happy: after story 2's start, the stub gains 2 new emails (one read). Refresh appends exactly those 2, and a second refresh adds nothing.
- BB unhappy: two mailboxes are selected and one is gone from the stub's `Mailbox/get`. The other is refreshed, and the report names the missing one.

### Story 4: `mailfeed refresh` for cron (vertical)

- `mailfeed refresh --output O --state S` does what the button does and prints the report. It exits 0, or non-zero if any mailbox failed (I5).
- Every `mirror` operation, from both page and CLI, takes the O2 lock in `--state`.
- BB happy: with `serve` running, the test runs the CLI and the page's feed link shows the new entries.
- BB unhappy: with `FASTMAIL_API_TOKEN` unset, the CLI exits non-zero naming the variable, and the files are unchanged.

### Story 5: prune button (vertical)

- A "Prune" button prunes every `feed.xml` under `--output` (F7, F9, F8, O6), using the run's "now" (T3) and UTC weeks (T1, T4).
- The report lists the archives created per feed, and per-feed failures (I5). A corrupt `feed.xml` is reported and left unchanged.
- Unit (table, T5 moments): split by week, including entries in the current week, one past week, two non-adjacent past weeks and the ISO-year edge (`2026-12-31` → `2026w53`, `2027-01-04` → `2027w01`); chain building; idempotent re-run.
- BB happy (X6): the output folder is seeded with `feed.xml` holding entries added in 2019 weeks 10 and 12, plus `initial-archive.xml`. After prune, `archive-2019w10.xml` has `prev-archive` → `initial-archive.xml`, `archive-2019w12.xml` has `prev-archive` → `archive-2019w10.xml`, and `feed.xml` has no entries and `prev-archive` → `archive-2019w12.xml`, all checked over HTTP.
- BB unhappy: one of two seeded feeds is not valid XML. It is reported by path and its bytes are unchanged, and the other feed is pruned.

### Story 6: `mailfeed prune` for cron (vertical)

- `mailfeed prune --output O --state S` does what the button does, prints the report and sets the exit code per I5, under the O2 lock.
- BB happy: the same seeded chain as story 5, done through the CLI.
- BB unhappy: `--output` doesn't exist. The CLI exits non-zero and names the path.

### Story 7: malformed records are skipped and listed (vertical)

- This replaces the mechanical failures of stories 1–3 with I3. Valid mailboxes are shown and valid emails saved, whether at start or at refresh. The page (and the CLI report) lists the skipped ones by id, with every violation in each, showing at most 20 plus "N errors in M records; first 20 shown".
- A skipped email's id is not added to the marker, so if Fastmail later serves it fixed, refresh picks it up.
- Unit (table): `fastmail` scrubbing of every message and mailbox edge case (X7), including a record with two violations listing both.
- BB happy: the stub serves 3 unread emails, one with an empty id and a bad `receivedAt`. `initial-archive.xml` has the 2 valid ones, and the page lists the bad one with both violations.
- BB unhappy: Fastmail becomes unreachable part way through the email fetch. The run reports that alone (I4), with no list of violations, and writes nothing for that mailbox.
