# mailfeed — design and stories

mailfeed is a Go service that turns chosen Fastmail folders into Atom feeds.
The owner ticks folders on a web page. For each ticked folder, mailfeed writes
a feed into a public output directory, and a separate static web server
publishes that directory to the owner's feed reader. `refresh` adds newly
arrived unread mail. `prune` moves past weeks into a chain of weekly archives
(RFC 5005 archived feeds).

Each decision below says who made it:

- **Owner Qn**: your answer to question n in the interview.
- **Prompt**: the original request.
- **`<strategy>#<step>`**: a step from the project's engineering guidance.
- **`design-for-replay#<id>`**: the Design for Replay tenet.

Where nothing settled a choice and I made it, it says **Agent call**. You can
correct any decision.

---

## 1. Purpose, users, scope

| Decision | Decided by |
|---|---|
| A single owner uses it to read chosen Fastmail folders in a feed reader. | Prompt; Owner Q1 |
| A separate static web server publishes the output dir. mailfeed only writes files there and never serves them. | Owner Q1 |
| mailfeed is read-only towards Fastmail. It never marks mail read, moves it or deletes it. | Owner Q4 |
| Only **unread** emails enter feeds, both in the first fetch and on refresh. | Prompt; Owner Q4 |
| Each entry has the subject, the sender, a short preview and a link to the message in Fastmail. There is no body. | Owner Q2 |
| Refresh and prune start from web-UI buttons and from the CLI subcommands `mailfeed refresh` and `mailfeed prune`. Cron runs the CLI. There is no built-in scheduler. | Owner Q3 |
| **Out of scope:** serving feeds, a scheduler, changing anything in Fastmail, email bodies, multiple users or accounts, login on the web UI, and backfilling mail that arrived while a folder was unticked. | Owner Q1, Q2, Q3, Q4, Q5 |

## 2. Names and packages

Module and binary: **`mailfeed`** (Owner Q9). The package layout follows
`domain-first-packaging#identify-domains` and `#name-for-domain`, using the
names you chose (Owner Q9):

```
cmd/mailfeed/   main: flags, subcommands serve | refresh | prune, HTTP handlers, HTML template
mailfeed/       (module root) the coordinator: Save, Refresh, Prune; owns the event log and the projector
jmap/           talks to the JMAP server: session, mailboxes, emails; scrubs what comes in
subscription/   which folders are subscribed, each one's pinned path and its read cursor
feed/           Atom documents and entries: rendering feed.xml, initial-archive.xml, archive files
archive/        ISO weeks, which week each entry belongs to, chain order, archive file names
e2e/            Playwright tests and the fake JMAP server
```

| Decision | Decided by |
|---|---|
| The package is named `jmap`, not `fastmail`. Fastmail is only the default session URL, so tests and other JMAP servers can point it elsewhere. | Owner Q9 |
| `feed` and `archive` are separate packages that never import each other. `archive` works on its own `archive.Item{ID, Received}` and returns week assignments, chain order and file names. `feed` renders documents from `feed.Entry` values plus the link hrefs it is given. The coordinator translates between them. | Owner Q9 (split); `domain-first-packaging#no-sibling-domain-imports` |
| No `jmap` type appears in the signatures of `subscription`, `feed` or `archive`. The coordinator translates `jmap.Email` into `feed.Entry` and `archive.Item`. | `domain-first-packaging#wrap-external-at-boundary` |
| Exports extend the package name, for example `jmap.Mailbox`, `jmap.Email`, `feed.Entry`, `feed.Document`, `archive.Week`, `subscription.Set`. | `domain-first-packaging#exports-extend-package-name` |
| The coordinator lives in the module-root package `mailfeed` (`mailfeed.Refresh` and so on), named for the service it coordinates. The HTTP handlers and CLI parsing live in `cmd/mailfeed`, because they are thin front doors over the coordinator. | Agent call. It avoids a technical-role package such as `web` or `app` (`domain-first-packaging#name-for-domain`). Correct me if you'd rather have a named package for the UI. |
| Each domain defines the events it decides and has pure `Decide` and `Apply` functions for them. `subscription` has `Subscribed`, `Resubscribed`, `Unsubscribed` and `Checked`. `feed` has `Collected`. `archive` has `Archived`. The coordinator owns `FetchRejected`. | `domain-first-packaging#type-where-invariants-enforced`; Design for Replay, Rationale "Testing" |

## 3. Configuration and running

| Decision | Decided by |
|---|---|
| Flags: `--state-dir` (required), `--output-dir` (required), `--session-url` (default `https://api.fastmail.com/jmap/session`), `--listen` (default `127.0.0.1:8080`, used by `serve` only) and `--message-url` (see §7). The API token comes from the env var `MAILFEED_TOKEN`. A read-only Fastmail API token is enough. | Agent call. `--session-url` is what lets tests stand in for Fastmail (`testing__black-box-integration#real-inside-stub-outside`). |
| The state dir must not be inside the output dir. mailfeed refuses to start if it is, and names both paths in the error. | Owner Q1 (the output dir is public) |
| The web UI has no login, so it binds to localhost by default. | Agent call. This follows from Out of scope in §1. |

## 4. Storage: events first, files are projections

| Decision | Decided by |
|---|---|
| All state lives in one append-only JSON Lines file, `<state-dir>/events.jsonl`. Each line holds every event stored together in one write. Each line is fsynced before anything acts on it, and a cut-off last line is ignored when reading. | Design for Replay, Rationale "Small systems too"; `design-for-replay#act-only-after-stored` |
| Every file in the output dir is a **projection**: a pure function from all stored events to a set of `(path, bytes)`. Rendering never reads the clock. Each document's `<updated>` comes from the recording time of the newest event that affects it, so rebuilding gives byte-identical files. | Design for Replay, Rationale "Terms: Current state" |
| Every command (save, refresh, prune) ends by projecting from all events and writing each file whose bytes changed, via a temp file and rename in the same directory. Archive files are written before `feed.xml`, so the static server never serves a `prev-archive` link to a file that doesn't exist yet. | Agent call, following Design for Replay ("Replay"). The write order is mine. |
| **When a run stops halfway:** if it stops before the append, nothing happened and running it again redoes it. If it stops after the append but before projecting, the next command, or `mailfeed serve` at startup, projects again from the events. Nothing in the output dir is ever the only record. | Design for Replay; `design-for-replay#act-only-after-stored` |
| An email that has left Fastmail by the time we read its event again would be lost, so each event keeps the fields that build its entry (id, subject, sender, preview, receivedAt, mailbox id), never just the id. | Design for Replay, Rationale "Relying on another system" |
| **Single owner of `events.jsonl` and of the output dir:** the `mailfeed` coordinator, through a private log type and the projector. The CLI and the HTTP handlers only call `mailfeed.Save`, `mailfeed.Refresh` and `mailfeed.Prune`. The static server only reads files. | `boundary-communication#single-owner`, `#explicit-contract`, `#remove-back-doors` |
| A cron-run CLI and `serve` can run at the same time. Each command takes an exclusive `flock` on `<state-dir>/lock` for its whole run (read events, fetch, append, project). The lock belongs to the log: one collaborator, `log.Lock()` then `Append`. | `boundary-communication#find-shared-data` (two processes write the same file) |

## 5. Mailboxes and the page

| Decision | Decided by |
|---|---|
| `GET /` shows every mailbox as nested `<ol>` lists. Each `<li>` has a checkbox `name="mailbox" value="<mailbox id>"` and a label with the mailbox name. Children sit in an `<ol>` inside their parent's `<li>`. Siblings are ordered by JMAP `sortOrder`, then by name. A box is ticked when the folder is currently subscribed. One "Save" button posts the form. | Prompt (items 2 and 3); the ordering is an Agent call |
| Ticking a parent does not tick its children. Each checkbox is its own subscription. | Agent call: the prompt gives each folder its own checkbox |
| The page also has "Refresh" and "Prune" buttons. After any action the page shows a summary of the result: folders done, entries added, archives written, and emails rejected (see §8). | Owner Q3 |

## 6. Subscriptions and the read cursor (which clock decides "new")

| Decision | Decided by |
|---|---|
| **First tick of a folder:** one JMAP request fetches all unread emails in that folder (`Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged by `position`/`limit`, then `Email/get`) plus the newest `receivedAt` of **any** email in the folder (`sort receivedAt desc, limit 1`). One line is stored with `Subscribed{mailboxId, path, cursor}`, `Collected{entries}` and any `FetchRejected`. | Prompt (item 3); Owner Q4 |
| **Cursor:** each folder's cursor is a `receivedAt` from Fastmail, never our clock. A refresh asks for unread emails with `after: cursor`, which RFC 8621 defines as inclusive. Entries already recorded are skipped by email id. The new cursor is the newest `receivedAt` seen in that refresh's query. Using only the server's clock means clock skew between our machine and Fastmail cannot drop or repeat mail. | Agent call on "which clock decides". `utc-computation#convert-to-utc-on-entry`: we keep the source's time (`receivedAt`), converted to UTC when it is parsed. |
| An unread email moved into a folder with a `receivedAt` older than the cursor is not picked up. | Owner, after review: "no need to pick it up; the side effect is fine." |
| **Unticking** stores `Unsubscribed`. Refresh skips the folder. Its files stay in the output dir and keep being projected. | Owner Q5 |
| **Ticking again** stores `Resubscribed{mailboxId, cursor}`, with the cursor set to the folder's newest `receivedAt` at that moment. No new initial-archive is made and nothing is backfilled. | Owner Q5 |
| **Output path:** a folder's directory under the output dir copies its mailbox path from the root, for example `Newsletters/Tech/`. The path is pinned when the folder is first subscribed, so renaming the folder in Fastmail does not move a feed URL the reader follows. In each segment, `/`, `\`, `%` and a leading `.` are percent-encoded. A folder whose directory would collide with an existing feed file is refused, with both paths named. | Prompt (item 4); pinning and encoding are Agent calls |
| Saving with several new folders stores one line per folder after that folder's fetch. If one folder's fetch fails, that folder is reported and stays unticked, and the others are kept. | `failure-identity#step-4` (the owner acts on each folder) |

## 7. Feed documents

| Decision | Decided by |
|---|---|
| Each subscribed folder's directory holds `initial-archive.xml` (every unread email at first subscription), `feed.xml` and `archive-<ISO year>w<ISO week>.xml` files. | Prompt (items 5 and prune) |
| All links between documents are relative file names in the same directory, for example `<link rel="prev-archive" href="archive-2026w48.xml"/>`. | Owner Q1 |
| `feed.xml` starts empty, with `prev-archive` → `initial-archive.xml`. | Prompt (item 5) |
| Archive documents, `initial-archive.xml` included, carry `<fh:archive/>` (namespace `http://purl.org/syndication/history/1.0`) and `<link rel="current" href="feed.xml"/>`, as RFC 5005 requires for archive documents. | Agent call (RFC 5005) |
| Entry: `id` is `urn:mailfeed:<accountId>:email:<emailId>`. `title` is the subject, or `(no subject)` when the subject is empty. `author` is the first From address's name and email. `summary` is the JMAP `preview`. `updated` and `published` are `receivedAt`, written in UTC with `Z`. `link rel="alternate"` points to the message in Fastmail. Entries are ordered newest first. | Owner Q2; the UTC output is `utc-computation#local-time-only-for-people` |
| Feed `id` is `urn:mailfeed:<accountId>:mailbox:<mailboxId>`, with `:initial` or `:archive:<week>` added for archives. The title is the pinned mailbox path. | Agent call |
| Message link: built from `--message-url`, a template with `{accountId}`, `{mailboxId}`, `{threadId}` and `{emailId}`. Default: `https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`. | Agent call. **Open fact:** I couldn't confirm Fastmail's current URL shape. The owner will open one link after Story 2 and fix the default if it's wrong. Nothing else depends on it. |

## 8. Data from JMAP (scrub on entry)

| Decision | Decided by |
|---|---|
| `jmap` checks everything it uses before returning domain values. **Mailbox:** `id` non-empty; `name` non-empty; `parentId` null or the id of a mailbox in the same response; no parent cycles. **Email:** `id` non-empty; `threadId` non-empty; `receivedAt` a valid RFC 3339 instant, converted to UTC; `mailboxIds` contains the folder that was queried; `subject` and `preview` are strings (possibly empty); `from` is null or a list whose items have a valid `email`. All other fields are ignored. | `scrub-on-entry#step-2`, `#step-3`, `#step-5`, `#step-6`; `utc-computation#convert-to-utc-on-entry` |
| Invalid mailboxes reject the whole mailbox list, because the tree can't be built from part of it. The page lists each bad mailbox and its violations. | `scrub-on-entry#step-4` (default: reject the whole input) |
| **Invalid emails:** the valid ones are recorded and the invalid ones reported. Each rejected email is stored as `FetchRejected{mailboxId, emailId, violations}` in the same line, so the record shows what was skipped. A rejected email is not retried, because the cursor moves past it. Reports list at most 20 emails, with a count such as "3 of 412 emails rejected, all shown". | Owner Q8; `scrub-on-entry#step-4` (cap of 20) |
| A failure of the system rather than of the data (network, HTTP 5xx, 401) stops the operation for that folder, stores nothing for it, and reports only that failure. | `scrub-on-entry#step-4` |

## 9. Weeks, prune and the archive chain

| Decision | Decided by |
|---|---|
| Weeks are ISO 8601 weeks computed in **UTC**. The zone is a single constant in `archive`, so it can later become an input. Week numbers are zero-padded: `archive-2026w03.xml`. | Owner Q7 (UTC for now); `utc-computation#utc-unless-one-zone-matters`; padding is an Agent call so names sort |
| An entry's week is the UTC ISO week of its `receivedAt`. | Owner Q6 |
| **Prune rule:** `feed.xml` keeps only entries whose week equals the current UTC ISO week. Every other entry goes to the archive for its own week, which is created if it is missing and added to if it exists. Prune stores `Archived{mailboxId, week, emailIds}` for each week it fills. | Owner Q6 (a) |
| "Now" is read from the clock once per command, converted to UTC, and passed in. `archive.Plan(items, now)` is a pure function. | `time-in-tests#clock-in-coordination-only`; `utc-computation#convert-to-utc-on-entry`, `#compute-in-its-zone` |
| **Chain:** `initial-archive.xml` is always the oldest document and has no `prev-archive`. Week archives are chained oldest to newest: each one's `prev-archive` points to the next-older week archive, and the oldest week's points to `initial-archive.xml`. `feed.xml`'s `prev-archive` points to the newest week archive, or to `initial-archive.xml` when there is none. When a late entry creates an archive for a week older than the newest, it is inserted at its place in the chain. The projection recomputes every link, so the newer neighbour's `prev-archive` updates too. | Prompt (prune); Owner Q6 (a), "chained oldest to newest" |
| Prune covers every folder that has a feed, subscribed or not, so every `feed.xml` holds only the current week. Prune never contacts Fastmail. | Owner Q6 ("feed.xml holds only the current ISO week's items") |

## 10. Failures

| Decision | Decided by |
|---|---|
| **One failure identity:** `mailfeed.ErrBusy`, returned when another run holds the lock. The page answers 409 and says "another refresh, prune or save is running; try again". The CLI prints the same message and exits 1. | `failure-identity#step-1` (the caller handles it differently: it asks the user to retry) |
| No other failure gets an identity, because every caller only shows the failure and stops. Messages name what failed and the values involved, for example `refresh "Newsletters/Tech" (mailbox M123): Email/query: HTTP 503 from https://api.fastmail.com/jmap/api/`. `jmap` keeps the outside message but none of the outside error types. | `failure-identity#step-1`, `#step-3`, `#step-5` |
| Refresh reports each folder's failure on its own and carries on with the other folders. | `failure-identity#step-4` |
| CLI exit codes: 0 when every folder succeeded, including runs where some emails were rejected (those are printed to stderr, which cron mails). 1 when any folder failed or the run was busy. | Agent call. Rejected emails are an expected outcome under Owner Q8, and stderr output is enough for cron to mail the report. |
| Tests check identities and the facts in messages (ids, paths, URLs), never the wording. | `failure-identity#step-6` |

## 11. Testing

| Decision | Decided by |
|---|---|
| Your "E2E" tests are **black-box integration tests**: they stub everything outside the service (Fastmail), and mailfeed, its state dir and its output dir run for real. No test talks to real Fastmail, so there is no real end-to-end layer. The suite keeps your name, `e2e/`. Adopted layers: unit, black-box integration, and consumer-side JMAP checks. They are recorded in `.bjornstack/conventions.md`. | Prompt; `testing#layer-by-what-you-verify`; `testing__black-box-integration#real-inside-stub-outside` |
| **Fake JMAP** (the agent's choice, as the prompt allows): a small stateful Node HTTP server started by each Playwright test. It implements only what mailfeed uses: the session resource, `Mailbox/get`, `Email/query` (`inMailbox`, `notKeyword`, `after`, `sort receivedAt`, `position`/`limit`) and `Email/get`. It can answer with a set status code for a given method. Each test sets its own mailboxes and emails. Response shapes come from RFC 8620/8621 and use fictional data, with fixtures in `e2e/fixtures/`. | Prompt; `testing__black-box-integration#real-inside-stub-outside` |
| Each test starts its own fake, its own mailfeed process (`serve` on port 0, or a CLI run) and its own temp state and output dirs, so tests run in parallel. | `testing__black-box-integration#scope-data-per-test` |
| Tests enter only through the page, the CLI and the files in the output dir. They never write `events.jsonl` themselves. Test files are grouped by feature: `mailboxes.spec.ts`, `subscribe.spec.ts`, `refresh.spec.ts`, `prune.spec.ts`. | `testing__black-box-integration#enter-through-public-interface`, `#organize-by-feature` |
| Each feature boundary gets one happy-path and one unhappy-path test, listed per story. | `testing#budget-each-layer`; `testing__black-box-integration#one-happy-one-unhappy` |
| **Unit tests**, all pure computations with real values: `archive` (week of an instant, plan, chain, file names), `feed` (render a document; compare the whole parsed document with the expected one), `subscription` (Decide and Apply), the projector (events → files), segment encoding and the scrub rules. | `testing__unit#step-2`; `testing#push-tests-down` |
| **Coordinator tests** for `mailfeed.Save`, `Refresh` and `Prune` use test doubles for all four direct collaborators: the mail source (an interface `jmap.Client` satisfies), the log (lock + read + append), the output writer and the clock. Each gets N+1 tests. | `testing__unit#step-3` |
| `jmap` client tests run against an `httptest` server that serves the same fixture shapes. They are the consumer-side contract: they cover only the methods and fields mailfeed uses. | `testing__contract#step-2` |
| **Time:** week and prune decisions are unit-tested with `now` passed in. Black-box prune tests use emails received in 2020, which are always in a past week, and assert where they land, never what today's week is. | `time-in-tests#how-tests-get-times` (1.1 and 1.2), `#fixed-times-far-from-boundaries` |
| East/west cases for the week computation: `2026-11-30T00:30:00+02:00` is in `2026w48` (still Sunday in UTC). `2026-11-29T21:00:00-05:00` is in `2026w49` (already Monday in UTC). `2027-01-01T12:00:00Z` is in `2026w53`. `2027-01-04T00:00:00Z` is in `2027w01`. | `utc-computation#test-east-and-west` |
| `make test` runs the Go tests twice, with `TZ=Etc/GMT-2` (UTC+2) and `TZ=Etc/GMT+5` (UTC−5). Playwright has two projects that start mailfeed with those same two `TZ` values. | `utc-computation#run-tests-in-other-zones` |
| The shipped binary has no setting that overrides "now". | `time-in-tests#controlled-clock-as-collaborator` |

## 12. Slicing

| Decision | Decided by |
|---|---|
| **Slice 0 is needed**, because this is a new project with a build and run path the codebase has never had. It only proves `mailfeed serve` builds, starts and answers in a browser under Playwright. | `thin-vertical-slice#needs-slice-zero`, `#slice-zero-wires-only` |
| The business work has parts that are usable separately (listing, subscribing, each trigger of refresh and prune, unticking), so each part is its own **vertical** slice, the most wanted first. No cut was needed for reviewability. Story 2 is the largest (about 500 lines). Its storage can land as its own commit inside the slice. | `thin-vertical-slice#one-slice-not-split` (case 1), `#slice-one-useful-sooner` |
| Story 1 (seeing your folders as a tree) is the first thing you do, and you can see the result. | `thin-vertical-slice#slice-one-useful-sooner` |

---

# Stories

Every story's black-box tests run in both TZ projects. Every story's Go tests
pass under `make test`.

## Story 0 — Walking skeleton (slice 0)

**As** the owner, **I can** run `mailfeed serve` and open a page, so the build and run path is proven.

Acceptance criteria:
- Go module `mailfeed`. `go build ./cmd/mailfeed` produces `mailfeed`.
- `mailfeed serve --state-dir D --output-dir O [--listen ADDR]` serves `GET /`, a page with `<h1>mailfeed</h1>`. Startup fails with a message naming both paths if `D` is inside `O`, or if either flag is missing.
- `e2e/` holds a Playwright (TypeScript) project with two projects that set `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5` for the mailfeed process. A helper starts mailfeed on a free port with fresh temp dirs and stops it after the test.
- One test opens `/` and sees the heading.
- `make test` runs the Go tests under both TZ values. `make e2e` runs Playwright.
- `.bjornstack/conventions.md` records the adopted test layers as §11 describes.
- No JMAP, no events, no feeds.

## Story 1 — See my folders as a tree (vertical)

**As** the owner, **I see** all my Fastmail folders nested, each with an unticked checkbox.

Acceptance criteria:
- `jmap` package: fetches the session from `--session-url` with `Authorization: Bearer $MAILFEED_TOKEN`, finds the mail account from `primaryAccounts["urn:ietf:params:jmap:mail"]`, calls `Mailbox/get`, scrubs per §8 and returns `jmap.Mailbox{ID, Name, ParentID, SortOrder}`. A pure function builds the tree (§5 ordering).
- `GET /` renders nested `<ol>` with checkboxes per §5. None are ticked yet. A disabled Save button is fine.
- The fake JMAP server exists with the session, `Mailbox/get` and per-method forced status codes.
- Unit: tree building (nesting, ordering, a parent missing from the response, a cycle). Scrub violations, all reported per mailbox. `jmap` client tests against `httptest` fixtures, including a 401.
- Black-box happy: the fake has `Inbox`, `Newsletters` and `Newsletters/Tech`. The page shows `Tech` inside the `<ol>` within the `Newsletters` `<li>`, with checkboxes whose values are the mailbox ids.
- Black-box unhappy: the fake answers the session with 401. The page shows an error naming the session URL and status 401, and no checkboxes.

## Story 2 — Subscribe to a folder and get its first feed (vertical)

**As** the owner, **when I** tick a folder and save, **I get** `initial-archive.xml` with all its unread mail and an empty `feed.xml` that points to it.

Acceptance criteria:
- `POST /save` with the ticked mailbox ids calls `mailfeed.Save`. For each newly ticked folder it does the first-tick fetch (§6) and stores one line (§4). Afterwards the page shows the folder ticked and a summary.
- Event log per §4: JSON Lines, fsync, a cut-off last line ignored, and `flock` with `ErrBusy` (§10). The projector and atomic file writes follow §4, and `serve` projects at startup.
- Output per §6 and §7: `O/<encoded path>/initial-archive.xml` with one entry per valid unread email, and `feed.xml` with no entries, `prev-archive` → `initial-archive.xml`, and `<updated>` equal to the subscription event's recorded time.
- Paging: more unread emails than one `Email/query` page (use limit 50 in tests via the fake's response) are all fetched.
- Invalid emails are handled as §8 says (recorded and reported, capped at 20 with counts).
- Unit: `feed` rendering of both documents, compared as whole documents. Projector from events to files. `subscription.Decide` for first ticks. Segment encoding. Coordinator `Save` with N+1 tests (mail source, log, writer, clock).
- Black-box happy: tick `Newsletters/Tech`, which has 2 unread and 1 read email. `O/Newsletters/Tech/initial-archive.xml` has exactly the 2 unread entries, with subject, author, summary = preview, UTC `updated`, and a link built from the template. `feed.xml` has 0 entries and the relative `prev-archive`. Reloading shows the box ticked.
- Black-box unhappy: the fake answers `Email/get` with 503. The page names the folder and the 503. The box is not ticked after reload, `O/Newsletters/Tech/` does not exist, and saving again after the fake recovers succeeds.

## Story 3 — Refresh from the page (vertical)

**As** the owner, **when I** press Refresh, **new unread mail** in my subscribed folders appears in each `feed.xml`.

Acceptance criteria:
- `POST /refresh` calls `mailfeed.Refresh`. For each subscribed folder it queries unread mail `after: cursor`, skips ids already recorded, and stores `Collected`, `Checked{newCursor}` and any `FetchRejected` in one line per folder (§6). Then it projects.
- New entries go into `feed.xml`, newest first. Nothing else changes.
- A failure in one folder is reported and the other folders still refresh (§10).
- Unit: `subscription` cursor advance, de-duplication by id (an email at exactly the cursor time is not repeated), and coordinator `Refresh` with N+1 tests.
- Black-box happy: after story 2's setup, the fake gains one unread and one read email with later `receivedAt`. After Refresh, `feed.xml` has exactly the new unread entry. A second Refresh adds nothing.
- Black-box unhappy: two subscribed folders, and the fake answers `Email/query` for one with a JMAP `invalidArguments` method error, as when the mailbox was deleted. The page names that folder. The other folder's `feed.xml` gets its new entry.

## Story 4 — Refresh from cron (vertical)

**As** the owner, **I can** run `mailfeed refresh` from cron.

Acceptance criteria:
- `mailfeed refresh --state-dir D --output-dir O [--session-url U]` runs `mailfeed.Refresh` and prints a one-line summary per folder to stdout. Rejected emails and folder failures go to stderr. Exit codes follow §10.
- When `serve` holds the lock, the CLI prints the busy message and exits 1 without changing anything.
- Black-box happy (Playwright spawns the CLI): after subscribing through the page, a new unread email in the fake and a CLI run give exit 0 and `feed.xml` with the entry. Reloading the page shows the ticks unchanged.
- Black-box unhappy: `--session-url` points to a closed port. Exit 1, stderr names the URL, and every file in `O` is byte-identical to before.

## Story 5 — Prune from the page (vertical)

**As** the owner, **when I** press Prune, **past weeks' entries** move into weekly archives, and the chain stays readable from `feed.xml` back to `initial-archive.xml`.

Acceptance criteria:
- `POST /prune` calls `mailfeed.Prune`, which reads the clock once, converts it to UTC, runs `archive.Plan` for every folder with a feed (§9), stores `Archived` events in one line, and projects.
- Archive files and links follow §7 and §9 exactly. Late entries for an older week are inserted into the chain.
- Unit (`archive`, table-driven): the week of an instant, with the east/west and year-boundary cases in §11. Plan with `now` passed in: an entry in the current week stays, an entry from the previous week moves, and two past weeks give two archives. Chain links for 0, 1 and 3 archives and for an insertion in the middle. Zero-padded names. Coordinator `Prune` with N+1 tests.
- Black-box happy: the fake has unread emails received `2020-01-15T10:00:00Z` and `2020-02-20T10:00:00Z`, which arrive in `feed.xml` through a refresh after subscribing. After Prune, `archive-2020w03.xml` and `archive-2020w08.xml` exist with one entry each. `archive-2020w08.xml` → `archive-2020w03.xml` → `initial-archive.xml` through `prev-archive`, and `feed.xml` has no entries and `prev-archive` → `archive-2020w08.xml`. Pruning again changes no file.
- Black-box unhappy: while a refresh holds the lock (the fake delays its `Email/query` reply), pressing Prune gives 409 with the busy message, and no file changes.

## Story 6 — Prune from cron (vertical)

**As** the owner, **I can** run `mailfeed prune` from cron.

Acceptance criteria:
- `mailfeed prune --state-dir D --output-dir O` runs `mailfeed.Prune`, prints the archives written per folder, and exits per §10. It needs neither `MAILFEED_TOKEN` nor network access.
- Black-box happy: the same data as story 5, run through the CLI, gives exit 0 and the same files.
- Black-box unhappy: when another process holds the lock, the CLI exits 1 with the busy message and the files are unchanged.

## Story 7 — Untick and tick again (vertical)

**As** the owner, **I can** untick a folder to stop refreshing it, and tick it again later to carry on without a new initial archive.

Acceptance criteria:
- `mailfeed.Save` diffs the posted ids against current subscriptions. Removed folders store `Unsubscribed`. Folders subscribed before store `Resubscribed{cursor = newest receivedAt now}` (§6).
- Refresh skips unsubscribed folders. Their files stay, and prune still covers them (§9).
- Unit: `subscription.Decide` covers first tick, untick, re-tick and no change. `Apply` keeps the pinned path across a rename.
- Black-box happy: subscribe, untick, add an unread email to the fake, tick again and refresh. `feed.xml` does not contain that email, `initial-archive.xml` is byte-identical, and an unread email added after the re-tick appears on the next refresh.
- Black-box unhappy: on re-tick the fake answers `Email/query` with 503. The page names the folder, the box stays unticked, and a later refresh still skips the folder.
