# mailfeed: design and stories

## What it is for

The owner reads chosen Fastmail folders in a feed reader. `mailfeed` is a Go
service on the owner's machine. It reads the Fastmail account over JMAP and
lets the owner tick the folders to follow. For each ticked folder it publishes
an Atom feed with RFC 5005 archives, served over HTTP from an output directory.
Cron keeps the feeds fresh by running `mailfeed refresh` and `mailfeed prune`.
The page has buttons that do the same work.

**Users:** one person, the owner, on localhost. There is no login.

**Out of scope** (owner, t7, t4): writing anything to Fastmail, such as marking
mail read. Also out of scope: more than one Fastmail account, more than one
user, attachments, and a scheduler inside the service.

## How to read the choices

Each choice says what was decided and who decided it:

- **Owner tN / AN** is the owner's answer to that question in the interview.
- **`strategy#step`** is a step from the project's engineering guidance.
- **Design call** means the facts settled the choice and no guidance step names
  it. The owner may correct any call.

The choices are ordered so that each comes after the choices it depends on.

---

## Design choices

### D1. A new service, with a slice 0

`mailfeed` is a new project. It is a deploy path the codebase has never run, so
the feature has a slice 0 that proves the binary builds, starts and answers.
The Playwright harness can then drive it. Slice 0 does no business work.

**Decided by:** thin-vertical-slice#needs-slice-zero and
thin-vertical-slice#slice-zero-wires-only. The owner confirmed the call.

### D2. How it runs and is reached

- `mailfeed serve` serves two things on one listener:
  - The settings page at `/`.
  - The output directory under `/feeds/`. Files ending in `.xml` are served as
    `application/atom+xml`.
- The listen address must be a loopback address. A non-loopback address makes
  `serve` exit at startup with a message naming the address. The owner said the
  page is for them only, with no login, so the service refuses to listen
  anywhere else.
- `mailfeed refresh` and `mailfeed prune` are CLI subcommands that cron runs.
  They do the same work as the page's buttons. There is no scheduler inside the
  service.

**Decided by:** Owner t1 (the service serves the output directory; localhost
only, no login) and owner t2 (buttons plus CLI subcommands; no scheduler).
Refusing a non-loopback address is a design call that follows from t1.

### D3. Configuration

All configuration comes from environment variables, read once at startup:

| Variable | Meaning | Default |
|---|---|---|
| `FASTMAIL_API_TOKEN` | API token, sent as a Bearer token | none (required) |
| `MAILFEED_JMAP_SESSION_URL` | JMAP session resource | `https://api.fastmail.com/jmap/session` |
| `MAILFEED_DATA_DIR` | Holds the journal, projector checkpoint and lock file | none (required) |
| `MAILFEED_OUTPUT_DIR` | Root of the published feeds | none (required) |
| `MAILFEED_ADDR` | Listen address for `serve` | `127.0.0.1:8080` |

A missing required variable makes the program exit before doing any work, with
a message naming the variable.

The session URL is real configuration. It is also how tests point the service
at a stub. No shipped code path reads a test-only setting.

**Decided by:**
- Owner t7: the token comes from an environment variable.
- time-in-tests#controlled-clock-as-collaborator: no test settings in shipped
  code. This applies to the session URL in the same way it applies to clocks.
- The rest is a design call.

### D4. Packages and their names

Module `mailfeed`:

| Package | Owns |
|---|---|
| `mailbox` | Fastmail's mailboxes and emails, as the domain sees them. JMAP and Fastmail types stay inside this package; it exports only domain types such as `mailbox.Mailbox`, `mailbox.Email` and `mailbox.Tree`. |
| `subscription` | Which mailboxes are followed, under which path, and whether a mailbox has had its initial archive. |
| `feed` | Atom documents, entries and the RFC 5005 archive chain: what goes in which file, how a prune splits entries into weeks, and how each document renders. It is pure computation. |
| `journal` | The append-only event log: storing events, reading them back in order, tombstones, and the lock that allows one writer at a time. It does not interpret events. |
| `mailfeed` (root) | The coordinators (save selection, initial fetch, refresh, prune, projector) and the HTTP handlers. Only this package imports the domain packages. |
| `cmd/mailfeed` | Parses arguments and environment variables, builds the collaborators and calls `mailfeed`. |
| `cmd/capturefixtures` | The fixture recorder the owner runs by hand (D18). It is a separate binary, so the shipped `mailfeed` does not carry test tooling. |
| `internal/build` | Test data builders (D19). |

Names of exported identifiers extend the package name, such as
`feed.Entry`, `feed.Archive`, `subscription.Set` and `journal.Event`.

**Decided by:**
- Owner t9: the names `mailfeed`, `mailbox`, `feed` (one package),
  `subscription` and `journal`.
- Owner A5: the root package holds the coordinators and the handlers, and
  `cmd/mailfeed` only parses arguments.
- domain-first-packaging#wrap-external-at-boundary: JMAP stays inside `mailbox`.
- domain-first-packaging#no-sibling-domain-imports: only the root package
  coordinates.
- domain-first-packaging#exports-extend-package-name: the export names.
- `cmd/capturefixtures` and `internal/build` are design calls.

### D5. Who owns shared data

| Data | Owner | Others |
|---|---|---|
| The mailbox tree and email contents | Fastmail, translated by `mailbox` | Read only |
| The followed set and each followed mailbox's current path | `subscription` (state rebuilt from the journal) | The root package asks it |
| Entries and the archive chain of each feed | `feed` (state rebuilt from the journal) | The root package asks it |
| Stored events | `journal` | Written and read only through its exported operations |
| Files under `MAILFEED_OUTPUT_DIR` | The projector in the root package; it is the only writer | The HTTP file server only reads them |

**Decided by:** boundary-communication#single-owner and
boundary-communication#remove-back-doors.

### D6. The journal is the record; feed files are projections

**Event store.** Every change is stored as an event before anything acts on it.
The store is one JSON Lines file in `MAILFEED_DATA_DIR`:

- Each line holds the events of one write.
- Each line is synced to disk before anything reacts to it.
- A cut-off last line is ignored on reading.
- The file is only appended to. The one exception is a tombstone that removes
  named events.

**Event kinds.** Events are named in the past tense. Each holds what was decided
at the time, so a replay gives the same files whatever today's rules say.

- `mailbox subscribed`: mailbox id, path (a list of names from the root), at.
- `mailbox unsubscribed`: mailbox id, at.
- `mailbox renamed`: mailbox id, old path, new path, at.
- `entries added`: mailbox id, into (`initial-archive` or `feed`), at, and the
  entries.
  - Each entry has: email id, thread id, subject, sender name and address,
    received at, preview, and Fastmail link.
  - The entry content is kept in the event. Fastmail edits and deletes mail in
    place, so the event must keep what the feed needs.
- `weeks archived`: mailbox id, at, and a list of archives. Each archive is an
  ISO week and the entry ids moved into it, oldest week first. The list order is
  the chain order.
- `tombstone`: the ids of the events to remove, and why. Reading the journal
  omits the named events, and removing them rewrites the file. Tombstones are
  built in from the start so that personal data held in the journal can be
  erased. No story exposes them yet.

**Projector.** The projector is the only code that writes the output directory.
It applies events in order and writes each affected file through a temporary
file and a rename. It records its checkpoint, the last event id applied, in
`MAILFEED_DATA_DIR`.

- On every start, and after each stored write, it applies everything after its
  checkpoint.
- Deleting the output directory and the checkpoint rebuilds every file from the
  journal.

**Initial fetch reaction.** This reaction handles a `mailbox subscribed` event
for a mailbox that has no `entries added into initial-archive` event yet. It
fetches the mailbox's unread mail and stores `entries added into
initial-archive`.

- It runs right after the save, and again on every later `serve` start, save,
  refresh and prune until it succeeds.
- Its record of done is the `entries added` event, so a retry fetches again and
  stores at most one initial archive per mailbox.
- Fastmail is only read, so fetching again is harmless.

**When a run stops halfway:**
- If it stops before an event is stored, nothing happened.
- If it stops after an event is stored but before the files are written, the
  next run's projector writes them.
- If it stops after `mailbox subscribed` but before the initial fetch, the next
  run fetches.

**Decided by:**
- design-for-replay tenet points 1–5, including
  design-for-replay#act-only-after-stored and
  design-for-replay#outside-effect-once-per-event. The JSON Lines format comes
  from the tenet's rationale ("Small systems too").
- Keeping entry content in the event comes from the tenet's rationale ("Relying
  on another system").
- The owner confirmed the event-log call.

### D7. One writer at a time

Each piece of work holds an exclusive OS file lock on `MAILFEED_DATA_DIR/lock`
from its first read to its last write. A piece of work is a page save, a
refresh, a prune, or `serve`'s startup projection.

- `serve` takes the lock per piece of work, not for its whole lifetime, so cron
  can run while it is up.
- The CLI waits up to 60 seconds for the lock, then exits non-zero with a
  message naming the lock path.

**Decided by:** Design call. Owner t2 means cron processes and the running
service write the same journal. The tenet's JSON Lines store assumes a single
writer per line.

### D8. Which clock and which zone

- The clock is read once per piece of work. That instant is converted to UTC
  and passed to every computation that needs it. It becomes the `at` of every
  event the work stores.
- `receivedAt` from JMAP is converted to UTC when the `mailbox` package parses
  it.
- Every turning of an instant into a date or a week uses UTC. This covers ISO
  weeks, archive file names and week boundaries.
- Each entry keeps two instants:
  - **received at**: Fastmail's time, which is when the mail arrived at the
    source.
  - **joined at**: the `at` of the `entries added` event.

  Atom's `updated` and `published` show received at. Pruning uses the later of
  the two (D14).
- No offset is kept beside an instant. Nobody reads these times on the source's
  clock.

**Decided by:**
- Owner t5: the zone isn't decided yet, so follow utc-computation for now.
- utc-computation#utc-unless-one-zone-matters,
  utc-computation#convert-to-utc-on-entry and
  utc-computation#keep-offset-people-read (no offsets kept).
- time-in-tests#clock-in-coordination-only.
- Owner A1: both instants are kept because pruning reads both.

### D9. The settings page

`GET /` reads the mailbox tree from Fastmail and shows it as nested `<ol>`
elements. Each mailbox is one `<li>` holding a checkbox labelled with the
mailbox name. Its children sit in a nested `<ol>` inside that `<li>`.

- Siblings are ordered by Fastmail's `sortOrder`, then by name.
- A checkbox is checked when the mailbox is followed.
- One **Save** button posts every checkbox.
- The page also has a **Refresh** button and a **Prune** button.
- After each post, the page is rendered again with a results list. The list
  shows one line per affected folder, with the folder's path and its outcome.

**Decided by:**
- The prompt: nested `<ol>` with checkboxes, and saving checkbox state.
- Owner t2: the buttons.
- The ordering and the results list are design calls.

### D10. Saving the selection

Saving compares the posted checkboxes with the followed set:

- **Newly checked, never followed before:** store `mailbox subscribed`. The
  initial fetch reaction (D6) then creates the folder's `initial-archive.xml`
  with all its unread mail, and an empty `feed.xml`.
- **Newly checked, followed before:** store `mailbox subscribed`. This resumes
  the folder. No new initial archive is made. The next refresh picks up every
  unread email that isn't already in the folder's feed. That includes mail that
  arrived while the folder was unchecked.
- **Newly unchecked:** store `mailbox unsubscribed`. The folder's files stay.
  Refresh and prune skip unfollowed folders, so their files are frozen.
- **No change:** nothing is stored.
- **A posted id that is not in the current mailbox tree:** the save is refused
  with HTTP 400, naming the id. Nothing is stored.

**Decided by:**
- The prompt: the first save fetches all unread.
- Owner t6: unchecking keeps the files, and re-checking resumes from the last
  check.
- Rejecting the whole save on an unknown id follows
  scrub-on-entry#step-4: a rejection covers the whole input.

### D11. What counts as new

A check of a followed mailbox works as follows:

1. Find every email in that mailbox that is unread now: in the mailbox, without
   the `$seen` keyword, across all pages of the query.
2. Remove every email id already in that folder's feed, in any of its files.
3. Add the rest, newest first by received at, as one `entries added` event.

This one rule covers:
- the initial fetch, where nothing is in the feed yet;
- a refresh;
- a resume after a folder was unchecked;
- an older unread email that was moved into the folder;
- an email marked unread again.

It needs no stored JMAP state token and no clock. An email that arrived while
the folder was unchecked, and was then read, is never added.

Removing ids already in the feed is a `feed` computation. `feed` owns which
entries a feed holds, and an Atom entry id must not repeat within a feed.

**Decided by:**
- Owner t3: only unread mail counts, and moved-in mail counts.
- Owner t6: resume.
- The set-difference rule is a design call that follows from both. It avoids
  `Email/changes` state, which can expire while a folder is unchecked.

### D12. Atom documents

**Every document has:**
- An `id` of `urn:uuid:<UUIDv5 of the mailbox id>`.
- A `title` of the mailbox path joined with ` / `.
- An `updated` of the `at` of the latest event that changed that document.

**Each entry has:**
- An `id` of `urn:uuid:<UUIDv5 of mailbox id + "/" + email id>`. The entry id is
  per folder, so the same email followed in two folders appears in each feed.
- A `title`: the subject, or `(no subject)` when the subject is empty.
- An `author`: the sender's name and email, or the name `(no sender)` when the
  `from` list is empty.
- `published` and `updated` set to received at.
- A `summary` of type `text` holding the preview.
- A `link rel="alternate"` holding the Fastmail link (D13).
- Characters that are not allowed in XML 1.0 are replaced with U+FFFD when the
  document renders.

**Chain:**
- Entries are ordered newest first by received at.
- `feed.xml` has no `fh:archive`. It always has `link rel="prev-archive"`, which
  points at `initial-archive.xml` until the first prune.
- Every archive has `fh:archive` and `link rel="current" href="feed.xml"`.
- An archive other than `initial-archive.xml` has `link rel="prev-archive"` to
  the next older archive.
- Every `href` is a bare file name, because all of a folder's files sit in the
  same directory.

**Decided by:**
- The prompt: `initial-archive.xml`, and an empty `feed.xml` pointing to it.
- Owner t4: subject, sender, date, link and preview.
- RFC 5005 for `fh:archive`, `current` and `prev-archive`.
- The UUIDv5 ids are a design call. Atom ids must be permanent IRIs, and a `tag:`
  URI would need a domain or email address the project shouldn't assume.

### D13. The Fastmail link

The link is
`https://app.fastmail.com/mail/<mailboxId>/T<threadId>.M<emailId>?u=<accountNumber>`.

- The mailbox segment uses the mailbox id, not its name, so links survive
  renames.
- If a JMAP id already starts with its prefix letter (`T` or `M`), the letter is
  not added again.
- `accountNumber` is the JMAP account id with its leading `u` removed.

The prefix handling and the account number are inferred from the shape the
owner gave. The capture command prints one built link so the owner can open it
and confirm (S2).

The link is built in `mailbox`, since it is Fastmail's URL scheme, and stored
in the entry.

**Decided by:**
- Owner A4: the URL shape.
- The prefix and account-number handling and the use of the mailbox id are
  design calls. The owner confirms them in S2.

### D14. Prune

Prune runs for every followed mailbox. It is a `feed` computation that takes the
feed's entries, the current chain and now (UTC):

1. **The boundary** is Monday 00:00 UTC of now's ISO week.
2. **Each entry's age key** is the later of received at and joined at. An entry
   whose key is before the boundary leaves `feed.xml` and goes to the archive of
   its key's ISO week. Late entries therefore stay in `feed.xml` until a later
   prune.
3. **Files:** one archive per ISO week that has moved entries, named
   `archive-<ISO year>w<ISO week, two digits>.xml`, for example
   `archive-2026w05.xml`.
4. **Chain:** the new archives are chained oldest to newest.
   - The oldest new archive's `prev-archive` is `feed.xml`'s current
     `prev-archive`.
   - Each newer one points at the one before it.
   - `feed.xml`'s `prev-archive` then points at the newest new archive.
5. **The result** is stored as one `weeks archived` event per mailbox.
6. **Nothing older than the boundary:** nothing is stored and no file changes.
7. **A planned week that already has an archive file:** the mailbox's prune
   fails. The message names the mailbox path and the week, and nothing is
   stored.
   - Under rule 2, this can only happen if the clock went backwards between
     runs.
   - Archive files are never rewritten, because RFC 5005 readers do not fetch
     them again.

**Decided by:**
- The prompt: archive naming and chain direction.
- Owner t5: calendar weeks, one archive per past ISO week, and age from the
  received date.
- Owner A1: the later of received and joined dates.
- utc-computation#utc-unless-one-zone-matters: UTC.
- Two-digit weeks, failing on an existing week, and skipping when there is
  nothing to move are design calls.

### D15. Output paths, renames and deleted mailboxes

**Paths.** A followed mailbox lives at
`MAILFEED_OUTPUT_DIR/<root name>/…/<own name>/`, mirroring its ancestors' names.
It is served at the same path under `/feeds/`. Each name is one path segment:

- `/`, `\` and `%` are percent-encoded.
- Control characters are percent-encoded.
- A name that is `.` or `..` is percent-encoded in full.

**Renames.**
- Whenever the service reads the mailbox tree (page view, save, refresh or
  prune), it compares each followed mailbox's path with its recorded path.
  - A rename or a move to another parent stores `mailbox renamed`.
  - When an ancestor is renamed, every followed mailbox under it gets its own
    `mailbox renamed`.
- The projector then moves the directory.
- `GET /feeds/<old path>/<file>` answers `308 Permanent Redirect` to the
  current path. A redirect follows a chain of renames to the latest path.
- Real files at a path take priority over a redirect from it.

**Deleted mailboxes.**
- A followed mailbox that is no longer in Fastmail's tree is listed on the page
  in a separate `<ol>` headed "No longer in Fastmail", with its checkbox, so it
  can be unchecked.
- Refresh reports that folder as failed: "mailbox `<path>` (`<id>`) no longer
  exists in Fastmail".
- Its files stay.

**Decided by:**
- The prompt: the folder structure mirrors the mailboxes.
- Owner t6: renames move the directory.
- Owner A2: the redirect.
- The segment encoding and the deleted-mailbox handling are design calls. The
  deleted-mailbox handling follows t6's "keep files".

### D16. Checking what Fastmail sends

`mailbox` validates every JMAP response on entry. It keeps only these fields
and discards the rest:

- **Mailbox:** `id` and `name` must not be empty. `parentId` is null or the id
  of another mailbox in the same response. The parent links must not form a
  cycle. `sortOrder` is an integer.
- **Email:** `id` and `threadId` must not be empty. `receivedAt` must be a valid
  UTC date. `subject` (null means empty), `from` (null or empty is allowed) and
  `preview` (null means empty) are kept as given.

**What gets rejected:**
- **Mailbox list:** one invalid mailbox rejects the whole list. The page shows
  the error and no tree, and save, refresh and prune do nothing.
- **A folder's emails:** the valid emails are added. Each invalid email is
  reported with its id and every violation. The report shows at most 20 invalid
  emails and says how many were found in how many emails checked. Invalid emails
  are not stored, so they are reported again on each run until Fastmail's data
  changes.

**System failures** are not violations. They stop that folder's check at once
and report only the failure. Examples are a refused connection, a non-2xx
status or a JMAP method error.

**Decided by:**
- Owner A3: the mailbox list is rejected whole; emails save the valid ones.
- scrub-on-entry#step-2 through scrub-on-entry#step-6, including the
  20-record cap.

### D17. Failures

- Refresh and prune treat each folder on its own. One folder failing does not
  stop the others, and the results list one outcome per folder.
- The CLI prints the same per-folder lines. It exits 0 only when every folder
  succeeded.
- No failure gets an identity. No caller handles one failure differently from
  another; each is shown to the owner.
- Every message names what failed and the values involved:
  - the mailbox path and id;
  - the URL and HTTP status;
  - the JMAP error type.

**Decided by:**
- failure-identity#step-4: the caller acts on each folder.
- failure-identity#step-1: no identities.
- failure-identity#step-3: `mailbox` keeps the JMAP message but not its type.
- failure-identity#step-5: what messages contain.

### D18. Recording fixtures

`cmd/capturefixtures` is run by hand with the owner's real token. It calls
Fastmail for:

- the session;
- `Mailbox/get`;
- for one mailbox the owner names on the command line: `Email/query` (unread),
  and `Email/get` with the properties `mailbox` requests.

It writes the responses to `testdata/jmap/` after scrubbing them:

- **Mailbox names:** every name becomes `Folder <n>`, except mailboxes with a
  JMAP `role`, which keep their name.
- **Email fields:** sender names become `Sender <n>`, and addresses become
  `sender<n>@example.com`.
- **Subjects and previews** become `Subject <n>` and `Preview text <n>`.
- **The account id** becomes `u00000000`. Session URLs become
  `http://jmap.example/...`.
- Numbering is deterministic in response order.

**Safety check.** Before writing, the command searches the scrubbed output for
every original value it replaced. If any original value remains, it exits
non-zero without writing.

**Link check.** The command then prints one Fastmail link built, as D13
describes, from the first unscrubbed email. The owner can open it to confirm
D13.

**Decided by:**
- Owner t8: a capture command, with personal data scrubbed before commit.
- The scrub rules, the safety check and the link check are design calls.

### D19. Testing

**Layers.** The project uses three layers:
- unit tests;
- black-box integration tests: Playwright against the real binary, with
  Fastmail stubbed;
- consumer contract tests: `mailbox` against the captured fixtures.

It has no end-to-end layer. No test talks to Fastmail. This choice is recorded
in `.bjornstack/conventions.md`.

**Decided by:** testing#layer-by-what-you-verify,
testing__black-box-integration#real-inside-stub-outside and
testing__contract#step-2. Owner prompt: tests must not hit Fastmail. The owner
confirmed the black-box naming.

**Black-box integration tests (Playwright):**
- Each test starts the real `mailfeed` binary with its own temporary data and
  output directories, and its own JMAP stub on its own port, serving fixtures
  from `testdata/jmap/`. Tests therefore run in parallel.
- CLI tests run the binary as a child process from the same Playwright suite
  and read its output and files.
- **The stub approach is up to the agent** (owner prompt).
- **Budget:** one happy path and one unhappy path per feature boundary. The
  boundaries are: page listing; save; refresh (button, CLI); prune (button,
  CLI); and renames.

**Decided by:**
- isolated-test-execution#step-1 and isolated-test-execution#step-2.
- testing__black-box-integration#one-happy-one-unhappy.
- testing__black-box-integration#organize-by-feature: tests are grouped by
  these boundaries.

**Order of work:** each story's Playwright happy path is written first. Then
come the coordinator tests, then the computation tests.

**Decided by:** testing#start-from-walking-skeleton and
testing__outside-in-loop#step-1 through testing__outside-in-loop#step-5.

**Unit tests:**
- **Computations get real-value tests, no doubles:**
  - rendering a document;
  - the new-entries set difference;
  - the prune plan;
  - ISO week;
  - path-segment encoding;
  - redirect resolution;
  - validating mailboxes and emails;
  - building links;
  - subscription diffing.
- Tests with three or more cases of one operation are tables in which every
  field is filled in.
- Results are compared as whole objects built with `internal/build`.
- **Coordinators get N+1 tests**, with every direct collaborator replaced by a
  double:
  - save selection;
  - initial fetch;
  - refresh;
  - prune;
  - the projector;
  - the HTTP handlers.
- `journal` is tested against real files in `t.TempDir()`. There is no in-memory
  journal, so no compliance suite is needed.

**Decided by:**
- testing__unit#step-2 and testing__unit#step-3 for the unit tests.
- parameterized-test-structure#step-2 for the tables.
- whole-object-assertion#step-1 and test-data-builders#step-7 for whole-object
  comparison.
- compliance-test-suites#step-1: no compliance suite.

**Time:**
- **Prune decisions** are tested by passing "now" in as data.
- **The Playwright prune tests** start the service on a journal the test writes
  before startup. Its events are dated in 2019, and the real clock is used. All
  fixed times are years away from any boundary.
- **Week computations** are tested with times east and west of UTC that fall on
  different dates:
  - `2027-01-04T00:30:00+02:00`, which is `2027-01-03T22:30Z` and in week
    2026w53;
  - `2027-01-03T21:00:00-05:00`, which is `2027-01-04T02:00Z` and in week
    2027w01.
- **The whole Go suite** runs twice, with `TZ=Europe/Helsinki` and
  `TZ=America/New_York`.

**Decided by:**
- time-in-tests#how-tests-get-times 1.1 for prune decisions.
- time-in-tests#how-tests-get-times 1.2, owner A1 and
  time-in-tests#fixed-times-far-from-boundaries for the Playwright prune tests.
- utc-computation#test-east-and-west for the week tests.
- utc-computation#run-tests-in-other-zones for the two suite runs.

**Builders.** `internal/build` holds builders for `mailbox.Mailbox`,
`mailbox.Email`, `feed.Entry` and the journal's events. Each has realistic
defaults and named modifiers, such as `build.Entry(build.Subject("x"))`. Each
builder also declares its edge cases.

- **Entry edge cases:**
  - empty subject;
  - no sender;
  - empty preview;
  - a subject containing XML-invalid characters;
  - received in a +02:00 offset and in a −05:00 offset across midnight UTC;
  - received years before joined.
- **Mailbox edge cases:**
  - a root mailbox;
  - a mailbox nested five deep;
  - a name containing `/`;
  - the name `..`;
  - a non-ASCII name.

**Decided by:** test-data-builders#step-1 through test-data-builders#step-6.
The package name is a design call.

### D20. Flags, abstraction and conventions

- **No feature flags.** It is a new service with no consumers.
- **No shared event bus or reaction framework.** The service writes only the
  reactions it needs: the initial fetch and the projector.
- `.bjornstack/conventions.md` is created in slice 0 and records the test layers
  (D19).

**Decided by:**
- flag-your-changes#step-1: no flags.
- earned-abstraction#step-2 and the design-for-replay rationale's tension with
  Earned Abstraction: no shared bus.
- testing#layer-by-what-you-verify: the conventions record.

---

## How the feature is cut into slices

**Decided by:** thin-vertical-slice#one-slice-not-split and
thin-vertical-slice#slice-one-useful-sooner. This is a design call, and the
owner may correct it.

| Slice | Story | Kind | Why it is its own slice |
|---|---|---|---|
| 0 | S0 Service starts and answers | slice 0 | New deploy path (D1) |
| 1 | S1 See my mailboxes | vertical | The first thing the owner can use |
| 2 | S2 Record fixtures | vertical | A separate tool the owner uses by hand |
| 3 | S3 My ticks are remembered | vertical | Too large to review together with S4 (journal, events and projection setup plus feed rendering is well over 500 lines). Cut by what the user does: ticking, then receiving files. |
| 4 | S4 A ticked folder gets its feed | vertical | Second half of that cut |
| 5 | S5 Refresh from the page | vertical | Refresh triggers are parts used apart; the button comes first |
| 6 | S6 Refresh from cron | vertical | Second refresh trigger |
| 7 | S7 Prune from the page | vertical | Prune triggers are parts used apart |
| 8 | S8 Prune from cron | vertical | Second prune trigger |
| 9 | S9 Renamed mailboxes follow along | vertical | Its own case |
| 10 | S10 Deleted mailboxes can be let go | vertical | Its own case |

---

## Stories

### S0: Service starts and answers (slice 0)

**What the owner sees:** `mailfeed serve` starts on `127.0.0.1:8080` and shows
a page titled "mailfeed".

**Acceptance criteria**
1. The Go module is named `mailfeed`. It has `cmd/mailfeed` with a `serve`
   subcommand. `go build ./...` succeeds.
2. `serve` reads `MAILFEED_ADDR`, which defaults to `127.0.0.1:8080`.
   - A non-loopback address, such as `0.0.0.0:8080`, exits non-zero before
     listening, with a message naming the address.
3. `GET /` answers 200 with an HTML page whose `<title>` and `<h1>` are
   `mailfeed`.
4. A Playwright suite with one test does this:
   - builds the binary;
   - starts it on a free loopback port;
   - opens `/`;
   - checks the heading;
   - stops the binary.
5. One documented command (in the README) runs `go test ./...` and the
   Playwright suite.
6. `.bjornstack/conventions.md` records the test layers from D19.
7. No business work: no JMAP, no journal, no feeds.

### S1: See my mailboxes

**What the owner sees:** the page shows every Fastmail mailbox, nested as in
Fastmail, each with an unchecked checkbox.

**Acceptance criteria**
1. `serve` requires `FASTMAIL_API_TOKEN` and reads `MAILFEED_JMAP_SESSION_URL`
   (D3). A missing token exits non-zero, naming the variable.
2. `mailbox` fetches the session, then `Mailbox/get` for the primary mail
   account. It sends the token as a Bearer token.
   - `mailbox` exports a validated `mailbox.Tree`. No JMAP type is exported.
3. The page renders the tree as D9 describes:
   - nested `<ol>`, one `<li>` per mailbox;
   - a checkbox with an accessible label equal to the mailbox name;
   - children in an `<ol>` inside their parent's `<li>`;
   - siblings ordered by `sortOrder`, then by name.
4. The mailbox list is validated as D16 describes. An invalid list shows an
   error naming each invalid mailbox id and its violations, and shows no tree.
5. A Fastmail failure shows an error on the page naming the session URL and the
   HTTP status, or the connection error. Examples are a 401 or a refused
   connection.
6. **Tests:**
   - **Playwright happy path:** a hand-built fixture in `testdata/jmap/` (JMAP
     format, one root, a child and a grandchild) shows the right nesting and
     labels.
   - **Playwright unhappy path:** the stub answers the session with 401, and the
     page shows an error naming the status.
   - **Unit tests:** tree building and ordering; validation, with one table
     covering each violation in D16 including a cycle and a missing parent.
   - **Contract test:** `mailbox` parses the fixture into the expected
     `mailbox.Tree`, compared as a whole object.
7. `internal/build` exists with the `Mailbox` builder and its edge cases (D19).

### S2: Record fixtures

**What the owner sees:** running
`go run ./cmd/capturefixtures --mailbox <name>` with their token writes
scrubbed JMAP fixtures and prints a Fastmail link to open.

**Acceptance criteria**
1. The command calls the session, `Mailbox/get`, unread `Email/query` and
   `Email/get` for the named mailbox. It writes each response to `testdata/jmap/`
   with file names that say which call each one answers.
2. Scrubbing follows D18. Running it twice against the same account data gives
   byte-identical files.
3. **Safety check:** if any replaced original value appears anywhere in the
   output, the command writes nothing, exits non-zero, and names the JSON path
   where the value remains.
4. It prints one Fastmail link built as D13 describes, labelled "open this to
   check the link format".
5. **Unit tests:** the scrubber turns a fixture containing realistic personal
   data into the expected scrubbed output, compared whole. The safety check
   fires when a value is planted somewhere the scrubber doesn't touch.
6. The S1 fixture is replaced by a captured, scrubbed fixture, and the S1 tests
   still pass with only their expected values updated.

### S3: My ticks are remembered

**What the owner sees:** ticking folders and pressing **Save** keeps them
ticked after a reload or a restart of `serve`.

**Acceptance criteria**
1. `journal` exists as D6 describes:
   - append a write of one or more events, synced before returning;
   - read all events in order, ignoring a cut-off last line;
   - tombstone named events, with a reason.
   - The file is `MAILFEED_DATA_DIR/journal.jsonl`. `serve` requires
     `MAILFEED_DATA_DIR`.
2. `POST /subscriptions` diffs the posted checkboxes against the followed set
   and stores `mailbox subscribed` and `mailbox unsubscribed` events as D10
   describes. Each event's `at` is the UTC instant read once for that save, and
   its path is the mailbox's current path.
   - An unknown mailbox id answers 400, naming the id, and stores nothing.
3. `subscription` rebuilds the followed set from the journal. The page checks
   exactly the followed mailboxes.
4. The page's results list shows "followed" or "unfollowed" with the path of
   each changed folder.
5. **Tests:**
   - **Playwright happy path:** tick two folders, save, reload, and both are
     still ticked; restart the binary on the same data directory, and both are
     still ticked.
   - **Playwright unhappy path:** posting an unknown id answers 400 naming it.
   - **Unit tests:**
     - `journal`: round trip, cut-off last line, tombstone omits the named
       events and removes their content from the file, all on real temp files;
     - `subscription` diff: table;
     - save coordinator: N+1.
6. No feeds are written yet, and the output directory isn't used.

### S4: A ticked folder gets its feed

**What the owner sees:** after the first save of a folder,
`/feeds/<path>/initial-archive.xml` holds all its unread mail, and
`/feeds/<path>/feed.xml` is empty and points to it.

**Acceptance criteria**
1. `serve` requires `MAILFEED_OUTPUT_DIR` and serves it under `/feeds/` with
   `application/atom+xml` for `.xml` files.
2. After `mailbox subscribed` for a never-followed mailbox, the initial fetch
   reaction runs as D6 describes:
   - It fetches unread mail as D11 describes, across all `Email/query` pages.
   - It validates the emails as D16 describes.
   - It stores one `entries added into initial-archive` event holding the
     valid entries. The event is stored even when there are zero entries.
3. The projector writes `MAILFEED_OUTPUT_DIR/<encoded path>/initial-archive.xml`
   and `feed.xml` as D12 and D15 describe, using temp files and renames, and
   records its checkpoint.
   - On startup it applies everything after its checkpoint.
   - With the output directory and checkpoint deleted, it rebuilds identical
     files.
4. Re-checking a previously followed folder does not refetch and does not
   rewrite `initial-archive.xml`.
5. **Partial results:**
   - Invalid emails appear in the results list as D16 describes, and the valid
     ones are still written.
   - A Fastmail failure during the fetch shows on the results list for that
     folder. The `mailbox subscribed` event stays stored, and the fetch is
     retried on the next `serve` start or save.
6. **Tests:**
   - **Playwright happy path:** tick a folder whose fixture has three unread
     emails and one read email, then save. Fetch both files over HTTP. Parse
     them and check that:
     - `initial-archive.xml` has the three entries, `fh:archive` and
       `current`, and no `prev-archive`;
     - `feed.xml` has zero entries, no `fh:archive`, and a `prev-archive` to
       `initial-archive.xml`;
     - each entry's link matches D13.
   - **Playwright unhappy path:** the stub fails `Email/query` with 500. The
     results list shows the folder path and the status, and no
     `initial-archive.xml` exists. A second save with the stub healthy creates
     it.
   - **Unit tests:**
     - document rendering, one whole-document expected output per document
       kind;
     - every Entry edge case from D19, with a decision recorded for each;
     - path-segment encoding table;
     - link building table;
     - the new-entries set difference;
     - the initial fetch coordinator and the projector: N+1 each.
7. `internal/build` gains `Email`, `Entry` and the event builders, with their
   edge cases.

### S5: Refresh from the page

**What the owner sees:** pressing **Refresh** adds each followed folder's new
unread mail to its `feed.xml` and lists how many entries each folder got.

**Acceptance criteria**
1. `POST /refresh` reads the clock once, then for each followed mailbox:
   - runs the D11 check;
   - stores one `entries added into feed` event when there are new entries;
   - lets the projector rewrite that folder's `feed.xml`.
2. **Resumed folder:** a folder re-checked after a pause gets every unread
   email not already in its feed.
3. **Moved-in email:** an older unread email moved into the folder is added.
   Its `updated` shows its received date.
4. **Results:** one line per followed folder, showing either "`<n>` new" or the
   failure message (D17). Invalid emails are reported as D16 describes. One
   folder failing does not stop the others.
5. **Pending initial fetches:** refresh first runs any pending initial fetch
   (D6).
6. **Tests:**
   - **Playwright happy path:** follow a folder, then switch the stub to a
     fixture with two more unread emails, one of them received in 2019. Press
     Refresh. `feed.xml` holds exactly those two, newest first, and
     `initial-archive.xml` is unchanged.
   - **Playwright unhappy path:** two followed folders, and the stub fails one
     folder's `Email/query`. The results show that folder's failure, and the
     other folder's `feed.xml` has its new entries.
   - **Unit tests:** refresh coordinator, N+1.

### S6: Refresh from cron

**What the owner sees:** `mailfeed refresh` does what the button does and
prints the same lines, so cron can run it.

**Acceptance criteria**
1. `mailfeed refresh` uses the same configuration (D3) and the same coordinator
   as `POST /refresh`. It prints one line per folder.
   - It exits 0 when every folder succeeded and 1 otherwise.
2. **The D7 lock:**
   - Every piece of work, in `serve` and in the CLI, holds an exclusive lock on
     `MAILFEED_DATA_DIR/lock`.
   - The CLI waits up to 60 seconds for the lock, then exits non-zero naming the
     lock path.
3. Running `refresh` while `serve` is up works. The page shows the new entries
   after a reload without a restart, because `serve` reads the journal again for
   each piece of work.
4. **Tests:**
   - **Playwright happy path:** run the binary as `refresh` against the stub,
     then check its output lines and `feed.xml`.
   - **Playwright unhappy path:** a missing `FASTMAIL_API_TOKEN` exits non-zero
     with a message naming the variable.
   - **Unit test:** a second holder of the lock waits, then fails with the lock
     path. This uses real files and a short timeout passed in.

### S7: Prune from the page

**What the owner sees:** pressing **Prune** moves entries from past weeks out of
each followed folder's `feed.xml` into `archive-YYYYwWW.xml` files, chained by
`prev-archive`.

**Acceptance criteria**
1. `POST /prune` reads the clock once, computes each followed folder's plan as
   D14 describes, and stores one `weeks archived` event per folder that has
   something to move. The projector then writes:
   - one archive per week;
   - `feed.xml` without the moved entries;
   - the chain links from D14 steps 3 and 4.
2. Results show one line per followed folder: the archive files created, or
   "nothing to archive", or the failure. That includes D14 step 7's message
   naming the path and the week.
3. **Tests:**
   - **Playwright happy path:**
     - Setup: before starting `serve`, the test writes a journal in which a
       folder was followed in 2019, and `entries added into feed` events in
       weeks 2019w10 and 2019w11.
     - Press Prune. Check that:
       - `archive-2019w10.xml` and `archive-2019w11.xml` exist;
       - `feed.xml` is empty;
       - `feed.xml`'s `prev-archive` is `archive-2019w11.xml`, whose
         `prev-archive` is `archive-2019w10.xml`, whose `prev-archive` is
         `initial-archive.xml`.
   - **Playwright unhappy path:** a journal whose newest `weeks archived`
     already holds a week that the plan would create again. This can be set up
     with a joined-at in that week after it was archived. The results name the
     folder and the week, and no file changes.
   - **Unit tests on the prune plan:** a table with now = `2026-12-02T10:00:00Z`
     and the boundary at `2026-11-30T00:00:00Z`. Cases:
     - key `2026-11-29T23:59:59Z` is archived to 2026w48;
     - key `2026-11-30T00:00:00Z` stays;
     - received in 2019 but joined this week, so it stays;
     - entries across three past weeks make three archives, chained oldest
       first onto the existing prev;
     - nothing to move gives no plan;
     - an existing week fails;
     - `2027-01-01` is in week 2026w53.
   - **Unit tests on the ISO week:** D19's east and west cases.
   - **Unit tests on the prune coordinator:** N+1.

### S8: Prune from cron

**What the owner sees:** `mailfeed prune` does what the button does and prints
the same lines.

**Acceptance criteria**
1. `mailfeed prune` uses the same coordinator as `POST /prune` and holds the D7
   lock. It prints one line per folder.
   - It exits 0 when every folder succeeded and 1 otherwise.
2. **Tests:**
   - **Playwright happy path:** the S7 journal setup, run as `prune`, then check
     the output lines and the chain.
   - **Playwright unhappy path:** the S7 existing-week setup exits 1, with the
     line naming the folder and the week.

### S9: Renamed mailboxes follow along

**What the owner sees:** after a followed folder is renamed or moved in
Fastmail, its directory moves to the new path, and the old feed URL redirects
there.

**Acceptance criteria**
1. Every read of the mailbox tree compares each followed mailbox's current path
   with its recorded path and stores `mailbox renamed` when they differ. That
   covers page view, save, refresh and prune.
   - An ancestor's rename stores one event per followed descendant.
2. The projector moves the directory and its files unchanged.
3. `GET /feeds/<old path>/<file>` answers 308 with `Location` set to the current
   path.
   - After A→B→C, both the A and B paths redirect to C.
   - Real files at a path take priority.
4. **Tests:**
   - **Playwright happy path:** follow `Folder 1/Folder 2`. The stub then
     renames `Folder 1` to `Folder 9`. Load the page. Then:
     - `GET /feeds/Folder 9/Folder 2/feed.xml` answers 200;
     - the old URL answers 308 to it;
     - the files are byte-identical to the ones before the rename.
   - **Playwright unhappy path:** a request for an old path whose file name
     never existed, such as `nope.xml`, answers 404, not a redirect to a missing
     file.
   - **Unit tests:** redirect resolution table (chains, real files win, unknown
     paths); rename detection table; coordinator N+1.

### S10: Deleted mailboxes can be let go

**What the owner sees:** a followed folder that was deleted in Fastmail appears
under "No longer in Fastmail" with its checkbox, so it can be unchecked. Its
files stay.

**Acceptance criteria**
1. The page lists each followed mailbox that is missing from the tree in a
   separate `<ol>` headed "No longer in Fastmail", checked, labelled with its
   last recorded path.
   - Unchecking it and saving stores `mailbox unsubscribed`.
2. Refresh and prune report such a folder as failed, with the D15 message, and
   carry on with the others. Its files are untouched.
3. **Tests:**
   - **Playwright happy path:** follow a folder, then drop it from the stub's
     tree. The page shows it under "No longer in Fastmail". Unchecking it and
     saving removes it from that list, and its files are still served.
   - **Playwright unhappy path:** press Refresh with the folder still followed.
     The results name its path and id as no longer in Fastmail, and the other
     folders refresh.
   - **Unit tests:** the missing-mailbox computation table.
