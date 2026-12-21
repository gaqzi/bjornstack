# mailfeed: design and stories

## What it is for

`mailfeed` turns chosen Fastmail folders into Atom feeds that the owner reads
in a feed reader. It runs on the owner's own machine. One page lists the
folders and has three buttons: **Save**, **Refresh** and **Prune**.

**User:** the owner, alone, on localhost.

**Out of scope**

- Changing anything in Fastmail, including marking email as read
- Login, or access from another machine
- Saving attachment files
- Scheduled or command-line refresh and prune
- Removing a single email from a feed or from the service's own copy (see
  "Known limits")

## How to read the decisions

"Decided by" is one of:

- **Owner**: the brief, or the numbered answer (A1 to A12) to my questions.
- **`strategy#step`**: the project guidance that settles it.
- **Design for Replay**: the tenet, with the violation id where one applies.
- **Agent**: no guidance or answer covers it. I chose it from the stated
  fact. The owner reviewed the draft and accepted these choices as written.

## Design choices

### 1. Purpose and access

| # | Decision | Decided by |
|---|---|---|
| 1.1 | Feeds are read by the owner in a feed reader. The XML files are written to disk and served over HTTP. | Owner, A1 |
| 1.2 | The service listens on `127.0.0.1` only and has no login. | Owner, A2 |
| 1.3 | Requests whose `Host` is not `127.0.0.1` or `localhost` get 403, and so do cross-origin POSTs. Without this, any website open in the owner's browser could press the buttons or read the email. | Agent, from A2: with no login, the browser is the way in |
| 1.4 | Fastmail is only read. The only JMAP methods used are `Mailbox/get`, `Email/query` and `Email/get`. | Owner, accepted from the "Already decided" table |
| 1.5 | An entry has subject, sender, received date and full body, with attachments listed by name. | Owner, A3 |

### 2. Parts and names

| # | Decision | Decided by |
|---|---|---|
| 2.1 | The service, Go module and binary are called `mailfeed`. | Owner, A11 |
| 2.2 | `mail` owns mailboxes and emails: the folder tree, and what makes an email usable. JMAP types never leave it. | `domain-first-packaging#name-for-domain`, `domain-first-packaging#wrap-external-at-boundary` |
| 2.3 | `subscription` owns which folders are selected and what has been fetched and archived for each. | Owner, A12 |
| 2.4 | `feed` owns entries, Atom files, output directory names, ISO weeks and the archive chain. | `domain-first-packaging#type-where-invariants-enforced` |
| 2.5 | `mail`, `subscription` and `feed` never import each other. The `mailfeed` package coordinates them, translates between their types, and holds the page and HTTP handlers. `cmd/mailfeed` only reads settings and wires the parts. | `domain-first-packaging#no-sibling-domain-imports` |
| 2.6 | Each domain has its own email type: `mail.Email` (scrubbed), `subscription.Email` (stored copy), `feed.Entry` (published). | `domain-first-packaging#type-where-invariants-enforced`, `domain-first-packaging#exports-extend-package-name` |
| 2.7 | Everything starts unexported, and is exported only when another package needs it. No shared helper package. | `intentionally-public#default-unexported`, `earned-abstraction#keep-duplication-under-three` |

```
cmd/mailfeed/           settings and wiring
internal/mailfeed/      Save, Refresh, Prune; page; HTTP handlers
internal/mail/          mailboxes and emails, over JMAP
internal/subscription/  selection, progress, stored events
internal/feed/          entries, Atom files, weeks, archive chain
e2e/                    Playwright tests, fake Fastmail
```

### 3. Settings

| Setting | Default | Meaning |
|---|---|---|
| `MAILFEED_TOKEN` | none, required | Fastmail API token. Never logged or shown. A read-only token is enough. |
| `MAILFEED_SESSION_URL` | `https://api.fastmail.com/jmap/session` | JMAP session address. |
| `MAILFEED_OUTPUT_DIR` | none, required | Where the XML files go. |
| `MAILFEED_STATE_DIR` | none, required | Where `events.jsonl` lives. Must not be inside the output directory. |
| `MAILFEED_PORT` | `8080` | Port on `127.0.0.1`. |

Decided by: Agent. The token goes in the environment so that it does not show
in the process list. A missing or invalid setting stops the service at start,
with a message naming the setting. The token is sent only over HTTPS or to a
loopback address.

### 4. Stored data

| # | Decision | Decided by |
|---|---|---|
| 4.1 | `events.jsonl` is the source of truth. The XML files are derived from it and can be rebuilt. | Design for Replay, `state-as-only-record` |
| 4.2 | Only `subscription` reads or writes `events.jsonl`. Only `feed` writes the output directory. | `boundary-communication#single-owner`, `boundary-communication#remove-back-doors` |
| 4.3 | The stored event holds the email's full content, because the owner sometimes deletes email in Fastmail. | Owner, A8 |
| 4.4 | Each line holds all events stored in one write and is synced before anything acts on it. A cut-off last line is ignored on reading and removed before the next append. Lines have no length limit, because they hold email bodies. | Design for Replay, `act-only-after-stored` |
| 4.5 | One process at a time: the service locks the state directory at start, and exits with a message if it is already locked. Within the process, Save, Refresh and Prune run one at a time. | Agent: two writers would corrupt the file |

**Events**

| Event | Holds |
|---|---|
| `folder selected` (first time only) | Mailbox ID, title (full mailbox path), output directory, IDs of emails already in the folder, copies of the unread emails |
| `folder deselected`, `folder reselected` | Mailbox ID |
| `email added` | Mailbox ID, copy of the email |
| `weeks archived` | Mailbox ID, the ISO weeks archived |

Every line carries an ID and one UTC time. That time is the "added" time of
each email in it.

### 5. What gets fetched

| # | Decision | Decided by |
|---|---|---|
| 5.1 | The first save of a folder fetches all its unread emails. | Owner, brief |
| 5.2 | Refresh adds every email it has not seen in that folder, read or unread. | Owner, accepted from the table |
| 5.3 | An older email moved into a selected folder counts as new. | Owner, A7 |
| 5.4 | So "new" is decided by email ID, not date. Refresh lists all IDs in the folder and takes those not yet known for it. The first save records the IDs already there, so old read email is not mistaken for new. | Agent, from A7: a date check would miss moved email |
| 5.5 | The first save lists all IDs first, then the unread IDs. An email arriving in between is then still added, not lost. | Agent, from 5.4 |
| 5.6 | Lists are read page by page. If the JMAP `queryState` changes between pages, the list restarts. After 3 attempts it fails. | Agent: a shifting list can skip an email |
| 5.7 | An email in two selected folders appears in both feeds. One that leaves a folder and returns is not added again. | Agent, from 5.4: IDs are tracked per folder |
| 5.8 | Unchecking a folder stops its refresh and prune and keeps its files. Checking it again does not repeat the first fetch. The next refresh adds what arrived meanwhile. | Owner, accepted from the table; last sentence follows from 5.4 |

### 6. Checking data from Fastmail

| # | Decision | Decided by |
|---|---|---|
| 6.1 | Only used fields are requested and checked, once, in `mail`. | `scrub-on-entry#classify-fields`, `scrub-on-entry#validate-at-boundary`, `scrub-on-entry#discard-unused-fields` |
| 6.2 | An email is usable when it has a valid `receivedAt`, and every text part listed in `htmlBody` has a body value that is not truncated. A missing subject, sender or body is allowed: shown as "(no subject)", "Unknown sender" and an empty body. | `scrub-on-entry#define-valid-values` |
| 6.3 | Usable emails are saved. Unusable ones are left out of the known IDs, so every refresh reports them until they are fixed or leave the folder. | Owner, A9 |
| 6.4 | The page lists at most 20 unusable emails, each with ID, subject and every problem, and says how many there are and how many emails were checked. | `scrub-on-entry#validate-at-boundary` |
| 6.5 | Every mailbox needs an ID, a name and a parent that exists, with no cycles. Otherwise the whole list is rejected. | `scrub-on-entry#validate-at-boundary` (default: reject the whole input) |
| 6.6 | An email deleted between listing and fetching is skipped without a report. | Agent: it is simply no longer there |

### 7. Time

| # | Decision | Decided by |
|---|---|---|
| 7.1 | **ISO weeks are computed in UTC.** The week only decides which file holds an entry. The reader follows the chain across files, so nobody needs a different answer in another zone. In practice, the week changes at midnight UTC, not at the owner's midnight. | `utc-computation#utc-unless-one-zone-matters` |
| 7.2 | An entry's week comes from when it was added to the feed, not when Fastmail received it. | Owner, A6 |
| 7.3 | Both times are kept: `published` is the received time and `updated` is the added time. Both are converted to UTC on entry and written with `Z`. | `utc-computation#convert-to-utc-on-entry`, `utc-computation#local-time-only-for-people` |
| 7.4 | The week function converts its input to UTC itself. | `utc-computation#compute-in-its-zone` |
| 7.5 | Save, Refresh and Prune each read the clock once and pass the time on as data. The clock is passed in where they are built. | `time-in-tests#clock-in-coordination-only`, `time-in-tests#controlled-clock-as-collaborator` |
| 7.6 | If the clock reads earlier than the last stored event, that event's time is used instead. | Agent: a clock set back could otherwise add an entry to an archived week |

### 8. Feed files

| # | Decision | Decided by |
|---|---|---|
| 8.1 | Each selected folder's directory mirrors its place in the mailbox tree. A parent that is not selected is a plain directory with no feed. | Owner, brief |
| 8.2 | A directory is fixed at the first save. Renaming or moving the mailbox does not change it. | Owner, A10 |
| 8.3 | A folder's directory goes under its nearest ancestor that already has a stored directory. Below that, or when there is none, current mailbox names are used. | Agent, from A10 |
| 8.4 | In directory names, `%`, `/`, `\`, control characters, a leading `.` and the dot of a final `.xml` are percent-encoded. A path already taken, ignoring case, gets ` (2)`, ` (3)` and so on. A name over 255 bytes makes that folder's save fail with a message. | Agent: mailbox names come from outside, and must not escape the directory or collide with a feed file |
| 8.5 | The first save writes `initial-archive.xml` with all unread emails, and an empty `feed.xml` whose `prev-archive` is `initial-archive.xml`. With no unread email the archive is still written, empty. | Owner, brief |
| 8.6 | Links are relative (`href="initial-archive.xml"`), so they work on disk and over HTTP. | Agent, from A1 |
| 8.7 | Archives carry `<fh:archive/>` and a `current` link to `feed.xml`. All files of a folder share one feed `id`. | Agent: RFC 5005 defines `prev-archive` and these with it |
| 8.8 | Feed and entry IDs are `urn:uuid` version 5: the feed's from account and mailbox ID, the entry's from account, mailbox and email ID. A rebuild gives the same IDs, so the reader shows no duplicates. | Agent, from 4.1 |
| 8.9 | A feed's `updated` is its newest entry's `updated`, or the folder's first save time when it is empty. Entries are sorted by added time, then received time, newest first, then by email ID. | Agent: the output must be the same on every rebuild |
| 8.10 | Body content is `type="html"`. HTML parts are used as they are, and plain text parts are escaped inside `<pre>`. Attachment names follow, escaped. Images embedded in the email are listed by name and do not display. | Owner, A3; form chosen by Agent |
| 8.11 | Files are served at `/feeds/<directory>/<file>` as `application/atom+xml`. Only feed files are served, with no directory listings. | Owner, A1; path chosen by Agent |

### 9. Prune

| # | Decision | Decided by |
|---|---|---|
| 9.1 | Prune moves whole weeks: every entry added in an ISO week before the current one. | Owner, A5 |
| 9.2 | Each such week with entries gets its own `archive-<ISO year>w<ISO week>.xml`, with a two-digit week, such as `archive-2027w01.xml`. Weeks without entries get no file. | Owner, brief; two digits chosen by Agent so files sort |
| 9.3 | The oldest new archive points to the `prev-archive` that `feed.xml` had. Each later one points to the one before it, and `feed.xml` points to the newest. | Owner, brief, extended to several weeks |
| 9.4 | An archived week is never reopened. | Owner, A5 and A6 |
| 9.5 | With nothing to move, prune stores no event, changes no file and says so. | Agent |

Example: `feed.xml` holds entries from 2026w52 and 2026w53, and prune runs in
2027w01.

```
before  feed.xml -> initial-archive.xml
after   feed.xml -> archive-2026w53.xml -> archive-2026w52.xml -> initial-archive.xml
```

### 10. Stopping halfway, and failures

| # | Decision | Decided by |
|---|---|---|
| 10.1 | Events are stored first, then files are written. | Design for Replay, `act-only-after-stored` |
| 10.2 | Files are written oldest archive first and `feed.xml` last, each to a temporary file that is synced and then renamed. A reader never meets a link to a missing file. | Owner, accepted from the table |
| 10.3 | At start, all files are rebuilt from the events and those that differ are written. Save, Refresh and Prune do the same for every folder they cover, even with no new events. This finishes any interrupted run. | Design for Replay, `state-only-from-projectors` |
| 10.4 | A folder's first save is one write: selection, known IDs and emails together. If its fetch fails, the folder stays unselected. | `scrub-on-entry#validate-at-boundary` (a failure part way saves nothing) |
| 10.5 | Each folder is stored on its own. A problem with one folder is reported against it, and the others continue. | `failure-identity#split-by-what-caller-acts-on` |
| 10.6 | If Fastmail cannot be reached or refuses the request, the run stops at once. Finished folders stay saved. The page shows that failure and names the folders not done. There is no automatic retry: the owner presses the button again. | `scrub-on-entry#validate-at-boundary`; no retry chosen by Agent |
| 10.7 | No failure gets an identity of its own, because the page shows them all the same way. Messages name what failed, the values and what was expected, and never the token. | `failure-identity#give-failure-identity`, `failure-identity#message-for-the-fixer` |
| 10.8 | Each button redirects back to the page, which shows the last result. The result is kept in memory and gone after a restart. Unusable emails return with the next refresh. | Agent |

### 11. The page

| # | Decision | Decided by |
|---|---|---|
| 11.1 | Mailboxes are nested `<ol>` lists, each with a labelled checkbox, ordered by JMAP `sortOrder`, then name. | Owner, brief; order chosen by Agent |
| 11.2 | One Save button for all checkboxes. Refresh and Prune use the saved selection, not unsaved ticks. | Owner, brief and A4 |
| 11.3 | Each selected folder links to its `feed.xml`, to copy into the feed reader. | Agent, from A1 |
| 11.4 | The folder list is read from Fastmail on each page load. If that fails, the page shows the failure in place of the list. | Agent |
| 11.5 | Save changes only the folders the page showed. A selected folder missing from the page keeps its state. | Agent: a missing checkbox must not look like an unchecked one |

### 12. Tests

| # | Decision | Decided by |
|---|---|---|
| 12.1 | Playwright tests cover the full flow. They never contact Fastmail: a fake answers JMAP over HTTP, and the building agent chooses how. | Owner, brief; `testing__black-box-integration#real-inside-stub-outside` |
| 12.2 | The fake fails the test on any JMAP method outside 1.4, which proves the service only reads. | Agent, from 1.4 |
| 12.3 | Recorded responses contain invented names, addresses and content, never the owner's real email. | Agent: they are stored with the code |
| 12.4 | One browser test each for Save, Refresh and Prune, with named steps, including one failure. Page states are unit rows of the view. | `testing__web-ui#browser-test-per-interaction`, `testing__web-ui#page-shown-failure-step`, `testing__web-ui#rest-as-unit-rows` |
| 12.5 | The prune test runs the whole flow across a week change, so the test starts the service with a clock it controls. The shipped program has no setting that changes the time. | `time-in-tests#how-tests-get-times`, `time-in-tests#controlled-clock-as-collaborator` |
| 12.6 | Feed construction, week grouping, the archive chain, directory names and email checks are unit tested with plain values, through exported functions, comparing whole results. | Owner, brief; `testing__unit#real-inputs-no-doubles`, `public-api-surface-testing#tests-outside-package`, `whole-object-assertion#assert-complete-object` |
| 12.7 | Save, Refresh and Prune are unit tested with every collaborator replaced: one success, and one error per call that can fail. The in-memory event log and the real one pass the same test suite. | `testing__unit#double-every-collaborator`, `testing__unit#n-plus-one-tests`, `compliance-test-suites#two-implementations-one-contract` |
| 12.8 | Week tests use times on both sides of UTC, and the whole suite runs twice: `TZ=Africa/Johannesburg` and `TZ=America/Bogota`. | `utc-computation#test-east-and-west`, `utc-computation#run-tests-in-other-zones` |
| 12.9 | Contract tests cover the three JMAP methods, and only the fields used, against the fake. No test runs against real Fastmail. | `testing__contract#identify-what-you-use`, `testing__contract#tests-against-stub`; Owner, brief |
| 12.10 | Every test has its own state directory, output directory, port and fake. | `isolated-test-execution#unique-identity-per-test` |
| 12.11 | Each story starts with its failing browser test, or black-box test when it adds no interaction. | `testing__outside-in-loop#happy-path-integration-test` |

### 13. Cutting the work

| # | Decision | Decided by |
|---|---|---|
| 13.1 | There is a slice 0, because this is a new service. It only proves the wiring. | `thin-vertical-slice#needs-slice-zero`, `thin-vertical-slice#slice-zero-wires-only` |
| 13.2 | The rest is cut by what can be used apart: Save, Refresh, Prune, then two special cases. All are vertical. None was cut for size. | `thin-vertical-slice#one-slice-not-split` (case 1) |
| 13.3 | Slice 1 is larger than the usual 500 lines and stays whole. A folder list that cannot be saved would be of no use. | `thin-vertical-slice#one-slice-not-split`, `thin-vertical-slice#slice-one-useful-sooner` |

### Known limits

- **No way to remove one email.** Deleting it in Fastmail leaves the copy in
  `events.jsonl` and in the feed. Design for Replay expects removal to be
  built in from the start. Leaving it out means one story less to build.
  Decided by: Owner, asked after the first draft: "I accept the limit: no
  story for removing a single email".
- **`events.jsonl` keeps growing** and holds email in plain text. The service
  creates it readable by the owner's account only.

## Stories

Build them in this order. Each one includes the unit tests its code needs.

### Story 0: The service starts (slice 0)

As the owner, I can start `mailfeed` and see that it runs.

**Acceptance criteria**

1. One documented command builds the binary, and one runs all tests.
2. With valid settings, `GET /health` on `127.0.0.1` answers 200.
3. A missing required setting stops the start with a non-zero exit code and a
   message naming the setting.
4. The port is not reachable on the machine's other addresses.
5. A Playwright test starts the shipped binary and opens `/health`.
6. The test command runs the suite in both time zones of 12.8.
7. `.bjornstack/conventions.md` records the test layers of section 12.

Not included: contacting Fastmail, writing files, any page.

### Story 1: Choose folders and read their unread email (slice 1, vertical)

As the owner, I tick folders, save, and read their unread email in my feed
reader.

**Acceptance criteria**

1. `/` shows all mailboxes as nested `<ol>` lists with labelled checkboxes, in
   the order of 11.1.
2. Ticking `Work/Invoices` and saving creates
   `Work/Invoices/initial-archive.xml` and `Work/Invoices/feed.xml`. `Work`
   gets no feed files of its own.
3. `initial-archive.xml` holds every unread email, and no read ones, with the
   content of 1.5 and the form of section 8. It has no `prev-archive`.
4. `feed.xml` has no entries, and its `prev-archive` is `initial-archive.xml`.
5. Both files are served under `/feeds/`, with the same bytes as on disk. The
   page links to `feed.xml`.
6. After a reload and after a restart, the saved boxes are still ticked.
7. Unticking and saving keeps the files. Ticking again does not fetch again or
   change `initial-archive.xml`.
8. A folder with an unusable email is not saved. The page names the email and
   its problems, and other folders are saved. (Story 4 changes this.)
9. If Fastmail fails during a save, the page says so and names the folders not
   saved. They stay unticked and have no files.
10. If the list itself cannot be read, the page shows why.
11. If the service stops after storing the events but before writing the files,
    the next start writes them.
12. A request with a foreign `Host`, or a cross-origin POST, gets 403.
13. A second `mailfeed` on the same state directory refuses to start.

**Tests**

- Browser, Save: "folder is saved and its feeds are served", "tick survives
  reload and restart", "Fastmail failure is shown and the folder stays
  unticked".
- Black box: criteria 11 to 13.
- Unit: feed construction (HTML, plain text, attachments, no subject, no
  sender, no unread), directory names (8.4), mailbox tree, email checks, page
  states, Save.
- Contract: the three JMAP methods, including lists longer than one page.

### Story 2: Refresh (vertical)

As the owner, I press Refresh and new email appears in my feeds.

**Acceptance criteria**

1. Refresh checks every selected folder and adds each email not seen there
   before to its `feed.xml`, read or unread.
2. An email received years ago and moved into the folder since the last check
   is added, with today's added time.
3. Email that was already in the folder and read at the first save is not
   added.
4. Refreshing again with nothing new changes no file.
5. `initial-archive.xml` and the `prev-archive` of `feed.xml` do not change.
6. The page shows how many emails were added to each folder.
7. If Fastmail fails part way, folders already done keep their new email. The
   page shows the failure and names the folders not checked. Pressing Refresh
   again completes them without duplicates.
8. A folder with an unusable email gets nothing added, and the page names the
   email. Other folders continue. (Story 4 changes this.)
9. A selected folder that no longer exists in Fastmail is reported, and other
   folders continue.

**Tests**

- Browser, Refresh: "new email appears in the served feed", "Fastmail failure
  is shown and the feed is unchanged".
- Unit: which emails are new (new, moved in, returned, already read, in two
  folders), entry order, Refresh.

### Story 3: Prune (vertical)

As the owner, I press Prune and `feed.xml` keeps only the current week.

**Acceptance criteria**

1. Prune covers every selected folder and moves entries as in section 9.
2. An entry added on Sunday 2027-01-03 at 23:59 UTC moves when prune runs on
   Monday 2027-01-04 at 00:00 UTC.
3. Entries added on 2027-01-01 go to `archive-2026w53.xml`.
4. After prune, following `prev-archive` from `feed.xml` reaches every
   archive once, newest to oldest, and ends at `initial-archive.xml`. No entry
   is lost or repeated.
5. Files archived earlier do not change.
6. Pressing Prune again in the same week changes no file, and the page says
   there was nothing to move.
7. The page shows which archives were made for each folder.
8. If an archive cannot be written, the page says so and `feed.xml` is
   unchanged. Once the cause is gone, pressing Prune again finishes the job.

**Tests**

- Browser, Prune, with a controlled clock: save on 2026-12-30, refresh on
  2026-12-31, prune on 2027-01-04. Steps: "archive that cannot be written is
  shown and the feed is unchanged" (a directory stands where the archive file
  belongs), then "prune finishes and the chain reaches the initial archive".
- Unit, weeks: `2027-01-04T00:30:00+02:00` is 2026w53, and
  `2027-01-03T21:00:00-05:00` is 2027w01, along with criteria 2 and 3.
- Unit, chain: one week, several weeks, a gap between weeks, nothing to move,
  a second prune in a later week.
- Unit: a clock set back (7.6), Prune.

### Story 4: One bad email does not block a folder (vertical)

As the owner, I get all usable email even when one is broken, and I keep being
told about the broken one.

**Acceptance criteria**

1. At first save and at refresh, usable emails are saved and unusable ones are
   left out. This replaces Story 1 criterion 8 and Story 2 criterion 8.
2. The page lists each unusable email with its folder, ID, subject and every
   problem.
3. Every refresh reports it again until it is usable or gone from the folder.
4. When it becomes usable, the next refresh adds it to `feed.xml`, even if it
   was first seen at the first save.
5. With 25 unusable emails, the page shows 20 and says that 25 were found,
   and how many emails were checked.

**Tests**

- No new browser test, because there is no new interaction.
- Black box, over HTTP: a refresh with one good and one bad email, then again
  after the bad one is fixed.
- Unit: several problems in one email, the limit at 20 and 21, page states.

### Story 5: Folders renamed, moved or deleted in Fastmail (vertical)

As the owner, I can reorganise Fastmail without breaking my feed reader.

**Acceptance criteria**

1. After a selected mailbox is renamed or moved, refresh and prune keep using
   its original directory and URL. The page shows its new name and place.
2. A new subfolder of a renamed selected mailbox goes inside the original
   directory (8.3).
3. A new mailbox whose path is already taken gets ` (2)`. The existing files
   do not change.
4. A selected mailbox deleted in Fastmail is listed under "No longer in
   Fastmail", with a ticked checkbox and its feed link. Its files are still
   served.
5. Unticking and saving it stops the reports. Its files stay.

**Tests**

- No new browser test, because there is no new interaction.
- Black box, over HTTP: refresh after a rename still updates the original URL.
- Unit: directory choice for criteria 2 and 3, page state for criterion 4.
