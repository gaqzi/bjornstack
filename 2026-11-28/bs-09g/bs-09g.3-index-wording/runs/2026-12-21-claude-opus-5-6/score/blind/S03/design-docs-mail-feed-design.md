# mailfeed: design and stories

`mailfeed` turns chosen Fastmail folders into Atom feeds, so the owner can
read folders such as newsletters in their own feed reader.

- **User**: the owner alone, on a private network.
- **Reader**: a feed reader that polls `feed.xml` over HTTP and follows
  `prev-archive` links to reach older items.
- **Out of scope**: changing anything in Fastmail, including marking mail
  read; saving attachments; a scheduler inside the service; public access or
  login; deleting collected mail from the feeds; showing times on the page.

## How to read "Decided by"

- **Owner, brief**: the owner's first request.
- **Owner, t1 to t11**: the owner's numbered answers.
- **`strategy#step`**: a call settled by that strategy step.
  `design-for-replay` is a tenet, cited by its numbered rule or by a heading.
- **Call from X**: no strategy step settles it. The designer decided it from
  the fact named, and the owner may correct it.

## Design choices

Each choice comes after the ones it depends on.

### 1. Names and parts

| Choice | Decision | Decided by |
|---|---|---|
| Service name | `mailfeed` | Owner, t10 |
| Domain packages | `mailbox`: Fastmail's folders and emails. `subscription`: which folders are ticked and how far each has been checked. `feed`: entries, Atom files, output paths and the archive chain. | Owner, t11; `domain-first-packaging#name-for-domain` |
| Coordination | Package `mailfeed` holds save, refresh, prune and the page. It imports the three domains, which never import each other. | `domain-first-packaging#no-sibling-domain-imports` |
| Email to entry | A pure function in `mailfeed` turns a `mailbox.Email` into a `feed.Entry`. | `domain-first-packaging#no-sibling-domain-imports`; tenet `compute-or-coordinate` |
| JMAP types | They stay inside `mailbox`. | `domain-first-packaging#wrap-external-at-boundary` |
| Exports | Unexported unless another package needs the symbol now. | `intentionally-public#promote-on-concrete-need` |

```
cmd/mailfeed/            commands and wiring
internal/mailfeed/       save, refresh, prune, page
internal/mailbox/        JMAP client; Folder, Email, Checkpoint
internal/subscription/   ticks and checkpoints
internal/feed/           entries, Atom files, paths, archive chain
e2e/                     Playwright tests and the JMAP stand-in
```

### 2. Who owns the data

| Data | Owner | Decided by |
|---|---|---|
| Folders, mail, read marks | Fastmail. The service calls only `Mailbox/get`, `Email/query`, `Email/get` and `Email/changes`, never a `/set` method. | Owner, t5 |
| Ticks and checkpoints | `subscription`, in `subscription.db` | `boundary-communication#single-owner` |
| Entries, paths, archive chain, XML files | `feed`, in `feed.db` and the output directory | `boundary-communication#single-owner` |

No package opens another's database or files
(`boundary-communication#remove-back-doors`).

### 3. What is stored

| Choice | Decision | Decided by |
|---|---|---|
| Form | Stored events, never edited. Current state and XML files are derived from them. | `design-for-replay`, rules 2 to 4 |
| Store | One SQLite file per owning package, in a state directory outside the output directory. Each has an events table. Use a driver that needs no C compiler. SQLite lets a run read only the entries it needs, not every stored mail. | `design-for-replay`, "Small systems too"; call from t4: full bodies make the store large |
| Shared event-store code | None. The two packages each write their own small table code. | `earned-abstraction#keep-duplication-under-three` |
| Email content | The event holds the whole entry. Mail deleted in Fastmail stays in the feed, and files can be rebuilt without Fastmail. The cost is keeping each mail twice on disk. | `design-for-replay`, "Relying on another system": the design avoids the loss |

| Event | Owner | Holds |
|---|---|---|
| `folder-ticked` | `subscription` | folder ID, time; on the first tick, also the starting checkpoint |
| `folder-unticked` | `subscription` | folder ID, time |
| `folder-checked` | `subscription` | folder ID, new checkpoint, skipped emails with reasons |
| `feed-started` | `feed` | folder ID, title, output path, initial entries, time |
| `entries-added` | `feed` | folder ID, entries, time |
| `week-archived` | `feed` | folder ID, ISO year and week, entry IDs, the file's `prev-archive`, time |

A **checkpoint** is Fastmail's email state string plus the UTC time it was
read.

### 4. Finding mail

| Choice | Decision | Decided by |
|---|---|---|
| First save | Collect all unread mail in the folder. "First" means the folder has no feed yet. | Owner, brief |
| Refresh | Collect everything that arrived since the checkpoint, read or unread. | Owner, t5 |
| How | `Email/changes` from the checkpoint, following `hasMoreChanges`. Take created emails that are in the folder now. | Call from t5: this finds arrivals without comparing clocks |
| Expired checkpoint | When Fastmail answers `cannotCalculateChanges`, `mailbox` queries the folder for mail received from 10 minutes before the checkpoint time, but never before the folder's first tick. Callers see no difference. | `testing__unit#wrap-retry-and-fallback`; margin is a call from the two clocks involved |
| Duplicates | `feed` ignores an email ID it already holds for that folder. | `design-for-replay`, rule 5 |
| Mail moved in by hand | Collected if it arrived in the account since the last check and is in the folder at refresh. Older mail moved in later is not. | Call from t5: "arrived since the last check" |
| Parent and child folders | Independent. Ticking a parent does not tick its children or include their mail. | Owner, brief: checkbox state is per folder |

### 5. Checking what comes in

| Choice | Decision | Decided by |
|---|---|---|
| Unusable email | One with no ID, no valid received time, or no readable body part. An empty body is valid. | `scrub-on-entry#define-valid-values` |
| What happens | Save the rest and report the bad one. | Owner, t6 |
| Report | Name every fault in each bad email. Show at most 20 emails, with totals for errors found, emails checked and emails shown. | `scrub-on-entry#validate-at-boundary` |
| Retrying it | Not retried: the checkpoint moves on, and `folder-checked` keeps its ID and reasons. | Call from t6: one bad email must not block a folder |
| Missing subject or sender | Not faults. Use `(no subject)` and `Unknown sender`. | Call from Atom requiring a title and an author |
| Email gone before it is fetched | Left out, not reported as a fault. | Call from t6: there is no email to report |

### 6. Entries and files

| Choice | Decision | Decided by |
|---|---|---|
| Body | Full HTML. With no HTML, plain text, escaped and with line breaks kept. | Owner, t4 |
| Attachments | Names only, listed after the body. Images embedded in a mail as attachments therefore do not show. | Owner, t4 |
| Dates | `published` and `updated` are the time Fastmail received the email, in UTC. The sender's own date and offset are dropped. | Owner, t7; `utc-computation#convert-to-utc-on-entry` |
| IDs | Name-based UUIDs as `urn:uuid:`. An entry's comes from the account and email IDs; a feed's from the account and folder IDs. All files of one folder share the feed ID. | Call from t1: the reader must recognise an entry after it moves to an archive |
| Order in a file | Newest first. | Call from t1 |
| Links | `feed.xml` has `self` and `prev-archive`. Archives have `self`, `current` and, except the initial one, `prev-archive`. Links are absolute, using the base URL. | Owner, brief and t2; Atom paging (RFC 5005) |
| Archive marker | Archive files carry RFC 5005's `fh:archive` element. | Call from t1: the reader follows archives |
| Invalid characters | Those XML forbids are removed. | Call from mail being untrusted input |
| File `updated` | The time of the latest event that changed the file, so rebuilding gives the same bytes. | `design-for-replay`, rule 4 |
| Base URL changes | `feed` records the base URL it last wrote with. On the next start or command, it rewrites all files if that differs. | Owner, t2; `design-for-replay`, rule 4 |

### 7. Output paths

| Choice | Decision | Decided by |
|---|---|---|
| Layout | One directory per folder, nested as in Fastmail. An unticked parent gets a directory but no feed. | Owner, brief |
| Renames and moves | The path and feed title stay as first created. | Owner, t9 |
| Unsafe names | `/`, `\` and control characters become `_`. So does a leading dot. A name ending in `.xml` gets a trailing `_`. Names are cut to 200 bytes at a character boundary. | `scrub-on-entry#define-valid-values` |
| Path already taken | Add `-2`, then `-3`. Compare without regard to case. | Call from t9: a new folder can take a renamed folder's old name |

### 8. Prune and the archive chain

| Choice | Decision | Decided by |
|---|---|---|
| What moves | Entries from ISO weeks that have ended, by received time. The current week and later stay. | Owner, t7 |
| Week boundaries | UTC. The owner's zone is undecided, and nothing here is read against one zone's clock. | Owner, "Already settled" reply; `utc-computation#utc-unless-one-zone-matters` |
| File name | `archive-<ISO year>w<ISO week>.xml`, week in two digits, such as `archive-2026w53.xml` | Owner, brief; two digits is ISO 8601 form |
| Several weeks | One archive per week, oldest first. | Owner, t7 |
| Links | A new archive takes `feed.xml`'s current `prev-archive`. `feed.xml` then points to the new archive. | Owner, brief |
| Mail for a week already archived | Added to that week's archive, whose link and place in the chain stay the same. This happens when Sunday's last mail is collected after Monday's prune. | Owner, t7: one archive per week |
| Which folders | Every folder with a feed, ticked or not. | Owner, brief: `feed.xml` holds the current week |

Example: `feed.xml` points to `initial-archive.xml` and holds mail from
2026w51 and 2026w52. After a prune in 2026w53:

```
feed.xml -> archive-2026w52.xml -> archive-2026w51.xml -> initial-archive.xml
```

### 9. Runs that stop halfway, and runs that overlap

| Choice | Decision | Decided by |
|---|---|---|
| Order of a first save | 1. Read the checkpoint. 2. Store `folder-ticked`. 3. Fetch unread mail. 4. Store `feed-started`. 5. Write files. 6. Store `folder-checked`. | `design-for-replay`, rule 2 |
| Order of a refresh | 1. Fetch. 2. Store `entries-added`. 3. Write files. 4. Store `folder-checked`. | `design-for-replay`, rule 2 |
| Order of a prune | 1. Store all `week-archived` events in one transaction. 2. Write archives, oldest first. 3. Write `feed.xml`. | `design-for-replay`, rule 2 |
| Writing a file | Write a temporary file in the same directory, sync it, then rename it. `feed.xml` is always last, so it never links to a missing file. | Call from t1: the reader may poll at any moment |
| Catching up | `feed` records the last event written to files for each folder. Service start and every save, refresh and prune first finish any folder that is behind. | `design-for-replay`, rule 5 |
| Unfinished first save | A ticked folder with no feed gets its first collection on the next save or refresh. Unread mail is then judged at that time. | `design-for-replay`, rule 5 |
| Overlapping runs | Save, refresh and prune take one lock file in the state directory. A second run waits for the first. | Call from t3: cron and the page can overlap |
| One folder fails | The others continue. The failed folder keeps its old checkpoint and is reported. | `failure-identity#split-by-what-caller-acts-on` |
| Retries | None within a run. The next run tries again. | Call from t3: cron runs repeatedly |

### 10. Page, commands and settings

| Choice | Decision | Decided by |
|---|---|---|
| Triggers | Page buttons, plus `mailfeed refresh` and `mailfeed prune`. `mailfeed serve` runs the page. | Owner, t3 |
| Page | At `/`. Nested `<ol>` lists with a checkbox per folder, a feed link where one exists, and Save, Refresh and Prune buttons. Siblings follow Fastmail's sort order, then name. | Owner, brief and t3; order is a call from Fastmail supplying one |
| Results | Each action finishes before the page answers, then shows counts and problems per folder. | Call from t2: one user |
| Feed URLs | `<base URL>/feeds/<path>/feed.xml`. Only files in the output directory are served, with no directory listings. | Owner, t2 |
| Access | No login. The default listen address is `127.0.0.1:8080`; the owner sets a private address. Form posts from other sites are refused. | Owner, t2 |
| Unticking | Refreshing stops and files stay. Ticking again resumes from the last checkpoint. | Owner, t8 |
| Exit codes | `0` when every folder worked, even with skipped emails. `1` when any folder failed. Problems go to stderr. | Call from t3: cron reads both |
| Failure messages | They name the folder, the values involved and what was expected. No failure gets its own identity until a caller handles it differently. | `failure-identity#message-for-the-fixer`, `failure-identity#give-failure-identity` |

| Setting | Meaning | Default |
|---|---|---|
| `MAILFEED_TOKEN` | Fastmail API token; a read-only one is enough. Never logged or shown. | required |
| `MAILFEED_BASE_URL` | URL the feed reader uses | required |
| `MAILFEED_OUTPUT_DIR` | Feed files | required |
| `MAILFEED_STATE_DIR` | Databases and lock; must be outside the output directory | required |
| `MAILFEED_LISTEN` | Listen address | `127.0.0.1:8080` |
| `MAILFEED_JMAP_SESSION_URL` | JMAP session address | `https://api.fastmail.com/jmap/session` |

Environment variables are a call from t3: cron and the service can share one
settings file.

### 11. Time

| Choice | Decision | Decided by |
|---|---|---|
| Reading the clock | Once per run, converted to UTC and passed in as data. | `time-in-tests#clock-in-coordination-only`, `utc-computation#convert-to-utc-on-entry` |
| Test clock | None. No setting overrides the current time. | `time-in-tests#controlled-clock-as-collaborator` |

### 12. Tests

| Choice | Decision | Decided by |
|---|---|---|
| E2E | Playwright drives the real program with real databases and files. | Owner, brief |
| Fastmail in tests | Replaced at the network boundary, through the session URL setting. The builder chooses the tool. Tests fail on any call that would leave the machine. | Owner, brief; `testing__black-box-integration#real-inside-stub-outside` |
| Response data | Captured or handwritten, with no real mail, addresses, IDs or tokens. | Owner, brief; call from mail being private |
| Browser tests | One test per interaction (Save, Refresh, Prune), with named steps. Each has one failure step. | `testing__web-ui#browser-test-per-interaction`, `testing__web-ui#page-shown-failure-step` |
| Commands | One happy and one failing black-box test each. | `testing#budget-each-layer` |
| Rules | Unit tests with real values. | `testing__unit#real-inputs-no-doubles` |
| Coordinators | Every collaborator doubled: one success test, plus one test per call that can fail. | `testing__unit#double-every-collaborator`, `testing__unit#n-plus-one-tests` |
| Placement | Outside the package, through its exports. | `public-api-surface-testing#tests-outside-package` |
| JMAP agreement | Tests cover only the calls and fields used, against the stand-in. | `testing__contract#identify-what-you-use` |
| Separate data | Each test has its own directories, port and stand-in account. | `isolated-test-execution#unique-identity-per-test` |
| Dates in E2E | Old mail is dated 2024 and "current" mail 2099, so results never depend on the day. | `time-in-tests#fixed-times-far-from-boundaries` |
| Zones | Week tests use times east and west of UTC. The suite runs under `TZ=Asia/Tokyo` and `TZ=America/New_York`. | `utc-computation#test-east-and-west`, `utc-computation#run-tests-in-other-zones` |

### 13. How the work is cut

| Choice | Decision | Decided by |
|---|---|---|
| Slice 0 | Yes: the service, its store and its test setup have never run. | `thin-vertical-slice#needs-slice-zero` |
| Business work | Six vertical slices, one for each thing the owner can use apart, most wanted first. | `thin-vertical-slice#one-slice-not-split`, case 1 |
| Story 1's size | Stays whole although large. Listing folders without collecting mail gives the owner nothing to read. | `thin-vertical-slice#one-slice-not-split`, case 3 |

## Stories

Build in order. In every story, write the black-box test first
(`testing__outside-in-loop#happy-path-integration-test`).

### Story 0: The service runs and reaches Fastmail (slice 0)

As the owner, I start `mailfeed` and see that it reaches my account.

- [ ] `mailfeed serve` opens both databases, creating them if needed, and `/`
      shows "Connected to Fastmail" with the account name.
- [ ] If Fastmail refuses the token or cannot be reached, the page says which,
      with the address tried and never the token. The service keeps running.
- [ ] Startup with missing or invalid settings exits `1` and lists all of
      them. A state directory inside the output directory is invalid.
- [ ] One documented command runs the unit and Playwright tests under both
      time zones, with no Fastmail access.
- [ ] `.bjornstack/conventions.md` records the test layers: unit, black-box
      (the brief's "E2E") and consumer contract.
- [ ] A README lists the settings and commands.

**Tests**: one Playwright test opens the page; one black-box test covers a
refused token.

### Story 1: Tick a folder and read its unread mail (slice 1, vertical)

As the owner, I tick folders, press Save, and open their feeds in my reader.

- [ ] The page lists every mailbox in nested `<ol>` elements matching
      Fastmail's nesting, each with a labelled checkbox.
- [ ] Save stores the ticks. They remain after a reload and a restart.
- [ ] A first save creates the folder's directory, `initial-archive.xml` with
      all its unread mail, and an empty `feed.xml` whose `prev-archive` is the
      initial archive's absolute URL.
- [ ] A folder with no unread mail gets an `initial-archive.xml` with no
      entries.
- [ ] More unread mail than one JMAP response allows is still all collected.
- [ ] Entries, files and paths follow sections 6 and 7.
- [ ] The page shows each new feed's link and entry count, and the link opens
      `feed.xml`.
- [ ] Saving again without changes fetches no mail and changes no file.
- [ ] If Fastmail cannot be reached when Save is pressed, no tick is stored
      and the page says so.
- [ ] If fetching fails for one folder, the others finish. The failed one
      stays ticked, is reported, and is collected on the next save.
- [ ] If the program stops after storing `feed-started`, the next start writes
      the missing files.
- [ ] Until story 4, an unusable email fails its whole folder with a report.
- [ ] Until story 5, a ticked folder's checkbox is disabled.
- [ ] A Save posted from another site is refused.

**Tests**
- Playwright, Save: ticks and feeds appear; ticks persist after a restart; an
  unreachable Fastmail is shown.
- Unit: nested list; email to entry (HTML, plain text only, attachments, no
  subject, no sender, forbidden characters); paths (unsafe, `.xml`, long,
  taken); initial files; file bytes identical when rebuilt.

### Story 2: Refresh for new mail (slice 2, vertical)

As the owner, I press Refresh or let cron run it, and new mail appears in
`feed.xml`.

- [ ] The Refresh button and `mailfeed refresh` do the same work on every
      ticked folder and report the number of new entries for each.
- [ ] Mail that arrived since the last check is added to `feed.xml`, read or
      unread. Archives and `prev-archive` do not change.
- [ ] Mail already in `initial-archive.xml` or `feed.xml` is not added again.
- [ ] Mail that arrived while the first save was running is not missed.
- [ ] With an expired checkpoint, refresh still adds new mail without
      duplicates or mail from before the folder's first tick.
- [ ] A refresh with nothing new changes no file.
- [ ] If one folder fails, the others finish, its checkpoint stays put, and
      the command exits `1` naming it.
- [ ] A refresh stopped after storing entries but before moving the checkpoint
      leaves no missing or repeated entry after the next run.
- [ ] A ticked folder with no feed yet gets its first collection.
- [ ] Two refreshes started together run one after the other.
- [ ] Nothing in Fastmail changes: the stand-in sees no `/set` call.

**Tests**
- Playwright, Refresh: new mail appears in the served `feed.xml`; a failed
  folder is shown.
- Black-box, command: success exits `0`; one failed folder exits `1`.
- Unit: adding entries and ignoring known IDs; choosing created mail in the
  folder; the expired-checkpoint path and its lower bound.

### Story 3: Prune ended weeks into archives (slice 3, vertical)

As the owner, I press Prune or let cron run it, so `feed.xml` stays small and
older mail stays reachable.

- [ ] The Prune button and `mailfeed prune` do the same work on every folder
      with a feed, and report the archives written.
- [ ] Prune makes no call to Fastmail.
- [ ] Entries from ended ISO weeks move to their week's archive. Entries from
      the current week or later stay in `feed.xml`.
- [ ] With two ended weeks, the chain is `feed.xml`, newer week, older week,
      then the former `prev-archive`.
- [ ] Following `prev-archive` from `feed.xml` reaches `initial-archive.xml`
      and every collected entry exactly once.
- [ ] An entry for a week already archived joins that file. No link changes.
- [ ] With nothing to move, no file changes.
- [ ] If the program stops between writing an archive and writing `feed.xml`,
      the next run finishes the prune and no entry is lost.
- [ ] The README gives a cron example that runs refresh before prune.

**Tests**
- Playwright, Prune: collect 2024 and 2099 mail through Refresh, press Prune,
  then follow the served chain. The failure step makes one folder's output
  directory unwritable and sees it reported.
- Black-box, command: success exits `0`; an unwritable directory exits `1`.
- Unit, chain: no ended weeks, one, two, a week already archived.
- Unit, week boundaries:

| Received | ISO week in UTC |
|---|---|
| `2027-01-03T23:59:59Z` | 2026w53 |
| `2027-01-04T00:00:00Z` | 2027w01 |
| `2027-01-04T00:30:00+02:00` | 2026w53 |
| `2027-01-03T21:00:00-05:00` | 2027w01 |

### Story 4: One bad email does not block a folder (slice 4, vertical)

As the owner, I get all usable mail and hear about any the service could not
use.

- [ ] A first save or refresh with one unusable email saves the others and
      moves the checkpoint on.
- [ ] The page, or stderr for the command, names the folder, the email's ID
      and every fault in it.
- [ ] With more than 20 bad emails, 20 are shown, with the totals from
      section 5.
- [ ] Skipped emails alone leave the exit code at `0`.
- [ ] The next refresh does not report the same email again.
- [ ] A failed connection is reported as a folder failure, not as a bad email.

**Tests**: a named step in the existing Refresh test shows the skipped email.
Unit tests cover each fault, an email with two faults, and 20 and 21 bad
emails.

### Story 5: Untick a folder and resume later (slice 5, vertical)

As the owner, I stop following a folder without losing its feed, and pick it
up again later.

- [ ] Ticked folders can be unticked. After Save, refresh skips them.
- [ ] Their files stay, are still served, and are still pruned.
- [ ] After ticking one again, the next refresh adds everything that arrived
      since its last check. `initial-archive.xml` is not recreated.
- [ ] A folder renamed or moved in Fastmail shows its new name on the page and
      keeps its feed URL.
- [ ] A ticked folder deleted in Fastmail appears under "No longer in
      Fastmail", where it can be unticked. Its files stay.

**Tests**: a named step in the existing Save test unticks, re-ticks and
refreshes. Unit tests cover the tick events a save produces, and the page's
renamed and deleted folder states.

### Story 6: Change the base URL (slice 6, vertical)

As the owner, I move the service to another address and my feeds keep working.

- [ ] After a restart with a new `MAILFEED_BASE_URL`, every link in every file
      uses it.
- [ ] Entry IDs, feed IDs, dates and content do not change, so the reader
      shows nothing as new.
- [ ] If the rewrite stops halfway, the next start finishes it.
- [ ] A restart with the same base URL rewrites nothing.

**Tests**: one black-box test restarts with a new base URL and follows the
chain. Unit tests cover the decision to rewrite.
