# Fastmail folder feeds — design and stories

A Go service that turns selected Fastmail folders into Atom feeds, with RFC 5005
archives, so the owner can read newsletters in a feed reader.

**How each decision was made.** Every decision below ends with a **Decided by** line:

- *Owner (Qn)*: the owner's answer to interview question n.
- *strategy#step*: a step in the project's engineering guidance.
- *Facts*: a published specification, such as RFC 4287 (Atom), RFC 5005 (feed paging and archiving) or RFC 8620/8621 (JMAP).
- *Brief*: the feature request.

The owner may correct any call.

**Second-round answers.** The questions asked after the interview were all
answered by the owner (A1–A5 in section 0). One choice, the time zone for ISO
weeks, is still open; see §8.

---

## 0. Second-round answers

| # | Question | Owner's answer |
|---|----------|----------------|
| A1 | Name of the tool (binary, Go module, `cmd/` directory) | `mailfeeds` |
| A2 | Name of the package that decides what happens to followed folders (select, refresh, prune) | `follow` |
| A3 | Invalid records from Fastmail (scrub-on-entry#step-4 says to ask) | Mailboxes: save the valid ones; show invalid ones on the page with the checkbox disabled and the reason. Emails: if any email has no usable `receivedAt`, reject that folder's whole fetch, report it, and retry on the next run, so the watermark never moves past a skipped email. |
| A4 | Language of the Playwright suite | `@playwright/test` in TypeScript |
| A5 | Fastmail web link for one email | `https://app.fastmail.com/mail/<mailbox name>/T<threadId>.M<emailId>?u=<accountId>`. The path segment is the mailbox name. |

---

## 1. Purpose, users, scope

- **What it's for.** The owner reads newsletters per folder in a feed reader: one feed per selected Fastmail folder. *Decided by: Owner (Q1)*
- **Who uses it.** Only the owner. Nobody else uses the page or the feeds. *Decided by: Owner (Q1)*
- **Where it runs.** On the owner's home server. The checkbox page is reachable on localhost or the LAN only, with no other auth. *Decided by: Owner (Q3)*
- **Out of scope:**
  - marking email read or changing anything else in Fastmail
  - more than one Fastmail account
  - attachments, including `cid:` inline images, which will show as broken images
  - auth on the page
  - `next-archive` links

  *Decided by: Owner (out-of-scope list)*

## 2. Process shape

- **One long-running process.** `mailfeeds serve` runs two HTTP listeners:
  - **Admin listener**: the checkbox page and the `POST` endpoints. `ADMIN_ADDR`, default `127.0.0.1:8080`; set it to a LAN address to reach it from other machines.
  - **Feeds listener**: serves the files in `OUTPUT_DIR`. `FEEDS_ADDR`, default `127.0.0.1:8081`, meant to sit behind the reverse proxy that answers at `BASE_URL`.

  The two listeners are separate so that exposing the feeds never exposes the page. *Decided by: Owner (Q2: the service serves the output dir; Q3: the page is localhost/LAN only)*
- **CLI subcommands for cron.** `mailfeeds refresh`, `mailfeeds prune` and `mailfeeds rebuild` don't touch any files. They send a request to the running server's admin listener (`ADMIN_URL`, default `http://127.0.0.1:8080`) and print the JSON report. The page has Refresh and Prune buttons that use the same endpoints. *Decided by: Owner (Q4, option d). The server is the only writer of the log and the output, so no second process writes the same files: boundary-communication#single-owner*
- **One run at a time.** Select-save, refresh, prune and rebuild hold one in-process lock. A request that arrives while another run holds the lock gets HTTP 409 with a body of `{"error":"run_in_progress"}`. The CLI then exits with code 75. The page shows "A run is already in progress". This is a failure identity because callers do branch on it. *Decided by: failure-identity#step-1, failure-identity#step-2*

## 3. Who owns the data: the event log

- **Append-only event log.** `DATA_DIR/journal.jsonl` is the source of truth. The feed files and the saved selection are both built from it, so both can be rebuilt. *Decided by: Owner (Design for Replay answer); design-for-replay, "Small systems too"*
- **Log format:**
  - Each line holds all the events of one write, and each event has a sequence number.
  - Each line is fsynced before anything acts on it.
  - When reading, a cut-off last line is ignored.
  - The file is only ever appended to.

  *Decided by: design-for-replay, "Small systems too"*
- **Single owner.** Package `journal` owns the log file and the event types: their schema, encoding and decoding. Only the server process writes it. *Decided by: boundary-communication#single-owner, boundary-communication#explicit-contract*
- **Events keep the content.** Fastmail may later delete or move an email, so the capture events keep everything needed to render each entry, including the raw HTML and text bodies. Bodies are stored unsanitized and sanitized at render time, so a fix to the sanitizer reaches old entries on the next rebuild. *Decided by: design-for-replay, "Relying on another system"*
- **Events** (past tense; type names extend the package name):
  - `journal.MailboxSelected{AccountID, MailboxID, Path []string, At}`. `Path` is the folder's name segments at the moment it was first selected. `AccountID` is the JMAP account id, which Atom ids and Fastmail links need.
  - `journal.MailboxDeselected{MailboxID, At}`
  - `journal.MailboxBackfilled{MailboxID, CheckedAt, Entries []CapturedEmail, BoundaryIDs []string}`
  - `journal.MailboxChecked{MailboxID, CheckedAt, Entries []CapturedEmail, BoundaryIDs []string}`
  - `journal.WeekArchived{MailboxID, Week, EmailIDs []string}`
  - `CapturedEmail{EmailID, ThreadID, Subject, FromName, FromEmail, ReceivedAt, HTMLBody, TextBody}`

  Stored events are a contract that future code must still read. New fields are only ever added. *Decided by: design-for-replay, "What this is not"*
- **Projector.** Package `publish` applies events to its state and writes the files.
  - Applying an event is a pure function.
  - Each file is written to a temp file and renamed into place.
  - When the files for an event are done, the projector records the last applied sequence number in `DATA_DIR/publish.checkpoint`.
  - At startup it catches up from the checkpoint.
  - `rebuild` starts again from sequence 0 and rewrites every file it owns.

  *Decided by: design-for-replay (projectors and checkpoints)*
- **Selection state for the page.** The page's checkbox state comes from the same projection, held in memory by the server. *Decided by: boundary-communication#remove-back-doors (no second store for the selection)*

## 4. Packages and names

| Package | Owns | Notes |
|---|---|---|
| `fastmail` | Talking to Fastmail over JMAP. It translates JMAP into its own types: `fastmail.Mailbox`, `fastmail.Email`. | No JMAP wire types leave this package. *Decided by: domain-first-packaging#wrap-external-at-boundary* |
| `journal` | The event log and the event types. | *Decided by: §3* |
| `feed` | Atom documents (RFC 4287 + RFC 5005), entry sanitizing, ISO weeks, and the prune plan. All pure. | Exports such as `feed.Entry`, `feed.Week`, `feed.Plan` (decided by domain-first-packaging#exports-extend-package-name) |
| `follow` *(Owner, A2)* | The coordinator for select, refresh and prune. It reads the clock once per run, calls `fastmail`, decides events and appends them to `journal`. | Imports `fastmail`, `journal` and `feed`; those three never import each other. *Decided by: domain-first-packaging#no-sibling-domain-imports* |
| `publish` | The projection state and writing the files into `OUTPUT_DIR`. | Imports `journal` and `feed` |
| `admin` | The checkbox page and the POST endpoints. | |
| `cmd/mailfeeds` *(Owner, A1)* | Config and wiring; the `serve`, `refresh`, `prune` and `rebuild` subcommands. | |

There are no `models`, `util` or `common` packages. *Decided by: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain*

## 5. Configuration

All configuration comes from environment variables:

| Variable | Meaning | Default |
|---|---|---|
| `FASTMAIL_TOKEN` | Fastmail API token. Env only, never logged. | (required) |
| `JMAP_SESSION_URL` | JMAP session URL | `https://api.fastmail.com/jmap/session` |
| `BASE_URL` | Absolute base URL the feeds are reached at | (required) |
| `OUTPUT_DIR` | Directory the feed files are written to | (required) |
| `DATA_DIR` | Directory for the event log and checkpoint | (required) |
| `ADMIN_ADDR` | Admin listener address | `127.0.0.1:8080` |
| `FEEDS_ADDR` | Feeds listener address | `127.0.0.1:8081` |
| `ADMIN_URL` | Where the CLI subcommands send requests | `http://127.0.0.1:8080` |
| `FASTMAIL_LINK_TEMPLATE` | Link back to Fastmail for each entry. Placeholders: `{mailboxName}`, `{threadId}`, `{emailId}`, `{accountId}`, each URL-escaped when it is filled in. | `https://app.fastmail.com/mail/{mailboxName}/T{threadId}.M{emailId}?u={accountId}` *(Owner, A5)* |

- `JMAP_SESSION_URL` is real configuration, and it is how the tests point the service at their stub. No test-only switch ships in the binary. *Decided by: time-in-tests#controlled-clock-as-collaborator (nothing shipped reads a test setting); Brief (tests must not hit Fastmail)*

## 6. JMAP usage and scrubbing on entry

- **Calls used** (and nothing else; consumer contract per testing__contract#step-2):
  - `GET` the session URL: `apiUrl` and the primary mail account id.
  - `Mailbox/get`: `id`, `name`, `parentId`, `sortOrder`.
  - `Email/query` with filter `{inMailbox, after?, notKeyword: "$seen"?}`, sorted by `receivedAt` ascending, paged by `position`/`limit` up to the session's `maxObjectsInGet`.
  - `Email/get` with properties `id`, `threadId`, `subject`, `from`, `receivedAt`, `htmlBody`, `textBody`, `bodyValues`, and `fetchHTMLBodyValues` and `fetchTextBodyValues` set to true.

  The JMAP RFCs are the published contract. *Decided by: Facts (RFC 8620/8621); testing__contract#step-2*
- **Fields the code acts on, and the checks on each** (scrub-on-entry#step-2, scrub-on-entry#step-3):
  - **Mailbox:** `id` is non-empty. `name` is non-empty, is not `.` or `..`, and contains no `/` and no NUL. `parentId` is null or the id of another mailbox in the same response, and following parents never loops.
  - **Email:** `id` and `threadId` are non-empty. `receivedAt` parses as RFC 3339. `subject` may be empty and is rendered as "(no subject)". `from` may be empty and is rendered with the author "unknown".
  - Every other field is discarded (scrub-on-entry#step-5).

  Invalid records are handled as the owner decided in A3: an invalid mailbox is shown disabled, and an invalid email rejects that folder's whole fetch for this run.
- **Reporting violations.** Each invalid record is reported with every field it breaks. A transport or auth failure stops the check at once and is reported as itself, not as a violation. *Decided by: scrub-on-entry#step-4*

## 7. What counts as new; which clock decides

- **New means arrived.** An email is new if it arrived in the folder after the last check, read or unread. An older email that is moved into the folder doesn't count. So the deciding time is Fastmail's `receivedAt`, the arrival time, not the sender's `sentAt`. *Decided by: Owner (Q5); utc-computation#convert-to-utc-on-entry (the design names which instant is kept)*
- **Watermark.**
  - Each backfill or check records `CheckedAt`: the run's instant, read once from the clock and converted to UTC.
  - The next refresh queries `after = CheckedAt − 5 minutes`. The overlap absorbs clock skew between the server and Fastmail, and indexing lag.
  - Any email id already captured for the folder, or listed in the previous event's `BoundaryIDs`, is skipped.
  - `BoundaryIDs` holds every email id the run saw with `receivedAt ≥ CheckedAt − 5 min`, read or unread.
  - The server's `after` filter is trusted; the code doesn't re-filter by date.

  *Decided by: Owner (Q5); time-in-tests#clock-in-coordination-only (one clock read per run, passed in)*
- **First save of a folder (backfill).** Fetch every unread email in the folder, paged. Record them as `MailboxBackfilled` together with the watermark. *Decided by: Brief*
- **Unchecking and re-checking.** Unchecking a folder leaves its files alone; refresh and prune skip it. Checking it again only records `MailboxSelected`: there is no new backfill and no new initial archive. The next refresh resumes from the folder's last `CheckedAt`, so email that arrived while it was unchecked is picked up. *Decided by: Owner (Q8)*

## 8. Time zones and ISO weeks

- **ISO weeks in UTC (the guidance's default; the owner hasn't decided).** ISO weeks, including "start of the current ISO week", are computed in UTC: Monday 00:00Z. The guidance makes UTC the default unless one person's or one place's clock is the point. The owner has said the zone is not decided yet and left it to these rules or a later decision. If a named zone is chosen later, it becomes an input to `feed.Week` and `feed.Plan`, and this paragraph records which zone and why. *Decided by: utc-computation#utc-unless-one-zone-matters (open to a later owner decision)*
- **Times enter as UTC.** Every instant is converted to UTC where it enters the code: from JMAP, from the log, and from the clock. Times are written to XML in RFC 3339 with `Z`. No sender offset is kept, because nobody reads the time by it. *Decided by: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people*
- **Week computation converts its own inputs.** `feed.Week(t)` and `feed.Plan` convert their inputs to UTC themselves. *Decided by: utc-computation#compute-in-its-zone*
- **Archive file names.** `archive-<ISO year>w<ISO week, 2 digits>.xml`, for example `archive-2026w05.xml`. The ISO year is used, so 2025-12-29 belongs to `2026w01`. *Decided by: Brief; zero-padding is a call for sort order*

## 9. Output layout, URLs, ids

- **Folder layout.** Each selected folder gets the directory `OUTPUT_DIR/<Path segments joined by />/`, holding `feed.xml`, `initial-archive.xml` and its `archive-*.xml` files. Parent directories of nested selections are created as needed. *Decided by: Brief*
- **Paths never move.** `Path` is fixed at first selection. If the folder is renamed in Fastmail, its files don't move, so the reader's subscription URL keeps working. *Decided by: Owner (Q1: the feed reader is the consumer)*
- **Links.** All links are absolute: `BASE_URL` plus the URL-escaped path segments plus the file name. *Decided by: Owner (Q2)*
  - `feed.xml` has `rel="self"`, and `rel="prev-archive"` pointing at the current head of the chain.
  - Each archive file has `rel="self"`, `rel="current"` (pointing at `feed.xml`), `rel="prev-archive"` when it has one, and `<fh:archive/>`.
  - `initial-archive.xml` has no `prev-archive`.

  *Decided by: Facts (RFC 5005)*
- **Atom ids** are UUIDv5 values derived from the account id plus the mailbox id (for the feed) or plus the email id (for an entry). They stay stable when `BASE_URL` changes. *Decided by: Facts (RFC 4287 ids must never change)*
- **Feed `updated`** is the newest entry's `receivedAt`. If the feed has no entries, it is the selection instant. Output is therefore the same on every rebuild. *Decided by: design-for-replay (a rebuild gives the same state)*

## 10. Entry content

- **Fields.** Each entry has:
  - title = subject
  - author = from name and email
  - `published` and `updated` = `receivedAt`
  - content: the sanitized HTML body (`type="html"`), or the plain-text body (`type="text"`) when there is no HTML body
  - `<link rel="alternate">` built from `FASTMAIL_LINK_TEMPLATE`. `{mailboxName}` is the last segment of the folder's `Path`, which is its name when it was first selected. Fastmail is never asked for the current name at render time. After a rename in Fastmail, links keep the old name and may no longer open the email. The owner accepts that: they rarely rename folders, and a rebuild that depends only on the log matters more to them.

  *Decided by: Owner (Q6, A5); Owner (third round: keep the name from first selection; accepts possibly broken links after a rename so that rebuilds depend only on the log)*
- **Sanitizing.** An allow-list sanitizer (for example bluemonday's UGC policy) runs at render time in `feed`. It removes scripts, iframes, forms, event-handler attributes and `javascript:` URLs, and keeps links and remote images. *Decided by: Owner (Q6: "sanitized"). Keeping remote images, which newsletters use as tracking pixels, is a call the owner may correct.*

## 11. Prune and the archive chain

- **What prune moves.** Entries in `feed.xml` with `receivedAt` before the start of the current ISO week (UTC) are grouped by ISO week. Each group goes to `archive-<week>.xml`, oldest week first. *Decided by: Owner (Q7, option a, "before the start of the current ISO week")*
- **New archives join the chain.** Each new archive's `prev-archive` is the chain head before it was added: at first `initial-archive.xml`, then the archive created just before it. After the prune, `feed.xml`'s `prev-archive` points at the newest archive. *Decided by: Brief; Owner (Q7)*
- **The week's archive already exists.** This happens when a late refresh brings in an email from an already-archived week. The entry is added to the existing archive, whose `prev-archive` stays the same. The entry was already in `feed.xml`, so readers have seen it, and the file name stays true to its week. *Decided by: Facts (RFC 5005 archives are rarely re-read once fetched)*
- **Which folders.** Prune covers selected folders only; unselected folders are left as they are. *Decided by: Owner (Q8)*
- **Pure plan.** `feed.Plan(entries, archivedWeeks, now) → []WeekBatch` is a pure function. `follow` reads the clock once and passes `now` in. *Decided by: time-in-tests#how-tests-get-times (1.1), time-in-tests#clock-in-coordination-only*

## 12. Runs that stop halfway; failures

- **Read Fastmail, then store, then write files.** A run reads from Fastmail, then appends its events, then the projector writes files.
  - If it stops before the append, nothing is stored and the next run fetches again.
  - If it stops after the append, the projector catches up on the next start.
  - File writes are atomic renames, and the checkpoint moves only after the files are written.

  *Decided by: design-for-replay (store before acting; projectors with checkpoints)*
- **Refresh stores each folder separately.** One folder failing doesn't lose another folder's work. A failed folder's watermark doesn't move. *Decided by: Owner (Q5: nothing that arrived may be missed)*
- **Reports.** A refresh or prune reports per folder: `{path, added | archivedWeeks, error?}`. If any folder failed, the CLI exits with code 1. Error messages name the folder path, the JMAP method, and what was expected. *Decided by: failure-identity#step-4, failure-identity#step-5*
- **No error identity except `run_in_progress`.** The `fastmail` package turns HTTP and JMAP errors into messages. It does not expose their identities (failure-identity#step-3), and no caller branches on any of them (failure-identity#step-1).
- **Selecting a folder when its backfill fails.** If saving a selection with a new folder fails during the backfill, nothing is stored for that folder. The page shows the error and the checkbox stays unchecked when the page reloads.
- **Folder deleted in Fastmail.** A selected folder that no longer exists in Fastmail appears on the page as "missing in Fastmail". Refresh reports it as failed and goes on with the other folders.

## 13. Testing

- **Test layers** (record them in `.bjornstack/conventions.md`, per testing#layer-by-what-you-verify):
  - **Unit tests** for computation and coordinators.
  - **Black-box integration tests** with Playwright. These go through the browser page, the CLI and HTTP fetches of the feed files, with JMAP stubbed. The owner calls these "E2E"; in the guidance's terms they are black-box integration tests, because the outside is stubbed.
  - **Consumer contract tests** for the `fastmail` package against stubbed JMAP responses.
  - **No real-dependency E2E layer**, because the owner forbade hitting Fastmail.

  *Decided by: testing#layer-by-what-you-verify; Owner (Brief: never hit Fastmail)*
- **How the stub works is up to the implementing agent** (a stub HTTP server, recorded fixtures, …). Whatever it is, the service must reach it through `JMAP_SESSION_URL`. The Playwright setup must fail if `JMAP_SESSION_URL`'s host is `api.fastmail.com`. *Decided by: Brief*
- **Fixtures.** Hand-written JMAP JSON that follows RFC 8621, using only the fields from §6. The owner may later swap in scrubbed real captures.
- **Isolation.** Each Playwright test starts its own service with its own temp `DATA_DIR` and `OUTPUT_DIR`, its own stub and ephemeral ports, so tests run in parallel. *Decided by: testing__black-box-integration#scope-data-per-test*
- **Budget.** One happy path and one unhappy path per feature boundary. *Decided by: testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy*
- **The first test of each slice is the black-box test.** Unit tests follow underneath it. *Decided by: testing#start-from-walking-skeleton*
- **Times in tests.**
  - Prune decisions are unit-tested with `now` passed in (time-in-tests#how-tests-get-times 1.1).
  - Black-box tests use emails with fixed dates far from any boundary, such as 2020-03-11 (ISO 2020w11), and let the real clock run (time-in-tests#how-tests-get-times 1.2, time-in-tests#fixed-times-far-from-boundaries).
  - The shipped program has no clock override (time-in-tests#controlled-clock-as-collaborator).
- **Unit tests for computations use real values.** This covers `feed` (render, sanitize, Week, Plan), mailbox tree and path checks, event decisions in `follow`, and `publish`'s apply. Rendered feeds are compared as whole documents. *Decided by: testing__unit#step-2*
- **Unit tests for coordinators.** `follow`'s Select, Refresh and Prune and `publish`'s writer get every collaborator as a test double, with N+1 tests each. *Decided by: testing__unit#step-3*
- **Week tests on both sides of UTC.** Week computation is tested at:
  - `2026-03-02T00:30:00+02:00`: Monday at +02:00, still Sunday 2026w09 in UTC.
  - `2026-03-01T21:00:00-05:00`: Sunday at −05:00, already Monday 2026w10 in UTC.
  - An ISO-year boundary.

  *Decided by: utc-computation#test-east-and-west*
- **Run in two machine zones.** CI and `make test` run the Go tests twice, with `TZ=Europe/Helsinki` and `TZ=America/New_York`. *Decided by: utc-computation#run-tests-in-other-zones*

## 14. How the work is cut

- **Slice 0.** This is a new project with a new deploy path, the home server, so it needs a slice 0. *Decided by: thin-vertical-slice#needs-slice-zero*
- **The cut.** The feature has parts the owner can use separately: get a feed for a folder, refresh, prune, rebuild. Each part is a vertical slice, most wanted first. Selecting a folder and getting its feed was too large for one review (JMAP client, log, projector, Atom rendering, sanitizing, page and harness come to well over 500 lines). It was cut along what the owner does: first choose and save folders, then receive their feeds. *Decided by: thin-vertical-slice#one-slice-not-split (cases 1 and 2), thin-vertical-slice#slice-one-useful-sooner*

| Slice | Kind | Shows |
|---|---|---|
| 0 | slice 0 | The service builds, runs on the home server and answers on both listeners |
| 1 | vertical (cut for size) | Mailboxes nested with checkboxes; the selection is saved |
| 2 | vertical (cut for size) | First save of a folder makes `initial-archive.xml` and `feed.xml`, served at `BASE_URL` |
| 3 | vertical | Refresh, from the CLI and the button |
| 4 | vertical | Prune into weekly archives |
| 5 | vertical | Rebuild all output from the log |

---

## Stories

### Slice 0 — Service runs on the home server

**As** the owner, **I can** start `mailfeeds serve` on my home server and reach it, **so that** later slices have a place to land.

Acceptance criteria:
1. A Go module `mailfeeds` with `cmd/mailfeeds`. `make build` produces the binary and `make test` runs the Go tests under both machine zones (§13).
2. `mailfeeds serve` reads `ADMIN_ADDR` and `FEEDS_ADDR` (defaults in §5) and starts both listeners.
   - `GET /` on the admin listener answers 200 with a page titled "mailfeeds".
   - `GET /healthz` on the feeds listener answers 200 with the body `ok`.
3. SIGTERM shuts both listeners down cleanly.
4. The Playwright suite (`e2e/`, `@playwright/test` in TypeScript) is installed and wired to `make e2e`. Its one test starts the binary on ephemeral ports and checks the page title.
5. `deploy/mailfeeds.service` is an example systemd unit, and `README.md` shows the environment variables and how to install it.
6. `.bjornstack/conventions.md` records the adopted test layers from §13.
7. No business code: no JMAP client, log or feeds.

### Slice 1 — See my mailboxes nested and save which I follow

**As** the owner, **I can** open the page, see all my Fastmail mailboxes nested with checkboxes, tick some and save, **so that** the service knows which folders to turn into feeds.

Acceptance criteria:
1. **Config.** `serve` requires `FASTMAIL_TOKEN`, `JMAP_SESSION_URL` and `DATA_DIR`. If any is missing it exits with code 2 and a message naming the missing variable. The token never appears in logs or output.
2. **`fastmail` client.**
   - It fetches the session (Bearer token) and calls `Mailbox/get` for the primary mail account.
   - It scrubs the mailboxes as described in §6: invalid mailboxes are returned separately, each with every violation it has.
   - It returns `fastmail.Mailbox{ID, Name, ParentID, SortOrder}`; no JMAP wire types are exported.
3. **Page.**
   - `GET /` renders the mailboxes as nested `<ol>` elements. Each mailbox is an `<li>` holding `<label><input type="checkbox" name="mailbox" value="{id}"> {name}</label>`, and its children are in a nested `<ol>` inside the same `<li>`.
   - Siblings are ordered by `sortOrder`, then by name.
   - Invalid mailboxes show with the checkbox disabled and the reason.
   - A Save button submits the form.
4. **Saving.** `POST /selection` compares the ticked set with the current selection. In one log write it appends `MailboxSelected` (with `Path` as name segments from the root) for each newly ticked mailbox, and `MailboxDeselected` for each unticked one. It then redirects to `/`. *(Backfill comes in slice 2.)*
5. **`journal`.** The log follows §3: one JSON line per write, fsynced, a cut-off last line ignored, sequence numbers. The server rebuilds the selection from the log at startup, so the ticks survive a restart.
6. **Errors.** If Fastmail fails (HTTP error, 401, bad JSON), `GET /` shows an error naming the session URL host and the HTTP status, and no checkboxes.
7. **Tests.**
   - Playwright happy path: with the stub serving a three-level tree, the nesting appears as `ol > li > ol > li > ol > li`. Tick two mailboxes, save, restart the service, and both are still ticked.
   - Playwright unhappy path: the stub answers 401 and the page shows the error.
   - Contract tests for session and `Mailbox/get`.
   - Unit tests for tree building, the mailbox checks (each rule in §6), and the selection-diff decision.

### Slice 2 — First save of a folder gives me its feed

**As** the owner, **when I** tick a folder and save for the first time, **I get** `feed.xml` and `initial-archive.xml` for it at `BASE_URL`, **so that** I can subscribe in my feed reader and read every unread email from that folder.

Acceptance criteria:
1. **Config.** `serve` also requires `BASE_URL` and `OUTPUT_DIR`, and reads `FASTMAIL_LINK_TEMPLATE` (default in §5).
2. **Backfill on first selection.** For each mailbox that has never been selected before, `POST /selection`:
   - reads the clock once (as UTC);
   - fetches every unread email (`Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged; then `Email/get` with the §6 properties);
   - collects `BoundaryIDs` (§7);
   - then appends `MailboxSelected` and `MailboxBackfilled` in one write.

   If the fetch fails, that mailbox gets no events and the page shows the error naming its path; other mailboxes in the same save still go ahead. Re-selecting a mailbox that was selected before stores only `MailboxSelected` (§7).
3. **`publish` writes the folder's files.** In `OUTPUT_DIR/<Path>/`:
   - `initial-archive.xml`: all backfilled entries, `<fh:archive/>`, `self`, `current` → `feed.xml`, no `prev-archive`.
   - `feed.xml`: no entries, `self`, `prev-archive` → `initial-archive.xml`.
   - All links are absolute from `BASE_URL`, with the path segments URL-escaped.
   - Files are written atomically and the checkpoint moves afterwards (§3, §12).
4. **Entries** follow §9 and §10: UUIDv5 ids, title, author, `published`/`updated` in UTC with `Z`, sanitized HTML or text content, and the alternate link. Feed `updated` follows §9.
5. **Serving.** The feeds listener serves `OUTPUT_DIR` read-only. A request for a path that doesn't exist answers 404, and directory listings are off.
6. **Startup catch-up.** At startup the projector catches up from `publish.checkpoint`.
7. **Tests.**
   - Playwright happy path: the stub folder `Newsletters/Tech` has two unread emails (one HTML with a `<script>`, one text-only) and one read email. Tick and save. Then:
     - fetching `BASE_URL/Newsletters/Tech/initial-archive.xml` over the feeds listener shows exactly the two unread entries, with no `<script>`;
     - `feed.xml` has zero entries and `prev-archive` → that URL.
   - Playwright unhappy path: the stub fails `Email/query` for the folder. The page shows the error, no directory is created, and the box is unticked after reload.
   - Unit tests:
     - Atom rendering, compared as whole documents for feed, initial archive and archive.
     - The sanitizer: script, iframe, `onclick` and `javascript:` removed; links and images kept.
     - Applying each event in `publish`.
     - `follow.Select` with N+1 tests.
   - Contract tests for `Email/query` paging and `Email/get` body values.

### Slice 3 — Refresh appends what arrived

**As** the owner, **I can** run `mailfeeds refresh` from cron, or click Refresh on the page, **so that** email that arrived in my followed folders shows up in their `feed.xml`.

Acceptance criteria:
1. **The refresh run.** `POST /refresh` reads the clock once. For each selected folder it:
   - queries `Email/query` with `inMailbox` and `after = last CheckedAt − 5 min` (no `$seen` filter), sorted by `receivedAt` ascending and paged;
   - skips ids that were already captured or were in the previous event's `BoundaryIDs`;
   - fetches the rest;
   - appends one `MailboxChecked` per folder, also when no new email was found, so the watermark advances.

   Unselected folders are skipped. A folder that was re-selected resumes from its own last `CheckedAt` (§7).
2. **`feed.xml`.** New entries are appended to `feed.xml`, oldest first in the document order the projector uses, consistently. `feed.xml` keeps its `prev-archive`.
3. **Per-folder failures.** A folder that fails is reported with an error naming its path and the JMAP method. Its watermark doesn't move, and the other folders still get refreshed.
4. **JSON response.** With `Accept: application/json`, the endpoint returns `{"folders":[{"path":"Newsletters/Tech","added":1}, {"path":"…","error":"…"}]}`.
   - `mailfeeds refresh` prints this report and exits 0 if every folder succeeded, 1 if any failed, and 75 on 409 `run_in_progress`.
   - The page's Refresh button shows the same report as text.
5. **One run at a time.** Concurrent runs are refused as described in §2.
6. **Tests.**
   - Playwright happy path: after a backfill, the stub adds an email (received `2020-03-11T10:00:00Z`) to the folder. Run `mailfeeds refresh` against the service. Exit code 0, and `feed.xml` now has that one entry. A second refresh adds nothing (no duplicates).
   - Playwright unhappy path:
     1. The stub fails `Email/query` and the new email is not delivered. Refresh: exit code 1, the report names the folder, `feed.xml` is unchanged.
     2. The stub recovers. Refresh: the email appears.

     This proves no email is lost when a refresh fails.
   - Unit tests:
     - The skip decision: captured ids, boundary ids, and an empty result still advancing the watermark.
     - `follow.Refresh` with N+1 tests (fastmail, journal, clock).
     - The CLI client's mapping from HTTP response to exit code.

### Slice 4 — Prune into weekly archives

**As** the owner, **I can** run `mailfeeds prune` from cron, or click Prune, **so that** `feed.xml` holds only the current ISO week and older entries move into chained weekly archives.

Acceptance criteria:
1. **The prune run.** `POST /prune` reads the clock once and calls `feed.Plan(entries, archivedWeeks, now)` for each selected folder.
   - The plan holds every entry with `receivedAt` before Monday 00:00Z of the current ISO week, grouped by ISO week, oldest week first.
   - The run appends one `WeekArchived` per week per folder, all in one write.
2. **Files.** For each new week, oldest first:
   - Create `archive-<YYYY>w<WW>.xml` with `<fh:archive/>`, `self`, `current` → `feed.xml`, and `prev-archive` → the chain head before it.
   - It becomes the new head.

   Then `feed.xml` drops the moved entries, and its `prev-archive` points at the head. A week whose archive already exists gets the entries added to that file, and its `prev-archive` stays the same (§11).
3. **Which folders.** Unselected folders are not pruned.
4. **JSON response.** `{"folders":[{"path":…,"archivedWeeks":["2020w11"]}]}`. The CLI exit codes are the same as for refresh.
5. **Tests.**
   - Playwright happy path: emails received `2020-03-11T10:00:00Z` (2020w11) and `2020-03-18T10:00:00Z` (2020w12) are in `feed.xml` after a refresh. Run `mailfeeds prune`. Then:
     - `archive-2020w11.xml` has `prev-archive` → `initial-archive.xml`;
     - `archive-2020w12.xml` has `prev-archive` → `archive-2020w11.xml`;
     - `feed.xml` has no entries and `prev-archive` → `archive-2020w12.xml`;
     - every link is fetchable over the feeds listener.
   - Playwright unhappy path: a prune run while a refresh holds the lock (the stub delays its response) gets exit code 75, and no files change.
   - Unit tests for `feed.Week` and `feed.Plan`, with `now` passed in:
     - the east and west cases from §13, and an ISO-year boundary (`2025-12-29` → `2026w01`, `2027-01-01` → `2026w53`);
     - an entry exactly at Monday 00:00Z stays in the feed;
     - three weeks of backlog give three batches in order;
     - a week that already has an archive is added to, not created;
     - an empty feed gives an empty plan.
   - Unit tests for `follow.Prune` with N+1 tests.

### Slice 5 — Rebuild all output from the log

**As** the owner, **I can** run `mailfeeds rebuild`, **so that** after fixing a bug (for example in the sanitizer), or after losing `OUTPUT_DIR`, every feed and archive is written again from the log.

Acceptance criteria:
1. `POST /rebuild` takes the run lock and replays the log from sequence 0 into a fresh projection. It writes every file that projection owns, atomically, then sets the checkpoint to the last sequence. It never calls Fastmail.
2. Files in `OUTPUT_DIR` that the projection doesn't own are left untouched.
3. `mailfeeds rebuild` prints the number of folders and files written. Exit codes are the same as for refresh.
4. **Tests.**
   - Playwright happy path: after a backfill, a refresh and a prune, record the bytes of every output file. Delete `OUTPUT_DIR`, run `mailfeeds rebuild`, and check that every file is byte-identical.
   - Playwright unhappy path: append a cut-off last line to `journal.jsonl`, then rebuild. It succeeds, ignores that line, and gives the same files.
   - Unit test: `publish` applying a list of events gives the same state whether it is applied once or rebuilt from scratch.
