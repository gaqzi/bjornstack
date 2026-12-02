# mailfeed — design and stories

mailfeed turns chosen Fastmail folders into Atom feeds, so their unread
mail can be read in a feed reader.

Every choice below says who decided it:

- **Owner (tN)** means the owner's answer to question N in the design
  interview.
- **Call** means the strategy step that settles it, cited as
  `<strategy>#<step id>`, or the facts that settle it. The owner may
  correct any call.

---

## 1. What it is for, who uses it, what is out of scope

| # | Decision | Decided by |
|---|----------|-----------|
| 1.1 | **Purpose:** read the unread mail of chosen Fastmail folders in a feed reader. Each entry carries the full email body as HTML. | Owner (t3) |
| 1.2 | **Users:** one person, the owner. The checkbox page is reached on localhost or the LAN. Login is out of scope. The page listens on `127.0.0.1:8080` by default, and `--listen` changes it. | Owner (t2) |
| 1.3 | **Publishing:** mailfeed only writes files. A separate web server publishes the output directory. mailfeed serves no feed files. | Owner (t1) |
| 1.4 | **Triggers:** refresh and prune run from CLI subcommands, which the owner schedules with cron, and from buttons on the page. There is no timer inside the service. | Owner (t4) |
| 1.5 | **Out of scope:** login on the page; serving feed files; inline images and attachments; changing anything in Fastmail (mailfeed never marks mail as read); cleaning email HTML (the feed reader cleans what it shows). | Owner (t2, t1). The last three are calls: nothing in the brief asks for them. |

## 2. Delivery shape

| # | Decision | Decided by |
|---|----------|-----------|
| 2.1 | **A slice 0 is needed.** This is a new project, so it is a deploy path the codebase has never run, and Playwright is a runtime the codebase has never run. Slice 0 builds the binary, serves a placeholder page, and shows a Playwright test loading that page. It does no business work. | Call: `thin-vertical-slice#needs-slice-zero`, `thin-vertical-slice#slice-zero-wires-only` |
| 2.2 | **No feature flags.** Nobody uses the program yet, and every capability is a new command or button that the owner chooses to use. | Call: `flag-your-changes#step-1` |
| 2.3 | **How the work is cut into slices.** Each trigger (refresh from the CLI, refresh from a button, prune from the CLI, prune from a button) can be used on its own, so each is its own vertical slice (case 1). Choosing folders and creating their first feeds is too big to review as one story, so it is cut along what the user does: see the mailboxes, save a selection, get the folder's first feed (case 2). Section 9 lists the slices. | Call: `thin-vertical-slice#one-slice-not-split`, `thin-vertical-slice#slice-one-useful-sooner` |
| 2.4 | **Order of the triggers.** Refresh from the CLI comes before the refresh button, and prune from the CLI before the prune button, because cron is the path used every day. | Call: "the most wanted part first" (`thin-vertical-slice#one-slice-not-split` case 1), with cron judged most wanted from t4. The owner may reorder. |

## 3. Parts and names

The Go module and binary are named `mailfeed`. Domain packages live under
`internal/`, because no outside consumer exists
(`intentionally-public#step-1`).

| Part | Owns | Decided by |
|------|------|-----------|
| `internal/mail` | Mailboxes and messages as this app sees them. JMAP and Fastmail are hidden inside it: no JMAP type appears in its exports. Its exports describe reading: list the mailbox tree, and get a mailbox's unread messages. It exports `mail.Mailbox` and `mail.Message`. | Name: Owner (t9). Wrapping: Call, `domain-first-packaging#wrap-external-at-boundary`, `domain-first-packaging#exports-extend-package-name` |
| `internal/feed` | Atom documents for one folder and the archive chain: the initial archive, `feed.xml`, and the weekly archives. It is the only code that reads or writes those files. | Name and one package: Owner (t9) |
| `internal/subscription` | The owner's saved choices and the facts kept for each folder: whether it is checked, whether its first save is done, its directory, and which email ids have been fed. | Owner (t9) |
| `internal/syndication` | The coordinator. It runs first save, refresh and prune by calling `mail`, `subscription` and `feed` through interfaces it declares itself. | Name: Owner (t9). Coordinator role: Call, `domain-first-packaging#no-sibling-domain-imports`, `testing__outside-in-loop#step-2` |
| `cmd/mailfeed` | The entry point. It holds the subcommands `serve`, `refresh` and `prune`, plus the page's HTTP handlers and templates. It reads flags, the token and the clock, then calls `syndication`. There is no separate `web` or `http` package. | Call: `domain-first-packaging#identify-domains`. A package named for its technical role says nothing about the domain, and the handlers only translate requests into calls to `syndication`. |

No sibling domain package imports another (`mail`, `feed` and
`subscription` never import each other). Only `syndication` and
`cmd/mailfeed` import more than one of them.
Decided by: Call, `domain-first-packaging#no-sibling-domain-imports`.

## 4. Who owns which data

| # | Data | Owner and contract | Decided by |
|---|------|--------------------|-----------|
| 4.1 | Mailbox tree, messages, read state | Fastmail owns them. `mail` only reads them. | Call: `boundary-communication#single-owner` |
| 4.2 | Checked folders and the facts kept for each folder | `subscription` owns them. They are stored in a state directory (`--state-dir`) that is **not** inside the output directory. The output directory is published by a web server (t1), and fed ids and selections are not for publishing. | Call: `boundary-communication#single-owner`, from t1 |
| 4.3 | Feed files in the output directory | `feed` owns them. Nothing else parses or writes Atom. | Call: `boundary-communication#single-owner`, `boundary-communication#remove-back-doors` |
| 4.4 | "Has this email been fed?" | `subscription` is the source of truth: it keeps a set of fed email ids for each folder. As a guard for a run that stops halfway, `feed` skips an entry whose id is already in `feed.xml` (see 7.2). The two do not compete: `subscription` decides what to fetch, and `feed` only refuses to write the same entry twice into one document. | Call: `boundary-communication#single-owner`, from t5 |
| 4.5 | A folder's directory | `subscription` fixes it at the folder's first save and keeps it under the folder's mailbox id. Renaming the mailbox in Fastmail later does not move the directory, because the owner's feed reader subscribes to URLs on the published directory, and those must not change. | Call, from t1 |
| 4.6 | Fastmail API token | Read from the environment variable `FASTMAIL_API_TOKEN` by `cmd/mailfeed`. It is never logged, never written to a file, and never shown on the page. The JMAP session URL defaults to `https://api.fastmail.com/jmap/session` and can be changed with `--jmap-session-url`. | Call: nothing in the brief says otherwise. The owner may correct it. |

## 5. What the rules mean

| # | Decision | Decided by |
|---|----------|-----------|
| 5.1 | **One feed per folder.** Each checked folder gets its own `initial-archive.xml`, `feed.xml` and `archive-*.xml`, in its own directory. | Call, from the brief: the folder structure mirrors the selected mailboxes, and the first save is per folder. |
| 5.2 | **Directory layout.** The output tree mirrors the mailbox tree by name. For example, `Newsletters/Tech` writes to `<output>/Newsletters/Tech/`. If a parent and its child are both checked, the parent's files sit in `Newsletters/` and the child's in `Newsletters/Tech/`. If a child is checked and its parent is not, the parent's directory still exists but holds no feed files. A `/` in a mailbox name becomes `-`. A first save fails for that folder, and only that folder, if its name is `.` or `..`, or if it maps to the same directory as a sibling that has already been saved. The message names the mailbox and the clashing directory. | Mirroring: brief. Name mapping and failures: Call, `scrub-on-entry#step-3`, `failure-identity#step-5` |
| 5.3 | **Order on the page.** Mailboxes are shown in Fastmail's own order: `sortOrder`, then name. | Call: the page should look like what the owner sees in Fastmail. |
| 5.4 | **First save.** When a folder is checked and saved for the first time ever, all of its unread mail goes into `initial-archive.xml`. `feed.xml` is written empty, with `prev-archive` pointing to `initial-archive.xml`. Every email written is recorded as fed. The first save runs while the save request waits, and the page then shows the result for each folder, including the path of `feed.xml` relative to the output directory. | Brief. Waiting and showing results: Call, from t2 (one user on localhost or LAN, so a slow save harms no one else). |
| 5.5 | **Unchecking and re-checking.** Unchecking a folder means refresh and prune skip it, and its files stay. Checking it again resumes: there is no new initial archive, and the next refresh adds unread mail that has not been fed yet. | Owner (t7) |
| 5.6 | **What refresh adds.** For each checked folder whose first save is done, refresh adds every unread email in the folder whose id has never been fed. This catches mail moved into the folder later, and never adds the same email twice. | Owner (t5) |
| 5.7 | **Prune.** Prune works by ISO week. `feed.xml` keeps only entries from the current ISO week. Each earlier ISO week that has entries is moved into its own `archive-<ISO year>w<ISO week>.xml`, oldest week first. Each new archive takes `feed.xml`'s current `prev-archive`, and `feed.xml`'s `prev-archive` then points to the new archive. A week with no entries gets no file. Running prune again in the same week changes nothing. | Owner (t6), and the brief for the chain |
| 5.8 | **Week numbers are zero-padded,** for example `archive-2026w05.xml`, so the files sort in order. | Call, a naming detail the brief leaves open. The owner may correct it. |
| 5.9 | **An entry's week is the week it entered the feed,** not the week the email was received. Feed readers poll only `feed.xml`. If entries were grouped by received time, an email moved into a folder late could go straight into an archive and never be seen. | Call, from t5 and t6 and how feed readers behave (RFC 5005 archives are rarely walked) |
| 5.10 | **Malformed emails in a batch.** Valid emails are added. Each bad email is reported by id and the field at fault, and is **not** recorded as fed, so the next run tries it again. | Owner (t10) |
| 5.11 | **A malformed mailbox list** (an empty id or name, a `parentId` pointing to no mailbox in the list, or a parent cycle) is rejected as a whole. Nothing is saved from it. The page shows every violation, naming the mailbox id and the field. A tree with a broken parent link cannot be drawn correctly. | Call: `scrub-on-entry#step-4` (a rejection covers the whole input by default, and here nothing is saved anyway) |

## 6. Feed content and Atom shape

| # | Decision | Decided by |
|---|----------|-----------|
| 6.1 | **Every document of one folder shares one `atom:id`,** `urn:mailfeed:mailbox:<mailbox id>`, and one title, the mailbox path such as `Newsletters / Tech`. RFC 5005 treats `feed.xml` and its archives as one logical feed. | Call, from RFC 5005 |
| 6.2 | **Entry fields:** <br>• `id` is `urn:mailfeed:email:<email id>`. <br>• `title` is the subject, or `(no subject)`. <br>• `author` is the sender's name and address. A sender with no name uses the address alone, and an email with no sender uses the feed-level author `mailfeed`. <br>• `published` is Fastmail's `receivedAt`. <br>• `updated` is when the entry entered the feed (see 5.9). <br>• `content type="html"` holds the HTML body. A text-only email has its text HTML-escaped inside `<pre>`, and an email with no body has empty content. | Full body: Owner (t3). Field mapping: Call, from the Atom rules (RFC 4287) |
| 6.3 | **Links are relative** (`href="initial-archive.xml"`), because all of a folder's files sit in one directory. `feed.xml` carries `rel="prev-archive"`. Each archive carries `<fh:archive/>`, `rel="current" href="feed.xml"`, and `rel="prev-archive"`, except `initial-archive.xml`, which ends the chain and has no `prev-archive`. | Relative: Owner (t1). Archive markers: Call, from RFC 5005 |
| 6.4 | **Entries are listed newest first,** by `updated` and then `published`. | Call: the usual Atom order, so readers need not re-sort |

## 7. Failure, runs that stop halfway, concurrency

| # | Decision | Decided by |
|---|----------|-----------|
| 7.1 | **No file is ever half-written.** Each write of a feed file or the state file leaves it either fully old or fully new. | Call, from t1: a web server may publish a file at any moment. |
| 7.2 | **Order of writes, and how a stopped run recovers:** <br>• **First save:** write `initial-archive.xml`, then `feed.xml`, then record the first save as done along with the fed ids. If the run stops before the record, the next save redoes the first save. `feed.xml` was empty, so nothing is lost. <br>• **Refresh:** write `feed.xml`, then record the fed ids. If the run stops between the two, the next refresh fetches those emails again, and `feed` skips the ids already in `feed.xml`. <br>• **Prune**, one week at a time, oldest first: write the archive, then rewrite `feed.xml`. An archive's contents depend only on the state of `feed.xml`, so a re-run after a stop writes the same archive again and carries on. If `feed.xml` holds entries for a week whose archive is already in its chain (possible only if the clock went backwards), prune fails loudly for that folder, naming the folder and the week, and changes nothing. | Call: the skill asks "what happens when a run stops halfway". The rules follow from 4.4 and 5.7. |
| 7.3 | **Only one run at a time.** Save, refresh and prune, whether from the page or the CLI, each hold one lock in the state directory while they run. A run that finds the lock taken stops at once with `another mailfeed run is in progress (lock <path>)`. The CLI exits non-zero and the page shows the message. Cron tries again on its next tick. | Call, from t4: cron and the buttons can overlap. |
| 7.4 | **Each folder is reported on its own.** A refresh or prune that fails for one folder still runs the others, and reports each failed folder with its path and the cause. The CLI exits non-zero if any folder failed. | Call: `failure-identity#step-4` (the owner acts on each folder separately) |
| 7.5 | **No failure identities in this cut.** Every caller prints or shows the failure and stops or carries on in the same way. Messages name the folder path, the mailbox id, the email id, the file path, and what was expected. For example: `refresh "Newsletters/Tech" (mailbox M12): email E99: receivedAt "yesterday": want an RFC 3339 UTC date`. | Call: `failure-identity#step-1`, `failure-identity#step-5` |
| 7.6 | **Fastmail failures are translated inside `mail`.** A refused connection, an HTTP 401, or a JMAP method error becomes a `mail` failure that keeps Fastmail's message but not its type. A system failure (unreachable, unauthorised) stops the whole run at once and is not reported as a problem with each email. | Call: `failure-identity#step-3`, `scrub-on-entry#step-4` |

## 8. Time, clock and zone

| # | Decision | Decided by |
|---|----------|-----------|
| 8.1 | **ISO weeks are worked out in UTC.** Week boundaries are read by a feed reader that follows links, not against anyone's wall clock. | Call: `utc-computation#utc-unless-one-zone-matters`. The owner may name a zone instead. |
| 8.2 | **Times are UTC from the moment they enter the code.** `cmd/mailfeed` reads the clock **once per run**, converts it to UTC, and passes that instant into `syndication` as input. `mail` converts `receivedAt` to UTC when it parses it. No offset is kept, because nobody reads these times on the sender's clock. | Call: `utc-computation#convert-to-utc-on-entry`, `time-in-tests#clock-in-coordination-only` |
| 8.3 | **Feed files are written in UTC,** with `Z`. | Call: `utc-computation#local-time-only-for-people` |
| 8.4 | **Splitting entries into weeks is a computation that takes "now" as data.** It is tested with no clock, using times east and west of UTC that fall on different dates. Example: Monday 00:30 at UTC+2 is still Sunday in UTC. Its tests also cover ISO year edges: `2027-01-01T12:00Z` falls in `2026w53`, and `2024-12-30T12:00Z` in `2025w01`. | Call: `time-in-tests#how-tests-get-times` (1.1), `utc-computation#test-east-and-west` |
| 8.5 | **The whole Go test suite and the black-box suite run twice,** once with the machine zone at UTC+2 and once at UTC-5. | Call: `utc-computation#run-tests-in-other-zones` |
| 8.6 | **Black-box prune tests supply old data,** not a moved clock. After a first save and a refresh through the public interface, the test rewrites the `updated` dates in `feed.xml` to fixed dates in 2019, then runs prune against the real clock. Nothing in the shipped binary reads a test setting for "now". | Call: `time-in-tests#how-tests-get-times` (1.2), `time-in-tests#fixed-times-far-from-boundaries`, `time-in-tests#controlled-clock-as-collaborator` |

## 9. Testing

| # | Decision | Decided by |
|---|----------|-----------|
| 9.1 | **Test layers adopted:** unit tests, black-box integration tests, and consumer contract tests for JMAP. True end-to-end tests against a live Fastmail are **not** adopted. This choice is recorded in `.bjornstack/conventions.md`. | Call: `testing#layer-by-what-you-verify`. No live Fastmail: Owner (brief) |
| 9.2 | **The owner's "Playwright E2E" tests are this project's black-box integration tests.** They build and start the real binary with its own temporary output and state directories, drive the page in a browser, and run the `refresh` and `prune` subcommands as processes. Fastmail is replaced at the HTTP boundary by a stub JMAP server that each test scripts. The agent chooses how to build the stub. Assertions read the files the binary writes. | Layer: Call, `testing__black-box-integration#enter-through-public-interface`, `testing__black-box-integration#real-inside-stub-outside`. Choice of stub tool left open: Owner (brief) |
| 9.3 | **Black-box budget:** one happy path and one unhappy path for each feature boundary, as listed per story. | Call: `testing__black-box-integration#one-happy-one-unhappy` |
| 9.4 | **Black-box isolation:** each test has its own stub instance, its own directories and its own port, and the tests run in parallel. | Call: `isolated-test-execution#step-1`, `testing__black-box-integration#scope-data-per-test` |
| 9.5 | **JMAP responses for the stub and for the contract tests are hand-written** in the shapes RFC 8620 and RFC 8621 define. They are not recorded from the owner's account, because recordings would put private mail into the repository. | Call, from the brief ("captured/mocked") and privacy. The owner may correct it. |
| 9.6 | **Contract tests for `mail`** cover only what mailfeed uses: the session resource (`apiUrl`, primary mail account id); `Mailbox/get` (`id`, `name`, `parentId`, `sortOrder`); `Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged over more than one page; and `Email/get` (`id`, `subject`, `from`, `receivedAt`, `htmlBody`, `textBody`, `bodyValues`). They also cover a 401, a JMAP method error, and malformed records. | Call: `testing__contract#step-2` |
| 9.7 | **Unit tests.** `feed`'s document building, week split and chain update are computations, tested with real values and no files where possible. `syndication` is a coordinator: every collaborator is replaced by a double, and it gets N+1 tests (one per collaborator that can fail, plus the happy path). Tests sit in `_test` packages and reach only exported symbols. | Call: `testing__unit#step-2`, `testing__unit#step-3`, `public-api-surface-testing#step-1` |
| 9.8 | **Assertions compare parsed structures,** not XML strings: whole documents and whole entries. | Call: `whole-object-assertion#step-1` and its note on serialized forms |
| 9.9 | **Test data builders** for `mail.Mailbox`, `mail.Message` and `feed.Entry` are reached through one entry point, `internal/a` (`a.Message(...)`), because `feed` and `syndication` tests both use them. Declared edge cases include: an email with no subject, no sender, a sender with no name, text-only, no body, and `receivedAt` sent with a non-UTC offset; and a mailbox whose name holds a `/`, nested three levels deep, or that is the inbox role. | Call: `test-data-builders#step-1`, `test-data-builders#step-2`, `test-data-builders#step-6` |
| 9.10 | **Test doubles stay in their test files.** No double is stateful, so no compliance suite is needed. The stub JMAP server changes only when the test changes it between steps, never because of calls mailfeed makes (mailfeed never writes to Fastmail). | Call: `test-data-builders#step-2`, `compliance-test-suites#step-1` |
| 9.11 | **Tables:** cases with three or more inputs (week split, name mapping, entry mapping) are table tests, with every field set in every case. | Call: `parameterized-test-structure#step-1`, `parameterized-test-structure#step-2` |
| 9.12 | **Each story follows the outside-in loop:** a failing black-box test first, then coordinator tests, then computation. | Call: `testing__outside-in-loop#step-1`, `testing__outside-in-loop#step-2`, `testing__outside-in-loop#step-3` |

---

## 10. Stories

Every story is done when all of the following hold:

- `go test ./...` passes under the zone runs in 8.5.
- The Playwright suite passes.
- No test reaches Fastmail.
- `go vet` is clean.

### Slice 0: the project builds, serves a page, and Playwright sees it *(slice 0)*

As the owner, I can run `mailfeed serve` and open a page in the browser,
and a Playwright test proves it.

- The Go module is `mailfeed`, and the binary is built from `cmd/mailfeed`.
- `mailfeed serve --listen <addr> --output-dir <dir> --state-dir <dir>`
  serves `GET /`, a page with the heading `mailfeed`. `--listen` defaults
  to `127.0.0.1:8080`. A missing `--output-dir` or `--state-dir` exits
  non-zero, naming the missing flag.
- The Playwright suite builds the binary, starts it on a free port with
  temporary directories, loads `/`, sees the heading, and stops it. A
  single command runs the suite, documented in `README.md`.
- `.bjornstack/conventions.md` records the adopted test layers (9.1) and
  the two zone runs (8.5). A script or Make target runs both suites under
  UTC+2 and UTC-5.
- There is no JMAP stub and no domain package yet.

### Slice 1: see my Fastmail mailboxes as a nested checklist *(vertical)*

As the owner, I open the page and see every Fastmail mailbox, nested the
way Fastmail nests them, each with a checkbox.

- `internal/mail` fetches the JMAP session from `--jmap-session-url`,
  using `FASTMAIL_API_TOKEN` as a bearer token, and calls `Mailbox/get`
  for the primary mail account.
- It validates the mailbox list as 5.11 says. Each mailbox becomes a
  `mail.Mailbox` with id, name, parent and sort order. Every other field
  is dropped.
- The page shows the tree as nested `<ol>` elements in Fastmail's order
  (5.3). Each `<li>` holds a checkbox whose value is the mailbox id, with
  a label showing the mailbox name. All boxes are unchecked, and there is
  no Save button yet.
- If `FASTMAIL_API_TOKEN` is unset, `serve` exits non-zero, naming the
  variable.
- If Fastmail cannot be reached or answers 401, the page shows a message
  naming the session URL and the HTTP status or connection error, and no
  list. This is translated inside `mail` (7.6).
- Contract tests (9.6) cover the session resource and `Mailbox/get`: the
  happy case, a 401, and a malformed list (empty name, `parentId` to a
  missing mailbox, a cycle), each listing every violation.
- Black-box tests:
  - **Happy:** the stub serves a tree that includes the three-level
    nesting edge case. The test asserts the `<ol>` nesting and the order.
  - **Unhappy:** the stub answers 401. The test asserts the message
    names the status.

### Slice 2: save which folders I want *(vertical)*

As the owner, I tick boxes, press **Save**, and the same boxes are still
ticked after a reload or a restart.

- The page has a **Save** button that posts the checked mailbox ids.
  After saving, the page redirects back to `/` and shows the saved state.
- `internal/subscription` stores the checked ids in the state directory.
  Unchecking a box and saving stores it as unchecked. Nothing is written
  to the output directory.
- Checked ids no longer in Fastmail's list are kept in state but not
  shown. That folder's files stay.
- Tests check that the store survives a reload and that a file written
  part way is never read as valid (7.1).
- Black-box tests:
  - **Happy:** check two boxes, save, restart the binary, and see the
    same two checked.
  - **Unhappy:** the state directory is not writable. The page shows a
    message naming the path, and nothing is shown as checked.

### Slice 3: first save creates a folder's feed *(vertical)*

The cut after Slice 1 and Slice 2 was made because choosing folders and
creating feeds together was too big to review (2.3).

As the owner, when I check a folder and save, its unread mail appears in
`initial-archive.xml` in a directory that mirrors the mailbox, next to an
empty `feed.xml`. The page tells me the path to subscribe to.

- `mail` gets a mailbox's unread messages. It runs `Email/query` with
  `inMailbox` and `notKeyword: "$seen"`, paged until done, then
  `Email/get` with the properties in 9.6. It returns valid
  `mail.Message`s and, separately, the rejected emails by id and field
  (5.10).
- On save, `syndication` runs first save (5.4) for each checked folder
  whose first save is not yet done:
  - `subscription` fixes the folder's directory (4.5, 5.2).
  - `feed` writes `initial-archive.xml` and `feed.xml` (6.1–6.4).
  - `subscription` records the first save as done and the fed ids, in
    the order given in 7.2.
- A folder checked again after unchecking does **not** run first save
  again (5.5).
- The page lists, for each folder saved this time, either `feed.xml`'s
  path relative to the output directory and the number of entries, or
  the folder's failure. Rejected emails are listed by id and field.
- The save takes the run lock (7.3).
- Unit tests:
  - `feed`: building the initial archive and the empty `feed.xml` is
    compared as whole parsed documents, including every entry edge case
    in 9.9.
  - `subscription`: name mapping table (5.2), including `/`, `.`, `..`
    and a sibling clash.
  - `syndication`: first save, N+1 tests.
  - Halfway stop: a first save whose record step fails is redone on the
    next save.
- Contract tests: `Email/query` over two pages, `Email/get` with HTML,
  text-only, no body, and a malformed `receivedAt`.
- Black-box tests:
  - **Happy:** the stub has `Newsletters/Tech` with three unread emails
    and one read email. After checking and saving, the test asserts
    `<out>/Newsletters/Tech/initial-archive.xml` holds exactly the three
    entries, and `feed.xml` has no entries and `prev-archive` set to
    `initial-archive.xml`.
  - **Unhappy:** one of the three emails has a malformed `receivedAt`.
    Two entries are written, the page names the bad email's id and
    field, and a second save is not a first save.

### Slice 4: refresh from cron *(vertical)*

As the owner, `mailfeed refresh` run from cron adds new unread mail to
each checked folder's `feed.xml`.

- `mailfeed refresh --output-dir --state-dir [--jmap-session-url]` reads
  the clock once, as UTC, and calls `syndication`'s refresh.
- For each checked folder whose first save is done, refresh adds every
  unread email not yet fed (5.6), with `updated` set to the run's
  instant. It then records the new fed ids, in the order given in 7.2.
  Unchecked folders are skipped.
- `feed` never writes an entry whose id is already in `feed.xml` (4.4).
- The output prints one line per folder: its path and the number of
  entries added, or its failure. Rejected emails are reported as in
  5.10 and are tried again on the next run. The exit code is non-zero if
  any folder failed (7.4) or Fastmail could not be reached (7.6).
- It takes the run lock (7.3). A taken lock exits non-zero with the
  message in 7.3.
- Unit tests:
  - `feed`: append, with whole-document comparison, including the id
    already present.
  - `syndication`: refresh, N+1 tests.
  - A refresh stopped between writing `feed.xml` and recording ids
    produces no duplicates on the next refresh.
- Black-box tests:
  - **Happy:** after a first save, the test adds two unread emails to
    the stub and moves one more unread email into the folder with an old
    `receivedAt`. It then runs `refresh` and asserts `feed.xml` holds
    those three entries. A second `refresh` adds nothing.
  - **Unhappy:** two folders are checked and the stub fails `Email/get`
    for one. The other folder's `feed.xml` gets its entries, the output
    names the failed folder, and the exit code is non-zero.

### Slice 5: refresh from the page *(vertical)*

As the owner, I press **Refresh** on the page and see what was added.

- A **Refresh** button posts to the page. It runs the same `syndication`
  refresh as Slice 4, with the clock read once per request, and the page
  shows the per-folder report from Slice 4.
- A taken run lock shows the message from 7.3.
- Black-box tests:
  - **Happy:** after a first save and one new email in the stub, the
    test presses Refresh, and the page reports 1 added for that folder.
    `feed.xml` holds the entry.
  - **Unhappy:** the run lock is held by a `refresh` process the test
    started against a stub that stalls. Pressing Refresh shows the lock
    message.

### Slice 6: prune from cron *(vertical)*

As the owner, `mailfeed prune` run from cron moves earlier weeks out of
`feed.xml` into weekly archives, and the archive chain stays intact.

- `mailfeed prune --output-dir --state-dir` reads the clock once, as
  UTC, and for each checked folder whose first save is done, prunes as
  5.7, 5.8, 5.9, 6.3 and 7.2 say. It does not contact Fastmail.
- The output prints one line per folder: the archives written, or its
  failure. The exit code is non-zero if any folder failed. It takes the
  run lock.
- Unit tests:
  - `feed`: given a document and "now", the week split is a computation
    tested as a table (8.4). It covers east and west of UTC, the ISO
    year edges, several old weeks with a gap week between them, nothing
    to prune, and the clock-went-back case from 7.2.
  - `feed`: the chain update is tested as whole parsed documents. Each
    new archive's `prev-archive` is the old `prev-archive` of
    `feed.xml`. The oldest new archive points to `initial-archive.xml`
    after a first prune. `feed.xml` points to the newest archive.
  - A prune stopped after writing an archive but before rewriting
    `feed.xml` gives the same files on re-run.
  - `syndication`: prune, N+1 tests.
- Black-box tests:
  - **Happy (8.6):** after first save and refresh, the test rewrites the
    `updated` dates of the entries in `feed.xml` to `2019-03-06T12:00Z`
    (2019w10) and `2019-03-13T12:00Z` (2019w11), and adds one dated
    `2019-03-14`. It runs `prune` and asserts:
    - `archive-2019w10.xml` exists, with `prev-archive` set to
      `initial-archive.xml`.
    - `archive-2019w11.xml` holds two entries, with `prev-archive` set
      to `archive-2019w10.xml`.
    - `feed.xml` has no entries and `prev-archive` set to
      `archive-2019w11.xml`.
    - A second `prune` changes no file.
  - **Unhappy:** one checked folder's `feed.xml` is not valid XML. The
    other folder is pruned, the output names the bad file's path, and
    the exit code is non-zero.

### Slice 7: prune from the page *(vertical)*

As the owner, I press **Prune** on the page and see which archives were
written.

- A **Prune** button runs the same `syndication` prune as Slice 6, with
  the clock read once per request, and the page shows the per-folder
  report.
- Black-box tests:
  - **Happy:** with the same aged `feed.xml` as in Slice 6, pressing
    Prune lists `archive-2019w10.xml` and `archive-2019w11.xml` for the
    folder.
  - **Unhappy:** with the run lock held, the page shows the lock
    message.
