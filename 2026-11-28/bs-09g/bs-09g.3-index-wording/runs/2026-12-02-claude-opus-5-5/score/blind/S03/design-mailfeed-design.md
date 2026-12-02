# mailfeed — design and stories

mailfeed turns the Fastmail folders you choose into Atom feeds that a feed
reader on the same machine can follow. Each feed is chained to its older
archives, as RFC 5005 (Feed Paging and Archiving) describes.

How decisions are cited:

- **Owner (tN)**: the owner's answer to question N in the design interview.
- **Prompt**: the owner's first request.
- **`strategy#step`**: a step in the project's engineering guidance.
- **Fact**: a fact about a standard or a service, with its source named.

The owner may correct any decision that isn't theirs.

---

## Part 1 — Design

### D1. Purpose, users, scope

- **Decision.** One person, the owner, uses mailfeed on their own machine,
  so they can read selected Fastmail folders in a feed reader. The reader
  fetches the feeds from mailfeed over HTTP on localhost.
- **Out of scope:**
  - more than one user, and logins
  - access from other machines
  - marking mail read in Fastmail
  - a built-in scheduler
  - `next-archive` links
  - deleting stored mail data
  - blocking remote images or trackers in email HTML
  - mail moved into a folder with a receive time earlier than the folder's
    checkpoint (see D9)
- **Decided by:** Owner (t1, t2, t4, t5). The out-of-scope list follows from
  those answers.

### D2. Runtime shape

- **Decision.** There is one binary, `mailfeed`, with three commands:
  - `mailfeed serve` runs the web page and the actions, and serves the
    output directory over HTTP.
  - `mailfeed refresh` and `mailfeed prune` send their request to the
    running service and print its report. They do not open the data
    themselves.
- **Process and configuration:**
  - `serve` refuses to listen on an address that isn't loopback, since
    there is no login.
  - It reads the Fastmail token from `FASTMAIL_API_TOKEN` and stops at
    startup, with a message, if the variable is unset.
  - It takes the JMAP session URL as a flag. The default is
    `https://api.fastmail.com/jmap/session`; tests point it at the stub.
- **Decided by:**
  - Commands, localhost only, the env var: Owner (t1, t2).
  - CLI going through the service: `boundary-communication#single-owner`.
    The running service owns the event record and the in-memory state
    built from it. If the CLI wrote the record as well, there would be two
    writers, and the service's state would go stale without it knowing.
  - Refusing non-loopback addresses: from t1. Because there's no login,
    the localhost-only limit has to be enforced, not just used by habit.

### D3. Slice 0

- **Decision.** There is a slice 0. It proves the following and nothing
  else:
  - the binary builds and serves a page;
  - it talks to a JMAP stub;
  - a Playwright test drives it.
- **Decided by:** `thin-vertical-slice#needs-slice-zero`. This is a new
  project, so its process, deploy path and test harness have never run.
  What slice 0 contains is limited by
  `thin-vertical-slice#slice-zero-wires-only`.

### D4. Packages and names

| Package | Owns | Kind |
|---|---|---|
| `cmd/mailfeed` | flags, wiring, the CLI commands | entry point |
| `mailfeed` (module root) | the operations Save, Refresh and Prune, which coordinate the packages below | coordination |
| `fastmail` | talking JMAP to Fastmail, and checking what comes back | edge of the system |
| `subscription` | which folders are followed, the output path of each, how far each has been read, and what each check rejected | domain |
| `feed` | Atom entries and documents, the archive chain, the prune plan, and writing feed files | domain |
| `journal` | the append-only record of events (D6) | foundation |
| `site` | the localhost web page, the action endpoints, and serving the output directory | edge of the system |
| `internal/a` | test data builders (D25) | tests only |
| `internal/jmapstub` | the stub JMAP server (D23) | tests only |

- **Rules:**
  - `subscription` and `feed` never import each other or `fastmail`. The
    `mailfeed` root package converts between them
    (`domain-first-packaging#no-sibling-domain-imports`).
  - `fastmail` turns JMAP JSON into its own types (`fastmail.Mailbox`,
    `fastmail.Email`). No JMAP wire type appears outside it
    (`domain-first-packaging#wrap-external-at-boundary`).
  - Exported names don't repeat the package name, for example
    `feed.Entry`, `feed.Document`, `subscription.Folder` and
    `fastmail.Client`
    (`domain-first-packaging#exports-extend-package-name`).
- **Decided by:**
  - `mailfeed`, `fastmail`, `feed`, `subscription`: Owner (t7).
  - `journal`, `site`, `internal/a`, `internal/jmapstub`: my call, following
    `domain-first-packaging#name-for-domain`.
    - `journal` is the record of what mailfeed did. I chose it over
      `events`, which is the name of what it holds, not of what it is.
    - `site` is the page the owner visits. I chose it over `web` and
      `http`, which name technical roles.
    - The owner may rename any of these four.

### D5. Who owns which data

- **Decision.**

| Data | Owner | Others |
|---|---|---|
| Which folders are followed, their output paths, paused or active | `subscription` | `mailfeed` reads it through `subscription.State` |
| Checkpoint per folder (newest receive time seen) | `subscription` | `mailfeed` reads it to build the refresh query |
| Entries, the document each entry is in, the archive chain | `feed` | `mailfeed` hands it new entries and the prune instant |
| The event record | `journal` | stores and replays opaque, typed records. Each domain defines its own event types. |
| Feed files in the output directory | `feed` (its projector) | `site` only serves the files and never builds them |

- **Decided by:** `boundary-communication#find-shared-data`, `#single-owner`
  and `#explicit-contract`. Each piece of data is changed by one package
  only. `type-where-invariants-enforced` puts each event type in the
  package that applies it.

### D6. Stored events and derived files

- **Decision.** Every change is first stored as an event in
  `<data dir>/journal.jsonl`. Everything else is derived from those events:
  the in-memory state and every file in the output directory.
- **Rules for the journal file:**
  - Each line holds all the events of one write, and is synced to disk
    before anything reacts to it.
  - A last line that was cut off is ignored when reading.
  - At startup, mailfeed replays the journal into memory, then rewrites the
    output files from that state.
  - Deleting the output directory and restarting must give byte-identical
    files. Every timestamp in a feed therefore comes from events, never
    from when the file was written.
- **Where the data lives.** The data directory is separate from the output
  directory, so the journal is never served over HTTP.
- **Mail content is stored in the events.** Events hold the content each
  entry needs, including the HTML body. Fastmail lets the owner delete
  mail, so the journal cannot rely on Fastmail to keep it.
- **No deletion story yet.** None of these stories removes events. When one
  is needed, it will be a tombstone event.
- **Decided by:** `design-for-replay`. Its rationale says the tenet applies
  to small local tools by default:
  - storing before files are written: `#act-only-after-stored`;
  - files as current state that can be rebuilt: rule 4;
  - keeping the content: "Relying on another system", because Fastmail
    mail can be deleted;
  - removal only by tombstone: `#events-unedited-tombstone-removal`.

### D7. The events

| Event | Package | Holds |
|---|---|---|
| `subscription.Subscribed` | subscription | mailbox id, output path, time |
| `subscription.Paused` | subscription | mailbox id, time |
| `subscription.Resumed` | subscription | mailbox id, time |
| `subscription.Checked` | subscription | mailbox id, new checkpoint, rejected emails (id and problems), time |
| `feed.EntriesAdded` | feed | mailbox id, target (`initial` or `current`), entries |
| `feed.WeekArchived` | feed | mailbox id, ISO year and week, entry ids, time |

- **Writes:**
  - The first save of a folder stores `Subscribed`, `EntriesAdded(initial)`
    and `Checked` in one write.
  - A refresh of a folder stores `EntriesAdded(current)` and `Checked` in
    one write.
  - A prune stores every `WeekArchived` for every folder in one write.
- **Decided by:** `design-for-replay`. The events of one action are stored
  in one write (rationale, "Many records at once"), and each event records
  the fact, not the request. Which package owns each event: D5.

### D8. Output folder paths

- **Decision.** A folder's output path is the chain of mailbox names from
  the top of the tree down to it, one directory per level. For example,
  `Newsletters/Tech` becomes `<output>/Newsletters/Tech/`.
- **Rules:**
  - The path is fixed when the folder is first subscribed, and stored in
    `Subscribed`. Renaming the mailbox in Fastmail later does not move its
    files.
  - Each name becomes a path segment as follows:
    - `/` and `\` become `-`;
    - surrounding spaces are trimmed;
    - a name that ends up empty, `.` or `..` becomes `_`.
  - If two folders would end up with the same path, the save is rejected
    and the page names both mailboxes.
  - Parent directories are created even when the parent folder isn't
    selected.
- **Decided by:**
  - Mirroring the tree: Prompt.
  - Fixing the path at subscription: `design-for-replay`, since the event
    holds what was decided at the time.
  - The name rules and the collision check: my call. A mailbox name must
    never escape the output directory.

### D9. Initial fetch, checkpoint, and which clock

- **Decision.** On a folder's first save, mailfeed fetches every unread
  email in it (`notKeyword: $seen`). Those emails go into
  `initial-archive.xml`.
- **The checkpoint:**
  - It is the newest `receivedAt` Fastmail has for that folder, read or
    unread. If the folder is empty, there is no checkpoint yet.
  - A refresh asks for emails in the folder received at or after the
    checkpoint. The JMAP `after` filter includes the boundary, so emails
    already in the folder's feeds are skipped by id.
  - **Fastmail's clock** sets checkpoints and each entry's week.
    **mailfeed's clock** sets only "now" for prune and the times on
    events.
- **Consequence.** An email moved into a folder whose `receivedAt` is
  before the checkpoint is not picked up. This is listed as out of scope
  in D1.
- **Decided by:**
  - Fetching unread on first save: Prompt.
  - "New" meaning arrived since the last check: Owner (t4).
  - Receive time setting the week: Owner (t3).
  - Querying by receive time: my call, from Fact (RFC 8621 §4.4.1, the
    `after` filter, and §5.2, where `Email/changes` may answer
    `cannotCalculateChanges`). A receive-time query keeps working after a
    pause of any length (t5), and it needs no second path for state
    tokens that have expired.

### D10. Refresh, and a run that stops halfway

- **Decision.** A refresh covers every active folder, one at a time. Each
  folder's result is stored in its own write (D7).
- **Failures:**
  - If Fastmail fails partway (it can't be reached, or rejects the token),
    the refresh stops at once.
  - Folders already stored stay stored. The report names the folder that
    failed and the error.
  - Running the refresh again picks up from each folder's checkpoint. No
    entry is duplicated, because ids are skipped (D9).
- **Concurrency.** Save, Refresh and Prune run one at a time inside the
  service. A second request waits for the first to finish.
- **Decided by:**
  - Stopping at once: `scrub-on-entry#step-4`. A failure of the system is
    not a violation in the data.
  - Per-folder writes and safe reruns: `design-for-replay`, so a crash
    leaves only whole facts.
  - One action at a time: my call. There is one writer of the journal
    (D2), and the order of events must match the order of actions.

### D11. Checking what Fastmail returns

- **Decision.** `fastmail` checks every field mailfeed acts on, and drops
  the rest.

| Record | Acted-on fields | Valid when |
|---|---|---|
| Mailbox | `id`, `name`, `parentId` | `id` and `name` are not empty; `parentId` is null or the id of another mailbox in the same list; there are no cycles |
| Email | `id`, `threadId`, `receivedAt`, `subject`, `from`, `preview`, HTML/text body values | `id` and `threadId` are not empty; `receivedAt` is a valid UTC date; the other fields may be empty |

- **Mailbox list.** If any mailbox is invalid, the whole list is rejected.
  The page shows every problem, naming the mailbox id and the field.
- **Emails in a refresh or initial fetch.** Valid emails are added.
  Invalid emails are reported, each one listing all of its problems. They
  are recorded in `Checked`, and the checkpoint moves past them.
  - The report names the emails that were added.
  - It shows at most 20 rejected emails, and says how many there were
    after checking how many. For example: "23 rejected of 140; first 20
    shown".
- **Decided by:**
  - Saving the valid emails: Owner (t6).
  - Field rules: `scrub-on-entry#step-2`, `#step-3` and `#step-5`.
  - The report: `scrub-on-entry#step-4`, including the default cap of 20.
  - Whole-list rejection for mailboxes: the default in
    `scrub-on-entry#step-4`. Nothing from the list is saved, so the
    question of saving valid records doesn't arise.
  - The cap is recorded in `.bjornstack/conventions.md`.

### D12. Atom documents

- **Decision.**
  - **Feed id.** Each folder's documents share the id
    `urn:mailfeed:mailbox:<mailboxId>`.
  - **Feed metadata.** Every document has:
    - a title, which is the folder path;
    - the author `mailfeed`, so that entries without a sender are still
      valid Atom;
    - an `updated` time taken from the newest event that changed the
      document.
  - **Each entry has:**
    - id `urn:mailfeed:email:<emailId>`;
    - title: the subject, or `(no subject)`;
    - `updated` and `published`: `receivedAt`, written in UTC with `Z`;
    - author: the sender's name and email, when there is a sender;
    - `summary`: the preview;
    - `link rel="alternate"`: a link that opens the email in Fastmail;
    - `content type="html"`: the full HTML body. If the email has no HTML,
      the text body is escaped and wrapped in `<pre>`.
  - **Order.** Entries are newest first by `receivedAt`, then by id.
  - **Links:**
    - `feed.xml` has `self` → `feed.xml` and `prev-archive`, both
      relative.
    - Each archive has `current` → `feed.xml`, `prev-archive` when it has
      an older archive, and `<fh:archive/>`.
    - `initial-archive.xml` has no `prev-archive`.
- **Decided by:**
  - Summary and content: Owner (t4).
  - Relative links: Owner (t1).
  - `current`, `fh:archive`: Fact (RFC 5005 §4).
  - `author` and `updated` being required: Fact (RFC 4287 §4.1).
  - Times in UTC: `utc-computation#local-time-only-for-people`, since feed
    readers are programs.
  - **Open fact:** the exact Fastmail web link format. It is built in one
    function in `fastmail`, and the owner confirms in Story 3 that a link
    opens the email.

### D13. Prune and the archive chain

- **Decision.** Prune covers every folder that has feeds, paused ones
  included, and never contacts Fastmail.
- **How it works:**
  - Each entry in `feed.xml` whose ISO week of `receivedAt` is before the
    ISO week of "now" moves out.
  - The moved entries are grouped by week. Each past week gets
    `archive-<ISO year>w<ISO week, two digits>.xml`, for example
    `archive-2026w05.xml`.
  - New archives are chained oldest to newest. The oldest new archive's
    `prev-archive` is what `feed.xml`'s `prev-archive` was, and
    `feed.xml`'s `prev-archive` becomes the newest new archive.
- **Late arrivals.** An entry that arrives late for a week that already
  has an archive goes into that archive. The chain stays the same.
- **Ordering rule.** The checkpoint only moves forward (D9), so a new
  week's archive is always newer than every existing one. Prune checks
  this and fails loudly, storing nothing, if it would ever be broken.
- **Decided by:**
  - One archive per week, chained oldest to newest, the week set by
    receive time: Owner (t3).
  - The chain rewiring: Prompt.
  - Late arrivals joining the existing archive: my call. t3 puts the
    entry in its receive week, and readers already saw it in `feed.xml`
    before it moved.
  - Prune covering paused folders: my call, so that "`feed.xml` holds the
    current week" (Prompt) stays true for every folder.
  - Enforcing the ordering rule: `say-it-once#step-4`.
  - Two-digit weeks: my call, so file names sort by date.

### D14. Time zone for ISO weeks

- **Decision.** ISO weeks are computed in UTC. The week computation
  converts every value to UTC itself, and doesn't trust callers to have
  done it.
- **Decided by:** `utc-computation#utc-unless-one-zone-matters`, which the
  owner deferred to (t3).
  - Which file an entry lands in is read by a feed reader, a program, not
    against anyone's wall clock. A Monday boundary at 00:00 UTC instead
    of local midnight changes nothing anyone reads.
  - If the owner wants their own zone, it becomes an input to the week
    computation (same step).
  - Converting inside the computation:
    `utc-computation#compute-in-its-zone`.

### D15. Reading the clock

- **Decision.** Only the operations in `mailfeed` read the clock, once per
  action, and they convert the result to UTC. They pass that instant to
  `feed`'s prune plan and to event times. No computation reads the clock,
  and no test setting can change "now".
- **Decided by:** `time-in-tests#clock-in-coordination-only`,
  `#controlled-clock-as-collaborator` and
  `utc-computation#convert-to-utc-on-entry`.

### D16. Unchecking and rechecking

- **Decision.**
  - Unchecking a folder stores `Paused`. Refresh skips the folder, and its
    files stay where they are.
  - Checking it again stores `Resumed`. There is no new initial fetch, and
    the next refresh picks up from the stored checkpoint.
  - On the page, a paused folder's box is unchecked.
- **Decided by:** Owner (t5).

### D17. Failure identities

- **Decision.** There is one identity: `subscription.Invalid`. It lists
  each problem with a save and the mailboxes involved, for example a path
  collision (D8) or an unknown mailbox id.
  - The `site` handler responds to it by showing the form again with the
    problems, and status 422.
  - Every other failure gets a message only, naming what failed, the
    values involved and what was expected. This covers Fastmail being
    unreachable, the token being rejected, and a cut-off journal that
    can't be read. The page or the CLI shows it.
  - `fastmail` keeps the HTTP or JMAP error text but does not pass on its
    type.
- **Decided by:**
  - One identity: `failure-identity#step-1`. Only the save handler
    handles a failure differently; every other caller shows it and stops.
  - Keeping the text without the type: `#step-3`.
  - Message content: `#step-5`.
  - Tests check facts, not wording: `#step-6`.

### D18. Public surface

- **Decision.** Each package exports only what another package calls
  today:
  - `feed`: `Entry`, the document and plan types, `Apply`, `PlanPrune`,
    and the writer of the output directory.
  - `subscription`: `State`, `Apply`, `Plan`, and the events.
  - `fastmail`: `Client` and its types.
  - `journal`: `Open`, `Append`, `Replay`.
- **Decided by:** `intentionally-public#step-1`, `#step-2` and `#step-5`.

### D19. Flags

- **Decision.** No feature flags.
- **Decided by:** `flag-your-changes#step-1`. Everything is new, and no
  existing behaviour changes. No slice is cut by layer (D26), so no flag
  is needed to hide one.

### D20. Contracts that must only grow

- **Decision.**
  - Stored events are read again on every startup, so their shape only
    gains fields. A field is never renamed or given a new meaning.
  - Entry and feed ids and archive file names never change, because feed
    readers deduplicate by id and cache archives by URL.
- **Decided by:** `grow-dont-break#step-1` and `#step-4`, and
  `design-for-replay` (rationale, "What this is not").

### D21. Test layers

- **Decision.**
  - **Black box integration tests** use Playwright to drive the page in a
    real browser. They run the real `mailfeed serve` binary with real
    journal and output directories, and a stub in place of Fastmail. The
    owner calls these "E2E". The guidance calls them black box
    integration tests, because end-to-end in the guidance means nothing
    stubbed.
  - **Consumer contract tests** in `fastmail` check the client against
    RFC 8621 fixtures for exactly the calls mailfeed makes: Session,
    `Mailbox/get`, `Email/query`, `Email/get`.
  - **Unit tests** cover everything else.
  - **No test reaches Fastmail.**
  - The chosen layers are recorded in `.bjornstack/conventions.md`.
- **Budget.** Each boundary gets one happy-path and one unhappy-path
  black box test:
  - Save's unhappy path: Fastmail fails during the first save, so nothing
    is saved.
  - Refresh's unhappy path: Fastmail returns one invalid email among
    valid ones.
  - These are the two failures with the largest effect on what the owner
    ends up with.
  - Failures partway through a refresh are covered by `mailfeed`'s
    coordinator tests and the journal tests.
- **Decided by:**
  - Playwright and no Fastmail: Prompt.
  - Naming and layers: `testing#layer-by-what-you-verify`.
  - Contract tests: `testing__contract#step-2`.
  - Budget and choice of unhappy paths:
    `testing__black-box-integration#one-happy-one-unhappy`.
  - Stubbing only what is outside:
    `testing__black-box-integration#real-inside-stub-outside`.

### D22. The JMAP stub and fixtures

- **Decision.** `internal/jmapstub` is a small Go HTTP server.
  - It answers the session URL and the JMAP API from data the test loads.
  - Tests load and change that data through the stub's own `/_stub`
    endpoint, which lets a test add mailboxes and emails and make the
    next call fail.
  - Its response bodies come from the same hand-written RFC 8621 fixtures
    that the contract tests use, so the two can't drift apart.
- **Decided by:**
  - Hand-written fixtures now, captured ones later if needed: Owner (t8).
  - Seeding the stub is not a back door:
    `testing__black-box-integration#real-inside-stub-outside`. The stub
    stands outside the service, so seeding it is not seeding our own
    storage.
  - No compliance suite: `compliance-test-suites#step-1`. The stub's
    answers depend on what the test loads, not on earlier calls from
    mailfeed, which never changes Fastmail. It isn't a stateful double.

### D23. Test isolation

- **Decision.** Each Playwright test starts:
  - its own stub on port 0;
  - its own `mailfeed serve` on port 0, with fresh temporary journal and
    output directories.

  The tests run in parallel. Data for each test comes from factories with
  realistic, fixed values. Mailbox and email ids include the test's name.
- **Decided by:** `isolated-test-execution#step-1`, `#step-2`, `#step-3`
  and `#step-4`. The natural scope is one mailfeed instance.

### D24. Time in tests

- **Decisions and where each comes from:**

| Decision | Decided by |
|---|---|
| Prune and ISO-week decisions are tested as computations, with "now" passed in. | `time-in-tests#how-tests-get-times` (1.1) |
| The Playwright prune test uses emails received in 2019 and 2020, which is far from any week boundary, and the real clock. | `#fixed-times-far-from-boundaries` (1.2) |
| "The current week stays in `feed.xml`" is a unit test, not a Playwright test. | `#fixed-times-far-from-boundaries` (1.2) |
| Week tests include a time east of UTC: `2026-11-30T00:30:00+02:00` is Monday locally and Sunday 2026w48 in UTC. | `utc-computation#test-east-and-west` |
| Week tests include a time west of UTC: `2026-11-29T21:00:00-05:00` is Sunday locally and Monday 2026w49 in UTC. | `utc-computation#test-east-and-west` |
| Week tests cover the ISO year boundary: `2021-01-03T12:00:00Z` is in 2020w53. | `utc-computation#test-east-and-west` |
| `make test` runs the Go suite and the Playwright prune test twice, with `TZ=Europe/Helsinki` and with `TZ=America/New_York`. | `utc-computation#run-tests-in-other-zones` |

### D25. Unit test structure

- **Computation, tested with real values and no doubles:**
  - `feed`: building entries, rendering documents, applying events,
    planning a prune, week naming.
  - `subscription`: applying events, `Plan` (the checked boxes turned
    into Subscribed, Paused and Resumed events), folder paths.
  - `fastmail`: scrubbing.
- **Coordination, tested with a double for every collaborator, N+1 tests
  each:** the `mailfeed` operations Save, Refresh and Prune. Their
  collaborators are the Fastmail client, the journal, the projector and
  the clock.
- **Builders:**
  - `internal/a` provides `a.Email()`, `a.Entry()`, `a.Mailbox()` and
    `a.Subscription()`, each with realistic defaults.
  - Declared edge cases:
    - no subject;
    - no sender;
    - text body only;
    - empty body;
    - `receivedAt` with a non-UTC offset;
    - `receivedAt` in ISO week 53;
    - a mailbox name containing `/`;
    - a mailbox name of `..`.
- **Assertions:**
  - Rendered documents are parsed back and compared as whole structs,
    never as XML strings.
  - Tables are used for week naming, path rules and scrub cases.
- **Decided by:**
  - `testing__unit#step-2` and `#step-3`, and
    `compute-or-coordinate#logic-apart-from-collaborators`.
  - Builders: `test-data-builders#step-1`, `#step-6` and `#step-7`.
  - Assertions: `whole-object-assertion#step-1` and
    `parameterized-test-structure#step-1` and `#step-2`.
  - Tests only through exported names:
    `public-api-surface-testing#step-1`.
  - Writing the outer test first: `testing__outside-in-loop#step-1`.

### D26. How the work is cut

- **Decision.** Slice 0, then eight vertical slices. Each slice follows
  the next thing the owner does: see folders, save, get feeds, refresh,
  see rejections, prune, use the CLI, pause and resume. No slice is cut by
  layer.
- **Why the first save is split.** Saving checkboxes (Story 2) and the
  initial fetch (Story 3) are one user action, but they are cut into two
  slices. Together they would take in the journal, the email fetch,
  scrubbing, Atom rendering and the projector, which is well over 500
  lines. Story 2 already ends at something the owner can see: the boxes
  stay checked and the folders appear.
- **Decided by:** `thin-vertical-slice#one-slice-not-split` (cases 1 and 2)
  and `#slice-one-useful-sooner`.

---

## Part 2 — Stories

Every story also includes:

- Black box tests written first, before the code
  (`testing__outside-in-loop`).
- Unit tests at the layers in D25.
- `make test` green under both time zones (D24).
- Any error message names what failed, the values involved and what was
  expected (D17).

### Story 0 — Slice 0: mailfeed runs and Playwright drives it

**Kind:** slice 0.

**Acceptance criteria:**

1. `go build ./cmd/mailfeed` produces a binary.
2. `mailfeed serve` starts with these flags:
   - `-listen`, default `127.0.0.1:8080`;
   - `-data`;
   - `-output`;
   - `-jmap-session`, default `https://api.fastmail.com/jmap/session`.
3. `-listen 0.0.0.0:8080` makes the binary exit non-zero with a message
   naming the address and saying a loopback address is required.
4. If `FASTMAIL_API_TOKEN` is unset, the binary exits non-zero with a
   message naming the variable.
5. `GET /` fetches the JMAP session with `Authorization: Bearer <token>`
   and shows "Connected as <username from session>".
6. `internal/jmapstub` serves a session fixture and has a `/_stub`
   endpoint for loading data.
7. A Playwright test starts the stub and `mailfeed serve`, each on port 0
   with temporary directories, opens `/`, and sees the stub's username.
8. `make test` runs `go test ./...` and Playwright under
   `TZ=Europe/Helsinki` and under `TZ=America/New_York`.
9. `.bjornstack/conventions.md` records:
   - the test layers adopted: unit, black box integration with Playwright
     and a JMAP stub, consumer contract;
   - no test against real Fastmail;
   - a cap of 20 rejected records shown.

### Story 1 — See my folders, nested

**Kind:** vertical.

**Acceptance criteria:**

1. `GET /` lists every mailbox from `Mailbox/get` as nested `<ol>`
   elements:
   - a child sits in an `<ol>` inside its parent's `<li>`;
   - siblings are ordered by `sortOrder`, then by name;
   - each `<li>` has a checkbox `name="mailbox" value="<id>"` and a label
     showing the name.
2. Playwright: with the stub holding `Inbox`, `Newsletters` and
   `Newsletters/Tech`, the page shows `Tech` inside `Newsletters`'s
   list, with all boxes unchecked.
3. The mailbox list is scrubbed as in D11.
   - An invalid list makes the page show every problem, naming the
     mailbox id and the field, and no tree.
   - Unit tests cover an empty name, an unknown parent, and a cycle.
4. Contract test: the `fastmail` client parses the RFC 8621
   `Mailbox/get` fixture into `fastmail.Mailbox` values. Tests compare
   whole structs.

### Story 2 — Save my choices; folders appear

**Kind:** vertical, cut from Story 3 because together they are too large
to review (D26).

**Acceptance criteria:**

1. The page has a Save button. `POST /subscriptions` takes the checked
   ids.
2. `subscription.Plan` turns the checked ids into `Subscribed` events for
   folders never seen before, with paths as in D8.
3. The events are stored in `<data>/journal.jsonl` in one synced write
   before anything else happens.
4. After the save:
   - the page shows the saved boxes checked;
   - `<output>/<path>/` exists for each one, with parents created.
5. After a restart, the same boxes are checked, because the state comes
   from replaying the journal.
6. A path collision or an unknown id returns 422, and the form is shown
   with each problem naming the mailboxes (`subscription.Invalid`). The
   journal is unchanged.
7. Unit tests:
   - a table of path rules: `/`, `\`, spaces, empty, `.`, `..`, unicode
     kept;
   - the collision case;
   - the journal: a cut-off last line is ignored, and replaying gives the
     events in order.

### Story 3 — First save gives me feeds of my unread mail

**Kind:** vertical.

**Acceptance criteria:**

1. On a folder's first save, mailfeed fetches its unread emails, paging
   through `Email/query` with `inMailbox` and `notKeyword: "$seen"`, then
   `Email/get` with the fields in D11 and the body values.
2. It also reads the folder's newest `receivedAt`. Then it stores
   `Subscribed`, `EntriesAdded(initial)` and `Checked(checkpoint)` in one
   write.
3. Files for the folder:
   - `<output>/<path>/initial-archive.xml` holds one entry per unread
     email, shaped as in D12;
   - `feed.xml` has no entries, with `prev-archive` →
     `initial-archive.xml` and `self` → `feed.xml`.
4. `GET /feeds/<path>/feed.xml` and `/feeds/<path>/initial-archive.xml`
   return the files as `application/atom+xml`. Nothing outside
   `<output>` is served.
5. Playwright happy path:
   - the stub has 2 unread emails and 1 read email in `Newsletters/Tech`;
   - the test checks the box and saves;
   - it fetches both files over HTTP and parses them;
   - `initial-archive.xml` has exactly the 2 unread emails, newest first,
     and `feed.xml` is empty and links to it.
6. Playwright unhappy path: the stub fails `Email/query`.
   - The page shows the error, naming the folder.
   - No box is saved, no files are written, and the journal is unchanged.
7. Rebuild: with the service stopped, deleting `<output>` and restarting
   produces byte-identical files.
8. Unit tests:
   - `feed` rendering is checked by parsing and comparing whole structs,
     using the builder edge cases from D25;
   - Save gets N+1 coordinator tests.
9. The owner opens one entry's `alternate` link and confirms it opens the
   email in Fastmail, which settles the open fact in D12.

### Story 4 — Refresh adds new mail to feed.xml

**Kind:** vertical.

**Acceptance criteria:**

1. The page has a Refresh button, which sends `POST /refresh`.
2. For each active folder, mailfeed queries `inMailbox` and
   `after: <checkpoint>`, skips ids already in the folder's feeds, and
   stores `EntriesAdded(current)` and `Checked(new checkpoint)` in one
   write per folder.
3. `feed.xml` gains the new entries. `initial-archive.xml` is unchanged.
4. The report shows each folder with the subjects of the emails added.
5. Playwright happy path:
   - after Story 3's setup, the test adds 1 email to the stub with a
     `receivedAt` later than the checkpoint, and an unread email received
     before the checkpoint;
   - it clicks Refresh;
   - `feed.xml` contains only the new email.
   - Clicking Refresh again adds nothing.
6. If Fastmail fails on the second of three folders, the refresh stops
   there:
   - the first folder's entries stay;
   - the report names the failed folder;
   - a second refresh completes the rest with no duplicates.

   This is covered by coordinator tests (N+1) and a `mailfeed`-level test
   with the journal, not Playwright (D21).

### Story 5 — Refresh tells me which emails it couldn't use

**Kind:** vertical.

**Acceptance criteria:**

1. Emails that fail the checks in D11 are left out. They are recorded in
   `Checked.rejected` with every problem, and the valid ones in the same
   batch are added.
2. The report shows, per folder:
   - the subjects added;
   - the rejected emails, each with its id and every problem;
   - when more than 20 were rejected, "N rejected of M; first 20 shown".
3. Playwright unhappy path for refresh: the stub returns 2 valid emails
   and 1 without `receivedAt`. Then:
   - `feed.xml` has the 2 valid emails;
   - the page names the rejected email's id and the `receivedAt` field.
4. Unit tests: a table of email scrub cases (missing id, missing threadId,
   a `receivedAt` that won't parse, valid with an empty subject), and the
   cap message at 20 and 21 rejected.

### Story 6 — Prune moves past weeks into chained archives

**Kind:** vertical.

**Acceptance criteria:**

1. The page has a Prune button, which sends `POST /prune`.
2. Prune reads the clock once and converts it to UTC.
   `feed.PlanPrune(entries, prevArchive, existingArchives, now)` returns
   the `WeekArchived` events. All of them are stored in one write.
3. Files:
   - each past week gets `archive-<YYYY>w<WW>.xml` with `<fh:archive/>`,
     `current` → `feed.xml`, and a `prev-archive` as in D13;
   - `feed.xml`'s `prev-archive` points to the newest new archive;
   - the moved entries are gone from `feed.xml`.
4. Late arrivals for a week that already has an archive are added to it,
   and no link changes.
5. If the plan would create an archive older than the newest existing
   one, prune fails with a message naming the folder and both weeks, and
   stores nothing.
6. Playwright, using the real clock and data far from any boundary:
   - `feed.xml` has entries received 2019-06-12 (2019w24) and 2020-03-04
     (2020w10);
   - after Prune, the chain is `feed.xml` → `archive-2020w10.xml` →
     `archive-2019w24.xml` → `initial-archive.xml`, and `feed.xml` is
     empty.
7. Unit tests for `PlanPrune`, with "now" passed in:
   - an entry in the current week stays;
   - an entry from last week moves;
   - the east and west cases and week 53 from D24;
   - joining an existing archive;
   - the ordering failure;
   - no entries means no events.

   Prune gets N+1 coordinator tests.

### Story 7 — Refresh and prune from the command line

**Kind:** vertical.

**Acceptance criteria:**

1. `mailfeed refresh` and `mailfeed prune` take `-addr`, default
   `127.0.0.1:8080`. They send `POST /refresh` and `POST /prune` with
   `Accept: text/plain`, print the plain-text report, and exit 0.
2. If the service reports a failure, the command prints it and exits
   non-zero.
3. If nothing is listening, the command exits non-zero with a message
   naming the address and saying `mailfeed serve` must be running.
4. A black box test runs the built binary against a running service and
   stub, and checks the exit code and that the report names the folder
   and the email added.

### Story 8 — Uncheck to pause, recheck to resume

**Kind:** vertical.

**Acceptance criteria:**

1. Saving with a subscribed folder's box unchecked stores `Paused`:
   - the box shows unchecked;
   - refresh skips the folder;
   - its files stay.
2. Saving with it checked again stores `Resumed`. Nothing is fetched at
   save time, and the next refresh adds mail received since its
   checkpoint, including mail that arrived while it was paused.
3. Prune still prunes paused folders.
4. Playwright: subscribe, pause, add an email to the stub, refresh. Then:
   - `feed.xml` is unchanged;
   - after resuming and refreshing again, it contains the email.
5. Unit test: a `subscription.Plan` table covering new → Subscribed,
   unchecked → Paused, rechecked → Resumed, and unchanged → no event.
