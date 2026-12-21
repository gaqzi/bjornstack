# mailfeed: design and stories

## Purpose

mailfeed turns chosen Fastmail folders into Atom feeds, so that its one user, the owner, can read newsletters in Miniflux. It is a new Go project with no existing code.

**In scope:** choosing folders on a web page, a first fetch of unread mail, refresh, prune, and serving the feed files over HTTP.

**Out of scope:**

- Changing anything in Fastmail, including read marks. mailfeed only reads.
- A scheduler inside the service. Cron runs the commands.
- Saving attachments or inline images.
- Several users, accounts or logins.
- Deleting stored mail from mailfeed's own log (see D11).

## How to read the decisions

The "Decided by" column holds one of these:

- **Owner, brief**: stated in the first request.
- **Owner, answer N**: the owner's reply to interview question N.
- **`strategy#step`** or a named **tenet**: the project's guidance settled it. The owner saw some of these in a table and said it was fine; the guidance is still what decided them.
- **Designer**: neither the owner nor the guidance settles it. The reason is given, and the owner has not been asked. These are the ones to check first.

## Design choices

### Parts and names

| # | Decision | Decided by |
|---|---|---|
| D1 | The program is called `mailfeed`. | Owner, answer 9 |
| D2 | There are three domain packages: `mail` (Fastmail's folders and emails), `subscription` (which folders are ticked and how far each has been read) and `feed` (feed documents, the archive chain and pruning). | Owner, answer 8; `domain-first-packaging#name-for-domain` |
| D3 | The three never import each other. The module's root package, `mailfeed`, coordinates them and holds the page and the runs. `cmd/mailfeed` only reads settings, wires the parts and starts them. | `domain-first-packaging#no-sibling-domain-imports`; Designer for using the root package, so no fourth name is needed |
| D4 | JMAP types stay inside `mail`, which returns `mail.Folder` and `mail.Email`. | `domain-first-packaging#wrap-external-at-boundary` |
| D5 | Each domain has its own type for an email: `mail.Email`, `subscription.Email` (as stored) and `feed.Entry`. The root package converts between them. | `domain-first-packaging#type-where-invariants-enforced` |
| D6 | Symbols start unexported and are exported only when another package needs them now. | `intentionally-public#promote-on-concrete-need` |
| D7 | Code either computes or coordinates. Choosing new mail, finding ended weeks, building documents and linking archives are pure functions. | Compute or Coordinate tenet |

### Data and its owners

| # | Decision | Decided by |
|---|---|---|
| D8 | `subscription` alone reads and writes the event log, `events.jsonl`, in the data directory. | `boundary-communication#single-owner` |
| D9 | `feed` alone writes the output directory and its checkpoints. The HTTP handler gets files through `feed`. | `boundary-communication#single-owner`, `boundary-communication#remove-back-doors` |
| D10 | A change is stored as an event before any feed file changes. Feed files are produced from events. | Design for Replay tenet |
| D11 | An event keeps the sanitized email body, not just its Fastmail ID, because the owner may delete the mail in Fastmail and the feeds must still be reproducible. The log therefore grows with every email, and nothing in this feature shrinks it. | Design for Replay tenet for keeping the body; Designer for leaving deletion out |
| D12 | The data directory and output directory are separate, so the log is never served. | Designer: the log holds private mail and state |

### What counts as new mail

| # | Decision | Decided by |
|---|---|---|
| D13 | On the first save of a folder, all its unread email is fetched. | Owner, brief |
| D14 | Refresh adds all mail new to the folder since the last check, whether read or not, including mail moved in from another folder. | Owner, brief ("new emails since last check"); moved mail was named in question 5 |
| D15 | "New" is worked out by comparing email IDs. The first fetch records the IDs of everything in the folder, read mail included. A refresh lists the folder's IDs and takes those not yet recorded. | Designer: JMAP email IDs are stable, and this needs no fallback for when the server has forgotten an old change marker. It costs one paged ID listing per folder |
| D16 | An email appears at most once in a folder's feeds, even if it leaves the folder and returns. An email in two ticked folders appears in both. | Designer: follows from D15, applied per folder |
| D17 | Unticking stops refreshes and keeps the files. Ticking again resumes, and mail that arrived in between is added at the next refresh. It does not make a new initial archive. | Owner, brief ("on first save"); keeping the files was in the table the owner accepted |
| D18 | Ticking a parent does not tick its children. | Designer: the brief gives each mailbox its own checkbox |

### Feed files

| # | Decision | Decided by |
|---|---|---|
| D19 | The first fetch writes `initial-archive.xml` with all unread mail, and an empty `feed.xml` whose `prev-archive` is `initial-archive.xml`. | Owner, brief |
| D20 | An item leaves `feed.xml` when its ISO week has ended. | Owner, answer 4 |
| D21 | An item's week comes from when it was added to the feed, not when Fastmail received it. | Owner, answer 5 |
| D22 | Archives are named `archive-<ISO year>w<ISO week>.xml`. | Owner, brief |
| D23 | The week always has two digits, as in `archive-2027w01.xml`. | Designer: matches ISO 8601 and sorts correctly |
| D24 | If prune missed weeks, it writes one archive per week, chained oldest to newest. | Owner, answer 5 |
| D25 | A week in which nothing was added gets no archive. | Designer: it would be an empty link in the chain |
| D26 | Prune covers every folder that has a `feed.xml`, unticked ones included. | Owner, brief ("feed.xml always points to the current week") |
| D27 | mailfeed serves the files itself, under `/feeds/`, and `prev-archive` links are relative. | Owner, answer 2 |
| D28 | An entry holds the full sanitized HTML body, or the plain text if there is no HTML. Attachments and inline images are listed by name and not saved. | Owner, answer 6 |
| D29 | Sanitizing uses the `bluemonday` library's user-content policy. Remote images stay; `cid:` images are removed and only listed. | Designer: sanitizing HTML by hand is unsafe, and newsletters depend on remote images |
| D30 | A folder's output path is fixed at its first fetch. Renaming or moving it in Fastmail does not move its files. | Designer: Miniflux subscribes by URL, and a moved file would silently stop the feed |

### Time

| # | Decision | Decided by |
|---|---|---|
| D31 | **ISO weeks are computed in UTC.** A week ends at 00:00 UTC on Monday. | `utc-computation#utc-unless-one-zone-matters`. **The rule decides this; the owner expressly did not choose a time zone** |
| D32 | Every time is converted to UTC when it enters: Fastmail's received time, stored events and the clock. | `utc-computation#convert-to-utc-on-entry` |
| D33 | Both times are kept. The time added becomes the entry's `updated` and decides its week. The received time becomes `published`, and decides nothing. | Owner, answer 5, for the week; Designer for the Atom fields |
| D34 | The clock is read once per run, after the lock is taken, and passed to the computations. | `time-in-tests#clock-in-coordination-only` |
| D35 | If the clock reads earlier than the newest stored event, the run stops, stores nothing and names both times. | Designer: a clock set back could otherwise reopen a finished archive |

### Running and failing

| # | Decision | Decided by |
|---|---|---|
| D36 | Refresh and prune are buttons on the page and commands for cron. There is no scheduler. | Owner, answer 3 |
| D37 | One run at a time, across the service and the commands, using a file lock in the data directory. A second run waits. | Designer: the commands are separate processes writing the same log |
| D38 | An interrupted run is completed by the next run or service start, with nothing lost or duplicated. | Design for Replay tenet |
| D39 | If an email is unusable, the valid ones are saved and the bad one is reported on the page and in the log. | Owner, answer 7 |
| D40 | A bad email is not recorded as seen, so each refresh tries it again. Its report disappears once it works or has left the folder. | Designer: a later fix to mailfeed then picks it up without manual work |
| D41 | The folder list is checked as one tree. If any part is invalid, the page shows every problem and no tree. | `scrub-on-entry#validate-at-boundary`; Designer for treating the tree as one record, since folders depend on their parents |
| D42 | A ticked folder missing from Fastmail is reported, and the others continue. Any other failure stops the run; folders already finished stay finished. | Designer: a missing folder affects only itself, while a lost connection affects all of them |
| D43 | No failure gets a comparable identity, because no caller handles one differently. Messages name the folder or file, the values and what was expected. | `failure-identity#give-failure-identity`, `failure-identity#message-for-the-fixer` |
| D44 | The service listens on `127.0.0.1:8080` by default and has no login. Requests to change something are refused when they come from another site. | Designer: one user (answer 1). If Miniflux runs on another machine or in a container, the owner must change the address, and anyone who can reach it can then read the feeds and use the page |

### Testing

| # | Decision | Decided by |
|---|---|---|
| D45 | E2E tests use Playwright, never contact Fastmail and use captured or mocked JMAP responses. The core logic has unit tests. | Owner, brief |
| D46 | The real JMAP client runs against a stand-in at the network boundary. The builder chooses the tool. The same stand-in serves all black-box tests. | `testing__black-box-integration#real-inside-stub-outside`; Owner, brief, for the free choice of tool |
| D47 | There is one browser test per interaction: save, refresh and prune. Other cases are unit rows. | `testing__web-ui#browser-test-per-interaction`, `testing__web-ui#rest-as-unit-rows` |
| D48 | The refresh test begins by ticking and saving a folder, and the prune test includes a refresh. Together they cover the full flow. | Owner, brief ("verify the full flow works") |
| D49 | Contract tests cover only the JMAP calls and fields used, checked against RFC 8620 and RFC 8621. | `testing__contract#identify-what-you-use`, `testing__contract#validate-against-artifact` |
| D50 | Prune's rules are tested by passing times in. Its browser test starts from a log dated 2020. No setting in the program can change the clock. | `time-in-tests#how-tests-get-times`, `time-in-tests#controlled-clock-as-collaborator` |
| D51 | Go tests run twice, with the machine's zone east and then west of UTC (`TZ=Pacific/Auckland` and `TZ=America/Los_Angeles`). | `utc-computation#run-tests-in-other-zones` |
| D52 | Each black-box test has its own data directory, output directory, port and stand-in state. | `isolated-test-execution#unique-identity-per-test` |
| D53 | Each story starts with its failing black-box test, then coordinator tests, then computation tests. | `testing__outside-in-loop#happy-path-integration-test` |
| D54 | Tests use exported symbols only and compare whole documents. | `public-api-surface-testing#tests-outside-package`, `whole-object-assertion#assert-complete-object` |

## Reference for builders

The tables above decide; this section gives the exact details. Details not found above are the designer's.

### Settings

The service and the commands read the same environment variables.

| Variable | Meaning | Default |
|---|---|---|
| `MAILFEED_TOKEN` | Fastmail API token; read-only mail access is enough. Never logged or shown | required from story 1 |
| `MAILFEED_DATA_DIR` | Log, checkpoints and lock | required from story 1 |
| `MAILFEED_OUTPUT_DIR` | Feed files | required from story 2 |
| `MAILFEED_LISTEN` | Address for `serve` | `127.0.0.1:8080` |
| `MAILFEED_JMAP_SESSION_URL` | JMAP session address | `https://api.fastmail.com/jmap/session` |

`mailfeed prune` does not contact Fastmail and does not need the token. A missing required setting stops the program at start, naming every one that is missing.

### Commands and addresses

| Command | Does |
|---|---|
| `mailfeed serve` | Runs the web service |
| `mailfeed refresh` | Refreshes all ticked folders, then exits |
| `mailfeed prune` | Prunes all folders with a feed, then exits |

| Address | Does |
|---|---|
| `GET /` | The page |
| `POST /folders` | Saves ticks and does any first fetches |
| `POST /refresh`, `POST /prune` | Does the run |
| `GET /feeds/<folder path>/<file>.xml` | A feed file, as `application/atom+xml`. No directory listings and no other files |
| `GET /healthz` | 200 and `ok` |

Each `POST` answers with the page and a summary of the run. Repeating one is harmless. The server must not cut off a long first fetch with a write timeout.

### Events

Each line of `events.jsonl` is one JSON object holding a sequence number, a UTC time and the events stored together in one write.

| Event | Holds |
|---|---|
| `folders_changed` | Folder IDs newly ticked and newly unticked |
| `folder_first_fetched` | Folder ID, title, output path, all email IDs seen, the unread emails, rejected emails |
| `emails_added` | Folder ID, newly seen email IDs, the new emails, currently rejected emails |
| `weeks_archived` | Folder ID and the ISO weeks archived |

- An event is stored only if something changed. A change in the set of rejected emails counts.
- A line is synced to disk before anything acts on it.
- A cut-off last line is ignored on reading and removed before the next append. Any other unreadable line stops the program, naming the file and line.
- Each process reads lines added by others before it starts a piece of work. It does not keep bodies in memory.
- Each folder has a checkpoint holding the last sequence number applied to its files. Events after it are applied at service start and at the start of every run.

### Writing feed files

- Every file is written to a temporary file in the same directory, synced and renamed.
- For a first fetch: write `initial-archive.xml`, then `feed.xml`, then the checkpoint.
- For a prune: write the archives oldest first, then `feed.xml`, then the checkpoint. Until `feed.xml` is replaced, it still holds every item and the old link, so repeating the step gives the same files.
- Adding an entry whose ID is already in `feed.xml` changes nothing.

### Output paths

The path mirrors the folder's position in Fastmail, as in `Newsletters/Tech/feed.xml`. A parent that isn't ticked becomes a plain directory with no feed files.

- In each name, percent-encode `%`, `/`, control characters, a leading `.`, and the last `.` of a name ending in `.xml`.
- If another folder already holds the path, append `~` and the folder's ID.

### Atom documents

| Element | Value |
|---|---|
| Feed `id` | `urn:uuid:` with a version 5 UUID made from account ID and folder ID; the same in `feed.xml` and its archives |
| Feed `title` | Folder path at first fetch, as in `Newsletters / Tech` |
| Feed `updated` | Newest entry's `updated`, or the first fetch time if there are no entries |
| Links | `self`; `prev-archive` where there is one; in archives also `current`, pointing to `feed.xml` |
| Archive marker | RFC 5005's `fh:archive` element, in archives only |
| Entry `id` | `urn:uuid:` with a version 5 UUID made from account, folder and email ID; unchanged when the entry is archived |
| Entry `title` | Subject, or `(no subject)` |
| Entry `author` | Sender's name, else address, else `Unknown sender` |
| Entry `updated`, `published` | Time added, time received; both in UTC |
| Entry `content` | `type="html"`: the body, then a list of attachment and inline image names, if any |

Entries are ordered newest `updated` first, then newest `published`, then by ID. Characters not allowed in XML are replaced with U+FFFD.

### Reading from Fastmail

- Calls used: the session, `Mailbox/get`, `Email/query` and `Email/get`. Use a small client on Go's `net/http`, with a 30-second timeout per call.
- Page through `Email/query`. If its `queryState` changes between pages, start that listing again, at most three times, then fail.
- Fetch emails in batches of at most 50, or the server's `maxObjectsInGet` if lower.
- For mail with no HTML, JMAP's `htmlBody` contains the plain-text part, so check each part's type.
- Plain text is escaped. Blank lines separate paragraphs, and single line breaks are kept.
- An email is **unusable** if it has no ID, its received time is missing or invalid, or a body part's content is missing or marked truncated. Report every problem in it.
- An email with no body, subject or sender is still valid.
- An email that disappears between listing and fetching is skipped, not reported.

## Stories

**Slice 0:** needed, because a new service is a deploy path that has never run (`thin-vertical-slice#needs-slice-zero`).

**Cut:** the whole feature is too large for one review: a JMAP client, page, event log, feed writer and commands with their tests are well over about 500 lines. It is cut along what the user does: choose, receive, refresh, prune, then automate (`thin-vertical-slice#one-slice-not-split`). The designer applied the rule. No slice is cut by layer.

| Story | Kind | The owner can |
|---|---|---|
| 0 | Slice 0 | See the service running |
| 1 | Vertical | Choose folders and have the choice remembered |
| 2 | Vertical | Read a chosen folder's unread mail as a feed |
| 3 | Vertical | Get new mail with the Refresh button |
| 4 | Vertical | Archive ended weeks with the Prune button |
| 5 | Vertical | Run both from cron |

Build them in this order.

### Story 0: The service runs

As the owner, I can start mailfeed and see that it answers.

**Acceptance criteria**

1. `go build ./cmd/mailfeed` produces a binary, and `mailfeed serve` listens on `MAILFEED_LISTEN`.
2. `GET /healthz` returns 200 and `ok`.
3. `GET /` shows a page titled "mailfeed". It has no folders or buttons yet.
4. If the address is already in use, the program exits non-zero and names the address.
5. The README gives one command for the Go tests, which runs them in both time zones (D51), and one for the Playwright tests.
6. `.bjornstack/conventions.md` records the test layers in use: unit, black-box, browser and contract. It also records that no test contacts Fastmail.

**Tests:** one Playwright test starts the built binary and opens the page. Story 1's save test replaces it.

### Story 1: Choose folders

As the owner, I can see my Fastmail folders as a nested list, tick the ones I want and find them still ticked later.

**Acceptance criteria**

1. The page shows every mailbox as a labelled checkbox. Children sit in an `<ol>` inside their parent's `<li>`, to any depth.
2. Siblings are ordered by Fastmail's `sortOrder`, then by name.
3. Folder names are shown as text, so a name containing HTML has no effect.
4. **Save** stores the ticks. They survive a page reload and a service restart.
5. Ticking a parent leaves its children as they were.
6. A folder created in Fastmail after the page was loaded is not affected by saving that page.
7. A ticked folder that no longer exists in Fastmail appears under "No longer in Fastmail" and can be unticked.
8. If Fastmail can't be reached or refuses the token, the page returns 502, says which happened and shows no tree. The saved ticks are unchanged.
9. If the folder list is invalid, such as an unknown parent, a loop or a missing name, the page returns 502 and lists every problem.
10. A `POST` from another site gets 403 and changes nothing.

**Tests**

- *Browser, save:* steps "nested folders are shown", "ticks survive a reload", "ticks survive a restart" and "a Fastmail failure is shown".
- *Unit:* building the tree (order, depth, each kind of invalid list); working out newly ticked and unticked folders; page states (no folders, nested, missing folder, error); log reading (cut-off last line, corrupt earlier line).
- *Contract:* the session and `Mailbox/get`.

### Story 2: Read a folder's unread mail as a feed

As the owner, I can save a newly ticked folder and open its unread mail as an Atom feed.

**Acceptance criteria**

1. Save fetches all unread email for every ticked folder that has never been fetched, including folders ticked during story 1.
2. Each such folder gets a directory mirroring its place in Fastmail, holding `initial-archive.xml` and `feed.xml`.
3. `initial-archive.xml` holds one entry per unread email and has no `prev-archive`. With no unread mail it is still written, with no entries.
4. `feed.xml` has no entries, and its `prev-archive` is `initial-archive.xml`.
5. Both files are served under `/feeds/`, and the page links to each fetched folder's `feed.xml` and `initial-archive.xml`.
6. Entries follow "Atom documents" above. Scripts, event handlers and `cid:` images are gone, and remote images remain.
7. Mail with only plain text shows that text. Attachments and inline images are listed by name, and no attachment is downloaded.
8. If one email is unusable, the others are saved. The page shows the count, and for up to 20 emails the ID, the subject if known and every problem. It says how many are shown of how many. The log has one line per bad email.
9. If Fastmail fails part way, ticks stay saved and finished folders keep their feeds. The next Save fetches the rest.
10. If the process is killed after the event is stored but before the files are written, the next start writes them.
11. Unticking a folder and ticking it again keeps its files and does not fetch it as new.
12. mailfeed makes no JMAP call that changes anything.
13. Paths outside the output directory, directories and files not ending in `.xml` return 404.

**Tests**

- *Browser, save (added steps):* "the first save creates both feeds", which opens them through their links, and "an unusable email is reported beside the saved ones".
- *Unit:* whole-document tests for both files; email conversion (HTML, text only, no body, no subject, no sender, attachments, each kind of unusable email); sanitizing; output paths (each encoded character, name ending in `.xml`, path already taken); applying the same event twice.
- *Contract:* `Email/query` and `Email/get`.

### Story 3: Refresh from the page

As the owner, I can press Refresh and find new mail in `feed.xml`.

**Acceptance criteria**

1. **Refresh** checks every ticked folder and adds mail that is new since the last check to its `feed.xml`, whether read or unread.
2. Mail that was already in the folder at the first fetch, read or unread, is not added.
3. Mail moved into the folder since the last check is added, whatever its received date.
4. Every email added in one run has the same `updated` time: when the run began, in UTC.
5. `initial-archive.xml`, the archives and `feed.xml`'s `prev-archive` are unchanged.
6. A second refresh with no new mail leaves every file byte for byte the same.
7. A ticked folder that has never been fetched gets its first fetch, as in story 2.
8. A folder that was unticked and ticked again gets the mail that arrived in between.
9. The page shows the number added per folder. A ticked folder missing from Fastmail is reported, and the others are refreshed.
10. Unusable email is reported as in story 2 and tried again at the next refresh.
11. If Fastmail fails part way, the page says so. The next refresh adds what was missed, without duplicates.
12. Pressing Refresh twice quickly adds each email once.

**Tests**

- *Browser, refresh:* tick and save a folder, make new mail arrive in the stand-in, then steps "new mail is in feed.xml", "a second refresh adds nothing" and "a Fastmail failure is shown".
- *Unit:* choosing new email (none, new, moved in, returned after leaving, previously rejected); adding entries to a feed; refresh coordinator with one test per call that can fail.

### Story 4: Prune from the page

As the owner, I can press Prune so that `feed.xml` holds only this week's items and older ones sit in weekly archives.

**Acceptance criteria**

1. **Prune** moves every item added before the current ISO week, in UTC, out of `feed.xml` and into its week's archive. Items keep their content, `id`, `updated` and `published`.
2. The oldest new archive's `prev-archive` is what `feed.xml` pointed to before. Each later one points to the archive before it, and `feed.xml` points to the newest.
3. With nothing to move, every file stays the same.
4. All folders with a `feed.xml` are pruned, unticked ones included.
5. If interrupted, the next run or start completes the prune, and no item is lost, duplicated or cut out of the chain.
6. If the clock is earlier than the newest stored event, nothing changes and the page names both times.
7. The page shows, per folder, how many items moved and to which archives.

**Example:** prune runs on 2026-12-23, in week 52. `feed.xml` points to `initial-archive.xml` and holds A (added 2026-12-10), B (2026-12-16) and C (2026-12-22).

| File after prune | Items | `prev-archive` |
|---|---|---|
| `archive-2026w50.xml` | A | `initial-archive.xml` |
| `archive-2026w51.xml` | B | `archive-2026w50.xml` |
| `feed.xml` | C | `archive-2026w51.xml` |

**Week test rows**

| Time | In UTC | Week |
|---|---|---|
| `2026-12-28T00:30:00+02:00` | Sunday 27 December, 22:30 | `2026w52` |
| `2026-12-27T21:00:00-05:00` | Monday 28 December, 02:00 | `2026w53` |
| `2027-01-03T23:59:59Z` | Same | `2026w53` |
| `2027-01-04T00:00:00Z` | Same | `2027w01` |

**Tests**

- *Browser, prune:* start from a log with a first fetch and items added on 2020-03-03 and 2020-03-10. Refresh to add a new item, then prune. Steps: "old items are in `archive-2020w10.xml` and `archive-2020w11.xml`", "the new item stays in feed.xml" and "following prev-archive from feed.xml reaches initial-archive.xml". The "new item stays" step belongs in the prune unit tests instead if the run could cross Monday 00:00 UTC.
- *Browser, failure step:* "a prune that can't write its files is shown".
- *Unit:* the week rows above; the example above as whole documents; nothing to move; a week with no items; an existing chain; repeating a prune stopped before `feed.xml` was replaced; clock set back.

### Story 5: Refresh and prune from cron

As the owner, I can schedule refresh and prune without opening the page.

**Acceptance criteria**

1. `mailfeed refresh` and `mailfeed prune` give the same files as the buttons, whether or not the service is running.
2. The running service shows and serves the results without a restart.
3. A command started during another run waits for it, then does its work. It writes a line saying it is waiting.
4. On success a command exits 0 and prints one summary line per changed folder. With no changes it prints nothing, so cron sends no mail.
5. On failure it exits 1 and writes the reason to standard error. An unusable email or a missing folder is written there too, but the command exits 0 if everything else worked.
6. `mailfeed prune` works without a token and without a network.
7. An unknown command exits 2 and lists the valid ones.
8. The README has a cron example that refreshes hourly and prunes once a week, on Monday at midday UTC. It explains why prune waits: Miniflux needs time to fetch Sunday's items while they are still in `feed.xml`.

**Tests**

- *Black-box, commands:* refresh succeeds while the service runs and the service serves the new item; refresh fails when Fastmail refuses the token; prune succeeds from a log dated 2020 without a token; prune fails when the output directory can't be written.
- *Unit:* two runs competing for the lock; choosing exit codes and output.

No browser test is added, because the page gains no interaction.

## To check with the real services

Neither point has been tested, and neither blocks the build.

1. **Miniflux and archives.** Miniflux is not expected to follow `prev-archive` links. If so, it shows only what it finds in `feed.xml`: subscribe to `initial-archive.xml` as well to read the first batch, and make sure Miniflux polls between the last refresh of a week and the prune. Check this at story 2.
2. **Real JMAP responses.** If no captures are available, the test responses are written from RFC 8620 and RFC 8621. Compare them with real Fastmail responses at story 2. Remove tokens, addresses and mail content from any capture before saving it.
