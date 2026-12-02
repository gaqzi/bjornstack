# mailfeed — design and stories

mailfeed turns the Fastmail folders you choose into Atom feeds that you read
in a feed reader. It reads from Fastmail over JMAP and writes static feed files.
nginx serves the files.

Every design choice below says what was decided and who decided it. Some
choices came from your answers in the interview (cited as *Owner, tN*). Others
were settled by a strategy step (cited as `<strategy>#<step id>`), and you can
correct any of those. Your follow-up answers are cited as *Owner, O1* and
*Owner, O2*. No choice is left open.

---

## Part 1 — Design

### 1. Purpose, users, scope

| Decision | Decided by |
|---|---|
| One user, the owner, reads the feeds in a feed reader. The feeds are for reading newsletter-style folders without opening the mail client. | Owner, first prompt and t1 |
| mailfeed only writes files to an output directory. nginx (not part of this project) serves them. mailfeed does not serve feed files. | Owner, t1 |
| The checkbox page has no login. mailfeed refuses to start if `--listen` is not a loopback address (127.0.0.1, ::1, localhost). The code enforces this rule instead of a comment stating it. | Owner, t1. Enforcement: `say-it-once#step-4` |
| mailfeed only reads from Fastmail. It never sets keywords, moves mail or marks mail read. | Owner, t3 |
| **Out of scope:** serving feeds, authentication, multiple users or accounts, any write to Fastmail, deleting output files, moving output when a mailbox is renamed (see §6), and showing email bodies (see §7). | Owner, t1/t3/t4/t5/t6 |

### 2. Process shape and triggers

| Decision | Decided by |
|---|---|
| One Go binary named `mailfeed`, with these subcommands: `serve` (the checkbox page plus a "Refresh now" button), `refresh`, `prune` and `rebuild` (see §5). cron runs `mailfeed refresh` and `mailfeed prune`. | Owner, t2 and t10. `rebuild`: Design for Replay (replay must be possible) |
| Settings: `--listen` (default `127.0.0.1:8080`), `--state-dir`, `--output-dir`, and `FASTMAIL_API_TOKEN` from the environment. `MAILFEED_JMAP_SESSION_URL` defaults to `https://api.fastmail.com/jmap/session`. The tests point it at the fake (§11). It is real configuration that is also used in production, not a test setting. | Call: a credential belongs in the environment, not in flags. The session URL is the one seam the tests need (`testing__black-box-integration#real-inside-stub-outside`) |
| The serve process and a cron-run command can act at the same time. Every command takes an exclusive lock on the state directory and holds it for its whole load → decide → store → write files sequence. A second command waits for the lock instead of failing. | Call: fact (two processes share one store). Single owner of the store: `boundary-communication#single-owner` |
| No feature flags. This is a new project with no existing behaviour to protect. | `flag-your-changes#step-1` |

### 3. Packages and their names

```
cmd/mailfeed/     main: parses flags, wires the parts, uses the real clock
mailfeed (root)   coordinators: subscribe, refresh, prune, rebuild; the HTTP page
fastmail/         JMAP client; checks each response; owns fastmail.Mailbox and fastmail.Message
subscription/     which mailboxes are followed, the path each one got, and the mailbox tree
feed/             feed entries, Atom documents, the archive chain, the prune decision, writing files
journal/          append-only event store (JSON Lines) and its lock
internal/a/       test data builders (test-only)
e2e/              Playwright suite, fake JMAP server, clock-controlled test build (test-only)
```

| Decision | Decided by |
|---|---|
| Domain packages: `subscription`, `journal`, `fastmail` and `feed`. | Owner, t8 and t9 |
| The root package is named `mailfeed`, after the service. It is the coordinating layer: it is the only package that imports `fastmail`, `subscription` and `feed`, and it translates between them. | Owner, t10 (name). Layering: `domain-first-packaging#no-sibling-domain-imports` |
| `fastmail` translates JMAP wire types into its own `Mailbox` and `Message`. No JMAP type appears outside `fastmail`. | `domain-first-packaging#wrap-external-at-boundary` |
| `subscription` and `feed` each define their own input types (`subscription.Mailbox`, `feed.Entry`). The coordinator copies fields from the `fastmail` types into them, which is a trivial copy. Neither package imports `fastmail`. | `domain-first-packaging#type-where-invariants-enforced`, `#no-sibling-domain-imports`; `compute-or-coordinate` rationale ("trivial-transform") |
| `journal` is foundational: it stores opaque typed events and knows no domain. `subscription` and `feed` each define and decode their own events, and both may import `journal`. | `domain-first-packaging#no-sibling-domain-imports` (domains depend on foundational packages) |
| Export names extend the package name: `feed.Entry`, `feed.Archive`, `subscription.Mailbox`, `journal.Event`, `fastmail.Client`. | `domain-first-packaging#exports-extend-package-name` |
| Everything is unexported until a caller in another package needs it. | `intentionally-public#step-1`, `#step-2` |
| The test builders live in `internal/a`, so calls read `a.Message(withSubject("…"))`. | Call: `test-data-builders#step-2` (one entry point). Name taken from that step's example; you can rename it |

### 4. Who owns which data

| Data | Owner | Decided by |
|---|---|---|
| The set of followed mailboxes, the output path each one got, and its subscribed or unsubscribed state | `subscription` | `boundary-communication#single-owner` |
| Each mailbox's entries, which document each entry sits in, and the archive chain | `feed` | `boundary-communication#single-owner` |
| The event log on disk | `journal`. Other packages reach it only through its exported append, read and lock operations. | `boundary-communication#explicit-contract`, `#remove-back-doors` |
| Mail and mailboxes | Fastmail. mailfeed only reads it, through `fastmail`. | Owner, t3 |
| Files in the output directory | `feed` writes them. Nothing reads them back: they are projections (§5). | `boundary-communication#remove-back-doors` |

### 5. Events, replay, and a run that stops halfway

| Decision | Decided by |
|---|---|
| Every change is stored as an event in `<state-dir>/journal.jsonl` before anything acts on it. Each line holds the events stored together in one write, and each line is synced to disk before anything reacts to it. A cut-off last line is ignored when the file is read. | Design for Replay (tenet text, "Small systems too") |
| Events: `subscription.subscribed {mailboxId, name, path}`, `subscription.unsubscribed {mailboxId}`, `feed.initial-archive-captured {mailboxId, entries[]}`, `feed.entries-added {mailboxId, entries[]}`, `feed.week-archived {mailboxId, isoYear, isoWeek}`. Every event carries `id` (a sequence number) and `at` (UTC). Each entry holds `emailId, threadId, subject, fromName, fromEmail, receivedAt, preview`. | Design for Replay, tenet rule 1 (events record the fact, not the request) |
| Events keep the entry content (subject, sender, preview), not just the email id. Fastmail does not keep every email findable forever, because you can delete mail. If events held only ids, a rebuild would lose entries. | Design for Replay ("Relying on another system", case 3: the design changes to avoid the loss) |
| The feed files and the in-memory current state are projections, built by applying events in order. Files are rewritten whole and swapped in atomically (write to a temp file, then rename), so nginx never serves a half-written file. `<state-dir>/files.checkpoint` holds the id of the last event whose files were written. On startup, every command first re-renders the mailboxes touched by events after the checkpoint. A crash between storing and writing therefore heals on the next run. | Design for Replay rules 4–5. Atomic write: fact (nginx reads while mailfeed writes) |
| `mailfeed rebuild` regenerates every feed file from the journal. | Design for Replay ("Replay: rebuilding current state") |
| Removal: `mailfeed forget <emailId> --reason "<text>"` stores a tombstone event. A reaction removes the named entries' events from the journal, and the files are re-rendered without them. The tombstone itself stays. | Design for Replay rule 3 ("tombstones … built in from the start") |
| Write units: a save on the page stores all its subscription changes and initial captures in one write. `refresh` and `prune` store one write per mailbox, so if one mailbox fails, the others' work is kept. | Call: `failure-identity#step-4` (the caller acts on each mailbox), Design for Replay ("one write" per input) |
| Event shapes are a stored contract that the code reads again years later. They only grow: fields are added and never renamed or repurposed. | `grow-dont-break#step-1`, `#step-3`; Design for Replay ("What this is not") |

### 6. Mailbox selection

| Decision | Decided by |
|---|---|
| The page lists every Fastmail mailbox as nested `<ol>` elements. Each `<li>` holds a labelled checkbox with the mailbox's name, and child mailboxes sit in a nested `<ol>` inside their parent's `<li>`. Siblings are ordered by Fastmail `sortOrder`, then by name. | First prompt |
| Saving sends the full list of ticked boxes. `subscription` compares it with current state and decides the subscribe and unsubscribe events. This is a pure function. | `compute-or-coordinate`, `testing__unit#step-2` |
| The **first ever** subscription of a mailbox (by mailbox id) fetches all its unread mail. That mail goes into `initial-archive.xml`, and an empty `feed.xml` is created whose `prev-archive` points at `initial-archive.xml`. | First prompt |
| If the fetch for a newly ticked mailbox fails, that mailbox is not subscribed and the page reports why. The other changes in the same save are stored. The fetch only reads, so running it before storing anything has no outside effect. | Call: Design for Replay rule 2. Partial save: same reasoning as §5 write units |
| Unticking stores `unsubscribed`. From then on `refresh` and `prune` skip that mailbox, and its files stay as they are. | Owner, t5 |
| Re-ticking a mailbox that was subscribed before carries on with its existing feed. There is no new initial archive, and it keeps its original path. The next refresh adds any unread mail not yet in the feed, including mail that arrived while it was unticked. | Owner, t5 (and t3 for what refresh adds) |
| A mailbox's output path is its ancestors' names joined with `/`. It is set at first subscription and never changes, even if the mailbox is later renamed or moved in Fastmail. Parent directories are created even if the parent mailbox isn't subscribed. A parent's feed holds only the parent's own mail. | Owner, t6. Parents: first prompt ("mirroring") |
| Each path segment is made safe on entry. Bytes outside `[A-Za-z0-9 ._-]` are percent-encoded, and the names `.` and `..` are encoded whole. If two mailboxes would map to the same path when case is ignored (macOS file systems ignore case), the second subscription is refused and the message names both mailboxes. | `scrub-on-entry#step-3`, `#step-4` |
| A subscribed mailbox that no longer exists in Fastmail appears on the page under "No longer in Fastmail", still checked, so it can be unticked. `refresh` reports it and skips it. | Call: otherwise there would be no way to untick it |
| A POST to the page is rejected unless its `Origin` (or, failing that, its `Host`) is the loopback address mailfeed listens on. Without login, any website open in your browser could otherwise post to localhost. | Call: fact about browsers. Not covered by a strategy |

### 7. Feed content

| Decision | Decided by |
|---|---|
| Each entry has a text `<summary>` holding Fastmail's `preview`, and an `<link rel="alternate">` that opens the email in Fastmail. There is no body. | Owner, t4 |
| The link is built from the template `MAILFEED_MESSAGE_URL`, which defaults to `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}?u={accountId}`. Placeholders: `{mailboxName}`, `{threadId}`, `{emailId}`, `{accountId}`, each URL-escaped as a path segment or query value. | Owner, O2 (default and format). Making it a setting: call, so the tests can set their own value |
| `{mailboxName}` is the name stored in that mailbox's `subscribed` event, not the name Fastmail shows today. This keeps a rebuild byte-identical. The cost: after a rename in Fastmail, links in that feed use the old name. | Call: Design for Replay (a rebuild gives the same state); consistent with Owner, t6 (the path stays) |
| Entry `<id>` is `urn:mailfeed:email:<accountId>:<emailId>`. Feed `<id>` (shared by feed.xml and every archive of that mailbox) is `urn:mailfeed:mailbox:<accountId>:<mailboxId>`. Ids never change, so a feed reader never sees an entry twice. | Call: Atom requires stable ids. `grow-dont-break#step-5` (the reader is an external consumer) |
| `<title>`: the subject, or `(no subject)` if it is empty. `<author>`: the sender's name, else their address, else `Unknown sender`. `<published>` and `<updated>`: `receivedAt` in UTC. Feed `<title>`: the mailbox path. Feed `<updated>`: the `at` of the last event that changed that document, so a rebuild writes identical bytes. | Call: Atom's required elements; Design for Replay (rebuild gives the same state) |
| An email that sits in two subscribed mailboxes appears in both feeds. | Call: each feed mirrors its folder (first prompt) |
| In a document, entries are in the order they were added (oldest capture first), then by `receivedAt`, then by email id. `refresh` appends at the end. | First prompt ("appends") |

### 8. Refresh

| Decision | Decided by |
|---|---|
| "New" means unread (no `$seen` keyword) in the mailbox and not already captured in any of that mailbox's documents. No "last checked" marker is kept. Duplicates are recognised by email id. | Owner, t3 |
| The query is `Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged until complete, followed by `Email/get` for only the properties in §5, in batches of the session's `maxObjectsInGet`. | Call: RFC 8621. `contract` step 2.1 (use only what we need) |
| Refresh covers every subscribed mailbox, one at a time. A failure in one mailbox is reported with that mailbox's path and does not stop the others. `refresh` exits non-zero if any mailbox failed, and the page lists each failure. | `failure-identity#step-4` |
| Running refresh twice in a row adds nothing the second time. | Follows from t3 (deduplication by id) |

### 9. Prune and the archive chain

| Decision | Decided by |
|---|---|
| Prune moves whole ISO weeks. Every entry in `feed.xml` whose week is earlier than the week of "now" moves into `archive-<ISO year>w<ISO week>.xml` (two-digit week, e.g. `archive-2026w07.xml`). There is one file per week, and none is written for an empty week. After a prune, `feed.xml` holds only the current week. | Owner, t7 |
| An entry's week is decided by **when it was added to `feed.xml`** (the `at` of its `entries-added` event), not by its `receivedAt`. You chose that archives never change after they are written (t7). An old unread email moved into a folder today would otherwise belong to a past week whose archive already exists. | Owner, t7 (consequence) |
| When several weeks move in one prune, they are archived oldest first. Each new archive's `prev-archive` is `feed.xml`'s `prev-archive` at that moment, and `feed.xml`'s `prev-archive` then points at the new archive. The first archive therefore points at `initial-archive.xml`. | First prompt |
| Every archive, including `initial-archive.xml`, carries `<fh:archive/>` and `<link rel="current" href="feed.xml"/>`. `feed.xml` is the subscription document, so it carries neither `fh:archive` nor `fh:complete`. No `next-archive` links are written, because adding one would change an archive that has already been written. All hrefs are relative to the mailbox's directory, so mailfeed doesn't need to know nginx's base URL. | RFC 5005. Owner, t7 (archives never change). Relative hrefs: call, t1 (nginx owns the URL) |
| Unsubscribed mailboxes are not pruned. | Owner, t5 ("stop … leave the files") |
| Prune is a pure function: given a mailbox's feed state and "now", it returns the weeks to archive. Running prune twice in a row does nothing the second time. | `compute-or-coordinate`; `time-in-tests#how-tests-get-times` 1.1 |

### 10. Time

| Decision | Decided by |
|---|---|
| Each command reads the clock once, in its coordinator, converts it to UTC, and passes that instant to every computation and every event's `at`. | `time-in-tests#clock-in-coordination-only`, `utc-computation#convert-to-utc-on-entry` |
| ISO weeks are computed in UTC. No single person's clock is the point here: the week only names a file a program reads. You left the zone to the session's rules. | `utc-computation#utc-unless-one-zone-matters`; Owner (zone left open) |
| `receivedAt` is converted to UTC where `fastmail` parses it. mailfeed keeps Fastmail's arrival time (`receivedAt`) as the email's time, and its own capture time (`at`) for prune. No offset is kept, because nobody reads these times on the sender's clock. | `utc-computation#convert-to-utc-on-entry`, `#keep-offset-people-read` |
| All times written to feeds are UTC with a `Z` suffix. | `utc-computation#local-time-only-for-people` |
| The clock enters the app as a collaborator when it is built. The shipped binary always uses the real clock. | `time-in-tests#controlled-clock-as-collaborator` |

### 11. Failures and checking input

| Decision | Decided by |
|---|---|
| No failure identities in this version. Every caller (the page, the CLI under cron) shows or logs the message, and only success versus failure changes what it does. A rejected token, for example, is reported as a message that names the session URL and HTTP status. | `failure-identity#step-1` |
| Messages name what failed, the values involved and what was expected, e.g. ``refresh "Newsletters/Tech" (mailbox M123): Email/get: HTTP 503 from https://api.fastmail.com/jmap/api/``. | `failure-identity#step-5` |
| `fastmail` keeps the outside error's text but passes no JMAP or HTTP error types upward. Each layer above adds what it was doing. | `failure-identity#step-3` |
| `fastmail` checks every response before building domain values. **Mailbox:** `id` and `name` are non-empty, and `parentId` is null or names a mailbox in the same response, with no cycles. **Message:** `id` and `threadId` are non-empty, and `receivedAt` is a valid RFC 3339 instant. `subject`, `from` and `preview` may be empty or missing, and §7 defines what is shown then. All other fields are dropped. Every violation in a response is reported, naming the record and the field, for at most 20 records, and the message says how many were found and how many are shown. A failure of the system (refused connection, HTTP error) stops at once and is not counted as a violation. | `scrub-on-entry#step-2` to `#step-5` |
| When some emails in a mailbox's fetch are invalid, **the valid ones are saved** (in that mailbox's one write) and the invalid ones are reported by email id, each with every field that failed and why. The summary names how many entries were saved and which ids were rejected. A rejected email stores nothing, so it is still unread and not captured, and the next refresh tries it again. A mailbox-level problem (an invalid `Mailbox/get` response) or a system failure still fails that mailbox's whole run. | Owner, O1. Reporting: `scrub-on-entry#step-4` |
| A response that passed the checks is never re-checked deeper in the code. | `scrub-on-entry#step-6` |

### 12. Testing

| Decision | Decided by |
|---|---|
| Your "E2E" tests are **black-box integration tests** as the guidance names them: Playwright drives the real `mailfeed` binary in a browser and checks the files it writes, while Fastmail (outside the service boundary) is a fake. True end-to-end tests against live Fastmail are not adopted. This choice is recorded in `.bjornstack/conventions.md` (slice 0). | Owner (no Fastmail in tests); `testing#layer-by-what-you-verify` |
| **Fake JMAP:** a small Go HTTP server in `e2e/fakejmap` (test-only, never shipped). It serves `/jmap/session` and `/jmap/api` for the methods in §8 from a scenario file the test writes (mailboxes and emails). It has control endpoints: `POST /control/emails` adds an email, and `POST /control/fail` makes the next API call return a given HTTP status. Fixtures are hand-written to the shapes in RFC 8620/8621, not captured from your account, so none of your mail ends up in the repo. | Call: you left the tool open. Privacy of captured mail decides hand-written fixtures |
| `fastmail` has consumer contract tests: given RFC 8621-shaped responses for exactly the calls mailfeed makes, the client produces the expected `fastmail` values or rejections. | `testing__contract#step-2` |
| Each Playwright test starts its own fake JMAP server, using an account id derived from the test name, and its own `mailfeed` with fresh temp state and output dirs on free ports. Tests run in parallel. | `testing__black-box-integration#scope-data-per-test`, `isolated-test-execution#step-1` |
| Playwright test files are grouped by feature: `select-mailboxes`, `initial-archive`, `refresh`, `prune`, `rebuild-and-forget`. Each has one happy path and one unhappy path. | `testing__black-box-integration#organize-by-feature`, `#one-happy-one-unhappy` |
| Prune's black-box test is about time passing (entries added one week, archived the next). It uses `e2e/clockedmailfeed`, a test-only `main` that wires the same app with a clock the test sets through a file named on its command line. The shipped binary has no clock override. The week-boundary decisions themselves are unit-tested with times passed as data. | `time-in-tests#how-tests-get-times` 1.3 and 1.1, `#controlled-clock-as-collaborator` |
| Unit tests: computations (`subscription` decide and tree and path; `feed` render, prune decision and projector; `fastmail` checks) use real values with no doubles. Coordinators in `mailfeed` replace every collaborator with a double and have N+1 tests. | `testing__unit#step-2`, `#step-3` |
| Tests sit outside the package (`package feed_test`) and use exports only. | `public-api-surface-testing#step-1` |
| Feed documents are compared by parsing the XML into a struct and comparing the whole struct, not by comparing strings. | `whole-object-assertion#step-1`, misapplication on serialized comparison |
| Builders in `internal/a` for `fastmail.Message`, `fastmail.Mailbox`, `feed.Entry` and `subscription.Mailbox`. Each has realistic defaults and declared edge cases: empty subject, no sender, sender without a name, empty preview, `receivedAt` at 00:30 on a Monday at UTC+2 and at 21:00 on a Sunday at UTC−5, mailbox names with `/`, `..` and non-ASCII characters, and siblings that differ only by case. | `test-data-builders#step-1`, `#step-6`; `utc-computation#test-east-and-west` |
| Table tests for three or more cases, with every field set in every case. | `parameterized-test-structure#step-1`, `#step-2` |
| The whole suite (Go and Playwright) also runs with `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`. | `utc-computation#run-tests-in-other-zones` |
| `journal` has one implementation. If a stateful in-memory journal double is needed by a second test file, it moves into `internal/a` and a journal compliance suite runs against both implementations. The fake JMAP server cannot share a suite with live Fastmail, which tests must not call, so the contract tests above guard it. | `compliance-test-suites#step-1`, `test-data-builders#step-2` |
| Each story is built outside in: first a failing Playwright test, then coordinator tests, then computation. | `testing__outside-in-loop#step-1` to `#step-4` |

### 13. Slicing

| Decision | Decided by |
|---|---|
| **Slice 0** is needed. mailfeed is a new project, a deploy path that has never run, and its test harness (Playwright plus the fake JMAP server) is new too. Slice 0 only proves the wiring. | `thin-vertical-slice#needs-slice-zero`, `#slice-zero-wires-only` |
| The feature has parts that can be used apart (selection, initial archive, refresh, prune, rebuild/forget), so each becomes its own vertical slice, in the order you'd use them. | `thin-vertical-slice#one-slice-not-split` case 1 |
| Selection is cut by what you do: first **see** your mailboxes (slice 1), then **save** ticks (slice 2), then **get** the initial feeds (slice 3). *Why:* together these cover the JMAP client and its checks, the page, the journal with locking and syncing, and Atom rendering. That is well over 500 lines with tests, too large to review as one slice. | `thin-vertical-slice#one-slice-not-split` case 2, `#slice-one-useful-sooner` |
| Refresh is cut by trigger: the CLI first (cron is the everyday path), then the button. | `thin-vertical-slice#one-slice-not-split` case 1 |
| No horizontal slices. | `thin-vertical-slice#one-slice-not-split` |

### Settled follow-ups

- **O1 — invalid emails in a fetch:** save the valid ones and report the bad ones by id (§11). *Owner, O1.*
- **O2 — Fastmail web link:** `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}?u={accountId}` (§7). *Owner, O2.*

---

## Part 2 — Stories

Each story ends with a passing Playwright test, written first, plus the unit
tests described in §12. Every acceptance criterion that names a file means the
file under `<output-dir>/<mailbox path>/`.

### Slice 0 — mailfeed runs and the harness can drive it (slice 0)

**As** the owner, **I can** start `mailfeed serve` and see a page confirming it reached a JMAP account, **so that** the build, the run and the test harness are proven before any feature work.

Acceptance criteria:
1. `go build ./cmd/mailfeed` produces a `mailfeed` binary. `mailfeed serve --listen 127.0.0.1:<port> --state-dir <d> --output-dir <d>` starts and serves `GET /`.
2. `mailfeed serve --listen 0.0.0.0:8080` exits non-zero without listening, and its message names the address and says a loopback address is required.
3. `GET /` shows "Connected to Fastmail account `<accountId>`", where the account id comes from the JMAP session at `MAILFEED_JMAP_SESSION_URL` fetched with `FASTMAIL_API_TOKEN`.
4. `e2e/fakejmap` serves `/jmap/session` for a scenario file given as an argument. The Playwright fixture starts one fake JMAP server and one mailfeed per test, with temp dirs and free ports, and stops them afterwards.
5. One Playwright test opens `/` and sees the fake's account id.
6. `.bjornstack/conventions.md` exists and records that the project adopts unit, contract (consumer-side, for Fastmail) and black-box integration tests, and not end-to-end tests against live Fastmail.
7. No mailbox listing, journal or feed code is included.

### Slice 1 — See my mailboxes nested (vertical)

**As** the owner, **I can** open the page and see all my Fastmail mailboxes nested as in Fastmail, each with a checkbox, **so that** I can find the folders I want as feeds.

Acceptance criteria:
1. `GET /` lists every mailbox from `Mailbox/get` as nested `<ol>` elements, with child mailboxes in an `<ol>` inside the parent's `<li>`. Siblings are ordered by `sortOrder`, then by name.
2. Each mailbox has `<input type="checkbox" name="mailbox" value="<mailboxId>">` inside a `<label>` holding the mailbox name, so Playwright can find it with `getByLabel(name)`. All boxes are unchecked, and the Save button is not shown yet.
3. `fastmail` checks the `Mailbox/get` response as in §11. A response with an empty name and a dangling `parentId` shows one error on the page that names both records and both fields, and no list.
4. Unit tests: the tree is built from a flat list (table test: roots only, three levels deep, siblings ordered by sortOrder and name). There are contract tests for `Mailbox/get` against RFC 8621-shaped responses.
5. Playwright happy path: a scenario with `Inbox`, `Newsletters`, `Newsletters/Tech` and `Newsletters/Food` shows `Tech` and `Food` inside `Newsletters`' `<ol>`. Unhappy path: the fake answers the session with HTTP 401, and the page shows an error naming the session URL and status 401.

### Slice 2 — Save which mailboxes I follow (vertical)

**As** the owner, **I can** tick or untick mailboxes and press Save, **so that** mailfeed remembers my choice across restarts.

Acceptance criteria:
1. The page shows a Save button. `POST /` with the ticked `mailbox` values stores `subscription.subscribed {mailboxId, name, path}` and `subscription.unsubscribed {mailboxId}` events in `<state-dir>/journal.jsonl`, all in one line, then redirects to `/` with a summary ("Subscribed: Newsletters/Tech. Unsubscribed: none.").
2. `subscription` decides the events from current state and the ticked ids (unit table test: new tick, untick, re-tick of a mailbox subscribed before (keeps its original path), unchanged, unknown mailbox id rejected).
3. Paths follow §6, including the encoding (unit table test over the builder's name edge cases) and refusing a case-insensitive clash with a message naming both mailboxes.
4. After a restart of `mailfeed serve`, the same boxes are checked. Current state comes only from replaying the journal.
5. The journal syncs each line to disk before replying, and ignores a cut-off last line on read (unit test). Commands hold an exclusive lock on the state dir. A second process waits for it instead of failing (unit test using two lock holders).
6. A POST whose `Origin` is not the listening loopback origin gets HTTP 403, and nothing is stored.
7. Subscribed mailboxes missing from Fastmail appear under "No longer in Fastmail", checked.
8. No feed files are written yet, and the page does not say any will be.
9. Playwright happy path: tick `Tech`, save, restart mailfeed, and `Tech` is still checked. Unhappy path: a POST with a foreign `Origin` gets 403, and after a reload nothing is checked.

### Slice 3 — First save creates the feed folders and initial archive (vertical)

**As** the owner, **I can** tick a mailbox for the first time and find `initial-archive.xml` with its unread mail and an empty `feed.xml` in a matching folder, **so that** my reader can subscribe to it.

Acceptance criteria:
1. For each mailbox subscribed for the first time ever, the save fetches unread mail (§8 query) **before** storing. It then stores, in the same line as the `subscribed` event, `feed.initial-archive-captured {mailboxId, entries[]}` with the entry fields from §5.
2. `<output-dir>/<path>/` is created, including directories for parents that aren't subscribed. It contains:
   - `initial-archive.xml`: an Atom feed with one entry per captured email following §7, plus `<fh:archive/>` and `<link rel="current" href="feed.xml"/>`.
   - `feed.xml`: an Atom feed with no entries and `<link rel="prev-archive" href="initial-archive.xml"/>`.
3. A mailbox with no unread mail still gets both files, and its `initial-archive.xml` has no entries.
4. Re-ticking a mailbox that was subscribed before fetches nothing and leaves its files unchanged.
5. If the fetch fails for one newly ticked mailbox, that mailbox is not subscribed and the summary names it with the error. Other changes in the same save are stored and their files written.
6. Files are written atomically (temp then rename) and `files.checkpoint` is updated. If the process is killed after the journal write and before the files are written, the next command writes them (coordinator test with doubles plus a unit test of "mailboxes needing render after checkpoint").
7. Entry links come from `MAILFEED_MESSAGE_URL`, which defaults to `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}?u={accountId}`. `{mailboxName}` is the name from the `subscribed` event, and every value is URL-escaped (unit test: a mailbox named `Tech & Food/Ünï` produces a valid URL).
8. If some fetched emails fail the checks, the valid ones go into `initial-archive.xml`. The summary names the mailbox, the number saved, and each rejected email id with its failing fields. Rejected emails are not captured, so a later refresh can add them to `feed.xml`.
9. Unit tests: rendering, compared as whole parsed structs (table: realistic entry, empty subject → `(no subject)`, no sender → `Unknown sender`, name-less sender → address, empty preview). `receivedAt` from the UTC+2 and UTC−5 edge cases is written in UTC with `Z`. Contract tests for `Email/query` paging and `Email/get` batching, and for the checks in §11. They check that valid and invalid emails are split per email, and that a capped report of 25 bad emails says 25 found and 20 shown.
10. Playwright happy path: the scenario has 2 unread and 1 read emails in `Tech`. After ticking and saving, `Newsletters/Tech/initial-archive.xml` has exactly the 2 unread entries, and `feed.xml` is empty and has a `prev-archive` pointing at `initial-archive.xml`. Unhappy path: the fake fails `Email/query` with 503, the summary names `Newsletters/Tech` and 503, the box is unchecked after reload, and no directory exists.

### Slice 4 — `mailfeed refresh` from cron (vertical)

**As** the owner, **I can** run `mailfeed refresh` from cron, **so that** new unread mail in followed folders appears in each `feed.xml`.

Acceptance criteria:
1. For each subscribed mailbox, the command fetches unread mail not already captured in that mailbox's documents (§8), stores `feed.entries-added` (one line per mailbox) with `at` from the clock reading made once for the run, and re-renders `feed.xml` with the new entries appended at the end.
2. Unsubscribed mailboxes are skipped. Mailboxes missing from Fastmail are reported by path and skipped.
3. One mailbox failing does not stop the others. stdout lists one line per mailbox (`Newsletters/Tech: 2 added`, or the error). The exit status is 0 only if every mailbox succeeded.
4. A second run with no new mail adds nothing and leaves the files byte-identical.
5. Invalid emails are handled as in §11: the valid ones are added, and the mailbox's line reports `Newsletters/Tech: 2 added, 1 rejected` followed by each rejected email id and its failing fields. The exit status is non-zero when any email was rejected, so cron reports it. A rejected email is tried again on the next run.
6. Coordinator tests: N+1 over the fastmail client, journal, subscription/feed state and file writer, with every collaborator doubled.
7. Playwright happy path (test drives the CLI and reads files): subscribe `Tech`, add an unread email through `POST /control/emails`, run `mailfeed refresh`, and `feed.xml` holds exactly that entry while `initial-archive.xml` is unchanged. Unhappy path: two subscribed mailboxes, the fake fails `Tech`'s query, `Food` still gets its new entry, and the exit status is non-zero with `Tech` named.

### Slice 5 — "Refresh now" button (vertical)

**As** the owner, **I can** press "Refresh now" on the page, **so that** I don't have to wait for cron.

Acceptance criteria:
1. The page has a "Refresh now" button. `POST /refresh` (with the same Origin check as slice 2) runs the same coordinator as the CLI and redirects to `/` showing the per-mailbox summary from slice 4.
2. If cron is refreshing at the same time, the button waits for the lock, then runs and adds nothing that was already added.
3. Playwright happy path: add an email to the fake, press the button, and the summary shows `Newsletters/Tech: 1 added` and `feed.xml` has the entry. Unhappy path: the fake returns 401, and the summary shows the error naming status 401.

### Slice 6 — `mailfeed prune` into weekly archives (vertical)

**As** the owner, **I can** run `mailfeed prune` from cron, **so that** `feed.xml` holds only this week's entries and older weeks sit in a chain of archive files.

Acceptance criteria:
1. For each subscribed mailbox, `feed` decides from its state and "now" which ISO weeks (UTC) before the current one have entries in `feed.xml`, grouped by the `at` of each entry's `entries-added` event. The command stores one `feed.week-archived` per week, oldest first, in one line per mailbox.
2. For each archived week W, `archive-<YYYY>w<WW>.xml` is written with that week's entries, `<fh:archive/>`, `<link rel="current" href="feed.xml"/>`, and `<link rel="prev-archive">` set to what `feed.xml`'s `prev-archive` was just before. `feed.xml` then points its `prev-archive` at W's file and no longer holds W's entries.
3. Existing archive files are never rewritten. A second prune in the same week changes nothing.
4. Unsubscribed mailboxes are not pruned.
5. Unit tests (times as data): a table covering no entries; all in the current week; entries in two past weeks (two archives, chained oldest first); Monday 00:30 at UTC+2 (still the previous ISO week in UTC); Sunday 21:00 at UTC−5 (already the next ISO week in UTC); ISO year boundary (`2026-12-31` is in `2026w53`; `2027-01-04` is in `2027w01`).
6. Playwright happy path, using `e2e/clockedmailfeed` with a test-controlled clock: set the clock to Wednesday of 2026w10, subscribe, add one email and refresh, then add a second email and refresh at Wednesday of 2026w11. Set the clock to Wednesday of 2026w12 and prune. `archive-2026w10.xml` → `initial-archive.xml` and `archive-2026w11.xml` → `archive-2026w10.xml`, each with its one entry, and `feed.xml` is empty and points at `archive-2026w11.xml`. Unhappy path: prune when everything is in the current week leaves every file byte-identical and exits 0.

### Slice 7 — Rebuild feeds from the journal (vertical)

**As** the owner, **I can** run `mailfeed rebuild`, **so that** I get every feed file back exactly if the output dir is lost or a rendering bug is fixed.

Acceptance criteria:
1. `mailfeed rebuild` replays the journal from the first event and rewrites every mailbox's files, including unsubscribed ones (their files are left as they last were, not deleted), then sets `files.checkpoint`.
2. It contacts no JMAP endpoint.
3. Playwright happy path: after slices 3, 4 and 6 have produced files, copy the output dir, delete it, and run `rebuild`. Every file is byte-identical to the copy. Unhappy path: a journal whose last line is cut off rebuilds from every complete line and exits 0. A line in the middle that isn't valid JSON exits non-zero and names the line number.

### Slice 8 — Forget an email (vertical)

**As** the owner, **I can** run `mailfeed forget <emailId> --reason "<text>"`, **so that** an entry I don't want kept disappears from every feed and from the journal, with a record of why.

Acceptance criteria:
1. The command stores a tombstone event `{emailId, reason}`. A reaction then removes that email's entry from every stored `initial-archive-captured` and `entries-added` event (rewriting the journal atomically), and re-renders every document that held it. This is the one case where an existing archive file is rewritten, because the removal is what you asked for.
2. The tombstone stays in the journal and holds the email id, the reason and `at`, but none of the removed content.
3. A later `refresh` does not capture that email again, even if it is still unread.
4. Forgetting an id that was never captured exits non-zero, names the id, and stores nothing.
5. Playwright happy path: forget a captured email, after which no file under the output dir contains its id or subject, and `rebuild` gives the same files. Unhappy path: an unknown id behaves as in criterion 4.
