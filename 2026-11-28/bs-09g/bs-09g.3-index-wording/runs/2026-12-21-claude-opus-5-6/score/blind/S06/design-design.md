# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds. The owner ticks
folders on a web page. mailfeed writes one feed per folder, with weekly
archives, into a directory that the owner's existing web server serves to
FreshRSS.

- **User:** the owner only.
- **Status:** nothing is built yet.

**Contents:** [Scope](#scope) · [Design choices](#design-choices) ·
[Reference](#reference) · [Stories](#stories) ·
[Risk to check](#risk-to-check-freshrss-and-archives)

## Scope

**In scope**

- Show all mailboxes nested, with checkboxes, and save the ticks.
- On the first save of a folder, put its unread mail in
  `initial-archive.xml` and create an empty `feed.xml`.
- Refresh and prune, from buttons and from commands.
- Rebuild every XML file from local data.

**Out of scope**

- Serving the feeds. The owner's static web server does that, including
  any access control. The files hold full private mail.
- A schedule inside the service. Cron or a systemd timer runs the commands.
- Changing anything in Fastmail.
- Attachments and images embedded in a mail (`cid:` links). Remote images
  stay as links in the HTML.
- A login for the page.
- Removing a stored mail from the feeds. Deleting it in Fastmail does not
  remove it here. See choice 9.

## Design choices

The "Decided by" column uses these forms:

- **Brief:** the owner's first request.
- **Answer N:** the owner's answer to question N.
- **Accepted list:** proposed to the owner with its source, and accepted.
- **`strategy#step`:** a step in the engineering guidance.
- **Default:** neither the guidance nor an answer settles it. The designer
  picked it, and the owner can change it.

### Code and names

| # | Choice | Decision | Decided by |
|---|---|---|---|
| 1 | Names | Service `mailfeed`. Packages `mailbox`, `subscription` and `feed`. | Answer 8 |
| 2 | What each package owns | `mailbox`: the folder tree and mails read from Fastmail. `subscription`: ticks, each folder's output path, and which mails were there at the last check. `feed`: entries, `feed.xml`, the archives and their links. | Answer 8; `domain-first-packaging#type-where-invariants-enforced` |
| 3 | How packages connect | The three never import each other. The root package `mailfeed` coordinates them, and holds the page and the event log. `cmd/mailfeed` is the program. | Accepted list; `domain-first-packaging#no-sibling-domain-imports` |
| 4 | JMAP types | They stay inside `mailbox`, which returns its own types. | Accepted list; `domain-first-packaging#wrap-external-at-boundary` |
| 5 | Logic and wiring | Comparing mail lists, choosing paths, working out weeks and building XML are pure functions. Coordinators only call and pass on. | Compute or Coordinate tenet |

### Data and failures

| # | Choice | Decision | Decided by |
|---|---|---|---|
| 6 | Source of truth | One append-only file, `events.jsonl`. Ticks, checks, added mails and prunes are events. Everything else is built from them. | Accepted list; Design for Replay tenet |
| 7 | Mail content | Each added mail's subject, sender, received date and full HTML are stored in its event, so feeds survive deletion in Fastmail. | Answers 1 and 6 |
| 8 | Who writes what | Only `feed` writes XML. Only the root package writes the log. Each domain package defines its own events. | Accepted list; `boundary-communication#single-owner` |
| 9 | Removing stored mail | Not built. The tenet expects removal events ("tombstones") from the start, and this leaves them out because nobody asked for removal. A new event type can add it later. | Default |
| 10 | Stopping halfway | Events are synced to disk before any XML changes. The next operation finishes any unwritten files first. Each file is replaced in one step, an archive before the `feed.xml` that links to it. | Accepted list; Design for Replay `act-only-after-stored` |
| 11 | Two runs at once | A page action or command holds a lock file in the state directory. Another waits up to 60 seconds, then fails with a message and changes nothing. | One writer: `boundary-communication#single-owner`. The 60 seconds: Default |
| 12 | Bad mail | Save the rest and report the bad ones. A bad mail is tried again on each refresh. At most 20 are listed, with the total. | Answer 7; limit from `scrub-on-entry#validate-at-boundary`. Retrying: Default |
| 13 | Bad mailbox list | The whole list is rejected and nothing is saved, because the tree cannot be trusted. | `scrub-on-entry#validate-at-boundary` |
| 14 | One folder fails | The other folders continue. Each failure is reported with its folder. | `failure-identity#split-by-what-caller-acts-on` |
| 15 | Error types | No special error types. The page shows every failure and the commands print it, so no caller treats one differently. Messages name the folder or file and the cause. | `failure-identity#give-failure-identity`, `#message-for-the-fixer` |

### Folders and feeds

| # | Choice | Decision | Decided by |
|---|---|---|---|
| 16 | What a tick covers | That one folder, not its subfolders. Unticked parents exist only as directories on the path. | Brief: "selected mailboxes" |
| 17 | Unticking | Refresh and prune skip the folder and its files stay. Ticking again does not repeat the initial archive; the next refresh adds what arrived since the last check. | Accepted list. Prune skipping it: Default |
| 18 | Renamed or moved folder | It keeps the output path from its first tick. The feed title stays too. | Answer 7. Title: Default |
| 19 | Folder gone from Fastmail | Refresh reports it and continues. Its files stay. The page lists it separately so it can be unticked. | Default |
| 20 | What is new on refresh | Mail in the folder now that was not there at the last check, read or unread, including mail moved in. | Answer 5 |
| 21 | Duplicates | A mail is never added twice to one folder's feed. A mail in two selected folders appears in both feeds. | Answer 5 |
| 22 | When items leave `feed.xml` | At the first prune after the ISO week they were added in has ended. | Answer 3 |
| 23 | Which date sets the week | The date the item was added to the feed. Entries show the received date. | Answer 4 |
| 24 | Time zone | UTC everywhere. The files are read by programs, and no person's clock decides the week. The clock is converted to UTC when read. | Accepted list; `utc-computation#utc-unless-one-zone-matters`, `#convert-to-utc-on-entry` |
| 25 | Several weeks due | One archive per ISO week that has entries, linked oldest to newest. | Accepted list; Brief |
| 26 | Clock set back | If the clock reads earlier than the last event, the operation fails and saves nothing. This keeps finished archives closed. | Default |

### Running it

| # | Choice | Decision | Decided by |
|---|---|---|---|
| 27 | Triggers | Page buttons, plus `mailfeed refresh` and `mailfeed prune`. | Answer 2 |
| 28 | Rebuilding | A `mailfeed rebuild` command. | Need: answer 6. As a command: Default |
| 29 | Base URL | A setting. | Answer 1 |
| 30 | Settings | Environment variables, so the service and cron can share one file. | Default |
| 31 | Page access | Listens on `127.0.0.1:8080` unless set otherwise. No login. Form posts from other sites are refused. Use a tunnel or an authenticated proxy to reach it from another machine. | One user: answer 1. The rest: Default |
| 32 | Fastmail access | Read-only. mailfeed calls no JMAP method that changes data. | Accepted list |

### Testing and cutting the work

| # | Choice | Decision | Decided by |
|---|---|---|---|
| 33 | E2E tests | Playwright drives the real program, with JMAP replaced over HTTP. The builder picks the tool. | Brief; `testing__black-box-integration#real-inside-stub-outside` |
| 34 | How many browser tests | One each for Save, Refresh and Prune. Their cases are named steps, with one failure step each. | `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step` |
| 35 | Command tests | One success and one failure test through the real program. | `testing__black-box-integration#one-happy-one-unhappy` |
| 36 | Unit tests | Logic uses real values. Coordinators have every collaborator replaced. Tests use only exported names. | Brief; `testing__unit#real-inputs-no-doubles`, `#double-every-collaborator`; `public-api-surface-testing#tests-outside-package` |
| 37 | Time in tests | Logic takes the time as an argument. The prune E2E test starts from an event log with dates years back. The program has no "fake now" setting. | `time-in-tests#how-tests-get-times`, `#controlled-clock-as-collaborator` |
| 38 | Time zones in tests | Week tests use times east and west of UTC. The Go tests run under both `TZ=Etc/GMT-2` and `TZ=Etc/GMT+5`. | `utc-computation#test-east-and-west`, `#run-tests-in-other-zones` |
| 39 | JMAP contract | Tests check the requests sent and the fields read, against RFC 8620 and RFC 8621. No live contract test. | `testing__contract#identify-what-you-use`, `#validate-against-artifact` |
| 40 | In-memory event log for tests | It passes the same test suite as the real log. | `compliance-test-suites#two-implementations-one-contract` |
| 41 | Slice 0 | Yes: this is a new service. It only proves the program starts and answers. | Accepted list; `thin-vertical-slice#needs-slice-zero` |
| 42 | The cut | Choosing folders and getting feeds are separate stories: two user steps, too large to review together. After that, one story per action. All are vertical. | `thin-vertical-slice#one-slice-not-split`, `#slice-one-useful-sooner` |

## Reference

### Settings

| Variable | Required | Meaning |
|---|---|---|
| `MAILFEED_TOKEN` | For `serve` and `refresh` | Fastmail API token with read-only mail access. Never logged or shown. |
| `MAILFEED_BASE_URL` | Yes | Absolute `http` or `https` URL where the output directory is served. A trailing slash makes no difference. |
| `MAILFEED_OUTPUT_DIR` | Yes | Where feeds are written. Directories use mode 0755 and files 0644, so the web server can read them. |
| `MAILFEED_STATE_DIR` | Yes | Holds the log, lock and progress file, with files at mode 0600. Must not be the output directory or inside it. |
| `MAILFEED_LISTEN` | No | Defaults to `127.0.0.1:8080`. |
| `MAILFEED_SESSION_URL` | No | Defaults to `https://api.fastmail.com/jmap/session`. Tests point it at the stand-in. |

A command checks its settings at startup, reports every problem at once and
exits with status 1.

### Output files

```text
<output>/News/                    container only, if News is not ticked
<output>/News/Go/feed.xml
<output>/News/Go/initial-archive.xml
<output>/News/Go/archive-2026w51.xml
```

A folder's path is set at its first tick, from the mailbox names, root first:

1. Replace `/`, `\` and control characters with `_`.
2. Replace an empty name, `.` or `..` with `_`.
3. Cut a name to 200 bytes, at a character boundary.
4. Add `_` to a name ending in `.xml`, so it cannot clash with a feed file.
5. If another mailbox already has the resulting path, add `-<mailbox id>`.

Week numbers always have two digits, as in `archive-2026w05.xml`. The year is
the ISO year: 1 January 2027 falls in `2026w53`.

### Links between files

After prunes of weeks 49 and 51, with nothing added in week 50:

```text
feed.xml → archive-2026w51.xml → archive-2026w49.xml → initial-archive.xml
```

Each arrow is a `prev-archive` link. `initial-archive.xml` has none.

### Feed format

Files are Atom (RFC 4287) with archive links (RFC 5005).

```xml
<feed xmlns="http://www.w3.org/2005/Atom"
      xmlns:fh="http://purl.org/syndication/history/1.0">
  <id>urn:uuid:…</id>
  <title>News / Go</title>
  <updated>2026-12-14T08:00:00Z</updated>
  <link rel="self" href="https://feeds.example.org/News/Go/archive-2026w51.xml"/>
  <link rel="current" href="https://feeds.example.org/News/Go/feed.xml"/>
  <link rel="prev-archive" href="https://feeds.example.org/News/Go/archive-2026w49.xml"/>
  <fh:archive/>
  <entry>
    <id>urn:uuid:…</id>
    <title>Go 1.26 is released</title>
    <author><name>Go Team</name><email>news@example.org</email></author>
    <published>2026-12-14T07:41:00Z</published>
    <updated>2026-12-14T07:41:00Z</updated>
    <content type="html">…</content>
  </entry>
</feed>
```

- `feed.xml` has no `fh:archive` or `current` link.
- **IDs:** version 5 UUIDs in the RFC 4122 URL namespace. The feed's name is
  `mailfeed/<account id>/<mailbox id>`, and an entry adds `/<email id>`. All
  files of one folder share the feed ID. IDs do not depend on the base URL.
- **Entry dates:** `published` and `updated` both hold the received date. The
  date added is kept only in the event log.
- **Feed `updated`:** the latest date added among the file's entries, or the
  date the feed was created if it has none.
- **Order:** by date added, then received date, then email ID, oldest first.
  Refresh therefore appends at the end.
- **Missing subject:** `(no subject)`. **Missing sender:** `(unknown sender)`.
  A sender with only an address uses it as the name.
- Path parts in URLs are percent-encoded. Characters that XML does not allow
  become U+FFFD.

### Event log

Each line of `events.jsonl` is one write, synced to disk before anything acts
on it:

```json
{"seq":7,"at":"2026-12-21T08:00:00Z","events":[{"type":"mailbox-checked","mailbox":"P3x","arrived":["M9"],"left":["M2"]},{"type":"entries-added","mailbox":"P3x","entries":[{"email":"M9","subject":"…","from":{"name":"…","email":"…"},"receivedAt":"2026-12-21T07:12:00Z","html":"…"}]}]}
```

| Event | Owner | Holds |
|---|---|---|
| `mailbox-ticked` | `subscription` | Mailbox ID, and on the first tick its name and output path |
| `mailbox-unticked` | `subscription` | Mailbox ID |
| `mailbox-checked` | `subscription` | IDs that arrived in or left the folder since the last check |
| `feed-started` | `feed` | Mailbox ID, account ID, title and the initial entries |
| `entries-added` | `feed` | Mailbox ID and the new entries |
| `week-archived` | `feed` | Mailbox ID and ISO week |

- The line's `at` is the date added for its entries.
- A folder's `mailbox-checked` goes in the same line as its `feed-started` or
  `entries-added`, so a check is stored whole or not at all.
- A cut-off last line is ignored on reading and removed before the next write.
  Any other unreadable line stops the program, naming the line number.
- `written.json` holds the last `seq` whose files are all written. Every
  operation, and `serve` at startup, first writes the files for later lines.
- Lines are never edited. New fields and event types may be added, and older
  lines must stay readable.

### Reading Fastmail

Only these are used:

| JMAP call | Used for |
|---|---|
| Session | API URL, primary mail account and the server's limits |
| `Mailbox/get` | `id`, `name`, `parentId`, `sortOrder` |
| `Email/query` | IDs in a folder (`inMailbox`), and its unread IDs (adding `notKeyword: "$seen"`) |
| `Email/get` | `id`, `subject`, `from`, `receivedAt`, `htmlBody` and its text values, untruncated |

- Query pages are read until an empty one. If `queryState` changes between
  pages, that query starts again, at most three times, then the folder fails.
- `Email/get` batches stay within the server's `maxObjectsInGet`.
- `htmlBody` text parts are joined in order. Plain text parts are escaped and
  wrapped in `<pre>`. Other part types are skipped.
- **Unusable mail:** no ID, a missing or invalid `receivedAt`, or a text part
  that is truncated or has no value.
- **Bad mailbox list:** a mailbox with no ID or name, a repeated ID, an unknown
  parent, or a loop of parents.
- A mail that disappears between the query and the fetch is skipped, not
  reported.

**What a check records.** For each folder:

- *New* = in the folder now, not there at the last check, and never added.
- *There at this check* = every ID in the folder now, except unusable and
  disappeared mail. Leaving out unusable mail is what makes it come up again on
  the next refresh.
- The first check adds only unread mail, but records read mail as there, so
  refresh does not add old read mail. IDs from both queries are combined, so
  mail arriving between them is not lost.

## Stories

Build them in order. Each starts with its failing success-path E2E or command
test, followed by the coordinator and logic tests
(`testing__outside-in-loop`).

These apply to every story:

- No test contacts Fastmail. Mail in test data is invented, never real.
- Each test has its own output directory, state directory, port and JMAP
  stand-in, and tests can run in parallel.
- Tests of feeds, events and XML compare the complete result.

### Slice 0: the service starts

As the owner, I can start mailfeed and open its page, so I know it runs on my
machine.

**Acceptance criteria**

1. `mailfeed serve` with valid settings shows a page with the heading
   `mailfeed`.
2. With settings missing or invalid, it lists every problem and exits with
   status 1. The token never appears.
3. One documented command runs the Go tests in both time zones, and another
   runs the Playwright test, which starts the real program and opens the page.
4. A README covers the settings, running the service and running the tests.

This slice makes no JMAP calls.

### Story 1: choose folders

As the owner, I can see my Fastmail folders and tick the ones I want, so
mailfeed remembers my choice.

**Acceptance criteria**

1. The page shows every mailbox in nested `<ol>` elements. Each has a labelled
   checkbox. Siblings are ordered by `sortOrder`, then name.
2. **Save** stores the ticks as events. Saving without a change stores nothing.
3. Ticks are still there after a reload and after a restart.
4. A newly ticked folder shows "Waiting for first fetch".
5. The first tick fixes the folder's output path by the
   [path rules](#output-files).
6. A ticked folder that is gone from Fastmail appears under "No longer in
   Fastmail", and can be unticked.
7. If Fastmail cannot be reached, rejects the token or sends a bad mailbox
   list, the page says why and Save stores nothing.
8. A form post from another site is refused.
9. A second operation follows the [lock rule](#data-and-failures) in choice 11.

**Tests**

- *Browser, Save:* folders are nested; ticks survive a reload; ticks survive a
  restart; failure step: Fastmail is unreachable.
- *Unit:* tree building and its bad lists, path rules, changes in ticks, and
  the event log including a cut-off last line.

### Story 2: get a feed on first save

As the owner, when I save a newly ticked folder, I get its unread mail as a
feed I can add to FreshRSS.

**Acceptance criteria**

1. Save fetches each ticked folder that is waiting, including those ticked in
   story 1. It creates the folder's directory, `initial-archive.xml` and
   `feed.xml`.
2. `initial-archive.xml` holds every usable unread mail, in the
   [feed format](#feed-format). With no unread mail it is valid and empty.
3. `feed.xml` has no entries, and its `prev-archive` is the full URL of
   `initial-archive.xml`.
4. After the save, the page shows the number of mails added and the feed URL
   for each folder.
5. Unusable mails are left out and reported with folder, email ID and reason.
   The rest are saved.
6. If a folder's fetch fails, its tick stays, it still shows "Waiting for first
   fetch", and none of its mail is saved. Other folders finish. The next Save
   tries it again.
7. Closing the browser during a save does not stop it.
8. If the program is killed after storing the events but before writing the
   files, the next start writes them.
9. Unticking and ticking again does not fetch again or change any file.

**Tests**

- *Browser, Save:* add the step "first save writes both files". Replace the
  failure step with one folder's fetch failing while another succeeds.
- *Unit:* feed building, mail checks, plain text to HTML, URLs, IDs, paging and
  batching, restarting a query, and finishing after a stop.

### Story 3: refresh from the page

As the owner, I can press Refresh to add newly arrived mail to my feeds.

**Acceptance criteria**

1. **Refresh** checks every ticked folder and adds its new mail to `feed.xml`,
   read or unread. Existing entries and the archives do not change.
2. Mail moved into a ticked folder is added. Read mail that was already there at
   the first save is not.
3. No mail is added twice to a folder's feed, even if it leaves and comes back.
4. A ticked folder still waiting for its first fetch gets story 2's result.
5. A folder renamed or moved in Fastmail keeps its path, URLs, title and
   entries.
6. A mail deleted in Fastmail stays in the feed.
7. If one folder fails or is gone, the others are still refreshed, and the page
   names the folder and the reason.
8. The page shows how many mails were added to each folder, and any unusable
   mail.
9. With no new mail, no XML file changes.

**Tests**

- *Browser, Refresh:* save a folder, let the stand-in deliver a new mail, press
  Refresh and check `feed.xml`; failure step: one folder fails while another is
  refreshed.
- *Unit:* finding new mail (arrived, moved in, returned, already read, unusable
  last time) and appending.

### Story 4: prune from the page

As the owner, I can press Prune to move finished weeks out of `feed.xml`, so it
holds only the current week.

**Acceptance criteria**

1. **Prune** moves every entry added before the current ISO week, in UTC, from
   `feed.xml` to `archive-<ISO year>w<ISO week>.xml`. Entries added this week
   stay.
2. The new archive's `prev-archive` is the one `feed.xml` had. `feed.xml` then
   points to the new archive.
3. Several finished weeks give one archive each, linked oldest to newest. Weeks
   without entries get no file.
4. The week comes from the date added, even if the mail was received earlier.
5. Pruning again in the same week changes no file. Earlier archives never
   change.
6. Prune covers ticked folders only and does not contact Fastmail.
7. If a file cannot be written, the page names it and the reason. Once that is
   fixed, the next operation finishes the job with nothing lost or repeated.
8. The page shows which archives were created for each folder.

**Tests**

- *Browser, Prune:* start from an event log with entries added on 2021-01-05 and
  2021-01-13. Prune gives `archive-2021w01.xml` and `archive-2021w02.xml`,
  linked in order, and an empty `feed.xml`. Failure step: a file cannot be
  written.
- *Unit:* the archive chain, and these weeks:

| Time | UTC | ISO week |
|---|---|---|
| `2027-01-04T00:30:00+02:00` | Sunday 3 January, 22:30 | `2026w53` |
| `2027-01-03T21:00:00-05:00` | Monday 4 January, 02:00 | `2027w01` |

### Story 5: refresh and prune from cron or a timer

As the owner, I can run refresh and prune as commands, so my feeds stay current
without the page.

**Acceptance criteria**

1. `mailfeed refresh` and `mailfeed prune` give the same results as the buttons,
   whether or not `serve` is running.
2. A running page shows ticks and results stored by a command after a reload,
   without a restart.
3. A one-line summary goes to standard output. Failures and unusable mails go to
   standard error.
4. The exit status is 1 if a setting, folder or file failed, and otherwise 0.
   Unusable mail alone gives 0.
5. A command and a page action started together never lose or repeat an entry.
6. The README has cron and systemd timer examples, with refresh hourly and prune
   on Mondays at 06:00 UTC, after FreshRSS has had time to fetch the last
   week's entries.

**Tests**

- *Command:* refresh adds a new mail and exits 0; with one failing folder it
  refreshes the other, names the failure and exits 1.
- *Unit:* results to summary, messages and exit status.

### Story 6: rebuild the feeds

As the owner, I can rebuild all feed files from local data, so I can recover
from lost files or move to a new base URL.

**Acceptance criteria**

1. `mailfeed rebuild` writes every feed and archive from the event log, for
   ticked and unticked folders, without contacting Fastmail.
2. After the output directory is emptied, it restores identical files, including
   mail since deleted in Fastmail.
3. After the base URL changes, every link uses the new one. Feed and entry IDs
   stay the same.
4. It adds no events, and leaves files that mailfeed did not create alone.
5. Its output and exit status follow story 5.

**Tests**

- *Command:* rebuild restores deleted files identically; an unwritable file is
  named and gives exit status 1.
- *Unit:* the same events with a new base URL change only the links.

## Risk to check: FreshRSS and archives

It is not confirmed that the owner's FreshRSS version follows `prev-archive`
links. If it does not:

- The initial unread mail will not appear from `feed.xml` alone. Adding
  `initial-archive.xml` as a second feed would bring it in.
- Entries pruned before FreshRSS next fetches the feed will be missed. The
  Monday 06:00 prune in story 5 lowers that risk if FreshRSS fetches at least
  every few hours.

Check this after story 2, by adding one `feed.xml` to FreshRSS and seeing
whether the initial mail appears.
