# mailfeed: Fastmail mailboxes as Atom feeds

## What it is for

The owner reads selected Fastmail mailboxes in a feed reader. `mailfeed`
reads the account over JMAP and writes one Atom feed per selected
mailbox, with RFC 5005 archive documents, into an output folder. A
static web server serves that folder to the feed reader (owner, t1).

- **User:** the owner, alone, on their own machine (owner, t3).
- **How it runs:** `mailfeed serve` runs the selection page.
  `mailfeed refresh` and `mailfeed prune` are run by hand or by cron.
  The page also has a "Refresh now" button that runs the same code as
  `mailfeed refresh` (owner, t2).

### Out of scope

- Full message bodies. Entries carry only the subject, sender, preview
  and a link (owner, t4).
- Login, and access from anywhere but localhost (owner, t3).
- Serving the feeds. A separate static web server does that (owner, t1).
- Deleting output when a folder is unchecked (owner, t6).
- Syncing read state back. An entry stays in its feed after the email
  is read in Fastmail.
- More than one Fastmail account.
- Hitting real Fastmail from any test (owner, prompt).

## Design choices

Each choice says what was decided and who decided it. A strategy step
is cited as `<strategy>#<step id>`. Owner answers are cited by question
(t1–t11, Q12). A "call" is settled by guidance or facts. The owner may
correct a call.

### D1. Packages and their names

Decided:

| Package | Owns |
|---|---|
| `fastmail` | The JMAP session and calls. It turns JMAP responses into mailfeed's own `fastmail.Mailbox` and `fastmail.Message` types, so no JMAP type leaves it. |
| `journal` | The append-only event file and the event types written to it. |
| `subscription` | Which mailboxes are selected, each one's current path and its filing frontier (D10). It is built by replaying journal events. |
| `feed` | The Atom document model and its XML rendering: feed, entry and links (`prev-archive`, `current`, `fh:archive`). It is the base `archive` builds on. |
| `archive` | Which entries go into which document (`feed.xml`, `initial-archive.xml`, `archive-YYYYwWW.xml`), week filing, the prev-archive chain, and writing a folder's documents into the output directory. |
| `mirror` | The coordinators `Select`, `Refresh` and `Prune`. They read the clock, call `fastmail`, append to `journal` and have `archive` write files. It is the only package that imports the other domain packages. |
| `cmd/mailfeed` | `main`: the subcommands `serve`, `refresh` and `prune`, plus the HTTP handlers for the page. |

- **Who decided:**
  - The owner named `fastmail`, `feed`, `subscription` and `journal`, and
    split `archive` out of `feed` (t10).
  - `mirror` and `cmd/mailfeed` are calls:
    - domain-first-packaging#no-sibling-domain-imports requires one
      coordinating layer.
    - `mirror` names what the service does: it mirrors mailboxes into
      feeds. The owner accepted this name.
  - `archive` importing `feed` is a call under
    domain-first-packaging#no-sibling-domain-imports. `feed` is the
    document format `archive` is built on, not a sibling domain.
  - `subscription` and `archive` keep their own small types and do not
    import `fastmail` (domain-first-packaging#no-sibling-domain-imports).
    `mirror` translates between them. JMAP types stay inside `fastmail`
    (domain-first-packaging#wrap-external-at-boundary).

### D2. Who owns the data that several parts touch

- **Journal file:** `journal` owns `<state>/journal.jsonl`. Only
  `journal.Append` and `journal.Read` touch it.
  - Call: boundary-communication#single-owner,
    boundary-communication#explicit-contract.
- **Output directory:** `archive` owns `<out>/`. Nothing else writes
  there.
  - Call: boundary-communication#single-owner.
- **Selection and frontier:** these are `subscription` state, rebuilt
  from the journal. They are never stored on their own.
  - Call: design-for-replay, current state kept only by projectors.
- **Where the state lives:** the state directory (`--state`) is
  separate from the output directory (`--out`).
  - Call: the output folder is published by a static web server (t1),
    and the journal is not meant to be served.
- **Concurrent runs:** `serve` and a cron `refresh` are separate
  processes. Each command takes an exclusive lock on `<state>/lock`.
  - A second run that can't get the lock exits non-zero with
    `another mailfeed run holds <state>/lock`.
  - When the "Refresh now" button can't get the lock, the page shows
    the same message.
  - Call: boundary-communication#single-owner, which needs a single
    writer.

### D3. Events and what happens when a run stops halfway

The journal is JSON Lines. Each line is one write that holds every
event of one operation, and each line is fsynced before anything acts on
it. A cut-off last line is ignored on read. Every event carries
`"v":1`.

| Event | Fields |
|---|---|
| `FolderSelected` | mailbox id, path, at |
| `FolderDeselected` | mailbox id, at |
| `FolderRenamed` | mailbox id, old path, new path, at |
| `EmailCaptured` | mailbox id, email id, subject, from name, from address, preview, receivedAt, capturedAt, initial (bool) |
| `WeekArchived` | mailbox id, week (`2026w47`), email ids, prev-archive file name |
| `MailboxMissing` | mailbox id, at |

- Each operation follows the same order:
  1. Read from Fastmail. This only reads the outside system.
  2. Decide the events.
  3. Append and fsync one line.
  4. Project the files.
- **Projection:** for every folder that was ever selected, `archive`
  rebuilds all its documents from journal events alone. Each file is
  written to a temp file and then renamed into place. A file whose bytes
  would not change is not rewritten.
  - Documents contain no clock reads, only times taken from events. So
    the projection is deterministic, and a closed archive projects to
    the same bytes every time.
- **Stopping halfway:**
  - A failure before the append stores nothing and changes nothing.
  - A stop after the append but before projection is completed by the
    next command, because every command projects all folders.
- **Already captured:** an email already captured for a folder is never
  captured again. The check is by email id against the journal.
- Who decided: a call under the design-for-replay tenet. It applies to
  small local tools by default. Events are stored before anything acts
  on them, and the feed files are a projection that can be rebuilt.
  Fastmail keeps email ids findable, but an email can be deleted there.
  So `EmailCaptured` keeps every field the feeds need (design-for-replay
  rationale, "Relying on another system").

### D4. Talking to Fastmail

- **Auth:** a bearer token from `FASTMAIL_API_TOKEN` (owner, t3).
- **Session URL:** `--jmap-session-url`, which defaults to
  `https://api.fastmail.com/jmap/session`.
  - This is a real endpoint setting, not a test hook. Tests point it at
    their stub (D13).
- **Calls used:**
  - `Mailbox/get`, all properties needed: `id`, `name`, `parentId`,
    `sortOrder`.
  - `Email/query` with filter `{inMailbox: <id>, notKeyword: "$seen"}`,
    paged until every id is returned.
  - `Email/get` with `id`, `subject`, `from`, `preview` and
    `receivedAt`.
- **"New since last check":** the unread ids in the mailbox that are
  not yet captured for that folder.
  - This also catches older unread emails moved into the folder (t5),
    and unread emails that arrived while the folder was unchecked (t6).
  - Call: the owner's answers t5 and t6, plus D3's capture-once rule.
    JMAP `Email/changes` state strings would miss emails that were moved
    in.
- **Web link:** `https://app.fastmail.com/mail/<mailboxId>/<emailId>`,
  built in one function in `fastmail` (owner, t4, asked for the link).
  - The exact URL form is an assumption. Slice 3 checks it once by hand
    against the Fastmail web app and fixes the function if it's wrong.

### D5. Checking what comes from Fastmail

- **Fields acted on, and what is valid:**
  - **Mailbox:**
    - `id` is not empty.
    - `name` is not empty.
    - `parentId` is null or the id of another mailbox in the same
      response.
    - No parent cycles.
  - **Email:**
    - `id` is not empty.
    - `receivedAt` is RFC 3339.
    - `subject`, `from` and `preview` may be empty or missing. An empty
      subject is valid data, and the renderer shows `(no subject)`.
  - All other fields are dropped.
- **On a violation:** valid records are kept and invalid ones are
  dropped (owner, answer to the open question on scrub-on-entry#step-4).
  - Each dropped record is logged to stderr with its id (or its position
    in the response when the id itself is missing) and every field it
    breaks with the rule broken. Example:
    `fastmail: dropped email "M123": receivedAt "yesterday", want RFC 3339`.
  - A mailbox whose parent was dropped is dropped too, and logged with
    reason `parent "<id>" dropped`. A cycle drops every mailbox in it.
  - A dropped email is not captured. The next refresh sees it again and
    logs it again. Nothing about it is stored in the journal.
  - The operation carries on with the kept records and exits 0 if
    nothing else fails.
- **A failed connection or HTTP error** is not a violation. It stops the
  check and is reported alone.
- Who decided: a call under scrub-on-entry#step-2 through #step-6.
  Keeping the valid records is the owner's answer, also recorded here.
- **Path segment:** a mailbox's path segment is its name with `/`, `\`
  and NUL percent-encoded, and `.` and `..` encoded as `%2E` and
  `%2E%2E`. A folder's path is its ancestors' segments joined with `/`.
  - Call: scrub-on-entry#step-6 builds a domain value that is always a
    safe single directory name.

### D6. Failures callers branch on

- **`fastmail.ErrUnauthorized`** is the only failure with an identity.
  - On a 401 or 403 from the session URL or API, the page shows "Fastmail
    rejected FASTMAIL_API_TOKEN".
  - The CLI exits with code 2 and the same message.
  - Every other failure exits 1 with a message that names what failed,
    the values involved and what was expected.
- **Translation:** `fastmail` turns the HTTP status into its own
  identity. Units above it add what they were doing to the message.
- **Tests:** they check the identity and the facts in the message,
  never its wording.
- Who decided: a call under failure-identity#step-1 (the user is asked
  to fix their input), failure-identity#step-3, failure-identity#step-5
  and failure-identity#step-6.
- **A selected mailbox that no longer exists** is data, not a failure.
  `Mailbox/get` no longer lists it.
  - Refresh records `MailboxMissing`, prints `mailbox <path> (<id>) no
    longer exists in Fastmail; skipped`, keeps the folder's files and
    selection, and carries on with the other folders.
  - The exit code is 0.
  - Call: failure-identity#step-4. The caller acts on each folder on its
    own.

### D7. The page

- **Address:** `serve` listens on `--addr`, default `127.0.0.1:8080`. It
  refuses any address that is not loopback (owner, t3).
- **Layout:** `GET /` shows the mailbox tree as nested `<ol>` elements
  (prompt):
  - Each `<li>` holds a `<label><input type="checkbox" name="mailbox"
    value="<id>"> <name></label>`, followed by an `<ol>` of its children
    when it has any.
  - Siblings are ordered by `sortOrder`, then by name.
  - Checked state comes from `subscription`.
  - Each checkbox is independent: checking a parent does not check its
    children (prompt: "checkbox state" per folder).
- **Save:** `POST /selection` takes the full set of checked ids and
  redirects to `/`.
- **Refresh now:** `POST /refresh` runs `mirror.Refresh` and shows its
  report on the page (owner, t2).

### D8. Output layout and feed documents

- **Directory:** `<out>/<folder path>/` holds `feed.xml`,
  `initial-archive.xml` and `archive-YYYYwWW.xml` files (prompt).
- **Archive file names:** the week number is zero-padded to two digits,
  as in ISO 8601 week notation (`2026-W05`).
  - Call: ISO 8601 writes weeks with two digits, and padding keeps the
    files in order when sorted.
- **Links:** all links are relative file names in the same directory
  (owner, t1), so a directory move keeps every link working.
- **Feed and archive ids:**
  - feed id: `urn:mailfeed:<mailboxId>`
  - archive id: `urn:mailfeed:<mailboxId>:<file name>`
  - Ids are keyed by mailbox id, so they survive renames (t7).
- **Entry:**
  - `id`: `urn:mailfeed:email:<emailId>`
  - `title`: the subject
  - `author`: the from name and address
  - `summary`: the preview
  - `link rel="alternate"`: the web link
  - `updated` and `published`: `receivedAt`
  - Who decided: owner, t4.
- **Order and `updated`:** entries are newest first.
  - A document's `updated` is its newest entry's `receivedAt`.
  - An empty `feed.xml` uses the newest `at` of its folder's
    `FolderSelected`, `WeekArchived` and `EmailCaptured.capturedAt`
    events.
  - Call: D3, which requires deterministic documents.
- **`feed.xml`:**
  - has `<link rel="current" href="feed.xml">`
  - has `<link rel="prev-archive">` pointing to the newest archive, or
    to `initial-archive.xml` when none exists yet
  - Who decided: prompt, and RFC 5005 §3.
- **Archives:**
  - Each archive has
    `<fh:archive xmlns:fh="http://purl.org/syndication/history/1.0"/>`
    and `<link rel="current" href="feed.xml">`.
  - An archive has a `prev-archive` link only if there is an older
    archive. `initial-archive.xml` has none.
  - No archive gets a `next-archive` link, because adding one later
    would change a closed archive (owner, Q12: never change a closed
    archive; RFC 5005 §4).

### D9. Clock, zone and which time an email is dated by

- **Week zone:** weeks are ISO weeks computed in UTC.
  - Who decided: a call under utc-computation#utc-unless-one-zone-matters.
    The owner left the zone open (t9), and nothing says one person's
    clock decides the week. The owner confirmed UTC for now.
  - To use the owner's zone later, pass the zone into `archive`'s week
    function as an input, and record the reason here.
- **Email time:** an email is dated by JMAP `receivedAt`, the time
  Fastmail received it, not the sender's `Date` header (owner, t8).
  - It is converted to UTC in `fastmail` when parsed
    (utc-computation#convert-to-utc-on-entry).
  - Its offset is not kept, because nobody reads these times on the
    sender's clock (utc-computation#keep-offset-people-read).
- **Clock:** the clock is read once per operation in `mirror`, converted
  to UTC, and passed as `now` to every computation and stored in events
  (time-in-tests#clock-in-coordination-only,
  utc-computation#convert-to-utc-on-entry).
- **Converting inside:** `archive`'s week function converts every time
  it gets to UTC itself (utc-computation#compute-in-its-zone).
- **Time format:** Atom times are written as RFC 3339 with `Z`. Feeds are
  read by programs (utc-computation#local-time-only-for-people).

### D10. Prune: which week an entry is filed under

- **Calendar weeks:** `feed.xml` holds the current ISO week (owner, t8).
- **Filing week:**
  - An entry's filing week is the ISO week of its `receivedAt` (t8),
    unless that week is at or before the folder's **frontier**.
  - In that case its filing week is the ISO week of its `capturedAt`:
    the week it reached the feed. Its `receivedAt` is unchanged on the
    entry (owner, Q12).
- **Frontier:**
  - It starts as the ISO week before the week of the folder's first
    `FolderSelected`. Everything before that is covered by
    `initial-archive.xml`.
  - Afterwards it is the newest week in a `WeekArchived` event.
  - Call: Q12's rule made precise. The frontier only ever moves forward,
    so no closed archive is ever changed.
- **Initial capture:** entries captured at first selection
  (`initial: true`) always live in `initial-archive.xml` and are never
  filed again (prompt).
- **`prune`:**
  - For each selected folder, it takes the entries whose filing week is
    before `now`'s ISO week.
  - It groups them by filing week and writes, oldest week first, one
    `WeekArchived` per week.
  - Each archive's `prev-archive` is the `prev-archive` of `feed.xml`
    at the time it is written. `feed.xml`'s `prev-archive` then becomes
    the new archive (prompt).
  - All of a prune's events are one journal line.
  - With nothing to move, prune writes no event and no file.
- `archive.File(entries, frontier, now)` and `archive.Chain` are pure
  computations (time-in-tests#how-tests-get-times, case 1).

### D11. Renames, unchecking and re-checking

- **Renames:** the folder is keyed by mailbox id, its directory by name
  path (owner, t7).
  - When `Mailbox/get` shows a new path for a selected mailbox, refresh
    stores `FolderRenamed` and projection moves the directory.
  - If the target directory exists already, the move fails. The message
    names both paths and nothing is moved. The next run tries again.
  - A feed reader subscribed to the old URL stops getting updates. This
    follows from the owner's choice of name paths (t7).
- **Unchecking:** this stores `FolderDeselected`. Refresh and prune skip
  the folder, and its files stay as they are (owner, t6).
- **Re-checking:** this stores `FolderSelected` with no initial capture.
  The next refresh captures the unread emails that are not yet captured,
  filed under D10 (owner, t6).
- **First selection:** a folder's first selection captures all its
  unread emails with `initial: true` in the same journal line as
  `FolderSelected` (prompt).

### D12. Test layers

- **Black box integration tests** are what the prompt calls "E2E".
  - The guidance's term "end-to-end" means nothing stubbed
    (testing#layer-by-what-you-verify). The owner forbids real Fastmail
    in tests, so these are black box integration tests.
  - Real end-to-end tests are not adopted.
- **Consumer-side contract tests** for Fastmail are adopted.
- Both decisions are recorded in `.bjornstack/conventions.md`.
- Who decided: a call under testing#layer-by-what-you-verify and
  testing__contract#step-2. Fastmail is an external party, and the
  owner forbade real Fastmail in tests (prompt).
- **Black box integration tests:**
  - Use `playwright-go` (owner, t11) for the page.
  - Run `refresh` and `prune` as subprocesses.
  - Assert on the XML files in a per-test temp output directory, plus
    the CLI exit code and output.
  - The built `mailfeed` binary, a per-test temp state directory and a
    per-test temp output directory are real.
  - Fastmail is a stub (testing__black-box-integration#real-inside-stub-outside,
    testing__black-box-integration#scope-data-per-test,
    testing__black-box-integration#enter-through-public-interface).
  - Test files are organised by feature: `selection`, `refresh`,
    `prune` (testing__black-box-integration#organize-by-feature).
  - Each feature gets one happy path and one unhappy path
    (testing__black-box-integration#one-happy-one-unhappy).
- **Unit tests:**
  - Computations (`archive` filing, chain and week; `feed` rendering;
    `fastmail` translation and checks; `subscription` projection; path
    segments) use real values and no doubles (testing__unit#step-2).
  - `mirror` coordinators get every collaborator as a double, with N+1
    tests (testing__unit#step-3).
- **Week tests:** each week computation is tested east and west of UTC
  (utc-computation#test-east-and-west):
  - `2026-11-30T00:30:00+02:00` is 2026w48 in UTC.
  - `2026-11-29T21:00:00-05:00` is 2026w49.
  - `2027-01-01T12:00:00Z` is 2026w53.
  - `2025-12-29T00:00:00Z` is 2026w01.
- **Time zones:** `go test ./...` runs twice in CI, with
  `TZ=Africa/Johannesburg` (UTC+2) and `TZ=America/Bogota` (UTC−5)
  (utc-computation#run-tests-in-other-zones).
- **Times in black box tests:** these tests use `receivedAt` values
  years in the past (2019). Old entries are always pruned, whatever day
  the test runs.
  - The current-week boundary and the late-email rule are tested only
    in units, with times passed in
    (time-in-tests#fixed-times-far-from-boundaries,
    time-in-tests#how-tests-get-times).
  - No shipped code reads a test setting for "now"
    (time-in-tests#controlled-clock-as-collaborator).

### D13. The Fastmail stub

- **The stub:** an in-process Go HTTP server in the test helper package
  `internal/fakejmap`. It answers the session, `Mailbox/get`,
  `Email/query` and `Email/get` from JSON fixtures in `testdata/jmap/`.
- **Controls:** the test controls the stub between steps. It can add an
  unread email, mark one read, rename a mailbox, remove a mailbox or
  fail auth.
- **Pointing at the stub:** `mailfeed` is started with
  `--jmap-session-url` set to the stub.
- **Fixtures:** they are captured once by hand from a real account with
  `curl`, with personal data replaced.
- **Contract tests:** tests in `fastmail` decode the same fixtures and
  assert the fields and behaviours D4 relies on. If Fastmail drifts,
  that shows up in one place.
- Who decided: the prompt leaves the approach to the agent. The rest is
  a call under testing__contract#step-2.

### D14. Slice 0 and how the feature is cut

- **Slice 0:** there is one, because this is a new service with a deploy
  path, and a browser test harness, the codebase has never run.
  - Call: thin-vertical-slice#needs-slice-zero and
    thin-vertical-slice#slice-zero-wires-only.
- **The cut:** case 1, parts the user can use apart, cut by
  thin-vertical-slice#one-slice-not-split. The parts are:
  - selection
  - refresh from the CLI
  - the Refresh button
  - prune
  - uncheck and re-check
  - renames and missing mailboxes
- **Further cut:** selection is too large for one review, at about 900
  changed lines across `fastmail`, `journal`, `subscription`, `feed`,
  `archive`, `mirror` and the page. It is cut by what the user does
  (case 2):
  - see the mailboxes (slice 1)
  - save a choice and get folders (slice 2)
  - get the initial feeds (slice 3)
- All slices after slice 0 are vertical. Slice 1 is the first thing the
  user does: seeing their mailbox tree
  (thin-vertical-slice#slice-one-useful-sooner).

## Stories

All commands take `--state DIR` and `--out DIR`. All black box tests
run under both TZ settings in D12.

### Slice 0: the service runs and the browser harness works (slice 0)

- `go build ./cmd/mailfeed` produces `mailfeed`.
- `mailfeed serve --addr 127.0.0.1:0 --state S --out O` prints the
  address it listens on. `GET /` returns 200 with
  `<h1>mailfeed</h1>`.
- `mailfeed serve --addr 0.0.0.0:8080` exits 1. The message names the
  address and says a loopback address was expected.
- A `playwright-go` test starts the built binary, opens `/` and sees the
  heading. `go test ./...` runs it.
- CI runs `go test ./...` twice, with `TZ=Africa/Johannesburg` and with
  `TZ=America/Bogota`.
- `.bjornstack/conventions.md` records:
  - the adopted layers: unit, black box integration and consumer
    contract
  - that real end-to-end tests are not adopted, and why
  - the `playwright-go` harness
- No JMAP, journal or feed code.

### Slice 1: see my mailboxes as a nested, checkable tree (vertical)

- With `FASTMAIL_API_TOKEN` set, `GET /` fetches the session and
  `Mailbox/get`, then renders the tree as D7 describes:
  - nested `<ol>`
  - one checkbox per mailbox with `value` set to the mailbox id
  - siblings ordered by `sortOrder`, then name
  - nothing checked yet
- Mailboxes are checked on entry as D5 describes. Invalid mailboxes are
  left out of the tree, and each is logged to stderr with its id and
  every field it breaks. Unit tests on the `fastmail` checks:
  - an empty name: dropped, the others kept
  - a missing parent: dropped
  - a child of a dropped mailbox: dropped, with reason
    `parent "<id>" dropped`
  - a parent cycle: every mailbox in the cycle dropped
  - the tests check the kept mailboxes as a whole and the facts in each
    log line (id, field), not its wording (failure-identity#step-6).
- On a 401 from the stub, the page shows the D6 token message and no
  tree. Black box unhappy path.
- Black box happy path: the stub serves fixtures with `Inbox`,
  `Lists`, `Lists/golang` and `Archive`. Playwright finds `Lists/golang`
  as a checkbox inside the `<ol>` of `Lists`.
- Contract test: the captured `Mailbox/get` fixture decodes, and
  `id`, `name`, `parentId` and `sortOrder` are present.
- Unit tests:
  - tree building from flat mailboxes
  - path segment encoding: `a/b`, `..`, an empty name rejected
- `fastmail` exports no JMAP types.

### Slice 2: save my choice and get a folder per selected mailbox (vertical)

- Checking `Lists/golang` and `Archive` and pressing Save posts to
  `/selection`. One journal line is appended with two `FolderSelected`
  events, each carrying the path and a UTC `at`.
- After Save, `O/Lists/golang/` and `O/Archive/` exist. Reloading `/`
  shows exactly those two checked.
- `journal`:
  - Append writes one fsynced line.
  - Read ignores a cut-off last line. Unit tested with a truncated
    file.
- The `subscription` projection is unit tested: events in, then
  selected folders and paths out.
- The lock from D2 is in place. A second `serve` save while a lock is
  held shows the lock message. Unit test on the lock helper.
- Black box happy path: the above via Playwright.
- Black box unhappy path: the state directory is not writable. The page
  shows a message naming the journal path, and nothing is checked on
  reload.

### Slice 3: first save of a folder gives me its initial archive and an empty feed (vertical)

- On the first `FolderSelected` for a mailbox, `mirror.Select` queries
  that mailbox's unread emails (`Email/query` with `notKeyword: $seen`,
  paged) and gets them.
- It appends one line holding `FolderSelected` plus one `EmailCaptured`
  per unread email (`initial: true`, `capturedAt` = now).
- It then projects:
  - `initial-archive.xml` with every unread email as an entry, as D8
    describes, with `fh:archive`, `current` and no `prev-archive`
  - `feed.xml` with no entries and `prev-archive` →
    `initial-archive.xml`
- An email that fails D5's checks (for example, `receivedAt` not
  RFC 3339) is left out of `initial-archive.xml` and logged to stderr
  with its id and the field. The other emails are captured. Unit test on
  the `fastmail` checks: one bad email among three, so two are kept and
  one log line names the bad id.
- If Fastmail fails mid-fetch, nothing is appended and the page shows
  the failure. Reload shows the folder unchecked.
  - Black box unhappy path: the stub fails `Email/get` with 500.
- Black box happy path: the stub has 3 unread and 1 read email in
  `Lists/golang`. After Save:
  - `initial-archive.xml` has exactly the 3 entries, with subject,
    author, summary, `alternate` link and `updated` = `receivedAt` in
    `Z` form.
  - `feed.xml` is empty with the right `prev-archive`.
- `feed` rendering is unit tested:
  - whole-document comparisons for an empty feed, a feed with entries,
    and an archive
  - an empty subject renders as `(no subject)`
- Projecting twice produces byte-identical files, and the second time
  writes nothing. Unit test on `archive`.
- Contract test: the captured `Email/get` fixture has `id`, `subject`,
  `from`, `preview` and a `receivedAt` in RFC 3339.
- The web link (D4) is checked once by hand against Fastmail and
  corrected if wrong. The check is noted in the PR.

### Slice 4: `mailfeed refresh` appends new unread emails to feed.xml (vertical)

- `mailfeed refresh` reads the clock once.
- For each selected folder:
  - It captures unread emails not yet captured, with `initial: false`.
    These include older unread emails moved into the folder.
  - It appends one line for the whole run, then projects.
  - New entries appear in `feed.xml`, newest first, and
    `initial-archive.xml` is unchanged byte for byte.
- It prints one line per folder: `<path>: N new`. It exits 0.
- Running refresh again with nothing new appends no line and prints
  `0 new`.
- Black box happy path:
  - After slice 3's setup, the stub adds 2 unread emails to
    `Lists/golang` and moves 1 old unread email (`receivedAt` in 2019)
    into it.
  - `refresh` adds 3 entries to `feed.xml`. The moved email shows its
    2019 `receivedAt`.
- Black box unhappy path: with `FASTMAIL_API_TOKEN` rejected, refresh
  exits 2 with the token message and appends nothing.
- `mirror.Refresh` N+1 unit tests: one for each of fastmail, journal and
  archive failing, plus a happy path.
- A stop between append and projection is completed by the next
  command. Unit test: a journal with an unprojected line, then project,
  then the files match.

### Slice 5: "Refresh now" on the page (vertical)

- The page has a "Refresh now" button that posts to `/refresh`. It
  runs the same `mirror.Refresh` and shows the per-folder report.
- While a cron refresh holds the lock, the button shows the D2 lock
  message and changes nothing.
- Black box happy path: the stub adds an unread email, the button is
  clicked, the page shows `Lists/golang: 1 new` and `feed.xml` has the
  entry.
- Black box unhappy path: the lock is held by a test-started
  `mailfeed refresh` blocked on a stub that delays its response. The
  page shows the lock message.

### Slice 6: `mailfeed prune` moves past weeks into weekly archives (vertical)

- `mailfeed prune` reads the clock once. For each selected folder, it
  files `feed.xml`'s entries as D10 describes and archives every filing
  week before the current UTC ISO week:
  - one `archive-YYYYwWW.xml` per week, oldest first
  - each week's `prev-archive` is the `prev-archive` `feed.xml` had at
    the time
  - `feed.xml` ends up with only current-week entries, and
    `prev-archive` → the newest archive
  - one journal line with one `WeekArchived` per week
- Running prune again in the same week writes nothing. Closed archives
  are never rewritten with different bytes.
- Unit tests on `archive` (computations with `now` passed in):
  - week numbers, with the four cases in D12
  - the chain after the first prune: feed → archive → initial
  - the chain after two prunes in different weeks
  - two weeks archived in one prune
  - nothing to move
  - an entry received in the current week stays
  - a late entry, received at or before the frontier, is filed under
    its capture week
  - the frontier starts the week before first selection
- Black box happy path:
  - Before starting `mailfeed`, the test writes a journal file in D3's
    format into its state directory. The journal has:
    - `FolderSelected` for `Lists/golang` at `2019-03-01T12:00:00Z`
    - two `EmailCaptured` events (`initial: false`), one received and
      captured in 2019w10 and one in 2019w11
  - The test writes the journal as a file, not through internal
    packages. This is stored state the test builds before the system
    starts (time-in-tests#how-tests-get-times, case 2). The dates are
    years from any boundary (time-in-tests#fixed-times-far-from-boundaries).
  - Prune runs with the real clock. Afterwards:
    - `archive-2019w10.xml` and `archive-2019w11.xml` exist, each with
      its entry.
    - `archive-2019w11.xml` has `prev-archive` →
      `archive-2019w10.xml`, and that has `prev-archive` →
      `initial-archive.xml`.
    - `feed.xml` has `prev-archive` → `archive-2019w11.xml` and no
      entries.
- Black box unhappy path: the output directory is read-only. Prune
  exits 1 naming the file it could not write, and the next writable run
  completes the projection.

### Slice 7: uncheck a folder and pick it up again later (vertical)

- Unchecking a folder and saving stores `FolderDeselected`. `refresh`
  and `prune` skip it, and its files stay.
- Checking it again stores `FolderSelected` with no initial capture.
  `initial-archive.xml` is unchanged. The next `refresh` captures the
  unread emails that arrived meanwhile, filed by D10.
- Unit test on `subscription`: selected, deselected and selected again,
  with the frontier kept from the first selection.
- Black box happy path:
  - Uncheck, then the stub adds an unread email, then refresh shows no
    change.
  - Re-check, then refresh: the entry appears in `feed.xml`.
- Black box unhappy path: re-check while Fastmail is down. The
  selection is saved, because re-checking needs no fetch, and the next
  refresh reports the Fastmail failure and exits 1.

### Slice 8: renamed and vanished mailboxes (vertical)

- Rename:
  - When refresh sees a selected mailbox under a new path, it stores
    `FolderRenamed`.
  - Projection moves `O/<old>/` to `O/<new>/` and keeps every file.
    Relative links still resolve.
  - The page shows the new name, still checked.
- Rename onto an existing directory: refresh exits 1, naming both paths,
  and nothing is moved. After the other directory is removed, the next
  run completes the move.
- Vanished mailbox: when a selected mailbox is missing from
  `Mailbox/get`, refresh stores `MailboxMissing`, prints the D6
  message, keeps the files and exits 0.
- Black box happy path: the stub renames `Lists/golang` to
  `Lists/go`. After refresh, `O/Lists/go/feed.xml` exists and
  `O/Lists/golang/` does not.
- Black box unhappy path: the rename target exists, so refresh exits 1
  and both directories are untouched.
- Unit test: `subscription` follows paths across two renames.
