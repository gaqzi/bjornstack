# foldercast — design and stories

foldercast is a Go service that turns selected Fastmail mailboxes into Atom
feeds. It reaches Fastmail over JMAP. A page lists the mailboxes nested with
checkboxes. For each checked mailbox, foldercast writes a folder of feed
files: `initial-archive.xml` holds the mailbox's unread emails at the first
save, `feed.xml` holds the current ISO week, and one archive file per
earlier week chains them together as an RFC 5005 archived feed.

Every design choice below says what was decided and who decided it:
**owner** with the question it answers (t1–t7), or the guidance step that
settles it, as `<strategy>#<step id>`.

---

## Design choices

### D1. Purpose and users

- **Decided:** foldercast exists so the owner can read their own Fastmail
  mail in a feed reader. It serves one Fastmail account, and only the owner
  can reach the checkbox page.
- **By:** owner (t1).

### D2. Scope

- **In scope:** listing mailboxes, saving the selection, first-save initial
  archive, refresh, prune, a built-in schedule, and "run now" buttons.
- **Out of scope:**
  - Serving the output directory over HTTP. Any static server or sync tool
    publishes it, so all links between feed files are relative.
  - Marking emails read in Fastmail.
  - More than one account.
  - Login on the page (D1: only the owner reaches it).
  - Removing feed entries when an email is later deleted or moved in
    Fastmail. Feeds only grow, as the prompt says ("appends").
  - Recapturing JMAP fixtures from the owner's account.
- **By:** owner (t1), and the prompt for "appends". Relative links follow
  from the prompt's "pointing to initial-archive.xml".

### D3. Packages and names

- **Decided:**
  - **Service and binary:** `foldercast` (owner, t7).
  - **`mail`** wraps Fastmail JMAP and owns `mail.Mailbox` and
    `mail.Message`. No JMAP type appears outside it (owner, t7;
    `domain-first-packaging#wrap-external-at-boundary`).
  - **`subscription`** owns which mailboxes are subscribed, each one's
    folder path, and which emails each has already taken in (owner, t7).
  - **`feed`** owns the Atom documents, entries, ISO-week placement and the
    archive chain. It is pure computation
    (`domain-first-packaging#identify-domains`,
    `compute-or-coordinate#logic-apart-from-collaborators`).
  - **Root package `foldercast`** is the coordinating layer. It holds the
    subscribe, refresh and prune coordinators, the schedule, and the page
    handler. Sibling domains never import each other; this layer passes
    data between them (`domain-first-packaging#no-sibling-domain-imports`).
  - **`internal/eventlog`** is the foundational store of events (D5). It is
    not a domain, so domains may depend on it
    (`domain-first-packaging#no-sibling-domain-imports`; Design for Replay,
    "Small systems too").
  - **`cmd/foldercast`** holds `main` and the wiring.
- **Exports** extend their package's name: `feed.Entry`, `feed.Archive`,
  `subscription.Checkpoint`, `mail.Message`
  (`domain-first-packaging#exports-extend-package-name`). Everything starts
  unexported (`intentionally-public#step-1`).

### D4. Who owns shared data

- **Decided:**
  - `subscription` owns the subscription set, folder paths and the
    known-email set. It alone checks them.
  - `feed` owns entries, weeks and the chain, and it decides what HTML is
    safe to publish (D9).
  - `mail` owns everything Fastmail-shaped, including the URL that opens an
    email in Fastmail's web app.
  - The `feed` projector (D5) is the only writer of the output directory.
  - Only the coordinators append to the event log.
- **By:** `boundary-communication#single-owner`,
  `boundary-communication#remove-back-doors`.

### D5. State is an event log, and the files are projections

- **Decided:** All state lives in an append-only event log in the state
  directory, in JSON Lines format:
  - each line holds every event from one write;
  - each line is synced to disk before anything reacts to it;
  - a cut-off last line is ignored when reading.

  Events are past-tense facts:

  | Event | What it records |
  |---|---|
  | `mailbox subscribed` | Folder path, initial entries, IDs of the emails already present |
  | `mailbox unsubscribed` | That refresh stopped for the mailbox |
  | `mailbox resubscribed` | That refresh resumed for the mailbox |
  | `entries added` | Mailbox, entries, the time they were added, skipped emails with reasons |
  | `week archived` | Mailbox, ISO week, entry IDs, archive file name, its prev-archive |

  Projectors keep the page's state and the output files. Each projector
  stores a checkpoint and catches up at startup.

  Rebuilding from an empty output directory gives byte-identical files.
  Every time a file contains comes from events, never from the clock at
  write time.

  The log format supports a tombstone event, which names events to remove
  and why. Readers skip removed events, and the tombstone itself stays.
  Nothing creates tombstones yet.
- **By:** `design-for-replay` rules 1–4 and "Small systems too"
  (tombstones built in from the start),
  `design-for-replay#act-only-after-stored`.

### D6. Events keep the entry content

- **Decided:** `mailbox subscribed` and `entries added` hold each entry's
  full content, so feeds rebuild even after you delete emails in Fastmail.
- **By:** `design-for-replay`, "Relying on another system". A mailbox does
  not keep inputs unchanged, so our own events keep what the feeds need.
  The owner accepted this call.

### D7. Folder layout

- **Folders:** Each subscribed mailbox gets
  `<output>/<parent name>/…/<mailbox name>/`. The folder mirrors the
  mailbox tree even when a parent mailbox isn't subscribed. A feed holds
  only its own mailbox's emails, never its children's (prompt).
- **Path is fixed at first save:** A rename in Fastmail doesn't move the
  folder, because feed readers subscribe to these URLs (call, accepted by
  owner).
- **Unsafe names:** In each name, `/`, `\` and control characters become
  `-`. A name that is `.` or `..` gets a `_` prefix.
- **Collisions:** If the resulting path matches another subscription's
  path, the save for that mailbox is refused with a message naming both
  mailboxes. Paths are compared case-insensitively, because macOS
  filesystems are. This fails loud instead of letting two feeds share
  files (`boundary-communication#single-owner`, Fail Early and Loud).
- **An email in two subscribed mailboxes** appears in both feeds.

### D8. Atom documents

- **Decided:** All documents of one mailbox share
  `atom:id` = `urn:foldercast:mailbox:<mailbox id>`. The title is the
  mailbox path, joined with ` / `. The feed-level author is `foldercast`.

  | Document | Links and markers |
  |---|---|
  | `feed.xml` | `rel="self" href="feed.xml"`, `rel="prev-archive"` to the newest archive, or to `initial-archive.xml` before any prune |
  | `initial-archive.xml` | `<fh:archive/>`, `rel="current" href="feed.xml"`, no prev-archive |
  | `archive-<ISO year>w<ISO week, 2 digits>.xml` | `<fh:archive/>`, `rel="current"`, `rel="prev-archive"` to the archive before it |

  Archive files carry no `next-archive`. Adding one would mean editing an
  older archive, and RFC 5005 says archives never change.

  Entries:
  - `atom:id` is `urn:foldercast:email:<email id>`.
  - Title is the subject, or `(no subject)` when it is empty.
  - Author is the sender.
  - `published` and `updated` are both the email's `receivedAt`.
  - Entries are ordered newest-added first, then newest received.
- **By:** owner (t7) for file names, RFC 5005 for the archive rules, and
  D5 for stable bytes.

### D9. Entry content

- **Decided:** Each entry carries the subject, the sender, the text
  preview as `summary`, a `rel="alternate"` link that opens the email in
  Fastmail's web app, and the sanitized full HTML body as
  `content type="html"`.
  - A text-only email gets `content type="text"`.
  - Sanitizing removes scripts, event handlers, iframes, forms and styles
    that load anything. Remote images stay, so newsletters read as sent.
- **By:** owner (t1) for the content. Keeping images follows from t1's
  "read the email in the reader". `feed` owns sanitizing and `mail` owns
  the Fastmail URL (D4).

### D10. First save

- **Decided:** On a mailbox's first save, foldercast fetches the mailbox
  and stores `mailbox subscribed`. That event holds:
  - entries for the emails that are unread then;
  - the IDs of every email present, read or unread, so a later refresh
    doesn't take in mail that was already there.

  The projector then writes the folder, `initial-archive.xml` (empty if
  nothing was unread) and an empty `feed.xml`.
- **By:** the prompt, plus owner (t2) for the known-ID set that "arrived
  since the last check" needs.

### D11. What refresh adds

- **Decided:** An email has arrived when it is in the mailbox now and its
  ID isn't yet in that subscription's known set. It doesn't matter whether
  it is read.
  - An email that leaves and comes back is not added again.
  - This works however long ago the last check was. That covers a mailbox
    you check again after a long time.
  - How `mail` finds the current IDs is its own business.
- **By:** owner (t2, t5).

### D12. Unchecking and checking again

- **Decided:**
  - Unchecking stores `mailbox unsubscribed`. Refresh skips the mailbox,
    and its files stay.
  - Checking it again stores `mailbox resubscribed`. No new initial
    archive is written. Emails that arrived in between are added at the
    next refresh (D11).
  - A subscribed mailbox that Fastmail no longer lists shows on the page
    under "No longer in Fastmail", with its checkbox, so you can uncheck
    it.
- **By:** owner (t5). The vanished-mailbox list follows, because otherwise
  you could never uncheck it.

### D13. Prune

- **Weeks:**
  - An entry belongs to the ISO week of the time foldercast added it.
  - `feed.xml` holds only entries from the current ISO week.
- **Each prune** moves every earlier entry into the archive for its own
  week. Archives are written oldest week first:
  - each new archive's prev-archive is the head of the chain before it;
  - `feed.xml`'s prev-archive then points to the newest archive.
- **Nothing to move:** Weeks with no entries get no file. A second prune
  in the same week changes nothing.
- **Never rewritten:** Writing an archive whose file already exists with
  different content is refused loudly. Archives never change.
- **Initial archive:** Entries in `initial-archive.xml` are never pruned.
- **By:** owner (t4, with (i) for the added time). Refusing to rewrite an
  archive follows RFC 5005 and Fail Early and Loud.

### D14. Zone for weeks

- **Decided:** ISO weeks, and the year in an archive's name, are worked
  out in UTC.
  - Every instant becomes UTC where it enters: Fastmail's `receivedAt`,
    and the clock.
  - The week decides which file an entry lands in, and feed-reading
    programs read that file. No one person's clock reads it.
  - The page shows times in UTC with the zone written out.
- **By:** owner left this to the guidance;
  `utc-computation#utc-unless-one-zone-matters`,
  `utc-computation#convert-to-utc-on-entry`,
  `utc-computation#compute-in-its-zone`,
  `utc-computation#local-time-only-for-people`.

### D15. Reading the clock

- **Decided:** Each run reads the clock once and passes that instant to
  every computation: subscribe, refresh, prune, and each schedule tick.
  `feed` and `subscription` never read the clock.
- **By:** `time-in-tests#clock-in-coordination-only`.

### D16. What starts work

- **Decided:**
  - The service refreshes every 15 minutes and prunes daily. Each first
    tick comes one interval after startup.
  - "Refresh now" and "Prune now" buttons run either at once.
  - One run happens at a time. A button pressed during a run waits for
    that run, then runs. One process is the only writer of the event log.
  - The schedule enters the coordinators as a ticker collaborator.
- **By:** owner (t3). Single writer follows Design for Replay, "Small
  systems too". The ticker as collaborator follows
  `time-in-tests#controlled-clock-as-collaborator`.

### D17. A run that stops halfway

- **Decided:**
  - Refresh handles each mailbox on its own. One mailbox's new entries
    and its known IDs are stored in one write, so a failure on one mailbox
    leaves the others refreshed and its own feed unchanged.
  - A save with several new checks subscribes each mailbox on its own in
    the same way.
  - Files are written to a temporary file and renamed into place, so a
    reader never sees half a file.
  - A crash between storing an event and writing the files heals at the
    next start, when the projector catches up from its checkpoint.
- **By:** `failure-identity#step-4` (you act on each mailbox), and
  `design-for-replay` rules 2 and 4.

### D18. Checking Fastmail's data on entry

- **Mailboxes:**
  - Acted-on fields are `id`, `name`, `parentId` and `sortOrder`.
  - `id` and `name` must be non-empty. `parentId` must name a listed
    mailbox or be null, and parents must form a tree.
  - A bad mailbox list fails the page load as a whole, because you can't
    act on part of a tree.
  - The page sorts by `sortOrder`, then by name.
- **Emails:**
  - Acted-on fields are `id`, `mailboxIds`, `receivedAt`, `subject`,
    `from`, `preview`, the body parts and the `$seen` keyword.
  - `id` must be non-empty. `receivedAt` must be a valid date.
  - The body must be present in HTML or text.
  - Fields we don't use are dropped.
- **Unusable emails:** foldercast skips them, adds the rest, and records
  each skipped email with every violation in its `entries added` or
  `mailbox subscribed` event. The page shows them. Skipped IDs join the
  known set, so they are not retried.
- **Report cap:** At most 20 skipped emails are listed per mailbox and
  run, with "N errors in M emails; first 20 shown".
- **By:** owner (t6, recorded here as `scrub-on-entry#step-4` requires);
  `scrub-on-entry#step-2`, `scrub-on-entry#step-3`, `scrub-on-entry#step-5`
  for the fields and rules.

### D19. Failure identity and messages

- **Decided:** `mail` reports one identity, `mail.AccessRefused`, when
  Fastmail rejects the token. The page answers it with "Fastmail refused
  the API token. Replace FOLDERCAST_FASTMAIL_TOKEN and restart."

  No other failure gets an identity:
  - other failures carry a message and are shown per mailbox on the page;
  - the schedule logs them and carries on;
  - outside identities, such as HTTP statuses and JMAP error types, stop
    at `mail`.

  Messages name the mailbox, the values involved and what was expected.
  Run failures are kept in memory as "last run" status. They change
  nothing, so they are not events.
- **By:** `failure-identity#step-1`, `failure-identity#step-3`,
  `failure-identity#step-5`.

### D20. Configuration

- **Decided:** Configuration comes from environment variables:

  | Variable | Default |
  |---|---|
  | `FOLDERCAST_FASTMAIL_TOKEN` | required |
  | `FOLDERCAST_JMAP_SESSION_URL` | `https://api.fastmail.com/jmap/session` |
  | `FOLDERCAST_OUTPUT_DIR` | required |
  | `FOLDERCAST_STATE_DIR` | required, and separate from output so the log is never published |
  | `FOLDERCAST_LISTEN` | `127.0.0.1:8080` |

  - A missing required variable stops startup with a message naming it.
  - On startup the service prints `listening on <addr>`.
  - Nothing reads a setting that changes "now".
- **By:** Fail Early and Loud; `time-in-tests#controlled-clock-as-collaborator`.

### D21. Flags

- **Decided:** No feature flags. This is a new service with no consumers,
  and every slice is opt-in by nature.
- **By:** `flag-your-changes#step-1`.

### D22. Test layers

- **Decided:**
  - **Unit tests** cover logic and coordinators.
  - **Black-box integration tests** drive a real browser with Playwright
    against the real service, with Fastmail stubbed. These are what the
    prompt calls "E2E". In the guidance's terms they are black-box
    integration tests, because Fastmail is stubbed.
  - **Consumer-side contract tests** check the `mail` package against JMAP
    fixtures.
  - There are no real end-to-end tests: none may hit Fastmail (owner).
  - The adopted layers are recorded in `.bjornstack/conventions.md`.
- **Budget:** One happy path and one unhappy path per feature boundary
  (subscribing, refreshing, pruning). Prune's unhappy path is the
  mechanical one (`testing__outside-in-loop#step-5`) and gets no
  integration test.
- **Placement:** Logic is tested at unit level.
- **By:** owner (prompt); `testing#layer-by-what-you-verify`,
  `testing#budget-each-layer`, `testing#push-tests-down`,
  `testing__black-box-integration#one-happy-one-unhappy`,
  `testing__contract#step-2`.

### D23. Standing in for Fastmail

- **Decided:**
  - Black-box tests talk to a fake JMAP server over HTTP, reached through
    `FOLDERCAST_JMAP_SESSION_URL`. The real `mail` code runs.
  - The fake serves responses built from fixtures shaped by RFC 8620 and
    RFC 8621 and Fastmail's session document.
  - A test can give its fake mailboxes and emails, add emails between
    steps, make a call fail, and refuse the token.
  - The `mail` contract tests read the same fixtures, so the fake and the
    contract tests share one source of truth.
  - The building agent chooses how to build the fake.
- **By:** owner (prompt: don't prescribe a tool; no Fastmail);
  `testing__black-box-integration#real-inside-stub-outside`,
  `testing__contract#step-2`.

### D24. Test isolation

- **Decided:** Each black-box test gets its own:
  - fake JMAP server;
  - state directory and output directory;
  - service process on a free port (`FOLDERCAST_LISTEN=127.0.0.1:0`; the
    test reads the `listening on` line).

  Tests run in parallel. Test files are organised by feature:
  subscribing, refreshing, pruning.
- **By:** `isolated-test-execution#step-1`,
  `isolated-test-execution#step-4`,
  `testing__black-box-integration#organize-by-feature`.

### D25. Time in tests

- **Week placement, prune selection and the arrival decision** are tested
  as computations, with the times passed in
  (`time-in-tests#how-tests-get-times`).
- **The black-box prune test:**
  - Before the service starts, it writes an event log with entries added
    in June 2020. The stored-event format is a durable contract anyway
    (`grow-dont-break#step-1`).
  - The service reads the real clock.
  - Those dates are far from every boundary
    (`time-in-tests#fixed-times-far-from-boundaries`).
- **The schedule** is tested at unit level with a ticker the test drives
  (`time-in-tests#controlled-clock-as-collaborator`).
- **Week tests** use a moment east of UTC and a moment west of it, each on
  a different date than in UTC (`utc-computation#test-east-and-west`).
- **The whole suite** runs twice, with `TZ=Etc/GMT-2` and
  `TZ=America/Bogota` (`utc-computation#run-tests-in-other-zones`).

### D26. Shape of unit tests

- **Builders:** live under one entry point, package `a`:
  `a.Entry(...)`, `a.Message(...)`, `a.Mailbox(...)`. Each has realistic
  defaults and declares its edge cases (`test-data-builders#step-1`,
  `test-data-builders#step-2`, `test-data-builders#step-6`).
- **Assertions:**
  - Feed documents are parsed and compared as whole structures, never as
    XML strings (`whole-object-assertion#step-1`).
  - Expected values are built with the same builders
    (`whole-object-assertion#step-3`).
- **Tables:** three or more cases of one operation go in a table with
  every field set (`parameterized-test-structure#step-1`,
  `parameterized-test-structure#step-2`).
- **Coordinators:** get N+1 tests with every collaborator doubled
  (`testing__unit#step-3`).
- **Package boundary:** tests sit outside their package
  (`public-api-surface-testing#step-1`).
- **Compliance suite:** there is none. No interface of ours has two
  implementations or a stateful double. The JMAP fake doubles Fastmail,
  and D23's shared fixtures cover its fidelity
  (`compliance-test-suites#step-1`).

### D27. Slices

- **Slice 0:** yes. foldercast is a new service, a deploy path never run
  before (`thin-vertical-slice#needs-slice-zero`). The event log and the
  schedule run inside that same process. They arrive with their first
  business use, not in slice 0 (`thin-vertical-slice#slice-zero-wires-only`).
- **The rest of the cut:**
  - The feature has parts you can use apart: subscribing, refreshing,
    pruning, the schedule, the HTML body, unchecking, and the designed
    failure handling. Each part is a vertical slice
    (`thin-vertical-slice#one-slice-not-split`, case 1).
  - Subscribing is too large to review in one piece, so it is cut along
    what you do: see the tree, save the selection, then get feeds (case 2).
  - Slice 1 is the first thing you do: see your mailbox tree
    (`thin-vertical-slice#slice-one-useful-sooner`).
- **By:** guidance as cited.

---

## Stories

All slices are vertical except slice 0. Each story follows the
outside-in loop: write its black-box test first, then coordinator tests,
then computation tests (`testing__outside-in-loop`).

### Slice 0 — foldercast starts and a browser test sees it (slice 0)

**Acceptance:**
- `go build ./cmd/foldercast` builds the binary.
- Running it with D20's variables prints `listening on <addr>` and serves
  `GET /`, a page titled "foldercast".
- A missing required variable exits non-zero with a message naming the
  variable.
- A Playwright test starts the binary per test, with its own temporary
  state and output directories and a free port, opens the page, and sees
  the title.
- `.bjornstack/conventions.md` records the adopted test layers (D22).
- No JMAP, events or feeds yet.

### Slice 1 — See my mailboxes as a nested, checkable tree (vertical)

**Acceptance:**
- `GET /` shows every Fastmail mailbox as an `<li>` with an unchecked
  checkbox and the mailbox name.
  - Children are in an `<ol>` inside their parent's `<li>`.
  - Siblings are ordered by `sortOrder`, then by name.
- `mail` validates the mailbox list as D18 says. An invalid list shows one
  message naming each invalid mailbox and field.
- The fake JMAP server (D23) and the `mail` contract tests arrive here,
  for the session and mailbox calls.
- **Black-box happy path:** a fake with `Inbox`,
  `Newsletters/Tech` and `Newsletters/Design` shows that tree.
- **Unit tests:** tree building, D18 mailbox checks (a table), and `mail`
  translation against fixtures.

### Slice 2 — My checkbox choices are remembered (vertical; cut from subscribing because it is too large to review)

**Acceptance:**
- The page has a Save button.
- After saving, reloading the page, or restarting the service, the saved
  checkboxes are still checked.
- The `eventlog` package arrives: JSON Lines, synced per write, cut-off
  last line ignored, tombstones honoured (D5).
- Saving stores `mailbox subscribed`, with the folder path, but with no
  entries and no known IDs yet. Slice 3 fills those in.
- **Black-box happy path:** check `Newsletters/Tech`, save, restart, and
  it is still checked.
- **Unit tests:** `eventlog` (append, read back, cut-off line, tombstone),
  the page-state projector, the subscribe coordinator (N+1), and folder
  path rules and collisions (D7, a table).

### Slice 3 — Checking a mailbox gives me its feed folder (vertical)

**Acceptance:**
- On a mailbox's first save, foldercast does the D10 work, and the
  projector writes `<output>/Newsletters/Tech/`, containing
  `initial-archive.xml` and `feed.xml` as D8 describes.
  - Entries carry the subject, sender, preview and the Fastmail link (D9).
  - There is no HTML body yet.
- Several new checks in one save are subscribed independently (D17).
- Deleting the output directory and restarting gives byte-identical files
  (projector unit test).
- **Black-box happy path:**
  - The fake mailbox has 2 unread emails and 1 read email.
  - After saving, `initial-archive.xml` has the 2 unread entries, and
    `feed.xml` has no entries and a prev-archive pointing to
    `initial-archive.xml`.
- **Unit tests:** `feed` documents (whole-structure comparison), initial
  selection of unread emails plus known IDs, and the feed projector.

### Slice 4 — Refresh now adds new mail to feed.xml (vertical)

**Acceptance:**
- The "Refresh now" button runs refresh over every subscribed mailbox.
- Each mailbox gains entries for the emails that arrived (D11), stored as
  `entries added` with the run's single clock reading.
- `feed.xml` is rewritten with them, newest first.
- The page shows each mailbox's last refresh time in UTC and how many
  entries were added.
- Runs are serialised (D16).
- **Black-box happy path:**
  - After subscribing, the test adds 1 read email and 1 unread email to
    the fake and clicks Refresh now.
  - `feed.xml` has both entries, and `initial-archive.xml` is unchanged.
  - A second refresh adds nothing.
- **Unit tests:** the arrival decision (table: new, already known, left
  and came back), and the refresh coordinator (N+1).

### Slice 5 — Prune now archives past weeks (vertical)

**Acceptance:**
- "Prune now" does D13 per subscribed mailbox and stores
  `week archived` events.
- The archive files and `feed.xml`'s prev-archive match D8 and D13.
- **Black-box happy path:**
  - The test writes a state log before start, with a subscribed mailbox
    whose entries were added on 2020-06-10 and 2020-06-17.
  - Clicking Prune now gives `archive-2020w24.xml` (prev-archive
    `initial-archive.xml`), then `archive-2020w25.xml` (prev-archive
    `archive-2020w24.xml`).
  - `feed.xml` has no entries and a prev-archive of `archive-2020w25.xml`.
  - A second prune changes nothing.
- **Unit tests** (tables, east and west zones):
  - Week of an added time:
    - `2026-12-28T00:30:00+02:00` is in `2026w52`;
    - `2026-12-27T21:00:00-05:00` is in `2026w53`;
    - `2027-01-02T12:00:00Z` is in `2026w53`;
    - `2024-12-30T12:00:00Z` is in `2025w01`.
  - Prune selection given "now": only earlier weeks move, and the current
    week stays.
  - Chain order across 3 weeks, with an empty week skipped.
  - Refusal when an existing archive file differs.
  - Prune coordinator (N+1).

### Slice 6 — Refresh and prune run by themselves (vertical)

**Acceptance:**
- Refresh runs every 15 minutes and prune runs every 24 hours. Each first
  tick comes one interval after startup.
- A tick during a button run waits for it.
- A failed tick is logged, and the schedule carries on.
- **Unit tests only** (D25): the test drives the ticker, and the
  coordinators are doubled. Ticks call refresh and prune in order and
  never overlap, and a failing run doesn't stop later ticks.

### Slice 7 — Entries carry the full email body (vertical)

**Acceptance:**
- Each entry adds `content type="html"` with the sanitized body as D9
  describes, or `type="text"` for text-only mail. This applies to new
  entries.
- Entries stored before this slice keep their old shape: events are
  never edited (`design-for-replay#events-unedited-tombstone-removal`).
  The new field is additive, and old events read without it
  (`grow-dont-break#step-2`).
- **Black-box:** the slice-4 happy path is extended so an HTML email's
  entry content keeps `<p>` and `<img>` and has no `<script>`.
- **Unit tests:** sanitizer table (script, onclick, iframe, form, remote
  image kept, text-only).

### Slice 8 — Unchecking stops a feed and checking again resumes it (vertical)

**Acceptance:**
- Unchecking and saving stores `mailbox unsubscribed`. Refresh skips that
  mailbox, and its files stay.
- Checking it again stores `mailbox resubscribed`. There is no new
  `initial-archive.xml`, and mail that arrived in between is added at the
  next refresh.
- Subscribed mailboxes that Fastmail no longer lists appear under
  "No longer in Fastmail" with a checkbox (D12).
- **Black-box happy path:**
  - Uncheck, add an email to the fake, then refresh: the feed is
    unchanged.
  - Check the mailbox again, then refresh: the email is added.
- **Unit tests:** projector states, and the subscribe coordinator's
  resubscribe path.

### Slice 9 — Unusable emails are skipped and shown (vertical)

**Acceptance:**
- In both the first save and refresh, emails that fail D18 are skipped,
  and the rest are added.
- Each skipped email is recorded with every violation, and its ID joins
  the known set.
- The page lists the skipped emails per mailbox: email ID and each
  violated field. The list is capped at 20, with the counts line.
- **Black-box unhappy path for refreshing:** one of 3 new emails has no
  `receivedAt`. The 2 good ones are in `feed.xml`, and the page names the
  skipped email ID and `receivedAt`.
- **Unit tests:**
  - D18 message checks, as a table over the builders' edge cases.
  - The cap and counts at 0, 1, 20 and 21 errors.

### Slice 10 — Fastmail failures are shown, and feeds stay intact (vertical)

**Acceptance:**
- A rejected token shows the D19 message on the page, both on page load
  and on runs.
- A failure fetching one mailbox during refresh or save leaves that
  mailbox's events and files untouched, still handles the other mailboxes,
  and shows a message naming the mailbox and the failure (D17, D19).
- No JMAP or HTTP error type is visible outside `mail`.
- **Black-box unhappy path for subscribing:** the fake refuses the token,
  and the page shows the token message.
- **Black-box unhappy path for refreshing** (data loss ranks first):
  - The fake fails calls for `Newsletters/Tech` only.
  - After refresh, `Tech/feed.xml` is byte-identical to before.
  - `Design/feed.xml` gained its new entry.
  - The page names `Newsletters/Tech`.
- **Unit tests:** `mail` maps 401 and 403 to `AccessRefused` and other
  failures to messages that carry the facts
  (`failure-identity#step-6`), and the coordinator's error paths.
