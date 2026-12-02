# mailfeed — design and stories

`mailfeed` turns selected Fastmail mailboxes into Atom feeds with
RFC 5005 archive chains, so their unread mail can be read in a feed
reader.

In "Decided by", `t<n>` cites the owner's answer to question n of the
first interview round, and `r2-<n>` cites their answer to open question
n of the second round. `<strategy>#<step>` cites the project guidance.
Every choice is settled.

---

## 1. Purpose, users, scope

| | Decision | Decided by |
|---|---|---|
| Who uses it | One person, the owner. A feed reader reads the output dir from a static host. There is one feed per selected mailbox, at `<out>/<mailbox path>/feed.xml`. | Owner, t1 |
| Web UI access | Listens on localhost only, with no login. Default listen address `127.0.0.1:8025`. | Owner, t1 (the default port is an ordinary call) |
| Triggers | Web UI: Save, Refresh and Prune buttons. CLI: `mailfeed serve`, `mailfeed refresh`, `mailfeed prune`, the last two run from cron. No built-in scheduler. | Owner, t2 |
| Towards Fastmail | Strictly read-only. It never sets `$seen` or changes anything else. | Owner, t4 |

**Out of scope:**
- Any write to Fastmail.
- A scheduler.
- Authentication on the UI.
- Attachment files (only their names are listed).
- Sanitising email HTML. Feed readers sanitise content, and none was asked for.
- Deleting output when a mailbox is unticked.
- Following renames.
- More than one Fastmail account per instance.

## 2. Design choices

Each choice comes after the choices it depends on.

### D1. Record of what happened: an append-only event log
**Decision:** every change is stored as an event in an append-only JSON
Lines file, the *journal*, in the state dir. The subscription state and
all feed files are current state, rebuilt from the journal by
projectors.
**Decided by:** owner, t10. This applies Design for Replay
(tenets/design-for-replay.md) as written for small tools.

Journal file rules, from the tenet's "Small systems too":
- One line holds all events stored together in one write.
- Each line is `fsync`ed before anything reacts to it.
- A cut-off last line is ignored on reading.
- The file is only ever appended to.
- Events are named in the past tense and hold the decided facts, not
  the request.

### D2. Where the journal and output live
**Decision:** there are two directories:
- `--state-dir` (default `$XDG_STATE_HOME/mailfeed`) holds
  `journal.jsonl`, the lock file and the projector checkpoint.
- `--out` holds only feed files.

**Decided by:** fact from t1: the output dir is served publicly, so
the journal (full email bodies, the account ID) must not be in it.

### D3. Packages and their names
**Decision:**

| Package | Owns |
|---|---|
| `mailbox` | Talking to Fastmail over JMAP: the session, the mailbox tree, and fetching unread emails. It translates JMAP into `mailbox.Tree`, `mailbox.Mailbox` and `mailbox.Email`. No JMAP type leaves it. |
| `subscription` | Which mailboxes are followed: the folder each was given, when following started or resumed, and its events (`started`, `stopped`) with their projector. |
| `feed` | Atom documents and the archive chain for one mailbox's feed: entries, the first-save backlog, appending, pruning into weekly archives, prev-archive links, its events and the projector that writes the files. |
| `journal` | The journal file: appending one line atomically, reading it back, the lock, and the checkpoint. It stores records `{type, at, data}` and does not know any domain's event types. |
| `mailfeed` (module root) | Coordination: Save selection, Refresh and Prune. It also holds the HTTP handlers for the UI. It imports all four packages above and translates between them. |
| `cmd/mailfeed` | `main`: parses flags and subcommands, and wires real collaborators. |

**Decided by:**
- The names `mailbox`, `feed` and `subscription`, and the binary name
  `mailfeed`: owner, t11.
- The name `journal`: owner, r2-2. `history` was the other option;
  `eventlog` was ruled out as a technical-role name
  (domain-first-packaging#name-for-domain).
- Translating JMAP types inside `mailbox`:
  domain-first-packaging#wrap-external-at-boundary.
- `feed` never imports `mailbox` or `subscription`; the coordinator
  translates `mailbox.Email` into `feed.Entry` and passes the folder in:
  domain-first-packaging#no-sibling-domain-imports.
- Naming the coordinator for the product, so that no technical-role
  package (`app`, `web`, `handlers`) appears: domain-first-packaging#name-for-domain.
- Export names: `feed.Entry` and `feed.Archive`, not `feed.FeedEntry`:
  domain-first-packaging#exports-extend-package-name.

### D4. Who owns shared data
**Decision:**

| Shared data | Written by | Owner, and its contract |
|---|---|---|
| `journal.jsonl` | Save, Refresh and Prune, from both the UI and the CLI | `journal` owns the file and its line format (`Append([]Record)`, `Read() []Record`). Each domain owns its event payloads (`subscription.Started`, `feed.EntriesAdded`, …) and their decoding. The coordinator only passes records between `journal` and the domains. |
| Subscription state | `subscription` projector only | `subscription.State`, rebuilt from events. |
| Files under `--out` | `feed` projector only | `feed` owns the file names, the chain and the bytes. Nothing else writes in `--out`. |
| The mailbox tree and emails | Fastmail | `mailbox` is the only reader. |

**Decided by:** boundary-communication#single-owner,
boundary-communication#explicit-contract and
boundary-communication#remove-back-doors. Projectors as the only
writers of current state: Design for Replay, rule 4.

### D5. The UI and the CLI at the same time
**Decision:** cron may run `mailfeed refresh` while `serve` is up.
- Every command takes an exclusive `flock` on `<state-dir>/lock`, then
  reads the journal, appends its events and projects.
- `serve` holds no state between requests. Every page load and action
  rebuilds from the journal under the lock, so it sees what cron
  appended.

**Decided by:** a fact from t2 (two processes append to one file) and
boundary-communication#single-owner (only one writer at a time). The
journal is small, so a full rebuild per action is cheap.

### D6. What happens when a run stops halfway
**Decision:**
- Fetching from Fastmail has no outside effect, so a failure before the
  append stores nothing. The request fails loudly: the UI shows the
  message, and the CLI exits non-zero with it on stderr.
- All events for one Save, one Refresh or one Prune are appended as
  **one** journal line, across all mailboxes involved. Either all of
  that run's change is stored or none of it is.
- After the line is synced, the `feed` projector writes the files.
  Every file is written to a temp file in the same dir and then
  `rename`d. Within one feed, archive files are written first and
  `feed.xml` last, so `feed.xml` never points at a missing file.
- If the process stops after the append but before the files are
  written, the projector writes them on the next run of any command.
  It records the last event it finished in `<state-dir>/feed.checkpoint`.
  On every run it rebuilds every feed from the whole journal and
  rewrites only the files whose bytes changed. The projector reads no
  clock, so a rebuild gives the same bytes.

**Decided by:**
- Store before acting, and one write per request: Design for Replay,
  rules 2 and 4, and its "Many records at once".
- Failing loudly when nothing is stored: the tenet's "Storing the event
  is the moment of change".
- The file write order: a fact, the chain's links.

### D7. Failure identities
**Decision:** none. Every failure, whether from Fastmail, the journal or
the files, is shown or printed with what was being done and the values
involved, and the request stops. No caller handles any failure
differently from the others. `mailbox` keeps the JMAP or HTTP message
text but never exposes JMAP error types.
**Decided by:** failure-identity#step-1, failure-identity#step-3 and
failure-identity#step-5.

### D8. Connecting to Fastmail
**Decision:**
- The token comes from the `FASTMAIL_TOKEN` environment variable, sent
  as a Bearer token.
- `--jmap-session-url` defaults to `https://api.fastmail.com/jmap/session`.
- The service uses the account in `primaryAccounts["urn:ietf:params:jmap:mail"]`.
- Calls used: `Mailbox/get` (all), `Email/query` and `Email/get`.

**Decided by:** facts about Fastmail's JMAP API and the single-account
scope (§1). The session URL is real configuration, not a test hook
(time-in-tests#controlled-clock-as-collaborator only bars test-only
overrides). E2E tests point it at the stand-in.

### D9. Scrubbing JMAP responses
**Decision:** `mailbox` checks every field the service acts on and
builds domain values from them. It discards everything else.

Each field and what makes it valid:

| Field | Valid when |
|---|---|
| Mailbox `id` | Non-empty. |
| Mailbox `name` | Non-empty. |
| Mailbox `parentId` | Null, or the ID of a mailbox in the same response. No cycles. |
| Email `id`, `threadId` | Non-empty. |
| Email `receivedAt` | A valid RFC 3339 instant. |
| Email `subject` | May be empty. An empty subject is shown as `(no subject)`. |
| Email `from` | May be empty. |
| HTML / text body | At least one of `htmlBody` and `textBody` resolves to a `bodyValues` entry. An empty body is allowed. |
| Attachment names | May be empty. A missing name is shown as `(unnamed)`. |

Errors are reported like this:
- Each bad record is reported with every violation in it, naming the
  fields.
- At most 20 bad records are reported, with a count such as
  `3 errors in 120 emails; all shown`.
- A transport or auth failure stops the checking at once and is
  reported alone.

What a bad record does depends on what it is:
- **Emails: the valid ones are saved and the bad ones are reported.**
  - Valid emails become entries as usual.
  - Each bad email is reported by email ID, with every field it
    violates, on the page (UI) and on stderr (CLI), on every run that
    fetches it.
  - The reply also names what was saved: the number of entries added
    per folder.
  - Bad emails are not stored. A later Refresh fetches them again and
    reports them again until they become valid or stop being unread.
- **Mailboxes: one bad mailbox rejects the whole tree.** A tree with a
  dangling `parentId` or a cycle cannot be shown correctly in part.

**Decided by:**
- The checks and the report format: scrub-on-entry#step-2,
  scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5
  and scrub-on-entry#step-6.
- Saving valid emails and reporting bad ones each run: owner, r2-3, the
  choice scrub-on-entry#step-4 asks for.
- Rejecting the whole mailbox tree: scrub-on-entry#step-4's default.
  The owner's answer r2-3 covers emails only.

### D10. Selection: first save, unticking, resuming
**Decision:** Save compares the ticked boxes with the current
subscriptions.
- **Newly ticked, never subscribed before:**
  1. Fetch every unread email in the mailbox (`Email/query` with
     `inMailbox` and `notKeyword: "$seen"`, then `Email/get`).
  2. Store `subscription.Started{mailboxId, folder, at: now, first: true}`.
  3. Store `feed.Created{mailboxId, folder, title, backlog: [entries]}`.

  The projector creates the folder, `initial-archive.xml` holding the
  backlog (even when it is empty), and `feed.xml` with no entries and
  `prev-archive → initial-archive.xml`.
- **Unticked:** store `subscription.Stopped{mailboxId, at}`. The
  folder's files are left as they are, and Refresh skips the mailbox
  (owner, t6).
- **Bad emails at first save:** they are reported (D9) and left out
  of the backlog. Their `receivedAt` is before `Started.at`, so later
  Refreshes never fetch them. This is a consequence of t6 and r2-3: the
  first save is the only time a backlog is taken.
- **Ticked again after a stop:** store `subscription.Started{…, first:
  false, at: now}`, which keeps the original folder. There is no
  backlog fetch. Refresh only considers mail received after this `at`
  (owner, t6).

**Decided by:** the prompt (steps 3 and 5) and the owner's answer t6.

### D11. Output folder for a mailbox
**Decision:**
- At the first save, the folder is the mailbox's path of names from
  the root, for example `Newsletters/Tech`. It is recorded in
  `subscription.Started` against the mailbox ID and never changes
  afterwards, even if the mailbox is renamed or moved.
- Each name becomes one path segment. In it, `/`, `\`, NUL and control
  characters are replaced with `_`. A segment of `.` or `..` becomes
  `_`. Other Unicode is kept.
- If the computed folder equals a folder already recorded for another
  mailbox, `-<mailboxId>` is appended to the last segment.
- A ticked child with an unticked parent still gets its full path. The
  parent's directory then holds no feed of its own.

**Decided by:**
- Freezing the folder and keying it on the mailbox ID: owner, t7.
- Mirroring the mailbox path: the prompt, step 4.
- The segment rules and collision suffix: a fact. Mailbox names may
  hold characters that are not safe in paths, and t7 means a later
  mailbox can take a name a frozen folder already uses.

### D12. Refresh: finding new mail
**Decision:** for each mailbox with an active subscription:
1. Query `Email/query` with filter `{inMailbox, notKeyword: "$seen",
   after: <latest Started.at>}`.
2. Drop IDs already recorded in this feed, whether in the backlog or
   among added entries.
3. `Email/get` the rest.

All new entries across mailboxes are stored as one line of
`feed.EntriesAdded{mailboxId, entries, addedAt: now}`, one event per
mailbox that has new mail. If nothing is new, nothing is stored. The
projector adds the entries to `feed.xml`. Bad emails are left out and
reported (D9). They are not recorded, so the next Refresh fetches them
again and reports them again, or adds them once they are valid.

Filtering on the subscription's start rather than the time of the last
refresh, and dropping IDs already seen, gives the same result as "since
last check". It also catches mail whose `receivedAt` is earlier than
the last check, for example mail moved in from another folder, and it
never adds an entry twice.

**Decided by:**
- Unread only: owner, t4.
- Mail after resume only: owner, t6.
- The query shape: a fact about JMAP filters, chosen so the feed has
  no gaps or duplicates.

### D13. Atom entries and feeds
**Decision:**

Each **entry**:

| Element | Value |
|---|---|
| `id` | `urn:mailfeed:<accountId>:<emailId>` |
| `title` | The subject. |
| `author/name` and `author/email` | From the first `from` address. |
| `published` | `receivedAt`. |
| `updated` | `addedAt`. |
| `content type="html"` | The HTML body, or the text body HTML-escaped inside `<pre>` when there is no HTML. |
| Attachments | When there are any, an `<ul>` of attachment names appended to the content. |
| `link rel="alternate"` | The message in Fastmail, from `--message-url` (see the note below). |

**Note on the message link:** `--message-url` is a template with
`{accountId}`, `{mailboxId}`, `{threadId}` and `{emailId}`. Its default is
`https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`. The
builder of S2 opens a real message in Fastmail, confirms or corrects
the default, and writes it in the README.

Each **document**:
- **Feed level:**
  - `id` is `urn:mailfeed:<accountId>:<mailboxId>`. Every document in
    one chain shares it.
  - `title` is the folder path.
  - `updated` is the `at` of the newest event that changed that
    document, so a rebuild gives the same bytes.
- **`feed.xml`:**
  - Its entries are sorted newest `addedAt` first.
  - `link rel="prev-archive"` is a relative href.
  - `link rel="self"` is written only when `--base-url` is set; it is
    then `<base-url>/<folder>/feed.xml`.
- **Archives:**
  - Each archive carries `<fh:archive/>`
    (`xmlns:fh="http://purl.org/syndication/history/1.0"`) and
    `link rel="current" href="feed.xml"`.
  - It has `prev-archive` except for `initial-archive.xml`, which has
    none.
  - Archives never change once written; there is no `next-archive`.

**Decided by:**
- Content, the Fastmail link and attachment names: owner, t5.
- Relative `prev-archive` and the optional absolute `self`: owner, t3.
- The archive markers: a fact, RFC 5005.
- The stable `updated`: Design for Replay, rule 4 (a rebuild gives the
  same state).

### D14. Time: which clock, which zone
**Decision:**
- The clock is read **once per command run** (Save, Refresh or Prune)
  in `mailfeed`, converted to UTC, and passed down as `now`. No code in
  `feed`, `subscription` or `mailbox` reads the clock.
- `receivedAt` from JMAP is converted to UTC when it is parsed.
- Two instants are kept per entry:
  - `receivedAt` (the source's time, shown as `published`).
  - `addedAt` (when mailfeed added it). This is the one the prune rule
    uses.

  No offsets are kept: JMAP gives UTC, and nobody reads a sender's
  clock.
- ISO weeks for archive names are computed in **UTC**. The week only
  decides which file an entry lands in, which programs read. No one
  person's clock is the point, and the reader shows entries in its own
  zone.
- Week names are `archive-<ISO week-year>w<2-digit week>.xml`, for
  example `archive-2026w05.xml`. The ISO week-year is used, not the
  calendar year, so 2027-01-01 is `2026w53`. The 2-digit week follows
  ISO 8601's `2026-W05` and sorts lexically.

**Decided by:**
- Clock in coordination only: time-in-tests#clock-in-coordination-only.
- UTC on entry: utc-computation#convert-to-utc-on-entry.
- Which instant prunes: owner, t8.
- UTC weeks: utc-computation#utc-unless-one-zone-matters. The owner
  left the zone to the rules (t9, and again in round 2).
- No offsets kept: utc-computation#keep-offset-people-read.
- Converting inside the week computation:
  utc-computation#compute-in-its-zone.

### D15. Prune: what moves and where
**Decision:**
- An ISO week (UTC) of `feed.xml` entries is archived only when **every
  instant in that week is more than 7 days before `now`**, that is, when
  `now ≥ end of week + 7 days`. Its entries all move at once.
- Every archived entry is more than a week old by `addedAt`, and an
  archive file is complete when written and never reopened.
- `feed.xml` holds 7 to 14 days of entries: the current week and the
  one before it. "feed.xml always points to the current week" means
  its `prev-archive` points to the newest archived week.
- One file per week of the moved items, chained oldest to newest. The
  oldest new archive's `prev-archive` is `feed.xml`'s current
  `prev-archive`. Each later one points to the one before it.
  `feed.xml`'s `prev-archive` then points to the newest new archive.
- A run stores one `feed.EntriesArchived{mailboxId, week, entryIds}`
  per (mailbox, week) in one line. The decision is stored as a fact,
  so a replay does not re-decide it against a different `now`.
- Prune covers every feed that has entries, including those whose
  subscription is stopped. Their `feed.xml` still ages.

**Decided by:**
- Weekly files chained in order: owner, t9.
- The chain links: the prompt.
- `addedAt`: owner, t8.
- Storing the decision: Design for Replay ("Recording the request
  instead of the fact").
- The whole-week boundary rule, with 7 to 14 days in `feed.xml`:
  owner, r2-1. The options rejected were "exactly the current week"
  (Sunday items archived at one day old on Monday) and "each entry at
  7 days" (archive files that grow, breaking the chain rule).
- Including stopped feeds: a fact. Their files are left in place (t6)
  and the feed reader still reads them.

### D16. Test layers
**Decision:**
- **Black-box integration** (the prompt's "E2E"):
  - Playwright drives the browser against the real `mailfeed serve`
    binary.
  - CLI cases run the binary as a subprocess from the Playwright suite.
  - Each feature gets one happy path and one unhappy path.
  - Fastmail is replaced by a **JMAP stand-in server**. The building
    agent picks how to build it. It must be stateful: a test sets its
    account's mailboxes and emails, and changes them between steps
    (for example adds an email before Refresh).
  - Response shapes come from responses captured once from real
    Fastmail, with personal data replaced.
  - No E2E test ever reaches Fastmail.
- **Contract (consumer side):**
  - `mailbox`'s tests run against the stand-in using the captured
    responses. They cover only the calls in D8 and the fields in D9.
  - The same suite can run against real Fastmail when
    `MAILFEED_LIVE_TOKEN` is set. That run is opt-in, never in CI and
    never in E2E. It is how drift between the stand-in and Fastmail
    shows up.
- **Unit:**
  - `feed`, `subscription` and `mailbox`'s translation are computation,
    tested with real values and no doubles.
  - `mailfeed`'s Save, Refresh and Prune are coordinators. Every direct
    collaborator (mailbox source, journal, feed writer) is replaced
    with a double, with N+1 tests each.
- **No end-to-end layer against real services.**
- **First test:** the walking-skeleton Playwright test of slice 0.

**Decided by:**
- Playwright and the stand-in: the prompt.
- The layers and budget: testing#start-from-walking-skeleton,
  testing#push-tests-down, testing#layer-by-what-you-verify,
  testing#budget-each-layer, testing__black-box-integration#real-inside-stub-outside
  and testing__black-box-integration#one-happy-one-unhappy.
- The contract tests: testing__contract#step-2.
- The unit tests: testing__unit#step-2 and testing__unit#step-3.

The project records this layer choice in `.bjornstack/conventions.md`
(testing#layer-by-what-you-verify).

### D17. Test isolation, stored data and time in tests
**Decision:**
- **Isolation:** each E2E test makes its own `--state-dir`, its own
  `--out` and its own account in the stand-in (account ID
  `acct-<test name>`). It starts its own `serve` on a free port, so tests
  run in parallel. There is no suite-level shared state.
- **Prune E2E:** the age comes from data. The test writes a journal
  fixture whose events are dated in 2020, far from any boundary, before
  starting the binary. It then lets the binary read the real clock.
  - Writing that file is not a back door: the journal format is a
    stored contract that new code must keep reading.
  - The shipped program has no clock override.
- **Prune boundaries** (7 days, the week end, ISO year rollover) are
  unit tests of a pure function `feed.Prune(entries, chainHead, now)`,
  with `now` passed in.
- **Zones:**
  - Week computations are tested with inputs east and west of UTC that
    fall on different dates. For example, `2026-11-30T00:30:00+02:00`
    is Sunday W48 in UTC, and `2026-11-29T21:00:00-05:00` is Monday W49
    in UTC.
  - The whole Go suite runs twice in CI, under `TZ=Etc/GMT-2` and
    `TZ=Etc/GMT+5`.
- **Builders:** `feed.Entry` and the JMAP email fixtures are built in
  tests across several files, so they get builders with realistic
  defaults and named edge cases (empty subject, text-only body, no
  attachments, receivedAt with a non-UTC offset). The builders live
  under one test entry point, `internal/testdata/a`. The stand-in JMAP
  server is a stateful double used outside `mailbox`, so it lives there
  too and must pass the contract suite above.

**Decided by:**
- Isolation: isolated-test-execution#step-1, isolated-test-execution#step-2
  and testing__black-box-integration#scope-data-per-test.
- Prune E2E data: time-in-tests#how-tests-get-times (case 2),
  time-in-tests#fixed-times-far-from-boundaries and
  time-in-tests#controlled-clock-as-collaborator.
- Prune boundaries as unit tests: time-in-tests#how-tests-get-times
  (case 1).
- Zones: utc-computation#test-east-and-west and
  utc-computation#run-tests-in-other-zones.
- Builders: test-data-builders#step-1, test-data-builders#step-2 and
  test-data-builders#step-6.
- The stand-in passing a shared suite: compliance-test-suites#step-1.

### D18. Slice 0 and the cut
**Decision:**
- There is a **slice 0**. This is a new project: a new process, a
  local web server, a Playwright harness and a JMAP stand-in, none of
  which have run before. Slice 0 does no business work.
- The journal is a plain file in a dir the service already writes, so
  it arrives with its first use in S1.
- The business work has parts the owner can use apart:
  - choosing mailboxes and getting their feeds
  - refreshing
  - pruning
  - two triggers, UI and CLI, for each of refresh and prune

  Each part is its own vertical slice, the most wanted first.
- Choosing mailboxes and getting their feeds is too large to review as
  one slice (the JMAP fetch, scrubbing, the journal, the Atom writer and
  the projector). So it is cut along what the owner does: S1 is ticking
  and saving boxes; S2 is getting a feed for a first save.

**Decided by:** thin-vertical-slice#needs-slice-zero,
thin-vertical-slice#slice-zero-wires-only,
thin-vertical-slice#one-slice-not-split and
thin-vertical-slice#slice-one-useful-sooner.

---

## 3. Stories

Every story:
- runs `go test ./...` green under both TZ settings (D17)
- runs its Playwright tests green against the stand-in (D16)
- adds nothing that reaches Fastmail from a test

### S0 — Walking skeleton (slice 0)
**Kind:** slice 0. It shows a new process, the UI, the Playwright
harness and the JMAP stand-in working end to end.

**Acceptance criteria:**
1. `go build ./cmd/mailfeed` produces `mailfeed`.
2. `mailfeed serve --state-dir D --out O --listen 127.0.0.1:PORT
   --jmap-session-url URL`, with `FASTMAIL_TOKEN` set, serves `GET /`.
   The page shows `Connected to <account name>`, read from the JMAP
   session.
3. If `FASTMAIL_TOKEN` is unset, `serve` exits non-zero with a message
   naming `FASTMAIL_TOKEN`.
4. The JMAP stand-in:
   - serves `/jmap/session` and `/jmap/api`
   - checks the Bearer token, answering 401 when it is wrong
   - lets each test create its own account
5. The Playwright tests, run with `npx playwright test`, start the
   built binary with fresh temp dirs per test:
   - Happy path: the page shows the account name.
   - Unhappy path: with a wrong token, the page shows an error that
     names the session URL and the HTTP status.
6. CI runs the Go suite twice (`TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`) and
   then Playwright.
7. `.bjornstack/conventions.md` records the test layers from D16.

### S1 — See your mailboxes and save which to follow (vertical)
**Kind:** vertical, the first thing the owner can use. It is cut from
"choose mailboxes and get feeds" along what the owner does (D18).

**Acceptance criteria:**
1. `GET /` lists every mailbox from `Mailbox/get` as nested `<ol>`
   elements:
   - Each mailbox is an `<li>` holding
     `<label><input type="checkbox" name="mailbox" value="<id>"> <name></label>`.
   - Its children are in an `<ol>` inside that `<li>`.
   - Siblings are ordered by JMAP `sortOrder`, then by name.
2. A **Save** button posts the ticked IDs. After Save and a reload, the
   same boxes are ticked.
3. Save appends one journal line: a `subscription.started` (with
   `first: true` and the folder from D11) for each newly ticked mailbox,
   and a `subscription.stopped` for each unticked one. Nothing is
   appended when nothing changed.
4. A mailbox response that fails the D9 checks shows each bad mailbox
   with the fields it violates, and the tree is not shown. For example,
   `parentId` names an unknown mailbox.
5. Unit tests:
   - tree building from `mailbox.Mailbox` values (pure)
   - folder computation from D11: sanitising, the collision suffix, and
     a child under an unticked parent
   - the `subscription` projector and the Save diff
   - `journal`: append and read; a cut-off last line is ignored; one
     line per append
6. Playwright:
   - Happy path: tick two nested mailboxes, Save, reload, and see both
     ticked.
   - Unhappy path: the stand-in returns a mailbox with a dangling
     `parentId`, and the page names that mailbox and `parentId`.

### S2 — First save creates the feed folder (vertical)
**Kind:** vertical. It finishes "choose mailboxes and get feeds".

**Acceptance criteria:**
1. On Save, for each mailbox ticked for the first time ever, the
   service fetches all unread emails (D10). It appends
   `subscription.started{first: true}` and `feed.created{backlog}` in
   the same line as S1's events.
2. Then `<out>/<folder>/` contains:
   - `initial-archive.xml`: an Atom feed with one entry per unread email
     (D13), `<fh:archive/>`, `link rel="current" href="feed.xml"`, and
     no `prev-archive`.
   - `feed.xml`: a valid Atom feed with no entries and
     `link rel="prev-archive" href="initial-archive.xml"`.

   Both files are created even when the mailbox has no unread email.
3. With `--base-url https://feeds.example`, `feed.xml` has
   `link rel="self" href="https://feeds.example/<folder>/feed.xml"`.
   Without it, there is no `self` link.
4. Bad emails (D9) do not stop the Save.
   - The valid ones go into the backlog.
   - The page lists, per folder, the number of entries saved and each
     bad email's ID with every field it violates (capped at 20, with
     the count).
5. If a request to Fastmail fails for any newly ticked mailbox (a
   transport, auth or method error), nothing is appended for the whole
   Save:
   - No folder is created.
   - The page shows the error naming the mailbox.
   - After a reload, the box is not ticked.
6. If the process is killed after the append but before the files are
   written, the next `serve` start (or any command) writes them
   (D6, the checkpoint).
7. Files are written by temp file plus rename. Entries have the D13 id,
   title, author, published, updated, content (HTML, or a text fallback
   in `<pre>`, plus an attachment-name list) and the Fastmail link. The
   S2 builder confirms the `--message-url` default and writes it in the
   README.
8. The `feed` projector is deterministic: rebuilding from the same
   journal gives byte-identical files.
9. Unit tests (whole-document assertions on parsed Atom):
   - documents built from `feed.created`
   - HTML and text-only bodies, an empty subject, attachments
   - `receivedAt` with a non-UTC offset normalised to UTC
   - a rebuild being byte-identical
   - `mailbox` scrubbing a batch with valid and bad emails: the valid
     emails are returned, and each bad one is reported with all its
     violations
   - the 20-record cap and the count message
10. Contract tests:
    - `mailbox.UnreadEmails` against the stand-in with captured fixtures
    - an opt-in live run with `MAILFEED_LIVE_TOKEN`
11. Playwright:
    - Happy path: the stand-in mailbox has 3 unread emails (1 with an
      unparseable `receivedAt`) and 1 read email. Tick it and Save.
      - `initial-archive.xml` holds exactly the 2 valid entries.
      - `feed.xml` is empty with the prev-archive link.
      - The page says 2 entries were saved and names the bad email's ID
        and `receivedAt`.
    - Unhappy path: the stand-in fails `Email/get` with a server error.
      Save shows the error, no folder exists, and the box is unticked
      after a reload.

### S3 — Refresh from the UI (vertical)
**Kind:** vertical, the next part: refresh.

**Acceptance criteria:**
1. A **Refresh** button runs D12 for every active subscription. It
   appends one line of `feed.entries_added` (one event per mailbox with
   new mail, `addedAt` = this run's `now`), then projects. The page
   reports how many entries were added per folder.
2. New entries are added to `feed.xml`, newest `addedAt` first. Entries
   already in `feed.xml`, the backlog or any archive are never added
   again.
3. Emails that are read (`$seen`) are not added, and neither are emails
   received before the subscription's latest start. Re-ticking a
   stopped mailbox adds only mail received after the re-tick
   (owner, t6).
4. Stopped subscriptions are not queried, and their files are
   unchanged.
5. With nothing new, nothing is appended and no file changes (the bytes
   are identical).
6. Bad emails (D9) are left out, and the valid ones are added.
   - The page lists each bad email's ID and violated fields, per
     folder, alongside the count added.
   - A bad email is reported again on every Refresh until it is valid
     or no longer unread. Once valid, it is added.
7. If a request to Fastmail fails for any mailbox (a transport, auth or
   method error), nothing is appended for the run, the page shows the
   error naming the mailbox, and the files are unchanged.
8. Unit tests:
   - the coordinator: doubles for the mailbox source, the journal and
     the feed writer; one happy path plus one failure per collaborator
   - the feed projector for `entries_added`
   - the ID de-duplication
9. Playwright:
   - Happy path: after S2's first save, the stand-in gets four new
     emails: 2 valid unread ones, 1 unread one with an empty `threadId`,
     and 1 read one. Click Refresh.
     - `feed.xml` holds exactly the 2 valid ones.
     - The page names the bad email's ID and `threadId`.

     The stand-in then gives that email a `threadId`. A second Refresh
     adds it and reports no bad emails.
   - Unhappy path: the stand-in fails `Email/query`. Refresh shows the
     error, and `feed.xml` is byte-identical to before.

### S4 — Refresh from cron (vertical)
**Kind:** vertical, the next part: the CLI trigger for refresh.

**Acceptance criteria:**
1. `mailfeed refresh --state-dir D --out O [--jmap-session-url U]
   [--base-url B]`, with `FASTMAIL_TOKEN`, does exactly what S3's
   button does.
   - It prints one line per folder with entries added and exits 0.
   - Bad emails go to stderr, one line each, naming the folder, the
     email ID and every violated field. The valid emails are still
     added, and the exit code is 0, so cron only reports real failures.
   - On failure it prints the error to stderr, exits non-zero, and
     appends nothing.
2. While `serve` is running on the same state dir, `refresh` waits for
   the lock and does not corrupt the journal. A page load in `serve`
   afterwards shows the new state (D5).
3. Tests:
   - Unit: a test of journal locking, with two appenders in separate
     processes or goroutines and every line intact.
   - Playwright (subprocess), happy path: with `serve` up, run
     `mailfeed refresh` and see the new entries in `feed.xml` and the
     UI's count.
   - Playwright (subprocess), unhappy path: with a wrong token, exit
     code ≠ 0, stderr names the session URL, and the files are
     unchanged.

### S5 — Prune from the UI (vertical)
**Kind:** vertical, the next part: prune.

**Acceptance criteria:**
1. A **Prune** button computes, for every feed with entries,
   `feed.Prune(entries, chainHead, now)` under D15. It appends one line
   of `feed.entries_archived{mailboxId, week, entryIds}` per (feed,
   week), then projects.
2. For each archived week, oldest first, the service creates
   `archive-<YYYY>w<WW>.xml` (D14) with that week's entries,
   `<fh:archive/>` and `link rel="current" href="feed.xml"`.
   - The oldest new archive's `prev-archive` is `feed.xml`'s previous
     `prev-archive`.
   - Each newer archive's `prev-archive` is the one before it.
   - `feed.xml` loses those entries, and its `prev-archive` becomes the
     newest new archive.
   - Archives are written before `feed.xml`.
3. Existing archive files are never rewritten. Pruning twice in a row
   changes nothing the second time.
4. Unit tests for `feed.Prune` (table-driven, `now` passed in, whole
   result asserted):
   - no entries
   - a week just inside and just outside the boundary
   - two weeks in one run, chained W47 → W48
   - an ISO year rollover (an entry added 2027-01-01T12:00Z goes to
     `2026w53`; an entry on 2026-12-28 is in `2026w53`)
   - the east and west cases from D17
   - the chain head being `initial-archive.xml`, and being a previous
     weekly archive
5. Playwright (age from data, no clock control):
   - Happy path: the test writes a journal fixture with a subscription,
     a backlog, and `entries_added` events with `addedAt` on
     2020-03-03 (2020w10) and 2020-03-10 (2020w11). It starts `serve`
     and clicks Prune. Expected result:
     - `archive-2020w10.xml` with `prev-archive → initial-archive.xml`
     - `archive-2020w11.xml` with `prev-archive → archive-2020w10.xml`
     - `feed.xml` empty, with `prev-archive → archive-2020w11.xml`
   - Unhappy path: the output folder is made read-only, and Prune shows
     the write error. The folder is made writable again and `serve` is
     restarted (or any action is run). The archives then appear from
     the stored events, with no duplicate entries and no second set of
     events.

### S6 — Prune from cron (vertical)
**Kind:** vertical, the next part: the CLI trigger for prune.

**Acceptance criteria:**
1. `mailfeed prune --state-dir D --out O [--base-url B]` does exactly
   what S5's button does.
   - It needs no `FASTMAIL_TOKEN`, because prune never calls Fastmail.
   - It prints one line per archive written and exits 0.
   - On failure it prints to stderr and exits non-zero.
2. It takes the same lock as the other commands.
3. Playwright (subprocess):
   - Happy path: the S5 fixture run through `mailfeed prune` gives the
     same three files.
   - Unhappy path: an unreadable state dir exits non-zero with the path
     in stderr, and nothing in `--out` changes.

---

## 4. Round-2 answers

| # | Question | Owner's answer |
|---|---|---|
| r2-1 | When a week of `feed.xml` entries is pruned | Once all of the week is more than 7 days old. 7 to 14 days in `feed.xml` is fine (D15). |
| r2-2 | Name of the event-log package | `journal` (D3). |
| r2-3 | One bad email in a fetch | Save the valid emails, and report the bad ones on the page and stderr on every run (D9). |
| — | Time zone for weeks | Not decided by the owner; left to the rules for now, which give UTC (D14). |

## 5. Bad-email reporting

How bad emails are reported:
- A run that reports bad emails but stores the valid ones still
  succeeds, and `refresh` exits 0. The bad emails are reported, not
  failed. This keeps the CLI's exit code for runs that stored nothing.
  It follows from r2-3 and D7.
- The scrub report (D9) and the request failures (D6 and D7) are
  separate. A Fastmail request that fails still stores nothing for the
  whole run.
