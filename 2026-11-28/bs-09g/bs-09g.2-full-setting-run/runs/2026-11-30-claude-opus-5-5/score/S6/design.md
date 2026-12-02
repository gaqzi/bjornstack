# mailfeed — design and stories

`mailfeed` is a Go service. It reads selected Fastmail mailboxes over JMAP
and turns their unread email into Atom feeds with an RFC 5005 archive chain.
The owner reads these feeds in their own feed reader.

How decisions are cited:

- **Owner tN**: the owner's answer to question N in the interview.
- **Prompt**: the owner's first request.
- **`<strategy>#<step>`**: a step in the project's engineering guidance.
- **Tenet design-for-replay**: the project tenet with that name.
- **Fact**: something a standard or the platform settles, with no choice
  left to make.

Each choice says what was decided and who decided it. Where the decision is
my call, the owner may correct it.

---

## Part 1: Purpose and scope

| # | Decision | Decided by |
|---|----------|------------|
| P1 | The one reader is the owner, in their own feed reader. A static web server serves the output dir as it is. | Owner t1 |
| P2 | Each entry holds the subject, the sender, the date, a link that opens the email in Fastmail, and the text preview. It never holds the full body. | Owner t2 |
| P3 | Refresh and prune run two ways: as CLI subcommands (for cron), and as "Refresh" and "Prune" buttons in the web UI. Both ways call the same code. | Owner t3 |
| P4 | The web UI is for localhost only. Authentication is out of scope. | Owner t4 |
| P5 | mailfeed is read-only towards Fastmail. It never changes keywords, mailboxes or email. | Owner t5 |
| P6 | Refresh adds only unread email that is new to the folder, and that includes email moved in. Once an entry is added, it stays, even if the email is later read or moved out. | Owner t6 |
| P7 | Each selected mailbox has its own `feed.xml`, holding only its own email. Child mailboxes are not rolled up into their parent. | Owner t7 |
| P8 | Unchecking a mailbox stops refreshing it. Its files are kept. | Owner t11 |
| P9 | Out of scope: renaming or moving mailboxes in Fastmail. Everything is keyed by JMAP mailbox id. | Owner t12 |
| P10 | Out of scope: authentication, the full email body, writing to Fastmail, and deleting output files. | Owner t2, t4, t5, t11 |

---

## Part 2: Design choices

The choices are in dependency order: each one comes after the choices it
depends on.

### D1. Program name

- **Decided:** The program is called `mailfeed`. Its Go module path is
  `mailfeed`, and it builds one binary, `mailfeed`.
- **Decided by:** Owner t14.

### D2. Record of truth: an append-only event log

- **Decided:** Every change is stored as an event in an append-only JSON
  Lines file, the *journal*. The following are all projections rebuilt from
  the journal, and nothing else writes them:
  - `feed.xml`
  - `initial-archive.xml`
  - every `archive-*.xml`
  - the checkbox state shown in the UI
- **Decided by:** Owner t13, applying tenet design-for-replay. The tenet's
  "Small systems too" section covers a single program: one file, with one
  line per write.

### D3. Packages and their names

- **Decided:** The code is split into the units below.

  | Path | Domain it owns |
  |------|----------------|
  | `internal/fastmail` | The JMAP client. It turns JMAP responses into mailfeed's own `fastmail.Mailbox` and `fastmail.Email` types, and checks them on entry (D11). No JMAP wire type leaves this package. |
  | `internal/journal` | The event log: the event types, the file format, appending and reading. This is the shared contract between the domains. |
  | `internal/subscription` | Which mailboxes are selected and what each one has already taken in. It is a pure projection over journal events. |
  | `internal/feed` | Atom documents, ISO-week bucketing and the archive chain (a pure projection over journal events), plus `feed.Dir`, which writes documents into the output dir. |
  | `internal/sync` | The coordinator for the select, refresh and prune operations. It reads the clock, calls `fastmail`, decides which events to store, appends them, and asks `feed` to rebuild. |
  | `cmd/mailfeed` | The entry points: flags, the `serve`, `refresh` and `prune` subcommands, and the localhost page's HTTP handlers and template. All of them call `sync`. |

- **Decided by:**
  - **Owner t14** chose `fastmail`, `feed`, `subscription` and `sync`.
  - **The `journal` package** follows domain-first-packaging#type-where-invariants-enforced, whose list of good choices includes "a small contract package scoped to one boundary for an event no single domain owns". The owner confirmed the name in A2 (`ledger` and `history` were the alternatives).
  - **Putting the UI in `cmd/mailfeed` instead of its own package is my call.** I cite domain-first-packaging#identify-domains: the page is an entry point, not a domain, and a `web` package would name a technical role. The guidance's over-packaging misapplication also applies.
  - **The import direction is my call.** `subscription` and `feed` import only `journal`. Only `sync` imports `fastmail`, `subscription`, `feed` and `journal`. I cite domain-first-packaging#no-sibling-domain-imports and #wrap-external-at-boundary.
- **Note:** `sync` has the same name as Go's standard library package
  `sync`. A file that needs both must alias one of them, for example
  `mfsync "mailfeed/internal/sync"`. The owner chose the name knowing this
  (t14).
- **Exported names:** I chose these per
  domain-first-packaging#exports-extend-package-name:
  - `sync.Runner` with the methods `Select`, `Refresh` and `Prune`
  - `feed.Build`, `feed.Dir`, `feed.Week`
  - `subscription.Project`, `subscription.State`
  - `journal.File`, `journal.Event`
  - `fastmail.Client`

### D4. Who owns each piece of shared data

- **Decided:** Each piece of shared data has exactly one writer.
  - **The journal file:** only `journal.File` reads or writes it. Others go
    through `Append(events)` and `ReadAll()`.
  - **The output dir:** only `feed.Dir` writes it.
  - **The selection state:** this is derived by `subscription.Project` and
    is never stored separately.
  - **Fastmail:** only `fastmail.Client` talks to it.
- **Decided by:** My call, per boundary-communication#single-owner and
  #remove-back-doors. Playwright tests read the output files as a consumer
  does, which is not a back door: the files are mailfeed's published output.

### D5. Two runs at once

- **Decided:** A cron `refresh` and a UI button can overlap, and both would
  write the journal and the output dir. To prevent that, every operation
  that writes takes an exclusive lock on `<journal>.lock` (a non-blocking
  `flock`).
  - If the lock is held, the operation fails at once and stores nothing. The
    error says `another mailfeed run holds <path>`.
  - The CLI exits with status 1. The page answers 409 (see D12).
  - `mailfeed serve` holds the lock only while an action runs, never while
    it is idle.
- **Decided by:** My call, per boundary-communication#single-owner. There is
  one writer at a time.

### D6. Journal format and events

- **Decided:** The journal is a JSON Lines file.
  - **One line per operation:** each line is
    `{"events":[ ... ]}`, holding every event one operation stored together.
  - **Synced before use:** the line is `fsync`ed before anything is rebuilt
    from it.
  - **Cut-off last line:** if the last line was cut off (no trailing
    newline, or not valid JSON), it is ignored on reading and truncated
    away before the next append.
  - **Bad earlier line:** any earlier line that is invalid, or that holds an
    unknown event type, makes the command fail. The error names the file
    and the line number, and nothing is rebuilt.
  - **Timestamps:** every event carries `at`, a UTC instant from the clock
    that was read once for that operation (D9).

  | `type` | Fields | Meaning |
  |--------|--------|---------|
  | `mailbox_selected` | `mailboxId`, `path` | The owner checked a mailbox. `path` is the output folder, fixed at the mailbox's first selection (D8). |
  | `mailbox_deselected` | `mailboxId` | The owner unchecked a mailbox. |
  | `entry_added` | `mailboxId`, `emailId`, `receivedAt`, `subject`, `from` (`{name, email}` or null), `preview`, `link`, `initial` (bool) | An unread email was taken into this mailbox's feed. `initial` is true for email taken in at the mailbox's first selection. |
  | `pruned` | `mailboxId`, `throughWeek` (for example `"2026w49"`) | Entries from weeks before `throughWeek` now live in week archives. |

  `entry_added` keeps everything a feed needs, so the files can be rebuilt
  even after the email has been deleted in Fastmail.
- **Decided by:**
  - The file rules (one line per write, sync before acting, cut-off last
    line ignored) come from tenet design-for-replay, "Small systems too".
  - Keeping the needed fields from the input comes from the same tenet,
    "Relying on another system": a deleted email cannot be fetched again.
  - Failing on a bad earlier line is per scrub-on-entry#step-4: the journal
    is read back from disk, so it is checked again.
  - The event names are my call.

### D7. Rebuilding the projection

- **Decided:** The output files are always a full rebuild from the journal.
  - **When:** the files are rebuilt at `serve` start-up and after every
    successful append.
  - **Which mailboxes:** every mailbox that was ever selected, including
    deselected ones. Their files come out byte-identical, because no new
    event touches them, so P8's "keep its files" holds with no special case.
  - **How each file is written:** to a temporary file in the same
    directory, then renamed over the old one, so a reader never sees half a
    file.
  - **No checkpoint:** the projector keeps none. It replays the whole
    journal, which is small enough for one person's unread mail.
  - **Same output every time:** a rebuild is deterministic. It reads no
    clock. Every time in the output comes from events.
- **Decided by:** My call, per tenet design-for-replay. Current state is
  kept only by projectors, and a rebuild must give the same state. This is
  also why a run that stops halfway is safe (D13).

### D8. Output folder paths

- **Decided:** A mailbox's output folder is the path of its mailbox names
  from the root, for example `Lists/Go/`. The path is worked out at the
  mailbox's first selection and stored in `mailbox_selected`. It is never
  worked out again (P9).
  - **Unsafe characters:** in each segment, `/` and `\` become `-`.
  - **Unusable names:** a name that is empty, `.` or `..` becomes the
    mailbox id.
  - **Collisions:** if the path is already taken by another mailbox in the
    journal, `-<mailboxId>` is appended to the last segment.
  - **Unselected parents:** a parent that is not selected is only a
    directory. It has no feed of its own.
- **Decided by:**
  - Mirroring the mailbox tree comes from the prompt, item 4.
  - Keying by id and never re-deriving the path come from owner t12.
  - The rules for sanitising names and resolving collisions are my call:
    they keep the path safe, and the same path on every rebuild (D7).

### D9. Clock, zone and ISO weeks

- **Decided:**
  - **What decides the week:** an entry's ISO week comes from its
    `receivedAt`.
  - **Which zone:** the week is computed in **UTC**.
    - The owner has not yet picked a zone (t10, confirmed again in A4).
    - If they pick one later, it becomes an input of `feed.Week`, and this
      section must say which zone and why.
    - Because files are rebuilt from the journal, a later change of zone
      re-buckets every entry consistently. It also renames archives that
      have already been published.
  - **Entry to the code:** every instant is converted to UTC where it
    enters:
    - JMAP `receivedAt`
    - journal values read back from disk
    - the clock
  - **Reading the clock:** the clock is read **once per operation**, in
    `sync`. That instant is used for the events' `at` and, in prune, for
    "the current week".
  - **No offsets kept:** JMAP's `receivedAt` is a UTCDate with no offset
    anyone reads, so no offset is stored.
  - **Output times:** times in the Atom output are written in UTC with `Z`.
  - **Week format:** `<ISO year>w<two-digit ISO week>`, for example
    `2026w49` or `2026w05`. The year is the ISO week-numbering year, so
    `2027-01-01T12:00:00Z` belongs to `2026w53`.
- **Decided by:**
  - Using `receivedAt` comes from owner t9.
  - UTC comes from owner t10 and A4 ("keep UTC until I pick one"), with
    utc-computation#utc-unless-one-zone-matters.
  - Converting on entry comes from utc-computation#convert-to-utc-on-entry.
  - Reading the clock once per operation comes from
    time-in-tests#clock-in-coordination-only.
  - Not keeping offsets comes from utc-computation#keep-offset-people-read.
  - Writing UTC with `Z` comes from
    utc-computation#local-time-only-for-people.
  - The two-digit week is a fact from ISO 8601. It also keeps file names
    sorted.

### D10. Feed and archive layout (the projection rules)

- **Decided:** For each mailbox, `feed.Build` works out the documents from
  that mailbox's events. `T` stands for the largest `throughWeek` among its
  `pruned` events, and is "none" if it was never pruned.

  **Which entry goes where:**
  - Entries with `initial = true` go to `initial-archive.xml`. They stay
    there forever, and prune never touches them.
  - Entries with `initial = false` whose week is earlier than `T` go to
    `archive-<week>.xml`, one file per week that has at least one entry. A
    late entry for a week that was already archived lands in that week's
    archive. If that week had no archive yet, the file is created and joins
    the chain in its sorted place.
  - Every other entry goes to `feed.xml`.

  **The chain** (newest to oldest; each document has exactly one
  `prev-archive`, except `initial-archive.xml`, which has none):
  - `feed.xml` points to the newest week archive, or to
    `initial-archive.xml` if there are no week archives.
  - Each week archive points to the next older week archive, or to
    `initial-archive.xml`.

  **Every document:**
  - Relative links: `<link rel="self" href="<own file name>"/>`.
  - Archives, `initial-archive.xml` included, also carry
    `<fh:archive/>` (namespace `http://purl.org/syndication/history/1.0`)
    and `<link rel="current" href="feed.xml"/>`.
  - `<id>`: `urn:mailfeed:<mailboxId>:feed`, `:initial` or `:<week>`.
  - `<title>`: the mailbox path; archives add ` — <week>` or
    ` — initial`.
  - `<author><name>mailfeed</name></author>` at feed level.
  - `<updated>`: the newest entry's `receivedAt`. A document with no
    entries uses the `at` of the mailbox's first `mailbox_selected`.

  **Every entry:**
  - `<id>`: `urn:mailfeed:<mailboxId>:<emailId>`.
  - `<title>`: the subject, or `(no subject)` if the subject is empty.
  - `<author>`: the sender's name (or their address if there is no name)
    and their email. If there is no sender, the name is `(unknown sender)`.
  - `<published>` and `<updated>`: `receivedAt`.
  - `<summary type="text">`: the preview.
  - `<link rel="alternate" href="<link>"/>`.

  **Order:** entries are newest `receivedAt` first, with ties broken by
  `emailId`.
- **Decided by:**
  - The prompt fixes the file names and the prev-archive pointers.
  - The relative `self` and `prev-archive` links come from owner t1.
  - One archive per earlier week, chained oldest to newest, comes from
    owner t8.
  - Merging late entries into an archived week comes from owner t9.
  - The entry contents come from owner t2.
  - `fh:archive` and the `current` link are a fact: RFC 5005 requires
    `fh:archive` in an archive document and recommends the `current` link.
  - The ids, titles and the `updated` rule are my call: they make the
    rebuild deterministic (D7).

### D11. Checking data on entry from Fastmail

- **Decided:** `fastmail` checks only the fields mailfeed acts on, and drops
  every other field.

  | Response | Fields checked, and what is valid |
  |----------|-----------------------------------|
  | Session | `apiUrl` is an absolute URL. `primaryAccounts["urn:ietf:params:jmap:mail"]` is not empty. `capabilities["urn:ietf:params:jmap:core"].maxObjectsInGet` is greater than 0. |
  | `Mailbox/get` | `id` is not empty and unique. `name` is not empty. `parentId` is null or names a mailbox in the same response. There are no parent cycles. `sortOrder` is an integer ≥ 0. |
  | `Email/query` | Each id is a non-empty string. |
  | `Email/get` | `id` is not empty and is one of the ids requested. `receivedAt` parses as RFC 3339 and is converted to UTC. `subject` is a string or null (null becomes `""`). `from` is null or a list of `{name: string or null, email: non-empty}`, and only the first address is used. `preview` is a string. Ids in `notFound` are skipped: the email is gone, so it is not new. |

  **How violations are reported:** every violation in a record is reported,
  naming the field. At most 20 records are shown, with counts, for example
  `3 errors in 140 mailboxes; all shown`. A failure of the system itself
  (a refused connection, a non-2xx status, or a JMAP `error` method
  response) is reported as that failure alone, not as a violation.

  **What happens to a bad response** depends on what is bad:
  - **A malformed email in `Email/get`:** the valid emails are stored and
    each bad one is skipped. The run still succeeds. Each skipped email is
    reported by id with every violation in it, for example
    `Inbox: skipped email Mf3a9: receivedAt "yesterday" is not RFC 3339`.
    - The CLI prints the skipped lines to stderr, so cron mails them, and
      exits with status 0.
    - The page shows them in a `<p role="alert">` list beside the
      `role="status"` summary, with status 200.
    - A skipped email is never written to the journal. While it stays
      unread and in the folder, every later refresh tries it again. If it
      is valid by then, it is added with `initial: false`, even if it was
      first skipped during a first selection.
    - The cap of 20 shown records still applies, with the counts.
  - **A bad Session, `Mailbox/get` or `Email/query` response:** the whole
    operation is rejected and nothing is stored. Without these, no email
    can be placed in a feed.
- **Decided by:**
  - Checking at the boundary comes from scrub-on-entry#step-1 to #step-6.
  - The cap of 20 is the strategy's default (scrub-on-entry#step-4).
  - Storing the valid emails and reporting the bad ones (id and reason) in
    the run output and on the page comes from owner A1.
  - Rejecting a bad Session, Mailbox or query response whole is my call.
    Owner A1 is about "one malformed email", and these responses hold no
    email that could be kept.
  - Reporting one failure per skipped email comes from
    failure-identity#step-4: the owner acts on each email separately.

### D12. Failures callers handle differently

- **Decided:** Only two failures have an identity:
  - `sync.UnknownMailbox{ID}`: the submitted form names a mailbox id that
    Fastmail did not list. The page answers **400**.
  - `sync.Busy{LockPath}`: the lock is held (D5). The page answers **409**.

  Every other failure has no identity:
  - The page answers 500 with the message in `<p role="alert">`.
  - The CLI prints the message to stderr and exits with status 1.
  - `fastmail` keeps the outside message but none of the outside identities
    (HTTP status, JMAP error type).

  Messages name what failed and the values involved, for example:
  - `refresh mailbox "Lists/Go" (id m42): Email/get: HTTP 401 from https://api.fastmail.com/jmap/api/`
  - `MAILFEED_FASTMAIL_TOKEN is not set; want a Fastmail API token with mail read access`

  Tests check the identity and the facts in a message, never its wording.
- **Decided by:** My call, per failure-identity#step-1, #step-3, #step-5 and
  #step-6.

### D13. What happens when a run stops halfway

- **Decided:** Each operation follows the same steps in this order:
  1. Read the clock once.
  2. Fetch everything it needs from Fastmail. This has no side effects
     (P5).
  3. Decide its events.
  4. Append them as **one line**, and `fsync` it.
  5. Rebuild the files.

  What a stop at each point means:
  - **Before step 4 completes:** nothing was stored. Running the operation
    again starts clean.
  - **After step 4:** the next run, or `serve` start-up, rebuilds the files
    from the journal.

  Refresh is idempotent: an email already in a mailbox's `entry_added`
  events is never added again. Prune stores no event if `T` already equals
  the current week. One refresh stores all mailboxes' entries in one line,
  so a Fastmail failure on any mailbox stores nothing, and the next run
  picks everything up. A malformed email does not fail the run: it is
  skipped and reported (D11), and the next run tries it again.
- **Decided by:** My call, per tenet design-for-replay (store before acting;
  rebuild gives the same state) and D7.

### D14. How "new" email is found

- **Decided:** For each mailbox, refresh works in three steps:
  1. Run `Email/query` with the filter
     `{inMailbox: <id>, notKeyword: "$seen"}`, paging until all ids are
     read.
  2. Keep the ids that are **not** already in that mailbox's `entry_added`
     events.
  3. Run `Email/get` for those ids, in batches of at most
     `maxObjectsInGet`, fetching the properties `id`, `receivedAt`,
     `subject`, `from` and `preview`.

  No JMAP state string is kept. On a mailbox's first selection, the same
  query fetches everything, and the entries are stored with
  `initial: true`.

  One consequence: an email that was read before selection and is later
  marked unread again counts as new. This is accepted.
- **Decided by:**
  - Owner t6 settles what counts: unread, new to the folder, and moved-in
    email included. A set difference against the journal catches moved-in
    email, which a "received after" filter would miss.
  - Running the initial fetch on first selection comes from the prompt,
    item 3.

### D15. Selecting, re-selecting and deselecting

- **Decided:** Saving the form stores the difference between the boxes
  submitted and the current selection:
  - **A mailbox selected for the first time:** `mailbox_selected` plus its
    initial `entry_added` events.
  - **A mailbox selected again after a deselect:** `mailbox_selected` only,
    with no initial fetch. The next refresh picks up whatever unread email
    it has not seen.
  - **A mailbox unchecked:** `mailbox_deselected`.

  Refresh and prune act on selected mailboxes only.
- **Decided by:**
  - "On first save for a folder" comes from the prompt, item 3.
  - Stopping refresh for deselected mailboxes and keeping their files comes
    from owner t11.
  - Leaving deselected mailboxes out of prune is my reading of t11: "stop
    refreshing it" means the mailbox is left alone. Its files stay as they
    are (D7).

### D16. Command line, configuration and page

- **Decided:**

  **Commands:** `mailfeed serve`, `mailfeed refresh`, `mailfeed prune`.

  **Flags** (all commands unless noted):

  | Flag | Required | Default | Meaning |
  |------|----------|---------|---------|
  | `--out` | yes | none | The output dir. |
  | `--journal` | no | `./mailfeed.jsonl` | The journal. It must be outside `--out`, so the web server never serves it. The program refuses a journal path inside `--out`. |
  | `--session-url` | no | `https://api.fastmail.com/jmap/session` | The JMAP session to use. Tests point it at their stand-in. |
  | `--listen` | no (`serve` only) | `127.0.0.1:8080` | The listen address. A non-loopback address is refused. |

  **Token:** read from the environment variable `MAILFEED_FASTMAIL_TOKEN`.
  `prune` does not need the token, because it does not contact Fastmail.

  **Page:**
  - `GET /` lists the mailboxes live from Fastmail, inside one
    `<form method="post" action="/selection">`.
    - Each level of the tree is an `<ol>`. Each mailbox is an `<li>`
      holding `<label><input type="checkbox" name="mailbox" value="<id>"> <name></label>`,
      followed by its children's `<ol>` if it has any.
    - Siblings are ordered by `sortOrder`, then by name.
    - A box is checked when the mailbox is currently selected.
    - The form ends with a "Save" button.
  - Two separate forms post to `POST /refresh` and `POST /prune`, with
    buttons labelled "Refresh" and "Prune".
  - Each POST answers by rendering the page again.
    - On success it shows a summary in `<p role="status">`, for example
      `Inbox: 3 new` or `Lists/Go: 12 entries moved into archive-2026w48.xml`.
    - On failure it shows the message in `<p role="alert">`, with the
      status from D12.

  **Fastmail link:** each entry's `link` is built from one pattern, kept as
  a single constant in `fastmail`:
  `https://app.fastmail.com/mail/<mailboxId>/<emailId>`, using the JMAP
  ids.
- **Decided by:**
  - Localhost only comes from owner t4. Both triggers come from owner t3.
    Read-only comes from owner t5. The link pattern comes from owner A3.
  - The nested `<ol>` with checkboxes comes from the prompt, item 2.
  - A configurable session URL, so tests never reach Fastmail, comes from
    the prompt's testing requirements.
  - Keeping the journal outside `--out` is my call: it holds the same
    entries plus selection history, and only the feeds are meant to be
    served (t1).

### D17. Test layers

- **Decided:**
  - **Black-box integration tests (Playwright).** The owner calls these
    E2E. In the guidance's terms they are black-box integration tests,
    because Fastmail is stood in for.
    - They drive the browser and the `mailfeed` CLI. They assert on the
      page and on the files in `--out`, parsing the XML.
    - Each test starts its own JMAP stand-in, `mailfeed` process, temp
      `--out`, journal and port, and points `--session-url` at the
      stand-in.
    - How the stand-in serves the captured responses is left to the
      building agent.
    - The captured responses committed to the repo are **synthetic or
      redacted**. They contain no real mail and no token.
    - Budget: one happy path and one unhappy path per feature (select,
      refresh, prune).
  - **Unit tests (Go)**, written as external `_test` packages:
    - **Computations, tested with real values and no doubles:**
      - `feed.Build`
      - `feed.Week`
      - `subscription.Project`
      - path derivation (D8)
      - `fastmail`'s checks and translation, fed JSON documents
      - `journal` encoding and decoding, including a cut-off last line
    - **The `sync.Runner` coordinator:** its direct collaborators are
      `fastmail.Client`, `journal.File`, `feed.Dir` and a clock (four, at
      the guidance's limit). It gets N+1 tests, each collaborator replaced
      by a double.
  - **Consumer contract check against real Fastmail.** This is opt-in and
    run by hand (S6).
  - **The project's adopted layers** (unit, black-box integration, and the
    opt-in consumer contract check) are recorded in
    `.bjornstack/conventions.md`.
- **Decided by:**
  - Playwright, no Fastmail in E2E, and unit tests for the core come from
    the prompt.
  - The re-capture check comes from owner t15.
  - Naming and budgeting the layers comes from
    testing#layer-by-what-you-verify and #budget-each-layer.
  - Starting from a walking skeleton comes from
    testing#start-from-walking-skeleton.
  - Per-test isolation comes from
    testing__black-box-integration#scope-data-per-test.
  - Organising tests by feature comes from
    testing__black-box-integration#organize-by-feature.
  - The unit test split comes from testing__unit#step-2 and #step-3.
  - Covering only the calls mailfeed makes comes from
    testing__contract#step-2.
  - Keeping private mail out of the repo is my call.

### D18. Time in tests

- **Decided:**
  - **Week decisions** (bucketing, `T`, current week, late entries) are
    tested in unit tests. `now` and `receivedAt` are passed in as data, and
    no clock is used.
  - **Playwright prune tests** use captured email with `receivedAt` years in
    the past (2019), and let `mailfeed` read the real clock. That email
    always ends up archived, whatever day the test runs. Whether an entry
    stays in `feed.xml` for the current week is tested in unit tests only.
  - **East and west of UTC:** `feed.Week` tests include:
    - `2026-11-30T00:30:00+02:00`: Monday where it was sent, but
      `2026-11-29T22:30Z` in UTC, so **2026w48**.
    - `2026-11-29T21:00:00-05:00`: Sunday where it was sent, but
      `2026-11-30T02:00Z` in UTC, so **2026w49**.
    - `2027-01-01T12:00:00Z`: **2026w53**.
  - **Machine zone:** the whole Go suite runs twice, with
    `TZ=Etc/GMT-2` (UTC+2) and `TZ=Etc/GMT+5` (UTC−5). The signs in these
    names are inverted.
  - **No test hooks:** no shipped code reads a test setting to change
    "now".
- **Decided by:**
  - Passing times in as data comes from time-in-tests#how-tests-get-times
    1.1.
  - Old data with the real clock comes from how-tests-get-times 1.2 and
    time-in-tests#fixed-times-far-from-boundaries.
  - No test hooks comes from time-in-tests#controlled-clock-as-collaborator.
  - The east and west cases come from utc-computation#test-east-and-west.
  - The two machine zones come from utc-computation#run-tests-in-other-zones.

### D19. How the feature is cut into slices

- **Decided:**
  - **Slice 0:** mailfeed is a new project, which is a deploy path the
    codebase has never run, so there is a slice 0.
  - **The cut:** the rest is cut along what the owner does:
    1. see the mailboxes
    2. save the selection
    3. the first save produces feeds
    4. refresh
    5. prune
    6. the re-capture check, a separate part the owner uses on their own

    Slices 1 to 3 are one flow (select → feed). It is cut in three because
    as one slice it would be well over the guidance's limit of about 500
    lines: a JMAP client with checks, the journal, a projection, the page
    and the tests. Each cut stops at something the owner can see.
  - **Slice type:** all slices are vertical.
  - **Late entries** (t9) are not a slice of their own. They follow from
    D10's rule, so they are part of S5.
  - **Deselecting** is part of S2 (saving) and S4 (refresh skips the
    mailbox).
- **Decided by:** My call, per thin-vertical-slice#needs-slice-zero,
  #one-slice-not-split (case 2 for slices 1 to 3, case 1 for S6) and
  #slice-one-useful-sooner.

---

## Part 3: Follow-up answers

The owner settled the first design's open asks as follows:

| # | Question | Owner's answer | Recorded in |
|---|----------|----------------|-------------|
| A1 | Can one malformed email fail a run? | No. Store the valid entries, and report the bad ones (id and reason) in the run output and on the page. | D11, D13, S3, S4 |
| A2 | Name of the event-log package | `journal` | D3 |
| A3 | Fastmail link pattern | `https://app.fastmail.com/mail/<mailboxId>/<emailId>`, built from the JMAP ids | D16 |
| A4 | Zone for ISO weeks | Not decided yet. Keep UTC until the owner picks one. If they do, D9 must name the zone and the reason. | D9 |

No asks are open.

---

## Part 4: Stories

Every story is done when all of the following hold:

- `go test ./...` passes under both `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`.
- The Playwright suite passes.
- No test reaches `*.fastmail.com`.

### S0. Slice 0: mailfeed builds, serves and is tested (wiring only)

**Value:** the owner can run `mailfeed serve` and open a page; CI-style
checks run.

Acceptance criteria:
1. The Go module is `mailfeed`, with the binary at `cmd/mailfeed`.
   `mailfeed serve --out <dir>` listens on `127.0.0.1:8080` and answers
   `GET /` with 200 and a page titled `mailfeed`.
2. `mailfeed serve --listen 0.0.0.0:8080` exits with status 1 and a message
   naming the address and saying only loopback is allowed.
3. A `Makefile`, or an equivalent script, has these targets:
   - `test`: the Go suite under both TZ values (D18).
   - `e2e`: builds the binary and runs Playwright.
   - `recapture`: a placeholder that exits with status 0.
4. One Playwright test starts the binary on a free port with a temp
   `--out` and asserts the page title.
5. `.bjornstack/conventions.md` records the adopted test layers (D17).
6. There is no business logic: no JMAP and no feeds.

### S1. See my mailboxes as a nested checklist

**Value:** opening the page shows every Fastmail mailbox, nested and
checkable.

Acceptance criteria:
1. `GET /` fetches the JMAP session from `--session-url` using the token in
   `MAILFEED_FASTMAIL_TOKEN`, then runs `Mailbox/get` and renders the tree
   as D16 describes. All boxes are unchecked, because nothing is saved yet.
2. `fastmail` checks the Session and Mailbox responses per D11 and returns
   `fastmail.Mailbox` values (`ID`, `Name`, `ParentID`, `SortOrder`). No
   JMAP wire type is exported.
3. Unit tests for `fastmail`:
   - a valid capture translates to the expected mailboxes (asserting on
     whole values);
   - a capture with a `parentId` that is missing from the response, an empty
     `name` and a duplicate `id` is reported as all three violations,
     naming the fields;
   - an HTTP 401 is reported as a failure, not as a violation.
4. A missing `MAILFEED_FASTMAIL_TOKEN` makes `serve` exit with status 1,
   naming the variable.
5. **Playwright happy path:** a stand-in serves a synthetic tree with
   `Inbox`, `Lists` (holding the child `Go`) and `Receipts`. The page shows
   `Lists` → `Go` as an `<ol>` nested inside `Lists`' `<li>`, with one
   checkbox per mailbox whose `value` is the mailbox id.
6. **Playwright unhappy path:** the stand-in answers the session request
   with 401. The page answers 500 and shows a `role="alert"` naming the
   session URL and status 401.

### S2. Save which mailboxes I follow

**Value:** checking boxes and pressing Save is remembered across reloads
and restarts.

Acceptance criteria:
1. `journal.File` implements D6: appending one line per call with `fsync`,
   reading everything back, ignoring and truncating a cut-off last line,
   and failing on an invalid earlier line with the file and the line
   number. `--journal` refuses a path inside `--out`.
2. `POST /selection` with the repeated form field `mailbox` calls
   `sync.Runner.Select`, which stores one line holding
   `mailbox_selected` and `mailbox_deselected` events for the difference
   (D15). No email is fetched yet.
3. `subscription.Project(events)` returns the selected mailbox ids, each
   mailbox's path and whether it was ever selected. `GET /` checks the
   boxes of selected mailboxes.
4. Paths follow D8 and are stored in `mailbox_selected`. Unit tests cover
   a nested path, a name containing `/`, a name `..` and a collision.
5. The lock follows D5. A unit test of `Runner` shows that a held lock
   gives `sync.Busy`. With the lock held, `POST /selection` answers 409.
6. Unit tests for the `Runner` coordinator: one happy-path test, plus one
   failure test each for `fastmail.Client` and `journal.File`, each using
   doubles for all collaborators.
7. **Playwright happy path:** check `Inbox` and `Go`, then Save. The page
   shows `role="status"`. After restarting `mailfeed` against the same
   journal, `Inbox` and `Go` are still checked. Uncheck `Go` and Save:
   after a reload, only `Inbox` is checked.
8. **Playwright unhappy path:** POST a form naming the mailbox id
   `does-not-exist`. The answer is 400, the alert names that id, and the
   journal is unchanged.

### S3. My first save produces feeds for the mailboxes I chose

**Value:** right after saving, `--out` holds a folder per selected mailbox
with `initial-archive.xml` (all the unread email) and an empty `feed.xml`.

Acceptance criteria:
1. On a mailbox's **first** selection, `Select` runs D14's query and get,
   and stores `entry_added{initial:true}` events in the same line as
   `mailbox_selected`. Selecting a mailbox again after a deselect fetches
   nothing.
2. `fastmail` checks `Email/query` and `Email/get` per D11, skips
   `notFound` ids, and builds `link` from the single constant in D16.
   `Email/get` returns the valid emails and, separately, one failure per
   malformed email, holding its id and every violation in it. A unit test
   feeds a capture with two valid emails and one with an unparseable
   `receivedAt` and an empty `from[0].email`. It gets back two emails and
   one failure, which names that id and both fields.
2a. When the save finds malformed emails, the valid ones are stored as
   initial entries, the save succeeds (status 200), and the page lists each
   skipped email's id and reason in `role="alert"`. Skipped emails are not
   in the journal.
3. `feed.Build` produces the documents described in D10 for a mailbox with
   initial entries only:
   - `initial-archive.xml` holds every initial entry, carries `fh:archive`
     and the `self` and `current` links, and has no `prev-archive`.
   - `feed.xml` holds no entries, has `prev-archive` set to
     `initial-archive.xml`, and has `updated` set to the selection's `at`.
4. `feed.Dir` writes each file through a temporary file and a rename, and
   creates the D8 folders. The files are rebuilt at `serve` start-up and
   after every append (D7). A unit test shows that two builds from the same
   events give identical bytes.
5. Unit tests for `feed.Build` assert on whole documents (the parsed
   structure), including:
   - a missing sender
   - an empty subject
   - ordering ties
6. **Playwright happy path:** the stand-in has three unread emails in
   `Inbox` and one in `Go`, all received in 2019. Select both and Save.
   Then `--out/Inbox/initial-archive.xml` has three entries with the
   expected titles, authors, summaries and links,
   `--out/Lists/Go/initial-archive.xml` has one, and each `feed.xml` is
   empty with `prev-archive` set to `initial-archive.xml`.
7. **Playwright unhappy path:** the stand-in fails `Email/get` with a 500.
   The Save answers 500 with an alert, no folder is created, the journal is
   unchanged, and after a reload the boxes are unchecked.

### S4. Refresh adds new unread email to my feeds

**Value:** `mailfeed refresh` (from cron) or the Refresh button adds new
unread email to each selected mailbox's `feed.xml`.

Acceptance criteria:
1. `Runner.Refresh` reads the clock once and works per D14 for each
   **selected** mailbox. It stores one line of `entry_added{initial:false}`
   events for every mailbox together, then rebuilds.
2. Entries already in the journal for that mailbox are never added again,
   whether they were read since or not. Entries stay after the email is
   read or moved out (P6).
3. A deselected mailbox is not queried. Its files are left unchanged.
4. The CLI `mailfeed refresh --out <dir>` prints one line per mailbox, for
   example `Inbox: 2 new`, and exits with status 0. On failure it exits
   with status 1 and the message on stderr. The page's "Refresh" button
   shows the same summary in `role="status"`.
4a. Malformed emails are handled per D11:
   - The valid ones are stored.
   - Each skipped one is reported with its mailbox, id and reason: on
     stderr from the CLI (exit status 0), and in `role="alert"` on the page
     (status 200).
   - A skipped email that is valid on a later refresh is added then.

   A unit test of the `Runner` coordinator, with a `fastmail` double
   returning one valid email and one failure, shows that only the valid
   email is stored and the failure is in the result.
5. `feed.xml` lists its entries newest first, with `updated` set to the
   newest `receivedAt`, and `prev-archive` still `initial-archive.xml`.
6. Unit tests for the `Runner` coordinator's refresh: one happy-path test,
   plus one failure test each for `fastmail`, `journal` and `feed.Dir`.
7. **Playwright happy path:** after S3's setup, the stand-in switches to a
   capture where `Inbox` has one more unread email (from 2019) and one
   email moved in from another mailbox. Press Refresh: `Inbox/feed.xml` has
   exactly those two entries. Run `mailfeed refresh` from the CLI: it
   prints `Inbox: 0 new` and `feed.xml` is byte-identical.
8. **Playwright unhappy path:** the stand-in fails `Email/query` for `Go`.
   Refresh answers 500 with an alert naming `Lists/Go`, no `feed.xml`
   changed, and the journal is unchanged. The stand-in recovers and
   Refresh runs again: both mailboxes get their entries, once each.

### S5. Prune moves past weeks into weekly archives

**Value:** `mailfeed prune` (from cron) or the Prune button leaves only the
current ISO week in `feed.xml`, with older weeks in chained
`archive-<year>w<week>.xml` files.

Acceptance criteria:
1. `feed.Week(t)` returns the ISO year and week of `t` in UTC, formatted as
   in D9. The unit tests include D18's three cases.
2. `Runner.Prune` reads the clock once, works out the current week `W`,
   and stores one line of `pruned{throughWeek: W}` for each selected
   mailbox whose `T` is not already `W`. If there is nothing to store, it
   stores nothing. It does not contact Fastmail and does not need the
   token.
3. `feed.Build` applies D10:
   - Non-initial entries from weeks before `T` go into one archive per
     week. Each archive has `fh:archive`, `self`, `current` and
     `prev-archive` links.
   - The chain runs `feed.xml` → the newest week → … → the oldest week →
     `initial-archive.xml`.
4. **Late entries** (t9): an entry added after a prune, for a week before
   `T`, goes into that week's archive. If that archive did not exist, it is
   created and joins the chain in sorted order. Unit tests cover both
   cases, and also an entry from week `T` itself staying in `feed.xml`.
5. Unit tests for `feed.Build`, with `now` and the entries passed in as
   data:
   - entries in weeks 2026w47, 2026w48 and 2026w49 with `T` = 2026w49 give
     two archives, `feed.xml` holding only the 2026w49 entries, and the
     exact chain;
   - a second prune event with the same `T` changes nothing.
6. The CLI prints, per mailbox, the archive files written and how many
   entries moved. The page's "Prune" button shows the same summary.
7. Unit tests for the `Runner` coordinator's prune: one happy-path test,
   plus one failure test each for `journal` and `feed.Dir`.
8. **Playwright happy path:** after S4's refresh, the `Inbox` entries are
   from two different weeks of 2019. Press Prune. Then:
   - `Inbox/feed.xml` has no entries;
   - there are two `archive-2019wNN.xml` files with the right entries;
   - `feed.xml`'s `prev-archive` is the newer archive, its `prev-archive`
     is the older one, and that one's `prev-archive` is
     `initial-archive.xml`;
   - `initial-archive.xml` is unchanged.
9. **Playwright unhappy path:** run `mailfeed prune` twice from the CLI.
   The second run stores no journal line, and every file is byte-identical
   after it: no duplicate entries and no broken chain.

### S6. Check the captured JMAP responses still match real Fastmail

**Value:** the owner can run one command to see whether the captured
responses the tests rely on still match what Fastmail returns.

Acceptance criteria:
1. `make recapture` (opt-in, and never part of `test` or `e2e`) runs a Go
   test behind the build tag `fastmailcontract`. It needs
   `MAILFEED_FASTMAIL_TOKEN` and skips with a clear message if the token is
   missing.
2. It makes **only** the calls mailfeed makes:
   - Session
   - `Mailbox/get`
   - `Email/query` with D14's filter, on the account's Inbox
   - `Email/get` with D14's properties, for at most 5 ids
3. It passes each real response through `fastmail`'s checks (D11) and
   fails if any check fails.
4. It compares each real response with the committed capture of the same
   call. A response passes when it has every field the checks read, with
   the same JSON type. If not, it fails and names the call, the field, and
   the expected and actual types.
5. It writes the real responses only to a git-ignored directory
   (`e2e/recaptured/`) and prints that path. It never overwrites the
   committed synthetic captures.
6. It is read-only towards Fastmail (P5): it uses only `/get` and `/query`
   methods.
