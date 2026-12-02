# mailfeed: design and stories

## What it is for

The owner reads newsletter and mailing-list folders from their Fastmail
account in a feed reader instead of the inbox. There is one reader, one
feed-reader app and one Fastmail account. `mailfeed` runs on a small
home server. It turns each folder the owner follows into an Atom feed
with archived pages (RFC 5005), written to an output dir that a separate
web server serves.

**Out of scope** (owner): marking mail as read in Fastmail, attachments
and inline images, more than one account, viewing feeds in the web UI,
and logging in to the UI.

## Design choices

Each choice says what was decided and who decided it. "Owner" means the
owner's answer in the design interview. A citation like
`<strategy>#<step>` means a step in the project's engineering guidance
settled it. Choices come after the choices they depend on.

### 1. Where it runs and who reaches it

Decided: one Go binary, `mailfeed`. The UI listens on `127.0.0.1` by
default and has no login. The owner reaches it over an SSH tunnel or
their LAN. **Owner (t3).**

### 2. How refresh and prune start

Decided: the CLI subcommands `mailfeed refresh` and `mailfeed prune` (for
cron), plus *Refresh* and *Prune* buttons on the web page. The buttons
run the same code as the subcommands. `mailfeed serve` runs the UI.
**Owner (t4).**

### 3. Where feed files are read from

Decided: a web server serves the output dir. The base URL is a setting.
The `self`, `current` and `prev-archive` links are absolute URLs built
from it. **Owner (t2).**

### 4. Settings

Decided:

| Setting | Flag / env | Default |
|---|---|---|
| Fastmail API token | env `MAILFEED_TOKEN` | required |
| JMAP session URL | `--session-url` / `MAILFEED_SESSION_URL` | `https://api.fastmail.com/jmap/session` |
| Base URL of the output dir | `--base-url` / `MAILFEED_BASE_URL` | required |
| Message link template | `--message-url` / `MAILFEED_MESSAGE_URL` | required |
| State dir | `--state-dir` / `MAILFEED_STATE_DIR` | required |
| Output dir | `--output-dir` / `MAILFEED_OUTPUT_DIR` | required |
| Listen address (serve only) | `--listen` / `MAILFEED_LISTEN` | `127.0.0.1:8080` |

- The token, base URL and settings list come from **Owner-approved call 8**.
- The listen address comes from **Owner (t3)**.
- The session URL is a real setting because any JMAP server can stand
  behind it. That is how the black-box tests point the binary at a fake
  server. No shipped code path reads a test-only setting
  (`time-in-tests#controlled-clock-as-collaborator`).

The message link template has placeholders `{accountId}`, `{mailboxId}`,
`{threadId}` and `{emailId}`, and is required. Nobody has checked
Fastmail's web-UI message URL format yet, so the owner copies it from a
real message once. That way no default has to be guessed. **Owner (F)**
asked for the link; making the template a required setting is a design
call.

### 5. Packages and their names

Decided:

| Package | Owns |
|---|---|
| `mail` | Talking to Fastmail over JMAP, and turning JMAP data into `mail.Mailbox` and `mail.Message`. No JMAP type appears outside it. |
| `following` | Which folders are followed, each folder's directory path, and where each folder's last check stopped. |
| `feed` | Atom documents, entries, ISO-week grouping and the archive chain. Also the layout of the output dir. |
| `journal` | The append-only event log in the state dir. It stores events as named kinds with opaque payloads and knows nothing of their meaning. |
| `mailfeed` (module root) | The coordinating layer: follow, capture, refresh, prune, and the web UI handlers. It is the only package that imports the domain packages. |
| `cmd/mailfeed` | `main`: reads the settings, wires the collaborators, runs the subcommands. |

- The names `mail`, `following`, `feed` and `journal`, and the binary and
  module name `mailfeed`, are **Owner (A)**.
- `mail` wraps the external API: `domain-first-packaging#wrap-external-at-boundary`.
- Domain packages never import each other, and the root coordinates them:
  `domain-first-packaging#no-sibling-domain-imports`.
- Each domain defines the events it decides and applies them, and
  `journal` stays ignorant of them: `boundary-communication#single-owner`
  and `#explicit-contract`.
- Exports start minimal and are shaped into a coherent surface:
  `intentionally-public#step-1` and `#step-5`.

### 6. Events first, feed files derived from them

Decided: every change is an event appended to a JSON Lines journal in the
state dir. Each line holds the events stored together in one write, and
is synced before anything acts on it. A cut-off last line is ignored.
Every file in the output dir is current state derived from the journal,
so it can be rebuilt from the journal at any time. **Owner-approved
call 1; `design-for-replay`.**

The events:

| Event | Decided by | Holds |
|---|---|---|
| `following.Followed` | `following` | mailbox id, folder name, parent path, directory path (choice 9), time |
| `following.Unfollowed` | `following` | mailbox id, time |
| `following.Checked` | `following` | mailbox id, the JMAP change-tracking state as an opaque string, time of the check |
| `feed.EntriesCaptured` | `feed` | directory path, `initial` or `live`, and the full entries (choice 11) |
| `feed.WeekArchived` | `feed` | directory path, ISO year and week |

The events store entry content, not only email ids. If the owner deletes
an email in Fastmail, its feed entry can still be rebuilt, and the
design avoids that loss. **`design-for-replay`, "Relying on another
system", case 3, accepted as call 1.**

Files in the output dir are written whole and swapped into place, so the
web server never serves a half-written feed. This keeps the projector
safe to rerun at any point (`design-for-replay` term "Current state").

### 7. One run at a time

Decided: every run (serve's buttons and save, and each CLI subcommand)
takes an exclusive lock on the state dir for the length of its work. A
run that can't get the lock fails at once. The CLI exits non-zero and
the page shows "another run is in progress; try again". The run that
was holding the lock is not disturbed. This busy failure has its own
identity, because the page answers it differently from other failures.

Why: the journal must have one writer, so that each line is one write
(`design-for-replay`, "Small systems too"). The identity rule is
`failure-identity#step-1`.

### 8. Checking data from Fastmail where it enters

Decided: `mail` checks every field the code acts on and builds domain
types from the result. Fields nothing acts on are dropped. Source:
`scrub-on-entry` steps 2–6, `domain-first-packaging#wrap-external-at-boundary`.

- **Mailbox:** `id` is non-empty. `name` is non-empty. `parentId` is
  either empty or the id of another mailbox in the same response.
- **Email:**
  - `id` and `threadId` are non-empty.
  - `receivedAt` is a valid RFC 3339 instant, converted to UTC
    (`utc-computation#convert-to-utc-on-entry`).
  - The body has an HTML part or a text part.
  - `subject` may be empty, which gives the entry the title "(no subject)".
  - `from` may be empty, which gives the entry the author "unknown sender".

When one email in a batch is invalid, the valid ones are stored. The
invalid ones are reported one by one, by email id and subject, naming
each failed field and the rule it broke. A run reports at most 20 bad
emails per folder, and says how many it found in how many emails.
Source: **Owner (G)**, and `scrub-on-entry#step-4` for the cap and the
report.

A failure of the system, such as Fastmail being unreachable or the token
being refused, is not a violation. It stops that folder's work and is
reported alone (`scrub-on-entry#step-4`).

### 9. How a folder becomes a directory

Decided: when a folder is first followed, its name is slugged:
- lower-cased
- every run of characters other than `a–z`, `0–9` and `-` becomes one `-`
- leading and trailing `-` are trimmed
- an empty result becomes `folder`

The directory path is the slugs of its ancestors in Fastmail, then its
own slug, for example `lists/golang-nuts`. This holds whether or not the
ancestors are followed. The path is fixed in `following.Followed` and
never changes, even if the folder is renamed or moved in Fastmail. That
way feed URLs in the reader never break. **Owner (E).**

If the path is already taken by another followed folder, the new one
gets `-` plus the first 6 characters of its mailbox id appended.
Re-following uses the path from the first follow. This rule exists so
two folders never write into one directory.

### 10. Which emails are "new"

Decided: on refresh, a new email is any email that has appeared in a
followed folder since that folder's last check, read or unread,
including mail moved in from another folder. An email already in that
folder's feed is never added twice. **Owner (B).**

**At first follow,** the folder's change-tracking state is recorded as
its first check. All unread mail in the folder at that moment goes into
`initial-archive.xml`. Read mail that is already there is not captured.
**Owner's brief, item 3.**

**Unfollowing** stops refresh and prune for that folder, and its files
stay on disk unchanged. **Re-following** does not capture all unread
mail again. The next refresh carries on from the last check, so mail
that arrived while the folder was unfollowed is picked up. **Owner (t6).**

**When Fastmail can no longer say what changed** since a check (its
change state has expired), the refresh does two things:
- It takes every email in the folder received at or after that check's
  time and not already in the feed.
- It reports, for that folder, that mail moved in during the gap may
  have been missed.

This is a design call made to honour t6 without a full re-fetch. The
owner may correct it.

### 11. What an entry holds

Decided: **Owner (F)**, on the proposal made in the interview.

- **title:** the subject.
- **author:** the sender's name and address.
- **content:** the HTML body (`type="html"`), or the text body
  (`type="text"`) when there is no HTML part.
- **id:** `urn:mailfeed:email:<emailId>`. It is stable across rebuilds.
- **link** (`rel="alternate"`): the message link template (choice 4)
  filled in.
- **updated/published:** when the tool captured the entry (choice 12).

### 12. Which time decides age

Decided: an entry's age, and the ISO week it belongs to, come from when
`mailfeed` captured it, not from the email's `receivedAt`. Mail moved
into a folder late still gets its week in `feed.xml`. **Owner (C)**. The
design document has to say which of the two times it keeps:
`utc-computation#convert-to-utc-on-entry`.

Each run reads the clock once in the coordinator and passes that instant
to every computation that needs it. **`time-in-tests#clock-in-coordination-only`.**

### 13. Which zone decides a week

Decided: ISO weeks are worked out in UTC. Archive file names are read by
programs following links, not against one person's clock. **Owner-approved
call 3; `utc-computation#utc-unless-one-zone-matters`.** The owner has
left zone, country and locale undecided, so the guidance's default
holds.

### 14. The files for a followed folder

Decided: **Owner's brief, item 5, and Owner (D).** Every document is an
Atom feed with the RFC 5005 namespace
`xmlns:fh="http://purl.org/syndication/history/1.0"`.

**Files**

| File | Holds | Links |
|---|---|---|
| `initial-archive.xml` | Every entry captured at first follow, newest first. | `fh:archive`; `self`; `current` → `feed.xml`; no `prev-archive` |
| `archive-<YYYY>w<WW>.xml` | The `live` entries captured in that ISO week (UTC). `WW` is two digits, e.g. `archive-2026w05.xml`. | `fh:archive`; `self`; `current` → `feed.xml`; `prev-archive` → the next older archive in the chain |
| `feed.xml` | The `live` entries captured in weeks not yet archived, newest first. Empty right after first follow. | `self`; `prev-archive` → the newest archive |

- Every link is absolute: base URL + directory path + file name.
- Each document's `id` is its own `self` URL.
- Each document's `title` is the folder name at first follow.
- Each document's `updated` is:
  - the newest entry's capture time, or
  - for an empty `feed.xml`, the time the folder was first followed or
    last pruned, whichever is later.

**Prune**

- Prune works on every followed folder.
- It archives each ISO week, before the current one, that has `live`
  entries still in `feed.xml`. It archives them oldest first, and each
  archive becomes the newest in the chain: its `prev-archive` is what
  `feed.xml` pointed to before, and `feed.xml` then points to it.
- Weeks with no entries get no file.
- After a prune, `feed.xml` holds only the current week.
- Running prune again in the same week changes nothing.
- Unfollowed folders are left alone. Their files stay frozen (t6).

### 15. Failures part way

Decided:

- **Refresh** works folder by folder. A failure in one folder is reported
  with that folder's name and does not stop the others. The run exits
  non-zero if any folder failed. **Owner-approved call 2;
  `failure-identity#step-4`.**
- **A first follow whose capture fails** still stores `following.Followed`.
  The folder shows as followed with "initial capture failed: <reason>".
  The next save, or the next refresh, tries the capture again before
  refreshing that folder. The stored event is handed to its reaction
  again (`design-for-replay` rule 5).
- **Followed folders that no longer exist** in Fastmail are reported as
  failed by every refresh, by name, and their files are left alone.
  Nothing handles this differently, so it gets no identity
  (`failure-identity#step-1`).
- **Every message** names the folder, the values involved and what was
  expected (`failure-identity#step-5`).
- **Only one failure has an identity:** busy (choice 7). Tests check that
  identity and the facts in each message, never the wording
  (`failure-identity#step-6`).

### 16. How it is tested

Decided:

**Black-box tests with Playwright.** The owner's "E2E tests" are
black-box integration tests in the guidance's terms, because Fastmail is
stubbed:
- Each test builds and runs the real `mailfeed` binary against a fake
  JMAP HTTP server.
- It drives the UI in a browser, runs the CLI subcommands, and reads the
  output dir.

This is **Owner's brief** plus owner-approved call 6, under
`testing#layer-by-what-you-verify` and
`testing__black-box-integration#real-inside-stub-outside`. No test talks
to Fastmail (**Owner's brief**).

**Per-test isolation.** Each test starts its own fake JMAP server, state
dir, output dir and port. Tests run in parallel. **`isolated-test-execution#step-1`,
`testing__black-box-integration#scope-data-per-test`.**

**Budget.** Each story gets one happy-path and one unhappy-path black-box
test. **`testing__black-box-integration#one-happy-one-unhappy`.** Tests
are grouped by feature: `folders`, `follow`, `refresh`, `prune`
(`#organize-by-feature`).

**The fake JMAP server** is a Go program in `internal/fakejmap`. It
answers from responses captured from Fastmail, with personal data
replaced by made-up data. A test can add a message to a mailbox, so a
refresh sees new mail. A later call depends on an earlier one, which
makes it a stateful double (`test-data-builders#step-2`).

**Contract tests for `mail`** (`testing__contract#step-2`;
`compliance-test-suites#step-1`, since a stateful double counts as a
second implementation):
- They cover exactly the JMAP calls and fields `mailfeed` uses, and run
  against the fake server in CI.
- The same suite runs by hand against Fastmail with `MAILFEED_LIVE_TOKEN`
  set, to check and re-capture responses.
- CI never sets `MAILFEED_LIVE_TOKEN`.

**Aged data in prune tests.** Black-box prune tests don't set a clock.
They write a journal file whose entries were captured years ago, before
the binary starts, and check that those weeks get archived. The journal
format is a stored contract anyway. **`time-in-tests#how-tests-get-times`
case 2 and `#fixed-times-far-from-boundaries`.**

**Unit tests.** Computation is tested with real values and no doubles
(`testing__unit#step-2`):
- `feed`: entry and document construction, week grouping, the archive
  chain, and idempotent prune.
- `following`: slugs, path collisions, and the follow/unfollow diff of a
  saved form.
- `mail`: scrubbing.

Week grouping is tested with instants just across a UTC date boundary,
written in zones east and west of UTC
(`utc-computation#test-east-and-west`). The suite runs with `TZ` set to
`Europe/Helsinki` and again to `America/New_York`
(`utc-computation#run-tests-in-other-zones`).

Coordinators get N+1 tests with every collaborator replaced
(`testing__unit#step-3`). Decision tables with 3 or more cases are
parameterized (`parameterized-test-structure`). Assertions compare
whole documents and whole events (`whole-object-assertion`). Builders
for entries, mailboxes and messages sit under one entry point,
`internal/a`, with named edge cases: no subject, no sender, text-only
body, and a capture time just past a UTC week boundary
(`test-data-builders`).

**Order of work.** Each story starts with its failing black-box test,
then coordinator tests, then computation
(`testing__outside-in-loop`). Structural and behavioural changes go in
separate commits (`tidy-or-change`).

### 17. Flags

Decided: no feature flags. Everything is new and nobody uses it yet.
**Owner-approved call 10; `flag-your-changes#step-1`.**

### 18. Slices

Decided:

- **Slice 0 is needed**, because this is a new service and deploy path
  the codebase has never run. **Owner-approved call 9;
  `thin-vertical-slice#needs-slice-zero`.**
- **The business work is cut by what the owner does:** see folders,
  choose folders, get feeds, refresh, prune. Each slice crosses every
  layer and ends at something the owner can see. Following a folder is
  split from its first capture because together they are too large to
  review in one change: the journal, the selection form, scrubbing, the
  Atom documents and the projector all land at once.
- **All slices are vertical.** Who decided: design call under
  `thin-vertical-slice#one-slice-not-split` case 2 and
  `#slice-one-useful-sooner`.

## Stories

Every story's acceptance criteria include the tests choice 16 calls for:
- its black-box happy and unhappy paths
- unit tests for each new computation
- N+1 tests for each new coordinator

### Slice 0: the service starts and answers (slice 0)

The owner can start `mailfeed serve` and see a page. Nothing talks to
Fastmail yet.

- Go module `mailfeed` with `cmd/mailfeed`. `mailfeed serve` reads
  `--listen` (default `127.0.0.1:8080`) and serves `GET /`: an HTML page
  titled "mailfeed" with an empty `<main>`.
- `mailfeed` with no subcommand, or an unknown one, prints usage naming
  `serve`, `refresh` and `prune`, and exits with status 2.
- A Playwright project (`e2e/`) builds the binary once per run. A helper
  starts it on a free port with a fresh temp state dir and output dir.
  One test loads `/` and sees the title.
- One command runs `go test ./...` and the Playwright suite. CI runs it
  twice: with `TZ=Europe/Helsinki` and with `TZ=America/New_York`.
- No business code: no JMAP, no journal.

### Slice 1: see my Fastmail folders, nested (vertical)

The owner opens the page and sees every Fastmail folder in its real
nesting.

- `mailfeed serve` needs `MAILFEED_TOKEN` and `--session-url`. A missing
  setting fails at startup with a message naming it.
- `GET /` fetches the JMAP session, then `Mailbox/get`.
  - It shows the folders as nested `<ol>` elements, one `<li>` per
    folder.
  - Each `<li>` holds a checkbox named `mailbox` with value = mailbox
    id, a `<label>` with the folder name, and its children's `<ol>`.
  - Siblings are ordered by JMAP `sortOrder`, then by name.
  - All boxes are unchecked in this slice.
- `mail` checks mailboxes as in choice 8.
  - A response with an invalid mailbox shows the valid folders, plus a
    notice listing each invalid one by id with its failed fields.
  - A `parentId` that points nowhere counts as invalid.
- If Fastmail is unreachable or the token is refused, the page shows a
  notice. It names the session URL and the HTTP status or connection
  error, and shows no folders.
- `internal/fakejmap` exists:
  - It serves a captured, anonymised session and `Mailbox/get` response
    with at least three levels of nesting.
  - It requires the bearer token the test gives it.
- The `mail` contract tests for session and `Mailbox/get` run against it.
- **Black-box happy path:** the nested `<ol>` structure and names match
  the fixture.
- **Black-box unhappy path:** the fake refuses the token, and the page
  shows the notice and no folders.

### Slice 2: choose folders and keep the choice (vertical)

The owner checks and unchecks folders, saves, and the choice is still
there after a reload or a restart.

- The page is a `<form method="post" action="/following">` with a
  *Save* button. Followed folders render checked.
- On save, the coordinator works out which folders were followed and
  which unfollowed, compared with the current state. It takes the state
  dir lock (choice 7), stores `following.Followed` and
  `following.Unfollowed` events in one journal write, and redirects to
  `/`.
- A `following.Followed` event carries the directory path from
  choice 9. Re-following a folder reuses the path from its first follow.
- The `journal` package:
  - appends JSON Lines under `--state-dir`, one line per write, synced
    before returning
  - ignores a cut-off last line on read
  - knows nothing of event meanings
- `following` rebuilds its current state from the journal at startup
  and after each write.
- A busy lock shows "another run is in progress; try again" and stores
  nothing.
- No feed files and no email fetching in this slice. The page shows
  "feed not created yet" beside each followed folder.
- **Black-box happy path:** check two folders, one nested, and save.
  Reload: both are checked. Restart the binary: both are still checked.
  Uncheck one and save: only the other is checked.
- **Black-box unhappy path:** the test holds the state dir lock and
  saves. The page shows the busy notice, and after the lock is released
  a reload shows no change.
- Unit tests:
  - slug rules: punctuation, unicode, empty result, path collision with
    the id suffix
  - the follow/unfollow diff, as a table

### Slice 3: get feeds for a newly followed folder (vertical)

Following a folder for the first time creates its directory,
`initial-archive.xml` with all its unread mail, and an empty `feed.xml`.
The owner can subscribe in the feed reader.

- `serve` also needs `--base-url`, `--message-url` and `--output-dir`.
- After a save that stores `following.Followed` for a folder with no
  initial capture yet, the coordinator does the following:
  - reads the clock once
  - asks `mail` for the folder's change state and all unread emails in
    it
  - stores `feed.EntriesCaptured` (kind `initial`) and
    `following.Checked` in one write
  - writes the folder's files
- The files follow choices 11 and 14:
  - `<output>/<path>/initial-archive.xml` holds all captured entries,
    newest first, and is an archive.
  - `<output>/<path>/feed.xml` has no entries and its `prev-archive` is
    the absolute URL of `initial-archive.xml`.
  - Every link is absolute.
  - Files are written whole and swapped into place.
- Re-following a folder captures nothing. Its existing files are
  untouched (t6).
- An unread email that fails choice 8 is left out. The others are
  stored, and the page lists the bad one by email id and subject with
  its failed fields (G). At most 20 are listed per folder, with the
  count found.
- A Fastmail failure during capture still keeps the folder followed.
  The page shows "initial capture failed: <reason>", and the next save
  retries (choice 15).
- Beside each followed folder, the page shows the absolute URL of its
  `feed.xml`.
- `internal/fakejmap` gains `Email/query`, `Email/get` and the
  change-state call, with captured, anonymised messages:
  - HTML-only, text-only, no subject, read and unread
  - one with no `receivedAt`
- The `mail` contract tests are extended to cover them.
- Unit tests in `feed`:
  - entry construction, including the HTML-or-text and missing
    subject/sender rules
  - the `initial-archive.xml` and empty `feed.xml` documents, compared
    as whole parsed documents
- **Black-box happy path:** follow a nested folder with 3 unread and 2
  read emails. The files appear at the slugged path.
  `initial-archive.xml` has exactly the 3 unread entries, with titles,
  authors, content and links as fixture and template dictate.
  `feed.xml` is empty and links correctly.
- **Black-box unhappy path:** follow a folder whose unread mail includes
  the email with no `receivedAt`. The valid ones are in the archive, and
  the page lists the bad one by id and subject.

### Slice 4: refresh (vertical)

New mail in followed folders shows up in `feed.xml`, from cron or from
the *Refresh* button.

- `mailfeed refresh` (same settings as serve, minus `--listen`) and a
  *Refresh* button (`POST /refresh`) run the same coordinator.
- The coordinator takes the lock, reads the clock once, and handles each
  followed folder in turn:
  1. If its initial capture never succeeded, do that first (slice 3).
  2. Ask `mail` what was added since the folder's last
     `following.Checked`.
  3. Fetch those emails, minus any already captured for the folder.
  4. Store `feed.EntriesCaptured` (kind `live`) and a new
     `following.Checked` in one write.
  5. Rewrite `feed.xml`.
- Read, unread and moved-in emails all count (B). Unfollowed folders are
  skipped, and their files stay byte-for-byte unchanged.
- A re-followed folder picks up mail that arrived while it was
  unfollowed (t6). If Fastmail can't calculate changes since the last
  check, the fallback from choice 10 applies, with its per-folder
  warning.
- A folder that fails is reported by name with its reason. The other
  folders still refresh. A deleted folder is reported as failed.
  - The CLI prints one line per folder (`<path>: N new` or
    `<path>: failed: …`) and exits 1 if any failed, 0 otherwise.
  - The button shows the same lines on the page.
- `internal/fakejmap` lets a test add a message to a mailbox or move
  one between mailboxes. It also lets a test make one mailbox fail.
- **Black-box happy path:** follow a folder, add one unread and one read
  message, and move one in from another folder. Run `mailfeed refresh`.
  `feed.xml` holds exactly those 3 entries, newest first, and its
  `prev-archive` is unchanged. A second refresh adds nothing.
- **Black-box unhappy path:** follow two folders and make one fail at
  the fake. Refresh via the button: the page reports the failure by
  folder name, the healthy folder's `feed.xml` gained its new mail, and
  the CLI form exits 1.
- Coordinator N+1 tests, plus unit tests for the "not already captured"
  filter.

### Slice 5: prune (vertical)

Last week's entries move into weekly archives, and `feed.xml` holds only
this week, from cron or the *Prune* button.

- `mailfeed prune` and a *Prune* button (`POST /prune`) run the same
  coordinator:
  1. Take the lock and read the clock once.
  2. For each followed folder, ask `feed` which ISO weeks (UTC) before
     the current one still hold `live` entries in `feed.xml`.
  3. Store one `feed.WeekArchived` per week, oldest first, in one write.
  4. Write the new archives and rewrite `feed.xml`, following choice 14.
- Chain rule:
  - A new archive's `prev-archive` is what `feed.xml` pointed to before.
  - `feed.xml` then points to the newest archive.
  - The oldest archive points to `initial-archive.xml`.
- Weeks with no entries produce no file. A second prune in the same week
  stores nothing and changes no file. Unfollowed folders are untouched.
- Output lists each archive written per folder, or `<path>: nothing to
  prune`.
- Unit tests in `feed`, as a table:
  - week grouping with instants just across UTC Monday 00:00, written at
    UTC+2 and UTC−5
  - week 53 and the ISO-year boundary, e.g. 2026-12-31 in `2026w53`
  - multi-week chaining
  - idempotency
  - the empty current week
- **Black-box happy path:**
  - Start the binary on a journal written by the test. It holds a
    followed folder with an initial capture, plus live entries captured
    in two different weeks of 2019 and one in a far-future week.
  - Run `mailfeed prune`. Two files `archive-2019wNN.xml` appear,
    chained `feed.xml` → newer 2019 → older 2019 →
    `initial-archive.xml`, all with absolute links and
    `fh:archive`.
  - `feed.xml` holds only the future-dated entry.
  - A second prune changes no file.
- **Black-box unhappy path:** the test holds the lock and runs
  `mailfeed prune`. It exits non-zero with the busy message, and no file
  changes.
