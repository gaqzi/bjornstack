# mailfeed: design and stories

## What it is for

`mailfeed` lets its owner read newsletters in a feed reader (NetNewsWire)
instead of in the mail client. The owner ticks Fastmail folders on a local
page. Each ticked folder becomes an Atom feed holding the whole of each mail
and a link to it in Fastmail.

- **User:** the owner, who is the only reader.
- **Runs as:** a localhost page, plus two commands started by systemd timers.
- **Produces:** files. The owner's existing web server publishes them on a
  private network.

**Out of scope**

- Changing anything in Fastmail, including marking mail as read.
- Serving the feeds, or protecting them; the web server does that.
- Refresh and prune buttons on the page. They may come later.
- Attachments. The Fastmail link leads to them.
- Deleting stored mails or feed files.

## How to read "Decided by"

- **Brief**: the owner's first request.
- **A1.n**, **A2.n**: the owner's answer n in the first or second round.
- **A3**: the owner's answer after reading the first draft of this file.
- **A1 table**, **A2 list**: a proposal the owner accepted in that round.
- `strategy#step`: the strategy step that settles it.

## Design choices

### Parts and ownership

| # | Decision | Decided by |
|---|---|---|
| 1 | The program is `mailfeed`, with the commands `serve`, `refresh` and `prune`. | Name: A2.1. Commands: Brief, A1.3 |
| 2 | Package `mailbox` owns what a folder and a mail are, and reads them from Fastmail. JMAP types never leave it. | Name: A2.1. `domain-first-packaging#wrap-external-at-boundary` |
| 3 | Package `subscription` owns which folders are ticked, how far each has been read, each folder's directory, and the stored history and mail copies all of that comes from. | Name: A2.1. `boundary-communication#single-owner` |
| 4 | Package `feed` owns the Atom files: entries, archives, which week a mail belongs to, and the links between files. Nothing else writes to the output directory. | Name: A2 (proposed, not corrected). `boundary-communication#single-owner` |
| 5 | These three never import each other. The root package `mailfeed` holds the page and the save, refresh and prune operations, and converts between the packages' types. | `domain-first-packaging#no-sibling-domain-imports` |
| 6 | Which mails are new, which week a mail belongs to, what prune moves and how the files link are pure functions. The operations only call them and pass data on. | Tenet Compute or Coordinate, `logic-apart-from-collaborators` |

### Reading Fastmail

| # | Decision | Decided by |
|---|---|---|
| 7 | The token is read-only, and the program contains no JMAP call that changes data. | A1.4 |
| 8 | The first import of a folder takes every unread mail. It also records the ids of all mails then in the folder, except any skipped under choice 12, so mail already read is not taken for new later. | Unread: Brief. Recording ids: follows from A1.4 |
| 9 | After that, a mail is new when it is in the folder and its id has not been recorded for that folder. This finds mail already read elsewhere, mail moved in by hand, and mail that arrived while the folder was unticked, whatever its date. | A1.4, A2.2, A2.3 |
| 10 | A mail that arrives and leaves the folder between two refreshes is not seen. | Follows from hourly refresh, A1.3 |
| 11 | A full copy of each imported mail is stored, including images embedded in its body. Feed files are built from the copies, so deleting a mail in Fastmail changes no feed. Its link then no longer works. | A2.4, A2 list |
| 12 | A mail needs an id and a received time. A mail lacking either is skipped with a logged warning naming the folder, and the folder's other new mails are saved. Its id, if it has one, is not recorded, so it is imported if a later refresh finds it complete. It is not a failure: it never blocks a refresh or changes the exit status. A missing subject, sender or body is valid. | Skip, warn, save the rest, never block: A3, confirmed by the owner, as `scrub-on-entry#validate-at-boundary` asks. Not recording the id: follows from A1.4, every arrived mail is wanted |

### History and recovery

| # | Decision | Decided by |
|---|---|---|
| 13 | Every change is stored as an event before any feed file is written: *folder followed* (with its directory), *folder unfollowed*, *mails imported* (ids, and the recorded ids of choice 8 on a first import), *feed pruned* (which mails went to which week). Events are never edited. | A1 table; tenet Design for Replay, `act-only-after-stored`, `events-unedited-tombstone-removal` |
| 14 | Mail copies are kept beside the events rather than in them, so an hourly refresh need not read every mail ever stored. A copy is safely on disk before the event that names it, and is never edited. | Tenet Design for Replay (the event store holds what a replay needs); A2.4 |
| 15 | Feed files are derived from events and copies only, and can all be rebuilt from them. Dates in the files come from the events and mails, never from the time of writing. | Tenet Design for Replay, `state-only-from-projectors` |
| 16 | For each folder the program records the last event its files include. Every save, refresh and prune first finishes any folder whose files are behind. | Tenet Design for Replay, `outside-effect-once-per-event` |
| 17 | Each file is replaced whole, never left half written. Files are written oldest archive first and `feed.xml` last. A stop between files can leave a mail in two files until the next run, but never in none. | A1 table (a stopped run neither loses nor repeats mails once finished) |
| 18 | If the first import fails, the tick is kept, the page says the backlog is not fetched yet, and the next refresh does the first import. | A1.3 (the next run catches up); tenet Design for Replay |
| 19 | The page and the commands are separate processes sharing one history. Only one save, refresh or prune runs at a time; the others wait. The page reads the history afresh on each load. | `boundary-communication#single-owner` |
| 20 | The history lives in its own directory. The program refuses to start if that directory is inside the output directory, since that one is published. | A1.2 |

### Feeds and archives

| # | Decision | Decided by |
|---|---|---|
| 21 | Each ticked folder has its own directory and its own feed. The directories mirror the folder tree. Ticking a parent does not tick its subfolders; an unticked parent of a ticked folder is a directory with no feed in it. | Brief, A2 list |
| 22 | A folder's directory is fixed when it is first ticked. Renaming or moving the folder in Fastmail does not change it, so the reader's address keeps working. | A2 list; `grow-dont-break#add-new-alongside-old` |
| 23 | Characters unsafe in a file name become `-`. If the resulting path is taken by another folder or by a feed file, `-2`, `-3` and so on is added. | Follows from 21 and 22: one directory per folder, inside the output directory |
| 24 | The first import writes `initial-archive.xml` with all unread mails, and an empty `feed.xml` whose `prev-archive` is `initial-archive.xml`. Both are written even when nothing is unread. The owner opens or subscribes to the initial archive directly. | Brief, A2.5 |
| 25 | Refresh adds new mails to `feed.xml`, whatever week they were received. | Brief, A2.3 |
| 26 | Prune moves every mail received before the current ISO week out of `feed.xml`, into one archive per week received. If that week's archive exists, the mails are added to it. | A1.5, A2.3 |
| 27 | Archives are named `archive-<ISO year>w<ISO week>.xml` with a two-digit week, such as `archive-2025w01.xml`. | Brief; two digits is how ISO 8601 writes weeks |
| 28 | The chain runs `feed.xml`, newest week, older weeks, `initial-archive.xml`. An archive for a new latest week follows the brief exactly: it takes over `feed.xml`'s `prev-archive`, and `feed.xml` points to it. A late mail whose week has no archive gets one inserted in week order, and the next newer file is relinked to it. | Brief, A1.5, A2.3; inserting in week order confirmed in A3 |
| 29 | Weeks are computed in UTC from the time Fastmail received the mail. | Left to the rules by the owner; `utc-computation#utc-unless-one-zone-matters` |
| 30 | An unticked folder is skipped by both refresh and prune, and its files stay as they are. Ticking it again is not a first import. | A2.2 |
| 31 | Each entry has the whole mail body, unchanged except that embedded images are included in it and characters XML forbids are dropped. A text-only mail keeps its line breaks. Each entry links to the mail in Fastmail. | A1.1, A2 list |
| 32 | An entry's id depends only on the mail's Fastmail id, so moving it to an archive does not make it a new item. | Follows from the Atom format, where an entry's id is permanent |
| 33 | Links between files are relative. | A1.2: the service does not know the address the files are published at |

### Running and failing

| # | Decision | Decided by |
|---|---|---|
| 34 | The page listens on the loopback address only, and accepts a save only when sent from the page itself, so another site open in the browser cannot change the ticks. | A1.2 |
| 35 | Refresh runs hourly and prune weekly from systemd timers; a missed run is caught up by the next. | A1.3 |
| 36 | The supplied prune timer runs on Mondays at 12:00 UTC, not just after midnight, so Sunday night's mails spend hours in `feed.xml` first. The owner can change it. | A3 |
| 37 | If Fastmail cannot be reached or refuses the token, the run stops at once with one error. If one folder fails, it is reported, the other folders go on, and the command exits with a failure so systemd shows it. | `scrub-on-entry#validate-at-boundary`, `failure-identity#split-by-what-caller-acts-on` |
| 38 | "Folder not found" is the only failure with an identity of its own, because the page treats such a folder differently (story 4). | `failure-identity#give-failure-identity` |
| 39 | Every error message names the folder or mail, what failed and what was expected. The token never appears in a message or a log. | `failure-identity#message-for-the-fixer`; the token is a secret |
| 40 | No feature flags: everything here is new, and a folder has no feed until the owner ticks it. | `flag-your-changes#decide-what-needs-flag` |

### Testing

| # | Decision | Decided by |
|---|---|---|
| 41 | One Playwright test covers the full flow against the real program: save on the page, then run refresh and prune, and read the files. Each part is a named step. The page has one interaction, saving, so it needs no second browser test. | Brief; `testing__web-ui#browser-test-per-interaction` |
| 42 | No test contacts Fastmail. The program talks to a fake JMAP server over the network, through its ordinary setting for the JMAP address. The builder chooses the tool. | Brief, A1 table; `testing__black-box-integration#real-inside-stub-outside` |
| 43 | The fake answers with captured or hand-made JMAP responses, with private content replaced. It covers only the calls the program makes, and fails the test on any call that would change data. | Brief, A1.4; `testing__contract#identify-what-you-use` |
| 44 | Unit tests cover the pure functions of choice 6 with real values. Each operation has one success test, and one failure test per call that can fail. | Brief; `testing__unit#cover-input-space`, `testing__unit#n-plus-one-tests` |
| 45 | Functions that depend on the date take the current time as an argument. The program has no setting that overrides the clock. Full-flow tests use mail dated far in the past, or decades ahead for mail that must stay in `feed.xml`. | `time-in-tests#clock-in-coordination-only`, `time-in-tests#fixed-times-far-from-boundaries` |
| 46 | Week tests use times from zones east and west of UTC, and the suite runs with the machine set to each side. | `utc-computation#test-east-and-west`, `utc-computation#run-tests-in-other-zones` |
| 47 | Each test has its own history directory, output directory and fake server. | `isolated-test-execution#unique-identity-per-test` |
| 48 | There is no automated test against the real Fastmail. What only the real service can show is checked by hand once, in story 1. The test layers in use are recorded in `.bjornstack/conventions.md`. | Brief; `testing#layer-by-what-you-verify`. Manual check: A3 |

### How the work is cut

| # | Decision | Decided by |
|---|---|---|
| 49 | There is a slice 0, because this is a new project with a new way to run. | A1 table; `thin-vertical-slice#needs-slice-zero` |
| 50 | The rest is cut by what the owner does: follow a folder, get new mail, prune, handle changed folders. All four are vertical. | `thin-vertical-slice#one-slice-not-split`, case 1 |
| 51 | Story 1 is probably over the usual review size and stays whole. A page that lists folders but produces no feed is of no use, and stored copies are never edited, so mail imported without its images would never get them. | `thin-vertical-slice#one-slice-not-split`, case 3 |

## Known limits

- **Mail can leave `feed.xml` before NetNewsWire has fetched it.** This
  happens if the reader is off from the time a mail is added until prune
  runs, or if a late mail from an earlier week is picked up just before
  prune. The mail is then in its week's archive, which can be opened directly.
- **Stored mails only grow.** Nothing removes them. If removal is added later,
  it must itself be a stored event (tenet Design for Replay,
  `events-unedited-tombstone-removal`).

## Stories

Build them in order. In every story, the Playwright and unit tests named below
pass without contacting Fastmail, and choices 41 to 47 apply.

### Story 0: The program runs (slice 0)

As the owner, I can install `mailfeed` and see that it is running.

- `mailfeed serve` starts and answers a health check on the loopback address.
  It cannot be reached through the machine's other addresses.
- A systemd unit for `serve` is supplied, and the README says how to install it.
- One documented command builds the program and runs all tests, including a
  Playwright test that starts the program and opens the health check.
- `.bjornstack/conventions.md` records the test layers of choice 48.
- It does nothing with mail, and has no settings that nothing uses yet.

### Story 1: Tick a folder and read its backlog (vertical)

As the owner, I tick a newsletter folder and can read its unread mails in my
feed reader.

**Settings**
- The token, history directory, output directory, port and JMAP address can be
  set. The JMAP address defaults to Fastmail.
- A missing token or directory, or a history directory inside the output
  directory, stops the program at start with a message naming the setting.

**Page**
- It shows all Fastmail folders as nested `<ol>` lists, each folder with a
  checkbox labelled with its name.
- Folders that are ticked in the history are ticked on the page, also after a
  reload and after a restart.
- A save sent from another site is refused and changes nothing.
- If Fastmail cannot be reached or refuses the token, the page says so.

**First save of a folder**
- Ticking `Newsletters/Go Weekly` and saving creates
  `Newsletters/Go Weekly/initial-archive.xml` and
  `Newsletters/Go Weekly/feed.xml`. If `Newsletters` is not ticked, it gets no
  feed files.
- `initial-archive.xml` has one entry per unread mail, is marked as an archive
  document as RFC 5005 describes, and has no `prev-archive`.
- `feed.xml` has no entries, and its `prev-archive` is `initial-archive.xml`.
- With nothing unread, both files are still written.
- Mails already read are not in the files, and are recorded as in choice 8. The
  list of all mails is read before the unread ones, so a mail arriving between
  the two is imported rather than lost. If the folder changes while it is being
  listed, listing starts again.
- Both files are valid Atom.

**Entries**
- Each has the subject, sender, received time in UTC, whole body and Fastmail
  link. A mail without a subject is titled "(no subject)".
- HTML mails, text-only mails and mails with embedded images all show in full.
  Attachments are left out.

**Saving again**
- Saving a ticked folder again imports nothing and changes no files.
- Unticking a folder is stored and leaves its files alone. Ticking it again
  does not redo the first import.

**Failures**
- An unread mail without an id or received time is skipped, and a warning
  naming the folder is logged. The folder's other unread mails are imported,
  and the import counts as done.
- If one folder's import fails, the other folders' imports still finish. The
  page names the failed folder and says its backlog is not fetched yet.
- If the program stops after storing an import but before writing the files,
  the next save writes them, with every mail present once.

**Tests**
- Playwright steps: the nested list shows; saving creates both files; the ticks
  survive a reload; a failed import shows on the page.
- Unit: folder tree, directory names (unsafe characters, `..`, a taken path, a
  folder named `feed.xml`), feed construction, which mails are new, which mails
  are skipped (no id, no received time) with the others kept, and each
  operation's success and failures.

**Checked by hand, once, against the real account**
- The whole story works with a read-only token.
- An entry's link opens that mail in Fastmail. The address format is not
  established yet; take it from the real web app.
- NetNewsWire can subscribe to both files and shows a mail with its images.

### Story 2: New mail arrives by itself (vertical)

As the owner, I see new newsletters in my reader without doing anything.

- `mailfeed refresh` adds each new mail (choice 9) in each ticked folder to
  that folder's `feed.xml`, and leaves `prev-archive` as it was.
- A mail read elsewhere before the refresh is added. So is an old mail moved
  into the folder by hand.
- A mail already imported is never added twice, even if it leaves the folder
  and comes back.
- A mail deleted from Fastmail after import stays in the feed in full.
- With nothing new, no feed file changes.
- A new mail without an id or received time is skipped, and a warning naming
  the folder is logged. The folder's other new mails are added, the command
  exits with success if nothing else failed, and later refreshes work as usual.
  If a later refresh finds the mail complete, it is added then.
- An unticked folder is skipped. Once it is ticked again, the next refresh adds
  everything that arrived in between and is still in the folder.
- A folder whose first import failed gets it now, as in story 1.
- If one folder fails, the others are still refreshed. The command names the
  failed folder and exits with a failure.
- If Fastmail cannot be reached, the command stops with one error and no feed
  file loses anything.
- A refresh stopped at any point is completed by the next, with no mail lost or
  repeated.
- A refresh started during a save waits for it.
- An hourly systemd timer is supplied that also catches up after the machine
  has been off.

**Tests**
- Playwright flow, new step: the fake server gains a mail, refresh runs, and
  `feed.xml` holds it.
- A command test: Fastmail refuses the token, and refresh reports it and exits
  with a failure.
- Unit: adding to a feed, a skipped mail staying unrecorded so that it still
  counts as new, and the refresh operation's success and failures.

### Story 3: Old weeks move to archives (vertical)

As the owner, I keep `feed.xml` short, with earlier weeks in linked archives.

- `mailfeed prune` moves every mail received before the current ISO week (UTC)
  from each ticked folder's `feed.xml` into its week's archive. This week's
  mails stay.
- With `feed.xml` pointing to `initial-archive.xml` and holding mails received
  on 2024-01-03 and 2024-01-10, prune gives:
  `feed.xml` → `archive-2024w02.xml` → `archive-2024w01.xml` →
  `initial-archive.xml`.
- A late mail for a week that has an archive is added to it, and no link
  changes.
- A late mail for a week without one gets an archive inserted in week order. A
  mail from week 2 of 2024, when weeks 1 and 3 have archives, gives week 3 →
  week 2 → week 1.
- A mail received on 2024-12-30 goes to `archive-2025w01.xml`.
- Entries are the same in the archive as they were in `feed.xml`, including
  their ids. Weekly archives are marked as archive documents.
- With nothing to move, no file changes. Running prune twice gives the same
  files as running it once.
- Prune needs no contact with Fastmail.
- An unticked folder's files do not change.
- A prune stopped at any point is completed by the next save, refresh or prune.
  Until then, every mail is in at least one file.
- If one folder fails, the others are still pruned, and the command names the
  failed folder and exits with a failure.
- A weekly systemd timer is supplied, for Mondays at 12:00 UTC, that also
  catches up after the machine has been off.

**Tests**
- Playwright flow, new step: with mails from two weeks of 2024 and one dated
  2090, prune leaves only the 2090 mail in `feed.xml`, and the chain leads
  through both archives to `initial-archive.xml`.
- A command test: one folder's directory cannot be written, and prune reports
  it and still prunes the other folder.
- Unit, week of a mail: `2024-01-08T00:30+02:00` is week 1,
  `2024-01-07T21:00-05:00` is week 2, `2024-12-30T12:00Z` is week 1 of 2025,
  and `2027-01-01T12:00Z` is week 53 of 2026.
- Unit, what moves: a mail from the last second before the current week moves,
  and one from its first second stays.
- Unit, chain: first archive, several weeks at once, adding to an existing
  week, and inserting between two weeks.

### Story 4: Folders that change in Fastmail (vertical)

As the owner, I can rename, move or delete folders in Fastmail without breaking
my feeds.

- After a folder is renamed or moved, the page shows its new name and place,
  still ticked. Refresh and prune keep using its original directory.
- A new folder given the old name gets its own directory, with `-2` added. The
  first folder's files are untouched.
- A ticked folder deleted in Fastmail is listed on the page under "No longer in
  Fastmail", still ticked, and can be unticked there. Its files stay.
- Until it is unticked, each refresh names it as not found and exits with a
  failure, after refreshing the other folders.
- Prune still works for a ticked folder that has been deleted in Fastmail.

**Tests**
- Unit: the page's list with a renamed, a moved and a deleted folder; choosing
  a directory when the old name is taken; and refresh with a folder not found.
- No new browser test, because the page gains no new interaction
  (`testing__web-ui#story-adds-interaction`).
