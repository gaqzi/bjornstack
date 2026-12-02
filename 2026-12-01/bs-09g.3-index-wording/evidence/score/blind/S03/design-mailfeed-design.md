# mailfeed: design and stories

mailfeed turns chosen Fastmail mailboxes into Atom feeds. You pick mailboxes
on a local page. For each one, mailfeed keeps a feed of the unread mail that
arrives there, with weekly archives chained behind it, so a feed reader can
follow the mail. Each entry holds the subject, sender, received time, a text
preview and a link to the message in Fastmail.

Each decision below gives **Decided** (what was decided) and **By** (who
decided it). A strategy step is cited as `<strategy>#<step id>`. "Owner"
means your answer in the interview.

---

## Part 1: Design

### D1. Purpose and users
- **Decided:** One person (the owner) uses the page, on localhost, with no
  login. A feed reader polls a plain web server that serves the output
  directory. mailfeed does not serve the feeds itself.
- **By:** Owner (answer 1).

### D2. Scope
- **In scope:**
  - Listing mailboxes.
  - Saving the selection.
  - A first fetch of unread mail into `initial-archive.xml`.
  - `refresh` and `prune`, each from a page button and from the CLI.
- **Out of scope:**
  - Serving feeds over HTTP.
  - Login.
  - Any internal timer.
  - Removing entries for emails that are later read or deleted.
  - Showing selected mailboxes that have since been deleted in Fastmail.
    `refresh` reports them as a failure for that folder (D19).
  - Writing anything to Fastmail.
- **By:** Owner (answers 1, 2, 5). The last item is my call: nothing in the
  request writes to Fastmail.

### D3. One binary, three commands
- **Decided:** The binary is `mailfeed`. It has three commands:
  - `mailfeed serve` runs the page. The page has a **Save** button for the
    checkbox form, plus **Refresh** and **Prune** buttons.
  - `mailfeed refresh` and `mailfeed prune` do the same work from cron.

  There is no internal timer. `serve` listens on `127.0.0.1:8080` by
  default and only accepts loopback addresses, because the page has no login.
- **By:** Owner (answers 2 and 7) for the commands and the name. The
  loopback-only rule is my call, based on owner answer 1 (localhost, no
  login).

### D4. Configuration
- **Decided:**
  - The API token comes from the env var `FASTMAIL_TOKEN`, never from a
    flag, so it does not show up in `ps`.
  - The flags `--state-dir` and `--output-dir` are needed by all three
    commands.
  - `--jmap-session-url` defaults to `https://api.fastmail.com/jmap/session`.
  - `--listen` is for `serve` only.
- **By:** My call, which the owner accepted.

### D5. Slice 0
- **Decided:** There is a slice 0. This is a new project with a deploy path
  the codebase has never run: a new Go service, plus a Node Playwright
  toolchain run next to it.
- **By:** thin-vertical-slice#needs-slice-zero.

### D6. Packages and names
Go module `mailfeed`.

| Package | Owns | Role |
|---|---|---|
| `jmap` | Talking to Fastmail over JMAP. Turns JMAP responses into its own scrubbed types `jmap.Mailbox` and `jmap.Email`, and reports emails it rejected. | Wraps the outside system |
| `subscription` | Which mailboxes are selected, each one's fixed output path, and whether its first fetch is done. | Domain, pure computation |
| `feed` | Each folder's entries, which document each entry sits in (initial archive, current feed, or a week's archive), the prune rule, and rendering Atom. | Domain, pure computation |
| `journal` | The event log file, its lock, and checkpoints. | Foundation used by the coordinator |
| `mailfeed` (module root) | `mailfeed.Service` (select, refresh, prune) and the projector that writes the output files. | Coordination |
| `cmd/mailfeed` | `main`, the three commands, the HTTP handlers and the page template. | Entry point |
| `jmap/jmaptest` | A fake JMAP server for tests, and `jmap/jmaptest/fakejmap`, its `main`. | Test support |
| `internal/testdata/build` | Test data builders, used as `build.Entry(...)`. | Test support |

- **Decided:** The names `jmap`, `subscription` and `feed`.
  **By:** Owner (answer 7).
- **Decided:** Sibling domains never import each other. `mailfeed.Service`
  imports `jmap`, `subscription`, `feed` and `journal`, and copies fields
  across where they meet. For example, `jmap.Mailbox` becomes
  `subscription.Mailbox`, and `jmap.Email` plus the current time becomes
  `feed.Entry`. Those copies are plain field copies. Any copy that needs a
  rule goes into the receiving domain.
  **By:** domain-first-packaging#no-sibling-domain-imports,
  compute-or-coordinate#mapping-holds-no-business-rules.
- **Decided:** No JMAP wire types appear outside `jmap`.
  **By:** domain-first-packaging#wrap-external-at-boundary.
- **Decided:** The names `journal`, `jmap/jmaptest` and
  `internal/testdata/build`.
  **By:** Owner (follow-up answer 2). I proposed `journal` because it names
  the log of what happened, not a storage technology
  (domain-first-packaging#name-for-domain), and `jmaptest` because it
  follows Go's `httptest` convention. The owner kept both and renamed my
  proposed `internal/a` to `internal/testdata/build`.
- **Decided:** The module root package is the coordinator.
  **By:** My call (domain-first-packaging#no-sibling-domain-imports: a
  coordinating layer mediates between sibling domains).

### D7. Who owns shared data
| Data | Owner | Others |
|---|---|---|
| Event log and checkpoints (state dir) | `journal`. It is the only code that reads or writes the files. | The coordinator appends and reads through `journal`. |
| Selection state | `subscription` (built from its events) | The coordinator reads paths and pending first fetches. |
| Feed state | `feed` (built from its events) | The projector renders it. |
| Output directory | The projector in `mailfeed`. Nothing else writes there. | The feed reader's web server reads it. |

- **By:** boundary-communication#single-owner and
  boundary-communication#remove-back-doors.

### D8. Events are the record, and the feed files are projections
- **Decided:** Every change is stored as an event in `<state-dir>/journal.jsonl`
  before anything else happens. Current state and every output file are
  rebuilt from the events. The events are:

| Event | Package | Holds |
|---|---|---|
| `MailboxSelected` | subscription | mailbox id, output path (fixed at the first selection), time |
| `MailboxDeselected` | subscription | mailbox id, time |
| `FirstFetchRecorded` | subscription | mailbox id |
| `EntriesAdded` | feed | mailbox id, target document (`initial` or `current`), the full entries (email id, subject, sender, received time, preview, link, added-at time) |
| `EntriesArchived` | feed | mailbox id, ISO week, entry ids |

  - Entries keep their full content because Fastmail may later delete or
    move the email, and the feeds must still be rebuildable. Fastmail is not
    an input store that keeps each email unchanged.
  - A first fetch stores `FirstFetchRecorded` and its `EntriesAdded` in the
    same line (one write).
  - Deciding events from a request, and applying events to state, are pure
    functions in `subscription` and `feed`. Storing events and writing files
    is coordination.
  - Stored events are a contract that new code must keep reading.
  - Rejected emails are not stored. They are still unread and unrecorded,
    so the next refresh fetches them again and reports them again.
- **By:** design-for-replay (the tenet, including "Small systems too" and
  "Relying on another system"), compute-or-coordinate, and
  grow-dont-break#step-1 for event shapes. The owner accepted the event log
  call.

### D9. What happens when a run stops halfway
- **Decided:**
  - A request stores its events (synced to disk) before any file is
    written.
  - The projector records a checkpoint (the id of the last event applied)
    only after every file for those events is written.
  - Every command first brings the projector up to the newest event, so a
    run that stopped after storing is finished by the next run of any
    command.
  - Each file is written to a temporary file in the same directory, then
    renamed, so a feed reader never sees half a file.
  - Within a folder, archive files are written before `feed.xml`, so a
    `prev-archive` link never points to a file that does not exist yet.
  - A first fetch that stopped before it stored anything stays pending
    (selected, with no `FirstFetchRecorded`). The next Save or Refresh
    retries it.
- **By:** design-for-replay (store before acting; projectors with
  checkpoints; a cut-off last line is ignored).

### D10. Two processes at once
- **Decided:** cron's `mailfeed refresh` can run while `serve` is running.
  To keep a single writer, every operation holds an exclusive file lock on
  `<state-dir>/journal.lock` from the moment it reads the journal until it
  has written its checkpoint. `serve` keeps no state in memory between
  requests: it reads the journal under the lock each time. A command waits
  up to 60 s for the lock, then fails with a message that names the lock
  file.
- **By:** boundary-communication#single-owner, applied to the journal
  across processes.

### D11. What is fetched
- **Decided:**
  - **First save of a mailbox:** fetch every unread email in it into
    `initial-archive.xml`.
  - **Refresh:** fetch every unread email in each selected mailbox, and add
    to `feed.xml` those whose email id is not yet recorded for that mailbox
    in any document.
  - An old unread email moved into the mailbox counts as new.
  - Read emails are never fetched. An entry stays in the feed after its
    email is read.
  - "New since last check" means "not recorded yet", decided by email id
    and not by time, so neither our clock nor Fastmail's decides it.
  - A refresh of a mailbox whose first fetch is pending does the first
    fetch instead.
- **By:** Owner (answer 3) for unread only and moved-in mail. Using the
  record by id is my call: it makes a repeated refresh do nothing, as
  design-for-replay asks of reactions.

### D12. Scrubbing what Fastmail returns
- **Decided:** `jmap` checks every field mailfeed acts on, as it enters,
  and drops all other fields.
  - **Mailbox fields:**
    - `id`: must not be empty.
    - `name`: must not be empty.
    - `parentId`: null, or an id present in the same list.
    - `sortOrder`: a missing value becomes 0.
  - **Email fields:**
    - `id`: must not be empty.
    - `threadId`: must not be empty.
    - `receivedAt`: must be a valid RFC 3339 time. It is converted to UTC.
    - `subject`: null becomes `(no subject)`.
    - `from`: null or empty becomes the name `unknown sender` with no
      address.
    - `preview`: null becomes an empty string.
    - In every text field, characters that XML 1.0 cannot carry are
      replaced with U+FFFD.

  A batch with bad records keeps the valid ones and reports each bad one
  with every field it broke. Reports show at most 20 records, with a count:
  "3 rejected of 120 emails; all shown". This applies to emails and also to
  mailboxes. A mailbox whose parent was rejected is reported too.

  A failure of the system itself, such as an unreachable server, HTTP 401,
  or a JMAP method error, stops at once. It is reported once and not
  collected as a rejection.
- **By:**
  - Owner (answer 6) for keeping the valid ones and reporting the rest.
    Extending that answer to mailboxes is my call.
  - scrub-on-entry#step-2 to scrub-on-entry#step-5 for the field rules,
    the 20-record cap, and system failures.
  - utc-computation#convert-to-utc-on-entry for converting to UTC.

### D13. What an entry carries
- **Decided:**
  - Title: the subject.
  - Author: the first `from` (name and email).
  - `published` and `updated`: the received time, in UTC with `Z`.
  - Summary: the text preview.
  - One `alternate` link to the message in Fastmail's web app.

  Entry id: `urn:mailfeed:email:<accountId>:<emailId>`. Feed id:
  `urn:mailfeed:mailbox:<accountId>:<mailboxId>`. All documents of one
  folder share the feed id. Entries are listed newest first, by added-at
  time and then by received time. The link pattern lives in `jmap`, the one
  place that knows Fastmail.
- **By:** Owner (answer 1) for the content. The ids, order and link
  placement are my call.
- **Decided (link pattern):**
  `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<account>`.
  **By:** Owner (follow-up answer 1), from the sample
  `https://app.fastmail.com/mail/Inbox/T7f3a9c2e1b4d5a60.M5e8b2c1d9f0a7e34?u=8a2f4c19`:
  thread id, then message id, then account id.
  - **Assumption 1:** the `T` and `M` prefixes are part of the JMAP ids.
    Fastmail's JMAP thread and email ids start with those letters, so the
    ids are put in as JMAP returns them, with nothing added.
  - **Assumption 2:** `u` is the JMAP account id with its leading `u`
    removed. Fastmail's JMAP account ids have the form `u8a2f4c19`. If the
    account id has no leading `u`, it is used as it is.
  - **Assumption 3:** the `<mailbox>` segment is the mailbox's name,
    URL-escaped. The sample only shows `Inbox`, so how a nested mailbox is
    written is unknown.
  - Every assumption sits in the one function in `jmap` that builds the
    link. If an assumption is wrong, only that function and its tests
    change.
  - **Check by the owner after Story 3:** open one generated link from a
    nested mailbox in a real run.

### D14. Output paths
- **Decided:**
  - A folder's path mirrors its mailbox's name path:
    `<output-dir>/<Parent>/<Child>/`.
  - The path is fixed when the mailbox is first selected and never changes
    after that, even if the mailbox is renamed or moved in Fastmail. A feed
    reader's subscription URL must keep working.
  - A name segment has `/`, `\` and NUL replaced with `_`.
  - A segment equal to `.`, `..`, `feed.xml`, `initial-archive.xml`, or
    one matching `archive-*.xml`, gets ` (mailbox)` appended.
  - If a new path matches one already fixed, ` (2)`, ` (3)` and so on is
    added to its last segment.
  - Parent directories of a selected child are created even when the
    parent is not selected.
- **By:** grow-dont-break#step-5 (feed URLs are an external contract). The
  owner accepted fixing paths at selection. The sanitising rules are my
  call.

### D15. Unchecking and checking again
- **Decided:** Unchecking a mailbox stores `MailboxDeselected`. After that,
  `refresh` skips it and its files are left alone. Checking it again keeps
  its first path and does not repeat the first fetch. The next refresh adds
  whatever is unread and not yet recorded, including mail that arrived
  while it was unchecked.
- **By:** Owner (answer 5).

### D16. Feed documents and the archive chain
- **Decided:** The documents follow RFC 4287 (Atom) and RFC 5005 (archived
  feeds). Each selected folder holds:
  - `initial-archive.xml`: an archive document with the first fetch's
    entries. It has `<fh:archive/>`, a `current` link to `feed.xml`, and no
    `prev-archive`. Prune never changes it.
  - `feed.xml`: the subscription document. It has a `self` link to
    `feed.xml` and a `prev-archive` link to the newest archive (at first,
    `initial-archive.xml`). It holds only entries added in the current ISO
    week once prune has run.
  - `archive-<ISO year>w<ISO week, 2 digits>.xml`, for example
    `archive-2026w09.xml`: an archive document with the entries added in
    that week. It has `<fh:archive/>`, a `current` link to `feed.xml`, and
    a `prev-archive` link to the archive that came before it.

  All hrefs are relative file names. Archives carry no `next-archive`.

  A document's `updated` is the latest added-at time among its entries. An
  empty document uses the folder's first selection time.

  The title is the mailbox name path joined with ` / `, for example
  `Lists / Golang`.
- **By:** The owner's request for the file names and the `prev-archive`
  chain. RFC 5005 for `fh:archive` and `current`. Leaving out
  `next-archive` and the rules for `updated` and the title are my call.

### D17. The prune rule
- **Decided:** Prune moves every entry in `feed.xml` whose added-at time
  falls in an ISO week before the current one. The entries go into one
  archive per ISO week they fall in.
  - When prune makes archives for weeks W1 < W2:
    - W1's `prev-archive` is what `feed.xml` pointed to before.
    - W2's `prev-archive` is W1.
    - `feed.xml` then points to W2.
  - Weeks with no entries get no archive.
  - A second prune in the same week finds nothing and changes nothing.
  - If an entry falls in a week that already has an archive (the clock went
    backwards), prune fails for that folder. The message names the week and
    the current time. Prune changes nothing for that folder.
- **By:** Owner (answer 4, option a: added-at time decides the age). The
  rule for an already archived week is my call.

### D18. Which clock and which zone
- **Decided:**
  - Each operation reads the clock once, in the coordinator, converts the
    time to UTC, and passes it down. That instant is every new entry's
    added-at time and prune's "now".
  - ISO weeks are worked out in UTC. Each week computation converts its
    inputs to UTC itself and does not trust their zone.
  - Two times are kept for each email:
    - The received time (from Fastmail) is shown in the feed.
    - The added-at time (our clock) decides the age.
  - No offsets are kept, because feed readers convert the UTC times for
    the person reading.
- **By:** time-in-tests#clock-in-coordination-only. The owner accepted UTC
  weeks. Also utc-computation#utc-unless-one-zone-matters,
  utc-computation#convert-to-utc-on-entry,
  utc-computation#compute-in-its-zone and
  utc-computation#local-time-only-for-people.

### D19. Failures
- **Decided:**
  - **No failure identities.** The page and the CLI only show failures;
    nothing branches on what kind they are.
  - **Results are reported per folder.** Refresh and prune report each
    folder's result separately: entries added or moved, rejected emails, or
    the folder's failure. One folder failing does not stop the others.
  - **A system failure stops the whole run.** For example, the session
    cannot be fetched, or the lock cannot be taken. It is reported once.
  - **Every message names what failed and the values involved.** For
    example, `refresh "Lists / Golang" (mailbox M123): Email/query: HTTP 401
    from https://api.fastmail.com/jmap/api/`.
  - **CLI exit status.** The CLI exits with status 1 if any folder failed
    or the run stopped. Rejected emails alone exit with status 0, but they
    are printed, so cron mails them to you.
- **By:** failure-identity#step-1, failure-identity#step-4 (the caller acts
  on each folder) and failure-identity#step-5. Owner (answer 6) for
  rejected emails showing on the page and in the CLI output. The exit codes
  are my call.

### D20. Feature flags
- **Decided:** No flags. This is a new tool with one user, and every part
  is added alongside the others.
- **By:** flag-your-changes#step-1.

### D21. Test layers
- **Decided:** These layers are recorded in `.bjornstack/conventions.md`
  in Story 0.
  - **Unit:** all computation in `subscription`, `feed` and `jmap`'s
    scrubbing, and the coordinators with test doubles.
  - **Black-box integration:**
    - Playwright tests drive the page and run the CLI against a real
      `mailfeed` binary and the fake JMAP server.
    - They check the files in the output directory, which is what the
      feed reader's web server reads.
    - The owner calls these "E2E tests". In our terms they are black-box
      integration tests, because Fastmail is stubbed.
  - **Consumer contract:** `jmap` tests check the JMAP calls and fields
    mailfeed uses against `jmaptest`. Its responses follow RFC 8621's
    shapes.
  - **End-to-end:** not adopted. Nothing in the test suite talks to
    Fastmail.
- **By:**
  - Owner, for Playwright tests that do not hit Fastmail, and unit tests.
  - testing#layer-by-what-you-verify for naming the layers.
  - testing__contract#step-2 for the contract tests.

### D22. The fake JMAP server and keeping tests apart
- **Decided:** `jmaptest` is a Go HTTP server. It serves the JMAP session
  and `Mailbox/get`, `Email/query` and `Email/get`, and it pages results.
  It has a control API that tests use to set things up:
  - `POST /_test/accounts` creates an account (token, mailboxes, emails).
  - `POST /_test/accounts/{token}/emails` adds emails.
  - `POST /_test/accounts/{token}/emails/{id}/read` marks an email read.
  - `POST /_test/accounts/{token}/fail` makes the next API call fail with a
    chosen HTTP status.

  It also accepts malformed records for scrub tests.

  Playwright's global setup starts one fake server. Each test creates its
  own account with a unique token, temporary state and output directories,
  and its own `mailfeed` process listening on `127.0.0.1:0`. `serve`
  prints `listening on http://127.0.0.1:<port>`.

  Go contract tests start `jmaptest` in-process.
- **By:**
  - Owner ("let the agent choose") for choosing a fake server. The owner
    accepted it.
  - isolated-test-execution#step-1 and black-box-integration
    (testing__black-box-integration#scope-data-per-test) for scoping by
    account.
  - testing__black-box-integration#real-inside-stub-outside.

### D23. Time in tests
- **Decided:**
  - **Prune's decision** (which week each entry is in, and what moves) is
    tested as a computation with "now" passed in as data.
  - **Selection and refresh** Playwright tests run the shipped binary
    against the real clock. They check `updated` by capturing it and
    verifying it falls between the test's start and end.
  - **The prune Playwright test** is about time passing (entries added,
    then a later week). It runs a binary built with the `clocktest` build
    tag. That build adds a `--clock-file` flag, which reads "now" from a
    file the test writes. The shipped build does not contain this code.
    The fixed times are Wednesdays at 12:00 UTC, far from any week
    boundary.
  - **Zones.** The Go suite runs with the machine's zone set east and west
    of UTC: `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`. Every Playwright test that
    reads the clock runs under both zones.
- **By:**
  - time-in-tests#how-tests-get-times (cases 1 and 3),
    time-in-tests#controlled-clock-as-collaborator and
    time-in-tests#fixed-times-far-from-boundaries.
  - whole-object-assertion#step-2 (capture and verify).
  - utc-computation#run-tests-in-other-zones.

### D24. How unit tests are written
- **Decided:**
  - **Computation tests.** `subscription` and `feed` are tested with real
    values and no doubles. Every week computation has cases from east and
    west of UTC that fall on different dates. For example, Monday 00:30 at
    +02:00 is still Sunday in UTC, and Sunday 21:00 at −05:00 is already
    Monday in UTC.
  - **Coordinator tests.** `mailfeed.Service` receives four collaborators:
    the mail source (`jmap` client), the journal, the projector's file
    writer, and the clock. Each is replaced with a double, and the tests
    follow the N+1 pattern (one error-path test per collaborator plus one
    happy path).
  - **Builders.** `internal/testdata/build` holds builders for `feed.Entry`,
    `jmap.Email` and `subscription.Mailbox`, with named edge cases:
    - no subject
    - no sender
    - empty preview
    - a subject with `<`, `&` and a control character
    - a received time with a non-UTC offset
  - **Table tests.** Three or more cases of one operation go in a table
    with every field set.
  - **Whole-document comparison.** Rendered documents are parsed back into
    a struct and compared as a whole, never as strings.
  - **Black-box tests.** One happy and one unhappy test for each feature
    boundary.
- **By:** testing__unit#step-2, testing__unit#step-3,
  utc-computation#test-east-and-west, test-data-builders#step-1 to
  test-data-builders#step-6, parameterized-test-structure#step-2,
  whole-object-assertion#step-1 and
  testing__black-box-integration#one-happy-one-unhappy.

### D25. Slicing
| Slice | Kind | What the owner sees | Why cut here |
|---|---|---|---|
| 0 | slice 0 | `mailfeed serve` page answers. Playwright and the fake JMAP server run in `make test`. | New service and toolchain (D5) |
| 1 | vertical | Mailboxes listed, nested, with checkboxes | First thing the user does. Selection with the first fetch is too large to review as one slice (about 1,000+ lines), so it is cut along what the user does: see, choose, receive. |
| 2 | vertical | The checked state is saved and survives a restart, and folders appear in the output directory | As above |
| 3 | vertical | The first save writes `initial-archive.xml` with all unread mail, and `feed.xml` | As above |
| 4 | vertical | The Refresh button adds new unread mail to `feed.xml` | Refresh is a separate part from selection, and the button and CLI are separate triggers |
| 5 | vertical | `mailfeed refresh` from cron | Second trigger for refresh |
| 6 | vertical | The Prune button and `mailfeed prune` move older entries into weekly archives | Prune is a separate part. Its triggers reuse the plumbing from Stories 4 and 5, so they stay one slice. |

- **By:** thin-vertical-slice#one-slice-not-split and
  thin-vertical-slice#slice-one-useful-sooner. The order (refresh before
  prune) is my call. Prune needs entries in `feed.xml`, and only refresh
  puts them there.

Within each story, the work follows the outside-in loop:
1. A failing Playwright test.
2. Coordinator tests.
3. Computation tests.
4. Unhappy path.

(testing__outside-in-loop#step-1 to testing__outside-in-loop#step-5)

---

## Part 2: Stories

These apply to every story:
- Go tests run under `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`.
- `make test` runs the Go tests and Playwright.
- No test talks to Fastmail.
- Builders live in `internal/testdata/build`.

### Story 0: Walking skeleton (slice 0)
**As the owner, I can build and start mailfeed and see its test harness run.**

Acceptance criteria:
1. The Go module `mailfeed` has `cmd/mailfeed` with the subcommand
   `serve`, which takes `--listen` (default `127.0.0.1:8080`). It refuses
   any address that is not loopback, with a message naming the address.
   `serve` prints `listening on http://<addr>` once it is accepting
   connections. `--listen 127.0.0.1:0` works.
2. `GET /` returns an HTML page with `<h1>mailfeed</h1>`. This story does
   no other work.
3. `jmap/jmaptest` contains the fake server, with the session endpoint and
   `POST /_test/accounts` only. `jmap/jmaptest/fakejmap` runs it and
   prints its URL.
4. `e2e/` is a Node project using `@playwright/test`. Global setup builds
   `mailfeed` and `fakejmap` and starts `fakejmap`. A per-test fixture
   starts `mailfeed serve` on port 0 with its own temporary directories.
   One test opens `/` and sees the heading.
5. `make test` runs `go test ./...` under both TZ values, then the
   Playwright suite.
6. `.bjornstack/conventions.md` records the test layers from D21.

### Story 1: See my mailboxes (slice 1)
**As the owner, I open the page and see all my Fastmail mailboxes, nested, each with a checkbox.**

Acceptance criteria:
1. `serve` needs `FASTMAIL_TOKEN` and accepts `--jmap-session-url`
   (default `https://api.fastmail.com/jmap/session`). If `FASTMAIL_TOKEN`
   is missing, `serve` exits with status 1 and a message naming the
   variable.
2. `jmap.Client` fetches the session, which gives it the API URL and the
   primary mail account id. It then calls `Mailbox/get` and returns
   `[]jmap.Mailbox{ID, Name, ParentID, SortOrder}`, scrubbed as D12 says,
   plus the rejected records.
3. `GET /` shows the mailboxes as nested `<ol>` elements. Each `<li>`
   holds `<label><input type="checkbox" name="mailbox" value="<id>">
   <name></label>` and, if the mailbox has children, a nested `<ol>`.
   Siblings are ordered by `sortOrder`, then by name.
4. Rejected mailboxes are listed under "Mailboxes Fastmail sent that could
   not be shown". Each one gives its id (if any) and every broken field.
   The list is capped as D12 says.
5. If Fastmail cannot be reached, or rejects the token, the page shows the
   failure message from D19 and no list.
6. **Contract tests** (`jmap`, against `jmaptest`): the session is parsed,
   the mailbox list is parsed, and HTTP 401 gives a failure that mentions
   the URL and the status.
7. **Unit tests:**
   - A table of mailbox scrub cases: empty id, empty name, unknown
     `parentId`, a child of a rejected parent, and missing `sortOrder`.
   - A test of building the nesting tree (computation, in `jmap` or a
     page-model function in `cmd/mailfeed`, whichever has the tree).
8. **Playwright:**
   - Happy path: an account with `Inbox`, `Lists`, `Lists/Golang` and
     `Lists/Rust` shows `Golang` and `Rust` inside the `<ol>` under
     `Lists`.
   - Unhappy path: when the fake server fails with 401, the page shows a
     message containing `401`.

### Story 2: Save my selection (slice 2)
**As the owner, I tick mailboxes and press Save. They stay ticked after a restart, and their folders appear in the output directory.**

Acceptance criteria:
1. `serve` requires `--state-dir` and `--output-dir`.
2. `journal` meets the design-for-replay JSONL rules:
   - Append-only `<state-dir>/journal.jsonl`.
   - One line per write, holding every event of that write.
   - Each line is fsynced before the call returns.
   - A cut-off last line is ignored on reading.
   - Each projector's checkpoint is stored in its own file under the
     state dir.
   - An exclusive `flock` on `<state-dir>/journal.lock` is held for each
     operation (D10).
3. The form posts to `POST /selection` with the checked `mailbox` values.
   Ids that are not in the current Fastmail list reject the whole form.
   Nothing is stored, and the page names the unknown ids.
4. `subscription` decides the events (D8):
   - `MailboxSelected`, with the path fixed by the D14 rules, for each
     newly checked mailbox.
   - `MailboxDeselected` for each newly unchecked one.
   - Nothing for unchanged ones.
   A mailbox that is checked again keeps its first path.
5. After storing, the projector creates the folder directories for
   selected mailboxes. It writes no files yet. Unchecking leaves the
   directories alone.
6. `GET /` shows the selected mailboxes as checked, using current state
   built from the journal.
7. **Unit tests:**
   - Table tests for path building: nesting, `/` in a name, a segment
     named `feed.xml`, `..`, and a collision with an existing fixed path.
   - Table tests for deciding events from (current state, submitted ids).
   - A `journal` test that a cut-off last line is ignored.
   - `journal` tests that two openers do not both hold the lock.
   - Coordinator N+1 tests for `Service.Select`.
8. **Playwright:**
   - Happy path: check `Lists/Golang`, save, restart `mailfeed`, and it is
     still checked. `<output>/Lists/Golang/` exists.
   - Unhappy path: posting an id the account does not have leaves the
     journal unchanged (no new folders) and shows the id on the page.

### Story 3: First save fetches my unread mail (slice 3)
**As the owner, the first time I save a mailbox I get `initial-archive.xml` with all its unread mail and an empty `feed.xml` ready for new mail.**

Acceptance criteria:
0. Each email's link follows the D13 pattern. A table test in `jmap`
   covers:
   - Thread `T7f3a9c2e1b4d5a60`, email `M5e8b2c1d9f0a7e34`, account
     `u8a2f4c19` and mailbox `Inbox` give
     `https://app.fastmail.com/mail/Inbox/T7f3a9c2e1b4d5a60.M5e8b2c1d9f0a7e34?u=8a2f4c19`.
   - An account id with no leading `u` is used as it is.
   - A mailbox name containing a space and `/` is URL-escaped.
1. `jmap.Client.UnreadEmails(mailboxID)` calls `Email/query` with the
   filter `{inMailbox, notKeyword: "$seen"}`, sorted by `receivedAt`
   ascending. It pages until it has every id, then calls `Email/get` in
   batches no larger than the session's `maxObjectsInGet`, asking for
   `id, threadId, receivedAt, subject, from, preview`. It returns scrubbed
   `jmap.Email` values (D12), each with its Fastmail link, plus the
   rejected records.
2. For each mailbox with a pending first fetch, the save stores
   `FirstFetchRecorded` and `EntriesAdded{target: initial}` in one write.
   Each entry's added-at time is the time the coordinator read for this
   operation.
3. The projector writes `initial-archive.xml` and `feed.xml` as D16 says:
   - `feed.xml` has no entries and a `prev-archive` link to
     `initial-archive.xml`.
   - `initial-archive.xml` has every fetched entry (D13) and no
     `prev-archive`.
   Files are written by temporary file and rename. The checkpoint is
   written last (D9).
4. A mailbox that was already saved before gets no second fetch, whether
   it stayed checked or was unchecked and checked again.
5. After saving, the page shows one line per folder, such as
   `Lists / Golang: 42 unread emails saved to initial-archive.xml`. Below
   it are the rejected emails, each with its id (if any) and its broken
   fields, capped and counted as D12 says. A folder whose fetch failed
   shows its D19 message and stays pending.
6. If `mailfeed` stops after storing the events and before writing the
   files, the next operation writes them (projector catch-up).
7. **Unit tests:**
   - `feed` rendering: each document parsed back and compared as a whole
     (D24). This covers empty `feed.xml`, an initial archive with builder
     entries, and every entry edge case from `build`.
   - `feed`: `updated` for empty and non-empty documents.
   - Email scrub table.
   - Coordinator N+1 for the first fetch: mail source fails, journal
     fails, writer fails.
   - The projector catches up from a checkpoint behind the newest event.
8. **Contract tests:** paging over more than one `Email/query` page, and
   batching `Email/get`.
9. **Playwright:**
   - Happy path: an account where `Lists/Golang` has 3 unread and 1 read
     email. After checking it and saving, `initial-archive.xml` holds
     exactly the 3 unread entries with subject, author, published time,
     summary and link. `feed.xml` has no entries and its `prev-archive` is
     `initial-archive.xml`. `updated` is checked by capture and verify.
   - Unhappy path: one of the unread emails has no `receivedAt`. The other
     2 are saved, and the page names the rejected email's id and
     `receivedAt`.

### Story 4: Refresh from the page (slice 4)
**As the owner, I press Refresh and new unread mail in my selected mailboxes is added to their `feed.xml`.**

Acceptance criteria:
1. `POST /refresh` runs `Service.Refresh` over every selected mailbox:
   - A mailbox with a pending first fetch gets Story 3's first fetch.
   - Every other mailbox: fetch its unread emails, and let `feed` choose
     those whose id is not recorded for that mailbox in any document.
     Store `EntriesAdded{target: current}` for them, then re-render
     `feed.xml`.
   - A mailbox with nothing new stores nothing.
2. Unchecked mailboxes are skipped, and their files stay as they are.
3. The page shows one line per folder: entries added, rejected emails, or
   the folder's failure (D19). One folder's failure does not stop the
   others. A session failure stops the run and shows one message.
4. Running Refresh twice in a row with no new mail changes no file.
5. **Unit tests:**
   - `feed`: a table for choosing new entries. It covers an id already in
     the initial archive, already in `feed.xml`, already archived, and new.
   - Coordinator N+1 for `Service.Refresh`.
6. **Playwright:**
   - Happy path: after the first save, add 2 unread emails to the fake
     server, plus 1 read email, and mark 1 initial email read. Press
     Refresh. `feed.xml` gains exactly the 2 new entries and
     `initial-archive.xml` is unchanged.
   - Unhappy path: the fake server fails `Email/query` with 500. The page
     shows the folder's failure naming the mailbox and `500`, and
     `feed.xml` is unchanged.

### Story 5: Refresh from cron (slice 5)
**As the owner, cron runs `mailfeed refresh` and my feeds stay current without opening the page.**

Acceptance criteria:
1. `mailfeed refresh --state-dir … --output-dir … [--jmap-session-url …]`
   runs the same `Service.Refresh` as the button.
2. It prints one line per folder in the same format as the page, and the
   rejected emails.
3. It exits with status 1 if any folder failed or the run stopped, and
   with status 0 otherwise (D19).
4. It waits up to 60 s for the journal lock when `serve` is busy. It then
   fails with status 1 and a message naming
   `<state-dir>/journal.lock`.
5. **Playwright** (the CLI is run with Node's `child_process`):
   - Happy path: while `serve` is running for the same directories, run
     `mailfeed refresh` after adding an unread email. It exits with status
     0, `feed.xml` gains the entry, and reloading the page still shows the
     selection.
   - Unhappy path: the fake server fails with 401. The command exits with
     status 1, its output mentions `401`, and no file changes.

### Story 6: Prune into weekly archives (slice 6)
**As the owner, I press Prune or cron runs `mailfeed prune`. Entries from earlier weeks move out of `feed.xml` into `archive-<year>w<week>.xml`, chained so my reader can walk back through them.**

Acceptance criteria:
1. `feed.Prune(state, now)` is a pure function. It returns, per week,
   which entry ids to move. It follows D17 for the chain order, skips
   empty weeks, does nothing on a second prune in the same week, and fails
   when a week is already archived.
2. `Service.Prune` reads the clock once. For each selected folder it
   stores `EntriesArchived` events (all of one folder's weeks in one
   write). The projector then writes the new archive files, oldest first,
   then `feed.xml` (D9). Each archive has `<fh:archive/>`, a `current`
   link to `feed.xml`, and its `prev-archive`. `feed.xml`'s `prev-archive`
   is the newest archive. `initial-archive.xml` is never changed.
3. `POST /prune` shows one line per folder, such as
   `Lists / Golang: 5 entries moved to archive-2026w09.xml`. The command
   `mailfeed prune` prints the same lines and uses the exit codes from
   D19.
4. The build tag `clocktest` adds `--clock-file` to every command. It is
   absent from the default build (D23).
5. **Unit tests:**
   - Table tests for `feed.Prune`:
     - nothing to move
     - one earlier week
     - two earlier weeks, chained in order
     - an entry exactly at Monday 00:00 UTC
     - east and west values (D24)
     - ISO week 53 and the year boundary (e.g. 2027-01-01, which is ISO
       2026w53)
     - a week already archived, which fails
   - The file name format, including zero padding.
   - Coordinator N+1 for `Service.Prune`.
6. **Playwright** (`clocktest` build, run under both TZ values):
   - Happy path:
     1. Set the clock to Wed 2026-03-04 12:00Z and refresh in 2 emails.
     2. Set it to Wed 2026-03-11 12:00Z and refresh in 1 email.
     3. Set it to Wed 2026-03-18 12:00Z and press Prune.

     Then:
     - `archive-2026w10.xml` holds the 2 entries, with `prev-archive`
       `initial-archive.xml`.
     - `archive-2026w11.xml` holds 1 entry, with `prev-archive`
       `archive-2026w10.xml`.
     - `feed.xml` is empty, with `prev-archive` `archive-2026w11.xml`.
     - Pressing Prune again changes no file.
   - Unhappy path: the output folder is read-only during prune, so the
     page shows the failure naming the path. After the folder is made
     writable, the next `mailfeed prune` writes the archives and
     `feed.xml` from the stored events.

---

## Open items
- **After Story 3 (owner):** open one generated link to a mailbox nested
  inside another and confirm it opens the message. This checks Assumption 3
  in D13 (the mailbox segment); the sample URL already covers the other
  two.
