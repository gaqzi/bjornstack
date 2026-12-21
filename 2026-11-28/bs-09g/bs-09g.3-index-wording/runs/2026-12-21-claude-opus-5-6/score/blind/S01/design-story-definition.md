# mailfeed: design and stories

mailfeed turns chosen Fastmail folders into Atom feeds. Its one user is the
owner, who runs it on a home server and reads the feeds in an ordinary feed
reader.

**Out of scope:** login, a built-in schedule, changing anything in Fastmail,
attachments and inline (`cid:`) images, more than one account, and removing an
entry from a feed. Deleting a mail in Fastmail leaves its entry in the feed.

## How to read the decisions

"Decided by" holds one of:

- **Brief**: the owner's first prompt.
- **Owner Qn**: the owner's answer to interview question n.
- **Owner, table**: a call listed in the interview, which the owner accepted as
  "all fine". The step behind it is cited where there is one.
- **`strategy#step`**: a step of the project's guidance. "Design for Replay"
  is the tenet of that name.
- **Agent**: no step or answer settles it. The owner has not confirmed these
  and may correct any of them.

## Design

### 1. Running and configuration

| Choice | Decision | Decided by |
|---|---|---|
| Program | One Go binary, `mailfeed`: `serve`, `refresh`, `prune`. | Owner Q6, Q9 |
| Serving | `serve` offers the page at `/` and the output directory under `/feeds/`, with no login. | Owner Q1 |
| Address | Localhost by default. Address and base URL are configurable. | Owner Q1 |
| Settings | Environment variables, listed below, so `serve` and cron share them. | Agent |
| Data directory | Separate from the output directory. `serve` refuses to start if either is inside the other, because the output directory is published. | Agent |
| Requests from other sites | Cross-origin POSTs are refused, and so is any `Host` that is not loopback, the listen host or the base URL's host. With no login, a website open in the owner's browser could otherwise reach the service. | Agent |

| Variable | Meaning | Default |
|---|---|---|
| `FASTMAIL_API_TOKEN` | API token; read-only mail access is enough | required for `serve` |
| `MAILFEED_OUTPUT_DIR` | Where feeds are written | required for `serve` |
| `MAILFEED_DATA_DIR` | Where the event log is kept | required for `serve` |
| `MAILFEED_LISTEN` | Listen address | `127.0.0.1:8080` |
| `MAILFEED_BASE_URL` | Address feeds are reached at; used in every feed link | `http://` + listen address; required when the listen host is a wildcard such as `0.0.0.0` |
| `MAILFEED_JMAP_SESSION_URL` | JMAP session address | `https://api.fastmail.com/jmap/session` |

### 2. Packages

| Package | Owns | Must not |
|---|---|---|
| `internal/mailbox` | Folders and emails read over JMAP, and the checks on them | Expose JMAP types |
| `internal/subscription` | Which folders are ticked, and which emails each folder held at its last check | Read mail or write feeds |
| `internal/feed` | Entries, `feed.xml`, the archive chain, output paths and week decisions | Know about JMAP or ticks |
| `internal/mailfeed` | Coordination: the event log file, the page, and running save, refresh and prune | Hold rules belonging to the three above |

| Choice | Decision | Decided by |
|---|---|---|
| Names | `mailbox`, `feed`, `subscription`; the service is `mailfeed`. | Owner Q9; `domain-first-packaging#name-for-domain` |
| Feed and archive | One package, since pruning changes both together. | Owner Q9 |
| Imports | The three domain packages never import each other. `internal/mailfeed` converts a `mailbox.Email` to a `feed.Entry`. | Owner, table; `domain-first-packaging#no-sibling-domain-imports` |
| JMAP types | Stay inside `mailbox`. | Owner, table; `domain-first-packaging#wrap-external-at-boundary` |
| Feed files | Only `feed` writes them. | Owner, table; `boundary-communication#single-owner` |
| Event log | Only `internal/mailfeed` reads or writes the file. `subscription` and `feed` each define their own events and how to apply them. | `boundary-communication#single-owner` |
| Exports | Only what another package uses. | `intentionally-public#promote-on-concrete-need` |

### 3. Stored events

The log is `events.jsonl` in the data directory. Each line has an id, a UTC
time and all the events stored in one write.

| Event | Holds |
|---|---|
| `subscription.Ticked` | Folder id, name |
| `subscription.Unticked` | Folder id |
| `subscription.Checked` | Folder id, email ids that arrived, ids that left, rejected emails with reasons |
| `feed.Started` | Folder id, title, output path, initial entries |
| `feed.Added` | Folder id, new entries |
| `feed.Pruned` | Folder id, and for each new archive its ISO week and entry ids |

| Choice | Decision | Decided by |
|---|---|---|
| Source of truth | Append-only events. A line is synced to disk before any feed file changes. | Owner, table; Design for Replay, points 2 and 3 |
| Mail content | Each entry's full content is in its event, as the owner sometimes deletes mail from Fastmail. | Owner Q7 |
| Atomic check | A check's `Checked` event and its `Started` or `Added` event share one line, so neither exists without the other. | Design for Replay, "Many records at once" |
| Current state | Built in memory from the log at startup. Every feed file is rendered again then, and written only if its bytes differ. This also applies a changed base URL. | Design for Replay, point 4 |
| Damaged log | A cut-off last line is ignored, and removed before the next append. Any other unreadable line stops startup, naming the file and line. | Design for Replay, "Small systems too"; `failure-identity#message-for-the-fixer` |
| Private files | The data directory is created with mode 0700 and the log with 0600. | Agent |

### 4. Reading Fastmail

| Choice | Decision | Decided by |
|---|---|---|
| Access | Read-only. The only JMAP methods used are `Mailbox/get`, `Email/query` and `Email/get`. | Owner, table |
| First fetch | On a folder's first save, fetch all its unread emails, and record the ids of every email in it. | Brief |
| What is new | Emails that entered the folder since the last check, read or not, including mail moved in. | Owner Q3 |
| How new is found | List every email id in the folder and compare with the ids present at the last check. Dates miss mail moved in. JMAP change lists also name old mail whose read mark changed, which would be added by mistake. | Agent, to meet Owner Q3 |
| Consistent listing | If the JMAP `queryState` differs between pages of a listing, start it again; after three attempts, that folder fails. | Agent |
| Mail that returns | An email that already has an entry in this folder's feed never gets a second. | Owner, table ("without duplicate entries") |
| Mail in two folders | Gets an entry in each ticked folder's feed. | Agent |
| Mail gone mid-fetch | An email listed but gone when fetched is skipped, and not recorded as present. | Agent |
| Valid email | Has an id and a received time that parses. An empty subject, sender or body is allowed. | `scrub-on-entry#define-valid-values` |
| Unusable email | Save the others and report that one with every reason. It is recorded as rejected and not tried again. At most 20 are shown, with the total. | Owner Q8; `scrub-on-entry#validate-at-boundary` |
| Valid folder list | Each folder has an id and a name, its parent exists, and there are no loops. Otherwise the whole list is refused, naming every bad folder. | `scrub-on-entry#validate-at-boundary` |

### 5. Feeds and archives

| Choice | Decision | Decided by |
|---|---|---|
| Files per folder | `initial-archive.xml`, `feed.xml` and `archive-<year>w<week>.xml`. | Brief |
| Week number | Two digits, such as `archive-2027w01.xml`, so files sort in order. | Agent |
| First fetch writes | `initial-archive.xml` with all unread, then an empty `feed.xml` whose `prev-archive` is `initial-archive.xml`. Both are written even with no unread mail. | Brief |
| Which week | The week an entry was added to the feed. | Owner Q5 |
| What prune moves | All entries from ISO weeks before the current one, with one archive per week, linked oldest to newest. A week with no entries gets no archive. | Owner Q4; empty weeks: Agent |
| Chain | The oldest new archive takes `feed.xml`'s current `prev-archive`, each later one points to the one before, and `feed.xml` points to the newest. | Brief; Owner Q4 |
| Unticked folders | Prune covers every folder that has a feed, ticked or not, so `feed.xml` holds only the current week. | Agent, from the Brief |
| Refresh and prune | Separate. After a week ends, old entries stay in `feed.xml` until prune runs. | Brief; Owner Q6 |
| Archive format | RFC 5005: archives carry `fh:archive` and a `current` link to `feed.xml`. All documents of one folder share a feed id. | Agent |
| Links | Absolute, built from the base URL. | Owner Q1 |

Each entry holds:

| Atom element | Value | Decided by |
|---|---|---|
| `title` | Subject, or `(no subject)` | Owner Q2; fallback: Agent |
| `author` | Sender's name and address; the address as name if there is none; `Unknown sender` if there is no sender | Owner Q2; fallbacks: Agent |
| `published` | When Fastmail received it | Owner Q5 |
| `updated` | When it was added to the feed | Owner Q5 |
| `content` | Full body as `type="html"`: the HTML if present, otherwise the escaped plain text inside `<pre>` | Owner Q2; `<pre>`: Agent |
| `id` | `urn:uuid:` + UUIDv5, URL namespace, of `mailfeed:<account id>/<folder id>/<email id>` | Agent |

The feed's id is the same construction without the email id. Its title is the
folder's name at first fetch. Its `updated` is that of its newest entry, or the
first fetch's time when it has none. Entries are sorted by added time, then
received time, both newest first, then by email id. Characters XML does not
allow are removed. (Agent)

### 6. Output paths

| Choice | Decision | Decided by |
|---|---|---|
| Structure | Directories mirror the folder tree. An unticked parent of a fetched folder is a plain directory. | Brief |
| Rename or move | The path is fixed at first fetch and kept, so subscriptions keep working. | Owner Q8 |
| Unsafe names | `/`, `%`, control characters and a leading `.` are percent-encoded. In a name ending in `.xml`, that dot is too, so a folder cannot clash with a feed file. | Agent |
| Path already taken | If another folder has the path, such as after a rename, append `~2`, then `~3`. | Agent |

### 7. Time

| Choice | Decision | Decided by |
|---|---|---|
| Week zone | UTC. The owner left this to the guidance. Weeks only decide which file a program reads next, so no one's local clock matters. | `utc-computation#utc-unless-one-zone-matters` |
| Times kept | Both the received and the added time, as UTC. The sender's own `Date` header is not used. | Owner Q5; `utc-computation#convert-to-utc-on-entry` |
| Reading the clock | Once per folder in a run, inside the run's lock, and passed on as a value. | `time-in-tests#clock-in-coordination-only` |
| Clock set back | If the current ISO week is before that of the folder's last stored event, refresh and prune fail for that folder and name both times. A published archive is never reopened. | Agent |

### 8. Runs, failures and stopping halfway

| Choice | Decision | Decided by |
|---|---|---|
| Starting work | Buttons on the page, and commands for cron. | Owner Q6 |
| One writer | The commands ask the running service to do the work over HTTP, so one process owns the log and feeds. They fail if it is not running. | `boundary-communication#single-owner` |
| Overlapping runs | Save, refresh and prune take turns; a second waits for the first. | Agent |
| Saving ticks | Ticks are stored before any mail is fetched. If the fetch fails, the folder stays ticked and "not fetched yet". The next save or refresh does its first fetch. | Agent |
| Unticking | Files stay and refresh stops. | Owner, table |
| Re-ticking | No second initial archive. The next refresh adds what entered the folder in the meantime. | Owner, table |
| One folder fails | The others continue, and each failure is reported by folder. | `failure-identity#split-by-what-caller-acts-on` |
| Fastmail unavailable | No connection, a refused token or a server error is one identity, `mailbox.ErrUnavailable`. It ends the run at once and is reported once. Finished folders are kept. | `failure-identity#give-failure-identity`; `scrub-on-entry#validate-at-boundary` |
| Folder gone from Fastmail | Its files stay, refresh reports it, and the page lists it separately so it can be unticked. | Agent |
| Writing files | Write a temporary file beside the target, sync, then rename. Archives go first, oldest to newest, and `feed.xml` last, so no link points to a missing file. | Agent |
| Stopped after storing | Startup renders the files from the log. If a write fails while running, the next run writes that folder's files first. | Owner, table; Design for Replay, point 5 |

### 9. Testing

| Choice | Decision | Decided by |
|---|---|---|
| Layers | Unit, black-box and consumer-side contract tests. No automated test reaches Fastmail. Recorded in `.bjornstack/conventions.md`. | Brief; `testing#layer-by-what-you-verify` |
| Browser tests | Playwright. One test each for Save, Refresh and Prune, with named steps and one failure step each. | Brief; Owner, table; `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step` |
| Playwright runner | The official `@playwright/test`, used only for development. | Agent |
| Fastmail in tests | Replaced at the network boundary through `MAILFEED_JMAP_SESSION_URL`. The tool is the builder's choice. The stand-in fails the test on any JMAP method outside section 4. | Brief; `testing__black-box-integration#real-inside-stub-outside` |
| Captured mail | Names, addresses, subjects, bodies, ids and tokens are replaced with made-up values before a capture is committed. | Agent |
| Contract tests | `mailbox` is tested against captured responses, covering only the fields it uses. | `testing__contract#identify-what-you-use`, `#tests-against-stub` |
| Unit tests | Rules use plain values and no doubles. Coordinators get a double for each collaborator: one success, and one error per call that can fail. | Brief; `testing__unit#real-inputs-no-doubles`, `#n-plus-one-tests` |
| Prune in the browser | Starts from a committed event log with entries added in 2020, and uses the real clock. No setting overrides the time. | `time-in-tests#how-tests-get-times` |
| Isolation | Each browser test has its own port, directories and Fastmail stand-in. | `testing__black-box-integration#scope-data-per-test` |
| Time zones | Week rules are tested with times east and west of UTC. The whole suite runs under `TZ=Pacific/Kiritimati` and again under `TZ=Pacific/Pago_Pago`. | `utc-computation#test-east-and-west`, `#run-tests-in-other-zones` |

### 10. How the work is cut

| Choice | Decision | Decided by |
|---|---|---|
| Slice 0 | Yes, because this is a new service. No mail features. | Owner, table; `thin-vertical-slice#needs-slice-zero` |
| Business slices | Choosing folders, first fetch, refresh, prune and commands. All are vertical. | `thin-vertical-slice#one-slice-not-split` |
| Choosing before fetching | Together they are too large to review: JMAP, the event log, the page and Atom output are all new. They are cut along what the user does: choose, then receive. | `thin-vertical-slice#one-slice-not-split`, case 2 |

## Stories

Build them in order. Each includes its tests.

### Story 0: The service runs (slice 0)

As the owner, I can start mailfeed and open its page.

- [ ] `mailfeed serve` with the required settings answers `GET /` with a page
      titled "mailfeed".
- [ ] It listens on `127.0.0.1:8080` unless `MAILFEED_LISTEN` says otherwise.
- [ ] A missing required setting, a wildcard listen host without a base URL, or
      a data and output directory inside one another stops startup with a
      non-zero exit. The message names the variables and values, but never
      shows the token.
- [ ] A cross-origin POST, or a request with an unknown `Host`, gets 403.
- [ ] One documented command runs the unit and Playwright tests under both time
      zones in section 9.
- [ ] `.bjornstack/conventions.md` records the test layers.

**Tests:** a Playwright test opens the page (story 1 replaces it). Unit rows
cover the settings and allowed hosts.

### Story 1: Choose folders (slice 1, vertical)

As the owner, I can see my Fastmail folders and save which ones I want.

- [ ] The page shows every folder as a labelled checkbox, with children in an
      `<ol>` nested in their parent's `<li>`. Siblings are ordered by JMAP
      `sortOrder`, then name.
- [ ] Save stores one event per changed tick, and the page confirms the save.
      Saving with no change stores nothing.
- [ ] Ticks are still there after a reload and after a restart.
- [ ] A ticked folder that is gone from Fastmail appears under "No longer in
      Fastmail" with its saved name, and can be unticked.
- [ ] If Fastmail is unavailable, the page says so with the reason and status
      502. A save made then stores nothing and says so.
- [ ] An invalid folder list shows an error naming every bad folder.
- [ ] A cut-off last log line does not stop startup; a damaged earlier line
      does, and is named.

**Tests**
- Playwright, Save: "nested folders are shown", "ticks are saved", "ticks
  survive a restart", "Fastmail unavailable is shown".
- Unit: building and ordering the tree, invalid lists, tick changes, applying
  events, reading a damaged log, the save coordinator.
- Contract: the session and `Mailbox/get`.

### Story 2: Get unread mail on first save (slice 2, vertical)

As the owner, when I first save a folder, I get a feed address and an archive
of its unread mail.

- [ ] The first save of a folder fetches all its unread emails, however many
      JMAP pages that takes, and leaves them unread in Fastmail.
- [ ] `initial-archive.xml` holds exactly those emails as described in section
      5, and has no `prev-archive`.
- [ ] `feed.xml` has no entries, and its `prev-archive` is the absolute address
      of `initial-archive.xml`.
- [ ] Files are at the path in section 6. Ticking only `Work/Invoices` creates
      `Work/Invoices/feed.xml` and no feed in `Work`.
- [ ] Both files are served under `/feeds/` as `application/atom+xml`.
      Directory listings and dotfiles get 404.
- [ ] The page links each fetched folder to its `feed.xml` and
      `initial-archive.xml`.
- [ ] Saving again, or unticking and re-ticking, does not fetch the folder
      again.
- [ ] A folder whose fetch fails stays ticked and shows "not fetched yet" with
      the reason. The next save fetches it. This includes folders ticked in
      story 1.
- [ ] An unusable email is reported with its id and reasons, and the others are
      saved.
- [ ] If the service stops after storing the event but before writing files,
      the next start writes them.
- [ ] Restarting with a new base URL updates the links in every file.

**Tests**
- Playwright, Save: add "first save creates both files" and "failed fetch is
  shown and the tick kept". The second replaces "Fastmail unavailable is
  shown", which becomes a black-box HTTP test of the page.
- Unit: rendering whole documents, HTML and plain bodies, missing subject and
  sender, disallowed characters, stable ids, path encoding and clashes,
  unusable emails, the first-fetch coordinator.
- Contract: `Email/query` and `Email/get`.

### Story 3: Refresh (slice 3, vertical)

As the owner, I can press Refresh and see new mail in my feed reader.

- [ ] Refresh checks every ticked folder and adds what entered it since the
      last check to `feed.xml`, read or not. Existing entries and
      `prev-archive` stay.
- [ ] An old email moved into the folder is added, with its original received
      time as `published`.
- [ ] An old email that only changed its read mark is not added.
- [ ] An email that leaves and returns gets no second entry.
- [ ] A refresh that finds nothing new changes no file.
- [ ] A ticked folder not fetched yet gets its first fetch, as in story 2.
- [ ] Unticked folders are not checked. After re-ticking, the next refresh adds
      what entered in the meantime.
- [ ] A renamed or moved folder keeps its path, and the page shows its new
      name.
- [ ] The page shows, for each folder, how many entries were added, any
      unusable emails and any failure. One folder's failure does not stop the
      others.
- [ ] If Fastmail is unavailable, the run stops, says so once, and keeps the
      folders already done.
- [ ] A clock set back to an earlier week fails that folder, as in section 7.

**Tests**
- Playwright, Refresh: "new mail appears in feed.xml", "Fastmail unavailable is
  shown".
- Unit: arrived and left ids, returning mail, adding entries, restarted
  listings, the clock check, the refresh coordinator.

### Story 4: Prune (slice 4, vertical)

As the owner, I can press Prune so `feed.xml` holds only the current week.

- [ ] Every entry added in an ISO week before the current one moves to that
      week's archive. Current entries stay.
- [ ] Given `prev-archive` = `initial-archive.xml` and entries added on
      2020-03-04 and 2020-03-18, prune writes `archive-2020w10.xml` →
      `initial-archive.xml`, and `archive-2020w12.xml` →
      `archive-2020w10.xml`. `feed.xml` → `archive-2020w12.xml`. There is no
      week 11 file.
- [ ] An entry added at `2027-01-04T00:30:00+02:00` belongs to 2026w53, and one
      added at `2027-01-03T21:00:00-05:00` to 2027w01.
- [ ] Archives already published are not changed.
- [ ] Pruning again in the same week changes no file.
- [ ] Unticked folders with a feed are pruned. Folders not fetched yet are
      skipped.
- [ ] Prune works while Fastmail is unavailable.
- [ ] If the service stops between any two file writes, every `prev-archive`
      still points to an existing file, and the next start completes the prune
      with no entry lost or repeated.
- [ ] The page shows, for each folder, the archives made and entries moved, or
      the failure.

**Tests**
- Playwright, Prune, from the 2020 event log: "old entries move to linked
  archives", "failed file write is shown".
- Unit: week decisions, the chain for none, one and several weeks, write order,
  the clock check, the prune coordinator.

### Story 5: Commands for cron (slice 5, vertical)

As the owner, I can refresh and prune from cron.

- [ ] `mailfeed refresh` and `mailfeed prune` do the same as the buttons and
      print the same results per folder.
- [ ] They find the service through `MAILFEED_LISTEN`, using loopback when its
      host is a wildcard. They need no token or directories.
- [ ] Exit code 0 means every folder succeeded; 1 means a folder or the whole
      run failed. Failures go to stderr.
- [ ] An unusable email is reported on stderr, but does not change the exit
      code.
- [ ] If the service is not running, the command exits 1 and names the address
      it tried.
- [ ] A command started during another run waits for it.
- [ ] The README shows a crontab example running `refresh`, then `prune`.

**Tests**
- Black-box, no browser: `refresh` adds an email; `refresh` with no service
  running exits 1; `prune` archives the 2020 entries.
- Unit: turning results into output and an exit code.
