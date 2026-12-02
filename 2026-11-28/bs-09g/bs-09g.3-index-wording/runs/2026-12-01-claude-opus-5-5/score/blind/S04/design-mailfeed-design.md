# mailfeed: Fastmail folders as Atom feeds

Design and stories. Every choice says what was decided and who decided
it: a strategy step (`<strategy>#<step id>`), a tenet, or the owner's
answer (`owner t<N>`, numbered as in the interview).

## Follow-up answers

The owner answered four follow-up questions after the interview. They
are cited as `owner Q<N>`.

- **Q1. Where does a late entry go once its received week has already been archived?**
  Unread mail moved into a folder counts as new (owner t8), so an
  entry can join feed.xml with a received time in a week that is
  already archived. **Answer: option B.** Use the received week unless
  that week is already archived (or is before the first import). In
  that case use the week the entry was added. Archives are created in
  week order and never rewritten. The options turned down were:
  - always the received week, rewriting old archives;
  - always the week the entry was added.
- **Q2. One email in a folder's batch fails validation.**
  **Answer:** save the valid emails and report the bad one.
  Scrub-on-entry#step-4 required the owner to choose.
- **Q3. The Fastmail message URL.** **Answer:** the pattern is
  `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`.
  It comes from the owner's sample URL
  `https://app.fastmail.com/mail/Inbox/Tc1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=a1b2c3d4`.
- **Q4. Names.** **Answer:** `mailfeed` for the binary, the Go module
  and the root package, and `journal` for the event-log package.

## Purpose and scope

| Choice | Decision | Decided by |
|---|---|---|
| What it is for | You read unread newsletters and similar mail from chosen Fastmail folders in your feed reader. | owner t1 |
| Users | One person, the owner. No multi-user features, and the web page has no login. It is bound to `127.0.0.1` by default. | owner t1 |
| How feeds are published | nginx serves the output directory. mailfeed only writes files and never serves feeds itself. | owner t2 |
| Triggers | The CLI subcommands `refresh` and `prune`, scheduled with cron, plus Refresh and Prune buttons on the web page. | owner t3 |
| Unchecking a folder | Updates stop. Existing output files stay in place. | owner t4 |
| Fastmail access | Strictly read-only. The client only calls `Mailbox/get`, `Email/query` and `Email/get`. | owner t5 |
| Credentials | `FASTMAIL_TOKEN` environment variable (API token, Bearer auth). | owner t14 |
| Out of scope | Marking mail read, moving mail, attachments, multiple accounts, serving feeds, choosing the week zone (owner t11 defers it), `next-archive` links. | owner t1, t2, t5, t11; `next-archive` is my call, see Feed format |

## Design choices

They are listed in dependency order: later choices rest on earlier ones.

### 1. Slice 0

**Decision:** there is a slice 0. This is a new project, so it is a
deploy path the codebase has never run. Slice 0 proves the path works
and nothing more: the binary builds, `mailfeed serve` serves a page
showing the Fastmail account it connected to, and the Playwright
harness and fake JMAP server run it.
**Decided by:** thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only.

### 2. Packages and names

**Decision:**

| Package | Owns |
|---|---|
| `mailbox` | The Fastmail/JMAP client. It translates JMAP JSON into `mailbox.Mailbox` (id, name, parent id, sort order) and `mailbox.Message` (id, thread id, received time, subject, from, HTML body, text body). No JMAP type leaves the package. |
| `selection` | Which mailboxes are checked, and the output path each one was given. Events: `selection.Selected`, `selection.Deselected`. |
| `feed` | The Atom format: `feed.Entry`, `feed.Document` and rendering to RFC 4287 + RFC 5005 XML. Knows nothing about mail or weeks. |
| `archive` | One folder's chain: the entries currently in feed.xml, the initial archive, the week archives, the ISO week rule and prune planning. Events: `archive.EntriesAdded`, `archive.WeekArchived`. It also writes the folder's files (the projector, see choice 3). |
| `journal` | The append-only event log file (JSON Lines). It stores opaque typed payloads and knows no domain types. |
| `sync` | Coordination: save selection, refresh, prune. Reads the clock, calls `mailbox`, decides events with the pure functions in `selection`/`archive`, appends them to `journal`, and runs the projectors. Translates `mailbox.Message` into `feed.Entry`. |
| `mailfeed` (root) | The program: CLI parsing, the web page and its handlers. `Run(ctx, args, clock)` is called by `cmd/mailfeed/main.go` with the real clock. |

- **Who decided the names:** the owner chose `mailbox`, `selection`,
  `feed`, `archive` and `sync` (t13), and accepted `journal` and
  `mailfeed` (owner Q4).
- **Note on `sync`:** this is the owner's choice, kept after the clash
  was raised (owner Q4 follow-up). It shadows the
  standard library's `sync` package, so any file that needs both
  imports one of them under an alias.
- **Import direction:** `archive` imports `feed`, because `feed` is the
  format `archive` is built on, so the import points inward. `mailbox`,
  `selection` and `archive` never import each other; only `sync` joins
  them. **Decided by:**
  domain-first-packaging#no-sibling-domain-imports.
- **Type placement:** `mailbox.Message` stays in `mailbox`, and `sync`
  translates it into `feed.Entry`. Third-party and JMAP types stay
  inside `mailbox`. **Decided by:**
  domain-first-packaging#wrap-external-at-boundary and
  #type-where-invariants-enforced.
- **Exported names:** they extend the package name, for example
  `archive.Plan`, `feed.Render`, `journal.Append` and
  `selection.State`. **Decided by:**
  domain-first-packaging#exports-extend-package-name.
- **What is exported:** each package exports only what `sync` or
  `mailfeed` call. **Decided by:** intentionally-public#step-1 and
  #step-5.

### 3. Who owns what (shared data)

| Data | Readers and writers | Owner and contract |
|---|---|---|
| Event log file | Every command and the web server append to it and read it. | `journal`: `Append(events) (seq, error)` and `Read() ([]Record, error)`. Nothing else opens the file. |
| Checked folders | The web page reads them; save writes them; refresh reads them. | `selection`: `State` built only by applying its events. `selection.Changes(state, checkedIDs, mailboxes)` decides the events. |
| Per-folder output files (`feed.xml`, `initial-archive.xml`, `archive-*.xml`) | Refresh and prune both change `feed.xml`. | `archive` is the **only** writer, through its projector, which renders files from `archive.State`. Refresh and prune never touch the files; they only store events. |
| Output directory tree | Save creates folders. | The `archive` projector creates each folder's directory when it applies `selection.Selected`, which `sync` hands it. |

**Decided by:** boundary-communication#single-owner,
#explicit-contract and #remove-back-doors.

The output path is fixed when a folder is selected and recorded in
`selection.Selected`. A later rename in Fastmail does not move the
files. I made this call because the design for replay tenet
requires an event to hold what was decided at the time.

### 4. Event log and what happens when a run stops halfway

**Decision:** an append-only event log, as the owner chose (t12).
Everything else follows the Design for Replay tenet, "small tools":

- **File:** `<state-dir>/journal.jsonl`. Each line is one write, which
  can hold several events with consecutive sequence numbers. Each
  event records `seq`, `at` (UTC, read from the clock once per
  command), `type` and `payload`. The line is fsynced before any
  projector runs. A cut-off last line is ignored when reading.
- **Events:**
  - `selection.Selected{mailboxId, path[]}`
  - `selection.Deselected{mailboxId}`
  - `archive.EntriesAdded{mailboxId, initial bool, entries[]}`: each
    entry is a full `feed.Entry` (email id, thread id, received time,
    title, author, content, content type). Fastmail may later delete
    or expire the mail, so the event keeps everything the feed needs.
    This follows the tenet's "Relying on another system".
  - `archive.WeekArchived{mailboxId, week, entryIds[]}`
  - `journal.Tombstone{seqs[], reason}`: the reader drops the named
    events. No command writes tombstones yet. The tenet asks for them
    from the start.
- **Projection:** the `archive` projector rebuilds a folder's files
  from `archive.State`. Each file is written to a temporary file in the
  same directory and then renamed, so nginx never serves half a file.
  After the files are written it saves `<state-dir>/projector.checkpoint`
  holding the last applied `seq`. At the start of every command, any
  folder touched by events after the checkpoint is rendered again.
- **Stops halfway:**
  - Crash before the event is stored: nothing happened, and the next
    run fetches again.
  - Crash after it is stored: the next command's catch-up writes the
    files.
  - Refresh can be repeated safely because it skips email ids already
    in that folder's events (choice 6).
  - Prune can be repeated safely because it plans from state
    (choice 8).
- **One writer at a time:** every command and every POST holds an
  exclusive `flock` on `<state-dir>/lock` while it reads, decides,
  appends and projects. A cron run that overlaps the web server waits
  for the lock.
- **No general event bus.** There is one log, one file and one loop.

**Decided by:** owner t12 and the design-for-replay tenet (#act-only-after-stored,
#events-unedited-tombstone-removal, "Small tools too", "Relying on
another system"). Using one owner for the log follows
boundary-communication#single-owner. Skipping the general bus follows
the tenet's own note on earned abstraction.

`--state` and `--out` are separate directories, so nginx never serves
the log.

### 5. Data entering from outside

| Input | Fields used | Valid when | On violation |
|---|---|---|---|
| JMAP session | `apiUrl`, primary mail `accountId`, account name | All three present, and `apiUrl` is absolute | The whole command fails. |
| `Mailbox/get` | `id`, `name`, `parentId`, `sortOrder` | Ids are unique, every `parentId` is in the list, and the parents form no cycle | The whole list is rejected and the page shows every problem. A tree can only be used whole. |
| `Email/get` | `id`, `threadId`, `receivedAt`, `subject`, `from`, `htmlBody`/`textBody` + `bodyValues` | `id` is not empty and `receivedAt` parses as RFC 3339 | Per email (owner Q2). Valid emails are saved and invalid ones are reported by id, listing every bad field. |
| Web form (save) | Checked mailbox ids | Every id is in the current `Mailbox/get` list | 400, and the page names each unknown id. Nothing is saved. |

- Every other field is discarded.
- An empty subject becomes the title `(no subject)`.
- The author comes from the first `from` address: its name, or the
  address if it has no name. With no `from`, the entry has no author;
  the feed-level author is the folder name.
- The HTML body is used if present, otherwise the text body (owner t6).
- A mailbox name becomes a directory name by percent-encoding `%`,
  `/`, `\` and NUL, and by encoding the whole names `.` and `..`. This
  keeps the mapping one-to-one.

**Decided by:** scrub-on-entry#step-2 to #step-6, and owner Q2 for the
batch rule.

### 6. What "new since last check" means

**Decision:** every refresh, for each selected folder, runs:

1. `Email/query` with `filter: {inMailbox: id, notKeyword: "$seen"}`
   and `sort: receivedAt asc`. It pages with `position` and
   `limit: 100` until `total` is reached, then calls `Email/get`
   through a back-reference.
2. It keeps the emails whose id is not already in that folder's
   `EntriesAdded` events.

This rule covers both kinds of new mail:

- Mail still unread at refresh time counts (owner t7).
- Unread mail moved into the folder counts too (owner t8).

It also has two side effects:

- An email that was read, then marked unread again, is not added a
  second time.
- Read mail is never added.

The first import after a save uses the same query, with
`initial: true`. A selected folder with no `initial` event yet, for
example because the import after save failed, gets its initial import
on the next refresh. Re-selecting a folder that was unchecked does
not import again: "first save" (from the owner's spec) happens once
per folder.

**Decided by:** owner t7, t8 and the spec. Comparing against our own
events instead of JMAP state tokens comes from the Design for Replay
tenet, "deciding an input again starts with a stored event of its
own". I made that call.

### 7. Clock and zone

- Times are computed in **UTC**: ISO weeks are UTC ISO weeks.
  **Decided by:** owner t11 and utc-computation#utc-unless-one-zone-matters.
  If the owner picks a zone later, the zone becomes an input to
  `archive.Week`, and the reason is written here once.
- `receivedAt` from JMAP is converted to UTC when it is parsed. The
  clock is read once per command or request, converted to UTC, and
  passed down as `now`. **Decided by:**
  utc-computation#convert-to-utc-on-entry and
  time-in-tests#clock-in-coordination-only.
- The received time decides an entry's week (owner t9). The event's
  `at` is the "added" time used by the late-entry rule (owner Q1).
- `archive.Week(t)` converts `t` to UTC itself before it takes the ISO
  week. **Decided by:** utc-computation#compute-in-its-zone.
- `sync` gets the clock as a collaborator (`func() time.Time`). The
  shipped `main` passes `time.Now`, and no shipped code reads a test
  setting for the time. **Decided by:**
  time-in-tests#controlled-clock-as-collaborator.

### 8. Prune rule and archive chain

**Decision** (owner t10 = option a, and owner Q1 = B):

- Each folder has a *floor week*. It starts as the week before the
  week of its initial import. After each `WeekArchived` it becomes
  that week.
- An entry's *target week* is its received week if that week is after
  the floor week. Otherwise it is the week of the event that added the
  entry.
- `archive.Plan(state, now)` takes the entries in feed.xml whose target
  week is before `Week(now)`. It groups them by target week, sorts the
  groups in ascending order, and returns one `WeekArchived` per group.
  If no entry qualifies, it returns nothing, and no event is stored.
- Applying `WeekArchived` creates
  `archive-<ISO year>w<ISO week, 2 digits>.xml`, for example
  `archive-2026w48.xml`. Its `prev-archive` is feed.xml's current
  `prev-archive`. feed.xml's `prev-archive` then becomes the new file.
  Because groups are applied in ascending order, the chain runs:
  feed.xml → newest week → … → oldest week → `initial-archive.xml`.
- feed.xml only ever holds entries whose target week is the current
  week, or later if the received time is in the future.

**Decided by:** owner t9, t10 and Q1, and the owner's spec for the
chaining.

### 9. Feed format

| Item | Decision | Decided by |
|---|---|---|
| Documents | Atom (RFC 4287) with RFC 5005 archive links. | owner's spec |
| Archive documents | Contain `<fh:archive/>` (namespace `http://purl.org/syndication/history/1.0`), `link rel="current" href="feed.xml"`, and `prev-archive` unless the document is `initial-archive.xml`. | owner's spec + RFC 5005 |
| `feed.xml` | `link rel="prev-archive"` pointing to the newest archive, or to `initial-archive.xml`; also `link rel="self" href="feed.xml"`. | owner's spec |
| Link form | Relative file names. | owner t2 |
| `next-archive` | Not written. Writing it would mean rewriting older archives, and choice 4 never rewrites an archive. | my call, following choice 4 |
| Feed id | `urn:uuid:` UUIDv5 of `accountId + "/" + mailboxId`. The same id is used for feed.xml and all its archives, because they are one logical feed. | my call |
| Entry id | `urn:uuid:` UUIDv5 of `accountId + "/" + emailId`. | my call |
| Entry times | `published` and `updated` are both the received time, in UTC with `Z`. | utc-computation#local-time-only-for-people |
| Document `updated` | The `at` of the newest event that changed that document. A rebuild then gives identical bytes. | design-for-replay tenet |
| Entry content | `<content type="html">` holding the escaped HTML body, or `type="text"` holding the text body. | owner t6 |
| Entry link | `link rel="alternate" type="text/html"`, set to `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`. `<mailbox>` is the folder's own name in Fastmail (as `Inbox` is in the sample), escaped as a URL path segment. The pattern is fixed in code, with no flag. | owner t6, Q3 |
| Order | Newest received first. Ties are broken by email id. | my call |

### 10. Program surface

- **Commands:**
  - `mailfeed serve [--addr 127.0.0.1:8080]`
  - `mailfeed refresh`
  - `mailfeed prune`

  All three take `--out DIR`, `--state DIR` and
  `--session-url URL` (default `https://api.fastmail.com/jmap/session`).
  The token comes from `FASTMAIL_TOKEN`.
  `--session-url` is a real endpoint setting, and it is how tests
  point the program at the fake. **Decided by:** owner t3 and t14;
  the flags are my call.
- **Page:** `GET /` shows the mailbox tree.
  - It is built from nested `<ol>` elements (owner spec). Each `<li>`
    holds `<label><input type="checkbox" name="mailbox"
    value="<id>"> <name></label>`, and child mailboxes go in a nested
    `<ol>`.
  - Siblings are ordered by `sortOrder`, then by name.
  - Checking a parent does not check its children.
  - There are three buttons: **Save**, **Refresh** and **Prune**, each
    a POST.
  - After a POST, the page shows its results in a `role="status"`
    region, and its failures in a `role="alert"` region.
- **Failure identities:**
  - `mailbox.ErrUnauthorized` (session answers 401/403) is the only
    one. The page handles it differently from other failures: it
    shows "Fastmail rejected FASTMAIL_TOKEN" and asks you to fix the
    token.
  - All other failures have no identity. Messages name the folder
    path, the mailbox id and the values involved.
  - Refresh reports **one result per folder**, so one folder failing
    does not stop the others. `refresh` and `prune` exit with 1 if any
    folder failed, and print one line per folder.

  **Decided by:** failure-identity#step-1, #step-3, #step-4 and #step-5.

### 11. Testing

| Choice | Decision | Decided by |
|---|---|---|
| Name of the Playwright layer | The owner calls it "E2E". In bjornstack terms it is a **black-box integration** test, because Fastmail is stubbed. No test runs against real Fastmail. `.bjornstack/conventions.md` records that the project adopts unit tests, black-box integration tests (Playwright for the page, Go tests that run the built binary for the CLI) and consumer contract tests for JMAP, and no real end-to-end tests. | owner's spec; testing#layer-by-what-you-verify |
| Stand-in for Fastmail | `test/fakejmap`, a small Go HTTP server. It serves the session, `Mailbox/get`, `Email/query` (with `inMailbox`/`notKeyword` filtering and paging) and `Email/get`, built from a scenario JSON file. The test can replace the scenario between steps, for example to make new mail arrive. Response shapes follow RFC 8620/8621; captured and anonymized Fastmail responses can replace the hand-written ones under `testdata/jmap/`. | owner left the tool to me; testing__black-box-integration#real-inside-stub-outside |
| Contract tests | `mailbox` tests cover exactly the calls and fields in choice 5. One shared suite takes a factory for the server and runs against (a) a replay of the `testdata/jmap/` files and (b) `fakejmap`. If the fake drifts from the recorded shapes, the suite fails. | testing__contract#step-2; compliance-test-suites#step-2, #step-5 |
| Doubles in `sync` unit tests | Stubs that return fixed values, with no state. No compliance suite is needed for them. | compliance-test-suites#step-1 |
| Isolation | Each Playwright test and each CLI test starts its own `fakejmap` with its own scenario, its own mailfeed process on a free port, and its own temporary `--out` and `--state`. Nothing is shared, so tests run in parallel. | isolated-test-execution#step-1; testing__black-box-integration#scope-data-per-test |
| Black-box budget | One happy path and one unhappy path per feature. Tests are grouped by feature (selection, refresh, prune), not by package. | testing__black-box-integration#one-happy-one-unhappy, #organize-by-feature |
| Black-box entry | Tests drive only the page, the CLI and files under `--out`. They never write the journal or import Go packages. | testing__black-box-integration#enter-through-public-interface |
| Testing time passing | Prune's subject is weeks passing, so its black-box test uses `test/cmd/mailfeed-clock`. This test-only `main` calls `mailfeed.Run` with a clock the test moves through `POST /_clock`. That endpoint exists only in this binary, not in the shipped one. Selection and refresh tests use the real binary and fixed dates far from any week boundary. | time-in-tests#how-tests-get-times (1.3), #controlled-clock-as-collaborator, #fixed-times-far-from-boundaries |
| Unit layer | Week, plan, apply and render are computations, tested with real values and no doubles. `sync` coordinators get N+1 tests (one per failing collaborator plus one happy path) with every collaborator doubled: mailbox client, journal, archive projector, clock. | testing#push-tests-down; testing__unit#step-2, #step-3 |
| Assertions | Results are compared whole. Rendered XML is parsed back into `feed.Document` and compared structurally; strings are not compared. | whole-object-assertion#step-1 |
| Tables | Three or more cases of one operation (`Week`, `Plan`, name encoding) go in a parameterized table with named cases. | parameterized-test-structure#step-1, #step-2 |
| Placement | Tests are in `_test` packages and use only exported symbols. | public-api-surface-testing#step-1 |
| Zones | `Week` and `Plan` cases use moments that fall on different dates east and west of UTC. `make test` runs `go test ./...` twice, with `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`. Playwright runs under `TZ=Etc/GMT-2`. | utc-computation#test-east-and-west, #run-tests-in-other-zones |

### 12. Slicing

**Decision:**

| Slice | Type | Why |
|---|---|---|
| Slice 0 | wiring | A new project (choice 1). |
| Slices 1–4 | vertical | Each crosses every layer. |

The owner's request covers four actions the owner takes:

1. choose folders
2. get the initial feeds
3. refresh
4. prune

Refresh and prune are parts that can be used separately (case 1).
Choosing folders and the initial import are one part, but too large
to review together. They add the journal, projection, the tree page,
JMAP email fetching and Atom rendering, well over 500 lines with
tests. So they are cut along what the owner does (case 2): first
choose and save, then the feeds appear.

The CLI and the button for refresh share all their logic, so they stay
one slice. The same goes for prune.

**Decided by:** thin-vertical-slice#one-slice-not-split and
#slice-one-useful-sooner.

---

## Stories

### Slice 0: mailfeed runs and reaches Fastmail (wiring)

You run `mailfeed serve` and the page shows which Fastmail account it
connected to.

Acceptance criteria:
- A Go module `mailfeed` exists with `cmd/mailfeed/main.go` calling `mailfeed.Run(ctx, os.Args[1:], time.Now)`.
- `mailfeed serve --addr ADDR --session-url URL` with `FASTMAIL_TOKEN`
  set:
  - fetches the JMAP session with `Authorization: Bearer <token>`;
  - serves `GET /` with an `<h1>` reading `mailfeed`, and the text
    `Connected to Fastmail account <account name>`.
- `mailbox` has `Connect(ctx, sessionURL, token) (Session, error)`. The
  session is scrubbed as in choice 5. JMAP JSON types are unexported.
- `test/fakejmap` serves the session from a scenario file whose path is
  given as a flag. It listens on the address given as a flag, or on a
  free port, which it prints to stdout.
- `e2e/` holds a Playwright (TypeScript) project. A fixture builds both
  binaries once. Per test, it starts `fakejmap` and `mailfeed serve`
  on free ports, with temporary `--out`/`--state`, and stops them
  afterwards.
- A Playwright test loads `/` and sees
  `Connected to Fastmail account Test Account`.
- `.bjornstack/conventions.md` records the test layers from choice 11.
- `make test` runs the Go tests under both TZ values. `make e2e` runs
  Playwright.
- There is no mailbox list, no journal and no feed code.

### Slice 1: choose folders (vertical)

You see every Fastmail folder as a nested checklist, tick some, press
Save, and the choices stay ticked. A matching folder tree appears in
the output directory.

Acceptance criteria:
- `GET /` renders the tree from `Mailbox/get` as described in choice
  10. Ticked boxes match the current `selection.State`.
- **Save** posts the checked ids, and then:
  1. It checks the ids against the current mailbox list (choice 5).
  2. `selection.Changes` computes the `Selected`/`Deselected` events
     needed. It is a pure function and covered by a unit table.
     `Selected` carries the encoded path from the root, for example
     `["Newsletters", "Tech"]`.
  3. `journal.Append` stores and fsyncs them.
  4. The projector creates `<out>/Newsletters/Tech/`.
  5. The page re-renders and shows `Saved: 2 folders selected`.
- Unticking a folder stores `Deselected`. Its directory and files stay
  (owner t4).
- Saving with no changes stores nothing.
- `journal`:
  - It writes JSON Lines as in choice 4.
  - It holds the `flock` on `<state>/lock` per command or request.
  - Reading ignores a truncated last line.
  - Reading drops events named by a `journal.Tombstone`.
  - Unit tests cover: append then read, a truncated last line, and a
    tombstone.
- After a restart, the page shows the same ticks, because state is
  rebuilt from the journal.
- Mailbox names with `/` or `%` and the names `..` are encoded as in
  choice 5. This is covered by a unit table.
- The `Mailbox/get` contract test runs against the recorded fixture and
  against `fakejmap`.
- Playwright happy path:
  - Scenario: `Inbox`, `Newsletters` with child `Tech`, and `Receipts`.
  - Tick `Tech` and `Receipts`, then save.
  - Reload: both are still ticked and `Newsletters` is not.
  - `<out>/Newsletters/Tech` and `<out>/Receipts` exist.
- Playwright unhappy path: the fake answers the session with 401. The
  page shows `Fastmail rejected FASTMAIL_TOKEN` in `role="alert"` and
  no checklist.

### Slice 2: initial feeds on first save (vertical)

When you save a folder for the first time, all its unread mail
appears in `initial-archive.xml`. An empty `feed.xml` points to it, so
your reader can subscribe.

Acceptance criteria:
- After storing `Selected` events, Save runs an initial import for each
  newly selected folder that has no `initial` `EntriesAdded`. This
  uses the query in choice 6, then scrubbing (choice 5), then
  translating `mailbox.Message` into `feed.Entry` in `sync`. It stores
  one `EntriesAdded{initial: true}` per folder, even when there are
  zero entries.
- The projector writes:
  - `<folder>/initial-archive.xml`: all imported entries, with
    `<fh:archive/>` and `link rel="current" href="feed.xml"`, and no
    `prev-archive`.
  - `<folder>/feed.xml`: no entries, with
    `link rel="prev-archive" href="initial-archive.xml"` and
    `link rel="self" href="feed.xml"`.
  - All ids, times, content and links follow choice 9.
- Content uses the HTML body if present, otherwise the text body. Each
  entry's alternate link follows choice 9. For example, for account
  `a1b2c3d4`, folder `Receipts`, thread `Tc1a2b3c4d5e6f7a8` and email
  `M9f8e7d6c5b4a3210`, the link is
  `https://app.fastmail.com/mail/Receipts/Tc1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=a1b2c3d4`.
  A folder named `Read Later` is written as `Read%20Later`.
- Paging: a folder with 250 unread emails in the fake yields 250
  entries.
- An email with an unparseable `receivedAt` is left out (owner Q2). The page lists it by email id and folder path in `role="alert"`,
  and the other emails are saved.
- If the import fails for one folder (for example the fake answers 500
  for `Email/query`), its `Selected` event is still stored, and that
  folder is reported failed with its path. Other folders import
  normally.
- Re-ticking a folder that was unticked does not import it again.
- Unit tests:
  - `feed.Render` round-trip, with the whole document compared.
  - Applying `EntriesAdded` to `archive.State`, with the whole state
    compared.
  - Message-to-entry translation: HTML, text only, no subject, no
    from.
  - `sync` save coordinator, N+1.
  - `Email/query`/`Email/get` contract tests against both factories.
- Playwright happy path:
  - Scenario: `Receipts` holds 2 unread emails received in 2019 and 1
    read email.
  - Save `Receipts`.
  - `initial-archive.xml` parses as Atom and has exactly the 2 unread
    entries, with titles and HTML content matching.
  - `feed.xml` has 0 entries and `prev-archive` = `initial-archive.xml`.
- Playwright unhappy path: the fake fails `Email/query` for `Receipts`.
  The page shows the failure for `Receipts`. `<out>/Receipts/` exists
  with no feed files, and the box stays ticked.

### Slice 3: refresh (vertical)

New unread mail in your selected folders shows up in `feed.xml`. Use
the Refresh button, or `mailfeed refresh` from cron.

Acceptance criteria:
- Refresh runs for each folder that is selected and not deselected:
  - If it has no initial import, it runs the initial import from
    slice 2.
  - Otherwise it runs the query in choice 6, keeps ids not already in
    the folder's events, and stores one `EntriesAdded{initial: false}`
    if there are any.
  - The projector rewrites `feed.xml` with the new entries added.
    `prev-archive` is unchanged.
- Deselected folders are not queried, and their files are untouched.
- Results are reported per folder:
  - The page shows `Receipts: 3 new` / `Tech: no new mail` in
    `role="status"`, and failures in `role="alert"`.
  - The CLI prints the same lines and exits 1 if any folder failed.
- Running refresh twice in a row adds nothing the second time.
- An unread email moved into the folder is added (owner t8). An email
  that was already added and is later marked unread again is not.
- If the command is killed after the journal append and before the
  files are written, the next command's catch-up writes the files.
  This is covered by a unit test of the catch-up decision: given a
  checkpoint and events, which folders get rendered again.
- Unit tests: the `sync` refresh coordinator, N+1, and the new-id
  selection as a parameterized table.
- Playwright happy path:
  - After an initial save of `Receipts`, the scenario is updated:
    1 new unread email and 1 new read email.
  - Click **Refresh**.
  - `feed.xml` holds exactly the new unread entry, and
    `initial-archive.xml` is unchanged.
- Playwright unhappy path:
  - `Tech` and `Receipts` are selected, and the fake fails
    `Email/query` for `Tech` only.
  - Refresh shows `Tech` failed and `Receipts` updated.
- CLI black-box (Go test running the built binary): the same happy
  path through `mailfeed refresh`, with exit code 0 and one line per
  folder.

### Slice 4: prune (vertical)

Last week's entries move out of `feed.xml` into
`archive-<year>w<week>.xml`. `feed.xml` keeps only this week, and
your reader can still page back through the chain. Use the Prune
button, or `mailfeed prune` from cron.

Acceptance criteria:
- `archive.Week(t)` returns the UTC ISO year and week, as in choice 7.
  Table cases:
  - `2026-12-28T00:30:00+02:00` gives 2026w52, because it is still
    Sunday in UTC.
  - `2026-12-27T21:00:00-05:00` gives 2026w53, because it is already
    Monday in UTC.
  - `2027-01-01T12:00:00Z` gives 2026w53.
  - `2026-01-01T00:00:00Z` gives 2026w01.
- `archive.Plan(state, now)` follows choice 8 (owner Q1). Table cases
  (now passed in, no clock):
  - Empty feed: no events.
  - All entries in the current week: no events.
  - Entries spanning three past weeks: three events in ascending order.
  - An entry received in the future stays.
  - A late entry whose received week is at or before the floor week
    goes to its added week.
  - An entry received before the initial import's week but added
    later goes to its added week.
- Applying `WeekArchived` creates the archive file with `<fh:archive/>`,
  `current` → `feed.xml`, and `prev-archive` → feed.xml's previous
  `prev-archive`. feed.xml's `prev-archive` then becomes the new file,
  and its entries leave feed.xml. This is covered by unit tests that
  apply three weeks in order and compare the whole chain.
- **Prune** (button) and `mailfeed prune` both:
  - store all of one folder's `WeekArchived` events in one append;
  - report per folder, for example
    `Receipts: archived 2026w48 (4), 2026w49 (2)` or
    `Receipts: nothing to prune`;
  - with the CLI, exit 1 on any failure.
- Prune never calls Fastmail.
- Running prune twice in a row stores nothing the second time.
- Playwright happy path, using `test/cmd/mailfeed-clock` (choice 11):
  1. Set the clock to `2026-11-25T12:00:00Z` (2026w48).
  2. Save `Receipts`. The scenario has no unread mail, so
     `initial-archive.xml` is empty.
  3. Add an unread email received `2026-11-24T09:00:00Z`, then click
     Refresh.
  4. Move the clock to `2026-12-02T12:00:00Z` (2026w49). Add an unread
     email received `2026-12-01T09:00:00Z`, then click Refresh.
  5. Click Prune.
  6. Check:
     - `archive-2026w48.xml` holds the first email and its
       `prev-archive` is `initial-archive.xml`;
     - `feed.xml` holds only the second email and its `prev-archive`
       is `archive-2026w48.xml`.
  7. Move the clock to `2026-12-09T12:00:00Z` and click Prune.
  8. Check that `archive-2026w49.xml` has `prev-archive` →
     `archive-2026w48.xml`, and `feed.xml` → `archive-2026w49.xml`
     with no entries.
- Playwright unhappy path:
  - `--out` for `Receipts` is made read-only before Prune.
  - The page shows the write failure with the file path in
    `role="alert"`.
  - After write access is restored, the next command's catch-up writes
    the archive. The `WeekArchived` event was already stored, so the
    chain ends up the same as in the happy path.
- `mailfeed-clock` is built only by the e2e fixture. `cmd/mailfeed` has
  no clock flag, environment variable or endpoint.
