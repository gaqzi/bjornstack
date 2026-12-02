# mailfeed: read Fastmail folders in a feed reader

Design and stories from the story-definition session. Every decision
names who made it: the owner's answer to a numbered thread (tN), or the
rule step a call (tN, call) cited. The owner can rework any call by its
number.

---

## Epic

### Description

As a Fastmail user who'd rather read newsletters and mailing lists in a
feed reader than in a mail client, I need unread mail from the Fastmail
folders I choose published as Atom feeds, so that I can read it in my
feed reader. (owner, t1)

What is true after it ships (owner, t2): my feed reader shows unread
mail from the Fastmail folders I selected, and new mail shows up there
each time I run refresh.

Out of scope (owner, t3):
- Keeping the inbox uncluttered (the owner's second reason; its own
  feature).
- Composing, replying to or sending mail.
- Mail providers other than Fastmail, and more than one Fastmail
  account.

Open decisions for the user: none left open by the session, apart from
t70 below, which no story rests on.

- t70 (asked at handoff): in what order are sibling mailboxes listed on
  the mailbox page? No scenario checks sibling order until this is
  answered.

### Verification (acceptance)

Entry points (owner, t4):
- The mailbox page, served by `mailfeed serve`, driven in a browser.
- The `mailfeed refresh` and `mailfeed prune` subcommands of the same
  binary (owner, t4, t68). They are one kind of entry point, so they
  share one boundary.

Observed state:
- The Atom files under `--out`, one folder per selected mailbox (owner,
  t5).
- The mailbox page's checkboxes after a reload.
- Each subcommand's exit status.

Stood in for: Fastmail's JMAP API, with captured JMAP responses. The
implementer chooses the mechanism (t13, call, from the prompt: "do not
prescribe a specific mocking tool; let the agent choose its
approach"). The binary reaches the stand-in through
`--jmap-session-url` (owner, t51). The E2E tests never reach Fastmail.

E2E language and harness: TypeScript with `@playwright/test` (owner,
t6). The suite starts `mailfeed` with its own `--out` and `--state`
per test, so tests can run in parallel
(testing__black-box-integration#scope-data-per-test). One run of the
suite must pass. Nothing in it depends on the run date.

Unit tests: Go with `go test` (t14, call, from the prompt: "Build a Go
service", "Unit tests for the core logic").

Time (owner, t12, per time-in-tests#how-tests-get-times):
- Prune's decision is a pure function given "now", unit-tested with
  times passed in as data.
- The E2E tests use emails dated years back
  (time-in-tests#fixed-times-far-from-boundaries).
- No clock override ships in the program.

What the owner does with each output next:
- A mailbox row on the page: ticks it to publish, or unticks it to stop
  refresh fetching it. Its folder and files stay (owner, t7).
- An entry: reads it in the feed reader, or follows its link to open
  the message in Fastmail's web app (owner, t8).
- A mailbox's `feed.xml`: the owner serves or syncs the output
  directory themselves and subscribes in the reader. The service only
  writes files (owner, t9).
- An archive: the reader follows `prev-archive` back through the chain.
  The owner never opens archives by hand (owner, t10).

Feature-level scenarios (owner approved, t15, with prune added by the
owner):

```gherkin
# Boundary 1: the mailbox page
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And unread email "This Week in Rust 580" in "Rust Weekly"

Scenario: saving a ticked mailbox publishes its unread mail
  Given read email "This Week in Rust 579" in "Rust Weekly"
  When the owner saves the mailbox page with "Rust Weekly" ticked
  Then Newsletters/Rust Weekly/initial-archive.xml holds one entry, "This Week in Rust 580"
  And Newsletters/Rust Weekly/feed.xml holds no entries
  And Newsletters/Rust Weekly/feed.xml has prev-archive "initial-archive.xml"
  And the reloaded mailbox page shows "Rust Weekly" ticked

Scenario: saving again leaves an already published mailbox's files alone
  Given "Rust Weekly" was saved ticked
  And unread email "This Week in Rust 581" arrived in "Rust Weekly" after that save
  And the owner ran refresh
  And mailbox "Go Weekly" under "Newsletters"
  When the owner saves the mailbox page with "Rust Weekly" and "Go Weekly" ticked
  Then Newsletters/Rust Weekly/initial-archive.xml holds one entry, "This Week in Rust 580"
  And Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 581"

# Boundary 2: the refresh and prune subcommands
Scenario: refresh adds mail that arrived since the last check
  Given "Rust Weekly" was saved ticked
  And unread email "This Week in Rust 581" arrived in "Rust Weekly" after that save
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 581"

Scenario: mail is not lost when a refresh fails
  Given "Rust Weekly" was saved ticked
  And unread email "This Week in Rust 581" arrived in "Rust Weekly" after that save
  And the owner's previous refresh failed because Fastmail was unreachable
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 581"

Scenario: prune moves last weeks' entries into a weekly archive
  Given "Rust Weekly" was saved ticked
  And Rust Weekly's feed.xml holds entry "This Week in Rust 400" received 2021-03-10T09:00:00Z
  When the owner runs prune
  Then Newsletters/Rust Weekly/archive-2021w10.xml holds one entry, "This Week in Rust 400"
  And archive-2021w10.xml has prev-archive "initial-archive.xml"
  And Newsletters/Rust Weekly/feed.xml holds no entries
  And Newsletters/Rust Weekly/feed.xml has prev-archive "archive-2021w10.xml"
```

Why these are the unhappy scenarios: each is the top-ranked failure at
its boundary. On the page, a second save could overwrite a published
mailbox (data lost). On the subcommands, a failed refresh could move
"last check" forward so mail never arrives (data lost).

Black-box: all five scenarios above.

### Architecture (design)

**Capabilities and packages**
- `mail` reads mailboxes and emails from Fastmail. Capability: t16
  (call, domain-first-packaging#identify-domains). Name: owner, t43.
  Exports `mail.Message` and `mail.Mailbox`
  (domain-first-packaging#exports-extend-package-name).
- No JMAP type leaves `mail` (t17, call,
  domain-first-packaging#wrap-external-at-boundary).
- `selection` holds which mailboxes the owner has selected. Capability:
  t18 (call, domain-first-packaging#identify-domains). Name: owner,
  t42.
- `feed` owns each mailbox's `feed.xml`, `initial-archive.xml`, weekly
  archives, the prev-archive chain and the record of published emails.
  Capability: t19 (call, domain-first-packaging#identify-domains).
  Name: owner, t44. Exports `feed.Entry`, `feed.Document` and
  `feed.Chain` (domain-first-packaging#exports-extend-package-name).
- The page and the subcommands are a coordinating layer that imports
  `mail`, `selection` and `feed`. None of those three imports another
  (t20, call, domain-first-packaging#no-sibling-domain-imports).
- The binary is `mailfeed`, with subcommands `serve`, `refresh` and
  `prune` (owner, t68).

**Logic apart from outside calls**
- Turning Fastmail's flat mailbox list into the nested list is a pure
  function (t21, call, compute-or-coordinate#logic-apart-from-collaborators).
- Choosing which of a mailbox's emails to publish is a pure function of
  its emails and the published ids (t22, call, same rule).
- Building an Atom document with its prev-archive link is a pure
  function (t23, call, same rule).
- Prune's split of entries into ISO-week archives is a pure function
  given "now", and the clock is read once per run (t24, call,
  time-in-tests#clock-in-coordination-only).
- The subcommands and the page handler receive their Fastmail client,
  event store and file writer already set up (t25, call,
  testing__unit#collaborators-received-set-up).

**Shared data and its owner**
- `selection` owns which mailboxes are selected. The page changes it;
  refresh and prune only read it (t26, call,
  boundary-communication#single-owner).
- `feed` owns the feed files and the record of published emails. Save,
  refresh and prune change them only through it (t27, call,
  boundary-communication#single-owner).

**Events, files and what happens after a stop**
- Every change is stored as an event in one append-only JSON Lines file
  at `--state` (t28, call, tenets/design-for-replay.md, Small systems
  too).
  - Design-for-replay has no id for its "Small systems too" section.
- The event file lives outside `--out` (owner, t51).
- The order of a run is: store the event, then write files (t29, call,
  design-for-replay#act-only-after-stored). The steps after the store:
  - Save writes the mailbox's `initial-archive.xml` (t30, call, prompt).
  - Then save writes the mailbox's `feed.xml` (t31, call, prompt).
  - Refresh rewrites `feed.xml` (t32, call, prompt).
  - Prune writes each `archive-<ISO year>w<ISO week>.xml` (t33, call,
    prompt).
  - Then prune rewrites `feed.xml` (t34, call, prompt).
- There is no acknowledgement step. The service changes nothing in
  Fastmail. An email is handled once its id is in a stored "email
  published" event (owner, t45).
- Feed files are written only by a projector applying stored events,
  and it records the last event it finished, so the files can be
  rebuilt (t35, call, design-for-replay#state-only-from-projectors).
- No copy of an email is kept. The "email published" event holds the
  mailbox id, the email id and the received time. The projector fetches
  the subject, body and sender from Fastmail by id whenever it writes a
  file (owner, t46).
  - A stop after the store is redone by the next run: it finds the
    stored event and fetches the email again by id, deciding nothing
    again.
- A refresh that cannot reach Fastmail stores no event (t36, call,
  from the approved scenario "mail is not lost when a refresh fails").
- Losses the owner accepted in their own words (owner, t47):
  - (a) "If I delete an email or move it out of a selected mailbox
    before a rewrite touches its entry, losing that entry from the feed
    is fine."
  - (b) "None of my selected mailboxes use auto-purge or move-out
    rules. If I add one later, losing those entries is on me."
  - (c) "A rebuild reflects what Fastmail has now, and it's fine if old
    archives lose entries for emails that no longer exist."
- A rewrite leaves out an entry whose email Fastmail no longer has, and
  carries on (t48, call, from t47 (a)).
- Each run takes an exclusive lock on the event file while it stores
  and projects (t65, call, from t28).
- Each feed file is written to a temporary file and renamed into place
  (t66, call, from t9).

**What gets published**
- Refresh and the first save publish the same set: every email in a
  selected mailbox that is unread and whose id is not yet published. No
  "last check" time is stored (owner, t50).
- Ticking a mailbox again after unticking it writes no new initial
  archive. Refresh resumes for it (t52, call, from the prompt: "on
  first save for a folder").
- Prune leaves an unticked mailbox's files alone (t67, call, from t7).
- Folder paths (owner, t53):
  - The Fastmail names as they are, nested by parent.
  - A `/` inside a name becomes `_`.
  - The names `.` and `..` are refused.
- A refused mailbox is shown in its place with its checkbox disabled
  and the note "can't be mirrored to a folder named '<name>'" (owner,
  t55).
- A mailbox's folder path is fixed at its first save and stored in that
  save's event. A rename or move in Fastmail changes only what the page
  shows (owner, t57).
- Prune puts every entry in the archive of its received week. If that
  week's file exists, prune rewrites it with the entry added. If not,
  prune creates the file and links it into the chain the usual way,
  even out of week order (owner, t11 (a), t54).
- Weeks are written with two digits, as in `archive-2021w03.xml`
  (owner, t56).

**Atom content**
- An entry's content is the email's HTML body, or its text body when it
  has no HTML (owner, t8).
- Each entry links to the message in Fastmail's web app (owner, t8).
  The URL pattern is a fact for the implementer to look up in Fastmail's
  documentation (owner, t63).
- Each document's title is the mailbox's Fastmail name at first save.
  Its id is a URN built from the Fastmail account id and mailbox id
  (t58, call, prompt: "Atom feed").
- Each entry's id is a URN built from the email id, its title is the
  subject and its author is the sender's name and address (t59, call,
  prompt: "Atom feed").
- An entry's `<updated>` is the email's received time in UTC (t60, call,
  from t49).
- The sent time and its offset are dropped (owner, t49,
  utc-computation#keep-offset-people-read).
- A document's `<updated>` is the time of the run that wrote it (t61,
  call, prompt: "Atom feed").
- Archive documents carry RFC 5005's `<fh:archive/>` (t62, call, from
  t10).
- Entries are written newest first by received time (owner, t64).

**Clock and zone**
- Weeks and dates are computed in UTC (t37, call,
  utc-computation#utc-unless-one-zone-matters). The prompt names no
  result read against one person's or one place's clock.

**Settings** (owner, t51)
- `--out`, `--state` and `--listen` (default `127.0.0.1:8080`, used by
  `serve`).
- `--jmap-session-url`, defaulting to
  `https://api.fastmail.com/jmap/session`.
- The token comes from the `FASTMAIL_API_TOKEN` environment variable.

**Slices**
- Slice 0: yes (t38, call, thin-vertical-slice#needs-slice-zero). This
  is a new project, a deploy path nothing has run before. It shows the
  binary serving a page that Playwright loads, with no business work
  (t39, call, thin-vertical-slice#slice-zero-wires-only).
- The feature is cut into vertical slices by part: save, refresh and
  prune, with save first (t40, call,
  thin-vertical-slice#one-slice-not-split, case 1).
- The save part is cut again by what the owner does: see the nested
  list, then save ticks (t41, call,
  thin-vertical-slice#one-slice-not-split, case 2).
  - Size reason: about 900 changed lines uncut, against about 500.
- Slice marks:
  - Story 0, slice 0.
  - Story 1, vertical, slice 1, the walking skeleton.
  - Story 2, vertical.
  - Story 3, vertical.
  - Story 4, vertical.
- Shared resources the stories collide on are settled above: the event
  file format, the projector, the folder paths and the Atom fields. The
  stories run in order, one at a time.

---

## Stories

### Story 0: Show the new mailfeed binary serving a page the Playwright suite loads

Slice 0. For the people who build and run mailfeed: it proves the new Go
binary and the TypeScript Playwright suite run end to end. It does no
business work.

Out of scope: any call to Fastmail, any mailbox, any file under `--out`.

Acceptance:
- `go build` produces the `mailfeed` binary.
- `mailfeed serve --listen 127.0.0.1:<port>` answers `GET /` with 200
  and an HTML page.
- `npx playwright test` starts `mailfeed serve`, loads that page and
  passes.

Black-box: the page load.

---

### Story 1: See my Fastmail mailboxes as they nest, ready to tick

Slice 1, the walking skeleton.

As a Fastmail user who reads newsletters in a feed reader, I need my
Fastmail mailboxes shown as they nest, so that I can find the ones I
want to publish.

Out of scope:
- Saving ticks (Story 2).
- The order of siblings (t70, open).

Acceptance:

```gherkin
Scenario: the mailbox page shows Fastmail's mailboxes as they nest
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And mailbox "Inbox"
  When the owner opens the mailbox page
  Then the page's top-level ol holds the items "Inbox" and "Newsletters"
  And "Rust Weekly" is an item of an ol inside the "Newsletters" item
  And "Rust Weekly" has an unticked checkbox

Scenario Outline: a mailbox that cannot be mirrored is shown but cannot be ticked
  Given a Fastmail account with mailbox "<name>"
  When the owner opens the mailbox page
  Then "<name>" is listed with a disabled checkbox
  And "<name>" carries the note "can't be mirrored to a folder named '<name>'"

  Examples:
    | name |
    | .    |
    | ..   |
```

- When Fastmail refuses the API token, the page shows "Fastmail refused
  the API token" and no list.
- When Fastmail cannot be reached, the page shows "Couldn't reach
  Fastmail" and no list.

Black-box: the nesting scenario.

Depends on: Story 0.

Notes:
- This slice builds the `go test` harness, with the nested-list function
  (t21) as its first unit, and the captured-JMAP stand-in for the
  Playwright suite.

---

### Story 2: Publish a mailbox's unread mail when I first save it ticked

Slice 2, vertical.

As a Fastmail user who reads newsletters in a feed reader, I need saving
a ticked mailbox to publish its unread mail, so that I can read it in my
feed reader.

Out of scope:
- Mail that arrives after the save (Story 3).
- Moving entries into weekly archives (Story 4).

Acceptance: the epic's scenarios "saving a ticked mailbox publishes its
unread mail" and "saving again leaves an already published mailbox's
files alone", and these:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And unread email "This Week in Rust 580" in "Rust Weekly"

Scenario: unticking a saved mailbox keeps its files
  Given "Rust Weekly" was saved ticked
  When the owner saves the mailbox page with "Rust Weekly" unticked
  Then the reloaded mailbox page shows "Rust Weekly" unticked
  And Newsletters/Rust Weekly/initial-archive.xml holds one entry, "This Week in Rust 580"

Scenario: ticking a mailbox again writes no new initial archive
  Given "Rust Weekly" was saved ticked
  And "Rust Weekly" was then saved unticked
  And unread email "This Week in Rust 581" arrived in "Rust Weekly"
  When the owner saves the mailbox page with "Rust Weekly" ticked
  Then Newsletters/Rust Weekly/initial-archive.xml holds one entry, "This Week in Rust 580"
  And Newsletters/Rust Weekly/feed.xml holds no entries

Scenario Outline: a selected mailbox's folder mirrors its place in Fastmail
  Given a Fastmail account with mailbox "<name>" under <parent>
  When the owner saves the mailbox page with "<name>" ticked
  Then the folder "<folder>" under the output directory holds initial-archive.xml

  Examples:
    | name        | parent        | folder                   |
    | Go Weekly   | "Newsletters" | Newsletters/Go Weekly   |
    | AI/ML       | no mailbox    | AI_ML                    |
    | Lists       | no mailbox    | Lists                    |

Scenario Outline: an entry carries the email's body
  Given unread email "This Week in Rust 580" in "Rust Weekly" with HTML body <html> and text body <text>
  When the owner saves the mailbox page with "Rust Weekly" ticked
  Then the entry "This Week in Rust 580" in initial-archive.xml has content of type <type> holding "<content>"

  Examples:
    | html           | text    | type | content        |
    | "<p>Hello</p>" | "Hello" | html | <p>Hello</p>   |
    | none           | "Hello" | text | Hello          |
```

- Each entry's title is the email's subject, and its author is the
  sender's name and address.
- Each entry's `<updated>` is the email's received time in UTC.
- Each entry's id is a URN built from the Fastmail email id, and is the
  same in every file that holds the entry.
- Each entry has a link that opens this message in Fastmail's web app.
- Entries are listed newest first by received time.
- Each document's title is the mailbox's Fastmail name.
- Each document's id is a URN built from the Fastmail account id and
  mailbox id.
- When Fastmail cannot be reached during a save, the page shows
  "Couldn't reach Fastmail; nothing was saved". No file is written, and
  the reloaded page shows the mailbox unticked.

Black-box: none beyond the epic's.

Constraints:
- Each save stores its events, synced to disk, before any file is
  written.
- Files under `--out` are written only by the projector applying stored
  events, and it records on disk the last event it finished.
- The "email published" event holds the mailbox id, the email id and
  the received time, and no subject or body.
- The "mailbox selected" event holds the folder path fixed at that
  first save.
- Each run holds an exclusive lock on the event file while it stores
  and projects.
- Each feed file is written to a temporary file and renamed into place.

Depends on: Story 1.

Notes:
- Fastmail's URL pattern for opening one message in its web app is a
  fact to look up in Fastmail's documentation (t63).

---

### Story 3: Bring new unread mail into my feed each time I run refresh

Slice 3, vertical.

As a Fastmail user who reads newsletters in a feed reader, I need new
unread mail in my selected folders added to their feeds when I run
refresh, so that I can read it in my feed reader.

Out of scope: moving entries out of feed.xml (Story 4).

Acceptance: the epic's scenarios "refresh adds mail that arrived since
the last check" and "mail is not lost when a refresh fails", and these:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And "Rust Weekly" was saved ticked

Scenario: a refresh that cannot reach Fastmail changes nothing
  Given unread email "This Week in Rust 581" arrived in "Rust Weekly"
  And Fastmail is unreachable
  When the owner runs refresh
  Then refresh exits with a non-zero status
  And Newsletters/Rust Weekly/feed.xml holds no entries

Scenario: mail already read in Fastmail is not published
  Given read email "This Week in Rust 581" arrived in "Rust Weekly"
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds no entries

Scenario: a second refresh does not repeat an entry
  Given unread email "This Week in Rust 581" arrived in "Rust Weekly"
  And the owner ran refresh
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 581"

Scenario: older unread mail moved into the mailbox is published
  Given unread email "This Week in Rust 300" received 2020-01-01T09:00:00Z moved into "Rust Weekly"
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 300"

Scenario: an unticked mailbox is not refreshed
  Given "Rust Weekly" was saved unticked
  And unread email "This Week in Rust 581" arrived in "Rust Weekly"
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds no entries

Scenario: an entry whose email was deleted is left out
  Given unread email "This Week in Rust 581" arrived in "Rust Weekly"
  And the owner ran refresh
  And "This Week in Rust 581" was deleted in Fastmail
  And unread email "This Week in Rust 582" arrived in "Rust Weekly"
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 582"

Scenario: a renamed mailbox keeps its folder
  Given "Rust Weekly" was renamed "Rust News" in Fastmail
  And unread email "This Week in Rust 581" arrived in "Rust News"
  When the owner runs refresh
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 581"
```

Black-box: none beyond the epic's.

Constraints:
- A refresh stores the events of a run only after every fetch it needs
  has succeeded. It retries nothing within the run; the next run is the
  retry.

Depends on: Story 2.

---

### Story 4: Keep feed.xml to the current week by moving older entries into weekly archives

Slice 4, vertical.

As a Fastmail user who reads newsletters in a feed reader, I need
entries from past weeks moved into weekly archives linked from my feed,
so that my reader can page back through older mail.

Out of scope: `initial-archive.xml`, which prune never changes.

Acceptance: the epic's scenario "prune moves last weeks' entries into a
weekly archive", and these:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And "Rust Weekly" was saved ticked

Scenario: entries from two past weeks make two chained archives
  Given Rust Weekly's feed.xml has prev-archive "initial-archive.xml"
  And Rust Weekly's feed.xml holds entry "This Week in Rust 399" received 2021-03-03T09:00:00Z
  And Rust Weekly's feed.xml holds entry "This Week in Rust 400" received 2021-03-10T09:00:00Z
  When the owner runs prune
  Then archive-2021w09.xml has prev-archive "initial-archive.xml"
  And archive-2021w10.xml has prev-archive "archive-2021w09.xml"
  And Newsletters/Rust Weekly/feed.xml has prev-archive "archive-2021w10.xml"

Scenario: an entry for a week that already has an archive joins that archive
  Given Rust Weekly's archive-2021w10.xml holds entry "This Week in Rust 400"
  And archive-2021w10.xml has prev-archive "initial-archive.xml"
  And Rust Weekly's feed.xml has prev-archive "archive-2021w10.xml"
  And Rust Weekly's feed.xml holds entry "This Week in Rust 401" received 2021-03-11T09:00:00Z
  When the owner runs prune
  Then archive-2021w10.xml holds the entries "This Week in Rust 401" and "This Week in Rust 400", in that order
  And archive-2021w10.xml has prev-archive "initial-archive.xml"
  And Newsletters/Rust Weekly/feed.xml has prev-archive "archive-2021w10.xml"

Scenario: an entry for an older week with no archive gets one at the head of the chain
  Given Rust Weekly's feed.xml has prev-archive "archive-2021w10.xml"
  And Rust Weekly's feed.xml holds entry "This Week in Rust 390" received 2021-02-10T09:00:00Z
  When the owner runs prune
  Then archive-2021w06.xml holds one entry, "This Week in Rust 390"
  And archive-2021w06.xml has prev-archive "archive-2021w10.xml"
  And Newsletters/Rust Weekly/feed.xml has prev-archive "archive-2021w06.xml"

Scenario: prune with nothing from past weeks writes nothing
  Given Rust Weekly's feed.xml holds no entries
  When the owner runs prune
  Then no archive file exists in Newsletters/Rust Weekly
  And Newsletters/Rust Weekly/feed.xml has prev-archive "initial-archive.xml"

Scenario: an unticked mailbox is not pruned
  Given Rust Weekly's feed.xml holds entry "This Week in Rust 400" received 2021-03-10T09:00:00Z
  And "Rust Weekly" was saved unticked
  When the owner runs prune
  Then Newsletters/Rust Weekly/feed.xml holds one entry, "This Week in Rust 400"

Scenario Outline: an entry leaves feed.xml once its ISO week, in UTC, is over
  Given it is 2021-03-15T00:30:00Z
  And Rust Weekly's feed.xml holds entry "This Week in Rust 400" received <received>
  When the owner runs prune
  Then "This Week in Rust 400" is in Newsletters/Rust Weekly/<file>

  Examples:
    | received                  | file                |
    | 2021-03-14T23:59:59Z      | archive-2021w10.xml |
    | 2021-03-15T00:00:00Z      | feed.xml            |
    | 2021-03-15T01:30:00+02:00 | archive-2021w10.xml |
    | 2021-03-14T21:00:00-05:00 | feed.xml            |
    | 2021-01-03T12:00:00Z      | archive-2020w53.xml |
    | 2021-01-06T12:00:00Z      | archive-2021w01.xml |
```

- Each archive document carries RFC 5005's `<fh:archive/>`.
- An entry whose email Fastmail no longer has is left out of the files
  prune writes, and prune carries on.

Black-box: none beyond the epic's.

Constraints:
- Prune reads the clock once per run and passes that instant to the week
  split.
- Prune stores its events before it writes any archive or rewrites
  feed.xml. A prune stopped after the store is finished by the next
  run's projector.

Depends on: Story 3.

Notes:
- The outline's rows pin "now", so they are proven in unit tests of the
  week split with "now" passed in. They run under machine zones east and
  west of UTC (utc-computation#run-tests-in-other-zones).

---

## Dependencies

Story 0 → Story 1 → Story 2 → Story 3 → Story 4, all in sequence:

- Stories 2, 3 and 4 all change the projector and feed.xml's write
  path.
- Prune's black-box scenario needs entries that refresh puts in
  feed.xml.

Nothing runs in parallel.
