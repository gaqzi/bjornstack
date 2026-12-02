# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds so newsletters can
be read in a feed reader. It is a Go program with three subcommands:
`serve` (the page for choosing folders), `refresh` and `prune` (both
run by cron).

Each choice below says what was **decided** and **by** whom:
- a strategy step, written `<strategy>#<step id>`;
- the owner's interview answer, written `owner: tN`;
- or a call on facts, with the facts given.

The owner can correct any call.

---

## 1. Purpose, users, scope

| # | Decided | By |
|---|---|---|
| 1.1 | **Purpose:** read newsletter folders from Fastmail in a feed reader. | owner: t1 |
| 1.2 | **Users:** one user, the owner. No login, and it runs locally. `serve` listens on `127.0.0.1:8080` by default (`--listen`). | owner: t2 |
| 1.3 | **Publishing:** mailfeed only writes the output dir. The owner syncs that dir to a static host. All links in feeds are absolute and built from `--base-url`. | owner: t1 |
| 1.4 | **Fastmail access is read-only.** mailfeed never marks, moves or changes anything in Fastmail. | owner: t2 |
| 1.5 | **Out of scope:** writing to Fastmail; serving the feeds; multiple users or accounts; following a mailbox rename (see 4.6); emails moved into a folder after it was checked (see 5.3); inline `cid:` images in email bodies. | owner: t2; 4.6 and 5.3 are calls |

## 2. Runtime and slice 0

| # | Decided | By |
|---|---|---|
| 2.1 | **One binary, `mailfeed`, with subcommands `serve`, `refresh` and `prune`.** cron runs `refresh` and `prune`. | owner: t4, t10 |
| 2.2 | **There is a slice 0** because this is a new project and its deploy path has never run. Slice 0 proves only that the binary builds, `serve` answers, and the Go and Playwright suites run against it. | thin-vertical-slice#needs-slice-zero, #slice-zero-wires-only |
| 2.3 | **Configuration:**<br>• `FASTMAIL_TOKEN` (environment variable): a Fastmail API token, sent as `Authorization: Bearer`.<br>• `--jmap-url` (default `https://api.fastmail.com/jmap/session`).<br>• `--output`: the output dir.<br>• `--state`: the state dir.<br>• `--base-url`: the public URL of the output dir.<br>• `--message-url`: link template, see 6.6.<br>Missing required settings fail at startup with a message naming the setting. | Call. Facts: Fastmail's JMAP takes API tokens as bearer tokens at that session URL. The fake server in tests is reached through `--jmap-url`, which is an ordinary setting and not a test override. |
| 2.4 | **The state dir is kept apart from the output dir.** | Call. Fact: the output dir is published (owner: t1), and the state dir must not be. |

## 3. Packages and names

| # | Decided | By |
|---|---|---|
| 3.1 | **Domain packages (Go module `mailfeed`):**<br>• `subscription`: which folders are selected, and how far each has been checked.<br>• `fastmail`: reads mailboxes and emails over JMAP and converts them into its own types.<br>• `feed`: entries, Atom documents, the archive chain and the pruning rule. | owner: t10; domain-first-packaging#identify-domains, #name-for-domain |
| 3.2 | **The root package `mailfeed` is the coordinating layer.** It holds the `Selector`, `Refresher` and `Pruner` coordinators, the `serve` page handler and `Run` (subcommand dispatch). `cmd/mailfeed/main.go` only calls `mailfeed.Run` with the real clock. | Call: domain-first-packaging#no-sibling-domain-imports (siblings talk through a coordinating layer); the name is the binary's (owner: t10) |
| 3.3 | **`subscription`, `fastmail` and `feed` never import each other.** `mailfeed` declares the small interfaces it needs from each one. It turns a `fastmail.Message` into a `feed.Entry` with a pure function, `mailfeed.entryFrom`. | domain-first-packaging#no-sibling-domain-imports; testing__unit#step-3 (5): pull the transformation out of the coordinator |
| 3.4 | **No JMAP wire types appear outside `fastmail`.** `fastmail` decodes JSON into private types and returns `fastmail.Mailbox`, `fastmail.Message` and `fastmail.Rejection`. | domain-first-packaging#wrap-external-at-boundary |
| 3.5 | **Export names extend the package name:**<br>• `subscription.Store`, `subscription.Folder`<br>• `feed.Store`, `feed.Entry`, `feed.Archive` (one archive document), `feed.Week`<br>• `fastmail.Client`, `fastmail.Mailbox`, `fastmail.Message` | domain-first-packaging#exports-extend-package-name; `feed.Archive` is from owner: t10 |
| 3.6 | **`fastmail/fastmailtest` holds a fake JMAP server.** It is a test helper, in the style of `net/http/httptest`. `cmd/fakejmap` is a test-only binary that serves it for Playwright and is never shipped. | Call: one fake shared by the Go tests and the browser tests, so the two cannot drift apart |

## 4. Data ownership and stored events

| # | Decided | By |
|---|---|---|
| 4.1 | **Stored events are the record.** The XML files are projections of them and can be rebuilt. | owner: t8; tenet design-for-replay |
| 4.2 | **Each domain owns its own log.** `subscription` owns `<state>/subscription.jsonl` and `feed` owns `<state>/feed.jsonl`. Nothing else reads or writes either file; every other part goes through the owning package's exported API. | boundary-communication#single-owner, #explicit-contract, #remove-back-doors |
| 4.3 | **Log format.** Each line is a JSON array of the events stored together in one write. Each line is fsynced before anything acts on it. A cut-off last line is ignored on reading. Files are only appended to. Event shapes may gain fields but never change old ones, so old lines stay readable. | design-for-replay ("Small systems too"); grow-dont-break |
| 4.4 | **`subscription` events:**<br>• `FolderSelected{mailboxId, path[], at}`<br>• `FolderDeselected{mailboxId, at}`<br>• `FolderChecked{mailboxId, upTo, at}`, where `upTo` is the latest Fastmail `receivedAt` seen in that folder.<br>`subscription` decides whether a folder was ever selected, and keeps `upTo` across deselection. | boundary-communication#single-owner; owner: t7 (a re-checked folder carries on) |
| 4.5 | **`feed` events, keyed by mailbox id:**<br>• `FeedStarted{mailboxId, path[], title, entries[], at}`<br>• `EntriesAdded{mailboxId, entries[], at}`<br>• `WeeksArchived{mailboxId, weeks[{isoYear, isoWeek, entryIds[]}], at}`<br>• `EntriesErased{mailboxId, entryIds[], reason, at}` (tombstone)<br>An entry stores: email id, thread id, title, author name and email, `receivedAt`, `addedAt`, HTML and the Fastmail link. `feed` owns de-duplication: `Add` drops entries whose email id the feed already has and returns how many it stored. | boundary-communication#single-owner; design-for-replay (tombstones from the start) |
| 4.6 | **A folder's path is fixed when it is first selected.** If the mailbox is later renamed in Fastmail, its files do not move. | Call. Fact: the feed reader subscribes by URL (owner: t1), and moving the files would break the subscription. |
| 4.7 | **Files are written by projection.** After storing its events, every command calls `feed.Store.Project()`. Project rebuilds every document from `feed.jsonl` and writes each one to a temp file in the same dir, then renames it into place. Output is deterministic: a document's `<updated>` is the `at` of the last event that changed it, so a document that has not changed is byte-identical and the sync copies nothing. | design-for-replay (current state kept by projectors); call: rename-in-place means the sync never copies half a file |
| 4.8 | **Only one writer at a time.** Every command takes an exclusive `flock` on `<state>/lock`. `serve` takes it for each save only. A process waits up to 60 s, then fails with a message naming the lock path. | Call. Fact: cron's `refresh` and `prune` can overlap with each other and with a save on the page. |
| 4.9 | **A run that stops halfway is repaired by the next run, with no extra handling:**<br>• **Save on the page:** stores `FolderSelected` first, then starts the feed. `refresh` starts any selected folder whose feed has not started (`feed.Store.Started(id)`).<br>• **`refresh`:** stores `EntriesAdded` and then `FolderChecked`. If it stops between the two, the next run fetches the same emails again, and `feed` drops them as duplicates.<br>• **`prune`:** a stop before `WeeksArchived` is stored changes nothing. A stop after it is fixed by the next projection. | design-for-replay (store before acting; reactions skip work already recorded) |
| 4.10 | **Deselected folders stop updating, and their files stay.** `refresh` and `prune` skip them, and projection still writes them (their content is unchanged). **Re-selecting a folder** stores `FolderSelected` only. Its feed already exists, so there is no initial fetch, and the next `refresh` carries on from the stored `upTo`. | owner: t7 |

## 5. Fastmail boundary

| # | Decided | By |
|---|---|---|
| 5.1 | **JMAP calls used, and no others:**<br>• the Session resource<br>• `Mailbox/get` (`id`, `name`, `parentId`, `sortOrder`)<br>• `Email/query` (`filter`: `inMailbox`, `notKeyword: "$seen"`, `after`; `sort`: `receivedAt`; paged with `position`/`limit`)<br>• `Email/get` (`id`, `threadId`, `subject`, `from`, `receivedAt`, `htmlBody`, `textBody`, `bodyValues` with `fetchHTMLBodyValues` and `fetchTextBodyValues`), in batches no larger than the session's `maxObjectsInGet`<br>The fake implements these per RFC 8620 and RFC 8621, and the `fastmail` tests check our expectations against those RFCs. | testing__contract#step-2 (cover only what we use; validate against the published spec) |
| 5.2 | **First selection.** It reads the folder's latest `receivedAt` across all emails, read or unread, and stores it as `upTo`. It then fetches every unread email (`notKeyword: $seen`). | owner prompt ("on first save … fetches all unread"); call: the checkpoint covers read mail too, so later refreshes do not pull old read mail |
| 5.3 | **What `refresh` fetches.** It fetches every email in the folder with `receivedAt` after `upTo`, read or unread. The boundary is included, and duplicates are dropped by `feed` (4.5). An email filed into the folder by a rule on delivery is caught. An old email moved in by hand later is not. | owner: t5; call. Fact: newsletters arrive by delivery (owner: t1). The checkpoint uses Fastmail's own clock, so our clock skew cannot drop mail. |
| 5.4 | **Mailbox checks on entry.**<br>• `id`: not empty, and unique.<br>• `name`: not empty; not `.` or `..`; contains no `/` or NUL.<br>• `parentId`: null or a listed id, with no cycles.<br>A mailbox that fails is not selectable, and neither are its descendants (reason: "parent `<id>` rejected"). The page lists them with every violation. | scrub-on-entry#step-3, #step-4; saving the valid ones follows owner: t9 |
| 5.5 | **Email checks on entry.**<br>• `id` and `threadId`: not empty.<br>• `receivedAt`: a valid UTCDate.<br>• At least one HTML or text body value.<br>`subject` and `from` may be empty. Other fields are dropped. Valid emails are saved and invalid ones are reported, with every violation for each email. At most 20 records are reported per folder, with a line like "N errors in M emails; first 20 shown". Rejected emails still move `upTo` forward, so they are reported once and not on every run. | scrub-on-entry#step-2 to #step-6; owner: t9 |
| 5.6 | **An operational failure is not a violation.** A refused connection, a 401 or a JMAP method error stops that folder's work at once. It is reported as one failure whose message names the URL or method, the status and the mailbox. | scrub-on-entry#step-4; failure-identity#step-3, #step-5 |
| 5.7 | **No failure identities.** Every caller only prints failures (CLI) or shows them (page); none handles one kind differently. `fastmail` keeps the outside message and adds what it was doing. | failure-identity#step-1, #step-3 |

## 6. Feeds

| # | Decided | By |
|---|---|---|
| 6.1 | **Layout.** `<output>/<seg1>/<seg2>/…/` mirrors the folder's mailbox path, using names as they are. Every selected folder gets `feed.xml` and `initial-archive.xml`, and later `archive-<ISO year>w<WW>.xml`. Ancestors that are not selected are plain directories. | owner prompt |
| 6.2 | **Week numbers are zero-padded in archive names** (`archive-2026w05.xml`). | Call. Facts: ISO 8601 writes weeks with two digits, and padded names sort in order. |
| 6.3 | **Archive links follow RFC 5005 (Feed Paging and Archiving), with absolute URLs.** A URL is `--base-url` + each path segment with `url.PathEscape` + the file name.<br>• `feed.xml`: `rel="self"`, plus `rel="prev-archive"` to the newest archive.<br>• Each archive: `<fh:archive/>`, `rel="self"`, `rel="current"` → `feed.xml`, and `rel="prev-archive"` to the next older archive.<br>• `initial-archive.xml` has no `prev-archive`. | owner prompt (chain shape) and owner: t1 (absolute links); call: RFC 5005 for the elements |
| 6.4 | **Ids are stable `urn:uuid` values.** A feed id is a UUIDv5 of `mailbox:<mailboxId>`, and every document in one folder shares it. An entry id is a UUIDv5 of `email:<emailId>`. | Call. Fact: these are valid Atom ids that do not change if `--base-url` changes. |
| 6.5 | **Entry content.**<br>• `title`: the subject, or `(no subject)` if empty.<br>• `author`: the first `from` address (name and email). The feed-level author is the mailbox name, which covers emails with no `from`.<br>• `published` and `updated`: `receivedAt`.<br>• `content type="html"`: the HTML body, or else the text body escaped inside `<pre>`.<br>Entries are listed newest first. | owner: t3 (full HTML body); call for the text-only fallback |
| 6.6 | **Each entry has `link rel="alternate"` to the email in Fastmail,** built from `--message-url`. The template accepts `{mailboxId}`, `{mailboxName}`, `{threadId}` and `{emailId}`. The default is `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}`. | owner: t3; call on the default, **which the owner should check against a URL copied from Fastmail** |
| 6.7 | **Initial archive.** `initial-archive.xml` holds every unread email at first selection, even if there are none. `feed.xml` starts empty with `prev-archive` → `initial-archive.xml`. Entries in the initial archive are never pruned. | owner prompt |

## 7. Time

| # | Decided | By |
|---|---|---|
| 7.1 | **Week boundaries use UTC.** No single zone's clock is the point (the owner left zones to the guidance), so ISO weeks and the "start of the current week" are worked out in UTC. Written once here, as the strategy asks. | utc-computation#utc-unless-one-zone-matters; owner: "leave zone to the guidance" |
| 7.2 | **Two instants are kept per entry.**<br>• `receivedAt`: when the email reached Fastmail. Used as Atom `published`/`updated` and as the refresh checkpoint.<br>• `addedAt`: our clock when the entry was stored. Used only for pruning.<br>Both are converted to UTC where they enter. The sender's `Date` offset is not kept, because nobody reads it. | utc-computation#convert-to-utc-on-entry, #keep-offset-people-read; owner: t6 (prune by time added) |
| 7.3 | **Prune rule.** A pure computation, `feed.Prune(entries, now)`:<br>• It takes the entries in `feed.xml` with `addedAt` before Monday 00:00 UTC of `now`'s ISO week.<br>• It groups them by the ISO week of `addedAt` and returns one `feed.Archive` per week, oldest first.<br>• The oldest new archive's `prev-archive` is the feed's current `prev-archive`. Each later one points to the one before it, and `feed.xml` points to the newest.<br>A week already archived for that feed is never written again. If entries fall in such a week, `prune` fails loudly with the folder, the week and the entry ids. | owner: t6; time-in-tests#clock-in-coordination-only |
| 7.4 | **The clock is read once per command, or once per save in `serve`, by the coordinator.** Coordinators receive it as a collaborator, and computations receive `now` as an argument. The shipped binary passes `time.Now().UTC()`, and nothing shipped reads a test setting for the time. | time-in-tests#clock-in-coordination-only, #controlled-clock-as-collaborator |
| 7.5 | **XML output is RFC 3339 UTC (`Z`).** Feed readers localise it for the person reading. | utc-computation#local-time-only-for-people |

## 8. Testing

| # | Decided | By |
|---|---|---|
| 8.1 | **Layers adopted** (recorded in `.bjornstack/conventions.md`): unit, black-box integration (Playwright), and consumer-side contract (`fastmail` against the fake, checked against RFC 8620/8621). **End-to-end with real Fastmail is not adopted.** The owner's "E2E" Playwright tests are black-box integration tests in the guidance's terms: everything outside the service is stubbed. | testing#layer-by-what-you-verify; owner prompt ("MUST NOT hit Fastmail") |
| 8.2 | **Playwright runs Playwright Test in TypeScript, in `e2e/`.** | Call. Fact: it is the maintained official runner; the Go port is a community project. |
| 8.3 | **Stubbing approach.** `cmd/fakejmap` serves a scenario JSON file (mailboxes and emails with keywords and `receivedAt`) and implements only the calls in 5.1. It can also be told to answer 401, or to fail a named method for a named mailbox. Fixtures are made by hand in Fastmail's shape, so none of the owner's email enters the repo. | testing__black-box-integration#real-inside-stub-outside; owner prompt (tool choice left to us) |
| 8.4 | **Each Playwright test gets its own setup:** a fake JMAP on a free port, its own temp `--output` and `--state`, and its own `mailfeed serve`. Tests run in parallel. | testing__black-box-integration#scope-data-per-test |
| 8.5 | **Browser tests use only public interfaces:** the page, the `mailfeed refresh`/`prune` commands run as child processes (checking stdout, stderr and exit code), and the files in `--output`, parsed as XML. They never read or write `<state>`. | testing__black-box-integration#enter-through-public-interface |
| 8.6 | **Black-box budget: one happy path and one unhappy path per boundary,** with the unhappy case chosen by blast radius (listed in each story). | testing#budget-each-layer; testing__black-box-integration#one-happy-one-unhappy |
| 8.7 | **Time in browser tests.** Prune is behaviour that unfolds over time (entries age between refresh and prune), so its browser test uses a controlled clock. `e2e/cmd/mailfeed-testclock` is a test-only build that calls `mailfeed.Run` with a clock read from a file the test writes. It is never shipped. All other browser tests use the shipped binary. Fixed times are Wednesdays at 12:00 UTC in 2019, far from any week boundary. | time-in-tests#how-tests-get-times (case 3), #controlled-clock-as-collaborator, #fixed-times-far-from-boundaries |
| 8.8 | **Unit-test split.** `feed.Prune`, ISO week naming, Atom rendering, projection from events, `entryFrom` and the scrub functions are computations. They are tested with real values and no doubles, using table tests where cases share a code path. `Selector`, `Refresher` and `Pruner` are coordinators: every collaborator is a double, with N+1 tests each. | testing__unit#step-2, #step-3; parameterized-test-structure |
| 8.9 | **Zone tests.** The week computation has cases east and west of UTC that fall on different dates:<br>• `2026-03-02T00:30+02:00` is in week 2026w09, still Sunday in UTC.<br>• `2026-03-01T21:00-05:00` is in week 2026w10, already Monday in UTC.<br>• `2027-01-02T12:00Z` is in `2026w53`.<br>`make test` runs `go test ./...` and Playwright twice, with `TZ=Etc/GMT-2` (UTC+2) and `TZ=Etc/GMT+5` (UTC−5). In POSIX `Etc` names the sign is inverted. | utc-computation#test-east-and-west, #run-tests-in-other-zones |
| 8.10 | **No compliance suite.** The only stateful double, the fake JMAP, has no second implementation we may run: real Fastmail is off limits in tests. | compliance-test-suites (skip condition) |

## 9. How the work is cut

| # | Decided | By |
|---|---|---|
| 9.1 | **Slice 0** for the new project (see 2.2). | thin-vertical-slice#needs-slice-zero |
| 9.2 | **Select, refresh and prune are separate vertical slices.** Each has its own trigger and can be used apart from the others, so this is case 1. Selection comes first because the others need it. | thin-vertical-slice#one-slice-not-split (case 1) |
| 9.3 | **Selection is split into "choose folders" (slice 1) and "receive the first feeds" (slice 2).** Together they are well over ~500 lines: JMAP mailbox and email reading with scrubbing, two logs, Atom rendering and the fake. This cut follows what the user does: choose, then receive. Slice 2 may still land as two changes inside the slice (email fetching, then feed). | thin-vertical-slice#one-slice-not-split (case 2), #slice-one-useful-sooner |
| 9.4 | **Slice 5 (erase) comes from the guidance, not the request.** It is the tombstone that design-for-replay wants built from the start. The owner may drop it. | tenet design-for-replay |

---

# Stories

## Slice 0: mailfeed builds, serves and is tested (slice 0)

**As** the owner **I can** run `mailfeed serve` and see a page, and the
test suites run against it.

Acceptance criteria:
- [ ] The Go module `mailfeed` has `cmd/mailfeed/main.go`, which calls `mailfeed.Run(ctx, args, stdout, stderr, clock)`. `mailfeed serve --listen 127.0.0.1:PORT` answers `GET /healthz` with `200 ok` and `GET /` with an HTML page titled `mailfeed`.
- [ ] An unknown subcommand prints usage to stderr and exits with 2.
- [ ] `e2e/` holds a Playwright Test (TypeScript) project. One test builds the binary, starts `serve` on a free port, opens `/` and sees the title `mailfeed`.
- [ ] `make test` runs `go test ./...` and the Playwright suite under `TZ=Etc/GMT-2` and again under `TZ=Etc/GMT+5`.
- [ ] `.bjornstack/conventions.md` records the adopted test layers from 8.1 and the scrub reporting cap of 20.
- [ ] No business logic: no JMAP, no logs and no feeds.

## Slice 1: choose folders (vertical)

**As** the owner **I can** open the page, see my Fastmail folders
nested with checkboxes, and save which ones I want. My choice is still
there after a restart.

Acceptance criteria:
- [ ] **`fastmail.Client`** fetches the session from `--jmap-url` with `FASTMAIL_TOKEN` and calls `Mailbox/get`. It returns `[]fastmail.Mailbox{ID, Name, ParentID, SortOrder}` plus `[]fastmail.Rejection` per 5.4.
- [ ] **`fastmail/fastmailtest`** provides the fake (Session and `Mailbox/get`, with a 401 mode). `cmd/fakejmap` serves it with `--scenario file.json --port N`.
- [ ] **`fastmail` tests** run against the fake. Mailbox scrub table tests cover each 5.4 rule, including a rejected parent taking its descendants with it. Every violation is named.
- [ ] **`GET /` renders the folder tree.** Top-level mailboxes are in an `<ol>`. Each mailbox is an `<li>` holding `<label><input type="checkbox" name="mailbox" value="<id>"> <name></label>`, and its children are in a nested `<ol>` inside that `<li>`. Siblings are ordered by `sortOrder`, then name. Selected folders are checked. Rejected mailboxes are listed below the tree with their violations and have no checkbox.
- [ ] **`POST /`** with the checked ids compares them to the current selection and stores `FolderSelected` (with the path at that moment) and `FolderDeselected` events. It stores them in one line of `<state>/subscription.jsonl` under the lock (4.8), then redirects with 303 to `/`, which shows "Saved".
- [ ] **`subscription.Store`** rebuilds the selection from its log at startup. A cut-off last line is ignored. Unit tests use a temp dir and cover: select, deselect, reselect, cut-off line, and "ever selected".
- [ ] **Playwright happy path:** a scenario with `Newsletters` > `Tech` and `Newsletters` > `Food`, plus `Inbox`. The test checks that the nested `<ol>` structure matches. It checks `Tech`, saves, restarts `serve` with the same `--state`, and checks that `Tech` is still checked and the others are not.
- [ ] **Playwright unhappy path:** the fake answers 401. The page shows an error naming the session URL and status 401, with status 502, and no selection is stored.

## Slice 2: the first selection creates the folder's feeds (vertical)

**As** the owner **when I** select a folder for the first time and
save, its directory appears in the output dir with `initial-archive.xml`
(all its unread emails) and an empty `feed.xml` that points to it. The
page shows the feed URL I subscribe to.

Acceptance criteria:
- [ ] **`fastmail.Client` gains** `Latest(mailboxID) (time, bool)`, `Unread(mailboxID)` and `Since(mailboxID, after)` per 5.1–5.3. They page through `Email/query` and batch `Email/get` by `maxObjectsInGet`. They return `[]fastmail.Message` plus rejections per 5.5, and an operational failure per 5.6. The fake supports these calls, including the `after`, `notKeyword` and paging behaviour.
- [ ] **`feed.Store`** (constructed with `--state`, `--output` and `--base-url`):
  - `Start(now, mailboxID, path, title, entries)` stores `FeedStarted`.
  - `Started(id)` reports whether a feed exists.
  - `Project()` writes the documents per 4.7, 6.1, 6.3–6.5 and 6.7.
- [ ] **`mailfeed.entryFrom(msg, mailbox)`** builds a `feed.Entry` with the link from `--message-url` (6.6). It is table-tested, including the text-only fallback and an empty subject.
- [ ] **`mailfeed.Selector`** handles a save:
  - It stores the selection events.
  - For each folder selected for the first time ever, it stores `FolderChecked{upTo: Latest}`, then fetches `Unread` and calls `feed.Start` and `Project`.
  - A folder selected again stores only `FolderSelected` (4.10).
  - Collaborators: mailbox source, subscription, feed and clock, each a double. N+1 unit tests.
- [ ] **After a save,** the page shows each newly started folder as "`<path>`: N unread", lists rejected emails with their violations (5.5), and shows the `feed.xml` URL beside every selected folder.
- [ ] **Rendering unit tests** compare whole documents for: an empty `feed.xml` with `prev-archive`, and `initial-archive.xml` with `fh:archive`, `current`, two entries (newest first), escaped HTML, and a path segment with a space percent-escaped in its URLs.
- [ ] **Projection is deterministic:** running `Project()` twice produces byte-identical files.
- [ ] **Playwright happy path:** `Newsletters/Tech` has 2 unread and 1 read emails. After selecting and saving:
  - `<output>/Newsletters/Tech/initial-archive.xml` holds exactly the 2 unread entries, with title, author, `published`, HTML content and the alternate link.
  - `feed.xml` has no entries, and its `prev-archive` is `<base-url>/Newsletters/Tech/initial-archive.xml`.
  - `<output>/Newsletters/` holds no feed files.
  - Deselecting, saving, re-selecting and saving leaves both files byte-identical.
- [ ] **Playwright unhappy path:** one of 3 unread emails has no body. `initial-archive.xml` holds the other 2, and the page names the rejected email id and its violation.

## Slice 3: refresh (vertical)

**As** the owner, **when cron runs** `mailfeed refresh`, emails that
arrived in my selected folders since the last check appear in their
`feed.xml`.

Acceptance criteria:
- [ ] **`mailfeed refresh`** takes the lock and reads the clock once. For each selected folder:
  - If its feed has not started, it starts it (4.9).
  - Otherwise it calls `Since(upTo)`, then `feed.Add` (which drops known ids), then stores `FolderChecked{upTo: max(upTo, latest receivedAt fetched, rejected included)}`.
  - Finally it runs `Project()` once.
- [ ] **Deselected folders are skipped.**
- [ ] **stdout** has one line per folder, `<path>: N new`.
- [ ] **Failures:** a folder's operational failure, or its rejected emails, go to stderr naming the folder (5.5, 5.6). The other folders still go through. The exit code is 1 if any folder failed or had rejections, and 0 otherwise.
- [ ] **`mailfeed.Refresher`** has N+1 unit tests with doubles for the source, subscription, feed and clock.
- [ ] **`feed.Add`** unit tests cover dropping duplicates and new entries appearing at the top of `feed.xml`.
- [ ] **Playwright happy path:**
  - Select `Tech` (2 unread).
  - Add 2 emails to the fake's scenario with later `receivedAt`, one of them already read.
  - Run `refresh`. `feed.xml` holds both new entries, `initial-archive.xml` is unchanged, the exit code is 0 and stdout says `Newsletters/Tech: 2 new`.
  - Run `refresh` again. `feed.xml` is byte-identical and stdout says `0 new`.
- [ ] **Playwright unhappy path:** `Tech` and `Food` are selected, and the fake fails `Email/query` for `Food`. `Tech` still gets its new entries. stderr names `Food` and the failed method, and the exit code is 1.

## Slice 4: prune into weekly archives (vertical)

**As** the owner, **when cron runs** `mailfeed prune`, entries from
earlier weeks move out of `feed.xml` into
`archive-<ISO year>w<WW>.xml` files. `feed.xml` holds only the current
week, and the `prev-archive` chain reaches back to
`initial-archive.xml`.

Acceptance criteria:
- [ ] **`feed.Prune(entries, now) []feed.Archive`** follows 7.3. It is table-tested with no clock:
  - entries across two past weeks, plus one in the current week;
  - an entry exactly at Monday 00:00 UTC (stays) and 1 ns before it (archived);
  - the east/west cases and the `2026w53` case from 8.9;
  - no past entries, which gives no archives.
- [ ] **Chain computation** is unit-tested: given the current `prev-archive` and the new weeks, it produces the links in 7.3.
- [ ] **`mailfeed prune`:**
  - It takes the lock and reads the clock once.
  - For each selected folder, it stores one `WeeksArchived` event covering all of that folder's weeks.
  - It runs `Project()`, which writes the archives and rewrites `feed.xml`.
  - stdout lists each archive written.
  - An already-archived week fails per 7.3, with exit code 1.
- [ ] **`mailfeed.Pruner`** has N+1 unit tests with doubles.
- [ ] **Playwright happy path** (with `mailfeed-testclock`, 8.7):
  - Select `Tech` at `2019-01-02T12:00Z`.
  - Refresh with 1 new email at `2019-01-09T12:00Z` and 1 at `2019-01-16T12:00Z`.
  - Prune at `2019-01-23T12:00Z`. The result:
    - `archive-2019w02.xml` holds the first email, and its `prev-archive` is `initial-archive.xml`.
    - `archive-2019w03.xml` holds the second email, and its `prev-archive` is `archive-2019w02.xml`.
    - `feed.xml` has no entries, and its `prev-archive` is `archive-2019w03.xml`.
    - Every archive has `fh:archive` and `rel="current"` pointing to `feed.xml`.
- [ ] **Playwright unhappy path:** running `prune` a second time at the same instant writes no new files, leaves every file byte-identical and exits 0. (Blast radius: archiving twice would duplicate or lose entries.)

## Slice 5: erase an entry (vertical, from the guidance; the owner may drop it)

**As** the owner **I can** run
`mailfeed erase --mailbox <id> --email <emailId> --reason "<text>"` to
remove an entry from every published file and from the stored log.

Acceptance criteria:
- [ ] **The command stores `EntriesErased`.** It then rewrites `feed.jsonl` without the named entries' content, keeping the tombstone, and does this under the lock with a temp file and rename. Then it projects.
- [ ] **Unknown mailbox or email ids** fail with a message naming them, and the exit code is 1.
- [ ] **Unit tests:** projecting with the tombstone gives documents without the entry, and replaying the rewritten log gives the same documents.
- [ ] **Playwright:**
  - Happy path: after `erase`, the entry is gone from whichever file held it.
  - Unhappy path: erasing an unknown email id leaves every file byte-identical.
