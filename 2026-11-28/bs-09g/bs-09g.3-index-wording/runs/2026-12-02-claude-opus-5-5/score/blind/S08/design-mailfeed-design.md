# mailfeed — design and stories

mailfeed is a Go service that turns chosen Fastmail mailboxes into Atom
feeds with an RFC 5005 archive chain. One person uses it: they tick
mailboxes on a page and read the feeds in a feed reader.

How decisions are attributed:
- **Owner #n** is the owner's answer to interview question n.
- **Owner prompt** is the feature request.
- **strategy#step** is a step in the project's engineering guidance.
- **Facts** means a call settled by a specification (JMAP RFC 8620/8621,
  Atom RFC 4287, Feed Paging and Archiving RFC 5005).

## Purpose, users, scope

| Topic | Decision | Decided by |
|---|---|---|
| Who uses it | Only the owner, on localhost or their private network. There is no login. | Owner #2 |
| Who reads the output | A feed reader. mailfeed serves the output dir itself. | Owner #1 |
| How refresh and prune start | Buttons on the page, plus `mailfeed refresh` and `mailfeed prune` subcommands that cron runs. There is no internal timer. | Owner #3 |
| Out of scope | Login; following mailbox renames or moves in Fastmail; deleting output when a mailbox is unticked; a scheduler inside the service; any mail provider other than Fastmail. | Owner #2, #3, #9, #11 |

## Design choices

Each choice comes after the choices it depends on.

### D1. Program and package layout

**Decision:**

```
mailfeed/                    module `mailfeed`
  cmd/mailfeed/              main: subcommands `serve`, `refresh`, `prune`;
                             HTTP handlers and HTML templates
  mailfeed.go …              package mailfeed: the coordinator (Service)
  fastmail/                  wraps Fastmail's JMAP API
  subscription/              the mailboxes the owner has ticked, and their state
  feed/                      Atom documents and the archive chain, on disk
  e2e/                       Playwright tests and the JMAP stand-in
```

**Decided by:**
- Owner #11 chose the names `mailfeed`, `fastmail` and `subscription`.
- `feed` is named for the domain it owns, per
  domain-first-packaging#identify-domains and #name-for-domain.
- The coordinator lives in the root package. `mailfeed.Service` and
  `mailfeed.Refresh` read naturally, per
  domain-first-packaging#exports-extend-package-name.
- `fastmail`, `subscription` and `feed` never import each other.
  Only the coordinator imports all three, per
  domain-first-packaging#no-sibling-domain-imports.
- The HTTP handlers stay in `cmd/mailfeed` rather than a `web` or `http`
  package. They are transport, not a domain, per
  domain-first-packaging#identify-domains. They only call `Service`
  and render templates.

### D2. Wrapping Fastmail

**Decision:**
- `fastmail.Client` is the only code that speaks JMAP.
- It exposes these domain types:
  - `fastmail.Mailbox`: ID, Name, ParentID, SortOrder.
  - `fastmail.Email`: ID, ThreadID, Subject, From (name and address),
    ReceivedAt, Preview.
  - `fastmail.Cursor`: an opaque string.
  - `fastmail.Rejection`: EmailID and the problems found.
- No JMAP wire types leave the package.
- The client finds `apiUrl` and the mail account ID from the JMAP session
  at `-session-url` (default `https://api.fastmail.com/jmap/session`).
- It authenticates with a Bearer API token from the environment variable
  `MAILFEED_FASTMAIL_TOKEN`. The token is never a flag, so it doesn't
  appear in `ps`.

**Decided by:** domain-first-packaging#wrap-external-at-boundary. The
session discovery and Bearer token come from the facts (RFC 8620 §2;
Fastmail API tokens).

### D3. Who owns which data

**Decision:**

| Data | Owner | Others reach it through |
|---|---|---|
| `<state>/subscriptions.json`: one record per ticked mailbox | `subscription.Store` | Its exported methods only |
| Feed files under `<out>/<path>/` (`feed.xml`, `initial-archive.xml`, `archive-*.xml`) | `feed` (via `feed.Dir`) | `feed.Dir` methods. The HTTP file server only serves them read-only to readers. The Atom format is the published contract. |
| The refresh cursor's meaning | `fastmail` | `subscription` stores it as an opaque string and never parses it |

- The state dir (`-state`) is separate from the output dir (`-out`). The
  output dir is published, and the state is not.
- Each subscription record holds:
  - mailbox ID
  - path (the directory relative to `-out`, fixed at first save)
  - `active`
  - `initialised`
  - cursor

**Decided by:**
- boundary-communication#find-shared-data, #single-owner and
  #remove-back-doors.
- The path is fixed at first save because of Owner #9.

### D4. Two runs at the same time

**Decision:**
- The server's buttons and cron's subcommands can run at the same time,
  in different processes.
- Every Save, Refresh and Prune first takes an exclusive file lock on
  `<state>/lock`.
- A run waits up to 30 seconds for the lock. After that it fails with
  `another mailfeed run holds <state>/lock` and writes nothing.

**Decided by:** boundary-communication#single-owner. Two writers would
otherwise share `feed.xml` and `subscriptions.json`. Owner #3 creates
the second process.

### D5. Coordinator shape

**Decision:**
- `mailfeed.Service` has these methods:
  - `Mailboxes(ctx)`
  - `Save(ctx, now, tickedIDs)`
  - `Refresh(ctx, now)`
  - `Prune(ctx, now)`
- Its four collaborators are passed in fully set up: the Fastmail client,
  the subscription store, the feed opener (`out` dir) and the lock.
- Mapping a `fastmail.Email` to a `feed.Entry` is a pure function in
  package `mailfeed`.
- Each method returns a per-subscription report: entries added, emails
  rejected and errors. The page and the CLI render this report.

**Decided by:**
- testing__unit#step-3 and #collaborators-received-set-up: four
  collaborators, no hidden construction.
- testing__unit#step-3.5: the mapping is logic, so it comes out of the
  coordinator.

### D6. Which clock, which zone, which instant

**Decision:**
- **Reading the clock.** The `cmd` entry point (the HTTP handler or the
  CLI) reads the clock once per run, converts it to UTC and passes `now`
  to `Service`. Nothing below reads the clock.
- **The two instants on an entry.**
  - `published` is the email's `receivedAt`, the time at its source.
  - `updated` is the moment refresh or backfill added the entry, which is
    the run's `now`.
  - Age and archive week come from `updated` only.
- **Parsing.** `receivedAt` is converted to UTC when it is parsed.
  Every time is written as UTC with a `Z`.
- **Offsets.** The sender's `sentAt` offset is not kept, because nobody
  reads the time by it.
- **Weeks.** ISO weeks are computed in UTC, in one function
  (`feed.WeekOf`), which converts its argument to UTC itself. The owner
  may later choose their own zone. That would make the zone an input to
  this one function, and this document would record which zone and why.

**Decided by:**
- time-in-tests#clock-in-coordination-only and
  utc-computation#convert-to-utc-on-entry.
- Owner #5 chose which instant dates an entry. Recording that choice is
  required by utc-computation#convert-to-utc-on-entry.
- utc-computation#keep-offset-people-read (dropping the offset) and
  utc-computation#local-time-only-for-people (writing UTC).
- Owner #6 kept the UTC default, per
  utc-computation#utc-unless-one-zone-matters and #compute-in-its-zone.

### D7. Scrubbing Fastmail data on entry

**Decision:** `fastmail` checks every field mailfeed acts on, and
discards the rest.

**Mailbox rules:**
- `id` is not empty.
- `name` is not empty and is not `.` or `..`.
- `parentId` is null or names a mailbox in the same list, and there is
  no cycle.
- The directory segment is the name with `/` and `\` replaced by `-`.

**Email rules:**
- `id` and `threadId` are not empty.
- `receivedAt` is a valid RFC 3339 UTC date.
- `mailboxIds` and `keywords` are objects.
- `subject` and `preview` are strings. They may be empty, and an empty
  subject is shown as `(no subject)`.
- `from` is null or a list. Only its first address is used.

**Bad records:**
- A bad email becomes a `fastmail.Rejection` that lists every problem
  in it. The valid emails are still returned and saved.
- A refresh run's cursor moves past rejected emails, so they are skipped
  for good.
- A bad mailbox is left out of the list and reported on the page with
  its problems. If its children's parent chain is broken, they are
  reported the same way.
- A failure of the system rather than the data stops the call at once
  and is reported alone. Examples are an HTTP error, a refused token or
  a JMAP method error.
- Rejections are capped at 20 per report, with a total, such as
  `"3 emails rejected of 140 checked; all shown"`.

**Decided by:**
- scrub-on-entry#step-2 through #step-6.
- Owner #10 chose to save the valid emails and report the rejected ones.
- The cap of 20 is scrub-on-entry#step-4's default.

### D8. Backfill on first save, and what happens when it stops halfway

**Decision:** When a mailbox is ticked for the first time, Save runs
these steps in order:

1. Save the record with `active=true` and `initialised=false`. The path
   is built from the mailbox and its ancestors' directory segments, for
   example `Work/Clients`.
2. Get the current JMAP Email state, which becomes the cursor, and
   *then* query every unread email in the mailbox
   (`inMailbox`, `notKeyword: $seen`, all pages). Mail that arrives
   during the backfill is caught by the next refresh, and duplicates are
   dropped by entry ID.
3. Write `initial-archive.xml` with all the unread emails, then
   `feed.xml`, which is empty and has `prev-archive` →
   `initial-archive.xml`. Each file is written to a temp file in the same
   directory and renamed into place.
4. Mark the record `initialised=true` with the cursor.

**Recovery:**
- A run that stops before step 4 leaves `initialised=false`.
- The next Save or Refresh redoes steps 2–4 for that subscription. This
  is safe: `feed.xml` is still empty, because refresh skips
  uninitialised subscriptions until their backfill finishes.
- If two subscriptions would get the same path, Save refuses the second
  one and names both mailboxes.

**Decided by:**
- Owner prompt: backfill on first save.
- The ordering is the "what happens halfway" choice. Its replay safety
  follows the Design for Replay tenet.
- The facts (RFC 8621 Email/get state) settle taking the cursor before
  the query.

### D9. Unticking and ticking again

**Decision:**
- Unticking sets `active=false`. Refresh skips the mailbox, and its
  files stay.
- Ticking again sets `active=true` and resets the cursor to Fastmail's
  current state. There is no second backfill, and unread mail that
  arrived while the mailbox was unticked is not added.
- Prune still runs on inactive subscriptions, so their `feed.xml` keeps
  pointing at the current week.

**Decided by:**
- Owner #9.
- The owner confirmed resetting the cursor on re-tick in their follow-up
  answer.
- Pruning inactive subscriptions follows Owner #4.

### D10. What refresh adds

**Decision:**
- New emails are emails created since the cursor that are in the mailbox
  and unread.
- The client calls `Email/changes` from the stored state, taking
  `created` IDs and following `hasMoreChanges`. It then calls `Email/get`
  for those IDs and keeps the ones whose `mailboxIds` holds the mailbox
  and whose `keywords` lacks `$seen`.
- Emails moved into the mailbox are updates, not creations, so they are
  not added.
- **When the state is too old.** If the server answers
  `cannotCalculateChanges`, the client falls back to
  `Email/query {inMailbox, notKeyword:$seen, after: cursor's last receivedAt}`
  and starts a new state. This stays inside `fastmail`; the cursor
  carries both values.
- **Order of writes.** Refresh writes `feed.xml` first and saves the
  cursor second. If it stops between the two, the next run sees the same
  emails again. `feed` drops entries whose ID is already in `feed.xml`.

**Decided by:**
- Owner #8: only new unread emails.
- The facts (RFC 8620 §5.2 `/changes`) settle using `Email/changes`.
- failure-identity#step-3 keeps the fallback inside `fastmail`.
- The write order follows the Design for Replay tenet.

### D11. Atom documents

**Decision:** Every document of a subscription has these head elements:

- `<id>urn:mailfeed:mailbox:{mailboxId}</id>`
- a `<title>` that is the mailbox path joined with ` / `
- `<author><name>mailfeed</name></author>`

Each entry has these elements:

- `<id>urn:mailfeed:email:{emailId}</id>`
- `<title>`: the subject
- `<author>`: the first `from` name and email. With no `from`, the entry
  inherits the feed author.
- `<published>`: receivedAt
- `<updated>`: when the entry was added
- `<summary>`: the preview
- `<link rel="alternate">`: the message in Fastmail's web app

**Links between documents** are relative hrefs, such as
`initial-archive.xml` and `archive-2026w48.xml`. There is no `self`
link.

**The documents:**

| Document | `updated` | Archive marker | Links |
|---|---|---|---|
| `feed.xml` | The time of its last write | — | `prev-archive` |
| `archive-*.xml` | Its newest entry's `updated` | `<fh:archive/>` | `current` → `feed.xml`, and `prev-archive` |
| `initial-archive.xml` | Its newest entry's `updated` | `<fh:archive/>` | `current` → `feed.xml`, and no `prev-archive` (it ends the chain) |

- Archives have no `next-archive` link, so they never change once
  written.
- Archive `updated` comes from their entries, so the same entries always
  produce the same bytes.
- Entries are sorted by `updated` (newest first), then by `published`
  (newest first), then by ID.

**Message link.** The link is built from a template set by the flag
`-message-url`, with placeholders `{mailboxName}`, `{mailboxId}`,
`{threadId}` and `{emailId}`.
- The default is `https://app.fastmail.com/mail/{mailboxName}/{emailId}`.
- `{mailboxName}` is the subscribed mailbox's own name (not its path),
  path-escaped, so `Sent Items` becomes `Sent%20Items`.

**Decided by:**
- Owner #7 set the entry content.
- The owner set the `-message-url` default in their follow-up answer.
  Escaping the name is my call, because a mailbox name can contain
  spaces.
- Owner #1 asked for relative links.
- The facts (RFC 4287 §4.1.1 author rule; RFC 5005 §4 `fh:archive` and
  `current`) set the structure.
- Fixed bytes per input follow the Design for Replay tenet.

### D12. Prune: week buckets and the archive chain

**Decision:** Prune is a pure function,
`feed.Prune(doc, now) (kept, archives)`. It works like this:

1. The current week is `WeekOf(now)`. Entries with `updated` in the
   current week stay in `feed.xml`.
2. Every earlier entry goes into the archive for its own ISO week,
   `archive-<ISO year>w<ISO week, two digits>.xml`. For example, an entry
   from 2026-11-24 goes to `archive-2026w48.xml`. Weeks with no entries
   get no file.
3. Archives are chained from oldest to newest:
   - The oldest new archive's `prev-archive` is `feed.xml`'s current
     `prev-archive`.
   - Each later archive's `prev-archive` points to the archive before it.
   - `feed.xml`'s `prev-archive` becomes the newest new archive.
4. Prune writes the archives oldest first, then rewrites `feed.xml` last.
   Rewriting `feed.xml` is the commit point. If no entries move, nothing
   is written.

**When an archive file already exists:**
- If its bytes match what prune would write, prune skips it. This is a
  re-run after a stop between writes.
- If its bytes differ, prune stops before writing anything for that
  subscription. It reports
  `archive <path> exists with different content; feed.xml left unchanged`.

**Decided by:**
- Owner #4 chose week buckets.
- Owner #5 chose to date entries by `updated`.
- Owner prompt set the chain rules.
- The owner confirmed zero padding, so the files sort by name, in their
  follow-up answer.
- The write order and the conflict check follow the Design for Replay
  tenet.

### D13. Failures

**Decision:**
- No failure has an identity a caller compares. Every caller (the page,
  the CLI) reports the failure and stops that subscription's work.
- Rejected emails are data in the report, not failures.
- Each unit adds what it was doing, for example
  `refresh "Work/Clients": fastmail Email/changes: HTTP 401: …`.
- `fastmail` turns JMAP and HTTP errors into its own plain errors and
  keeps the outside message.

**CLI exit codes:**

| Exit code | Meaning |
|---|---|
| 0 | Done |
| 2 | Done, but emails were rejected. Read from the report data, not the error. |
| 1 | Any failure |

**Decided by:** failure-identity#step-1, #step-3 and #step-5.

### D14. HTTP surface

**Decision:**

| Route | What it does |
|---|---|
| `GET /` | Shows the mailbox tree as nested `<ol>`. Each `<li>` holds `<label><input type="checkbox" name="mailbox" value="{id}"> {name}</label>` and, if the mailbox has children, an `<ol>` of them. Siblings are ordered by `sortOrder`, then name. Ticked means an active subscription. |
| `POST /subscriptions` | Saves the form |
| `POST /refresh` | Runs refresh |
| `POST /prune` | Runs prune |
| `/feeds/…` | Serves `-out` read-only. `.xml` files are served as `application/atom+xml`. |

- `-addr` defaults to `127.0.0.1:8080`.
- `-state` and `-out` are required.

**Decided by:**
- Owner prompt (nested `<ol>` with checkboxes).
- Owner #1 (mailfeed serves the output).
- Owner #2 (no login, localhost by default).

### D15. Testing

**Decision:**

**Layers:**
- Unit tests.
- Black-box integration tests driven by Playwright. The owner calls these
  "E2E". In the guidance's terms they are black-box integration tests,
  because Fastmail is stood in for.
- No end-to-end layer against real Fastmail.
- No separate contract suite. The stand-in's responses are written to
  RFC 8621's shapes and are the record of what mailfeed relies on.
- Story 0 records this choice in `.bjornstack/conventions.md`.

**The first test** is a Playwright test of the walking skeleton.

**Black-box tests:**
- **Isolation.** Each test starts its own `mailfeed serve` process, built
  from the real binary, with its own temp `-state` and `-out` dirs and
  its own JMAP stand-in. The service reaches the stand-in only through
  `-session-url`. The token is fake, and nothing reaches Fastmail.
- **The stand-in.** The building agent chooses how to build it.
- **Fixtures.** They are synthetic, never captured from the owner's
  account, so no real mail enters the repository. The owner may swap in
  scrubbed captures later.
- **Budget.** One happy path and one unhappy path per feature boundary
  (save, refresh, prune). The CLI subcommands get one happy path each,
  run as processes from the same test runner.
- **Old data.** Tests that need old entries build `-state` and `-out`
  files as fixtures before the service starts. They don't import mailfeed
  packages or set a clock. Fixed times are in 2001, far from any week
  boundary of the day the test runs.

**Unit tests:**
- **Computations** are tested with real values and no doubles:
  - `feed.WeekOf`, `feed.Prune`, entry sorting, Atom rendering and
    parsing, and dedupe by ID
  - the Email→Entry mapping
  - building the mailbox tree and paths
  - the `fastmail` scrub rules, run on JSON bodies
- **Cases.** Many cases on one code path are table-driven.
- **Assertions.** Whole documents are compared, not single fields.
- **Times.** Computations take `now` as an argument.
- **The coordinator.** `Service` gets N+1 tests with doubles for all four
  collaborators.
- **`fastmail.Client`** is tested against an `httptest` server that
  returns RFC-shaped JSON.

**Time zones:**
- `WeekOf` and `Prune` are tested with times on both sides of UTC:
  - Monday 00:30 at UTC+2, which is still Sunday (the previous ISO week)
    in UTC
  - Sunday 21:00 at UTC−5, which is already Monday (the next ISO week)
    in UTC
  - an ISO year edge such as `2026-12-31T23:30:00-05:00`
- CI runs `go test ./...` and the Playwright suite twice: with
  `TZ=Pacific/Auckland` and with `TZ=America/Los_Angeles`.

**Decided by:**
- Owner prompt (Playwright, no Fastmail, unit tests for core logic, and
  the agent chooses the stand-in).
- testing#start-from-walking-skeleton, #layer-by-what-you-verify,
  #push-tests-down and #budget-each-layer.
- testing__black-box-integration#real-inside-stub-outside,
  #scope-data-per-test, #organize-by-feature and #one-happy-one-unhappy.
- time-in-tests#how-tests-get-times (1.1 for computations, 1.2 for
  Playwright fixtures) and #fixed-times-far-from-boundaries.
- testing__unit#step-2 and #step-3.
- utc-computation#test-east-and-west and #run-tests-in-other-zones.

**Tension, noted:** testing__black-box-integration#enter-through-public-interface
forbids seeding state through internal packages. The prune fixtures are
files written by the test, which time-in-tests#how-tests-get-times 1.2
allows. A controlled clock in the shipped binary would break
time-in-tests#controlled-clock-as-collaborator.

### D16. How the feature is cut

**Decision:**
- **Slice 0.** mailfeed is a new project, a deploy path never run, so it
  needs a slice 0.
- **The cut.** The whole feature is well over 500 lines. It has parts
  someone can use apart (refresh, prune). Before those, the owner works
  through several actions: see the mailboxes, tick and save, get feeds.
  So the business work is cut by part and by user action, and every
  slice is vertical.
- **Slice 1** is the first thing the owner does: seeing their mailboxes.

**Decided by:** thin-vertical-slice#needs-slice-zero, #one-slice-not-split
(cases 1 and 2) and #slice-one-useful-sooner.

## Stories

All stories are vertical except Story 0.

### Story 0 — Walking skeleton (slice 0)

The `mailfeed` binary builds, serves a page and is driven by Playwright
in CI. It does no business work.

**Acceptance criteria:**
- **Module.** It is a Go module named `mailfeed`, with the layout from D1
  (the empty packages may be left out until a story needs them).
- **Command.** `go run ./cmd/mailfeed serve -state <dir> -out <dir>`
  listens on `-addr` (default `127.0.0.1:8080`). `GET /` answers 200
  with an HTML page titled `mailfeed`.
- **Bad arguments.** A missing `-state` or `-out` exits 1 with a message
  that names the missing flag.
- **Playwright suite.**
  - The suite in `e2e/` builds the binary and starts it per test on a
    free port with fresh temp dirs.
  - It loads `/` and sees the title.
  - The process is stopped after each test.
- **Repeatable.** One command runs the suite (document it in
  `README.md`).
- **CI.** CI runs `go test ./...` and the Playwright suite under
  `TZ=Pacific/Auckland` and under `TZ=America/Los_Angeles`.
- **Conventions file.** `.bjornstack/conventions.md` records the test
  layers from D15:
  - unit and black-box integration (Playwright)
  - no contract layer
  - no end-to-end layer against real Fastmail

### Story 1 — See my Fastmail mailboxes as a tree (vertical)

**Acceptance criteria:**
- **Configuration.**
  - `serve` reads `MAILFEED_FASTMAIL_TOKEN`. If it is unset, it exits 1
    with a message naming the variable.
  - `-session-url` defaults to `https://api.fastmail.com/jmap/session`.
- **`fastmail.Client.Mailboxes`.**
  - It fetches the session and then `Mailbox/get` for all mailboxes.
  - It scrubs the mailboxes per D7.
  - It returns `[]fastmail.Mailbox` and the rejected mailboxes with
    their problems.
- **The page.** `GET /` renders the tree per D14:
  - nested `<ol>`
  - one checkbox per mailbox, all unticked
  - siblings ordered by `sortOrder`, then name
- **Rejected mailboxes.** They, and the children cut off with them, are
  listed under the tree with ID, name and problems.
- **Fastmail failures.**
  - If the session or `Mailbox/get` fails, the page answers 502. It
    shows a message naming what failed and the HTTP status or JMAP error
    type, per D13.
  - No token appears in any output.
- **Unit tests.**
  - The tree builder, path segments and scrub rules are table-driven
    with real values. Cases: a valid tree; an empty name; `..`; a
    parent ID that isn't in the list; a cycle; `/` in a name.
  - The client is tested against `httptest` with RFC 8621-shaped JSON.
- **Playwright, happy path.** The stand-in serves three levels, for
  example Inbox, Work › Clients › Acme, and Archive. The test asserts
  each name's `<li>` sits in the right `<ol>`, with a checkbox whose
  value is the mailbox ID.
- **Playwright, unhappy path.** The stand-in answers the session request
  with 401. The page shows an error that mentions 401, and no tree.

### Story 2 — Tick mailboxes and keep the choice (vertical)

**Acceptance criteria:**
- **Form.** The tree is in a form with a Save button that posts to
  `POST /subscriptions` with every ticked ID.
- **`subscription.Store`** keeps `<state>/subscriptions.json` per D3.
  Each write goes to a temp file that is renamed into place.
  - **Newly ticked IDs** create a record with `active=true`,
    `initialised=false` and a path built from the mailbox's ancestors'
    segments per D8.
  - **Unticked IDs** become `active=false`.
  - **Re-ticked IDs** become `active=true`. Story 3 resets their cursor.
- **Path conflicts.** If a path is already used by another subscription,
  that mailbox is refused. The result names both mailboxes, and the
  other choices still save.
- **After saving.** The page redirects to `/`, and ticked boxes show as
  ticked from the store.
- **Lock.** Every Save takes the D4 lock.
- **Unit tests.**
  - Store tests use temp dirs: round trip; untick keeps the path;
    re-tick keeps the path; path conflict.
  - Path building is a computation test.
- **Playwright, happy path.** Tick Inbox and Acme, then save. Reload:
  both are still ticked. Untick Inbox, then save and reload: only Acme
  is ticked.
- **Playwright, unhappy path.** The state dir is read-only. Saving shows
  an error that names `subscriptions.json`, and the boxes show the
  earlier saved state.

### Story 3 — First save creates the folder and its feeds (vertical)

**Acceptance criteria:**
- **Backfill.** Save runs the D8 steps for each subscription with
  `initialised=false`.
  - `fastmail.Client` provides `Unread(ctx, mailboxID)`, which returns
    the cursor first and then all unread emails, following
    `Email/query` pages and with emails scrubbed per D7.
  - Rejected emails are left out and reported.
- **Files.** `feed` writes `<out>/<path>/initial-archive.xml` and
  `<out>/<path>/feed.xml` exactly as D11 describes.
  - `initial-archive.xml` holds every unread email:
    - `published` is `receivedAt`, `updated` is `now`
    - it has `fh:archive` and `current` → `feed.xml`, and no
      `prev-archive`
  - `feed.xml` has no entries and has `prev-archive` →
    `initial-archive.xml`.
  - A mailbox with no unread mail still gets both files.
- **Directories.** Folders mirror the tree, such as
  `<out>/Work/Clients/Acme/`. An ancestor that isn't ticked gets a
  directory but no feed files.
- **Re-tick.** Ticking an already initialised mailbox again does no
  backfill. Its cursor is reset to the current Email state (D9).
- **Serving.** `/feeds/<path>/feed.xml` serves the file as
  `application/atom+xml`, and each ticked mailbox on `/` links to its
  `feed.xml`.
- **Results page.** After Save it shows, per mailbox: the backfill count,
  the rejected email IDs with their problems (per D7's cap), and any
  error.
- **Clock.** The handler reads the clock once, as UTC, and passes `now`
  in (D6).
- **Unit tests.**
  - Atom rendering of initial and empty documents is compared whole
    against expected XML.
  - The Email→Entry mapping: no `from`; empty subject; `from` with a
    name and with no name; a mailbox name with a space, which is escaped
    in the link.
  - `Service.Save`: N+1 tests with doubles for the client, store, feeds
    and lock. One error test per collaborator, plus a test where the
    record stays `initialised=false` when the feed write fails.
- **Playwright, happy path.**
  - The stand-in has 2 unread emails and 1 read email in Acme.
  - Tick Acme and save.
  - The test fetches the files through `/feeds/` and parses them:
    - `initial-archive.xml` has exactly the 2 unread entries, with the
      right titles, authors and `published`. Each link is
      `https://app.fastmail.com/mail/Acme/{emailId}`.
    - `feed.xml` is empty with `prev-archive` = `initial-archive.xml`.
- **Playwright, unhappy path.**
  - One of the stand-in's unread emails has no `receivedAt`.
  - Save writes the other email, and the page lists the bad email's ID
    with the problem `receivedAt`.

### Story 4 — Refresh adds new unread mail to feed.xml (vertical)

**Acceptance criteria:**
- **Finding new mail.** `fastmail.Client.NewUnread(ctx, mailboxID, cursor)`
  implements D10, including the `cannotCalculateChanges` fallback. It
  returns the new cursor, the emails and the rejections.
- **`Service.Refresh(ctx, now)`.** For each active subscription:
  1. Finish its backfill if `initialised=false`.
  2. Otherwise get the new unread emails.
  3. Add them to `feed.xml` with `updated=now`. IDs already in
     `feed.xml` are skipped.
  4. Write `feed.xml`, then save the cursor.

  Inactive subscriptions are skipped. One subscription failing doesn't
  stop the others.
- **Triggers.**
  - A Refresh button on `/` posts to `POST /refresh` and shows the
    report: added count per mailbox, rejected IDs and errors.
  - `mailfeed refresh -state … -out …` prints the same report on stdout
    and errors on stderr. It exits 0, 2 or 1 per D13.
- **Lock.** CLI and server runs take the D4 lock.
- **Unit tests.**
  - `feed` append: dedupe, ordering and the whole document.
  - `NewUnread` against `httptest`:
    - created emails, filtered by mailbox and `$seen`
    - `hasMoreChanges` pages
    - the `cannotCalculateChanges` fallback
  - `Service.Refresh`: N+1 tests with doubles.
  - A test that a failed cursor save after a `feed.xml` write leads to
    no duplicates on the next run.
- **Playwright, happy path.**
  - After Story 3's setup, the stand-in advances its state with one new
    unread email in Acme, one new read email in Acme, and one new unread
    email in Inbox, which isn't ticked.
  - Click Refresh.
  - `feed.xml` gains exactly the Acme unread entry, and `prev-archive`
    is unchanged.
- **Playwright, unhappy path.** One new email has an empty `id`. The
  other new email is added, and the report lists the rejection. A second
  Refresh adds nothing.
- **CLI test.** One black-box test runs `mailfeed refresh` against the
  stand-in and asserts exit 0 and the new entry in `feed.xml`.

### Story 5 — Prune moves past weeks into archives (vertical)

**Acceptance criteria:**
- **`feed.WeekOf` and `feed.Prune`.** They implement D12 as pure
  functions of the document and `now`.
- **`Service.Prune(ctx, now)`.** It runs for every initialised
  subscription, active or not. It writes per D12: archives oldest first,
  `feed.xml` last, skipping identical archives, and stopping that
  subscription when an archive differs.
- **Triggers.**
  - A Prune button on `/` posts to `POST /prune` and shows, per mailbox,
    the archives written or the error.
  - `mailfeed prune -state … -out …` does the same on stdout and stderr.
    It exits 0 or 1. It doesn't need the Fastmail token.
- **Lock.** Every run takes the D4 lock.
- **Unit tests.** Table-driven, with whole documents compared:
  - Week edges east and west of UTC (per D15).
  - The ISO year edge: `2026-12-31T23:30:00-05:00` is
    `2027-01-01T04:30Z`, which is ISO week 2026w53.
  - Entries spread over three past weeks with an empty week between give
    three archives chained oldest to newest. The oldest archive points
    to the old `prev-archive`, and `feed.xml` points to the newest.
  - Nothing to move gives no writes.
  - A re-run after a stop between writes gives the same files.
  - An existing archive with different bytes is refused, and `feed.xml`
    is unchanged.
- **Unit tests (coordinator).** `Service.Prune` gets N+1 tests with
  doubles.
- **Playwright, happy path.**
  - Fixture files, written by the test before start, describe one
    subscription in state and `out`. Its `feed.xml` has `prev-archive` →
    `initial-archive.xml` and entries with `updated` in 2001 weeks 10
    and 12.
  - The test also adds one entry through a Refresh, so it has
    `updated=now`.
  - Click Prune. These now exist:
    - `archive-2001w10.xml` with `prev-archive` → `initial-archive.xml`
    - `archive-2001w12.xml` with `prev-archive` → `archive-2001w10.xml`
  - `feed.xml` holds only the entry added now, with `prev-archive` →
    `archive-2001w12.xml`.
- **Playwright, unhappy path.**
  - A fixture `archive-2001w10.xml` with other content already exists.
  - Prune reports that file. `feed.xml` and the fixture are
    byte-for-byte unchanged, and no `archive-2001w12.xml` exists.
- **CLI test.** One black-box test runs `mailfeed prune` on the fixture
  and asserts exit 0 and the same files as the happy path.

## Open items for the owner

- **Week zone (D6).** Weeks are cut in UTC until the owner names their
  zone. Changing it later only touches `feed.WeekOf`, and this document
  then records which zone and why.
