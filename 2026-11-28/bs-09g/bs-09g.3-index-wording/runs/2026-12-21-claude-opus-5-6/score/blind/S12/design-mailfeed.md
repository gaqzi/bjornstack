# mailfeed: design and stories

## What it is for

mailfeed turns chosen Fastmail folders into Atom feeds, so the owner can
read newsletters and other mail in their own feed reader. The owner is
the only user. They tick folders on a page, and mailfeed writes one feed
per folder into an output directory. A web server the owner already runs
serves that directory.

**Out of scope**

- Serving the output directory, and protecting access to it.
- A schedule inside the service. Cron runs the commands.
- Changing anything in Fastmail. mailfeed never marks mail read, moves it
  or deletes it.
- Saving attachments. They are listed by name.
- Deleting a single stored email (see [Open points](#open-points)).

**Words used below**

- **Folder**: a Fastmail mailbox.
- **Ticked folder**: a folder whose checkbox was on at the last save.
- **Added time**: when mailfeed added an email to a feed.
- **Arrival time**: when Fastmail received it (JMAP `receivedAt`).
- **Ended week**: an ISO week before the one containing the current time.

## Design choices

Each choice says what was decided and who decided it. "Owner" means an
answer or confirmation the owner gave. A strategy citation means the
strategy settled it. Later choices build on earlier ones.

### Names and code structure

**1. The service and its command are called `mailfeed`.**
Decided by: owner.

**2. There are three domain packages.** Decided by: owner (names);
`domain-first-packaging#name-for-domain` (split by domain).

| Package | Owns |
|---|---|
| `internal/subscription` | Which folders are ticked, each one's output path, and which email IDs have been handled in it |
| `internal/mailbox` | The folder tree and emails as read from Fastmail. All JMAP stays inside it |
| `internal/feed` | Entries, `feed.xml`, archives, the links between them, ISO weeks and embedded images |

**3. The domain packages never import each other.** The module's root
package, `mailfeed`, holds the page, the commands and the code that
coordinates the three. It converts a `mailbox.Email` to a `feed.Entry`.
`cmd/mailfeed/main.go` only calls the root package with the real clock.
Decided by: `domain-first-packaging#no-sibling-domain-imports`,
`domain-first-packaging#wrap-external-at-boundary`.

**4. Decisions are pure functions; coordinators only call and pass on.**
Pure: building the tree, choosing output paths, finding new IDs, checking
an email, building feed XML, grouping by week, planning a prune, and
rendering the page. Decided by:
`tenets/compute-or-coordinate.md` (logic-apart-from-collaborators).

### Reading from Fastmail

**5. "New" means in the folder now and not yet handled.** mailfeed lists
every email ID in the folder with `Email/query` and removes the IDs
`subscription` already holds. This covers mail already read elsewhere,
mail moved into the folder, and mail that arrived while the folder was
unticked. It does not rely on a JMAP change state, which can expire
during a long gap. Mail deleted or moved away before a refresh is missed.
Decided by: owner (every arrival counts, moved mail counts, each email
once per folder, re-ticking picks up the gap).

**6. The first save skips mail that is already read.** Before fetching
anything, mailfeed marks every email already read in the folder as
handled. Everything left goes into `initial-archive.xml`. After that,
first save and refresh find new mail the same way. Decided by: owner
(first save takes unread mail only).

**7. Each email is checked when it enters.** Decided by:
`scrub-on-entry#validate-at-boundary`, `scrub-on-entry#discard-unused-fields`.

- An email is bad when its arrival time is missing or unparseable, a body
  part has no content or is marked truncated, or an embedded image it
  uses cannot be downloaded because Fastmail says it does not exist.
- A missing subject becomes `(no subject)` and a missing sender becomes
  `(unknown sender)`. An empty body is allowed. Characters XML forbids
  are removed.
- An ID that Fastmail reports as not found was deleted meanwhile. It is
  skipped and is not an error.

**8. One bad email does not hold up the rest.** Good emails are added.
Bad ones are reported by subject, ID and every problem found, and are not
marked as handled, so the next refresh tries them again. A report shows
at most 20 and states the total. A bad email from the first save goes
into `feed.xml` once it can be read, because `initial-archive.xml` is
written once. Decided by: owner (add the good, report, retry);
`scrub-on-entry#validate-at-boundary` (limit of 20).

**9. A failure of Fastmail itself stops the run.** Examples are a refused
connection or a rejected token. Folders already finished stay finished.
The next run continues with the rest. Decided by:
`scrub-on-entry#validate-at-boundary` (an operational failure is not a
bad record; stop at once).

### Storing and recovering

**10. mailfeed records events first and derives the files from them.**
Each event is synced to disk before any output file changes. The record
includes the full body of each added email and its embedded images, so
feeds can be rebuilt after mail is deleted in Fastmail. Decided by: owner
(keep a copy); `tenets/design-for-replay.md` (act-only-after-stored).

**11. Each package owns its own record in the state directory.** Decided
by: `boundary-communication#single-owner`,
`boundary-communication#remove-back-doors`.

| Path in state directory | Owner | Events |
|---|---|---|
| `subscription.jsonl` | `subscription` | `folder_ticked` (with output path), `folder_unticked`, `emails_handled` |
| `feed/<folder ID>.jsonl` | `feed` | `feed_started` (with first entries), `entries_added`, `week_archived` (week, entry IDs, previous archive) |
| `feed/<folder ID>.written` | `feed` | Not an event: the last event whose files are fully written |
| `feed/images/<sha256>` | `feed` | Not an event: image bytes, synced before the event that names them |

One line holds everything stored in one write. An unfinished last line is
ignored on reading and removed before the next append. The JSON Lines
code exists in both packages; two cases are too few to share
(`earned-abstraction#keep-duplication-under-three`).

**12. A run that stops halfway is finished by the next one.** Decided by:
`tenets/design-for-replay.md` (outside-effect-once-per-event).

- `feed` stores the entries first; `subscription` marks them as handled
  second. After a stop between the two, the next run fetches them again
  and `feed` skips the ones it already holds.
- Save, refresh and prune each start by writing any files that lag behind
  the record.
- Every output file is written to a temporary file in the same directory,
  synced, then renamed.
- Files are written in this order: images, archive, `feed.xml`. A link
  therefore never points at a missing file. For a moment an entry may be
  in both an archive and `feed.xml`; its ID is the same in both.
- A ticked folder whose first fetch failed stays ticked. The next save or
  refresh completes it.

**13. Only one run changes things at a time.** Save, refresh, prune and
rebuild take an exclusive lock on the state directory, whether started
from the page or by a command. A run waits up to 60 seconds for the lock,
then fails and says another run is in progress. The server reads state
from disk for each request, so it sees what cron did. Decided by: owner
(both a button and a command, which means two processes);
`boundary-communication#find-shared-data`.

### Output files

**14. Output paths mirror the folder tree and are fixed at the first
tick.** Renaming or moving a folder in Fastmail changes nothing in the
output. Each ticked folder's directory holds only its own mail. An
unticked parent gets a directory only when a ticked child needs it.
Decided by: owner.

Path rules, so that a folder name can never escape or clash:

- `/`, `\` and control characters become `_`. So does a leading dot.
- A name that would clash with another folder's path, or with `images`,
  `feed.xml`, `initial-archive.xml` or `archive-*.xml`, gets
  `-<folder ID>` appended. Clashes are compared ignoring case.

**15. The files form an Atom feed with RFC 5005 archives.** Decided by:
owner (file names, `prev-archive` links, relative links, full bodies).

- Every file for a folder has the same feed ID: a `urn:uuid:` version 5
  UUID made from the folder ID. An entry's ID is made the same way from
  the folder ID and email ID. IDs never change.
- The feed title is the folder's name when first ticked.
- An entry has the subject as title, the sender as author, the arrival
  time as `published` and `updated`, and the full body as
  `content type="html"`. Plain-text mail is escaped with its line breaks
  kept. Attachment names are listed after the body.
- Entries are ordered by arrival time, newest first.
- Links are bare relative file names. Archives carry `fh:archive` and a
  `current` link to `feed.xml`.
- `initial-archive.xml` has no `prev-archive`. It is written even when
  the folder has no unread mail.
- The feed's `updated` value comes from the time in the latest event
  behind that file, so a rebuild gives identical files.

**16. Embedded images are saved beside the feed.** They go in
`<folder>/images/<sha256>.<ext>`, and `cid:` references in the body
become relative links to them. PNG, JPEG, GIF and WebP are saved. Any
other type is listed by name as an attachment; SVG is among these because
it can carry scripts. Images linked from the web are left alone. Decided
by: owner (save embedded images, list attachments by name).

### Weeks and pruning

**17. An email belongs to the week it was added, not the week it
arrived.** Entries still show the arrival time. The record keeps both.
Decided by: owner; `utc-computation#convert-to-utc-on-entry` (say which
time is used).

**18. Prune moves whole ended weeks, and each archive is written once.**
Decided by: owner. For each ticked folder, oldest ended week first:

1. The week's entries go into `archive-<ISO year>w<ISO week>.xml`, with
   a two-digit week.
2. The archive's `prev-archive` is what `feed.xml` pointed to.
3. `feed.xml` drops the entries and points to the new archive.

If prune has not run for several weeks, it writes one archive per week. A
week with no entries gets no archive. Until prune runs, `feed.xml` also
holds entries from ended weeks. `feed` refuses to add an entry when the
current week is not later than the last archived week, because that means
the machine's clock went backwards.

**19. ISO weeks are worked out in UTC for now.** The owner has **not**
decided the time zone and left it to the rules or a later decision.
Decided by: `utc-computation#utc-unless-one-zone-matters`, because no
one's local clock has been named as the one that matters. One function in
`feed` turns a time into a week, so a later decision changes one place.
See [Open points](#open-points).

**20. The clock is read once per run, converted to UTC, and passed on.**
Decided by: `time-in-tests#clock-in-coordination-only`,
`utc-computation#convert-to-utc-on-entry`.

### Page and commands

**21. The page is plain HTML rendered by the server.** Folders are nested
`<ol>` lists with a checkbox each, ordered by Fastmail's sort order, then
name. The page has Save, Refresh and Prune buttons. Each waits for its
run and answers with the page and its result. Sending a form twice is
harmless, because every run can be repeated. Decided by: owner (`<ol>`
with checkboxes, buttons for refresh and prune).

**22. Refresh and prune use the saved ticks and are also commands.**
`mailfeed refresh` and `mailfeed prune` run the same code as the buttons.
A clean run prints nothing and exits 0. Bad emails and missing folders go
to standard error with exit 0. A failed run prints the reason to standard
error and exits 1. `mailfeed serve` runs the page. Decided by: owner (a
button and a command); `failure-identity#message-for-the-fixer`
(messages name what failed and the values involved).

**23. Unticking keeps the files and stops updates.** Refresh and prune
skip the folder. After re-ticking, the next refresh adds the mail from
the gap. Decided by: owner.

**24. A ticked folder deleted in Fastmail is reported and skipped.** Its
files stay. The page lists it as no longer in Fastmail, where it can be
unticked. A save changes only folders that were shown on the submitted
page. Decided by: owner (files stay when a folder stops updating).

**25. The page listens on `127.0.0.1:8080` by default.** The address is
configurable. Because there is no login, form posts sent from another
site's page are refused. Decided by: owner (local only, no login).

**26. Settings are environment variables.** All problems are reported
together at start, and the token is never printed. Decided by:
`scrub-on-entry#validate-at-boundary`.

| Variable | Meaning |
|---|---|
| `FASTMAIL_TOKEN` | Required. A read-only Fastmail API token |
| `MAILFEED_OUTPUT_DIR` | Required. Where the feeds go |
| `MAILFEED_STATE_DIR` | Required. Must not be inside the output directory, which is served |
| `MAILFEED_LISTEN` | Default `127.0.0.1:8080` |
| `MAILFEED_JMAP_SESSION_URL` | Default `https://api.fastmail.com/jmap/session` |

### Testing

**27. Playwright tests run the real program with only Fastmail
replaced.** The replacement answers over the network, so mailfeed's own
JMAP code runs. The builder chooses how. No test contacts Fastmail.
Responses follow RFC 8620 and RFC 8621, and any captured from a real
account have personal content replaced before they are committed. Decided
by: owner; `testing__black-box-integration#real-inside-stub-outside`.

**28. There is one browser test per interaction: save, refresh and
prune.** Each has named steps, including one failure. The prune test
covers the full flow from first save to archive. The commands get one
success and one failure test each. Tests use Playwright's official
TypeScript runner; Node is needed only for tests. Decided by: owner
(Playwright, full flow); `testing__web-ui#browser-test-per-interaction`,
`testing__web-ui#page-shown-failure-step`,
`testing__black-box-integration#one-happy-one-unhappy`.

**29. Everything else is a unit test.** Pure functions are tested with
real values. Coordinators are tested with every collaborator replaced:
one success, and one test per call that can fail. The page's states are
rows of one table. Decided by: owner (unit tests for core logic);
`testing#push-tests-down`, `testing__unit#n-plus-one-tests`,
`testing__web-ui#rest-as-unit-rows`.

**30. Tests that cross weeks use a clock they control.** The end-to-end
tests build a small test-only program that calls the root package with
that clock. The shipped program has no setting that changes the time.
Decided by: `time-in-tests#how-tests-get-times`,
`time-in-tests#controlled-clock-as-collaborator`.

**31. Week tests use times from both sides of UTC, and the Go tests run
under two machine zones.** The zones are `Pacific/Auckland` and
`America/Los_Angeles`. Decided by: `utc-computation#test-east-and-west`,
`utc-computation#run-tests-in-other-zones`.

**32. Each test gets its own output directory, state directory, port and
stand-in Fastmail account.** Decided by:
`isolated-test-execution#unique-identity-per-test`.

**33. No tests run against the real Fastmail.** The choice of test layers
is recorded in `.bjornstack/conventions.md`. Decided by: owner;
`testing#layer-by-what-you-verify`.

### How the work is cut

**34. A slice 0 comes first, because this is a new service.** Decided by:
owner; `thin-vertical-slice#needs-slice-zero`.

**35. The rest is cut by parts the owner can use apart.** All are vertical
slices. No cut was made only because of size. Images come straight after
slice 1 because archives are written once: mail added before that story
never gets its embedded images. Decided by:
`thin-vertical-slice#one-slice-not-split`,
`thin-vertical-slice#slice-one-useful-sooner`.

**36. No feature flags.** Each story adds something new that the owner
chooses to use. Decided by: `flag-your-changes#decide-what-needs-flag`.

## Stories

| # | Story | Slice |
|---|---|---|
| 0 | The service starts and reaches Fastmail | Slice 0 |
| 1 | Tick folders and read their unread mail as feeds | Vertical, slice 1 |
| 2 | See embedded images | Vertical |
| 3 | Refresh | Vertical |
| 4 | Prune | Vertical |
| 5 | Rebuild the feeds | Vertical |

For every story, write its black-box test first
(`testing#start-from-walking-skeleton`).

### Story 0: The service starts and reaches Fastmail

As the owner, I can start mailfeed and see that it reaches my account.

**Acceptance criteria**

- `mailfeed serve` starts with the settings in choice 26, and its page
  says it is connected to Fastmail.
- With several settings missing or wrong, it exits 1 and names all of
  them. A state directory inside the output directory is one such error.
- If Fastmail refuses the token or cannot be reached, the page says which
  and the service keeps running.
- One command runs the Go tests in both machine zones and the Playwright
  tests. The README names it.
- `.bjornstack/conventions.md` records the test layers.

**Tests**

- Browser: opens the page and sees the connected message. This test uses
  the shipped program, not the one with a controlled clock.
- Unit: settings, one row per rule.

**Not included:** folders, storage and feeds.

### Story 1: Tick folders and read their unread mail as feeds

As the owner, I can tick folders, save, and subscribe to a feed holding
each folder's unread mail.

**Acceptance criteria**

*Page*

- All folders appear in nested `<ol>` lists, each with a labelled
  checkbox, in the order of choice 21.
- After Save, reloading the page or restarting the service shows the same
  ticks.
- If the folder list cannot be fetched, the page shows the reason and no
  Save button.
- A form post from another site's page is refused and changes nothing.

*First save of a folder*

- Given `Newsletters` with child `Go`, and only `Go` ticked, the output
  has `Newsletters/Go/initial-archive.xml` and `Newsletters/Go/feed.xml`,
  and no feed files directly in `Newsletters`.
- `initial-archive.xml` has every unread email in that folder, with full
  bodies, as in choice 15. Read mail is absent.
- `feed.xml` has no entries and its `prev-archive` is
  `initial-archive.xml`.
- A folder with no unread mail gets both files, with no entries.
- Folders larger than one page of JMAP results are read completely. If
  the folder changes while its pages are read, the listing starts again,
  at most three times before the run fails.
- Request sizes stay within the limits in the JMAP session.
- Attachments are listed by name. Until story 2, embedded images are
  listed that way too.
- Saving again does not fetch or rewrite a folder that is already set up.
- Unticking and saving leaves the folder's files unchanged.

*Problems*

- With one bad email among three, the other two are in the archive. The
  page shows the bad one's subject, ID and problems.
- If Fastmail fails partway, the page says which folder failed and why.
  Its tick stays, and saving again completes it without duplicates.
- After a stop at any point between storing and writing, the next save
  produces the files an uninterrupted run would have.

**Tests**

- Browser, "save folders": ticks a nested folder, saves and checks both
  files; ticks remain after a restart; a Fastmail failure is shown.
- Unit: tree building, output paths (every rule in choice 14), finding
  new IDs, checking an email, feed XML, page states, both records
  including an unfinished last line, and the save coordinator.

### Story 2: See embedded images

As the owner, I see images embedded in an email when I read its entry.

**Acceptance criteria**

- An embedded PNG, JPEG, GIF or WebP is saved in the folder's `images`
  directory, and the entry's body links to it with a relative path.
- The same image in several emails of a folder is saved once.
- Any other embedded type is listed by name with the attachments.
- Images linked from the web are unchanged.
- A `cid:` reference with no matching part is left as it is, and the
  email is still added.
- An image Fastmail says does not exist makes the email bad, as in choice
  7. A failed connection stops the run, as in choice 9.
- Image files are in place before any feed file links to them.
- Emails added before this story are unchanged.

**Tests**

- Browser: a new named step in "save folders" checks that the image file
  exists where the entry's link points.
- Unit: rewriting bodies, one row per case above.

**Owner check:** open an entry with an embedded image in your own feed
reader. Some readers may not resolve relative image links (see
[Open points](#open-points)).

### Story 3: Refresh

As the owner, I can bring my feeds up to date from the page or from cron.

**Acceptance criteria**

- The Refresh button and `mailfeed refresh` add every new email (choice
  5) in each ticked folder to its `feed.xml`, including mail already read
  elsewhere.
- Existing entries and `prev-archive` stay as they were. Archives are not
  touched.
- With nothing new, no output file changes.
- An email moved into a ticked folder is added. Moved out and back, it is
  not added twice.
- Mail that was already read at the first save is never added.
- Unticked folders are skipped. After re-ticking, the next refresh adds
  the mail that arrived in between, read or not.
- A bad email is reported, and is added by a later refresh once it can be
  read.
- After a folder is renamed or moved in Fastmail, its feed keeps updating
  at the original path.
- A ticked folder deleted in Fastmail is reported and its files stay. The
  other folders are still refreshed.
- A ticked folder whose first fetch never finished is completed.
- The page shows how many emails were added per folder.
- The command's output and exit codes follow choice 22.
- A refresh started during another run waits, then follows choice 13.

**Tests**

- Browser, "refresh": new mail appears in `feed.xml` after the button is
  pressed; a Fastmail failure is shown.
- Command: new mail is added and it exits 0; with a rejected token it
  exits 1 and says so.
- Unit: adding entries and skipping ones already held, page states, and
  the refresh coordinator.

### Story 4: Prune

As the owner, I can move ended weeks out of `feed.xml`, so it stays short
and older mail remains reachable through the archives.

**Acceptance criteria**

- The Prune button and `mailfeed prune` do what choice 18 says for each
  ticked folder.
- Given entries added in 2026w52 and `prev-archive` of
  `initial-archive.xml`, a prune in 2026w53 writes `archive-2026w52.xml`
  pointing to `initial-archive.xml`. `feed.xml` then has no 2026w52
  entries and points to `archive-2026w52.xml`.
- Given entries from 2026w51 and 2026w52, one prune in 2026w53 writes two
  archives. The chain is `feed.xml`, 2026w52, 2026w51, then the archive
  `feed.xml` pointed to before.
- Entries added in the current week stay in `feed.xml`.
- An email that arrived in 2026w40 but was added in 2026w52 goes into
  `archive-2026w52.xml` and shows its arrival time.
- A second prune in the same week changes no file.
- An archive's contents never change after it is written.
- Unticked folders are skipped.
- After a stop at any point, the next run completes the same chain with
  no entry lost.
- A refresh that would add an email when the current week is not later
  than the folder's last archived week fails and says the machine's clock
  looks wrong.
- The page shows which archives were written. Command output and exit
  codes follow choice 22. Prune does not contact Fastmail, although the
  page it answers with still lists the folders.

**Tests**

- Browser, "prune", with a controlled clock: tick, save, refresh, move to
  the next week, prune, then follow the links from `feed.xml` to
  `initial-archive.xml` and find every email once. A failure to write the
  output directory is shown.
- Command: writes an archive and exits 0; with an output directory it
  cannot write to, it exits 1 and names the path.
- Unit: prune planning (no ended week, one, several, an empty week
  between), the prune coordinator, and weeks from times:

| Time | Week |
|---|---|
| `2027-01-01T12:00:00Z` | 2026w53 |
| `2027-01-04T00:30:00+02:00` (still Sunday in UTC) | 2026w53 |
| `2027-01-03T21:00:00-05:00` (already Monday in UTC) | 2027w01 |

### Story 5: Rebuild the feeds

As the owner, I can recreate the output directory from mailfeed's own
record, even after deleting mail in Fastmail.

**Acceptance criteria**

- `mailfeed rebuild` writes every image, archive and `feed.xml` again,
  for ticked and unticked folders that have a feed.
- After the output directory's contents are deleted, a rebuild gives
  files identical to the ones deleted.
- It does not contact Fastmail, add events or remove files it did not
  write.
- If the record is damaged anywhere but an unfinished last line, it exits
  1, names the file and line, and leaves that folder's files unchanged.

**Tests**

- Command: deletes the output, rebuilds and compares the files; a damaged
  record exits 1 and names the line.
- Unit: the rebuild coordinator.

## Open points

None of these stops the work.

1. **Which time zone decides where a week starts and ends.** Not decided
   by the owner; UTC until then (choice 19). It is cheapest to change
   before the first prune. After that, existing archives keep their names
   and contents, and the change must make sure no entry falls in a week
   that is already archived.
2. **Relative image links in the owner's feed reader.** Checked in story
   2. If they do not work, the likely fix is a setting for the output's
   public address, used for image links.
3. **Deleting a stored email.** mailfeed keeps its copy of every added
   email indefinitely. If the owner later wants removal, it is a new
   story and must be recorded as a removal event
   (`tenets/design-for-replay.md`, events-unedited-tombstone-removal).
