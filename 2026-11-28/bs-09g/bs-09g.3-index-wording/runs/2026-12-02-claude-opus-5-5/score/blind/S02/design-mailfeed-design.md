# mailfeed — design and stories

mailfeed turns selected Fastmail mailboxes into Atom feeds with an archive
chain in the style of RFC 5005 (`prev-archive`). The owner reads the feeds in
their own feed reader.

Each decision says **who decided it**:
- **Owner**: the owner's answer in the design interview.
- **`<strategy>#<step>`**: a step from the project's engineering guidance.
- **Tenet: Design for Replay**: the tenet cited by name, with a violation id
  where one applies.

Where nothing in the guidance or the owner's answers settled a choice, the
reasoning is given and the decision is marked **call**. The owner may
correct any call.

---

## 1. Purpose, users, scope

| Decision | Who |
|---|---|
| The only user is the owner. Their own feed reader fetches `feed.xml` from a static host, which publishes a synced folder: the output directory. mailfeed never serves the output directory. | Owner (Q1) |
| The checkbox page is served on localhost only, with no login. | Owner (Q1) |
| mailfeed is one binary with the subcommands `serve`, `refresh` and `prune`. launchd or cron runs them on the owner's Mac. No Docker. | Owner (Q2) |
| An entry holds the subject, sender, date, a text preview and a link to the email in Fastmail. It never holds the full body. | Owner (Q3) |
| **Out of scope:** unchecking a folder removing anything, mailbox renames and moves, marking emails read, and more than one account. | Owner (Q4) |
| An unchecked mailbox keeps its files and stops updating. | Owner (Q4) |
| "First save" means the first time ever. Checking a mailbox again resumes from its stored query state, with no new initial fetch. Because the stored state is old, the next refresh picks up unread emails that arrived while the mailbox was unchecked. | Owner (Q4); the consequence follows from Q5 |

## 2. Design choices

The choices are in dependency order.

### 2.1 Deploy path and slice 0

- **Decision:** There is a slice 0, because a new service is a deploy path
  the codebase has never run. Slice 0 does no business work.
- **Who:** `thin-vertical-slice#needs-slice-zero` and
  `thin-vertical-slice#slice-zero-wires-only`. The owner agreed to the call.

### 2.2 Packages and names

```
cmd/mailfeed/          main: flags, environment, wiring, subcommands
internal/mailfeed/     coordination: serve handler, SaveSelection, Refresh, Prune,
                       the journal (events file) and the projector that writes the XML
internal/fastmail/     JMAP client for Fastmail: session, mailboxes, unread emails, changes
internal/feed/         feed entries, ISO weeks, the prune plan, the archive chain,
                       Atom documents and file names
internal/selection/    which mailboxes are selected, the mailbox tree, and output paths
e2e/                   Playwright tests and the fake JMAP server (fakejmap/)
```

| Decision | Who |
|---|---|
| The service is named `mailfeed`. The domain packages are `fastmail`, `feed` and `selection`. | Owner (Q9) |
| Packages are named for domains, not technical roles. There is no `models`, `utils` or `http` package. | `domain-first-packaging#identify-domains`, `#name-for-domain` |
| The coordinating package is `internal/mailfeed`, named after the service it runs. It imports the three domain packages. The domain packages never import each other. | **call**, `domain-first-packaging#no-sibling-domain-imports` |
| `fastmail` turns JMAP JSON into its own types, `fastmail.Mailbox` and `fastmail.Email`. No JMAP wire type leaves the package. `mailfeed` translates `fastmail.Mailbox` into `selection.Mailbox`, and `fastmail.Email` into `feed.Entry`. | `domain-first-packaging#wrap-external-at-boundary`, `#type-where-invariants-enforced` (a separate type per domain, translated at the boundary) |
| Exports extend the package name: `feed.Entry`, `feed.Week`, `selection.Mailbox`, `selection.Selected`, `fastmail.Client`. They don't repeat it, so `feed.FeedEntry` is wrong. | `domain-first-packaging#exports-extend-package-name` |
| The journal lives inside `internal/mailfeed` as unexported code. It is not a package of its own. | **call**: it has one owner and one user. If it needs a name later, that is a question for the owner. |

### 2.3 Record of truth: the journal (events file)

- **Decision:** The record of truth is an append-only JSON Lines file at
  `<state-dir>/journal.jsonl`.
  - The state directory is never inside the output directory.
  - It defaults to `~/Library/Application Support/mailfeed`, and the
    `--state-dir` flag overrides it.
  - Every XML file is a projection of the journal.
- **Who:** Owner (Q7), Tenet: Design for Replay.

How the journal file works:
- Each line holds all the events stored together in one write:
  `{"seq":N,"events":[{"type":"…","at":"…Z","data":{…}}]}`.
- Each line is fsynced before anything acts on it
  (Tenet: Design for Replay, `act-only-after-stored`).
- When the last line is cut off, readers ignore it.
- Lines are never edited (Tenet: Design for Replay,
  `events-unedited-tombstone-removal`).

Events are past-tense facts. Each event type lives in the package that
enforces its invariants (`domain-first-packaging#type-where-invariants-enforced`).

| Event | Package | Data |
|---|---|---|
| `selection.Selected` | selection | mailbox ID, path segments (recorded at selection time, because renames are out of scope) |
| `selection.Deselected` | selection | mailbox ID |
| `feed.Started` | feed | mailbox ID, path segments, the entries for `initial-archive.xml` |
| `feed.EntriesAdded` | feed | mailbox ID, entries |
| `feed.WeekArchived` | feed | mailbox ID, ISO year and week, email IDs moved |
| `mailfeed.MailboxSynced` | mailfeed | mailbox ID, JMAP query state |

- Each event also carries `at`: the command's clock reading in UTC.
- A `feed.Entry` holds: email ID, subject, sender name, sender address,
  `receivedAt` in UTC, preview, and the Fastmail link.

| Decision | Who |
|---|---|
| A stored event shape only grows: fields are added, never renamed or removed. Old lines stay readable. | Tenet: Design for Replay ("Not a licence to change an event's shape freely") |
| `selection` and `feed` never touch the file. Each offers pure functions: `Decide…` (request plus state gives events) and `Apply` (state plus event gives state). `mailfeed` is the single owner of the journal and of every file in the output directory. | `boundary-communication#single-owner`, `#explicit-contract`, `#remove-back-doors` |
| The projector rebuilds the XML for every mailbox from the whole journal at the end of every command. Each file is written to a temporary file in the same directory and then renamed over the target. A file is written only when its content changed, so the synced folder doesn't churn. The journal is small, so a full rebuild needs no checkpoint. | **call**, Tenet: Design for Replay (projectors rebuild current state) |
| **A run that stops halfway:** the events are either stored or not. If they are stored and the files are not yet written, the next command of any kind rewrites the files. | Follows from the two rows above |
| **Concurrent runs:** each command takes an exclusive `flock` on `<state-dir>/journal.lock` and holds it for the whole read, fetch, decide, append and project cycle. `serve` takes the lock only while it handles a save. A second command blocks until the lock is free. | **call**, `boundary-communication#single-owner`: launchd can start `refresh` while `prune` or a save is running |

### 2.4 Reading Fastmail

| Decision | Who |
|---|---|
| The token comes from the `FASTMAIL_TOKEN` environment variable. The session URL comes from `--session-url`, default `https://api.fastmail.com/jmap/session`. The browser tests point the session URL at the fake server. | Owner agreed to the call |
| The initial fetch is `Email/query` with filter `{inMailbox: id, notKeyword: "$seen"}` and sort `receivedAt` descending, followed by `Email/get`. Its query state is stored in `MailboxSynced`. | Owner (Q5) |
| Refresh uses `Email/queryChanges` with the same filter and sort, starting from the stored query state. The `added` IDs are fetched with `Email/get`. | Owner (Q5) |
| If the server answers `cannotCalculateChanges` or `tooManyChanges`, `fastmail` itself falls back to a full `Email/query` and returns every unread ID with the new state. The caller sees the same kind of result as before. | **call**, `failure-identity#step-3`: retrying or falling back belongs in the unit that wraps the outside system, not in a coordinator switching on its failures. This corrects the earlier call that gave this case an identity. It now never leaves `fastmail` (`failure-identity` skip condition). |
| An email already in a mailbox's feed is never added again. The deciding function filters added IDs against the feed's state. This covers the fallback and an email that was read and is unread again. | **call**: follows from the fallback row |
| An email marked unread again that was never in the feed is added on the next refresh, because it is newly in the "unread in this mailbox" result. | **call**: Owner (Q5) says "only unread", and queryChanges reports it as added |
| A selected mailbox that no longer exists in Fastmail is reported by path and ID. The other mailboxes still refresh, and the command exits 1. | `failure-identity#step-4` (the caller acts on each mailbox separately) |

### 2.5 Scrubbing what Fastmail sends

These are the fields mailfeed acts on (`scrub-on-entry#step-2`, `#step-3`):

- **Mailbox:**
  - `id` is not empty.
  - `name` is not empty.
  - `parentId` is null or the ID of a mailbox in the same response, with no
    cycle.
  - `sortOrder` is an integer, defaulting to 0 when absent.
- **Email:**
  - `id` is not empty.
  - `threadId` is not empty, because the link uses it.
  - `receivedAt` parses as RFC 3339.
  - `subject` may be empty or null; the entry shows `(no subject)`.
  - `from` may be missing; the author is `(unknown sender)`. The first
    address is used.
  - `preview` may be empty.

Every other field is dropped (`scrub-on-entry#step-5`).

| Decision | Who |
|---|---|
| Valid emails are saved. Each invalid email is reported with its ID and every violated field. | Owner (Q8), `scrub-on-entry#step-4` |
| A command that reported bad emails exits 1 after saving the valid ones. On a save, the page lists them. | **call**: Fail Early and Loud; launchd logs show it |
| The report covers at most 20 records and says how many were found in how many checked, for example "3 errors in 412 emails; all shown". | `scrub-on-entry#step-4` (default cap; no convention recorded) |
| A reported email is not retried: the query state moves past it. | **call**: follows from Owner (Q8). The report keeps the ID so the owner can find the email. |
| Invalid mailboxes, and any mailbox below one, are left off the page. The page lists them by ID and violation above the tree. | **call**: extends Owner (Q8) to the mailbox list |
| A connection or HTTP failure from Fastmail stops the check. Only that failure is reported, never as a per-record violation. | `scrub-on-entry#step-4` |

### 2.6 Output paths

| Decision | Who |
|---|---|
| A mailbox's folder is `<out>/<segment>/<segment>/…`, built from its path of names from the root. Each segment is the mailbox name with `%` written as `%25` and `/` as `%2F`. A name that is exactly `.` or `..` is written as `%2E` or `%2E%2E`. Other characters are kept, spaces included. | **call**: the mapping is reversible and safe as a path. Folders mirror the mailbox names (Owner, original prompt). |
| A save that would give two selected mailboxes the same folder, compared case-insensitively because macOS file systems usually are, is refused as a whole. Nothing is stored, and the page names both mailboxes. | **call**, `scrub-on-entry#step-4` (the form is rejected as a whole) |
| Each selected mailbox's folder holds `initial-archive.xml`, `feed.xml` and `archive-<ISO year>w<ISO week>.xml`. A later archive for an already-archived week gets a suffix, as in `archive-<ISO year>w<ISO week>-<n>.xml`. The week has two digits, as in `archive-2026w05.xml`, so the names sort. | Owner (original prompt, follow-up 2); two-digit week is a **call** |

### 2.7 Feed documents

- `initial-archive.xml`:
  - Holds every entry from `feed.Started`.
  - Contains `<fh:archive/>` and `link rel="current" href="feed.xml"`.
  - Has no `prev-archive`.
- `feed.xml`:
  - Holds the entries not yet archived.
  - Has `link rel="prev-archive"` pointing to the newest archive in the
    chain, which is `initial-archive.xml` until the first prune.
- `archive-YYYYwWW.xml`:
  - Holds that week's archived entries.
  - Contains `<fh:archive/>`, `current` pointing to `feed.xml`, and
    `prev-archive` pointing to whatever `feed.xml` pointed to just before
    this archive was made.

**Who:** Owner (original prompt), for files and chain.

| Decision | Who |
|---|---|
| Hrefs are relative (`feed.xml`, `initial-archive.xml`). The static host publishes the folder, so they resolve against the document's URL. No base URL setting is needed. | **call**, Owner (Q1) |
| The feed `id` is `urn:uuid:` plus a UUIDv5 of `accountId + "/" + mailboxId`. It is the same in every document of one mailbox. | **call**: stable without configuration, and a valid IRI |
| The entry `id` is `urn:uuid:` plus a UUIDv5 of `accountId + "/" + emailId`. It is the same whichever file holds the entry, so the reader never sees a moved entry twice. | **call** |
| The feed `title` is the mailbox path joined with ` / `. | **call** |
| An entry has: `title` = subject; `author` = sender name and email; `published` and `updated` = `receivedAt` in UTC with `Z`; `summary type="text"` = preview; `link rel="alternate"` = the Fastmail link. | Owner (Q3); the mapping is a **call** |
| Entries are sorted newest first, with ties broken by email ID. | **call** |
| A document's `updated` is the latest `at` of the events that shaped it. It is never the time of writing, so rebuilding gives the same bytes. | **call**, Tenet: Design for Replay (a rebuild gives the same state) |
| The Fastmail link is `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`, built by one function in `fastmail`. The account ID comes from the JMAP session. For the Inbox, `<mailbox>` is `Inbox`. | Owner (follow-up 1, from a sample URL) |
| `<mailbox>` for mailboxes other than the Inbox (name, path or ID) is not yet known. Until the owner supplies it, the link uses the mailbox's name, path-escaped. | **call** (provisional); fact still open, see §4 |

### 2.8 Time

| Decision | Who |
|---|---|
| Entry dates and age come from `receivedAt`, Fastmail's receive time. `sentAt` is not used. | Owner (Q6) |
| ISO weeks are computed in UTC. No zone, country or locale is chosen yet. | Owner (Q6), `utc-computation#utc-unless-one-zone-matters` |
| Every instant becomes UTC where it enters: parsed JMAP dates, journal lines read back, and the clock. | `utc-computation#convert-to-utc-on-entry` |
| No offset is kept beside `receivedAt`. Nobody reads it by the sender's clock, and the feed reader shows times in the reader's zone. | `utc-computation#keep-offset-people-read` (does not apply) |
| Each week computation in `feed` converts its inputs to UTC itself. It never trusts the zone a value carries. | `utc-computation#compute-in-its-zone` |
| The XML writes UTC instants with `Z`. | `utc-computation#local-time-only-for-people` |
| Each command reads the clock once and passes `now` to every computation. `feed.PlanPrune(state, now)` takes `now` as an argument. | `time-in-tests#clock-in-coordination-only` |

### 2.9 Prune

| Decision | Who |
|---|---|
| Calendar weeks: prune moves every `feed.xml` entry whose ISO week (UTC) is **before** the current ISO week (UTC of `now`). | Owner (Q6, option b) |
| Entries dated in a later week than the current one stay in `feed.xml`. They become current soon, and Fastmail's clock and the Mac's clock can differ around midnight on Monday. | **call**: "before" reads "not in the current week" as "in the past" |
| There is one archive per week, named by the entries' week. When one prune finds several weeks, it stores one `WeekArchived` per week, oldest first, in one journal line. Each archive's `prev-archive` is the previous head, so the chain runs initial → oldest week → … → newest week → `feed.xml`. | Owner (Q6, original prompt) |
| A prune that finds no past-week entries stores nothing and changes no file. | **call** |
| An entry whose week already has an archive (a "late entry") goes into a new archive for that week with a suffix: `archive-2026w48-2.xml`, then `-3`, and so on. It is linked at the head of the chain like any other new archive, so readers that never fetch an archive twice still see it. Existing archives are never rewritten. | Owner (follow-up 2, option a) |
| `feed.WeekArchived` carries a `part` number: 1 for the first archive of a week (no suffix), 2 and up for later ones (suffix `-<part>`). When one prune finds several weeks, each week gets exactly one archive in that run, either new or the next part. The archives are made in week order, oldest first. | **call**: follows from Owner (follow-up 2) |

### 2.10 Failures

| Decision | Who |
|---|---|
| `fastmail.ErrUnauthorized` is the only identity `fastmail` exports. The page handler shows "Fastmail refused the token; check FASTMAIL_TOKEN", and the CLI prints the same message and exits 1. Every other Fastmail failure is wrapped with what was being done (for example `refresh mailbox "Lists / Go" (id M123): …`) and has no identity. | `failure-identity#step-1`, `#step-3`, `#step-5` |
| `selection.Invalid` is reported when a submitted form is refused as a whole: unknown mailbox ID, or a folder collision. It lists every problem. The handler answers 422 with the page and the problems. | `failure-identity#step-1`, `#step-4` |
| Tests check identities and facts (IDs and paths in the message), never the wording. | `failure-identity#step-6` |
| `serve` listens on `127.0.0.1` only, `--listen` with default `127.0.0.1:8025`. A POST whose `Origin` header is present and is not the page's own origin is refused with 403. | Owner (Q1); the Origin check is a **call** (stops another site in the browser changing the selection) |

### 2.11 Testing

| Decision | Who |
|---|---|
| The project uses unit tests, black-box integration tests in Playwright, and consumer contract tests. There are no true end-to-end tests: nothing automated talks to real Fastmail. Story 0 records this in `.bjornstack/conventions.md`. | `testing#layer-by-what-you-verify`, Owner (Q10) |
| The owner's "E2E" tests are black-box integration tests. They run `@playwright/test`. | Owner agreed to the call; Owner (Q11) |
| Black-box tests reach mailfeed only through its public interface: the page in a browser, the `mailfeed refresh` and `mailfeed prune` commands, and the files in the output directory, which are what the feed reader sees. No test imports Go code or writes the journal. | `testing__black-box-integration#enter-through-public-interface` |
| The Fastmail stand-in is `e2e/fakejmap`, a small Go HTTP server. It answers the session, `Mailbox/get`, `Email/query`, `Email/queryChanges` and `Email/get` from JSON fixture files in `e2e/fixtures/`. A test-only `POST /_scenario` switches the fixture set, for example "after one new email". mailfeed itself runs for real. | Owner left the tool to the agent; `testing__black-box-integration#real-inside-stub-outside` |
| Each test starts its own fakejmap and its own `mailfeed serve` on free ports, with its own temporary state and output directories, so tests run in parallel. | `testing__black-box-integration#scope-data-per-test` |
| Test files follow features: `selection.spec.ts`, `refresh.spec.ts`, `prune.spec.ts`. Each has one happy path and one unhappy path. | `testing__black-box-integration#organize-by-feature`, `#one-happy-one-unhappy`, `testing#budget-each-layer` |
| Fixture emails are dated far from any boundary: 2019 for "old", 2099 for "future". The black-box tests use the real clock, and no clock override ships. | `time-in-tests#how-tests-get-times` (case 2), `#fixed-times-far-from-boundaries`, `#controlled-clock-as-collaborator` |
| Fixtures are captured once from Fastmail with a dev tool, `go run ./tools/capture`, which uses the owner's token. It replaces subjects, addresses, names and previews with placeholders before writing. The scenario fixtures are hand-edited copies. | **call**: keeps the owner's mail out of the repository |
| Contract tests live in `internal/fastmail`. They run the real client against `httptest` serving the captured responses, covering only the calls and fields in §2.4 and §2.5, including the `cannotCalculateChanges` fallback. | `testing__contract#step-2`, Owner (Q10) |
| Unit tests in `feed`, `selection` and the scrubbing in `fastmail` are computations, tested with real values and no doubles. | `testing__unit#step-2` |
| Coordinators (`SaveSelection`, `Refresh`, `Prune`) receive every collaborator ready-made: mail source, journal, file writer and clock. Each gets N+1 tests with a double for every collaborator. | `testing__unit#step-3`, `#collaborators-received-set-up` |
| Week tests include an east case and a west case, using times that fall on different dates in their own zone and in UTC. `2026-11-30T00:30:00+02:00` is week 48. `2026-11-29T21:00:00-05:00` is week 49. `2027-01-01T00:30:00+02:00` is 2026w53. | `utc-computation#test-east-and-west` |
| `make test` runs the Go tests twice, with `TZ=Asia/Tokyo` and with `TZ=America/New_York`, then runs Playwright. | `utc-computation#run-tests-in-other-zones` |
| Write the black-box test first, then the unit tests underneath it. Push each case down to the cheapest layer that catches it. | `testing#start-from-walking-skeleton`, `#push-tests-down` |

### 2.12 How the work is cut

| Decision | Who |
|---|---|
| Slice 0 sets up the service, the test harness and the launchd path. | `thin-vertical-slice#needs-slice-zero` |
| The rest is cut by what the user does: choose mailboxes, get the first feed, refresh, prune. Each slice is vertical and ends at something the owner can see. Choosing and the first feed are separate slices because together they are well over the ~500-line review size: page, tree, journal, JMAP query and get, scrubbing, Atom and projection. | `thin-vertical-slice#one-slice-not-split` (case 2), `#slice-one-useful-sooner` |
| Late entries are a separate slice after prune. They are a separate case someone can use apart from ordinary pruning, and keeping them out keeps story 4 within one review. | `thin-vertical-slice#one-slice-not-split` (case 1) |

## 3. Stories

### Story 0 — Slice 0: mailfeed runs and the harness proves it

**Kind:** slice 0. **Value:** the deploy path and test path work end to end.
It does no business work.

Acceptance criteria:
1. `go build ./cmd/mailfeed` produces `mailfeed`.
2. `mailfeed serve --out DIR` serves `GET /` on `127.0.0.1:8025`, or on
   `--listen`.
   - Environment: `FASTMAIL_TOKEN`, plus `--session-url` and `--state-dir`
     as in §2.3 and §2.4.
   - The page is titled "mailfeed" and shows "Connected as <username>",
     where the username comes from the JMAP session resource.
3. If `FASTMAIL_TOKEN` is missing, `mailfeed serve` exits 1 with a message
   naming the variable.
4. `e2e/fakejmap` answers `GET /jmap/session` from
   `e2e/fixtures/default/session.json`.
5. `e2e/selection.spec.ts`, using `@playwright/test`:
   - It starts fakejmap and `mailfeed serve` on free ports with temporary
     directories.
   - It opens the page and sees "Connected as" plus the fixture's username.
6. `make test` runs `go test ./...` under `TZ=Asia/Tokyo` and under
   `TZ=America/New_York`, then runs the Playwright suite. All of it passes.
7. `deploy/` contains:
   - A launchd plist for `serve` (KeepAlive).
   - Plists for `refresh` (every 15 minutes) and `prune` (daily at 03:00
     UTC). Their commands may be no-ops until stories 3 and 4.
   - A `make install` that copies the binary to `~/bin` and the plists to
     `~/Library/LaunchAgents`.
   - README lines on setting `FASTMAIL_TOKEN` through `launchctl setenv`.
8. `.bjornstack/conventions.md` records the adopted test layers: unit,
   black-box integration with Playwright, and consumer contract. No
   end-to-end layer.

### Story 1 — Vertical: choose mailboxes on a nested page

**Value:** the owner sees all their mailboxes nested, ticks some, saves,
and the choice survives a reload.

Acceptance criteria:
1. `fastmail.Client.Mailboxes(ctx)` calls `Mailbox/get` and returns
   scrubbed `[]fastmail.Mailbox` (ID, name, parent ID, sort order) plus
   the scrub report (§2.5).
   - Contract test: run against the captured `Mailbox/get` response.
   - Unit tests: a missing name, a missing ID, an unknown `parentId` and a
     cycle are each reported with the mailbox ID and field. Every problem
     in one mailbox appears in its report.
2. `selection.Tree(mailboxes)` returns roots with children sorted by
   `sortOrder`, then name. It is a computation with unit tests.
3. `GET /` renders the tree as nested `<ol>`. Each mailbox is an `<li>`
   containing `<label><input type="checkbox" name="mailbox" value="<id>">
   <name></label>`, followed by an `<ol>` of its children when it has
   any. A selected mailbox is `checked`.
4. `POST /`:
   - It scrubs the form, takes the lock and calls
     `selection.Decide(state, submittedIDs, mailboxes)`.
   - It stores the resulting `Selected` and `Deselected` events in one
     journal line, then renders the page with "Saved".
   - It refuses the whole form with `selection.Invalid` (422, problems
     listed, nothing stored) for an unknown ID or a folder collision
     (§2.6).
   - It refuses with 403 when `Origin` is present and foreign.
5. `selection.Decide` unit tests, with one table:
   - Newly checked, never selected before: `Selected` with path segments.
   - Checked again: `Selected` with no first-time mark. `selection.State`
     records "ever selected".
   - Unchecked: `Deselected`.
   - Unchanged: no event.
   - Case-insensitive collision: `Invalid`.
   - Segment encoding: `a/b`, `..`, `100%`, `Café Lists`.
6. Journal unit tests (`internal/mailfeed`, temporary directory):
   - Append, then read back in order.
   - A cut-off last line is ignored.
   - `at` reads back as UTC.
7. `SaveSelection` coordinator: N+1 tests with doubles for the mail
   source, journal and clock.
8. `selection.spec.ts`:
   - Happy path: the fixture's nested mailboxes appear as
     `ol > li > ol > li` with the right labels. Ticking a child and its
     parent and saving shows "Saved", and after a reload both are checked
     and the others are not.
   - Unhappy path: fakejmap answers 401. The page shows the token message
     (`fastmail.ErrUnauthorized`) and no checkboxes.
9. This story writes no files to the output directory.

### Story 2 — Vertical: the first save creates the feed

**Value:** after the first save for a mailbox, its folder appears in the
output directory with `initial-archive.xml` holding every unread email, and
an empty `feed.xml` that points to it.

Acceptance criteria:
1. `fastmail.Client.Unread(ctx, mailboxID)` runs `Email/query` (§2.4) and
   then `Email/get` for `id, threadId, receivedAt, subject, from, preview`.
   - It returns scrubbed `[]fastmail.Email`, the query state and the scrub
     report.
   - `Email/query` is paged until all IDs are fetched.
   - Contract test: run against the captured responses.
   - Unit tests: a missing `receivedAt` and a missing ID are reported per
     email. A null subject and a missing `from` are valid.
2. After storing `Selected`, the "start feed" reaction runs, still under
   the lock:
   - For each selected mailbox with no `feed.Started`, it fetches unread
     emails, translates them into `feed.Entry`, and stores `feed.Started`
     and `mailfeed.MailboxSynced` in one journal line.
   - It runs again at the start of `refresh`, so a crash between the two
     writes heals (Tenet: Design for Replay).
   - A mailbox checked again that already has `feed.Started` gets no
     fetch.
3. The projector writes, for each started mailbox, the folder from §2.6
   with `initial-archive.xml` and `feed.xml` as §2.7 describes. Files are
   written through a temporary file and a rename, and only when their
   content changed.
4. `feed` unit tests, comparing whole documents
   (`whole-object-assertion`):
   - A start with three entries gives the expected `initial-archive.xml`:
     ids, order, `fh:archive`, `current`, no `prev-archive`, and `updated`
     equal to the event's `at`.
   - An empty `feed.xml` has `prev-archive` = `initial-archive.xml`.
   - A subject with `<&>` is escaped.
   - Rebuilding from the same journal gives byte-identical files.
5. The save page lists each newly started mailbox with the number of
   entries written, and any scrub report (§2.5).
6. `selection.spec.ts`:
   - Happy path: saving a nested mailbox creates
     `<out>/<parent>/<child>/initial-archive.xml` with the fixture's two
     unread emails (titles, authors, `published`, summary, alternate
     link). `feed.xml` has no entries and its `prev-archive` href is
     `initial-archive.xml`.
   - Unhappy path: the fixture includes one email with no `receivedAt`.
     The page reports it by ID. The archive holds the valid emails only.
7. `fastmail` has one link function with unit tests:
   - Inbox, thread `T4f1c2a9b8e7d6c5a`, email `M7b3e9d2f1a0c4b8e`,
     account `8a3f21c7` gives
     `https://app.fastmail.com/mail/Inbox/T4f1c2a9b8e7d6c5a.M7b3e9d2f1a0c4b8e?u=8a3f21c7`.
   - Another mailbox uses its name, path-escaped, as the mailbox segment.
     This is provisional: when the owner answers §4, change only this
     function and its test.

### Story 3 — Vertical: `mailfeed refresh`

**Value:** new unread emails in selected mailboxes appear in `feed.xml`.

Acceptance criteria:
1. `fastmail.Client.Changes(ctx, mailboxID, sinceState)` runs
   `Email/queryChanges`, then `Email/get` for the added IDs. It returns
   emails, the new state and the scrub report.
   - On `cannotCalculateChanges` or `tooManyChanges`, it falls back as in
     §2.4.
   - Contract tests cover both paths.
2. `mailfeed refresh`:
   - It takes the lock and runs the start-feed reaction (story 2,
     item 2).
   - Then, for each mailbox that is selected now, it calls `Changes` and
     drops IDs already in that feed.
   - It stores `feed.EntriesAdded` (only when there are entries) and
     `MailboxSynced` for that mailbox in one line, then projects.
   - Deselected mailboxes are skipped.
3. Exit status:
   - Exit 0 when everything succeeded.
   - Exit 1 when any mailbox failed or any email was invalid. The valid
     work is still saved, and each problem is printed with the mailbox
     path and ID (§2.4, §2.5).
   - `ErrUnauthorized` prints the token message.
4. `feed.DecideAdd(state, mailboxID, entries)` unit tests: known email IDs
   are dropped, and nothing to add gives no event.
5. `Refresh` coordinator: N+1 tests (mail source, journal, file writer,
   clock).
6. `refresh.spec.ts`:
   - Happy path: save a mailbox, switch fakejmap to "one new email", run
     `mailfeed refresh`. `feed.xml` holds exactly that entry, and the
     archive is unchanged. Running `refresh` again with no new changes
     leaves `feed.xml` byte-identical.
   - Unhappy path: deselect the mailbox, switch to "one new email", run
     `refresh`. `feed.xml` is unchanged. Select it again and refresh: the
     email appears, and the initial archive was not fetched again.

### Story 4 — Vertical: `mailfeed prune`

**Value:** `feed.xml` holds only the current week. Older weeks move into
weekly archives chained back to `initial-archive.xml`.

Acceptance criteria:
1. `feed.WeekOf(t)` returns the ISO year and week of `t` in UTC.
   Parameterized unit tests include the east, west and year-end cases in
   §2.11, plus 2027-01-04 (2027w01).
2. `feed.PlanPrune(state, now)` returns one `WeekArchived` per past week
   in `feed.xml`, oldest first. Unit tests, with `now` = 2026-12-02T12:00Z
   (week 49):
   - Entries in weeks 47, 48, 49 and 50 give events for 47 and then 48.
     The entries for 49 and 50 stay.
   - No past entries gives no events.
   - An entry whose week already has an archive is left out of the plan
     and stays in `feed.xml`. Story 5 changes this, and nothing is lost
     in between.
3. Projection unit tests, comparing whole documents:
   - After two `WeekArchived` events, the chain is
     `initial-archive.xml` ← `archive-2026w47.xml` ←
     `archive-2026w48.xml` ← `feed.xml`, following `prev-archive`.
   - Each archive has `fh:archive` and `current`.
   - Entry ids are unchanged by the move.
4. `mailfeed prune` takes the lock and reads the clock once (UTC). It
   stores the plan's events in one line, then projects. Exit 0, also when
   there is nothing to prune.
5. `Prune` coordinator: N+1 tests (journal, file writer, clock).
6. `prune.spec.ts`:
   - Happy path: a mailbox started with no unread emails, then a refresh
     that adds emails dated 2019-03-13, 2019-03-20 and 2099-06-10. Running
     `mailfeed prune` creates `archive-2019w11.xml` and
     `archive-2019w12.xml`, each holding its email. `feed.xml` holds only
     the 2099 email. The chain from `feed.xml` through `prev-archive`
     ends at `initial-archive.xml`.
   - Unhappy path (a run that stops halfway):
     - Make the mailbox's output folder read-only and run `prune`. It
       exits 1, naming the path.
     - Restore the permissions and run `refresh`. The files now show the
       pruned state, and running `prune` again creates no new archive.

### Story 5 — Vertical: late entries get a suffixed archive

**Value:** an email whose week is already archived still reaches the feed
reader, in a new archive linked into the chain.

Acceptance criteria:
1. `feed.WeekArchived` gains a `part` field. An event stored before this
   story has no `part` and reads as part 1, so old journal lines still
   project the same files (Tenet: Design for Replay, event shapes only
   grow).
2. `feed.PlanPrune(state, now)` no longer leaves out entries whose week
   already has an archive. Each past week still in `feed.xml` gets one
   `WeekArchived` with `part` one higher than the week's highest existing
   part, or 1 if it has none. The events are ordered by week, oldest
   first. Unit tests, with `now` = 2026-12-02T12:00Z:
   - Week 48 already archived (part 1), and a new week-48 entry, gives
     week 48 part 2.
   - Week 48 has parts 1 and 2, and a new entry gives part 3.
   - A late week-48 entry plus a first week-47 entry, never archived,
     gives week 47 part 1, then week 48 part 2.
3. The archive file name is `archive-2026w48.xml` for part 1 and
   `archive-2026w48-<part>.xml` for later parts. Unit tests cover parts 1,
   2 and 10.
4. Projection unit test, comparing whole documents: after week 48 part 1
   and then week 48 part 2, the chain is
   `initial-archive.xml` ← `archive-2026w48.xml` ← `archive-2026w48-2.xml`
   ← `feed.xml`. `archive-2026w48.xml` is byte-identical before and after
   part 2 is made.
5. `prune.spec.ts` extends the story 4 happy-path test instead of adding
   a third test, which keeps the one-happy-one-unhappy budget
   (`testing__black-box-integration#one-happy-one-unhappy`):
   - After the existing steps, switch fakejmap to a scenario that adds
     another email dated 2019-03-14 (week 11), then run `refresh` and
     `prune`.
   - `archive-2019w11-2.xml` holds exactly that email.
     `archive-2019w11.xml` is unchanged.
   - `feed.xml`'s `prev-archive` is `archive-2019w11-2.xml`, whose
     `prev-archive` is `archive-2019w12.xml`.

## 4. Open questions for the owner

1. **Fact needed: the mailbox segment of a Fastmail link for a mailbox
   other than the Inbox.** The sample URL shows `Inbox`, which could be
   the mailbox's name or its role. Open an email in a nested folder, such
   as one under a parent folder, and paste its URL. This shows whether
   the segment is the name, the full path or the mailbox ID. Nothing is
   blocked: story 2 builds with the name, and the answer changes one
   function and its test.

Settled since the first draft:
- The link pattern
  `/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>` (Owner,
  follow-up 1).
- Late entries get a suffixed new archive, option (a) (Owner,
  follow-up 2).
