# mailfeed: Fastmail folders as archived Atom feeds

## Purpose and scope

The owner reads unread mail from chosen Fastmail folders in a feed reader. A
Go service connects to Fastmail over JMAP and shows every mailbox on a
localhost page, nested, each with a checkbox. It writes one Atom feed per
chosen folder into an output directory that mirrors the folder tree, and
serves that directory over HTTP. The feeds are paged and archived as in
RFC 5005 (Feed Paging and Archiving).

- **User:** the owner only, with a feed reader on the same machine. (Owner, Q1)
- **In scope:**
  - The mailbox page with checkboxes and Save.
  - The initial archive of unread mail.
  - `refresh` and `prune`, each as a CLI subcommand for cron and as a button on the page.
  - `rebuild`, which regenerates all feed files from the event log.
  - Serving the output directory.
- **Out of scope:**
  - Email bodies. (Owner, Q3)
  - Following mailbox renames. (Owner, Q7)
  - Marking mail as read, or any other write to Fastmail.
  - Login and access from other machines. (Owner, Q1)
  - Deleting files when a folder is unchecked. (Owner, Q6)

The name `mailfeed`, for the module and the binary, was chosen in this design
and the owner accepted it on review.

**Owner review:** the owner accepted these calls as written:
- the names `mailfeed`, `mailbox` and `eventlog` (D5)
- refresh by JMAP change tracking (D11)
- rejecting a whole response that has an invalid record (D7)
- zero-padded week numbers (D9)

---

## Design choices

Choices are listed so that each one comes after the choices it depends on. Each
one says what was decided and who decided it, either as a strategy step
(`<strategy>#<step id>`) or as an owner answer (Q1–Q12 from the interview).

### D1. How the feeds are reached and linked
**Decided:**
- `mailfeed serve` binds to `127.0.0.1` only, has no login, and serves the
  output directory under `/feeds/`.
- Every link between feed documents is relative (`feed.xml`,
  `archive-2026w48.xml`, `initial-archive.xml`), so the base URL never
  matters.

**Decided by:** Owner, Q1.

### D2. How refresh and prune are triggered, and overlap
**Decided:**
- `mailfeed refresh` and `mailfeed prune` are CLI subcommands for cron.
- The page has Refresh and Prune buttons that run the same code.
- Writes never overlap. Any run that writes holds an exclusive lock on the data
  directory.
- A run that cannot get the lock fails at once and changes nothing. It does
  not wait.

**Decided by:**
- Triggers and the lock: Owner, Q2.
- Failing rather than waiting is a call: cron runs again on its next tick, and
  a button press should answer straight away.

### D3. Recording history: an event log
**Decided:**
- All changes are stored as events in an append-only JSON Lines file,
  `<data>/events.jsonl`.
- Each line holds the events stored in one write, and is fsynced before
  anything acts on it.
- A cut-off last line is ignored when the file is read.
- Every command rebuilds the current state in memory by applying the log from
  the start. This is the projector.
- The XML files are derived output. They are re-rendered from the projected
  state and never edited in place.

**Decided by:**
- Keeping the log: Owner, Q8 ("I want to be able to rebuild and trace").
- The file layout follows the small-tool shape in the Design for Replay tenet.

**Inputs that live in Fastmail:** the mail stays in Fastmail. Each event keeps
only what its entry needs (subject, sender, received time, preview, ids), so
the feeds can be rebuilt even after mail is deleted in Fastmail.

**Renderer as a reaction:** the renderer rewrites whole files from the full
projected state. A crash between storing events and rendering leaves files
that are out of date. The next command, or `rebuild`, makes them correct
again, so the renderer needs no checkpoint of its own.

### D4. The data directory and the output directory are separate
**Decided:**
- `-data <dir>` holds `events.jsonl` and the lock file.
- `-out <dir>` holds only the feed tree, which is served over HTTP.
- Both flags are required.

**Decided by:** Call. The output directory is served over HTTP, and the log and
the lock must not be. This keeps the files that are served and the files that
are not in separate directories (boundary-communication#remove-back-doors).

### D5. Packages and their names
**Decided:**

| Package | Owns | Name decided by |
|---|---|---|
| `jmap` | Talking to Fastmail over JMAP: session, Mailbox/get, Email/query, Email/get, Email/changes. The wire types are private. It returns `mailbox.Mailbox` and `mailbox.Message`. | Owner, Q11 |
| `mailbox` | The mailbox domain: `Mailbox` (ID, Name, ParentID, SortOrder), `Message` (ID, ThreadID, Subject, From, ReceivedAt, Preview), and `Tree` (nesting, order, on-disk path). | Call (see below) |
| `subscription` | Which mailboxes are subscribed, whether a mailbox has ever been subscribed, and each mailbox's refresh cursor. It decides events from a Save, and applies its events to state. | Owner, Q9 |
| `feed` | Feed entries, the pages of each mailbox's feed (initial archive, weekly archives, `feed.xml`), the prune decision, week naming and Atom rendering. | Owner, Q10 |
| `eventlog` | The JSON Lines store: append-and-sync, read, ignoring a cut-off line, and the exclusive lock. | Call (see below) |
| `mailfeed` (module root) | The coordinators `Save`, `Refresh`, `Prune` and `Rebuild`. Each reads the log, decides through the domains, stores events and renders files. | Call (see below) |
| `cmd/mailfeed` | `main`: the subcommands `serve`, `refresh`, `prune` and `rebuild`, and the HTTP handlers (page, buttons, `/feeds/`). | Call (see below) |
| `jmap/jmaptest`, `cmd/jmapstub` | The stub JMAP server for the tests (see D13). | Call (see below) |

**Decided by:**
- `jmap`, `subscription` and `feed` are the owner's names.
- The rest follow domain-first-packaging#identify-domains and
  domain-first-packaging#name-for-domain. These names were not asked, and the
  owner may correct them:
  - **`mailbox`** exists because `subscription`, the page and the coordinators
    all need mailboxes and messages. `jmap` creates and validates them
    (domain-first-packaging#type-where-invariants-enforced). Putting them in
    `jmap` itself would make domains import the Fastmail adapter, and
    domain-first-packaging#wrap-external-at-boundary keeps outside types out of
    domain code.
  - **`eventlog`** is a foundational package that the domains build on, like a
    database driver.
- `subscription` and `feed` never import each other
  (domain-first-packaging#no-sibling-domain-imports). The `mailfeed`
  coordinator turns a `mailbox.Message` into a `feed.Entry`.
- Exports extend the package name instead of repeating it: `feed.Entry`,
  `feed.Page`, `subscription.Set`, `mailbox.Tree`, `eventlog.Log`
  (domain-first-packaging#exports-extend-package-name).

### D6. Who owns which data
**Decided:**
- **Event types:** each domain owns its own.
  - `subscription` owns `subscription.Subscribed{MailboxID, Path, At}`,
    `subscription.Unsubscribed{MailboxID, At}` and
    `subscription.Checked{MailboxID, Cursor, CheckedAt}`.
  - `feed` owns `feed.EntriesAdded{MailboxID, Page, Entries, At}`, where
    `Page` is `initial` or `current`, and
    `feed.Archived{MailboxID, Week, EntryIDs, At}`.
  - `eventlog` owns only the line format: a JSON array of
    `{"type": ..., "data": ...}`. It never reads `data`.
- **Feed files:** `feed` alone decides their content. The `mailfeed`
  coordinators write the bytes `feed` returns, using temp-file-and-rename, and
  never build XML themselves. The HTTP server only reads them.
- **Directory tree:** `mailbox.Tree` computes the path. The path is stored in
  `Subscribed` when the mailbox is first subscribed, and later runs use the
  stored path.
- **Lock:** owned by `eventlog`. `eventlog.OpenWriter` takes it, and
  read-only opens (to render the page) do not.

**Decided by:** boundary-communication#single-owner,
boundary-communication#explicit-contract and
boundary-communication#remove-back-doors. Using the stored path is a
consequence of the owner's Q7 (renames are out of scope).

### D7. Data from Fastmail is checked on entry
**Decided:** `jmap` validates every field the code acts on before it builds a
`mailbox` value. It ignores every other field.

**Mailbox fields:**
- `id`: not empty.
- `name`: not empty.
- `parentId`: either null or the id of a mailbox in the same response.
- `sortOrder`: zero or more.
- The parent links must not form a cycle.

**Email fields:**
- `id`: not empty.
- `threadId`: not empty.
- `receivedAt`: a valid RFC 3339 UTC date.
- `subject`: may be empty. The feed shows `(no subject)`.
- `from`: may be null or empty. The author is shown as `unknown`.
- `preview`: may be empty.

**Errors:**
- Each invalid record is reported with every violation, naming the fields
  involved. At most 20 records are reported.
- A response with any invalid record is rejected as a whole, and nothing from
  it is stored.
- An operational failure (a refused connection, HTTP 401, a JMAP method error)
  is reported as that failure alone, not as violations.

**Decided by:** scrub-on-entry#step-2 through scrub-on-entry#step-6. Rejecting
the whole response is scrub-on-entry#step-4's default. The owner may choose
instead to store the valid records of a response.

### D8. Which clock and which zone
**Decided:**
- Every time is UTC. That includes the ISO week that names an archive and the
  one-week cut-off for prune.
- `receivedAt` (when Fastmail received the message) is the time kept. The
  `Date` header and the `sentAt` property are not used.
- The offsets on incoming times are dropped, because feed readers show times in
  the reader's zone.
- Each command reads the clock once and passes that instant to every decision.
  Event `At` values come from that instant.

**Decided by:**
- utc-computation#utc-unless-one-zone-matters: archive names and cut-offs are
  read by a feed reader, a program. Nobody's day is cut by them. The owner has
  not decided whether a zone of their own should apply. UTC stands until they
  do (owner, review).
- utc-computation#convert-to-utc-on-entry and
  utc-computation#keep-offset-people-read.
- time-in-tests#clock-in-coordination-only.

### D9. What a feed entry is, and how a feed is shaped
**Decided:**

**Entry (Owner, Q3):**
- `title`: the subject, or `(no subject)`.
- `author`: the first sender's `name`, falling back to the email address, plus
  `email`.
- `published` and `updated`: both `receivedAt`.
- `summary type="text"`: the preview.
- `link rel="alternate"`: a link that opens the message in Fastmail.

**Link to Fastmail:**
- The link is built from a template, flag `-fastmail-link`, with the default
  `https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`.
- The default is unverified. The owner keeps it behind the flag and will
  correct it if it differs from real Fastmail URLs (owner, review).
- The template is the only place the link format lives.

**Ids:**
- The entry `id` is `urn:uuid:` followed by a UUIDv5 of
  `(accountId, mailboxId, emailId)`. It is stable and valid, and it is
  per-feed, so the same email in two subscribed folders is a separate entry in
  each.
- The feed `id` is a UUIDv5 of `(accountId, mailboxId)`. All pages of one
  mailbox's feed share it.

**Each mailbox's directory holds:**
- `feed.xml`:
  - `link rel="self" href="feed.xml"`
  - `link rel="prev-archive"` pointing at the newest archive
  - the entries not yet archived
- `initial-archive.xml`:
  - `fh:archive`
  - `link rel="current" href="feed.xml"`
  - `link rel="self"`
  - no `prev-archive`
- `archive-YYYYwWW.xml`:
  - `fh:archive`
  - `link rel="current"` and `link rel="self"`
  - `link rel="prev-archive"` pointing at the archive that was newest before
    it was created
  - The week is zero-padded (`2026w05`) so file names sort. Zero-padding is a
    call, and the owner may correct it.

**Other details:**
- `fh` is `http://purl.org/syndication/history/1.0`.
- The feed `title` is the mailbox path.
- Entries are newest first.
- A page's `updated` is the `At` of the last event that changed that page, so
  `rebuild` gives byte-identical files.

**Decided by:**
- Contents and relative links: Owner, Q1 and Q3.
- Page shapes: from RFC 5005 and the owner's prompt.
- Ids, `updated` and the link template: calls, made so that `rebuild` is
  deterministic (D3).

### D10. Save, the first subscription and re-subscribing
**Decided:**
- **What Save does:** the form posts the ids of every checked mailbox.
  `subscription` compares them with the current state and decides
  `Subscribed` and `Unsubscribed` events.
- **First subscription ever:** only a mailbox that has never been subscribed
  gets the initial fetch.
  - The coordinator asks `jmap` for the unread messages and the Email state, as
    one JMAP request:
    1. `Email/get` with `ids: []`, to read `state` first.
    2. `Email/query` with `inMailbox` and `notKeyword: "$seen"`.
    3. `Email/get` with the needed properties.
  - Query paging uses `position` and `limit`, and `Email/get` batches are no
    larger than the session's `maxObjectsInGet`.
  - Reading the state first means a message that arrives during the fetch shows
    up in the next refresh, and duplicates are dropped by email id (D11).
  - The coordinator then stores one line for that mailbox:
    `Subscribed{Path}`, `EntriesAdded{Page: initial}` and
    `Checked{Cursor: state, CheckedAt: now}`.
  - It then creates the directory and renders `initial-archive.xml` and
    `feed.xml`.
- **Unchecking:** stores `Unsubscribed`. Refresh skips the mailbox, and its
  files stay. (Owner, Q6)
- **Checking again:** stores `Subscribed` with no fetch. The next refresh
  carries on from the stored cursor. (Owner, Q6a)
- **Failures:** each mailbox in a Save is fetched and stored on its own line.
  If one mailbox's fetch fails, the mailboxes stored before it stay stored. The
  page names the mailbox that failed and why, and that mailbox stays
  unchecked.

**Decided by:**
- "First save fetches all unread": Owner's prompt.
- Re-subscribe behaviour: Owner, Q6.
- One line per mailbox: failure-identity#step-4 (the owner acts on each
  mailbox) and the "one write" rule of the Design for Replay tenet.

### D11. What refresh treats as new
**Decided:**
- For each subscribed mailbox, `jmap.Client.NewSince(mailboxID, cursor,
  checkedAt)` returns the messages now in that mailbox that were created or
  changed since `cursor`. That covers both new arrivals and messages moved in.
  It works by:
  1. Calling `Email/changes` from `cursor`, following `hasMoreChanges`.
  2. Calling `Email/get` on the `created` and `updated` ids, with
     `mailboxIds`.
  3. Keeping the ids that are in this mailbox.
- Read or unread does not matter. (Owner, Q4)
- `feed` drops every message whose entry id is already on any page of that
  mailbox's feed. The rest go to `feed.xml`. (Owner, Q4: "counts as new if it
  wasn't in the feed before")
- One line per mailbox: `EntriesAdded{Page: current}` and
  `Checked{Cursor: newState, CheckedAt: now}`. `Checked` is stored even when
  nothing is new.
- **When the cursor is too old:** if Fastmail answers `cannotCalculateChanges`,
  `jmap` falls back by itself to `Email/query` with `inMailbox` and
  `after: checkedAt`.
  - This fallback misses old messages that were moved in while the cursor was
    too old. It logs that it fell back.
  - The fallback stays inside `jmap`, so the coordinator never branches on a
    JMAP error.
- **Failures:** a failure for one mailbox is reported naming that mailbox, and
  the other mailboxes still refresh. The CLI exits with a non-zero status if
  any mailbox failed.

**Decided by:**
- Semantics: Owner, Q4.
- Using a state cursor rather than received time: a call. Received time cannot
  see an old message moved in, which Q4 counts as new.
- Fallback inside `jmap`: failure-identity#step-3 ("Bad: a coordinator switches
  on its collaborators' failures").
- One failure per mailbox: failure-identity#step-4.

### D12. Prune
**Decided:**
- **What is pruned:** for each mailbox with entries in `feed.xml`, prune takes
  the entries with `now - receivedAt > 7×24h`.
- **Grouping:** it groups them by the ISO week of `receivedAt` in UTC (D8), and
  takes the weeks oldest first. (Owner, Q5)
- **For each week:**
  - If `archive-<week>` does not exist yet, it becomes the new newest archive.
    Its `prev-archive` is `feed.xml`'s current `prev-archive`, and `feed.xml`'s
    `prev-archive` moves to it. (Owner's prompt)
  - If `archive-<week>` already exists, the entries are added to it, and the
    chain does not change. (Owner, Q5 (i))
- **Storing:** one `Archived{Week, EntryIDs}` per week, all of one mailbox's
  weeks on one line.
- **Interruption:** a prune that stops partway has either stored a mailbox's
  line or not, and rendering catches up (D3).
- **Overlap:** prune holds the lock like refresh does (D2).

**Decided by:** Owner's prompt and Q5. Taking weeks oldest first is a call, so
that the chain from `feed.xml` backwards meets the newer weeks first.

**Consequences the owner should know** (they follow from Q4 and Q5 and are not
changed here):
1. An old message moved into a folder is added to `feed.xml`, and the next
   prune moves it straight out again. If prune runs before the feed reader
   polls, the reader sees it only in an archive.
2. Adding entries to an archive that already exists (Q5 (i)) changes a document
   that RFC 5005 treats as fixed. Readers that cached that archive will not
   see the added entries.
3. A message moved in that is much older than the newest archive creates or
   adds to an old week's archive. Under "new archive becomes newest", the chain
   is then not in date order. That is valid in RFC 5005, because readers walk
   the whole chain.

### D13. How it is tested
**Decided:** the project uses three test layers:
1. Unit tests.
2. Black-box integration tests in Playwright. These are what the owner calls
   "E2E". In this guidance's terms they are black-box integration tests,
   because Fastmail is stubbed.
3. Consumer-side contract tests for JMAP.

There are no end-to-end tests against real Fastmail. This choice is recorded in
`.bjornstack/conventions.md`.

**Decided by:**
- testing#layer-by-what-you-verify.
- Contract tests: Owner, Q12.
- No real Fastmail: Owner's prompt.

**The stub:**
- `jmap/jmaptest` is a stateful Go stub of the JMAP calls we use. It loads a
  JSON scenario with mailboxes and emails, each email having `id`,
  `threadId`, `mailboxIds`, `keywords`, `receivedAt`, `subject`, `from` and
  `preview`.
- `cmd/jmapstub` runs it as a process for Playwright.
- The stub requires `Authorization: Bearer test-token`, and answers 401
  otherwise.
- It has control endpoints, under `/_stub/`, for adding or moving emails, for
  failing calls for one mailbox, for answering `cannotCalculateChanges`, and
  for holding a call until it is released.
- The scenarios are written by hand from RFC 8620 and RFC 8621. Nothing is
  captured from the owner's account, so no private mail enters the repository.
- **Decided by:** a call within the room the owner left ("let the agent
  choose"), and testing__black-box-integration#real-inside-stub-outside.

**Black-box tests (Playwright, `e2e/`):**
- Each test starts its own stub and its own `mailfeed serve` on free ports, with
  temporary `-data` and `-out` directories
  (testing__black-box-integration#scope-data-per-test).
- `-jmap-session` points at the stub, and `FASTMAIL_API_TOKEN=test-token`.
- Files are grouped by feature (testing__black-box-integration#organize-by-feature):
  - `subscribe.spec.ts`
  - `refresh.spec.ts`
  - `prune.spec.ts`
  - `rebuild.spec.ts`
- Each feature has one happy path and one unhappy path
  (testing__black-box-integration#one-happy-one-unhappy).
- Tests reach the system only through the page, `/feeds/`, the CLI, and the
  stub's control endpoints (testing__black-box-integration#enter-through-public-interface).
- **Times in black-box tests:** fixed `receivedAt` values far from every
  boundary, with the real clock. Old messages are from 2019, and recent ones
  are from 2090 (time-in-tests#how-tests-get-times, case 2, and
  time-in-tests#fixed-times-far-from-boundaries). No clock override exists in
  the shipped binary (time-in-tests#controlled-clock-as-collaborator).

**Contract tests (`jmap` package):**
- They run against `jmaptest` and cover only the calls and fields we use:
  - session discovery (`apiUrl`, `primaryAccounts`, `maxObjectsInGet`)
  - Mailbox/get
  - Email/query with `inMailbox`, `notKeyword` and `after`, plus paging
  - Email/get with our properties
  - Email/changes with `hasMoreChanges`, and `cannotCalculateChanges`
- **Decided by:** testing__contract#step-2.

**Unit tests:**
- **Computation, with real values and no doubles** (testing__unit#step-2):
  - `feed`: rendering, the chain, the prune decision, week naming and dropping
    duplicates.
  - `subscription`: the decisions on a Save, and applying events.
  - `mailbox.Tree`: order and path.
  - The `jmap` validation.
- **Coordinators, with every collaborator replaced by a double and N+1 tests**
  (testing__unit#step-3):
  - The `mailfeed` coordinators. Their collaborators are the log, the mail
    source, the page writer and the clock: four.
  - The lock is not a fifth collaborator. `cmd` opens the log for writing,
    which takes the lock.
- **Week naming tests** run on both sides of UTC
  (utc-computation#test-east-and-west):
  - `2027-01-04T00:30:00+02:00` is `2026w53`. It is Monday locally and still
    Sunday 3 January in UTC.
  - `2027-01-03T23:30:00-05:00` is `2027w01`. It is Sunday locally and already
    Monday in UTC.
  - `2026-12-31T12:00:00Z` is `2026w53`.
- **Machine zones:** the Go suite runs twice, under `TZ=Etc/GMT-2` and
  `TZ=Etc/GMT+5` (utc-computation#run-tests-in-other-zones).
- **First test:** each story starts from a failing black-box test
  (testing#start-from-walking-skeleton). Cases that vary by input go down to
  unit tests (testing#push-tests-down).

### D14. Errors that callers compare
**Decided:**
- Only one failure gets an identity: `eventlog.ErrLocked`. The button handlers
  answer it with HTTP 409 and the message "another run is in progress"
  (failure-identity#step-1).
- All other failures are wrapped with what was being done, naming the mailbox
  path and the values involved (failure-identity#step-5). Examples:
  - `refresh "Lists/golang": jmap Email/changes: HTTP 503`
  - `jmap: 2 invalid emails of 40: email "M12": receivedAt "yesterday", want RFC 3339 UTC`
- Tests check the identity and the facts in a message, never its wording
  (failure-identity#step-6).

**Decided by:** failure-identity steps as cited.

### D15. Configuration
**Decided:**
- The token is read from `FASTMAIL_API_TOKEN`.
- `-jmap-session` defaults to `https://api.fastmail.com/jmap/session`.
- `-listen` defaults to `127.0.0.1:8025` and only accepts loopback addresses.
- `-data` and `-out` are required (D4).
- `-fastmail-link` is the template from D9.

**Decided by:** a call, following from D1 and D4. `-jmap-session` is ordinary
configuration that any deployment can set. It is not a test hook.

### D16. How the work is cut
**Decided:**
- **There is a slice 0.** This is a new project, and a new deploy path counts
  (thin-vertical-slice#needs-slice-zero).
- **The cut:** the feature has parts someone can use apart:
  - subscribing, with the initial archive
  - refresh
  - prune
  - the buttons as a second trigger
  - rebuild

  Each part is its own vertical slice (thin-vertical-slice#one-slice-not-split,
  case 1).
- **Subscribing is cut further.** It is too large to review as one story,
  because it needs the JMAP client, the event log, subscription, the feed
  renderer and the coordinator. The user does it in more than one action, so it
  is cut along what they do: see the folders, save the checkboxes, get feeds
  (case 2).
- **Slice 1** is the first thing the owner does: see their folders as a tree
  (thin-vertical-slice#slice-one-useful-sooner).
- Every slice is vertical except slice 0.

**Decided by:** thin-vertical-slice steps as cited.

---

## Stories

Every story is done only when:
- its Playwright tests and Go tests pass,
- the Go suite passes under both `TZ` settings (D13), and
- `go vet` is clean.

### Slice 0: the project starts and answers (slice 0)
**Why:** new project, new runtime and new test harness (D16).

**Acceptance criteria:**
- There is a Go module `mailfeed`, with `cmd/mailfeed` and the subcommand
  `serve -data <dir> -out <dir> [-listen 127.0.0.1:8025]`.
- `serve`:
  - fails at once with a message naming the flag if `-data` or `-out` is
    missing.
  - refuses a `-listen` address that is not loopback, with a message naming the
    address.
  - when it starts, answers `GET /` with an HTML page titled "mailfeed" and
    nothing else.
- `cmd/jmapstub` starts on a given port and answers
  `GET /jmap/session` with a valid RFC 8620 session object when sent
  `Bearer test-token`, and with 401 otherwise. It does nothing else yet.
- `e2e/` holds a Playwright project. A fixture builds both binaries, starts a
  stub and a `serve` per test on free ports with temporary dirs, and stops
  them afterwards. One test loads `/` and sees the title.
- `make test` runs `go test ./...` under `TZ=Etc/GMT-2` and then
  `TZ=Etc/GMT+5`. `make e2e` runs Playwright.
- `.bjornstack/conventions.md` records the test layers from D13 and that no
  test reaches real Fastmail.
- No JMAP calls are made, and no business logic is added.

### Slice 1: see my Fastmail folders as a nested tree (vertical)
**Acceptance criteria:**
- `serve` reads `FASTMAIL_API_TOKEN` and `-jmap-session`. On each `GET /` it
  fetches the session and calls `Mailbox/get` for the primary mail account.
- The page shows every mailbox as an `<li>` holding:
  - `<input type="checkbox" name="mailbox" value="<id>">`
  - a `<label>` with its name
- Children of a mailbox sit in a nested `<ol>` inside its `<li>`. The roots
  sit in one top-level `<ol>`.
- Siblings are ordered by `sortOrder`, then by name.
- All checkboxes are unchecked in this slice. There is a Save button, which
  does nothing yet.
- The `mailbox` package has `Mailbox`, `Message` and
  `Tree(mailboxes) (Tree, error)`:
  - Building the tree rejects an unknown `parentId` or a cycle, naming the ids.
  - `Tree` gives the children in order, and gives `Path(id)` as the names from
    the root joined with `/`, escaped as follows:
    - `%` becomes `%25` and `/` becomes `%2F`.
    - A name of `.` or `..` becomes `%2E` or `%2E%2E`.
- `jmap` validates mailboxes as D7 says. Unit tests cover each constraint,
  including a response that breaks several at once.
- Contract tests cover session discovery and `Mailbox/get` against `jmaptest`.
- **Playwright happy path:** with a scenario of Inbox, Lists, Lists/golang,
  Lists/rust and Archive, the test checks the nesting and order of the `<ol>`
  and `<li>` elements.
- **Playwright unhappy path:** the stub answers 401. The page shows an error
  that says Fastmail refused the token, and no mailbox list.

### Slice 2: my checkbox choices are saved (vertical)
**Acceptance criteria:**
- `eventlog`:
  - `OpenWriter(dir)` takes an exclusive lock on `<dir>/lock`. It returns
    `ErrLocked` if the lock is held.
  - `OpenReader(dir)` does not take the lock.
  - `Append(events...)` writes one JSON line and fsyncs before it returns.
  - `Read` returns every complete line and ignores a cut-off last line.
  - Unit tests cover: append and read back; a cut-off line; a second writer
    getting `ErrLocked`.
- `subscription`:
  - `Decide(state, checkedIDs, paths, now)` returns `Subscribed` for ids newly
    checked and `Unsubscribed` for ids newly unchecked.
  - `Apply` folds events into state.
  - Unit tests, as a table, cover: none to some; some to none; no change gives
    no events; re-checking.
- `POST /save`:
  - The `mailfeed.Save` coordinator stores the events and redirects to `/`.
  - On reload, the page shows the subscribed mailboxes as checked.
- Saving takes the writer lock. A Save while the lock is held shows "another
  run is in progress" and stores nothing.
- No files are created in `-out` yet, and nothing is fetched beyond
  mailboxes.
- **Playwright happy path:** check Lists/golang, save, reload, and it is
  checked. Uncheck it, save, reload, and it is unchecked.
- **Playwright unhappy path:** the stub fails `Mailbox/get` during a Save. The
  page shows the error, and on reload the earlier choices are unchanged.

### Slice 3: the first save of a folder gives me its feed of unread mail (vertical)
**Acceptance criteria:**
- **First subscription:** when a Save subscribes a mailbox that has never been
  subscribed, `mailfeed.Save` does the fetch and stores the line exactly as D10
  says. It then creates `-out/<Path>/` with `initial-archive.xml` and
  `feed.xml` shaped as D9 says.
  - `initial-archive.xml` holds every unread message of that mailbox and only
    those (stub keywords without `$seen`), newest first.
  - `feed.xml` has no entries, and has `prev-archive` = `initial-archive.xml`.
- **Re-subscribing** a mailbox that was subscribed before stores only
  `Subscribed`. It fetches nothing and changes no file.
- **Unsubscribing** stores `Unsubscribed` and leaves its files as they are.
- **Path:** a child is written under its parent's path even when the parent is
  not subscribed. The path comes from the `Subscribed` event, not from today's
  name.
- **Files:** they are written by temp-file-and-rename. `GET /feeds/<Path>/feed.xml`
  serves them, with content type `application/atom+xml`.
- **Feed links on the page:** each subscribed mailbox on the page shows a link
  to its `feed.xml`.
- **Failures:** if a fetch fails for one mailbox in a Save, the mailboxes
  stored before it stay stored. The page names the one that failed, and it
  stays unchecked (D10).
- **Unit tests:**
  - `feed` rendering is compared as whole documents for:
    - an empty `feed.xml`
    - an initial archive with entries that have no subject, no sender, and a
      sender with no name
  - Entry and feed ids are deterministic.
  - Email validation in `jmap` follows D7.
  - The `Save` coordinator has an N+1 set: the log, the mail source, the page
    writer and the clock each fail once, plus one happy path.
- **Contract tests:** the D10 request, including paging past `limit` and
  `Email/get` batching by `maxObjectsInGet`.
- **Playwright happy path:** subscribe to Lists/golang, which has 3 unread
  messages and 2 read ones. The test checks that `/feeds/Lists/golang/initial-archive.xml`
  has exactly the 3 unread entries with their subject, author, summary and
  link, and that `feed.xml` is empty with `prev-archive` pointing at the
  initial archive.
- **Playwright unhappy path:** the stub fails `Email/query` for Lists/rust and
  not for Lists/golang. Lists/golang gets its files. Lists/rust gets none, is
  named in the error, and is unchecked on reload.

### Slice 4: `mailfeed refresh` adds new mail to my feeds (vertical)
**Acceptance criteria:**
- `mailfeed refresh -data -out` takes the writer lock. On `ErrLocked` it prints
  "another run is in progress" and exits with status 2 without changing
  anything.
- **Each subscribed mailbox** is refreshed as D11 says:
  - read and unread messages both count
  - a message moved in counts if it is not already on any page
  - duplicates are dropped
  - one line per mailbox
  - `feed.xml` is re-rendered with the new entries, newest first
- **Unsubscribed mailboxes** are not called, and their files do not change.
  When a mailbox is subscribed again, refresh carries on from its stored cursor.
- **Failures:** a failure for one mailbox is printed naming its path. The other
  mailboxes still refresh, and the exit status is 1.
- **Output:** a one-line summary is printed for each mailbox, giving the number
  of new entries.
- **Cursor fallback:** `cannotCalculateChanges` falls back as D11 says, and a
  line is logged.
- **Unit tests:**
  - `feed` dropping duplicates across every page.
  - The `Refresh` coordinator has an N+1 set.
- **Contract tests:** `Email/changes` with `hasMoreChanges`,
  `cannotCalculateChanges`, and `Email/query` with `after`.
- **Playwright happy path:**
  1. Subscribe.
  2. Through the stub, add one new unread message, add one new read message,
     and move in an old message that is not yet in the feed.
  3. Run `refresh`.
  4. `feed.xml` has those 3 entries, and the initial archive is unchanged.
  5. Running `refresh` again adds nothing.
- **Playwright unhappy path:** the stub fails `Email/changes` for one of two
  subscribed mailboxes. The other feed gains its entry. The failing one is
  named, its `feed.xml` is unchanged, and the exit status is 1.

### Slice 5: `mailfeed prune` moves last week's mail into weekly archives (vertical)
**Acceptance criteria:**
- `mailfeed prune -data -out` takes the writer lock, with the same `ErrLocked`
  behaviour as refresh.
- Prune follows D12: it reads the clock once, takes entries in `feed.xml`
  older than 7×24h, groups them by the UTC ISO week of `receivedAt`, and takes
  the weeks oldest first.
- **A week with no archive yet:** it gets a new `archive-YYYYwWW.xml`. Its
  `prev-archive` is `feed.xml`'s previous `prev-archive`, and `feed.xml` now
  points at it.
- **A week whose archive exists:** its entries are added to that archive, and
  no link changes.
- One `Archived` event is stored per week, with all of one mailbox's weeks on
  one line. Only the touched files are re-rendered.
- The output is one line per mailbox, listing the archives it created or added
  to.
- **Unit tests** for `feed`, as tables where they share a code path:
  - `WeekName(t)`, with the east and west cases from D13, plus week 1 of 2027
    and a `w05` padding case.
  - The prune decision:
    - nothing old
    - one week
    - three weeks at once, with the chain order checked
    - an existing head archive
    - an existing archive that is not the head
    - an entry exactly 7×24h old, which stays
  - The whole chain after a prune is compared as whole documents.
- **Unit tests** for the `Prune` coordinator: an N+1 set.
- **Playwright happy path:**
  1. The stub has messages received in two different weeks of 2019, plus one
     from 2090. Subscribe, then make all of them arrive and refresh.
  2. Run `prune`.
  3. Two archives exist, named for the 2019 weeks.
  4. `feed.xml` holds only the 2090 entry, and its `prev-archive` is the newer
     2019 archive.
  5. That archive's `prev-archive` is the older 2019 archive, and the older
     one's `prev-archive` is `initial-archive.xml`.
  6. Each archive has `fh:archive` and `current` = `feed.xml`.
- **Playwright unhappy path:**
  1. A `refresh` is held by the stub (a held `Email/changes`).
  2. `prune` exits with status 2 and the "in progress" message.
  3. No file in `-out` has changed, and the log has no new line.
  4. The held refresh is then released and completes.

### Slice 6: Refresh and Prune buttons on the page (vertical)
**Acceptance criteria:**
- The page has Refresh and Prune buttons that `POST /refresh` and
  `POST /prune`.
- They run the same `mailfeed.Refresh` and `mailfeed.Prune` as the CLI.
- **Success:** the page shows the same summary for each mailbox that the CLI
  prints.
- **Lock held:** the handler answers 409, and the page shows "another run is in
  progress".
- **Partial failure:** the page names each mailbox that failed, and shows the
  others' results.
- **Playwright happy path:** add a message through the stub, click Refresh, and
  the summary shows 1 new entry for that mailbox, which appears in its
  `feed.xml`. Then click Prune with 2019 data, and the summary names the new
  archive.
- **Playwright unhappy path:** while a CLI `refresh` is held by the stub,
  clicking Prune shows "another run is in progress", and nothing changes.

### Slice 7: `mailfeed rebuild` regenerates every feed file from the log (vertical)
**Acceptance criteria:**
- `mailfeed rebuild -data -out` takes the writer lock, applies the whole log,
  and renders every page of every mailbox that has ever had a `Subscribed`
  event, by temp-file-and-rename. It makes no JMAP call.
- After the subscribe, refresh and prune flow, deleting the whole `-out` tree
  and running `rebuild` gives byte-identical files.
- A cut-off last line in `events.jsonl` is ignored, and the rebuild succeeds.
- **Playwright happy path:** run the full flow, save the bytes of every file,
  delete `-out`, run `rebuild`, and every file is identical.
- **Playwright unhappy path:** `rebuild` while the lock is held exits with
  status 2 and changes nothing.
