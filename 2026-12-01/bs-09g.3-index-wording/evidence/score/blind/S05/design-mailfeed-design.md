# mailfeed: Fastmail folders as Atom feeds. Design and stories

## What it is for

The owner reads newsletter-style Fastmail folders in a feed reader. A
local Go service lists the Fastmail mailboxes on one page. The owner ticks
the folders to follow. For each ticked folder the service publishes an
Atom feed with an RFC 5005 archive chain into an output directory, and a
separate static web server serves that directory. Only the owner uses the
page, on their own machine or LAN.

**Out of scope:** attachments (t3); login or multiple users (t1); serving the
feed files (t2); mail providers other than Fastmail (t10); deleting files
when a folder is unticked (t6); changing anything in Fastmail, such as
marking mail read; updating entries when a mail changes after it was
captured; changing the base URL once feeds are published; a `rebuild`
command (the design allows one, see D9, but no story builds it).

Owner answers are cited as t1 to t11, in the order they were given:

| | Answer |
|---|---|
| t1 | For reading newsletter folders in a feed reader. Only the owner uses the page, locally or on the LAN, so it has no login. |
| t2 | A separate static web server serves the output dir. The base URL is config, and Atom links are absolute URLs built from it. |
| t3 | Each entry carries the full HTML body, sanitised, plus a link that opens the mail in Fastmail. Attachments are out of scope. |
| t4 | Refresh adds only unread mail. A mail is new if it is in the folder and not already in that folder's feed chain, including mail moved into the folder. |
| t5 | Refresh and prune run as CLI subcommands, which the owner schedules with launchd, and from buttons on the page. |
| t6 | Unticking leaves the files and stops refreshing. Ticking again resumes; it is not a new first save. |
| t7 | Age is measured from the mail's received time. Each archive is named for the ISO week its entries belong to, and archives never change once written. Prune moves only whole weeks that ended at least 7 days ago. |
| t8 | The Fastmail API token comes from an environment variable. |
| t9 | The event log keeps each entry's full content. |
| t10 | Package names are `subscription`, `feed` and `fastmail`. |
| t11 | Contract tests run against the JMAP spec, plus an on-demand run against the real account, kept out of CI, that refreshes the captures. |
| — | Zone, country, locale and currency are left to the strategies or to a later decision. |
| Q1 | Late mail goes into the first week after the newest archive. It is not kept in `feed.xml` forever. |
| Q2 | A bad message rejects that folder's whole fetch and nothing from it is saved. Which message failed is logged. |
| Q3 | The names `mailfeed` (binary, module, coordinator) and `internal/build` (test builders) stand. |

---

## Design choices

These come in dependency order. Each choice gives what was decided and
who decided it.

### D1. How the code is split, and the names

**Decision.** One Go module, `mailfeed`:

| Package | Owns |
|---|---|
| `fastmail` | Talking JMAP to Fastmail. It reads the session, the mailbox list, unread mail ids in a mailbox, and message content. It translates the wire format into its own types, `fastmail.Mailbox` and `fastmail.Message`. No JMAP library type appears outside it. |
| `subscription` | Which mailboxes the owner follows, and the folder path each one is published under. It decides what a save changes and which paths are valid. |
| `feed` | Published feeds. It owns entries, the Atom documents, the archive chain and pruning. It holds what was published and where. |
| `mailfeed` (module root) | The coordinator. `Save`, `Refresh` and `Prune` call `fastmail`, `subscription` and `feed`, and translate `fastmail.Message` into `feed.Entry`. |
| `cmd/mailfeed` | Entry points only: the `serve`, `refresh` and `prune` subcommands, and the page's HTTP handlers. It reads the clock and the config and calls the coordinator. |
| `internal/build` | Test data builders (D16). |

**Decided by.**
- The three domain names are the owner's (t10).
- The split into domains follows domain-first-packaging#identify-domains and #name-for-domain.
- `fastmail` translating JMAP into its own types follows domain-first-packaging#wrap-external-at-boundary.
- `subscription` and `feed` never import each other; the root coordinator mediates. This follows domain-first-packaging#no-sibling-domain-imports.
- `fastmail.Message` lives in `fastmail` because that package validates it (domain-first-packaging#type-where-invariants-enforced). `feed.Entry` lives in `feed` because feed rules such as week assignment apply to it.
- The names `mailfeed` (module, root coordinator, binary) and `internal/build`: the owner (Q3). Handlers stay in `cmd/mailfeed` because they are entry points, not a domain, which avoids a technical-role package such as `web`.

### D2. What each package exports

**Decision.**
- `subscription` exports:
  - `Changes(current, shown, ticked)`, a pure function returning events.
  - The subscription log type, with `Current()` and `Append(events)`.
  - `PathProblem(mailbox, tree)`, which says why a mailbox cannot be followed.
- `feed` exports:
  - `Entry`.
  - The feed log type, with `Started(mailboxID)`, `Known(mailboxID)`, `Start`, `Add`, `Prune(now)` and `Publish()` (the projector).
- The pure chain logic (week assignment, which weeks can be archived, archive naming) lives in `feed/internal/chain`. Atom rendering lives in `feed/internal/atom`. Each is tested directly.
- Everything else is unexported.

**Decided by.**
- Exports exist only where a caller needs them, and form a coherent surface: intentionally-public#step-1, #step-2 and #step-5.
- The algorithmic code sits in internal sub-packages so tests reach it without test-only exports: public-api-surface-testing#step-2.

### D3. Who owns shared data, and how it is stored

**Decision.** Each domain owns its own append-only event log in the state
directory, and only that package reads or writes it:

- `subscription.jsonl`, owned by `subscription`. Events:
  - `mailbox_subscribed {mailboxId, name, path[], at}`
  - `mailbox_unsubscribed {mailboxId, at}`
- `feed.jsonl`, owned by `feed`. Events:
  - `feed_started {mailboxId, path[], title, feedId, entries[], at}`
  - `entries_added {mailboxId, entries[], at}`
  - `week_archived {mailboxId, week, file, prevArchive, entryIds[], at}`

The output dir (the Atom files) is current state. Only `feed`'s projector
writes it. The coordinator never touches either log or the output dir
directly.

The folder path is handed over once:
- `subscription` decides the path when a mailbox is followed.
- `feed` records the path in `feed_started`. From then on, `feed`'s own record decides where that folder's files live.

**Decided by.**
- One owner per piece of shared data: boundary-communication#find-shared-data, #single-owner and #remove-back-doors.
- Events are stored, and current state is kept only by projectors: the Design for Replay tenet (rules 1 to 4, and "Small systems too").

### D4. What an event keeps

**Decision.** Each entry in an event keeps:
- `emailId`
- `subject`
- `fromName` and `fromEmail`
- `receivedAt` (UTC)
- `html`, the body as received, or `text` when the mail has no HTML part
- `webUrl`

The body is stored **unsanitised**. Sanitising happens in the projector,
so a fixed sanitiser can be re-run over stored events.

**Decided by.**
- Keeping full content: the owner (t9).
- Raw body with sanitising in the projector: the Design for Replay tenet, WHY ("a step with a bug can be found or corrected by running it again").

### D5. Which fields are checked on entry

**Decision.** `fastmail` checks every field the service acts on, and drops
the rest.

- **Mailbox.** `id` is non-empty. `name` is non-empty. `parentId` is null or names another mailbox in the same response. There are no parent cycles. `sortOrder` is an integer.
- **Message.**
  - `id` is non-empty.
  - `receivedAt` parses as an RFC 3339 UTC date.
  - `subject` may be empty.
  - `from` may be empty; the first address is used.
  - The message has an HTML body part, or a text body part.
- **Reporting.** A rejected response names every bad record and field. It shows at most 20 records and says how many were found in how many records.
- **Operational failures** stop at once and are reported alone, not as violations. Examples are HTTP errors and JMAP method errors.

**Path rule.** `subscription` owns which folder paths are valid. Each
mailbox name becomes one path segment. A segment must:
- not be empty, `.` or `..`;
- not contain `/` or NUL;
- be at most 255 bytes.

Two followed paths may not be equal ignoring case, because macOS file
systems are case-insensitive by default. A mailbox whose path breaks a rule
is shown with its checkbox disabled and the reason next to it.

**Decided by.**
- scrub-on-entry#step-2 through #step-6.
- The path rule's home: domain-first-packaging#type-where-invariants-enforced.

### D6. What one fetch saves when some of its records are bad

**Decision.** One folder's fetch, initial or refresh, is one input. If any
message in it fails D5, nothing from that fetch is saved, and the failure
names the folder and the bad records. Other folders are not affected (see
D11).

The rejection is also logged to stderr, by both `serve` and the CLI. One
log line per bad message (up to the D5 cap of 20) gives:
- the folder path;
- the mailbox id;
- the JMAP email id, or `<missing id>`;
- every field that failed and the rule it broke.

The cap line says how many errors were found in how many messages. Message
bodies are never logged.

**Decided by.**
- Rejecting the whole fetch and logging the failed message: the owner (Q2), answering the question scrub-on-entry#step-4 says to ask.
- The log line's contents: scrub-on-entry#step-4 and failure-identity#step-5.
- Never logging bodies is my design call, to keep mail contents out of logs; the owner may correct it.

### D7. Mailbox tree and the page

**Decision.**
- The mailbox list is read live from Fastmail on every page load; it is not stored.
- Mailboxes are shown as nested `<ol>` elements. A child's `<ol>` sits inside its parent's `<li>`. Siblings are sorted by JMAP `sortOrder`, then by name.
- Each `<li>` has a checkbox: `name="mailbox"`, `value=<mailbox id>`, and a label with the mailbox name. The checkbox is ticked when the mailbox is followed.
- One **Save** button posts the form. The form also carries the ids of every mailbox shown. `subscription.Changes` changes only those shown mailboxes, so a mailbox that did not render is never unfollowed by accident.
- A followed mailbox that Fastmail no longer lists appears under the heading "No longer in Fastmail", still ticked. Unticking it and saving unfollows it.
- Each followed folder shows its feed URL.
- The page has no login (t1). It listens on `MAILFEED_LISTEN`, default `127.0.0.1:8080`.

**Decided by.**
- The `<ol>`, checkboxes and save come from the owner's brief.
- No login: the owner (t1).
- Changing only the shown mailboxes: boundary-communication#single-owner (`subscription` decides what a save means).
- The default listen address is my design call; the owner may correct it.

### D8. First save, unticking and ticking again

**Decision.**
- Saving stores `mailbox_subscribed` and `mailbox_unsubscribed` events first.
- Then a reaction runs for every followed mailbox whose feed has not started:
  1. Fetch all unread mail.
  2. Store `feed_started` with those entries.
  3. Publish.
- Unticking stores `mailbox_unsubscribed`. The files stay, and refresh skips the folder (t6).
- Ticking again stores a new `mailbox_subscribed`. The feed has already started, so the reaction does nothing and refresh resumes.
- If the mailbox was renamed in Fastmail in the meantime, the feed keeps its original path. Feed URLs the reader follows stay stable.

**Decided by.**
- Unticking and ticking again: the owner (t6).
- The reaction skips work it has already recorded: the Design for Replay tenet, rule 5.
- Stable paths after a rename: grow-dont-break#step-5. The feed reader is an outside consumer of the URLs.

### D9. What happens when a run stops halfway

**Decision.**
- Each write to a log is one line holding every event of that write. The line is fsynced before anything acts on it. A cut-off last line is ignored on reading.
- The projector records in `state/feed.checkpoint` the last line it applied. It writes each file to a temp file and renames it into place. Then it moves the checkpoint.
- Rendering is deterministic, because every `updated` value comes from an event's `at`. Applying a line again therefore writes the same bytes, and that includes "immutable" archives.
- On start, and before every operation, the projector applies any lines after its checkpoint.
- What a stop at each point leaves behind:

| Stops… | Result |
|---|---|
| after `mailbox_subscribed` but before `feed_started` | The next save or refresh runs the first-fetch reaction. |
| during a refresh fetch | Nothing was stored for that folder, so the next refresh fetches it again. |
| after a log line but before its files are written | The projector catches up on the next run. |

- Deleting the checkpoint and the output dir rebuilds every file from `feed.jsonl` (t9). No story adds a command for this.

**Decided by.** The Design for Replay tenet: rules 1 to 5, "Small systems too" and the JSON Lines store.

### D10. Two processes at once

**Decision.**
- Any operation that writes takes an exclusive lock on `state/lock` for its whole run:
  - save
  - refresh
  - prune
  - the first-fetch reaction

  Its read-decide-append-publish sequence then sees the latest logs. A second writer waits up to 5 minutes, then fails with a message naming the lock file.
- Reads, such as rendering the page, take no lock. Lines are appended whole, and a cut-off last line is ignored.

**Decided by.**
- Each log has one owner, and that must hold across processes: boundary-communication#single-owner. The CLI runs from launchd (t5) beside the server.
- The 5-minute wait is my design call; the owner may correct it.

### D11. What "new since last check" means

**Decision.** For each followed folder whose feed has started:
1. Run `Email/query` with filter `{inMailbox, notKeyword: "$seen"}`, sorted by `receivedAt` descending, paging until done.
2. Remove the ids already in that folder's chain (`feed.Known`). This covers `feed.xml`, every archive and `initial-archive.xml`.
3. Run `Email/get` on the rest.
4. Store one `entries_added` line per folder.

Folders succeed or fail independently. The refresh reports one result per
folder, and the CLI exits 1 if any folder failed. Mail moved into a folder
counts as new.

**Decided by.**
- What counts as new: the owner (t4).
- One failure per folder, because the caller acts on each folder: failure-identity#step-4.

### D12. Failures with an identity

**Decision.**
- One failure gets an identity: `fastmail.ErrUnauthorized`, returned when the session request gets a 401 or 403. The page and the CLI both answer it with "Fastmail rejected the token in FASTMAIL_TOKEN". They handle it differently from other failures because it asks the user to fix their input.
- Every other failure has no identity. Each layer adds what it was doing, such as `refresh "Newsletters/Tech": get 3 messages: …`.
- Every message names the values involved.
- JMAP and HTTP errors are translated inside `fastmail` and never passed up raw.

**Decided by.** failure-identity#step-1, #step-3 and #step-5.

### D13. Which clock and which zone

**Decision.**
- **Entry time.** An entry's time is JMAP `receivedAt`: when Fastmail received the mail, not the sender's `Date` header. It is converted to UTC on parsing. No offset is kept, because the feed reader shows times in the reader's own zone.
- **Current time.** It is read once per run in `cmd/mailfeed`, converted to UTC, and passed as `now` to the coordinator. The coordinator passes it to `feed.Prune` and stamps it on events as `at`.
- **Weeks.** ISO weeks and ISO week-years are computed in **UTC**. The archive names are read by programs and by readers in any zone, so no one zone's clock is the point.

**Decided by.**
- Measuring age from received time: the owner (t7).
- UTC: utc-computation#utc-unless-one-zone-matters. The owner left the zone to the rules.
- Conversion on entry, and keeping `receivedAt` rather than the `Date` header: utc-computation#convert-to-utc-on-entry.
- Dropping the offset: utc-computation#keep-offset-people-read.
- Converting inside the week computation: utc-computation#compute-in-its-zone.
- One clock read per run: time-in-tests#clock-in-coordination-only.

### D14. The archive chain and prune

**Decision.** The files in each folder `<out>/<path…>/` are:

- **`initial-archive.xml`**
  - Written at first save.
  - Holds all unread mail at that time, possibly none.
  - Has no `prev-archive` link.
  - Never changes.
- **`feed.xml`**
  - The subscription document.
  - Holds entries not yet archived.
  - Its `prev-archive` link points to the newest archive.
- **`archive-<ISO year>w<ISO week>.xml`**
  - The week is zero-padded to two digits, as in `archive-2027w01.xml`.
  - Holds one week's entries.
  - Never changes once written.

**Which week an entry belongs to.**
- It is the ISO week of the entry's `receivedAt`.
- If that week is at or before the folder's newest archived week, the entry belongs to the week after that archived week instead (owner, Q1). Late arrivals, such as old mail moved into the folder, then never need a written archive to change.
- Archive weeks always increase, so the chain is chronological.

**Which weeks can be archived.** Week W can be archived at `now` when the
start of week W+1 (Monday 00:00 UTC) plus 7 days is at or before `now`.
Every entry in W is then more than a week old.

**What prune does for each folder.**
1. Take every week that can be archived and has entries, oldest first.
2. For each such week, store `week_archived` with:
   - `prevArchive` = `feed.xml`'s current `prev-archive`;
   - `feed.xml`'s `prev-archive` then moves to the new file.
3. One prune run stores one line for all folders.
4. The projector writes the archives, then `feed.xml`.

The result is that `feed.xml` holds the current week and any week that
ended less than 7 days ago.

**Atom (RFC 4287 / RFC 5005)**
- **Shared by every document in a folder's chain:**
  - The same `<id>`, which is the `feedId` recorded at `feed_started`. It has the form `tag:<base URL host>,2026-12-01:<accountId>/mailbox/<mailboxId>`.
  - `<title>`, the mailbox name at first save.
  - Feed-level `<author><name>`, the mailbox name.
  - `<updated>`, the `at` of the last event that changed that document.
  - `link rel="self"` with the document's absolute URL.
- **`feed.xml`** also has `link rel="prev-archive"`.
- **Archives** also have:
  - `<fh:archive/>`;
  - `link rel="current"` pointing to `feed.xml`;
  - `link rel="prev-archive"`, except on `initial-archive.xml`.
  - No `next-archive` link, because writing one would change an archive after it is written.
- **URLs** are `MAILFEED_BASE_URL` plus the path segments, each percent-encoded.
- **Entries:**
  - `<id>` is `<feedId>:<emailId>`.
  - `<title>` is the subject, or "(no subject)".
  - `<author>` comes from the first From address, and is omitted when there is none.
  - `<published>` and `<updated>` are both `receivedAt` in UTC (`Z`).
  - `link rel="alternate"` points to Fastmail's web view.
  - From slice 3, `<content type="html">` holds the sanitised body.
- Entries are sorted newest `receivedAt` first, then by email id.

**Decided by.**
- File names, the `prev-archive` rules, archives that never change, which weeks prune moves, and the use of received time: the owner (brief, t7).
- Absolute URLs from the base URL: the owner (t2).
- The same `<id>` across the chain, `fh:archive` and `current`: RFC 5005 (facts).
- Leaving out `next-archive` follows from archives that never change (t7 with RFC 5005).
- Recording `feedId` and the path at start, so links stay stable: grow-dont-break#step-5.
- The late-arrival rule: the owner (Q1).
- Zero-padding the week and "(no subject)" are my design calls; the owner may correct them.

### D15. Sanitising and the Fastmail link

**Decision.**
- **Sanitising.**
  - The projector sanitises the stored HTML with an allow-list.
  - It removes `script`, `style`, `iframe`, `object`, `embed` and `form` elements, every `on*` attribute, and `javascript:` and `data:` URLs except `data:image/*`.
  - It keeps text formatting, links, tables and `img` with `http(s)` sources.
  - A text-only body is escaped and wrapped in `<pre>`.
  - Which library does this is the building agent's choice; any library types stay inside `feed`.
- **Fastmail link.** JMAP does not define the web link to a message. The capture run (story 0) finds the working URL pattern on the real account once and records it as a constant in `fastmail`. `fastmail.Message.WebURL` carries the result.

**Decided by.**
- Sanitised body plus link: the owner (t3).
- The allow-list contents are my design call; the owner may correct them.
- Keeping library types inside the package: domain-first-packaging#wrap-external-at-boundary.

### D16. Configuration

**Decision.** All configuration comes from environment variables, so
launchd plists and the server read the same settings:

| Variable | Meaning |
|---|---|
| `FASTMAIL_TOKEN` | Fastmail API token |
| `MAILFEED_SESSION_URL` | JMAP session URL, default `https://api.fastmail.com/jmap/session` |
| `MAILFEED_BASE_URL` | Base URL for Atom links; required |
| `MAILFEED_OUTPUT_DIR` | Where the feed files go; required |
| `MAILFEED_STATE_DIR` | Where the logs, checkpoint and lock live; required, and must not be inside the output dir |
| `MAILFEED_LISTEN` | Address the page listens on |

If a required variable is missing, the program exits at start and names the
variable.

**Decided by.**
- The token in an env var: the owner (t8).
- Extending env vars to every setting is my design call; the owner may correct it.
- Keeping state out of the published dir: boundary-communication#remove-back-doors. Only `feed` publishes, and the logs are not for the reader.

### D17. Testing

**Decision.**

- **Layers.** These go in `.bjornstack/conventions.md`, written in slice 0.
  - Unit tests.
  - Black-box integration tests:
    - Playwright for the page.
    - Go tests that run the built `mailfeed` binary for the CLI.
    - A JMAP stand-in in place of Fastmail.
    - The output files are read from the output dir, because those files are the product the feed reader uses.
  - Consumer contract tests for `fastmail`.
  - No end-to-end layer against real Fastmail in CI.

  The brief calls the Playwright tests "E2E". Because they stub Fastmail, they are black-box integration tests by this guidance.
  *Decided by:* testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, and the owner's brief (no real Fastmail).
- **First test of each story.**
  - The story's happy-path black-box test, written first.
  - Then coordinator tests, then computation tests.
  - *Decided by:* testing#start-from-walking-skeleton and testing__outside-in-loop#step-1 through #step-5.
- **JMAP stand-in.**
  - How it is built is the building agent's choice (owner's brief).
  - It must let each test give its own account its own mailboxes and messages.
  - It must let a test change them between steps.
  - It must be able to fail a named JMAP method on demand.
  - Its responses are shaped from the captures.
  - It must pass the same contract suite as the real account.
  - *Decided by:* owner (t11), testing__contract#step-2, compliance-test-suites#step-1 (a stateful double) and #step-5.
- **Contract tests.**
  - `fastmail/contract_test.go` covers only the calls and fields this service uses:
    - session;
    - `Mailbox/get`;
    - `Email/query` with `inMailbox` and `notKeyword`, with paging;
    - `Email/get` with the D5 properties and `fetchHTMLBodyValues`.
  - They are checked against RFC 8620 and RFC 8621.
  - In CI they run against the stand-in.
  - With build tag `live` and `FASTMAIL_TOKEN` set, they run against the owner's account and rewrite the captures in `fastmail/testdata/jmap/`. Before writing, they replace account ids, addresses, names and message bodies with fixed fake values, and the owner reviews the diff before committing. This run is never part of CI.
  - *Decided by:* owner (t11), testing__contract#step-2. Faking the captures is my design call to keep the owner's mail out of the repo; the owner may correct it.
- **Isolation.**
  - Each black-box test starts its own `mailfeed` process.
  - Each has its own temp state and output dirs.
  - Each has its own stand-in account.
  - Tests run in parallel.
  - *Decided by:* testing__black-box-integration#scope-data-per-test, isolated-test-execution#step-1.
- **Budget.**
  - One happy path and one unhappy path per boundary.
  - The unhappy path is chosen by blast radius. Losing or duplicating entries when Fastmail fails partway outranks the rest.
  - *Decided by:* testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy.
- **Unit tests.**
  - Computations get real values and no doubles:
    - `subscription.Changes` and the path rule;
    - `chain` week assignment, archivable weeks and naming;
    - Atom rendering;
    - sanitising;
    - D5 validation.
  - Coordinators get doubles for every direct collaborator and N+1 tests.
  - *Decided by:* testing__unit#step-2 and #step-3.
- **Table tests and whole-object asserts.**
  - Cases for ISO week and year, and for archivable weeks, are table-driven.
  - Rendered documents are parsed and compared as whole structures built with the same builders, not as strings.
  - *Decided by:* parameterized-test-structure#step-1, whole-object-assertion#step-1 and #step-3.
- **Builders.**
  - `internal/build` has builders for `fastmail.Message`, `fastmail.Mailbox` and `feed.Entry`, with realistic defaults.
  - Declared edge cases:
    - empty subject;
    - no From;
    - text-only body;
    - HTML with `<script>`/`onload`;
    - `receivedAt` at an ISO year boundary;
    - `receivedAt` given at `+02:00` and at `-05:00`.
  - *Decided by:* test-data-builders#step-1, #step-2 and #step-6.
- **Time.**
  - Prune and week decisions are tested with `now` passed in.
  - Black-box prune tests use fixed dates far from any boundary: mail from January 2019 must be archived, and mail dated 2099 must stay. They read the real clock.
  - Week tests include moments east and west of UTC that fall on different dates. One is Monday 00:30 at +02:00, which is still Sunday in UTC. Another is Sunday 21:00 at −05:00, which is already Monday in UTC.
  - The Go suite and the black-box suite run twice, with `TZ=Etc/GMT-2` and with `TZ=Etc/GMT+5`.
  - *Decided by:* time-in-tests#how-tests-get-times (1.1 and 1.2), #fixed-times-far-from-boundaries, utc-computation#test-east-and-west and #run-tests-in-other-zones.
- **Pattern note.** The JSONL log mechanics are written twice, once in `subscription` and once in `feed`, and not shared. There are two cases, not three. The pattern is registered as "append-only event log" in `.bjornstack/patterns.md`.
  *Decided by:* earned-abstraction#step-2.

### D18. How the work is cut

**Decision.**
- **Slice 0.** `mailfeed` is a new project with a new deploy path, so slice 0 wires it end to end and does no business work.
  *Decided by:* thin-vertical-slice#needs-slice-zero and #slice-zero-wires-only.
- **Business slices.** They are cut by part and by what the user does, and every slice is vertical:

  | Slice | What it adds | Why it is cut there |
  |---|---|---|
  | 1 | Choose folders and save | The first thing the owner does |
  | 2 | First save publishes feeds | Entries carry title, author, date and the Fastmail link |
  | 3 | Entry bodies, sanitised | A part that can be used apart. It is also security-sensitive code, which gets half the usual review budget (about 250 lines), so it should not ride with slice 2. |
  | 4 | Refresh from the CLI | The trigger the owner schedules with launchd. It brings the cross-process lock, which is concurrency code with the same half budget. |
  | 5 | Prune from the CLI | |
  | 6 | Refresh and Prune buttons on the page | The second trigger, one slice for both buttons because they share the same wiring |

  *Decided by:* thin-vertical-slice#one-slice-not-split (case 1 for parts and triggers, case 2 for user actions) and #slice-one-useful-sooner.
- **No feature flags.** Every slice is usable when it lands.
  *Decided by:* thin-vertical-slice#one-slice-not-split (no cut by layer).

---

## Questions settled after the first draft

- **Q1. Late mail.** Old mail moved into a folder after its received week was archived goes into the first week after the newest archive (D14). Owner's answer.
- **Q2. A bad message in a fetch.** It rejects that folder's whole fetch, and the failed message is logged (D6). Owner's answer.
- **Q3. Names.** `mailfeed` and `internal/build` stand (D1). Owner's answer.

No questions remain open.

---

## Stories

Every story is done when all of these hold:
- Its acceptance criteria pass.
- Its black-box happy path test passes, and its unhappy path test passes where one is listed.
- The unit tests D17 lists for code it adds pass.
- The suites pass under both `TZ` settings.

### Story 0: Walking skeleton *(slice 0)*

The owner can start `mailfeed serve` and see that it reaches Fastmail.

- [ ] `go build ./cmd/mailfeed` produces a `mailfeed` binary. `mailfeed serve` reads the D16 configuration. A missing required variable exits non-zero with a message naming it.
- [ ] `GET /` returns a page whose `<h1>` contains "mailfeed" and which shows "Connected to Fastmail as <username from the JMAP session>".
- [ ] If the session request returns 401, the page shows "Fastmail rejected the token in FASTMAIL_TOKEN" with HTTP 502. This uses `fastmail.ErrUnauthorized` (D12).
- [ ] A Playwright suite starts `mailfeed serve` against a JMAP stand-in and checks both cases above. The stand-in is the agent's choice and meets D17.
- [ ] `fastmail/contract_test.go` checks the session response fields used (`username`, `apiUrl`, `primaryAccounts["urn:ietf:params:jmap:mail"]`) against the stand-in. With `-tags live`, it runs against the real account and rewrites the faked capture (D17).
- [ ] The live run also opens one message's web link on the real account. The working URL pattern is recorded in `fastmail` (D15).
- [ ] `.bjornstack/conventions.md` records the test layers from D17. `.bjornstack/patterns.md` exists.
- [ ] No business work: no mailbox list and no logs.

### Story 1: Choose folders and save *(slice 1, vertical)*

The owner sees every mailbox nested, ticks some, saves, and finds them still ticked on reload.

- [ ] `GET /` lists all mailboxes from `Mailbox/get` as nested `<ol>` elements:
  - A child's `<ol>` sits inside its parent's `<li>`.
  - Siblings are ordered by `sortOrder`, then name.
  - Each `<li>` has `<input type="checkbox" name="mailbox" value="<id>">` with a `<label>` showing the mailbox name.
- [ ] A mailbox whose path breaks the D5 path rule has its checkbox disabled, with the reason next to it.
- [ ] **Save** posts the ticked ids and the shown ids. `subscription.Changes` produces `mailbox_subscribed` and `mailbox_unsubscribed` events for the shown mailboxes only. They are appended as one fsynced line to `subscription.jsonl` under the state lock (D9, D10).
- [ ] After saving, the page reloads with the saved ticks and says "Saved. Feeds for newly ticked folders will appear in a later version." The owner can see this message.
- [ ] Ticking two mailboxes whose paths are equal ignoring case rejects the whole save. Nothing is stored, and the message names both mailboxes.
- [ ] A followed mailbox that Fastmail no longer lists appears, ticked, under "No longer in Fastmail".
- [ ] Restarting the server keeps the ticks, because they are rebuilt from the log.
- [ ] Black-box (Playwright):
  - Happy path: nested list rendered → tick two (one a child) → save → reload shows both ticked.
  - Unhappy path: a stand-in `Mailbox/get` failure shows an error, the page offers no Save, and the log is unchanged.
- [ ] Contract: `Mailbox/get` fields `id`, `name`, `parentId` and `sortOrder`.
- [ ] Unit:
  - `subscription.Changes` as a table: new tick, untick, re-tick, a mailbox that was not shown is left alone.
  - The path rule as a table.
  - D5 mailbox validation: missing parent, cycle, empty name. A rejection names every bad record.

### Story 2: First save publishes the folder's feeds *(slice 2, vertical)*

After ticking a folder for the first time and saving, the owner can subscribe to its `feed.xml` and walk back to all its unread mail.

- [ ] After a save, every followed mailbox whose feed has not started gets the first-fetch reaction (D8):
  1. `Email/query` with `{inMailbox, notKeyword:"$seen"}`, paging until done.
  2. `Email/get` in batches of at most the session's `maxObjectsInGet`.
  3. D5 validation.
  4. Store one `feed_started` line holding every entry (D4).
  5. Publish.
- [ ] The output has the folder `<out>/<seg1>/<seg2>…/` and two files:
  - `initial-archive.xml`: every unread mail as an entry. It has `<fh:archive/>`, `link rel="self"` and `link rel="current"` to `feed.xml`, and no `prev-archive`.
  - `feed.xml`: no entries. It has `link rel="self"` and `link rel="prev-archive"` with the absolute URL of `initial-archive.xml`.
  - Both have the same `<id>` and the `<title>`, `<author>` and `<updated>` given in D14.
- [ ] Each entry has the D14 `id`, `title` ("(no subject)" when empty), `author` (omitted when there is no From), `published` and `updated` equal to `receivedAt` in UTC, and `link rel="alternate"` to the Fastmail web URL. It has no `<content>` yet.
- [ ] All links are absolute, built from `MAILFEED_BASE_URL` with percent-encoded segments.
- [ ] A folder with no unread mail still gets both files; `initial-archive.xml` has no entries.
- [ ] A fetch with a message that fails D5 is rejected whole (D6):
  - No `feed_started` line is stored and no files are written for the folder.
  - The page names the folder and the bad message ids and fields.
  - Stderr has one log line per bad message with the folder path, mailbox id, email id, and each failed field with its rule. No body appears in the log.
  - The same rejection applies to refresh in story 4, where `mailfeed refresh` prints the folder as `failed` and logs the same lines.
- [ ] Unticking and ticking again stores events, but fetches nothing and leaves both files byte-identical.
- [ ] A crash after `mailbox_subscribed` but before `feed_started` is recovered by the next save, which runs the reaction (D9).
- [ ] The page shows "Started feed for <path> (<n> entries)" and each followed folder's feed URL.
- [ ] Black-box (Playwright):
  - Happy path: tick a child folder holding 3 unread and 1 read message → save. Parse both files from the output dir and compare them as whole documents.
  - Unhappy path: stand-in `Email/get` fails. The page names the folder. `feed.jsonl` is unchanged, no files exist for the folder, and the next save creates them with 3 entries.
- [ ] Contract: `Email/query` with `inMailbox` and `notKeyword`, and paging. `Email/get` with `id`, `receivedAt`, `subject`, `from`, `htmlBody`, `textBody`, `bodyValues`.
- [ ] Unit:
  - Atom rendering of `feed.xml`, `initial-archive.xml` and the entry edge cases, as whole documents.
  - D5 message validation, as a table. A message missing both `id` and `receivedAt` reports both fields. A fetch with 25 bad messages reports 20 and says "25 errors in <n> messages; first 20 shown".
  - The projector checkpoint: replaying a line writes the same bytes.
  - Coordinator `Save`: N+1 tests with doubles for `fastmail`, `subscription` and `feed`.

### Story 3: Entries carry the sanitised body *(slice 3, vertical)*

The owner reads each newsletter in full in the feed reader, and scripts in mail cannot run.

- [ ] Each entry has `<content type="html">` holding the stored body sanitised by the D15 allow-list. A text-only body is escaped inside `<pre>`.
- [ ] Re-running the projector over existing events adds the content to already-published files. This is the one time "immutable" archives are rewritten, and the only change is the added content.
- [ ] Black-box (Playwright): a message whose HTML contains `<script>`, `<img onerror>`, `<a href="javascript:…">` and a `<table>` is published. The parsed content has the table and the image (`src` kept) and no script, `on*` attribute or `javascript:` URL.
- [ ] Unit: sanitiser table tests for every builder edge case; Atom rendering with content as a whole document.

### Story 4: Refresh from the command line *(slice 4, vertical)*

The owner schedules `mailfeed refresh` with launchd, and new unread mail appears in each followed folder's `feed.xml`.

- [ ] `mailfeed refresh` takes the state lock (D10). It runs the first-fetch reaction for any followed feed not yet started. Then, for every followed folder whose feed has started, it does D11: unread ids minus the ids in the chain, `Email/get`, one `entries_added` line, publish.
- [ ] Unfollowed folders are skipped. Mail moved into a folder counts as new. Mail already in the chain is never added twice, even if it was marked unread again.
- [ ] Each line of output reads `<path>: <n> new` or `<path>: failed: <message>`. The exit code is 0 when every folder succeeded and 1 otherwise.
- [ ] A second writer, such as the server saving, waits for the lock. After 5 minutes it fails with a message naming `state/lock`.
- [ ] `README.md` shows a launchd plist that runs `mailfeed refresh` every 30 minutes with the D16 variables.
- [ ] Black-box (Go, running the binary):
  - Happy path: start a feed with 1 unread message. Add 2 unread messages and 1 read message to the stand-in, and move 1 unread message in from another folder. Refresh → `feed.xml` has those 3 entries, newest first. Refresh again → output `0 new`, and the files are byte-identical.
  - Unhappy path: two followed folders, with `Email/get` failing for folder A only. Exit 1. A's `feed.xml` is unchanged and B's is updated. The next refresh with no failure adds A's mail exactly once.
- [ ] Unit:
  - Coordinator `Refresh`: N+1 tests with doubles. A failure for one folder does not stop the others.
  - "Ids minus the chain" through `feed.Known`.
  - Lock acquisition and timeout, with two processes.

### Story 5: Prune from the command line *(slice 5, vertical)*

The owner schedules `mailfeed prune`, and `feed.xml` stays short while older weeks move into weekly archives the reader can walk back through.

- [ ] `mailfeed prune` takes the state lock and reads the clock once (UTC). For every followed or unfollowed feed, it takes each week that can be archived (D14) and has entries, oldest first. For each such week it stores `week_archived` with `prevArchive` = `feed.xml`'s current `prev-archive`. The whole run is one line. Then it publishes.
- [ ] Each new `archive-<YYYY>w<WW>.xml`:
  - holds exactly that week's entries;
  - has `<fh:archive/>`, `rel="current"` and `rel="self"`;
  - has `rel="prev-archive"` pointing to the archive that `feed.xml` pointed to before.

  `feed.xml` then drops those entries, and its `prev-archive` points to the newest archive.
- [ ] An archive file is never rewritten by a later prune. Running prune twice with nothing archivable changes no file.
- [ ] Entries are assigned to weeks by the D14 rule. That includes late mail: an entry whose received week is at or before the newest archived week goes into the week after the newest archive, never into `feed.xml` for good.
- [ ] Output reads `<path>: archived <weeks…>` or `<path>: nothing to archive`.
- [ ] Black-box (Go, running the binary): start a feed with nothing unread. Refresh in two messages, one received 2019-01-16 and one received 2099-06-01. Prune →
  - `archive-2019w03.xml` holds the 2019 entry, with `prev-archive` → `initial-archive.xml`;
  - `feed.xml` holds the 2099 entry, with `prev-archive` → `archive-2019w03.xml`.

  Pruning again changes nothing.
- [ ] Unit (`feed/internal/chain`, `now` passed in, table-driven):
  - ISO week and year naming across year ends: 2026-12-31 → `2026w53`; 2027-01-04 → `2027w01`.
  - The archivable boundary: W+1 start + 7 days, just before and at.
  - The east and west cases from D17.
  - The late-mail assignment.
  - Several weeks in one prune, chained oldest to newest.
  - Coordinator `Prune`: N+1.

### Story 6: Refresh and Prune buttons on the page *(slice 6, vertical)*

The owner can refresh or prune from the page without waiting for launchd.

- [ ] The page has **Refresh now** and **Prune now** buttons. Each posts to the server, which runs the same coordinator call as the CLI under the state lock. The page then shows the same per-folder lines the CLI prints.
- [ ] If another run holds the lock past the timeout, the page says so and names `state/lock`.
- [ ] Black-box (Playwright), covering the full flow:
  1. Tick a folder → save → `initial-archive.xml` and an empty `feed.xml`.
  2. The stand-in gains a 2019 message and a 2099 message → **Refresh now** → the page shows "2 new" and `feed.xml` has both.
  3. **Prune now** → `archive-2019w03.xml` exists and the chain is `feed.xml` → `archive-2019w03.xml` → `initial-archive.xml`, checked by following the `prev-archive` links from `feed.xml`.
- [ ] Black-box unhappy path: refresh while the stand-in returns 401 → the page shows "Fastmail rejected the token in FASTMAIL_TOKEN" and no file changes.
