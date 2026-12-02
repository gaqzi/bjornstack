# Mail-to-feed service: design and stories

The binary is named `mailfeed` (Owner, review answer O5).

## What it is for

The owner reads newsletter folders from Fastmail in their own feed
reader. They are the only user. The service reads chosen Fastmail
mailboxes over JMAP and writes one Atom feed per mailbox into an output
directory. The feed is archived per RFC 5005: `feed.xml` holds recent
entries, and a chain of `prev-archive` links leads back through
weekly archives to `initial-archive.xml`. A separate web server or sync
tool serves the output directory; this service doesn't.

**Out of scope** (owner, answers 1, 2 and 4):
- Serving the feeds over HTTP.
- More than one user, logins, and access from anything other than
  localhost.
- Any write to Fastmail. JMAP is used read-only, so the service never
  marks mail read and never moves or deletes it.

## How to read the decisions

Each design choice says **what was decided** and **who decided it**,
using one of these labels:

- **Owner (answer N)**: your answer to question N in the interview.
- **Owner (prompt)**: your first request.
- **`<strategy>#<step>`**: a step in the project's engineering guidance.
- **Fact**: a standard or protocol settles it (RFC 4287 Atom, RFC 5005
  feed paging and archiving, RFC 8620/8621 JMAP).
- **Owner (review O1–O5)**: your answers to the questions asked after the
  first draft. They are listed in
  [Settled after review](#settled-after-review).

---

## Design choices

Choices are listed in dependency order: each one comes after the
choices it depends on.

### D1. Feeds per mailbox, folders mirror mailbox paths

- **Decision:** each selected mailbox gets its own directory in the
  output dir. The directory path mirrors the mailbox's path in Fastmail;
  for example, `Newsletters/Tech` becomes `<out>/Newsletters/Tech/`.
  Each directory holds that mailbox's `feed.xml`, `initial-archive.xml`
  and `archive-*.xml`. A selected child mailbox's directory sits inside
  its parent's directory. They don't clash, because feed files are
  always `*.xml` files and never directories.
- **Who:** Owner (prompt), items 3–5.

### D2. Folders are keyed by mailbox ID; the path is fixed at first selection

- **Decision:** a folder's identity is its JMAP mailbox ID. Its output
  path is taken from the mailbox's path when the mailbox is first
  selected, and it never changes afterwards. If the mailbox is renamed
  or moved in Fastmail, the service keeps writing to the old path. If
  the mailbox is unchecked and checked again, it also keeps the old
  path.
- **Who:** Owner (answers 7 and 8).
- **Path segments:** each mailbox name becomes one directory name. These
  characters are percent-encoded: `/`, `\`, NUL, a leading `.`, and
  `%`. Any other name is used as it is.
  - **Who:** scrub-on-entry#step-3. A mailbox name is outside data that
    the service uses as a filesystem path, so the service must define
    which values are valid. The encoding itself: Owner (review O3).
- **Path collisions:** selecting a mailbox whose path is already used
  by another folder is refused. This can happen when a renamed
  mailbox's old path is taken by a new mailbox. The page names both
  mailboxes, and nothing is saved.
  - **Who:** scrub-on-entry#step-4 (reject the input and save nothing)
    and Owner (review O3).

### D3. Packages and their names

```
cmd/mailfeed/    main: flag parsing, wiring, HTTP handlers, CLI subcommands
fastmail/        JMAP client; translates JMAP JSON into fastmail.Mailbox and fastmail.Message
feed/            pure Atom documents and archive-chain logic (feed.Entry, feed.Chain, feed.Prune, ...)
subscription/    which mailboxes are selected, their output paths and high-water marks
syndication/     coordinator: select, refresh and prune; event log; projector that writes the output dir
e2e/             Playwright (TypeScript) black-box tests
```

- **Decision:** the names above.
  - **Who:** Owner (answer 11).
  - The split into domains: domain-first-packaging#identify-domains and
    domain-first-packaging#name-for-domain.
- **The web handlers live in `cmd/mailfeed`, not in a package named
  `web` or `http`.** They are thin coordination over `syndication`.
  - **Who:** domain-first-packaging#name-for-domain. A package named
    after a technical role, such as `web`, is what that step rules out.
- **Imports point inward.** `feed`, `subscription` and `fastmail` never
  import each other. `syndication` imports all three and translates
  between them; for example, it turns a `fastmail.Message` into a
  `feed.Entry`. `cmd/mailfeed` imports `syndication` and `fastmail`.
  - **Who:** domain-first-packaging#no-sibling-domain-imports.
- **No JMAP type appears outside `fastmail`.** Its exported surface is
  `fastmail.Client`, `fastmail.Mailbox` and `fastmail.Message`. Exported
  names extend the package name: `feed.Entry`, not `feed.FeedEntry`.
  - **Who:** domain-first-packaging#wrap-external-at-boundary and
    domain-first-packaging#exports-extend-package-name.
- **Each type lives where its rules are enforced:**
  - `fastmail` enforces what a valid message is (see D9).
  - `feed` enforces chain links and week grouping.
  - `subscription` enforces one path per folder and no collisions.
  - **Who:** domain-first-packaging#type-where-invariants-enforced.

### D4. The event log is the source of truth; XML files are projections

- **Decision:** every change is first stored as an event in an
  append-only JSON Lines file, `<state>/events.jsonl`. The following are
  all current state derived from that log by one projector:
  - the selection state
  - each folder's high-water mark
  - every XML file in the output dir

  The projector can rebuild all of it from the log.
  - **Who:** Owner (answer 10); tenet design-for-replay.
- **The log lives in a state dir, not the output dir.** It's set with
  `--state-dir`, which defaults to `$XDG_STATE_HOME/mailfeed`.
  - **Who:** Owner (answer 1). The output dir is published by another
    server, so private state can't live there.
- **Events.** Names are in the past tense. Each event is a fact that
  was decided at the time:

  | Event | Fields |
  |---|---|
  | `FolderSelected` | `mailboxId`, `path []string`, `at` |
  | `FolderDeselected` | `mailboxId`, `at` |
  | `InitialArchiveFetched` | `mailboxId`, `highWater`, `at` |
  | `EntryAdded` | `mailboxId`, `place` (`initial` or `feed`), `entry`, `at` |
  | `HighWaterMoved` | `mailboxId`, `highWater`, `at` |
  | `EntriesArchived` | `mailboxId`, `week` (e.g. `2026-W48`), `entryIds[]`, `at` |
  | `Tombstone` | `removes []eventId`, `reason`, `at` |

  - Each event has an `eventId`: its line's sequence number and its
    index within the line.
  - The `entry` in an `EntryAdded` event holds everything a rebuild
    needs: `emailId`, `title`, `author`, `receivedAt`, and `content`
    with its content type. The rebuild never calls Fastmail.
  - Each email gets its own `EntryAdded` event, so a tombstone can
    remove one email without touching the others. All of a folder's
    events from one operation still go in one line.
  - An `EntriesArchived` event that names an entry a tombstone has
    removed doesn't break the rebuild: the projector ignores IDs it
    doesn't know.
  - **Who:** tenet design-for-replay ("Relying on another system"). A
    mailbox doesn't keep its inputs unchanged, because the owner may
    delete or move mail, so the service's own event must keep what it
    needs.
- **File rules:**
  - Each line holds every event from one write, and the line is fsynced
    before anything reacts to it.
  - A cut-off last line is ignored on reading.
  - The projector records the last sequence number it finished in
    `<state>/projector.checkpoint`.
  - The log is only appended to.
  - **Who:** tenet design-for-replay ("Small systems too").
- **Tombstones:** removals go through `Tombstone` from the start.
  1. The tombstone is stored first.
  2. A reaction then removes the named events from the log. This is the
     only time the log is rewritten other than by appending, and it is
     done atomically through a temporary file and a rename.
  3. The projector removes what those events put into the output.

  The tombstone stays in the log. It records what was removed, why and
  when, but not the removed content.
  - **Who:** tenet design-for-replay, rule 3 and "Tombstone".

### D5. Who owns the shared data

The following pieces of data are touched by more than one part:

- the event log
- the output dir
- the selection state, which the page shows and the commands read

- **Decision:** `syndication` is the only owner of all three.
  - Only `syndication` appends to the log, and only its projector
    writes the output dir.
  - The page and the CLI reach them only through `syndication`'s
    exported operations: `Folders`, `Save`, `Refresh`, `Prune`,
    `Rebuild` and `Forget`.
  - `subscription` and `feed` compute new state from events. They never
    touch disk.
  - **Who:** boundary-communication#single-owner,
    boundary-communication#explicit-contract and
    boundary-communication#remove-back-doors.
- **The web server and cron-run CLI processes can collide.** Every
  operation that changes state takes an exclusive `flock` on
  `<state>/lock` for as long as it runs. If the lock is already held,
  the operation fails at once with a message naming the lock path. The
  page shows "another mailfeed run is in progress, try again". The CLI
  exits with code 1.
  - **Who:** boundary-communication#single-owner. The log has one owner
    across processes, so only one writer can run at a time.
  - Failing at once rather than waiting: Owner (review O4).
- **The web server loads state for each request.** It replays the log
  under the lock, so it picks up changes from CLI runs and never keeps
  a stale copy in memory.

### D6. What happens when a run stops halfway

- **Decision:**
  - **Per folder:** a command works one folder at a time, in this order:
    fetch from Fastmail, store that folder's events in one line, then
    project. Reading from Fastmail changes nothing, so doing it before
    the store is safe.
  - **Failure in one folder:** the events already stored for earlier
    folders stay. The failing folder stores nothing. The other folders
    still run. The command reports every failed folder by path and
    mailbox ID and exits with code 1. The page lists every failed
    folder.
  - **Crash between storing and projecting:** on its next start, any
    `mailfeed` process projects the events after the checkpoint before
    doing anything else.
  - **Crash while writing a file:** every XML file is written to a
    temporary file in the same directory, fsynced, then renamed into
    place. A reader sees either the old file or the new one, never half
    of one.
  - **Who:** tenet design-for-replay, rules 2 and 4 and "Storing the
    event is the moment of change".

### D7. Which clock decides a date

- **Times used:**
  - "Since last check" and an entry's age both use the email's JMAP
    `receivedAt`: the time the email reached Fastmail. The time it
    reached this service is not kept.
  - The prune cutoff compares `receivedAt` with the service's clock.
  - **Who:** Owner (answers 5 and 9), which give received time as the
    measure; utc-computation#convert-to-utc-on-entry, which says the
    design must state which of the two times it keeps.
- **Every instant is UTC on entry:**
  - JMAP `UTCDate` is parsed into UTC.
  - The clock is read as `time.Now().UTC()`, once per command, in
    `syndication`, and passed to every computation that needs it.
  - No sender's offset is kept, because nobody reads a time by it.
  - **Who:** utc-computation#convert-to-utc-on-entry,
    utc-computation#keep-offset-people-read and
    time-in-tests#clock-in-coordination-only.
- **ISO weeks are worked out in UTC.** You left the zone to the
  session's rules (answer 9), and those rules settle it. An archive's
  week groups entries in a file name that the feed reader reads. It
  isn't read against one person's clock, so no single zone is the
  point. The week function converts every value to UTC itself and
  doesn't trust its callers to have done so.
  - **Who:** utc-computation#utc-unless-one-zone-matters and
    utc-computation#compute-in-its-zone.
- **"Older than 1 week" means elapsed time:** `now − receivedAt >
  168h`. An entry exactly 168 hours old stays in the feed. No date is
  involved.
  - **Who:** Owner (answer 9) sets received time as the measure. The
    strict `>` is Fact: it is the plain reading of "older than".
- **Output files carry UTC times written as `Z` instants.**
  - **Who:** utc-computation#local-time-only-for-people.

### D8. Atom documents and the archive chain

- **Every document is RFC 4287 Atom.** RFC 5005 links are written as
  relative hrefs.
  - **Who:** Owner (answer 1).
- **`feed.xml`:**
  - `<link rel="self" href="feed.xml"/>`
  - `<link rel="prev-archive" href="…"/>`, pointing to the newest
    archive, or to `initial-archive.xml` until a week archive exists
    (Owner, prompt item 5).
- **Archives** (`initial-archive.xml` and `archive-YYYYwWW.xml`):
  - `<fh:archive/>`
  - `<link rel="current" href="feed.xml"/>`
  - `<link rel="self" href="…"/>`
  - a `prev-archive` link, except in `initial-archive.xml`, which ends
    the chain.
  - **Who:** Fact, RFC 5005 §4. Archive documents carry `fh:archive`,
    and `current` points to the subscription document.
- **No `next-archive` links.** Writing them would mean editing the
  previous archive every time a new one is made, and RFC 5005 makes
  them optional.
  - **Who:** Fact (RFC 5005 §4: MAY).
- **Feed, entry and author fields:**
  - All documents of one folder share one `atom:id`:
    `urn:x-mailfeed:feed:<mailboxId>`.
  - Feed `title` is the folder path joined with ` / `.
  - Feed `author` is `mailfeed`.
  - Entry `id` is `urn:x-mailfeed:email:<emailId>`.
  - Entry `title` is the subject. An empty subject becomes `(no subject)`.
  - Entry `author` is the From name and address.
  - Entry `updated` is `receivedAt`.
  - Entry content is the HTML body as `type="html"`. If there is no
    HTML body, the text body is used as `type="text"`. If there is
    neither, the content is empty.
  - **Who:** Fact, RFC 4287. It requires a permanent, unique `id`, a
    `title`, `updated`, and an author at feed or entry level. Body
    choice: Owner (answer 6).
- **Feed `updated`** is the newest entry's `receivedAt`. If there are
  no entries, it is the `at` of the last event that changed the
  document, so a rebuild writes the same bytes.
  - **Who:** tenet design-for-replay, rule 4: a rebuild gives the same
    state.
- **Entries are sorted newest first, with ties broken by email ID.**
  - **Who:** Fact. RFC 4287 sets no order, so this is chosen for
    deterministic output.
- **Archive file names use the ISO year and a two-digit week:**
  `archive-2026w53.xml` and `archive-2027w01.xml`. The two-digit week
  makes the files sort in order.
  - **Who:** Owner (prompt) for the shape; Owner (review O3) for the
    zero padding.

### D9. First save, refresh and the high-water mark

- **First save.** When a mailbox is selected for the first time ever,
  the service does two things:
  - It fetches every email in the mailbox without `$seen`.
  - It records a high-water mark: the newest `receivedAt` among *all*
    emails in the mailbox, read or not.

  `initial-archive.xml` gets the unread emails. `feed.xml` is empty and
  its `prev-archive` points to `initial-archive.xml`.
  - **Who:** Owner (prompt, items 3 and 5).
- **Refresh** queries `Email/query { inMailbox, after: highWater }`.
  JMAP's `after` includes emails received exactly at that time, so
  emails already in that folder's events are dropped by ID. Refresh
  adds every new email, read or not, and moves the high-water mark
  forward. Because the high-water mark covers read mail too, the first
  refresh doesn't pull in old read mail.
  - **Who:** Owner (answer 5); Fact, RFC 8621 §4.4.1 (`after` is "same
    or after").
- **Unchecking** stores `FolderDeselected`. The folder's files stay,
  and refresh skips it.
  - **Who:** Owner (answer 7).
- **Re-checking** stores `FolderSelected` but doesn't fetch an initial
  archive again. The folder's existing high-water mark stays, so the
  next refresh picks up all mail received since then, including mail
  that arrived while the folder was unchecked.
  - **Who:** Owner (answer 7).
- **Known limit:** mail moved into a folder from elsewhere keeps its
  original `receivedAt`. If that time is older than the high-water mark,
  refresh doesn't pick the email up. This follows from answer 5 ("any
  email that arrived").
- **A selected mailbox that no longer exists in Fastmail** fails that
  folder's refresh with a message naming the mailbox ID and its path. On
  the page, it is listed separately under "Selected but missing in
  Fastmail".
  - **Who:** failure-identity#step-5 (a message a person can act on).
    Missing data is not silently skipped: scrub-on-entry#step-4.

### D10. Prune

- **Decision:** prune is a pure function in `feed`:

  ```go
  feed.Prune(chain feed.Chain, now time.Time) (feed.Chain, []feed.Archived)
  ```

  1. It selects the entries in `feed.xml` that are older than 168 hours.
  2. It groups them by the ISO week of `receivedAt`, in UTC.
  3. It handles the weeks oldest first:
     - **The week already has an archive:** the entries are added to it.
       A second run in the same week appends to that week's archive.
     - **The week has no archive and is newer than the newest archive,
       or only `initial-archive.xml` exists:** a new
       `archive-YYYYwWW.xml` is created. Its `prev-archive` is
       `feed.xml`'s current `prev-archive`, and `feed.xml`'s
       `prev-archive` then points to the new file.
     - **The week has no archive and is older than the newest archive:**
       the entries go into the newest archive. This only happens after a
       re-check or with odd `receivedAt` values. It keeps the chain
       append-only, so no file in the middle of the chain is ever
       inserted or relinked. **Who:** Owner (review O2).
  4. `syndication` stores one `EntriesArchived` event per week, all in
     one line per folder, and the projector rewrites the files involved.

- **Who:**
  - Prompt item "prune" and Owner (answer 9): received time, one archive
    per item-week, appending on a second run.
  - time-in-tests#clock-in-coordination-only: `now` is passed in.

### D11. Data from Fastmail is scrubbed on entry

- **Decision:** `fastmail` checks the fields the service acts on, and
  nothing else:
  - **Mailbox:** `id`, `name`, `parentId`. The `id` must not be empty;
    the parent must exist or be null; there must be no cycles.
  - **Email:** `id`, `mailboxIds` (must contain the queried mailbox),
    `receivedAt` (must parse as `UTCDate`), `subject`, `from`,
    `htmlBody`, `textBody` and `bodyValues`. Every referenced body part
    must be present in `bodyValues`.

  Other fields are not decoded. Every violation in a record is reported
  together, naming the email ID and the field.
  - **Who:** scrub-on-entry#step-2, scrub-on-entry#step-3,
    scrub-on-entry#step-4, scrub-on-entry#step-5 and
    scrub-on-entry#step-6.
- **One bad email in a fetch:**
  - **Decision:** the whole fetch for that folder is rejected, and that
    folder stores nothing, so nothing half-saved reaches a feed. The
    message shows at most 20 bad emails and gives the totals; for
    example: "3 errors in 140 emails; all shown".
  - **Who:** Owner (review O1), choosing scrub-on-entry#step-4's
    default.
- **Transport and auth failures** stop the fetch at once. They are
  reported as that failure alone, not as violations against records.
  - **Who:** scrub-on-entry#step-4.

### D12. How failures reach callers

- **Decision:** no failure gets an identity a caller can compare. Each
  failure is a message that names what failed and the values involved.
  For example:

  ```
  refresh "Newsletters/Tech" (mailbox M12): fastmail: Email/query: 401 Unauthorized, check FASTMAIL_TOKEN
  ```

  Every caller does the same thing with any failure: the page shows it,
  and the CLI prints it and exits with code 1. `fastmail` keeps the
  JMAP or HTTP message text, but not its type.
- **Who:** failure-identity#step-1, failure-identity#step-3 and
  failure-identity#step-5. No caller handles one failure differently,
  so none needs an identity.
- **Exception:** the lock-held case (D5) is the one failure the page
  words differently. It is a `syndication.ErrBusy` value compared with
  `errors.Is`.
  - **Who:** failure-identity#step-1 (a caller handles it differently)
    and failure-identity#step-2.

### D13. Running it

- **Commands:**

  ```
  mailfeed serve   --port 8080 --out DIR --state-dir DIR
  mailfeed refresh --out DIR --state-dir DIR
  mailfeed prune   --out DIR --state-dir DIR
  mailfeed rebuild --out DIR --state-dir DIR
  mailfeed forget  EMAIL_ID --reason TEXT
  ```

  - **Who:** Owner (answer 3): CLI subcommands for cron or launchd,
    plus page buttons. `rebuild` and `forget` come from tenet
    design-for-replay; see S8 and S9.
- **Access:** `serve` binds `127.0.0.1` only, and no flag changes the
  host. There is no auth.
  - **Who:** Owner (answer 2).
- **Configuration:** the token comes from `FASTMAIL_TOKEN` and is
  never logged or written to any file. The session URL comes from
  `--session-url` and defaults to
  `https://api.fastmail.com/jmap/session`. Tests point it at the fake
  (D14).
  - **Who:** time-in-tests#controlled-clock-as-collaborator. It applies
    by analogy: the outside service is chosen where the program is
    wired up. Nothing in the shipped program reads a test-only
    setting.
- **The page** is `GET /`. It shows every mailbox, nested:
  - Each level is an `<ol>`. Each `<li>` holds a checkbox with
    `name="mailbox"` and the mailbox ID as `value`, and a label showing
    the mailbox name.
  - Boxes for selected folders are checked.
  - It has a Save button (`POST /selection`), a Refresh button
    (`POST /refresh`) and a Prune button (`POST /prune`).
  - Each POST renders the page again with a result panel. The panel
    lists, for each folder, the entries added or archived, or the error.
  - **Who:** Owner (prompt, item 2; answer 3).

### D14. How it is tested

- **Layers:**
  - Unit tests cover computation and coordination.
  - Black-box integration tests start the real binary and stub Fastmail.
    You call these "E2E", and they live in `e2e/`.
  - A consumer contract suite checks the JMAP calls the service relies
    on.
  - No test anywhere reaches real Fastmail, except the opt-in contract
    run below.
  - Slice 0 records these layer choices in `.bjornstack/conventions.md`.
  - **Who:**
    - testing#layer-by-what-you-verify. Your "E2E with Playwright, never
      Fastmail" is a black-box integration test in that step's terms.
    - Owner (prompt): never hit Fastmail; Playwright.
    - Owner (answer 12): TypeScript `@playwright/test` in `e2e/`.
- **Stubbing Fastmail:** a fake JMAP server written in Go, in
  `fastmail/fastmailtest`, with a `cmd/fakejmap` command for Playwright
  to start.
  - It serves what `fastmail` uses: the session resource,
    `Mailbox/get`, `Email/query` with `inMailbox`, `notKeyword` and
    `after`, and `Email/get` with body values.
  - The responses are built from captured Fastmail responses, with
    personal data removed, kept in `fastmail/testdata/`.
  - Each test loads a scenario (mailboxes and emails) through
    `POST /_scenario`, and adds emails between steps through
    `POST /_emails`.
  - **Who:** Owner (prompt) leaves the approach to the agent;
    testing__black-box-integration#real-inside-stub-outside.
- **The fake keeps state, so it must behave like Fastmail.** A Go
  contract suite in `fastmail/` drives `fastmail.Client` through the
  calls the service uses:
  - mailbox tree
  - unread query
  - `after` including emails received exactly at that time
  - body values
  - a 401 on a bad token

  It runs against the fake every time. It runs against real Fastmail
  only when `MAILFEED_CONTRACT_TOKEN` is set. That run is read-only,
  never part of CI, and a manual check by the owner.
  - **Who:** compliance-test-suites#step-1 and compliance-test-suites#step-2
    (a stateful double); testing__contract#step-2 (only what we use).
- **Black-box test budget:** one happy path and one unhappy path per
  feature: selection, refresh, prune. Each story lists its two tests.
  - **Who:** testing__black-box-integration#one-happy-one-unhappy and
    testing#budget-each-layer.
- **Test isolation:** each Playwright test gets its own:
  - temporary output dir and state dir
  - fake JMAP server on a free port
  - `mailfeed serve` process on a free port

  These are started by a test-scoped fixture. Nothing is shared between
  tests, so they run in parallel.
  - **Who:** isolated-test-execution#step-1, isolated-test-execution#step-2
    and testing__black-box-integration#scope-data-per-test.
- **Test files are grouped by feature:** `e2e/selection.spec.ts`,
  `e2e/refresh.spec.ts`, `e2e/prune.spec.ts`.
  - **Who:** testing__black-box-integration#organize-by-feature.
- **Unit tests for computation**, with real values and no doubles:
  - `feed`: Atom output, chain links, ISO week, `Prune`.
  - `subscription`: applying events, building the mailbox tree, path
    collisions.
  - `fastmail`: decoding and scrubbing captured JSON.
  - The event-line codec.
  - **Who:** testing__unit#step-2.
- **Unit tests for coordination:** `syndication` operations get doubles
  for every direct collaborator: the Fastmail client, the event store,
  the projector and the clock. That gives N+1 tests per operation.
  - **Who:** testing__unit#step-3.
  - The event store double keeps state, so it passes the same
    compliance suite as the JSONL store: compliance-test-suites#step-1.
- **Time in tests:**
  - Prune decisions are tested in `feed` with `now` passed in:
    time-in-tests#how-tests-get-times, case 1.
  - The black-box prune test uses emails received in 2020 (archived)
    and emails received one hour before the test starts (kept). Both
    are far from the 168-hour boundary, and the real clock runs:
    time-in-tests#how-tests-get-times, case 2, and
    time-in-tests#fixed-times-far-from-boundaries.
- **ISO-week tests on both sides of UTC:**
  - `2026-03-02T00:30:00+02:00`: Monday locally, Sunday in UTC, so it
    falls in W09.
  - `2026-03-01T21:00:00-05:00`: Sunday locally, Monday in UTC, so it
    falls in W10.
  - The year turn: `2026-12-31T12:00:00Z` → `2026w53`, and
    `2027-01-04T00:00:00Z` → `2027w01`.
  - **Who:** utc-computation#test-east-and-west.
- **`make test` runs the Go suite twice**, with `TZ=Asia/Tokyo` and
  `TZ=America/New_York`.
  - **Who:** utc-computation#run-tests-in-other-zones.

### D15. How the feature is sliced

- **Slice 0 is needed.** This is a new project with a new deploy path:
  a Go binary, a local HTTP server and a Playwright harness. Slice 0
  proves that path works and nothing more.
  - **Who:** thin-vertical-slice#needs-slice-zero and
    thin-vertical-slice#slice-zero-wires-only.
- **The cut:** the feature has parts you can use separately, so each
  part is its own vertical slice:
  - selecting folders
  - refreshing from the page and from the CLI
  - pruning from the page and from the CLI
  - rebuild and forget
  - **Who:** thin-vertical-slice#one-slice-not-split, case 1.
- **Selecting folders is cut further**, because it is too large to
  review as one slice:
  - It needs the JMAP client, the scrub, the fake server, the event log,
    the projector, the Atom writer and the page. That is well over 500
    lines.
  - It is cut along what you do: S1 shows the tree, S2 saves the
    selection and builds the chain, S3 fills the initial archive.
  - **Who:** thin-vertical-slice#one-slice-not-split, case 2.
  - Slice 1 is the first thing you do: see your mailboxes. It stops at
    the page. **Who:** thin-vertical-slice#slice-one-useful-sooner.

---

## Stories

All slices are vertical except S0. Every story keeps the Go suite
green under both zones (`make test`) and keeps `npx playwright test`
green in `e2e/`.

### S0. Walking skeleton (slice 0)

**As** the owner, **I can** run `mailfeed serve` and see its page on
localhost, **so that** the build, the run and the browser tests are
proven before any feature work.

**Acceptance criteria**
1. There is a Go module with `cmd/mailfeed`. `go build ./...` succeeds.
2. `mailfeed serve --port P` listens on `127.0.0.1:P` only.
   - `GET /` returns 200 with an HTML page titled "mailfeed".
   - Any other path returns 404.
3. `e2e/` has a `@playwright/test` TypeScript project.
   - A test-scoped fixture builds the binary once per run, starts
     `mailfeed serve` on a free port for each test, and stops it
     afterwards.
   - One test opens `/` and sees the heading "mailfeed".
4. `make test` runs `go test ./...` with `TZ=Asia/Tokyo`, then with
   `TZ=America/New_York`. `make e2e` runs Playwright.
5. `.bjornstack/conventions.md` records the test layers from D14:
   - unit, black-box integration (`e2e/`) and consumer contract;
   - no end-to-end tests against real Fastmail;
   - the scrub cap of 20.
6. No business logic: no JMAP code and no feeds.

### S1. See my mailboxes as a nested checklist (vertical)

**As** the owner, **I can** open the page and see all my Fastmail
mailboxes nested as in Fastmail, each with a checkbox.

**Acceptance criteria**
1. `fastmail.Client` takes a session URL and a token. It fetches the
   session and calls `Mailbox/get`. It returns `[]fastmail.Mailbox`
   with `ID`, `Name` and `ParentID`, scrubbed as in D11:
   - every violation is reported together;
   - an unknown parent fails;
   - a cycle fails.
2. `fastmail/fastmailtest` provides the fake JMAP server (D14). It
   serves the session resource and `Mailbox/get` from a loaded
   scenario. `cmd/fakejmap --port P` runs it.
   - The fixtures in `fastmail/testdata/` are captured Fastmail
     responses with personal data removed.
3. The contract suite in `fastmail/` covers the mailbox tree and a 401
   on a bad token.
   - It runs against the fake every time.
   - It runs against real Fastmail only when `MAILFEED_CONTRACT_TOKEN`
     is set.
4. `GET /` renders the tree:
   - Top-level mailboxes are in one `<ol>`.
   - Each child level is an `<ol>` inside its parent's `<li>`.
   - Each `<li>` holds `<input type="checkbox" name="mailbox"
     value="<mailboxId>">` and a label with the name.
   - Siblings are sorted by JMAP `sortOrder`, then by name.
   - Nothing is checked yet.
5. `serve` reads `FASTMAIL_TOKEN` and `--session-url`, which defaults to
   Fastmail's. A missing token stops startup with a message naming the
   variable. The token never appears in logs or output.
6. **Black-box happy path** (`e2e/selection.spec.ts`): given a scenario
   with `Inbox`, `Newsletters`, `Newsletters/Tech` and
   `Newsletters/Food`, the page shows `Tech` and `Food` in an `<ol>`
   inside the `Newsletters` `<li>`.
7. **Black-box unhappy path:** the fake answers 401. The page shows an
   error naming Fastmail and 401, and no checklist.
8. **Unit tests:**
   - The tree is built from a flat list.
   - The scrub rejects an empty `id`, an unknown parent and a cycle,
     each with every violation listed.

### S2. Save my selection; each selected folder gets its feed chain (vertical)

**As** the owner, **I can** tick folders and press Save. The ticks
persist, and each newly selected folder gets a directory with
`feed.xml` and `initial-archive.xml` that my feed reader can subscribe
to.

**Acceptance criteria**
1. `syndication` owns the event log `<state>/events.jsonl` and follows
   D4 and D6:
   - each write is one line;
   - each line is fsynced;
   - a cut-off last line is ignored;
   - a projector checkpoint is kept;
   - a `flock` on `<state>/lock` returns `syndication.ErrBusy` when the
     lock is held.
   - An in-memory store double and the JSONL store pass one shared
     compliance suite.
2. `POST /selection` compares the checked mailbox IDs with the current
   state:
   - Each new selection stores `FolderSelected`, with the path from D2.
   - Each removed selection stores `FolderDeselected`.
   - All of these are stored in one line.
3. A path collision rejects the whole save (D2). The page names both
   mailboxes, and nothing is stored.
4. The projector writes `<out>/<path>/initial-archive.xml` and
   `<out>/<path>/feed.xml` exactly as D8 describes. Writes are atomic.
   - Both files have no entries yet.
   - `feed.xml` has `prev-archive` set to `initial-archive.xml`.
   - The archive has `fh:archive` and `current` set to `feed.xml`, and
     no `prev-archive`.
5. After a save, and after restarting `serve`, the page shows the saved
   boxes checked.
6. Unchecking and saving leaves the folder's files untouched.
7. `subscription` folds events into current state. `feed` turns a chain
   into Atom bytes. Both are pure.
8. **Black-box happy path:**
   - Tick `Newsletters/Tech` and save.
   - The box is still checked after a reload.
   - `<out>/Newsletters/Tech/feed.xml` parses as Atom, with
     `prev-archive` set to `initial-archive.xml`.
9. **Black-box unhappy path:**
   - Set up a collision: the scenario first has mailbox `M1` named
     `Tech`, which is selected and saved; then `M1` is renamed `Old`
     and a new mailbox `M2` named `Tech` is selected.
   - The page shows the collision naming both mailboxes, `M2` is not
     selected, and the event log has no new line.
10. **Unit tests:**
    - Atom output for an empty feed and an empty initial archive, each
      compared as a whole document.
    - Path encoding (D2) for `a/b`, `..`, `.hidden` and `100%`.
    - Folding Select, Deselect and Select again.
    - `syndication.Save` with N+1 tests.

### S3. First save fills the initial archive with unread mail (vertical)

**As** the owner, **when I** select a folder for the first time, its
`initial-archive.xml` holds all of that folder's unread mail.

**Acceptance criteria**
1. `fastmail.Client` gets two calls:
   - `Unread(mailboxID)`: `Email/query` with `{inMailbox,
     notKeyword:"$seen"}`, then `Email/get` with the body properties
     and `fetchHTMLBodyValues` and `fetchTextBodyValues`.
   - `Newest(mailboxID)`: the newest `receivedAt` among all emails in
     the mailbox, or zero if the mailbox is empty.

   Both are scrubbed as in D11, rejecting the whole fetch (Owner, review O1).
   The fake and the contract suite cover both.
2. The first selection ever of a mailbox stores these events together
   in one line:
   - `FolderSelected`;
   - `InitialArchiveFetched`, with the high-water mark from `Newest`;
   - one `EntryAdded` with `place: initial` for each unread email (D4).
   - Selecting the mailbox again later never fetches again (D9).
3. `initial-archive.xml` holds one entry per unread email, built as in
   D8, newest first. `feed.xml` stays empty.
4. If the fetch fails for one folder in a save, that folder's events are
   not stored, the other folders are saved, and the page names the
   failed folder and the reason (D6, D12).
5. **Black-box happy path:**
   - Given `Newsletters/Tech` with 2 unread emails (one HTML, one
     text-only) and 1 read email:
   - saving gives an `initial-archive.xml` with exactly 2 entries;
   - the titles are the subjects;
   - the content types are `html` and `text`.
6. **Black-box unhappy path:**
   - One unread email has `receivedAt: "yesterday"`.
   - The page reports that email's ID and `receivedAt`.
   - The folder is not selected and no files are written for it.
7. **Unit tests:**
   - Choosing the body: HTML, text, neither.
   - An empty subject becomes `(no subject)`.
   - The scrub with several violations in one email, and with 25 bad
     emails capped at 20 with the totals.
   - The Atom entry compared as a whole element.

### S4. Refresh from the page (vertical)

**As** the owner, **I can** press Refresh, and every selected folder's
`feed.xml` gains the mail that arrived since the last check, read or
not.

**Acceptance criteria**
1. `fastmail.Client.Since(mailboxID, highWater)` uses `Email/query` with
   `{inMailbox, after}` and `Email/get` as in S3.
   - The fake and the contract suite cover `after` including emails
     received exactly at that time.
2. `syndication.Refresh(now)`, for each selected folder:
   - fetches with `Since`;
   - drops email IDs already in that folder's events;
   - if there are new entries, stores in one line one `EntryAdded`
     with `place: feed` for each of them, plus a `HighWaterMoved`;
   - projects `feed.xml`.

   Deselected folders are skipped. Failure handling is as in D6.
3. A selected mailbox missing from Fastmail fails only its own folder,
   with its ID and path in the message (D9).
4. Re-checking a folder that was unchecked, then refreshing, adds the
   mail received since its high-water mark, including mail that arrived
   while it was unchecked. Its existing chain is kept.
5. The page's Refresh button posts `/refresh` and shows, for each
   folder, how many entries were added, or the error.
6. **Black-box happy path:**
   - Select `Tech` (no unread).
   - Add 2 emails to the fake, one of them already marked `$seen`.
   - Press Refresh.
   - `feed.xml` has exactly those 2 entries.
   - Pressing Refresh again adds nothing.
7. **Black-box unhappy path:**
   - `Tech` and `Food` are selected, and the fake fails `Email/query`
     for `Food` with 500.
   - `Tech`'s new email is in its `feed.xml`.
   - `Food`'s `feed.xml` is unchanged.
   - The page names `Food` and the 500.
8. **Unit tests:**
   - Dropping duplicate IDs at the high-water mark.
   - The high-water mark moves to the newest `receivedAt`.
   - `syndication.Refresh` with N+1 tests (client, store, projector,
     clock).

### S5. Refresh from cron: `mailfeed refresh` (vertical)

**As** the owner, **I can** run `mailfeed refresh` from cron or
launchd, with the same effect as the button.

**Acceptance criteria**
1. `mailfeed refresh --out DIR --state-dir DIR` runs
   `syndication.Refresh`. For each folder it prints one line to stdout:
   the folder path and the count added.
2. It prints errors to stderr and exits with code 1 if any folder
   failed. Otherwise it exits with code 0.
3. If the lock is held (`ErrBusy`), it exits with code 1 and a message
   naming the lock path. It changes nothing.
4. **Black-box test (Go, runs the built binary against the fake), happy
   path:** after a selection and one new email, the command exits 0 and
   `feed.xml` has the entry.
5. **Black-box test, unhappy path:** `FASTMAIL_TOKEN` is unset. The
   command exits 1, the message names `FASTMAIL_TOKEN`, and no file
   changes.

### S6. Prune from the page (vertical)

**As** the owner, **I can** press Prune. Entries older than a week
move from `feed.xml` into weekly archives, and the `prev-archive` chain
stays intact.

**Acceptance criteria**
1. `feed.Prune(chain, now)` implements D10, including:
   - the strict 168-hour cutoff;
   - UTC ISO weeks;
   - appending to an existing week archive;
   - creating new weeks oldest first, each linked to the one before;
   - entries from weeks older than the newest archive go into the
     newest archive (Owner, review O2).
2. `syndication.Prune(now)` stores one line per folder holding that
   folder's `EntriesArchived` events. The projector rewrites
   `feed.xml` and each archive involved, following D8 for links and
   `fh:archive`.
3. The page's Prune button posts `/prune` and shows, for each folder,
   the archive files written and how many entries each got.
4. **Black-box happy path:**
   - The scenario has a read email from `2020-02-20T10:00:00Z`, which
     sets the high-water mark.
   - After selection, the fake adds `2020-03-04T10:00:00Z` and "test
     start minus 1 hour".
   - Press Refresh, then Prune.
   - `archive-2020w10.xml` holds the 2020 entry, with `prev-archive`
     set to `initial-archive.xml`.
   - `feed.xml` holds only the recent entry, with `prev-archive` set to
     `archive-2020w10.xml`.
5. **Black-box unhappy path:**
   - Another process holds `<state>/lock`.
   - Prune shows "another mailfeed run is in progress".
   - Every file is byte-for-byte unchanged.
6. **Unit tests** (`feed.Prune`, whole-chain assertions, `now` passed
   in):
   - Nothing old enough: the chain is unchanged.
   - An entry at exactly 168 hours stays.
   - One week, first archive: it links to `initial-archive.xml`.
   - Two weeks in one run: two archives, chained oldest to newest.
   - A second run in the same week appends to that week's archive.
   - A week older than the newest archive goes into the newest archive.
   - The east/west and year-turn cases from D14.
   - `syndication.Prune` with N+1 tests.

### S7. Prune from cron: `mailfeed prune` (vertical)

**As** the owner, **I can** run `mailfeed prune` from cron or launchd.

**Acceptance criteria**
1. `mailfeed prune --out DIR --state-dir DIR` runs
   `syndication.Prune` with the clock read once. For each folder it
   prints one line: the archive files written and their counts.
2. It exits with code 1 on any error, including `ErrBusy`, and with
   code 0 otherwise.
3. **Black-box test (Go, runs the binary), happy path:** the state
   holds an entry received in 2020. Prune exits 0, and the 2020 week's
   archive exists.
4. **Black-box test, unhappy path:** the state dir is not writable. The
   command exits 1 with a message naming the path, and the output files
   are unchanged.

### S8. Rebuild the output from the log: `mailfeed rebuild` (vertical)

**As** the owner, **I can** throw the output dir away, or fix a
rendering bug, and get every feed back from the event log without
calling Fastmail.

**Acceptance criteria**
1. `mailfeed rebuild` replays `events.jsonl` from the start into a fresh
   directory next to the output dir, then swaps it in. It resets the
   projector checkpoint. It never makes a network call.
2. After a rebuild, every file is byte-for-byte equal to the files
   before it, because D8 makes the output deterministic.
3. **Black-box test (Go), happy path:** select, refresh, then prune;
   copy the output; delete the output dir; rebuild. The result equals
   the copy.
4. **Black-box test, unhappy path:** the log's last line is cut off. The
   rebuild ignores that line and succeeds. Its output matches the log
   without that line.

This slice comes from tenet design-for-replay: replay is part of the
least an event store needs. Kept by the owner after review.

### S9. Remove an entry everywhere: `mailfeed forget` (vertical)

**As** the owner, **I can** remove an email from every feed and from
the log's content, recording why.

**Acceptance criteria**
1. `mailfeed forget EMAIL_ID --reason TEXT` works as follows:
   - It stores a `Tombstone` naming the `EntryAdded` event or events
     that carry that email, with the reason.
   - The tombstone reaction then removes those events from
     `events.jsonl` (D4).
   - The projector rewrites the files involved without the entry.
2. A rebuild after a forget doesn't bring the entry back.
3. An unknown `EMAIL_ID` exits with code 1, names the ID, and stores
   nothing.
4. **Black-box test (Go), happy path:** forget an entry that is in
   `feed.xml`. It is gone from `feed.xml` and from `events.jsonl`, and
   the tombstone holds the reason.
5. **Black-box test, unhappy path:** forget an unknown ID. The command
   exits 1 and no file changes.

This slice comes from tenet design-for-replay, rule 3: tombstones are
built in from the start. Kept by the owner after review.

---

## Settled after review

Every design choice is now settled. These are the owner's answers to
the questions raised after the first draft.

- **O1. One bad email in a fetch:** the whole fetch for that folder is
  rejected, so nothing half-saved ends up in a feed (D11). Until the
  bad email is fixed or removed in Fastmail, that folder gets no new
  entries, and the error message names the email.
- **O2. Late entries in prune:** they go into the newest archive, so
  the chain is only ever appended to (D10).
- **O3. File naming:** unsafe characters in mailbox names are
  percent-encoded; a save that would cause a path collision is refused;
  weeks are written with two digits, as in `2027w01` (D2, D8).
- **O4. Lock held:** the run fails at once with a message (D5).
- **O5. Binary name:** `mailfeed`.
- **S8 and S9** (`rebuild` and `forget`) are kept.
