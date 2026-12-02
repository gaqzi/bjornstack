# mailfeed: Fastmail folders as Atom feeds

Repo `jmap-atom`, binary `mailfeed`.

mailfeed reads chosen Fastmail mailboxes over JMAP and publishes each one as
an archived Atom feed (RFC 4287 with RFC 5005 archives) in an output
directory. The owner's web server serves that directory, and the owner's feed
reader fetches from it.

"Decided by" says who settled each choice:

- **Owner (Qn)** is the owner's answer to question n in the design interview.
- **`strategy#step`** is a step in the project's engineering guidance.
- **Design** means no strategy step or owner answer settles the choice, and
  the designer picked one. These are the choices the owner is most likely to
  want to correct.

---

## Part 1: Design choices

Choices are listed in dependency order. Each choice comes after the choices it
builds on.

### D1. Purpose, users, scope

- **Decision:** A personal tool with one user, the owner.
  - It runs on the owner's machine and is bound to localhost, with no login.
  - The owner's feed reader fetches the generated files from the owner's own
    web server.
  - It is strictly read-only towards Fastmail. It never marks, moves or
    deletes anything.
- **Out of scope:**
  - Auth on the page.
  - Writing to Fastmail.
  - Serving the output dir. The owner's web server does that.
  - An internal scheduler.
  - Deleting output when a folder is unchecked.
- **Decided by:** Owner (Q1, Q2, Q3, Q5, Q8).

### D2. How it runs and is triggered

- **Decision:** One binary, `mailfeed`, with three subcommands:
  - `mailfeed serve` runs the web page. It has Save, Refresh and Prune buttons.
  - `mailfeed refresh` is meant for cron.
  - `mailfeed prune` is meant for cron.
  - There is no internal timer.
- **Configuration:**

  | Flag / env | Default | Meaning |
  |---|---|---|
  | `FASTMAIL_API_TOKEN` (env) | required | Bearer token for JMAP |
  | `-base-url` | required | Public URL the output dir is served at. Used for absolute `self` links. |
  | `-output-dir` | required | Where feed folders are written |
  | `-state-dir` | required | Where the journal, lock and checkpoint live |
  | `-jmap-session-url` | `https://api.fastmail.com/jmap/session` | JMAP session resource |
  | `-open-url-template` | `https://app.fastmail.com/mail/{mailboxId}/T{threadId}.M{emailId}` | Link to open an email in Fastmail. Placeholders: `{accountId}` `{mailboxId}` `{threadId}` `{emailId}`. |
  | `-listen` (serve only) | `127.0.0.1:8080` | Address the page listens on |

- **Decided by:**
  - The subcommands, buttons and no timer come from Owner (Q5).
  - The token env var comes from Owner (Q4).
  - `-base-url` comes from Owner (Q1).
  - The localhost default comes from Owner (Q2).
  - `-state-dir` is kept apart from `-output-dir` by Design. The output dir is
    published, and the journal is not a feed.
  - `-jmap-session-url` exists so the black-box tests can point the program
    at a stub (see D17). It is configuration of an outside endpoint, not a
    test setting, so it is allowed by `time-in-tests#controlled-clock-as-collaborator`.
  - The `-open-url-template` default comes from Owner (review answer): the
    real Fastmail web URL shape, with `T` and `M` prefixes and no `?u=`
    parameter.

### D3. Packages and their names

```
jmap-atom/
  cmd/mailfeed/      main: flags, env, wiring; real clock
  cmd/jmapfake/      runnable fake JMAP server for the Playwright suite (D17)
  mailfeed/          coordinator: SaveSelection, Refresh, Prune, catch-up publishing; the page's HTTP handlers and template
  jmap/              talks to a JMAP server; translates to its own Mailbox and Email types
  jmap/jmaptest/     in-process fake JMAP server + compliance suite (D17)
  subscription/      which mailboxes are selected, their recorded paths, when each was last checked
  feed/              Atom documents, entries, the archive chain and the prune rule, and writing feed files
  journal/           the append-only record of what mailfeed decided (D6)
  e2e/               Playwright suite (TypeScript)
```

- **Decision:** The packages are named for the domains they own.
  - `jmap`, `feed` and `subscription` are the owner's names.
  - `feed` includes the chain rules.
  - `journal` is a Design name for the event store. It is named for what it
    holds, "the record of what was decided". It is not named for its
    mechanism, such as "eventlog".
  - `mailfeed` is the coordinating layer. It is the application itself, so it
    carries the app's name.
- **Decided by:**
  - Owner (Q12, Q13, Q14, Q15).
  - `domain-first-packaging#identify-domains` and `#name-for-domain`.
  - `journal` is a Design name; the owner may rename it.

### D4. Where types live and who imports whom

- **Decision:**
  - **`jmap`** owns `jmap.Mailbox` (ID, ParentID, Name, SortOrder) and
    `jmap.Email` (ID, ThreadID, Received, Subject, From, Preview, HTML, Text).
    It validates them (D9).
  - **No JMAP wire types leave `jmap`.** The JMAP client is hand-written
    against `net/http` and `encoding/json`, covering only the four calls used.
    Because `jmap` wraps whatever it uses, that choice is private to the
    package and can change later without callers noticing.
  - **`feed`** owns `feed.Entry`, `feed.Document`, `feed.State` and `feed.Week`.
  - **`subscription`** owns `subscription.State`.
  - **Sibling imports:** `feed`, `subscription`, `jmap` and `journal` never
    import each other. `mailfeed` imports all four. It translates
    `jmap.Email` to `feed.Entry`, building the link from the template.
  - **Exports:** each package exports only what `mailfeed` or `cmd` calls.
    Read as a list, the exports describe the package.
- **Decided by:**
  - `domain-first-packaging#type-where-invariants-enforced`
  - `#wrap-external-at-boundary`
  - `#no-sibling-domain-imports`
  - `#exports-extend-package-name` (`feed.Entry`, not `feed.FeedEntry`)
  - `boundary-communication#verify-independence`
  - `intentionally-public#step-2` and `#step-5`

### D5. Who owns which data

| Data | Owner | Others reach it through |
|---|---|---|
| Journal file, lock, checkpoint (`-state-dir`) | `journal` | `journal.Append`, `journal.Read`, `journal.Lock` |
| Event payloads about selection | `subscription` | its exported event types and `subscription.Apply` |
| Event payloads about feed contents, and the files under `-output-dir` | `feed` | its exported event types, `feed.Apply`, `feed.Documents`, `feed.Publish` |
| Mailbox and email data in Fastmail | Fastmail; `jmap` is our only reader | `jmap.Client` |

- **Decision:**
  - `journal` stores records as opaque typed JSON. It does not know what they
    mean.
  - Each domain decodes and applies its own events.
  - Only `feed` writes in `-output-dir`.
- **Decided by:** `boundary-communication#find-shared-data`, `#single-owner`,
  `#explicit-contract` and `#remove-back-doors`.

### D6. Changes are recorded as events; feed files are derived from them

- **Decision:** Every change is first stored as an event in
  `-state-dir/journal.jsonl`. The feed files and the checkbox state are both
  derived from those events.
- **Journal file format:**
  - Each line holds all the events stored together in one write.
  - Each line is fsynced before anything acts on it.
  - A cut-off last line is ignored on read, and is truncated away before the
    next append.
- **Events:**
  - `subscription.Subscribed{MailboxID, Path []string, At}`
  - `subscription.Unsubscribed{MailboxID, At}`
  - `subscription.Checked{MailboxID, At}`
  - `feed.Started{MailboxID, Path []string, At, Entries []Entry}`. This is the
    first save; `Entries` becomes `initial-archive.xml`.
  - `feed.Added{MailboxID, At, Entries []Entry}`
  - `feed.Pruned{MailboxID, At, Before time.Time}`. `Before` is the start of
    the current ISO week, decided at prune time. Replay therefore gives the
    same archives whatever day it runs.
- **Event content:**
  - Events hold the entry content itself (HTML body, preview and so on). Emails
    in Fastmail can be deleted or changed, so Fastmail cannot be the record.
  - Event types are a stored contract. New event types and new optional fields
    are additive. Existing fields never change meaning.
- **Derived state:**
  - `subscription.Apply` and `feed.Apply` are projectors. They are pure
    functions from events to state.
  - `feed.Documents(state, baseURL)` is a pure function from state to file
    bytes.
  - Every run replays the journal at start. At personal scale this is
    expected to be cheap. If the journal grows too large, revisit this as a
    new design choice.
- **Decided by:**
  - The `design-for-replay` tenet: rules 1–5, and "Relying on another system"
    for why entry content is copied into events.
  - `#act-only-after-stored` and `#events-unedited-tombstone-removal`.
  - `grow-dont-break#step-1` for event evolution.
  - The owner has not traded away replay, so none is given up.

### D7. What happens when a run stops halfway

- **Decision:**
  1. The journal line is appended and fsynced before any file is written.
  2. `feed.Publish` regenerates every document for each mailbox the line
     touched. Each file is written to a temp file in the same dir, then
     renamed into place. `feed.xml` is written last.
  3. Only after all files are written does `-state-dir/published` record the
     journal line number.
  4. Every command starts by publishing any lines past that checkpoint. This
     covers `serve` at startup and on each request that writes.
  5. Documents are regenerated whole from state, so a repeated publish writes
     the same bytes.
  6. A crash before step 1 completes stores nothing, and nothing in the output
     dir changed.
- **Decided by:** the `design-for-replay` tenet: rule 2, rule 5 and
  `#outside-effect-once-per-event`.

### D8. Two runs at once (cron and a button press)

- **Decision:**
  - Every operation takes an exclusive `flock` on `-state-dir/lock` and holds
    it while it reads the journal, appends and publishes.
  - This covers save, refresh, prune and catch-up publishing.
  - A second run waits up to 30 s for the lock. If it is still held, the run
    fails with `state dir <path> is locked by another mailfeed run`.
  - `serve` takes the lock only per request, never for its whole lifetime.
- **Decided by:**
  - `boundary-communication#single-owner`: one writer of the journal at a
    time.
  - The 30 s wait is Design.

### D9. What enters from Fastmail, and how it is checked

- **Decision:** `jmap` validates every field the code acts on, then builds its
  own types and drops every other field.
- **Mailboxes:**
  - Acted-on fields are `id`, `name`, `parentId` and `sortOrder`.
  - A list is invalid if any of these hold: an id is empty, a name is empty, a
    `parentId` is not in the list, or parents form a cycle.
  - One invalid mailbox rejects the whole list, and nothing is saved. The page
    shows one error that lists every violation, naming the mailbox id and
    field.
- **Emails:**
  - Acted-on fields are `id`, `threadId`, `receivedAt`, `subject`, `from`,
    `preview`, the HTML body value and the text body value.
  - An email is invalid if any of these hold: `id` is empty, `threadId` is
    empty, or `receivedAt` is missing or not RFC 3339.
  - An empty subject becomes the title `(no subject)`.
  - A missing `from` means no entry author. The feed-level author covers it.
  - If there is no HTML body, the text body is used, HTML-escaped inside
    `<pre>`.
  - Characters not allowed in XML 1.0 are removed from all strings.
  - **Invalid emails are reported, and the valid ones are kept.** Each
    rejection carries the email id and every reason. Rejections go to the log
    (stderr) and to the command output or the page. They never fail the
    command.
- **Operational failures:** an operational failure, such as a refused
  connection, an HTTP 401 or a JMAP `serverFail`, stops the call at once. It
  is reported as that one failure. It is never recorded against an email.
- **Decided by:**
  - `scrub-on-entry#step-1` through `#step-6`.
  - Keeping valid emails: Owner (Q11).
  - Rejecting the whole mailbox list is the default of `scrub-on-entry#step-4`.
  - The `(no subject)` and `<pre>` fallbacks are Design.

### D10. Mailbox paths become directories

- **Decision:**
  - A mailbox's path is its ancestors' names plus its own name. That path
    becomes nested directories under `-output-dir`.
  - Each segment is escaped with `url.PathEscape`. A segment of `.` or `..`
    becomes `%2E` or `%2E%2E`. This makes the escaped segment usable both as a
    directory name and in URLs. Example: `Newsletters/Tech` becomes
    `<output>/Newsletters/Tech/feed.xml`.
  - A selected parent's own feed files sit next to its children's directories.
  - The path is recorded in `subscription.Subscribed` and `feed.Started` at
    first save, and stays fixed afterwards. Renaming a mailbox in Fastmail
    does not move its feed, because the feed URL is a contract the reader
    depends on.
- **Decided by:**
  - Mirroring the mailboxes: the owner's brief.
  - The escaping is Design.
  - Keeping the path fixed: `grow-dont-break#step-1`. A moved URL would be a
    subtractive change.

### D11. First save

- **Decision:**
  - A mailbox's first save is a save where it is checked and has no
    `feed.Started` event yet.
  - On a first save, `mailfeed` asks Fastmail for every email in the mailbox
    without the `$seen` keyword, at any age.
  - It stores `Subscribed`, `Checked{At: now}` and `Started{Entries: unread}`
    in one journal line. Then it publishes `initial-archive.xml` (all valid
    unread emails, possibly none) and an empty `feed.xml` whose `prev-archive`
    is `initial-archive.xml`.
  - **Fetch before store:** all of a save's fetches finish before anything is
    stored. If any fetch fails, the save stores nothing. The page names the
    failing mailbox, and every checkbox shows its state from before the save.
  - **Unchecking:** stores `Unsubscribed`. The output dir is left alone and
    refresh skips the mailbox.
  - **Re-checking:** stores `Subscribed` again. This is not a first save, so
    no new initial archive is made. The next refresh resumes from the
    mailbox's last `Checked` time.
- **Decided by:**
  - The brief.
  - Owner (Q8).
  - Fetch-before-store: `scrub-on-entry#step-4` (a system failure stops the
    whole input) and the `design-for-replay` tenet, rule 1.

### D12. Refresh: "new since last check"

- **Decision:** For each subscribed mailbox:
  1. Read the clock once as `now`.
  2. Query emails in the mailbox with `receivedAt` after `lastCheck − 10 min`,
     read or not.
  3. Drop any email id already present anywhere in that mailbox's feed state:
     `feed.xml`, the archives or the initial archive.
  4. Store `Checked{At: now}` and `Added{Entries}` in one line, then publish.
- **The 10-minute overlap:** it covers clock skew between this machine and
  Fastmail. Dropping known ids means the overlap never duplicates an entry.
- **Known limits:**
  - Skew larger than 10 min can miss mail.
  - An email moved into the folder keeps its original `receivedAt`, so it is
    not "new".
  - A read email received in the 10 min before a first save can show up in
    the first refresh.
- **Each mailbox stands alone:** one mailbox's failure is reported with its
  name and path, and the remaining mailboxes are still refreshed. `mailfeed
  refresh` exits 1 if any mailbox failed. Rejected emails alone do not change
  the exit code.
- **Decided by:**
  - "Any email, read or not": Owner (Q6).
  - Skipping recorded work: the `design-for-replay` tenet, rule 5.
  - One failure per part: `failure-identity#step-4`, since the owner acts per
    mailbox.
  - The overlap length and the exit codes are Design.

### D13. Clock, time zone and weeks

- **Decision:**
  - All week computations use **UTC**. The archive week boundaries file
    entries for a feed reader, a program that follows links, and no person
    reads them against their own clock.
  - If the owner later wants weeks in their own zone, the zone becomes an
    input to `feed.Week`. Pruning events already store their `Before`
    instant, so old archives replay unchanged.
  - **Clock entry:** the clock is read once per operation in `mailfeed` and
    converted to UTC there. `now` is passed into every computation.
  - **JMAP times:** `receivedAt` is parsed and converted to UTC in `jmap`.
  - **Offsets:** the sender's `Date` header offset is not kept, because nobody
    reads entry times on the sender's clock.
  - **Atom times:** all Atom timestamps are written in UTC with `Z`.
  - **Computations convert themselves:** `feed.Week(t)` and the prune split
    convert their inputs to UTC themselves, whatever zone the inputs carry.
  - **ISO 8601 week numbering:** `2026-12-31` and `2027-01-03` are in
    `2026w53`, and `2027-01-04` is in `2027w01`.
  - **File names:** week numbers are zero-padded to two digits, as in ISO
    8601 `2027-W01`. For example, `archive-2027w01.xml`.
- **Decided by:**
  - The time zone was left open by Owner (Q9) "to the session's rules".
    `utc-computation#utc-unless-one-zone-matters` settles it as UTC.
  - `utc-computation#convert-to-utc-on-entry`, `#keep-offset-people-read`
    (which says to drop the offset here), `#compute-in-its-zone` and
    `#local-time-only-for-people`.
  - `time-in-tests#clock-in-coordination-only`.

### D14. Prune and the archive chain

- **Decision:** Prune works on one mailbox at a time. `Before` is the start of
  the ISO week containing `now`, in UTC.
  1. Every entry in `feed.xml` with `Received < Before` moves out. Entries are
     grouped by their own ISO week (D13).
  2. Weeks are handled oldest first.
     - **The week has no archive yet:** create `archive-<YYYY>w<WW>.xml`. Its
       `prev-archive` is what `feed.xml`'s `prev-archive` was. Then
       `feed.xml`'s `prev-archive` becomes this file.
     - **The week's archive already exists:** add the entries to it. The
       chain does not change.
  3. Every document's entries are sorted newest first by `Received`, with
     ties broken by email id ascending.
  4. `feed.xml` then holds only entries from the current week onward.
  5. If no entries move, no event is stored and nothing is written.
- **Consequence of the brief's chain rule (flagged for the owner):** a new file is
  always linked at the head of the chain. An entry from an old week that has
  no file yet therefore puts that old week's file at the head. Every document
  stays reachable, but the chain is not always in date order.
- **Decided by:**
  - The brief's chain rule.
  - Received time, and "before the current ISO week": Owner (Q9).
  - One file per item week, and adding to an existing file: Owner (Q10).
  - Sort order and the no-op case are Design.

### D15. The Atom documents

- **Decision:** Documents are Atom per RFC 4287, with RFC 5005 archive
  elements.

  | | `feed.xml` | `archive-*.xml`, `initial-archive.xml` |
  |---|---|---|
  | `id` | `urn:mailfeed:<accountId>:<mailboxId>` | the same as `feed.xml` (one logical feed) |
  | `title` | mailbox path joined with ` / ` | the same |
  | `author` | name = mailbox path | the same |
  | `updated` | newest entry's `Received`; if empty, `At` of the last event that changed it | newest entry's `Received`; if empty, `At` of `Started` |
  | `link rel="self"` | absolute: `<base-url>/<escaped path>/feed.xml` | absolute URL of the file |
  | `link rel="current"` | — | relative `feed.xml` |
  | `link rel="prev-archive"` | relative filename of the head of the chain | relative filename of the next older file. `initial-archive.xml` has none. |
  | `fh:archive` | — | present |

- **Each entry has:**
  - `id`: `urn:mailfeed:<accountId>:<emailId>`
  - `title`: the subject
  - `author`: name and email from the first `From` address
  - `published` and `updated`: `Received`
  - `summary`: the preview
  - `content type="html"`: the HTML body
  - `link rel="alternate"`: from `-open-url-template`
- **Determinism:** every value comes from events, never from the wall clock at
  publish time. Publishing the same journal twice gives byte-identical files.
- **Decided by:**
  - Entry content: Owner (Q7).
  - Absolute `self` and relative `prev-archive`: Owner (Q1).
  - The `current` link and `fh:archive` marker: RFC 5005.
  - Feed-level author: RFC 4287, which requires an author.
  - Determinism: the `design-for-replay` tenet, rule 4.
  - The id schemes are Design.

### D16. How failures reach callers

- **Decision:**
  - No caller handles one failure differently from another, so there are no
    failure identities. The page and the CLI show the message and stop.
    Refresh's per-mailbox reporting is a list of results, not an identity.
  - `jmap` keeps the outside message (HTTP status, JMAP error type) in its own
    error text, and does not pass the outside error's identity through.
  - Each layer above adds what it was doing, as in:
    ```
    refresh "Newsletters/Tech": query emails: jmap: POST https://…: 503 Service Unavailable
    ```
  - **Page errors:** the page answers 502 when Fastmail failed, and 500
    otherwise.
  - **Missing token:** if `FASTMAIL_API_TOKEN` is missing, the command exits 2
    with `FASTMAIL_API_TOKEN is not set`.
- **Decided by:**
  - `failure-identity#step-1`, `#step-3` and `#step-5`.
  - Status codes and exit code 2 are Design.

### D17. Testing

- **Layers:** the project uses unit tests, black-box integration tests and
  consumer contract tests. It has no true end-to-end layer, because real
  Fastmail is never called in CI. Slice 0 records this in
  `.bjornstack/conventions.md`.
  - **Decided by:** `testing#layer-by-what-you-verify`.
- **Playwright suite (`e2e/`):** the owner calls these "E2E". By the guidance's
  terms they are **black-box integration tests**: everything outside the
  service is stubbed.
  - **Public interfaces only:** each test drives the program through its
    public interfaces only: the page in a browser, the `mailfeed` commands,
    and the files in the output dir.
  - **No real Fastmail:** no test reaches Fastmail.
  - **Organised by feature:** the test files are `mailboxes.spec.ts`,
    `selection.spec.ts`, `first-save.spec.ts`, `refresh.spec.ts` and
    `prune.spec.ts`.
  - **Test budget:** each feature has one happy path and one unhappy path.
    The unhappy path is the most damaging failure for that feature (listed in
    each story).
  - **Decided by:** Owner ("E2E with Playwright", "MUST NOT hit Fastmail"),
    `testing__black-box-integration#enter-through-public-interface`,
    `#real-inside-stub-outside`, `#organize-by-feature` and
    `#one-happy-one-unhappy`.
- **The JMAP stub:** a fake JMAP server written in Go.
  - `jmap/jmaptest.Server` runs in process for Go tests. `cmd/jmapfake` wraps
    it as a binary for Playwright.
  - It serves the session resource plus `Mailbox/get`, `Email/query` and
    `Email/get`.
  - `Email/query` supports the `inMailbox`, `notKeyword` and `after` filters,
    sorting by `receivedAt`, and `position`/`limit` paging.
  - It loads a scenario from a JSON file: accounts, mailboxes, and emails with
    keywords and `receivedAt`.
  - It has a control endpoint `POST /_fake/emails` to add emails, plus
    `POST /_fake/fail` to make a given method or mailbox answer with an error.
  - **Decided by:** Owner (left the mocking approach to the builder). Design
    chose a Go fake over a TypeScript one so the compliance suite below can
    run against it in Go.
- **Compliance suite (`jmap/jmaptest`):** the fake is a stateful double, so
  one suite of `jmap.Client` behaviours runs against it.
  - The suite checks properties that hold on any account:
    - an `after` filter returns only later `receivedAt`
    - `notKeyword $seen` returns only unread email
    - paging returns every id exactly once
    - `Email/get` returns the HTML body
  - It runs against the fake in every `go test`.
  - It runs read-only against real Fastmail only when
    `JMAP_COMPLIANCE_FASTMAIL=1` and the token are set. This is a manual,
    owner-run check, never run in CI.
  - **Decided by:** `compliance-test-suites#step-1`, `#step-2` and
    `#step-5`.
- **Contract tests (`jmap`):** `jmap` is tested against hand-written JMAP
  responses in `jmap/testdata/`.
  - The responses are shaped per RFC 8620/8621 and cover only the calls and
    fields mailfeed uses.
  - Edge cases covered: invalid mailboxes, invalid emails, a text-only email,
    an email with no `from`, characters not allowed in XML, paging, 401 and
    `serverFail`.
  - **Decided by:** `testing__contract#step-2`.
- **Unit tests:**
  - **Computation tests use no doubles:** `feed.Apply`, `feed.Documents`,
    `feed.Week`, the prune split and chain, `subscription.Apply`, and the
    `jmap.Email` → `feed.Entry` translation are tested with real values only.
  - **Whole-object assertions:** results are asserted as whole objects. A
    `feed.Document` is compared in full, and a generated file is compared to
    the whole expected bytes.
  - **Coordinator tests:** `mailfeed`'s coordinator gets every collaborator
    as a double: jmap client, journal, publisher and clock. Its tests number
    about N+1: one per failing collaborator plus one happy path.
  - **Tests live outside each package:** tests use `package x_test`.
  - **Decided by:** `testing#push-tests-down`, `testing__unit#step-2`,
    `#step-3`, `whole-object-assertion#step-1`,
    `public-api-surface-testing#step-1`.
- **Time in tests:**
  - **Unit tests take `now` as data:** week and prune decisions get `now` as a
    value. Cases are on both sides of UTC, for example:
    - `2027-01-04T00:30:00+02:00` is still `2026w53` in UTC.
    - `2026-12-27T21:00:00-05:00` is Sunday in its own zone (`2026w52`),
      but it is `2026-12-28T02:00Z`, Monday in UTC, so it is `2026w53`.
    - ISO year edges: `2026-12-31`, `2027-01-03` and `2027-01-04`.
  - **`go test` runs under two machine zones:** `make test` runs it twice,
    with `TZ=Pacific/Auckland` and with `TZ=America/Los_Angeles`.
  - **A controlled clock for Playwright:** the flows that need it (first
    save, then refresh, then prune) are behaviour unfolding over time, so the
    test controls the clock.
    - Playwright builds `mailfeed` with the build tag `testclock`. That build
      reads "now" from a file the test writes.
    - The file's times carry non-UTC offsets near day boundaries.
    - The server runs with `TZ` set east in one spec and west in another.
    - The release build has no such code.
  - **Decided by:** `time-in-tests#how-tests-get-times` (1.1 for decisions,
    1.3 for the flows), `#controlled-clock-as-collaborator`,
    `#fixed-times-far-from-boundaries`, `utc-computation#test-east-and-west`
    and `#run-tests-in-other-zones`.
- **Isolation:** each Playwright test starts its own `jmapfake` and its own
  `mailfeed serve` on free ports, with its own temp `-output-dir`,
  `-state-dir` and clock file. Scenarios come from per-test factory
  functions, with mailbox names that include the test's id. Tests therefore
  run in parallel.
  - **Decided by:** `isolated-test-execution#step-1`, `#step-2` and
    `#step-4`.
- **Order of work in each story:** first the failing Playwright happy path,
  then coordinator tests, then computation tests, then the unhappy path.
  - **Decided by:** `testing__outside-in-loop#step-1` through `#step-5`.

### D18. How the work is cut

- **Decision:**
  - **Slice 0 (wiring):** this is a new project, a deploy path nothing has run
    before.
  - **Feature parts:** the brief has three parts the owner uses apart:
    choosing folders, refresh and prune. Each becomes its own vertical slice,
    with choosing folders first.
  - **Choosing folders is cut further:** it is too large to review in one
    piece. It would bundle the JMAP client, journal, lock, subscription
    state, email fetch, the Atom documents and publishing, well over 500
    changed lines. It is cut along what the user does: see the folders, save
    the choice, get the first feeds.
  - **Both triggers in one slice:** refresh and prune each ship the CLI and
    the button together. The button is a thin handler over the same
    coordinator call, so splitting it off would add a story without adding
    something usable.
- **Decided by:** `thin-vertical-slice#needs-slice-zero`,
  `#slice-zero-wires-only`, `#one-slice-not-split` (case 1 for the parts,
  case 2 inside "choosing folders") and `#slice-one-useful-sooner`.

---

## Part 2: Stories

All slices are vertical except slice 0. They land in order.

### Slice 0: `mailfeed serve` answers in a browser (slice 0)

The owner can build the project and open the page.

**Acceptance criteria**
1. The repo `jmap-atom` has `go.mod` and `cmd/mailfeed` with a `serve`
   subcommand.
2. `serve` takes `-listen` (default `127.0.0.1:8080`). `GET /` answers 200
   with an HTML page whose `<h1>` is `mailfeed`.
3. `e2e/` holds a Playwright (TypeScript) project. Its one test does three
   things:
   - builds the binary
   - starts it on a free port
   - opens `/` and sees the heading
4. `make test` runs `go test ./...` twice, with `TZ=Pacific/Auckland` and with
   `TZ=America/Los_Angeles`, then runs the Playwright suite. `make test`
   passes.
5. `.bjornstack/conventions.md` records:
   - test layers: unit, black-box integration (Playwright), consumer contract
     for JMAP, no true end-to-end
   - no test reaches Fastmail
6. No JMAP, journal or feed code exists yet.

### Slice 1: See my Fastmail folders, nested (vertical)

The owner opens the page and sees every mailbox in the Fastmail account,
nested, each with a checkbox.

**Acceptance criteria**
1. **Flags:** `serve` reads `FASTMAIL_API_TOKEN` and `-jmap-session-url`
   (D2). If the token is missing, it exits 2 with `FASTMAIL_API_TOKEN is not
   set`. The other D2 flags arrive in the slices that use them.
2. **JMAP calls:** `jmap.Client` fetches the session (Bearer token) and makes
   one `Mailbox/get` for the primary mail account. It returns
   `[]jmap.Mailbox`, validated per D9. One bad mailbox rejects the list with
   every violation named.
3. **Page structure:** `GET /` renders a `<form method="post"
   action="/subscriptions">`.
   - Top-level mailboxes are in an `<ol>`.
   - Each mailbox is an `<li>` with `<label><input type="checkbox"
     name="mailbox" value="<id>"> <name></label>`.
   - A mailbox's children are in a nested `<ol>` inside its `<li>`.
   - Siblings are sorted by `sortOrder`, then name.
   - All checkboxes are unchecked.
4. **Fake JMAP:** `jmap/jmaptest.Server` and `cmd/jmapfake` exist, serving the
   session and `Mailbox/get` from a scenario file. `POST /_fake/fail` exists.
5. **Compliance suite:** it covers `Mailbox/get` and runs against the fake.
   The opt-in Fastmail run works (D17).
6. **Contract tests** in `jmap/` cover: a valid list, a dangling `parentId`, a
   cycle, an empty name (all violations reported together), and a 401.
7. **Playwright happy path** (`mailboxes.spec.ts`): the scenario has `Inbox`,
   `Newsletters`, `Newsletters/Tech` and `Newsletters/Cooking`. The test
   checks two things:
   - `getByRole('checkbox', {name: 'Tech'})` is inside the `<ol>` inside
     Newsletters' `<li>`.
   - Four checkboxes are shown.
8. **Playwright unhappy path:** the fake answers 401 to the session. The page
   answers 502, and its text names Fastmail and the status 401.

### Slice 2: Save which folders I want (vertical)

The owner ticks folders, presses Save, and the ticks are still there after a
reload or a server restart. No feed files are written yet.

**Acceptance criteria**
1. **Flags:** `serve` requires `-state-dir`.
2. **`journal` package:**
   - It appends a line of typed records and fsyncs it.
   - It reads all lines, ignoring a cut-off last line and truncating it before
     the next append.
   - It takes the D8 lock with a 30 s wait.
3. **`subscription` package:**
   - It defines `Subscribed`, `Unsubscribed` and `Checked`.
   - `Apply(state, event)` updates the selected set and the recorded paths.
   - It decides which events a save produces: given the current state, the
     checked ids and the mailbox list, it returns `Subscribed` and
     `Unsubscribed` only for ids that changed.
4. **Saving:** `POST /subscriptions` stores the events in one line under the
   lock, then re-renders the page. The checked state on the page comes from
   `subscription` state. A save that changes nothing stores nothing.
5. **Unit tests:**
   - `subscription` decisions are tested as computation, parameterized:
     check new, uncheck, re-check, and no change.
   - `journal` is tested for append/read round-trip, a cut-off last line, and
     lock wait/timeout.
6. **Playwright happy path** (`selection.spec.ts`):
   1. Check Tech and Inbox, then Save. After a reload both are checked.
   2. Restart the server. Both are still checked.
   3. Uncheck Inbox, then Save. After a reload only Tech is checked.
7. **Playwright unhappy path:** `-state-dir` is not writable. Save shows an
   error naming the state dir path, and after a reload nothing is checked.

### Slice 3: First save creates the folder's feeds (vertical)

When the owner saves a folder for the first time, its folder appears in the
output dir. It holds `initial-archive.xml` with all its unread mail and an
empty `feed.xml` pointing to it.

**Acceptance criteria**
1. **Flags:** `serve` requires `-output-dir` and `-base-url`, and accepts
   `-open-url-template` (D2).
2. **Fetching unread mail:** `jmap.Client` gains a call that lists the unread
   emails of one mailbox:
   - `Email/query` with `inMailbox` and `notKeyword: "$seen"`, paged by 256.
   - `Email/get` in batches of the session's `maxObjectsInGet`, with
     `fetchHTMLBodyValues`.
   - It returns valid `[]jmap.Email` and a list of rejections (email id plus
     every reason) per D9.
3. **`feed` package:**
   - It defines `Entry`, `Started` and `State`.
   - `Apply` and `Documents(state, baseURL)` build `initial-archive.xml` and
     `feed.xml` exactly as D15 describes.
   - `Publish` writes the documents into the D10 directory using temp files
     and renames, with `feed.xml` written last.
4. **First save:** a mailbox's first save follows D11:
   - all fetches happen before storing
   - `Subscribed`, `Checked` and `Started` are stored in one line
   - then the files are published and the checkpoint is updated
   - a mailbox subscribed in slice 2 with no `Started` event gets its first
     save the next time it is saved checked
5. **Catch-up:** at startup and before each write, `serve` publishes journal
   lines past the checkpoint (D7).
6. **Rejected emails:** they are logged to stderr and listed on the page as
   `<email id>: <reasons>`.
7. **The testclock build:** the `testclock` build tag and the Playwright
   clock file exist (D17). The release build reads `time.Now()`, converted to
   UTC, in `cmd/mailfeed`.
8. **Unit tests:**
   - `feed.Documents` is compared whole against expected XML. Cases: an empty
     initial archive, entries sorted newest first with an id tie-break, a
     text-only email, a missing `from`, and path escaping (`a/b`, `..`).
   - Email validation is covered by contract tests: a missing `receivedAt`
     and an empty `threadId` are rejected, and a valid email next to them is
     kept.
   - The coordinator has N+1 tests over jmap, journal, publisher and clock.
9. **Compliance suite:** it gains the `notKeyword`, paging and HTML body
   checks (D17).
10. **Playwright happy path** (`first-save.spec.ts`):
    - Setup:
      - Clock: `2019-03-04T09:00:00+01:00`.
      - The scenario's `Newsletters/Tech` holds:
        - two unread emails, received in 2018
        - one read email
        - one unread email with no `receivedAt`
    - Check Tech, then Save. The test then checks:
      - `<output>/Newsletters/Tech/initial-archive.xml` equals the expected
        document with the two unread entries.
      - `feed.xml` equals the expected empty feed, with `updated`
        `2019-03-04T08:00:00Z` and `prev-archive` `initial-archive.xml`.
      - The page lists the rejected email's id and the reason `receivedAt`.
11. **Playwright unhappy path:** the fake fails `Email/query` for Tech. The
    test checks four things:
    - the page names `Newsletters/Tech`
    - no `Newsletters` directory exists in the output dir
    - after a reload Tech is unchecked
    - after the failure is cleared, saving again creates the files

### Slice 4: Refresh (vertical)

The owner, or cron, runs refresh. New mail in every selected folder is added
to that folder's `feed.xml`.

**Acceptance criteria**
1. **CLI:** `mailfeed refresh` takes the D2 flags (no `-listen`). The page has
   a Refresh button (`POST /refresh`) that runs the same coordinator call and
   shows its result.
2. **Fetching new mail:** `jmap.Client` gains a call that lists emails in a
   mailbox received after a given instant: `Email/query` with `inMailbox` and
   `after`, then `Email/get` as in slice 3.
3. **Refresh logic:** refresh follows D12 for each subscribed mailbox:
   - the 10 min overlap
   - dropping known ids
   - `Checked` and `Added` stored in one line per mailbox, then published
   - unsubscribed mailboxes skipped and their files left untouched
4. **Output:**
   - stdout prints one line per mailbox:
     `<path>: <n> new entries[, <k> rejected]`
   - rejections are listed with id and reasons
   - the exit code is 0, or 1 if any mailbox failed
   - the page shows the same lines
5. **Unit tests:**
   - The "which emails are new" decision is tested as computation. Cases:
     overlap duplicates dropped, an id already in an archive dropped, and an
     empty result.
   - The coordinator has N+1 tests. They include one mailbox failing while
     the next one still runs.
6. **Compliance suite:** it gains the `after` filter check.
7. **Playwright happy path** (`refresh.spec.ts`):
   1. Set the clock to `2019-03-04T23:30:00-05:00`, which is already Tuesday
      in UTC, and first-save Tech.
   2. Use the fake's control endpoint to add two emails received
      `2019-03-06T10:00:00Z` and one received in 2018.
   3. Set the clock to `2019-03-06T12:00:00Z` and run `mailfeed refresh`.

   The test then checks:
   - `feed.xml` equals the expected document with exactly the two new entries
   - stdout reports `Newsletters/Tech: 2 new entries`
   - running refresh again adds nothing
8. **Playwright unhappy path:** Inbox and Tech are both selected, and the fake
   fails `Email/query` for Inbox. The test checks three things:
   - `mailfeed refresh` exits 1, and stdout names `Inbox`
   - Tech's `feed.xml` still gains its new entries
   - Inbox's files are unchanged

### Slice 5: Prune (vertical)

The owner, or cron, runs prune. Last week's entries move out of `feed.xml`
into weekly archive files, and the chain links stay correct.

**Acceptance criteria**
1. **CLI and button:** `mailfeed prune` takes the D2 flags. The page has a
   Prune button (`POST /prune`).
2. **`feed` package:**
   - It gains `Week(t)`, which returns the ISO year and week in UTC.
   - It gains the `Pruned` event.
   - It gains the pure prune decision. Given a mailbox's state and `now`, the
     decision returns either a `Pruned` event or nothing.
   - `Apply` implements D14: group by item week, take weeks oldest first,
     create a file at the chain head or add to an existing file.
3. **Pruning:** prune runs per subscribed mailbox. For each mailbox it stores
   the event and publishes. stdout prints one line per mailbox:
   `<path>: moved <n> entries to <files>`, or `nothing to prune`.
4. **Unit tests** (parameterized, `now` passed as data, whole-object):
   - **`Week` cases:** `2026-12-31T12:00Z` gives 2026w53;
     `2027-01-03T23:30:00-05:00` gives 2027w01, since it is already Monday in
     UTC; `2027-01-04T00:30:00+02:00` gives 2026w53, since it is still Sunday
     in UTC; `2027-01-04T00:00Z` gives 2027w01.
   - **Prune cases:**
     - nothing older than this week
     - one old week, which creates a file and moves the chain head
     - two old weeks in one run, which creates two files with the older one
       linked first
     - a week whose file already exists, which adds and re-sorts without
       changing the chain
     - an entry from an old week with no file, which goes to the head (D14)
     - an entry exactly at `Before`, which stays in `feed.xml`
5. **Playwright happy path** (`prune.spec.ts`, server and CLI run with
   `TZ=Pacific/Auckland`):
   - **Setup:**
     1. Set the clock to `2019-03-04T09:00Z` and first-save Tech.
     2. Use the fake to add emails received `2019-03-06T10:00Z` (2019w10) and
        `2019-03-13T10:00Z` (2019w11).
     3. Set the clock to `2019-03-14T12:00Z` and run `mailfeed refresh`.
     4. Set the clock to `2019-03-17T12:00Z` (Sunday, 2019w11) and run
        `mailfeed prune`. It moves only the 2019w10 entry, creating
        `archive-2019w10.xml`.
     5. Set the clock to `2019-03-17T23:30:00-05:00`. That is
        `2019-03-18T04:30Z`, already Monday 2019w12 in UTC. Run
        `mailfeed prune` again.
   - **Then the files equal these expected documents:**
     - `archive-2019w10.xml`: `prev-archive` `initial-archive.xml`
     - `archive-2019w11.xml`: `prev-archive` `archive-2019w10.xml`
     - `feed.xml`: empty, `prev-archive` `archive-2019w11.xml`
     - Every archive has `current` and `fh:archive`.
   - **Then a late 2019w11 email is added and pruned:**
     1. Use the fake to add an email received `2019-03-15T12:00Z`. Set the
        clock to `2019-03-19T10:00Z` and run `mailfeed refresh`. The email is
        after the last check (`2019-03-14T12:00Z`), so it appears in
        `feed.xml`.
     2. Run `mailfeed prune` again. That email is added to
        `archive-2019w11.xml`, newest first, and no new link is made: all
        three links stay as above.
6. **Playwright unhappy path:** a run stops halfway. The setup is the happy
   path's steps 1–3.
   1. Make the Tech output directory read-only. Set the clock to
      `2019-03-25T10:00Z` and run `mailfeed prune`. The `Pruned` event is
      stored but publishing fails: the command exits 1, and the message names
      the directory path.
   2. Make the directory writable again, then run `mailfeed prune`. It first
      publishes the stored event (D7), then finds nothing more to move. The
      files now equal the expected `archive-2019w10.xml`,
      `archive-2019w11.xml` and empty `feed.xml`, with exactly one chain link
      per week.
