# Fastmail feeds: design and stories

Each design choice below says what was decided and who decided it: the
owner's answer (by thread number), the first prompt's words, the
strategy step cited as `<strategy>#<id>`, or "the session's pick" for a
builder's choice the owner may correct.

---

## Epic: Read chosen Fastmail folders in a feed reader

As a Fastmail user who reads in a feed reader, I need unread mail from
the folders I choose published as Atom feeds, so that I can read
newsletters and mailing lists in my feed reader instead of my inbox.
(Owner, t1. A permanent archive is a second reason; the archive chain
exists mainly so the feed stays small.)

What is true after this ships (owner, t3): I pick folders in a web
page, and from then on my feed reader shows the unread mail from those
folders, with older items moved into weekly archive files linked from
feed.xml.

Out of scope (owner, t2):
- Serving the feed files over HTTP. The service writes files to the
  output directory, and something else serves them to the reader.
- More than one Fastmail account per running service.
- Embedding attachments or inline images in entries. Attachments are
  listed by name and size (owner, t13).
- Mail providers other than Fastmail.

Assumptions made in the user's absence: none. The owner was present
throughout.

Open decisions for the user: none.

### Verification (epic acceptance)

- **Entry points.** There are two kinds, so there are two feature
  boundaries:
  - The folders page served by `fastmail-feeds serve`, driven in a
    browser.
  - The `fastmail-feeds refresh` and `fastmail-feeds prune` commands,
    which the owner runs from cron. Owner, t11.
- **What the tests observe.** The files in the output directory, read
  as Atom (initial-archive.xml, feed.xml, archive-YYYYwWW.xml), and the
  folders page. Session's call, t7, from the prompt's "Creates
  initial-archive.xml … and feed.xml".
- **What is stubbed.** Fastmail's JMAP API, by captured or hand-written
  JMAP responses. The service reaches the stub through its
  `--session-url` flag (t43). The tool is the implementer's choice.
  Session's call, t6, from the prompt's "do not prescribe a specific
  mocking tool; let the agent choose its approach". The E2E tests never
  reach Fastmail (prompt).
- **E2E language and harness.** TypeScript with `@playwright/test`, in
  `e2e/`. Owner, t10.
- **Unit language and harness.** Go with `go test`. Session's call, t5,
  from the prompt's "Build a Go service".
- **Time.**
  - Decisions that depend on the time get "now" passed in and are
    proven in Go unit tests. Session's call, t8, from
    time-in-tests#how-tests-get-times (case 1.1).
  - E2E tests use data dated in 2019 and the service reads the real
    clock. Session's call, t9, from
    time-in-tests#fixed-times-far-from-boundaries.
  - The E2E prune test writes the event log itself, with entries added
    in 2019, before it starts the service. Session's call, t70, from
    time-in-tests#how-tests-get-times (case 1.2).
  - No flag or setting replaces the clock.
- **Run count.** Each E2E scenario passes in one run. Nothing in them
  is nondeterministic.
- **What the owner does with each output next.**
  - A feed entry: they read it in the feed reader, and follow its link
    to open the message in Fastmail to reply or delete. Owner, t12.
  - An archive file: their reader follows `prev-archive` from feed.xml
    back through the chain. Nothing more. Owner, t14.

Feature-level scenarios, the definition of done:

```gherkin
# Boundary: the folders page (owner approved, t18)

Scenario: the owner saves a first folder
  Given a Fastmail account with mailbox "Newsletters" inside mailbox "Lists"
  And unread email "Weekly digest #12" in "Newsletters"
  And read email "Weekly digest #11" in "Newsletters"
  When the owner saves the folders page with "Newsletters" checked
  Then Lists/Newsletters/initial-archive.xml in the output directory has one entry, "Weekly digest #12"
  And Lists/Newsletters/feed.xml has no entries
  And Lists/Newsletters/feed.xml links prev-archive to "initial-archive.xml"

Scenario: a first save whose mail cannot be fetched leaves the folder unsaved
  Given a Fastmail account with mailbox "Newsletters"
  And unread email "Weekly digest #12" in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner saves the folders page with "Newsletters" checked
  Then the page says the save failed because Fastmail could not be reached
  And the output directory has no Newsletters directory
  And the folders page shows "Newsletters" unchecked

# Boundary: the refresh and prune commands (owner approved, t72)

Scenario: a refresh publishes new unread mail
  Given "Newsletters" followed, with "Weekly digest #12" in its initial archive
  And unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"

Scenario: a refresh that cannot reach Fastmail changes nothing
  Given "Newsletters" followed, with "Weekly digest #12" in its initial archive
  And unread email "Weekly digest #13" arrived in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner runs refresh
  Then refresh exits with a non-zero status
  And Newsletters/feed.xml has no entries
```

The unhappy paths were ranked by blast radius. Mail that is never
published (data lost) ranks above a degraded error page, so each
boundary's unhappy path is the one where a failed fetch must not mark
anything as done.

### Architecture (epic design)

#### Capabilities and packages

| Decision | Source |
|---|---|
| Capability `following`: the set of mailboxes the owner follows and when each was last checked | domain-first-packaging#identify-domains (t19); name chosen by the owner (t49) from candidates per domain-first-packaging#name-for-domain |
| Capability `feed`: publishing a mailbox's Atom feed and its archive chain | domain-first-packaging#identify-domains (t20); name chosen by the owner (t50) |
| Capability `mail`: reading mail from Fastmail, which turns JMAP types into the service's own types | domain-first-packaging#wrap-external-at-boundary (t21); name chosen by the owner (t51) |
| A coordinating layer (the `fastmail-feeds` commands `serve`, `refresh` and `prune`) imports all three; none of the three imports another | domain-first-packaging#no-sibling-domain-imports (t22) |
| Exports: `following.Folder`, `feed.Entry`, `feed.Archive`, `mail.Message`, `mail.Folder`, `mail.Client` (not `mail.Email` or `mail.Mailbox`, which echo "mail") | domain-first-packaging#exports-extend-package-name (t59–t64) |

#### Computation kept apart from coordination

| Decision | Source |
|---|---|
| Which entries a prune moves, and into which ISO weeks, is a pure function of the feed's entries and "now" | compute-or-coordinate#logic-apart-from-collaborators (t23) |
| Which emails a refresh publishes is a pure function of the unread emails and the ids already published | compute-or-coordinate#logic-apart-from-collaborators (t24) |
| Building each Atom document (feed.xml, initial-archive.xml, archive files) from its entries and links is a pure function | compute-or-coordinate#logic-apart-from-collaborators (t25) |
| Nesting the mailboxes into a tree is a pure function | compute-or-coordinate#logic-apart-from-collaborators (t26) |
| Coordinators receive the `mail.Client`, the event store and the clock already set up, and build none of them | testing__unit#collaborators-received-set-up (t27) |

#### Who owns shared data

| Decision | Source |
|---|---|
| `feed` is the only writer of feed files; save, refresh and prune go through it | boundary-communication#single-owner (t28) |
| `following` owns which mailboxes are followed: the page changes it and refresh only reads it | boundary-communication#single-owner (t29) |
| Runs take a lock file in the state directory, and a run waits for one already running, so a save from the page and a cron refresh never write feed.xml at once | the session's pick (t45), following from t28 |

#### Replay: what is recorded, and what a second run does

| Decision | Source |
|---|---|
| Events are kept in one JSON Lines file in the state directory: each line is synced before anything acts on it, a cut-off last line is ignored, and the file is only appended to | tenets/design-for-replay.md, "Small systems too" (t30) |
| An event is stored before any feed file is written | design-for-replay#act-only-after-stored (t31) |
| First save: store the events, then write initial-archive.xml, then feed.xml | design-for-replay#act-only-after-stored (t32) |
| Refresh: store the events, then write feed.xml | design-for-replay#act-only-after-stored (t33) |
| Prune: store the events, then write each new archive file, then feed.xml | design-for-replay#act-only-after-stored (t34) |
| A run after a stop writes the files for stored events that have none yet, fetching each email again by id, and decides nothing again. The file-writing step records the id of the last event it finished. | design-for-replay#outside-effect-once-per-event (t35) |
| Acknowledgement: the service changes nothing in Fastmail. An email is handled once a stored event names its id. | owner, t52 |
| No copy: the event log keeps email ids and decisions, never subjects or bodies. After a stop, a run fetches each email again by id. | owner, t53, cited against design-for-replay#act-only-after-stored and design-for-replay#outside-effect-once-per-event |
| Losses: (a) an email deleted or moved out of its folder while a crash leaves its file unwritten is left out of that file; (c) a rebuilt file leaves out mail already gone from Fastmail | accepted by the owner, t54 |
| Losses: (b) Fastmail removing mail on its own | does not apply: the owner has no auto-purge or delete rules on folders they would follow (t54) |
| Event names: `FolderFollowed{mailboxId, directory}`, `FolderUnfollowed{mailboxId}`, `MessagePublished{mailboxId, emailId, addedAt, document}` where document is `initial-archive` or `feed`, and `WeekArchived{mailboxId, week, emailIds, prevArchive}` | the session's pick (t78): one contract for parallel stories |

`tenets/design-for-replay.md`, "Small systems too", has no id.

#### Clock and zone

| Decision | Source |
|---|---|
| ISO weeks and the start of "this week" are worked out in UTC. The prompt names no result read against one person's clock. | utc-computation#utc-unless-one-zone-matters (t36) |
| An entry's `published` is the email's Date header, and its `updated` is when the service added it to the feed | owner, t55 |
| `published` keeps the sender's offset as written in the Date header (for example `2019-03-04T09:00:00+01:00`); every other time is written in UTC | owner, t56, per utc-computation#keep-offset-people-read |

#### Feed rules from the owner

| Decision | Source |
|---|---|
| Each selected mailbox has its own feed.xml and initial-archive.xml in its mirrored directory | the prompt's "on first save for a folder, fetches all unread emails" (t4) |
| An entry: title is the subject, author is the sender, and content is the HTML body, or the text body if there is no HTML | owner, t12 |
| An entry links to the message in Fastmail: `https://app.fastmail.com/mail/<MailboxPath>/<emailId>?u=<accountId>`, where MailboxPath joins the parent and child names with a dot (`Lists.Newsletters`) | owner, t57 and t71 |
| Attachments are listed in the content by file name and size, never embedded | owner, t13 |
| Prune moves every entry added to feed.xml before the current ISO week began, into one `archive-<ISO year>w<ISO week>.xml` per week the entries were added in, chained oldest to newest. An archive never changes once written. | owner, t15 |
| Refresh publishes new arrivals that are still unread at refresh time | owner, t16 |
| Refresh publishes each unread email in the mailbox whose id no stored event for that mailbox names | t40, following from t16 |
| Unchecking a folder stops its refreshes and leaves its files alone. Checking it again resumes refresh from its last check, with no second initial archive. | owner, t17 |
| A followed mailbox renamed or moved in Fastmail keeps the directory it was first given | owner, t58 |

#### Builder's choices (the session's pick; the owner may correct them)

| Decision | Source |
|---|---|
| A failed refresh or prune exits non-zero and retries nothing within the run; the next cron run is the retry | the session's pick (t41): the next cron run retries |
| An archive file (initial-archive.xml included) links `prev-archive` (except initial-archive.xml) and `current` to `feed.xml`, never `next-archive` | t42, following from t15 |
| Archive files carry the RFC 5005 `<fh:archive/>` marker | the session's pick (t76): readers recognise archives |
| The API token comes from the `FASTMAIL_API_TOKEN` environment variable; `--session-url` defaults to `https://api.fastmail.com/jmap/session` | the session's pick (t43): the stub needs a URL |
| The state directory (`--state`) is separate from the output directory (`--output`) | the session's pick (t44): the output may be published |
| A mailbox's directory is its name with `/` replaced by `-`, nested under its parent's directory | the session's pick (t46): one level per mailbox |
| Mailboxes are listed by JMAP `sortOrder`, then by name | the session's pick (t47): matches Fastmail's order |
| An entry's Atom id is `urn:jmap:email:<emailId>` | the session's pick (t48): stable across mailbox moves |
| A feed's Atom id is `urn:jmap:mailbox:<mailboxId>`, and its title is the mailbox name | the session's pick (t77): stable across renames |
| The ISO week in an archive name has two digits (`archive-2025w01.xml`) | the session's pick (t65): names sort by week |
| Entry content is always Atom `type="html"`, and a text-only body is escaped inside `<pre>` | the session's pick (t66): one place to list attachments |
| An attachment is listed as its file name followed by its size in KB (1024 bytes, rounded up), or in MB with one decimal from 1 MB up | t67, following from t13 |
| Entries in a document are ordered newest first by `updated` | the session's pick (t68): readers re-sort anyway |
| The binary is `fastmail-feeds`, with subcommands `serve`, `refresh` and `prune`, and flags `--output`, `--state`, `--listen` and `--session-url` | the session's pick (t74): one binary for cron and page |
| `serve` answers a health check at `GET /healthz` | the session's pick (t75): slice 0's visible proof |

#### First-slice decisions

| Decision | Source |
|---|---|
| There is a slice 0: this is a new project, so its build, runtime and both test harnesses have never run | thin-vertical-slice#needs-slice-zero (t37) |
| Saving folders, refresh and prune are separate parts, each a vertical slice, with saving first | thin-vertical-slice#one-slice-not-split, case 1 (t38) |
| Saving is cut by what the owner does: first seeing the folders, then saving them | thin-vertical-slice#one-slice-not-split, case 2 (t39) |
| Saving is cut again by what the owner does: unfollowing and following again is its own story, after refresh | thin-vertical-slice#one-slice-not-split, case 2 (t69) |

Size reasons:
- Saving uncut would be about 900 changed lines (JMAP client, page,
  tree, event store, Atom writer, tests), against about 500.
- After seeing the folders was cut off, saving was still about 700
  changed lines, against about 500.

Slice marks:
- Slice 0: "Run the feed service and both test suites".
- Vertical: every other story.
- Horizontal: none.

---

## Stories

### 0. Run the feed service and both test suites

Slice 0. It wires the new Go project, its `serve` command, the
Playwright suite and the Go unit suite, so that story 1, "See my
Fastmail folders as they nest, each with a checkbox", has a path to
build on. It does no business work.

Acceptance:
- `fastmail-feeds serve --listen 127.0.0.1:<port>` answers
  `GET /healthz` with status 200 and body "ok".
- The Playwright suite in `e2e/` starts the built binary and reads
  status 200 from `/healthz`.
- `go test ./...` exits 0 in a fresh clone.

Black-box: the health check.

### 1. See my Fastmail folders as they nest, each with a checkbox

Slice 1, the walking skeleton.

As a Fastmail user who reads in a feed reader, I need to see my
Fastmail folders as they nest, so that I can pick the ones to read in
my feed reader.

Out of scope: saving a checkbox. That is story 2, "Publish a folder's
unread mail when I first follow it".

Acceptance:

```gherkin
Scenario: folders are shown nested in Fastmail's order
  Given a Fastmail account with mailbox "Inbox" at sort order 1
  And mailbox "Lists" at sort order 10
  And mailbox "Newsletters" inside "Lists"
  When the owner opens the folders page
  Then the page's top-level ordered list holds "Inbox" then "Lists"
  And "Newsletters" is in an ordered list inside the "Lists" item
  And "Inbox", "Lists" and "Newsletters" each have an unchecked checkbox

Scenario: Fastmail refuses the API token
  Given Fastmail refuses the API token
  When the owner opens the folders page
  Then the page says "Fastmail refused the API token"
```

- Mailboxes with the same sort order are listed by name.

Black-box: the nested folders scenario.

Depends on: Run the feed service and both test suites.

### 2. Publish a folder's unread mail when I first follow it

Slice 2, vertical.

As a Fastmail user who reads in a feed reader, I need a folder's unread
mail published as a feed when I first check it, so that I can start
reading that folder in my feed reader.

Out of scope: mail that arrives after the first save (story 3);
unchecking a folder (story 4); moving entries to weekly archives
(story 5).

Acceptance:

```gherkin
Scenario: the owner saves a first folder
  Given a Fastmail account with mailbox "Newsletters" inside mailbox "Lists"
  And unread email "Weekly digest #12" in "Newsletters"
  And read email "Weekly digest #11" in "Newsletters"
  When the owner saves the folders page with "Newsletters" checked
  Then Lists/Newsletters/initial-archive.xml in the output directory has one entry, "Weekly digest #12"
  And Lists/Newsletters/feed.xml has no entries
  And Lists/Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And the folders page shows "Newsletters" checked

Scenario: a first save whose mail cannot be fetched leaves the folder unsaved
  Given a Fastmail account with mailbox "Newsletters"
  And unread email "Weekly digest #12" in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner saves the folders page with "Newsletters" checked
  Then the page says the save failed because Fastmail could not be reached
  And the output directory has no Newsletters directory
  And the folders page shows "Newsletters" unchecked

Scenario: saving again leaves a followed folder's files unchanged
  Given "Newsletters" followed, with "Weekly digest #12" in its initial archive
  And unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner saves the folders page with "Newsletters" checked
  Then Newsletters/initial-archive.xml has one entry, "Weekly digest #12"
  And Newsletters/feed.xml has no entries

Scenario: an entry carries what the reader shows
  Given Fastmail account abcd1234
  And mailbox "Newsletters" inside mailbox "Lists"
  And unread email M1a2b3c4d5e6f7a8b9c0d1e2f in "Newsletters" with subject "Weekly digest #12", from "Ada Lovelace <ada@example.org>", Date "Mon, 04 Mar 2019 09:00:00 +0100", HTML body "<p>Hello</p>" and attachment "report.pdf" of 12288 bytes
  And it is 2026-12-02T10:00:00Z
  When the owner saves the folders page with "Newsletters" checked
  Then the entry in Lists/Newsletters/initial-archive.xml has title "Weekly digest #12"
  And its author has name "Ada Lovelace" and email "ada@example.org"
  And its published is 2019-03-04T09:00:00+01:00
  And its updated is 2026-12-02T10:00:00Z
  And its id is urn:jmap:email:M1a2b3c4d5e6f7a8b9c0d1e2f
  And its alternate link is "https://app.fastmail.com/mail/Lists.Newsletters/M1a2b3c4d5e6f7a8b9c0d1e2f?u=abcd1234"
  And its html content holds "<p>Hello</p>"
  And its html content lists "report.pdf (12 KB)"
  And it has no enclosure and no embedded attachment data

Scenario: a save interrupted after it was recorded is finished on the next start
  Given "Newsletters" recorded as followed, with "Weekly digest #12" recorded as published to its initial archive
  And the service stopped before writing any of its files
  When the owner starts the service
  Then Newsletters/initial-archive.xml has one entry, "Weekly digest #12"
  And Newsletters/feed.xml links prev-archive to "initial-archive.xml"
```

- An email with no HTML body has its text body, escaped, inside
  `<pre>` as the entry's html content.
- A mailbox named "A/B" is written to a directory named "A-B".
- initial-archive.xml links `current` to "feed.xml" and carries
  `<fh:archive/>`.

Black-box: none. The epic's page pair covers this story's rule at the
boundary.

Constraints:
- The `FolderFollowed` and `MessagePublished` events are stored in the
  event log before initial-archive.xml or feed.xml is written.
- The event log holds email ids and decisions, never an email's
  subject, sender or body.

Notes:
- The Fastmail link format and the dot-joined mailbox path come from
  the owner (t57, t71). The account id comes from the JMAP session.

Depends on: See my Fastmail folders as they nest, each with a checkbox.

### 3. Get new unread mail from followed folders on each refresh

Slice 3, vertical.

As a Fastmail user who reads in a feed reader, I need each refresh to
add mail that arrived since the last one, so that my feed reader keeps
showing what is new in the folders I follow.

Out of scope: folders the owner has unchecked (story 4); moving older
entries out of feed.xml (story 5).

Acceptance:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And "Newsletters" followed, with "Weekly digest #12" in its initial archive

Scenario: a refresh publishes new unread mail
  Given unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"

Scenario: mail already read when refresh runs is not published
  Given read email "Weekly digest #13" arrived in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has no entries

Scenario: a second refresh does not repeat an entry
  Given "Weekly digest #13" in Newsletters/feed.xml and still unread in Fastmail
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"

Scenario: a refresh that cannot reach Fastmail changes nothing
  Given unread email "Weekly digest #13" arrived in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner runs refresh
  Then refresh exits with a non-zero status
  And Newsletters/feed.xml has no entries

Scenario: mail missed by a failed refresh is published by the next one
  Given a refresh failed while unread email "Weekly digest #13" was in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"

Scenario: a renamed folder keeps its directory
  Given "Newsletters" renamed in Fastmail to "Digests"
  And unread email "Weekly digest #13" arrived in "Digests"
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"
  And the output directory has no Digests directory
```

- feed.xml lists its entries newest first by `updated`.
- feed.xml keeps linking prev-archive to the file it linked before the
  refresh.

Black-box: none beyond the epic's command pair, which is this story's
first scenario and its fourth.

Constraints:
- A refresh stores its `MessagePublished` events before writing
  feed.xml.
- A refresh and a save from the page that run at once take turns on
  the lock file in the state directory, so neither overwrites the
  other's feed.xml.

Depends on: Publish a folder's unread mail when I first follow it.

### 4. Pause a folder's feed and pick it up again later

Slice 4, vertical.

As a Fastmail user who reads in a feed reader, I need to uncheck a
folder and check it again later, so that I can stop reading a folder in
my feed reader for a while without losing its feed.

Out of scope: deleting a folder's files when it is unchecked.

Acceptance:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And "Newsletters" followed, with "Weekly digest #12" in its initial archive

Scenario: unchecking a folder leaves its files
  When the owner saves the folders page with "Newsletters" unchecked
  Then Newsletters/initial-archive.xml has one entry, "Weekly digest #12"
  And Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And the folders page shows "Newsletters" unchecked

Scenario: an unchecked folder is not refreshed
  Given the owner saved the folders page with "Newsletters" unchecked
  And unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has no entries

Scenario: checking a folder again makes no second initial archive
  Given the owner saved the folders page with "Newsletters" unchecked
  And unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner saves the folders page with "Newsletters" checked
  Then Newsletters/initial-archive.xml has one entry, "Weekly digest #12"
  And Newsletters/feed.xml has no entries

Scenario: a folder checked again resumes from its last check
  Given the owner saved the folders page with "Newsletters" unchecked
  And unread email "Weekly digest #13" arrived in "Newsletters"
  And the owner saved the folders page with "Newsletters" checked
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"
```

Black-box: none.

Constraints:
- `FolderUnfollowed` and `FolderFollowed` are stored before the page
  answers the save.

Depends on: Get new unread mail from followed folders on each refresh.

### 5. Keep feed.xml to this week, with earlier weeks in archives

Slice 5, vertical.

As a Fastmail user who reads in a feed reader, I need entries from
earlier weeks moved into weekly archive files, so that my feed reader
fetches a small feed.xml.

Out of scope: changing or merging an archive once it is written;
deleting archives.

Acceptance:

```gherkin
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And "Newsletters" followed

Scenario: last week's entry moves to its week's archive
  Given Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And "Weekly digest #13" added to Newsletters/feed.xml at 2019-03-06T10:00:00Z
  When the owner runs prune
  Then Newsletters/archive-2019w10.xml has one entry, "Weekly digest #13"
  And Newsletters/archive-2019w10.xml links prev-archive to "initial-archive.xml"
  And Newsletters/feed.xml has no entries
  And Newsletters/feed.xml links prev-archive to "archive-2019w10.xml"

Scenario: entries from two past weeks make two chained archives
  Given Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And "Weekly digest #13" added to Newsletters/feed.xml at 2019-03-06T10:00:00Z
  And "Weekly digest #14" added to Newsletters/feed.xml at 2019-03-13T10:00:00Z
  When the owner runs prune
  Then Newsletters/archive-2019w11.xml has one entry, "Weekly digest #14"
  And Newsletters/archive-2019w11.xml links prev-archive to "archive-2019w10.xml"
  And Newsletters/feed.xml links prev-archive to "archive-2019w11.xml"

Scenario: a later prune extends the chain and leaves earlier archives alone
  Given Newsletters/archive-2019w10.xml written by an earlier prune
  And Newsletters/feed.xml links prev-archive to "archive-2019w10.xml"
  And "Weekly digest #14" added to Newsletters/feed.xml at 2019-03-13T10:00:00Z
  When the owner runs prune
  Then Newsletters/archive-2019w11.xml links prev-archive to "archive-2019w10.xml"
  And Newsletters/archive-2019w10.xml is byte-identical to before the prune

Scenario: a prune with nothing from past weeks writes no archive
  Given it is 2026-12-02T10:00:00Z
  And Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And "Weekly digest #13" added to Newsletters/feed.xml at 2026-12-01T08:00:00Z
  When the owner runs prune
  Then Newsletters has no archive-*.xml file
  And Newsletters/feed.xml has one entry, "Weekly digest #13"
  And Newsletters/feed.xml links prev-archive to "initial-archive.xml"

Scenario Outline: an entry stays in feed.xml only if it was added this ISO week
  Given it is <now>
  And "Weekly digest #13" added to Newsletters/feed.xml at <added>
  When the owner runs prune
  Then "Weekly digest #13" is in Newsletters/<file>

  Examples:
    | now                  | added                     | file                |
    | 2026-11-30T00:00:00Z | 2026-11-29T23:59:59Z      | archive-2026w48.xml |
    | 2026-11-30T00:00:00Z | 2026-11-30T00:00:00Z      | feed.xml            |
    | 2026-12-02T10:00:00Z | 2026-11-30T00:30:00+02:00 | archive-2026w48.xml |
    | 2026-12-02T10:00:00Z | 2026-11-29T21:00:00-05:00 | feed.xml            |
    | 2026-12-02T10:00:00Z | 2024-12-30T12:00:00Z      | archive-2025w01.xml |
    | 2027-01-05T10:00:00Z | 2027-01-01T12:00:00Z      | archive-2026w53.xml |
```

- Each archive file links `current` to "feed.xml", carries
  `<fh:archive/>`, and has no `next-archive` link.

Black-box: "last week's entry moves to its week's archive".

Constraints:
- A prune stores its `WeekArchived` events before writing any archive
  file, and writes every new archive file before feed.xml.

Notes:
- In the black-box scenario, the test writes the event log with the
  2019 `MessagePublished` events before it starts the service (t70).
  The service reads the real clock.

Depends on: Get new unread mail from followed folders on each refresh.

---

## Dependency summary

```
0 Run the feed service and both test suites
└─ 1 See my Fastmail folders as they nest, each with a checkbox
   └─ 2 Publish a folder's unread mail when I first follow it
      └─ 3 Get new unread mail from followed folders on each refresh
         ├─ 4 Pause a folder's feed and pick it up again later
         └─ 5 Keep feed.xml to this week, with earlier weeks in archives
```

- Stories 0 to 3 are serial. Each builds on the previous one's path.
- Stories 4 and 5 can run in parallel once story 3 lands. Story 4
  changes `following` and the save path. Story 5 changes `feed`'s
  archive writing and adds `prune`. They share the event names fixed in
  the epic's design (t78) and the lock file (t45), and neither changes
  the other's events.
