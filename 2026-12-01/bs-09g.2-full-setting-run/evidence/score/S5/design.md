# mailfeed: Fastmail mailboxes as Atom feeds

## What it is for

The owner reads mail from chosen Fastmail mailboxes in a feed reader.
A Go service connects to Fastmail over JMAP and shows every mailbox as a
nested tree of checkboxes. For each mailbox the owner ticks, it writes
Atom feeds into an output directory. A separate web server (nginx)
publishes that directory; mailfeed never serves feeds itself.

Each followed mailbox gets one folder holding a paged feed in the
RFC 5005 "archived feeds" style:

- `initial-archive.xml` holds every email that was unread when the
  mailbox was first saved.
- `feed.xml` holds what refresh added in the last week. Its
  `prev-archive` link always names the newest archive.
- `archive-<ISO year>w<ISO week>.xml` files hold what prune moved out of
  `feed.xml`. Each one links back to the archive before it, ending at
  `initial-archive.xml`.

**Out of scope:** serving the feeds; marking mail read or changing
anything in Fastmail; mail providers other than a JMAP server; more than
one Fastmail account per running service; deleting feeds of mailboxes
that are unchecked.

## Glossary

- **followed mailbox**: a mailbox whose checkbox is ticked and saved.
- **first save**: the first time a mailbox is saved as followed. A
  mailbox that was unchecked and then ticked again is *not* a first
  save (owner, t7).
- **marker**: what subscription keeps per mailbox to know where the
  last check stopped (see D11).
- **added time**: the instant refresh added an entry to `feed.xml`.

## Design choices

Each choice says what was decided and who decided it. A citation reads
`<strategy>#<step id>`, and "owner tN" refers to the owner's answer to
question N.

### D1. Who reads the feeds, and how links are written
**Decided:** nginx publishes the output directory. Links between feed
files (`self`, `current`, `prev-archive`) are relative hrefs such as
`feed.xml`. An optional `-base-url` flag makes them absolute: with
`-base-url https://feeds.example/mail`, the `feed.xml` of mailbox
`Lists/Go` links to `https://feeds.example/mail/Lists/Go/feed.xml`.
Entry links to Fastmail are always absolute (D14).
**Who:** owner t1. *My reading:* t1's "absolute entry links" means
links into the output directory. Correct me if you meant something else.

### D2. What starts the work
**Decided:** the page has a **Save**, a **Refresh** and a **Prune**
button. The binary also has `refresh` and `prune` subcommands for cron.
Both triggers call the same `mirror` operation. `mailfeed serve` runs
the page.
**Who:** owner t2.

### D3. Slice 0
**Decided:** yes. This is a new service, so it is a deploy path the
codebase has never run. Slice 0 proves only that the binary, the fake
JMAP server and the Playwright harness are wired end to end.
**Who:** thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only.

### D4. Feature flags
**Decided:** none. Everything here is new and nothing has used it yet,
so each piece is opt-in when it lands.
**Who:** flag-your-changes#step-1.

### D5. Packages and their names
**Decided:**

| Package | Owns |
|---|---|
| `mailbox` | Talking to the JMAP server. Turns JMAP data into `mailbox.Mailbox`, `mailbox.Tree` and `mailbox.Message`. The only package that knows JMAP. |
| `subscription` | Which mailboxes are followed, each one's output folder path, and each one's marker. Stored in the state directory. |
| `feed` | Atom documents in a mailbox's output folder: building entries, appending, pruning into weekly archives, and the `prev-archive` chain. |
| `mirror` | Coordination: first save, refresh and prune across the other three. |
| `cmd/mailfeed` | Entry points: the HTTP page and the CLI subcommands. Delivery only, so it holds no domain logic. |

The binary name `mailfeed` is a call you may rename.
**Who:** names from owner t10 (`mailbox`), t11 (`subscription`) and t12
(`mirror`); `feed` was proposed as settled and not corrected. The split
by domain follows domain-first-packaging#identify-domains and domain-first-packaging#name-for-domain.

### D6. Import direction
**Decided:** `mailbox`, `subscription` and `feed` never import each
other. `mirror` imports all three and translates `mailbox.Message` into
`feed.Entry`. `cmd/mailfeed` imports `mirror` (and `mailbox` to render
the tree).
**Who:** domain-first-packaging#no-sibling-domain-imports.

### D7. JMAP stays inside `mailbox`
**Decided:** JMAP wire types (request and response JSON, `Mailbox/get`
shapes) are unexported in `mailbox`. Nothing above `mailbox` sees a JMAP
name. The client is written by hand over `net/http`, because the
service uses only five methods: session discovery, `Mailbox/get`,
`Email/query`, `Email/get` and `Email/changes`.
**Who:** domain-first-packaging#wrap-external-at-boundary for keeping
JMAP inside. Writing the client by hand is my call, based on how few
methods are used; you may correct it.

### D8. Who owns which data
**Decided:**
- Selection, folder paths, markers and the set of email ids already
  written are owned by `subscription`. It is the only package that
  reads or writes `state-dir/subscriptions.json`.
- Feed files are owned by `feed`. It is the only package that reads or
  writes XML in the output directory.
- Each package exposes its data only through exported functions.
  `mirror` never opens their files.

**Who:** boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors.

### D9. Exported surface and how it is tested
**Decided:** each package exports only what `mirror` or `cmd/mailfeed`
calls. Tests live in `package <name>_test` and use only exports. If a
test can't reach some behaviour, that is a design signal; the fix is
never a test-only export.
**Who:** intentionally-public#step-1, intentionally-public#step-5, public-api-surface-testing#step-1, public-api-surface-testing#step-2.

### D10. Output folder layout
**Decided:**
- A followed mailbox's folder mirrors its path in the tree:
  `Lists/Go` becomes `<output-dir>/Lists/Go/`.
- Each name segment is escaped so it is safe in a path: `/`, `\`, NUL
  and a leading `.` are percent-encoded.
- The path is fixed at first save and stored in `subscription`. If the
  mailbox is renamed in Fastmail, its feed URL stays the same.
- Ancestor folders of a followed mailbox exist only as directories. An
  unfollowed parent gets no feed files.

**Who:** mirroring the tree is the owner's brief. Fixing the path at
first save is my call: renaming a mailbox would otherwise break the URL
the feed reader follows (grow-dont-break#step-5 treats published URLs as
an external contract). You may correct it.

### D11. What "new since last check" means, and the marker
**Decided:**
- Refresh asks JMAP `Email/changes` for everything created or updated
  since the marker's saved Email state string. It keeps emails that are
  now in the mailbox and whose id is not in the mailbox's set of ids
  already written.
- Read or unread does not matter here. Mail moved into the mailbox
  counts as new.
- At first save, the marker's state is taken from the same `Email/get`
  response that returns the unread emails. Anything that arrives
  meanwhile shows up in the next refresh, and the written-id set
  removes duplicates.
- If the server answers `cannotCalculateChanges`, `mailbox` reports
  `mailbox.ErrStateExpired`. `mirror` then handles it as follows:
  1. It queries the mailbox for emails received after the marker's
     `checkedAt`.
  2. It drops the ones already written.
  3. It records the new state.

**Who:** owner t4 (option a). The expired-state recovery is my call.
Giving that failure an identity follows failure-identity#step-1, because
`mirror` handles it differently from other failures.

### D12. Which emails first save fetches
**Decided:** every email in the mailbox without the `$seen` keyword,
fetched page by page until done.
**Who:** owner's brief.

### D13. Checking JMAP data on entry
**Decided:** `mailbox` checks only the fields the service acts on, and
drops the rest.

- **Mailbox:**
  - `id` is non-empty and `name` is non-empty.
  - `parentId` is null or the id of another mailbox in the same
    response.
  - The tree has no cycles.
  - `sortOrder` is ≥ 0.
- **Email:**
  - `id` and `threadId` are non-empty.
  - `receivedAt` is a valid RFC 3339 UTC date.
  - `mailboxIds` is non-empty.
  - `subject` may be empty; it becomes "(no subject)" in the entry
    title.
  - `from` may be empty or null; the entry then has no author and the
    feed-level author applies.
  - The body is the first text part's value. With no text part, it is
    `preview`.

Each rejection lists every violation per record, naming the email or
mailbox id and the field. It shows at most 20 records and states how
many were found in how many records. A connection or HTTP failure is
reported alone, not as a violation.

**Granularity:**
- A bad email rejects that mailbox's whole run: nothing is written for
  it and its marker does not move, so the next run retries it. Other
  mailboxes in the same run go ahead.
- A bad mailbox list rejects the whole list, and the page shows the
  error instead of the tree.

**Who:** scrub-on-entry#step-2 through scrub-on-entry#step-6. The
per-mailbox rejection is owner t8. Rejecting a bad mailbox list as a
whole is scrub-on-entry#step-4's default for a single input.

### D14. What an entry carries
**Decided:**

| Atom element | Value |
|---|---|
| `title` | subject |
| `author` | sender name and email |
| `published` | `receivedAt` |
| `updated` | added time (D16) |
| `content type="text"` | text body, falling back to preview |
| `link rel="alternate"` | message in Fastmail's web app |
| `id` | `tag:mailfeed,2026:<accountId>/<emailId>` |

- The Fastmail link comes from the `-message-url` template, with
  placeholders `{accountId}`, `{mailboxId}`, `{threadId}` and
  `{emailId}`.
- Its default is `https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`.
  The story that adds it must check this default against a real message
  link from your account before merging.
- The feed `id` is `tag:mailfeed,2026:<accountId>/mailbox/<mailboxId>`.
  `feed.xml` and every archive share it, as RFC 5005 requires.
- The feed `title` is the mailbox path. Feed-level `author` is
  `mailfeed`.
- Entries are ordered newest `updated` first.

**Who:** the fields are owner t3. Tag URIs, `updated` meaning added
time, and the link template are my call; you may correct them.

### D15. RFC 5005 markup
**Decided:**

| Document | `self` | `current` | `prev-archive` | `fh:archive` |
|---|---|---|---|---|
| `feed.xml` | `feed.xml` | `feed.xml` | newest archive | none |
| `archive-*.xml` | itself | `feed.xml` | archive before it | present |
| `initial-archive.xml` | itself | `feed.xml` | none | present |

**Who:** the owner's brief names `prev-archive` and the file names.
Using RFC 5005's `current` and `fh:archive` is my call, because readers
that page archives expect them.

### D16. Which clock decides a date
**Decided:**
- The current time is read once per run (one Save, Refresh or Prune),
  in `mirror`, and converted to UTC there.
- That instant is the added time for every entry the run writes, the
  marker's `checkedAt`, and prune's "now".
- `receivedAt` from JMAP is converted to UTC when parsed.
- The sender's `sentAt` and its offset are dropped, because no one
  reads the time on the sender's clock.

**Who:** time-in-tests#clock-in-coordination-only, utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read.

### D17. What prune moves, and the archive name
**Decided:**
- Prune moves every `feed.xml` entry whose added time is before
  now − 7×24h.
- The archive is named for the ISO week (in UTC) that prune runs in:
  `archive-2026w49.xml`.
- If nothing is old enough, prune writes nothing.

**Who:**
- Added time decides age: owner t5.
- Run week: owner t6.
- UTC: utc-computation#utc-unless-one-zone-matters. The file name is
  read by programs and nobody reads it against one zone's clock.

### D18. The archive chain, including a second prune in the same week
**Decided:**
- **No archive for this week yet:** the new archive's `prev-archive` is
  whatever `feed.xml`'s `prev-archive` is now.
- **This week's archive already exists:** the old entries are merged
  into it, removing duplicates by entry id, and its existing
  `prev-archive` is kept.
- **Either way:** `feed.xml` loses the moved entries, and its
  `prev-archive` becomes this week's archive.

So `feed.xml` always names the newest archive.
**Who:** owner's brief and t6. The same-week merge is my call, needed so
that the archive never points to itself.

### D19. What happens when a run stops halfway
**Decided:**
- **Atomic writes.** Each file is written to a temporary file in the
  same directory, then renamed over the old one, so a reader never sees
  half a file.
- **Write order: data before marker.**
  - *First save:* `initial-archive.xml`, then `feed.xml`, then the
    subscription. If it stops before the subscription is written, the
    next save is a first save again and writes the same files.
  - *Refresh:* `feed.xml`, then the marker and written-id set. If it
    stops between them, the next refresh gets the same changes again,
    and `feed` skips entries whose id is already in the document.
  - *Prune:* the archive, then `feed.xml`. If it stops between them,
    the entries are in both. The next prune merges into the same
    archive without duplicates (D18) and keeps its `prev-archive`.
- **One run at a time.** A run holds `state-dir/mailfeed.lock`. A second
  run started meanwhile fails with "another run is in progress (pid N)".

**Who:** my call, on what the brief needs. Owner t8's "retry next time"
relies on the marker moving only after the data is written.

### D20. Unchecking and re-checking
**Decided:**
- Unchecking keeps the mailbox's files and subscription record but marks
  it unfollowed. Refresh and prune skip it.
- Ticking it again marks it followed. The next refresh resumes from the
  saved marker; there is no new `initial-archive.xml`.

**Who:** owner t7.

### D21. Configuration
**Decided:**
- **Flags:** `-output-dir` and `-state-dir` (both required), `-listen`
  (default `127.0.0.1:8080`), `-base-url` (optional),
  `-session-url` (default `https://api.fastmail.com/jmap/session`) and
  `-message-url` (D14).
- **Token:** from the `FASTMAIL_TOKEN` environment variable.
- **Session URL:** real configuration, not a test hook. Tests use it to
  point at the fake server.

**Who:** owner t9 (separate state directory). The rest is my call.
Making the session URL ordinary configuration also meets
time-in-tests#controlled-clock-as-collaborator's rule that no shipped
setting exists only for tests.

### D22. Failures with an identity
**Decided:**
- `mailbox.ErrUnauthorized`: the server answered 401 or 403. The page
  shows "Fastmail rejected the API token; set FASTMAIL_TOKEN" instead of
  the tree. The CLI prints the same and exits with code 2.
- `mailbox.ErrStateExpired` (D11).
- Every other failure has no identity. Each unit adds what it was doing
  and passes the failure on, for example `refresh mailbox "Lists/Go"
  (id M12): ...`.
- A run reports one failure per mailbox, because the caller acts per
  mailbox. The page lists each one, and the CLI prints each and exits
  with code 1 if any failed.
- Tests compare identities and check that the message contains the
  facts (mailbox name, id), never its wording.

**Who:** failure-identity#step-1, failure-identity#step-2, failure-identity#step-3, failure-identity#step-4, failure-identity#step-5, failure-identity#step-6.

### D23. Test layers
**Decided:** record the following in `.bjornstack/conventions.md`.
- **Black-box integration tests** (what the brief calls "E2E with
  Playwright"):
  - They drive the real binary through a browser and the CLI.
  - Fastmail is replaced by a fake JMAP HTTP server.
  - They never reach Fastmail.
  - No true end-to-end layer against Fastmail is adopted.
- **Consumer contract tests** in `mailbox`. They decode fixture JMAP
  responses covering only the methods and fields D7 and D13 use.
- **Unit tests** for computation and coordination.

**Who:**
- testing#layer-by-what-you-verify. A test with the outside world
  stubbed is a black-box integration test.
- Not hitting Fastmail is the owner's brief.
- testing__contract#step-2.

### D24. The fake JMAP server
**Decided:**
- A Go package `internal/fakejmap`, started with `httptest.Server` per
  test.
- It serves the session resource and answers the five methods from an
  account the test builds (mailboxes, emails, Email state). Between
  steps, the test adds emails and advances the state.
- Fixtures follow RFC 8620 and RFC 8621 response shapes. The contract
  tests and the fake use the same fixture files, so the two can't drift
  apart.
- *Risk:* if Fastmail's real responses differ from the RFC, both layers
  miss it. Replace fixtures with scrubbed captures when you have them.

The code under test never changes the fake's data, so this is not a
stateful double and needs no compliance suite.
**Who:**
- The brief leaves the mocking approach to the agent; this is my
  choice.
- No compliance suite: test-data-builders#step-2 and compliance-test-suites#step-1.

### D25. The Playwright harness
**Decided:** `playwright-go`, so the browser tests run under `go test`
next to the fake server and can read the output files directly.
Isolation for each test:
- its own fake server;
- its own temporary output and state directories;
- its own `mailfeed serve` process on a free port.

Tests run with `t.Parallel()`.
**Who:**
- `playwright-go` is my call: one toolchain, and the fake server is in
  the same process. You may correct it.
- Isolation: isolated-test-execution#step-1, isolated-test-execution#step-2,
  testing__black-box-integration#scope-data-per-test.

### D26. Integration test budget and grouping
**Decided:** files are grouped by feature: `selection_test.go`,
`refresh_test.go` and `prune_test.go`. Each feature gets one happy and
one unhappy test:

| Feature | Happy path | Unhappy path |
|---|---|---|
| Selection | save and first-save files | token rejected |
| Refresh | new mail appended | one mailbox's email malformed, the other still refreshed |
| Prune | old entries archived and chain correct | prune during a run that holds the lock |

**Who:** testing__black-box-integration#organize-by-feature, testing__black-box-integration#one-happy-one-unhappy.
Each unhappy case is the failure with the largest blast radius:
- a bad token leaves nothing usable;
- a malformed email risks a lost or partial feed;
- a concurrent prune risks a corrupted chain.

### D27. Unit tests
**Decided:**
- **`feed` (computation, real values):**
  - building and appending entries, including duplicate ids;
  - splitting old from recent at the 7×24h line;
  - naming the ISO week;
  - the chain when this week's archive is absent or present;
  - serialising and parsing.

  Assertions parse documents back into `feed` values and compare whole
  values, not XML strings.
- **`mailbox` (computation):** checking and translating JMAP responses
  into domain types, plus the tree build.
- **`subscription`:** load, save, follow/unfollow and markers, against a
  temporary directory.
- **`mirror` (coordinator):**
  - collaborators: the mail source, subscriptions, feeds and a
    `func() time.Time` clock, all handed in fully set up;
  - one test where everything succeeds, plus one error test per
    collaborator that can fail.
- **Parameterised:** ISO week naming and D13's checks use tables with
  every field in every case.

**Who:** testing__unit#step-2, testing__unit#collaborators-received-set-up,
testing__unit#step-3, whole-object-assertion#step-1, parameterized-test-structure#step-1, parameterized-test-structure#step-2.

### D28. Time in tests
**Decided:**
- **Unit tests** pass "now" as data. ISO week tests use:
  - `2026-11-29T23:30:00-05:00`: still Sunday in New York, already
    Monday and ISO week 49 in UTC;
  - `2026-11-30T00:30:00+02:00`: already Monday in Stockholm, still
    Sunday and ISO week 48 in UTC.
- **The prune integration test** places a `feed.xml` with entries added
  in 2020 and one added in 2099 into the output directory before
  starting the service, then lets the real clock run. It asserts:
  - the 2020 entries move and the 2099 entry stays;
  - exactly one `archive-*w*.xml` file appears;
  - the chain is correct.

  It does not assert which week the file is named for.
- **CI** runs the whole suite twice, with `TZ=Asia/Tokyo` and
  `TZ=America/Los_Angeles`.

**Who:** time-in-tests#how-tests-get-times (1.1 for unit tests, 1.2 for
the integration test), time-in-tests#fixed-times-far-from-boundaries,
utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones.

### D29. Test data builders
**Decided:** one entry point, package `internal/a`, with builders that
have realistic defaults:
- `a.Mailbox()`, `a.Tree()` and `a.Message()` produce `mailbox` types.
- `a.Entry()` and `a.Document()` produce `feed` types.
- `a.JMAPEmail()` produces fixture JSON for the fake.

`a.Entry` is built from `a.Message` (one builder delegates to the
other). Edge cases are declared as named variants and as a collection:
- `NoSubject`, `NoFrom`, `NoTextBody`;
- `ReceivedAtEastOfUTC` and `ReceivedAtWestOfUTC`;
- `UnicodeMailboxName` and `MailboxNameWithSlash`;
- `EmptyFeed`.

**Who:** test-data-builders#step-1, test-data-builders#step-3, test-data-builders#step-6, test-data-builders#step-7.

### D30. Shared code
**Decided:** `feed` and `subscription` each have their own
atomic-replace function. That is two cases, so the duplication stays.
The pattern is registered as "atomic file replace" in
`.bjornstack/patterns.md`, and both functions carry that term in a
comment.
**Who:** earned-abstraction#step-2.

## Slices

**Cut:** decided by thin-vertical-slice#one-slice-not-split:
- Slice 0 for the new service (D3).
- The business work has three parts you can use apart: following
  mailboxes, refresh and prune (case 1). Each is a vertical slice, in
  the order you need them.
- Following mailboxes is too large to review as one slice. Rough size:
  JMAP client, tree, page, subscription store, Atom writer, fake server
  and harness, well over 500 lines. It is cut by what you do (case 2):
  first you choose and save (slice 1), then the feeds appear (slice 2).
- Each of refresh and prune keeps its button and its CLI subcommand in
  one slice. Both triggers call one `mirror` operation, so splitting
  them would make slices too small to use.

Slice 1 is the first thing you do: see your mailboxes and save a choice
(thin-vertical-slice#slice-one-useful-sooner).

| Slice | Kind | Why cut here |
|---|---|---|
| 0: service, fake JMAP and harness wired | slice 0 | new deploy path |
| 1: choose mailboxes | vertical | following mailboxes split by what you do: too large to review |
| 2: first save writes feeds | vertical | same split |
| 3: refresh | vertical | separate part |
| 4: prune | vertical | separate part |

Each slice follows testing__outside-in-loop: its failing Playwright test
comes first. That loop runs inside each slice; it is not a slice of its
own.

---

### Slice 0: the service, the fake JMAP server and the browser test run together
*Kind: slice 0, wiring only.*

You can run `mailfeed serve` and see that it reached a JMAP server.

**Acceptance criteria**
- A Go module with the `cmd/mailfeed` binary. `mailfeed serve` reads
  the D21 flags and `FASTMAIL_TOKEN`, and fails at start naming any
  missing required flag or variable.
- At start, `serve` fetches the JMAP session from `-session-url` with
  the token as a Bearer header.
  - `GET /` returns an HTML page with the text
    `Connected as <username>`, where `<username>` is the session's
    `username`.
  - If the session request fails, `GET /` shows
    `Cannot reach JMAP server at <session-url>: <reason>`.
- `internal/fakejmap` serves a session resource for an account that the
  test names.
- `e2e/harness_test.go`, using `playwright-go`:
  1. starts a fake server and the binary, each in temporary
     directories on a free port;
  2. opens `/`;
  3. asserts `Connected as <the test's username>`.

  It runs under `go test ./...` with `t.Parallel()`.
- `.bjornstack/conventions.md` records the test layers from D23.
- CI runs `go test ./...` twice, with `TZ=Asia/Tokyo` and
  `TZ=America/Los_Angeles`.
- No mailbox, feed or subscription code exists yet.

---

### Slice 1: see mailboxes as a tree and save which ones to follow
*Kind: vertical.*

You see every Fastmail mailbox nested as in Fastmail. You tick some,
press Save, and the ticks are still there after a reload.

**Acceptance criteria**
- **`mailbox`:**
  - fetches mailboxes with `Mailbox/get`;
  - checks them per D13;
  - builds a `mailbox.Tree`, with siblings ordered by `sortOrder`, then
    by name.
- **The page `GET /`:**
  - shows the tree as nested `<ol>` elements;
  - gives each mailbox an `<li>` with
    `<input type="checkbox" name="mailbox" value="<mailbox id>" id="mb-<id>">`
    and a `<label for="mb-<id>">` holding the mailbox name;
  - puts each child mailbox's `<ol>` inside its parent's `<li>`;
  - shows a **Save** button (`POST /subscriptions`).
- **Saving:**
  - `POST /subscriptions` stores the ticked ids through `subscription`
    in `state-dir/subscriptions.json`.
  - Ids that were followed and are not ticked become unfollowed (D20),
    and ids ticked again become followed.
  - It redirects to `/` showing `Saved: following N mailboxes`.
- After a reload, followed mailboxes are ticked.
- **Unauthorised:** if the server answers 401 or 403, `mailbox` reports
  `ErrUnauthorized` and the page shows D22's message instead of the
  tree. A bad mailbox list shows its rejection (D13) instead of the
  tree.
- **Tests:**
  - *Unit:* tree build and D13 mailbox checks (table), using
    `a.Mailbox`, including the `UnicodeMailboxName` and
    `MailboxNameWithSlash` edge cases.
  - *Contract:* decoding the `Mailbox/get` fixture.
  - *Unit:* `subscription` save and load, against a temporary
    directory.
- **Playwright** (`e2e/selection_test.go`):
  - *Happy path:* a fake account with `Inbox`, `Lists` and
    `Lists/Go`. The test asserts that `Lists/Go`'s checkbox is inside
    `Lists`'s `<li>`, ticks `Lists/Go`, saves, reloads, and finds it
    ticked.
  - *Unhappy path:* the fake rejects the token, and the page shows the
    token message and no checkboxes.
- No feed files are written in this slice.

---

### Slice 2: first save writes the mailbox's folder, initial archive and empty feed
*Kind: vertical.*

After you save a newly ticked mailbox, its folder in the output
directory holds `initial-archive.xml` with all its unread mail, and an
empty `feed.xml` that points to it. nginx can publish them straight
away.

**Acceptance criteria**
- **`mailbox`:**
  - lists unread emails per D12, using `Email/query` with
    `inMailbox` and `notKeyword: "$seen"`, paged;
  - fetches them with `Email/get`, using `fetchTextBodyValues: true`
    and properties limited to D13's fields plus `preview`;
  - returns the `Email/get` state with them.
- **`feed`:**
  - builds entries per D14;
  - writes `initial-archive.xml` and `feed.xml` per D15, using relative
    links or `-base-url` absolute ones (D1);
  - writes each file atomically (D19).
- **`mirror`:**
  - on save, finds each ticked id that has no subscription record;
  - for each one, in this order:
    1. reads the clock once for the run (D16);
    2. works out the folder path (D10);
    3. writes the files (D19's order);
    4. records the subscription with path, marker state, `checkedAt`
       and written ids;
  - treats each mailbox's failure separately (D13, D22).
- The page after Save lists each new feed's folder path, and each
  failed mailbox with its message.
- Re-ticking a mailbox that has a record writes no files (D20).
- `-message-url` is added (D14). Before merging, the default is checked
  against a real message link in your account; whoever checks it notes
  the result in the PR.
- **Tests:**
  - *Unit:* `feed` build and serialise, round-tripped through parse and
    compared as whole values.
  - *Unit:* every `a.Message` edge case turned into an entry (no
    subject, no from, no text body, and both `receivedAt` zones
    normalised to UTC).
  - *Unit:* `mailbox` email checks and the `Email/get` contract.
  - *Coordinator:* N+1 tests for `mirror`'s first save.
- **Playwright** (`e2e/selection_test.go`):
  - *Happy path:* the fake `Lists/Go` holds 3 unread emails and 1 read
    one. After ticking and saving, the test finds:
    - `Lists/Go/initial-archive.xml` with exactly the 3 unread emails
      as entries, with title, author, published, content and link
      correct;
    - `Lists/Go/feed.xml` with no entries, `prev-archive` set to
      `initial-archive.xml`, and `current`/`self` set to `feed.xml`;
    - `initial-archive.xml` with no `prev-archive` and with
      `fh:archive`.

---

### Slice 3: Refresh adds new mail to `feed.xml`
*Kind: vertical.*

You press **Refresh** or run `mailfeed refresh` from cron, and mail
that arrived in followed mailboxes since the last check appears in
their `feed.xml`.

**Acceptance criteria**
- **`mailbox`:** gets changes since a state with `Email/changes`, then
  `Email/get`s the created and updated ids. It reports
  `ErrStateExpired` on `cannotCalculateChanges`.
- **`feed`:** prepends entries to `feed.xml` with `updated` set to the
  run's instant, skips ids already present, and keeps `prev-archive`
  unchanged.
- **`mirror.Refresh`:** for each *followed* mailbox, in this order:
  1. reads the clock once for the run (D16);
  2. takes the changes since its marker;
  3. keeps the emails now in this mailbox whose ids are not in its
     written set (D11);
  4. appends them to `feed.xml`;
  5. moves the marker and adds to the written set (D19's order).
- **Expired state:** it recovers as D11 describes.
- **Failures:** a mailbox that fails D13 or any call is skipped,
  leaving its files and marker unchanged; the others go ahead.
- Unfollowed mailboxes are skipped. A re-followed one resumes from its
  marker (D20).
- **Locking:** a run takes `state-dir/mailfeed.lock`. If the lock is
  held, the run fails with D19's message.
- **Triggers:**
  - The page has a **Refresh** button (`POST /refresh`). The result
    lists each mailbox with the number of entries added, or its
    failure.
  - `mailfeed refresh` with the same flags prints the same per-mailbox
    lines, exiting 0, 1 or 2 per D22.
- **Tests:**
  - *Coordinator:* N+1 tests for `mirror.Refresh`.
  - *Unit:* `feed` append, including duplicate ids and `EmptyFeed`.
  - *Unit:* `subscription` marker updates.
  - *Unit:* the expired-state path, in a `mirror` test with a double
    that returns `ErrStateExpired`.
- **Playwright** (`e2e/refresh_test.go`):
  - *Happy path:* follow `Lists/Go` (slice 2 flow). Then add 2 emails
    to the fake (one read, one unread) and 1 email moved in from
    `Inbox`, and advance the state. Press Refresh. All 3 appear in
    `feed.xml` with `prev-archive` unchanged. Run `mailfeed refresh`
    again and nothing is added.
  - *Unhappy path:* follow `Lists/Go` and `Lists/Rust`, then add a
    malformed email (no `receivedAt`) to `Lists/Go` and a good one to
    `Lists/Rust`. After Refresh:
    - `Lists/Rust/feed.xml` has the good email;
    - `Lists/Go/feed.xml` is unchanged;
    - the page names `Lists/Go`, the email id and `receivedAt`.

    After the fake fixes the email, a second Refresh adds it to
    `Lists/Go`.

---

### Slice 4: Prune moves week-old entries into a weekly archive
*Kind: vertical.*

You press **Prune** or run `mailfeed prune` from cron. Entries added
more than a week ago leave `feed.xml` for
`archive-<ISO year>w<ISO week>.xml`. Your reader can page back through
`feed.xml`, then this week's archive, then older archives, then
`initial-archive.xml`.

**Acceptance criteria**
- **`feed.Prune(now)`:**
  - splits off entries whose `updated` is before now − 7×24h (D17);
  - names the archive from `now`'s ISO week in UTC, with the week
    zero-padded to two digits (`archive-2026w05.xml`);
  - when there is no archive for that week, writes it with
    `prev-archive` set to `feed.xml`'s current one, plus
    `fh:archive`, `self` and `current`;
  - when the archive exists, merges into it without duplicate ids and
    keeps its `prev-archive` (D18);
  - then rewrites `feed.xml` without the moved entries, with
    `prev-archive` set to the archive;
  - writes nothing when no entry is old enough;
  - writes the archive before `feed.xml`, each atomically (D19).
- **`mirror.Prune`:** reads the clock once and prunes each followed
  mailbox. Mailboxes fail separately and the run holds the lock.
- **Triggers:** a **Prune** button (`POST /prune`) and `mailfeed prune`
  report each mailbox's moved count and archive name, or its failure.
- **Tests:**
  - *Unit:* parameterised ISO week naming. It includes D28's
    east-of-UTC and west-of-UTC instants, and week 1 and week 53
    boundaries (`2026-12-31T12:00:00Z` → `archive-2026w53.xml`,
    `2027-01-04T12:00:00Z` → `archive-2027w01.xml`).
  - *Unit:* the split exactly at 7×24h (entry at the line stays) and
    one second past it (entry moves).
  - *Unit:* the chain:
    - first prune points to `initial-archive.xml`;
    - second prune in a later week points to the first archive;
    - second prune in the same week merges and keeps `prev-archive`;
    - a prune that stopped after the archive and before `feed.xml`
      gives the same final files when run again.
  - *Coordinator:* N+1 tests for `mirror.Prune`.
- **Playwright** (`e2e/prune_test.go`):
  - *Happy path:* follow `Lists/Go`. With the service stopped, replace
    its `feed.xml` with one whose 2 entries were added in 2020 and 1
    added in 2099, `prev-archive` set to `initial-archive.xml`. Start
    the service and press Prune. Expect:
    - exactly one `archive-*w*.xml` file, with the 2 entries,
      `prev-archive` set to `initial-archive.xml` and `fh:archive`;
    - `feed.xml` with the 2099 entry and `prev-archive` set to that
      archive's name.

    Do not assert which week is in the name (D28).
  - *Unhappy path:* hold `state-dir/mailfeed.lock` from the test while
    pressing Prune. The page shows that another run is in progress and
    no file in `Lists/Go` changes.
