# Fastmail newsletters as Atom feeds

## Epic

As the owner of one Fastmail account, I need the unread mail of mailboxes I tick published as Atom feeds, so that I read newsletters in my feed reader instead of my inbox.

**Done when:** the unread mail from the mailboxes I tick shows up in my feed reader, and older items are still reachable through the archive chain. *(Owner, t2.)*

**Out of scope** *(owner, t3)*:
- Mail providers other than Fastmail, and more than one Fastmail account
- Sending, replying to, or deleting mail
- Attachments in feed entries
- Logins or users for the mailbox-selection page

### Assumptions made in the user's absence

None. The owner was present throughout.

### Open decisions for the user

None.

### Verification

| Decision | Who decided |
|---|---|
| Entry points: the mailbox page served by `serve`, driven in a browser; the `refresh` and `prune` subcommands, run as processes | t10 owner; t20, t21 the session's pick |
| The result is judged by the page and the files in the output directory | t8, prompt: "Creates folder structure in output dir" |
| Fastmail is stubbed at its JMAP HTTP boundary; the service runs for real | t6, prompt: "E2E tests MUST NOT hit Fastmail — use captured/mocked JMAP responses" |
| The stub is a fake JMAP HTTP server started by the suite, serving captured Fastmail responses, reached through `-session-url`; each test can switch which captured set it serves | t7, t22 the session's pick |
| Each test gets its own output directory, state directory and fake server | t23, testing__black-box-integration#scope-data-per-test |
| E2E tests are TypeScript with `@playwright/test`; one run must pass | t11 owner |
| Unit tests are Go, run by `go test` | t4 prompt: "Build a Go service"; t5 the session's pick |
| E2E data is mail received in 2020–2021, with the real clock | t24, time-in-tests#fixed-times-far-from-boundaries |
| The current-week cut and the grouping by week are unit-tested with "now" passed in | t25, time-in-tests#how-tests-get-times; t9, time-in-tests#clock-in-coordination-only |
| A failed refresh or prune doesn't retry within the run; it exits non-zero, and cron's next run is the retry | t26 the session's pick |

**What the owner does with each output next:**
- **A feed entry:** reads the whole newsletter in the reader, so the entry carries the full HTML body. *(t12 owner)*
- **A mailbox's `feed.xml`:** subscribes to it through a sync or server the owner runs; the service only writes files. *(t13 owner)*
- **A ticked mailbox:** may untick it. That stops updates and leaves its files in place. Re-ticking resumes from the last check. *(t14 owner)*
- **An archive file:** the reader pages back to it through prev-archive. *(t2 owner)*

**Feature-level scenarios.** Each boundary has one happy and one unhappy path. *(Approved by the owner, t29 and t68.)*

```gherkin
Scenario: ticking a mailbox publishes its unread mail
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And unread mail "Weekly digest #12" received 2020-06-10T08:00:00Z in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "initial-archive.xml"
  And the mailbox page shows "Newsletters" ticked, nested under "Inbox"

Scenario: a first save that Fastmail fails is refused
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And Fastmail answering the unread-mail fetch for "Newsletters" with an error
  When the owner saves the mailbox page with "Newsletters" ticked
  Then the page shows "Could not fetch mail from Fastmail; nothing was saved."
  And the mailbox page shows "Newsletters" unticked
  And the output directory holds no folder "Inbox/Newsletters"

Scenario: refresh appends mail that arrived since the last check
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" with body "<h1>Issue 13</h1>" received 2021-03-03T08:00:00Z arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13", with content "<h1>Issue 13</h1>"

Scenario: mail a failed refresh missed is appended by the next one
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And a refresh that failed because Fastmail answered with an error
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"

Scenario: prune files last weeks' items in a weekly archive
  Given "Newsletters" saved ticked
  And "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario: a second prune in the same week changes nothing
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  When the owner runs prune
  Then every file under "Inbox/Newsletters" is byte-identical to before the run
```

### Design: Architecture

Each line gives the decision and who made it: the owner's answer (by thread), the prompt's words, the rule step cited, or the session's pick.

**Capabilities and packages**
- Three capabilities. *(t31–t33: domain-first-packaging#identify-domains; names from the owner, t69–t71.)*
  - `fastmail` reads mailboxes and mail.
  - `subscription` holds the ticked mailboxes.
  - `feed` holds the entries, the files and the archive chain.
- The `serve`, `refresh` and `prune` commands coordinate the three. No capability imports another. *(t34: domain-first-packaging#no-sibling-domain-imports.)*
- JMAP types never leave `fastmail`. *(t35: domain-first-packaging#wrap-external-at-boundary.)*
- Exports: `fastmail.Mailbox`, `fastmail.Message`, `subscription.List`, `feed.Entry`, `feed.Document`. *(t72–t76: domain-first-packaging#exports-extend-package-name.)*

**Logic apart from collaborators**
- These are pure functions *(t36–t39: compute-or-coordinate#logic-apart-from-collaborators)*:
  - nesting the mailbox list into a tree
  - choosing which fetched mail is new
  - splitting a feed's items by ISO week, given "now", and linking the chain
  - rendering Atom
- Each command receives its JMAP client, event log, file writer and clock already set up. *(t40: testing__unit#collaborators-received-set-up.)*
- Each command reads the clock once per run and passes "now" in. *(t9: time-in-tests#clock-in-coordination-only.)*
- Unit tests are Go tests run by `go test`. *(t4 prompt; t5 the session's pick.)*

**Data owners**
- Ticked mailboxes: `subscription`, changed only by the page's save. *(t41: boundary-communication#single-owner.)*
- Which mail has been published, per mailbox: `feed`. *(t42: boundary-communication#single-owner.)*
- Output files: written only by `feed`. *(t43: boundary-communication#single-owner.)*

**Fastmail**
- Nothing in Fastmail is changed; only read calls are made. *(t61, owner: "read-only is what I want".)*
- A mail counts as handled once its id is in a stored event. Refresh appends unread mail in a ticked mailbox whose id is in no stored event. *(t61, owner.)*
- No copy of mail is kept. Events hold the email id, its mailbox and its received time. A stop after the store is redone by fetching the mail again by id, deciding nothing again. *(t62, owner; design-for-replay#act-only-after-stored.)*
- Accepted losses:
  - (a) Mail deleted or moved out of a ticked mailbox after publishing can drop out of a rebuild. *(t63, owner: "it can drop out of a rebuild, and that's fine with me".)*
  - (b) Fastmail removes nothing on its own. *(t64, owner: "no auto-purge or rules acting on the mailboxes I'd tick; mail stays until I delete it myself".)*
  - (c) Mail gone from Fastmail when a run resumes or the files are rebuilt can be missing from those files. *(t65, owner: "it can simply be missing from those files".)*

**Replay and order**
- Every change is stored as an event in an append-only JSON Lines log before anything acts on it. *(t44: design-for-replay#act-only-after-stored.)*
- The log's form follows design-for-replay, "Small systems too".
- That section has no id.
- The log lives in the state directory (`-state`), separate from the output directory. *(t45, the session's pick: t13 publishes the output directory.)*
- A first save runs in this order:
  1. Store its events. *(t46: design-for-replay#act-only-after-stored.)*
  2. Write `initial-archive.xml`. *(t47: design-for-replay#act-only-after-stored.)*
  3. Write `feed.xml`. *(t48, the session's pick: a reader never finds a dangling link.)*
- Refresh stores its events, then rewrites `feed.xml`. *(t49: design-for-replay#act-only-after-stored.)*
- Prune runs in this order:
  1. Store its events.
  2. Write each new or extended archive. *(t50: design-for-replay#act-only-after-stored.)*
  3. Rewrite `feed.xml`. *(t51, the session's pick: items stay reachable after a stop.)*
- No acknowledgement step exists, because nothing in Fastmail is marked. *(t61, owner.)*
- A run that finds stored events its files don't yet reflect writes those files from the events. *(t52: design-for-replay#outside-effect-once-per-event.)*
- Every command holds an exclusive lock on the state directory; a second run waits. *(t82, the session's pick.)*
- Every output file is written to a temporary file and then renamed into place. *(t83, the session's pick.)*

**Clock and zone**
- ISO weeks are computed in UTC. *(t53: utc-computation#utc-unless-one-zone-matters.)*
- Entries carry only the received time, in UTC; the sender's offset is not kept. *(t18, owner, asked per utc-computation#keep-offset-people-read.)*
- Prune measures an item's age by its Fastmail received time. *(t15, owner.)*

**Feeds**
- Every file is under `<output>/<mailbox path>/`, mirroring the selected mailboxes. *(Prompt: "Creates folder structure in output dir mirroring selected mailboxes".)*
- The path is the mailbox names from the top down, with a "/" inside a name replaced by "-". *(t54, the session's pick.)*
- A mailbox's path is fixed at its first save and doesn't follow later renames. *(t66, owner.)*
- First save writes `initial-archive.xml` with all unread mail, and an empty `feed.xml` whose prev-archive is `initial-archive.xml`. *(Prompt.)*
- Prune *(prompt)*:
  - Items received before the start of the current ISO week move to `archive-<ISO year>w<ISO week>.xml`, one archive per week. *(t16, t17, owner.)*
  - New archives are chained oldest to newest. The oldest new archive takes `feed.xml`'s previous prev-archive, and `feed.xml` points to the newest. *(t17, owner.)*
  - An item whose week already has an archive is added to that archive. *(t67, owner.)*
  - Week numbers are two digits. *(t19, the session's pick.)*
- prev-archive hrefs are file names relative to the document. *(Prompt: "prev-archive pointing to initial-archive.xml".)*
- Archives carry `fh:archive` and a `current` link to `feed.xml`. *(t56, the session's pick.)*
- Entries *(t12, t15, t18, owner)*:
  - The title is the subject.
  - The content is the HTML body.
  - `updated` is the received time in UTC.
- An entry's id is built from the email id. *(t55, the session's pick.)*
- Mail with no HTML body is published as its text body with `type="text"`. *(t57, the session's pick.)*
- A feed's title is its mailbox's name. *(t80, the session's pick.)*
- Refresh appends only mail still unread when it runs. *(t28, owner.)*
- Unticking stops updates and keeps files; re-ticking resumes from the last check. *(t14, owner.)*

**Page**
- The page lists mailboxes nested in `<ol>` elements, each with a checkbox. *(Prompt.)*
- Siblings appear in Fastmail's `sortOrder`, then by name. *(t78, the session's pick.)*
- A failed first save is refused with "Could not fetch mail from Fastmail; nothing was saved." *(t27 owner; t30 the session's pick for the text.)*
- A failed mailbox list shows "Could not fetch mailboxes from Fastmail." *(t79, the session's pick.)*
- The heading is "Fastmail feeds". *(t81, the session's pick.)*

**Settings**
- `-output`, `-state`, `-session-url` and `-listen` are flags; the token comes from `FASTMAIL_TOKEN`. *(t77, the session's pick: token stays out of `ps`.)*

**Slices**
- There is a slice 0, because this is a new service. *(t58: thin-vertical-slice#needs-slice-zero.)*
- The feature is cut by the parts the prompt names: the page, then refresh, then prune. *(t59: thin-vertical-slice#one-slice-not-split, case 1.)*
- The page is cut by what the owner does: first seeing the list, then saving ticks. *(t60: thin-vertical-slice#one-slice-not-split, case 2.)*
- The page was about 900 changed lines uncut, against about 500.
- Marks:
  - Slice 0
  - Slice 1: vertical, the walking skeleton
  - Slices 2–4: vertical

**Parallel work**
- None; the order is 0 → 1 → 2 → 3 → 4.
  - Slices 2–4 all write the event log and `feed.xml`.
  - Slice 4's scenarios need items that refresh puts in the feed.

## Stories

### Slice 0: Prove the new service builds, serves and is tested end to end

This is a technical outcome, for whoever runs the service: the new binary and its browser test path work end to end.

Acceptance:
- `go build` produces one binary whose `serve` subcommand answers GET `/` with a page headed "Fastmail feeds".
- The Playwright suite builds the binary, starts `serve` on a free port, and finds the heading "Fastmail feeds".

Black-box: the heading check.

Notes: No business work and no fake JMAP server go in this slice; slice 1 builds the fake server.

### Slice 1, the walking skeleton: See my Fastmail mailboxes nested as Fastmail nests them

As the owner of one Fastmail account, I need to see my mailboxes nested with a checkbox each, so that I can find the ones that hold newsletters.

Out of scope: Saving ticks (Publish a mailbox's unread mail the first time I tick it).

Acceptance:

```gherkin
Scenario: mailboxes are listed nested, each with a checkbox
  Given Fastmail mailbox "Inbox"
  And Fastmail mailbox "Newsletters" inside "Inbox"
  When the owner opens the mailbox page
  Then the page's top-level ordered list holds "Inbox"
  And an ordered list nested under "Inbox" holds "Newsletters"
  And "Inbox" and "Newsletters" each have an unticked checkbox

Scenario: a mailbox list Fastmail fails is reported
  Given Fastmail answering the mailbox list with an error
  When the owner opens the mailbox page
  Then the page shows "Could not fetch mailboxes from Fastmail."
```

Black-box: the nested listing.

Depends on: Prove the new service builds, serves and is tested end to end.

Notes: The fake JMAP server and the first unit tests (for nesting) are built here. Mailboxes nest through JMAP's `parentId`.

### Slice 2: Publish a mailbox's unread mail the first time I tick it

As the owner of one Fastmail account, I need a mailbox's unread mail published when I first tick it, so that its newsletters are in my feed reader from the start.

Out of scope: Mail that arrives later (Keep my feed current with mail that arrives later).

Acceptance:

```gherkin
Scenario: ticking a mailbox publishes its unread mail
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And unread mail "Weekly digest #12" received 2020-06-10T08:00:00Z in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "initial-archive.xml"
  And the mailbox page shows "Newsletters" ticked, nested under "Inbox"

Scenario: a first save that Fastmail fails is refused
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And Fastmail answering the unread-mail fetch for "Newsletters" with an error
  When the owner saves the mailbox page with "Newsletters" ticked
  Then the page shows "Could not fetch mail from Fastmail; nothing was saved."
  And the mailbox page shows "Newsletters" unticked
  And the output directory holds no folder "Inbox/Newsletters"

Scenario: unticking keeps the files
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12"
  When the owner saves the mailbox page with "Newsletters" unticked
  Then the mailbox page shows "Newsletters" unticked
  And every file under "Inbox/Newsletters" is byte-identical to before the save

Scenario: ticking a mailbox again publishes nothing new
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12", then saved unticked
  And unread mail "Weekly digest #14" arrives in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
```

- Each entry's title is the mail's subject, its content the HTML body, and its `updated` the received time in UTC.
- Mail with no HTML body is published as its text body with `type="text"`.
- A mailbox with no unread mail at its first save gets an `initial-archive.xml` with no entries.

Black-box: the epic's page pair.

Constraints:
- Events are stored before any file is written, and `initial-archive.xml` is written before `feed.xml`.
- Every command holds the state-directory lock, and output files are written by temporary file and rename.

Depends on: See my Fastmail mailboxes nested as Fastmail nests them.

### Slice 3: Keep my feed current with mail that arrives later

As the owner of one Fastmail account, I need newly arrived unread mail appended when refresh runs, so that new newsletters reach my feed reader.

Out of scope: Moving older items out of `feed.xml` (Page back through earlier weeks' mail in weekly archives).

Acceptance:

```gherkin
Scenario: refresh appends mail that arrived since the last check
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" with body "<h1>Issue 13</h1>" received 2021-03-03T08:00:00Z arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13", with content "<h1>Issue 13</h1>"

Scenario: mail a failed refresh missed is appended by the next one
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And a refresh that failed because Fastmail answered with an error
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"

Scenario: mail already published is not appended again
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: mail read before refresh is not appended
  Given "Newsletters" saved ticked while it had no unread mail
  And read mail "Weekly digest #13" arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: an unticked mailbox is not refreshed
  Given "Newsletters" saved ticked while it had no unread mail, then saved unticked
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: a re-ticked mailbox resumes from its last check
  Given "Newsletters" saved ticked while it had no unread mail, then saved unticked
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And "Newsletters" saved ticked again
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"
```

- A refresh that fails because Fastmail answered with an error exits non-zero and leaves every file unchanged.

Black-box: the epic's refresh pair.

Constraints:
- Refresh stores its events before it rewrites `feed.xml`.

Depends on: Publish a mailbox's unread mail the first time I tick it.

### Slice 4: Page back through earlier weeks' mail in weekly archives

As the owner of one Fastmail account, I need items from before this week moved into weekly archives, so that my feed stays to the current week while older newsletters stay reachable.

Acceptance:

```gherkin
Scenario: prune files last weeks' items in a weekly archive
  Given "Newsletters" saved ticked
  And "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario: a second prune in the same week changes nothing
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  When the owner runs prune
  Then every file under "Inbox/Newsletters" is byte-identical to before the run

Scenario: items from several weeks get one archive each, chained in order
  Given "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  And "Weekly digest #14" received 2021-03-10T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w10.xml" holds one entry, "Weekly digest #14"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/archive-2021w10.xml" has prev-archive "archive-2021w09.xml"
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w10.xml"

Scenario: a late item joins its week's existing archive
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  And "Late notice" received 2021-03-04T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds "Weekly digest #13" and "Late notice"
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario Outline: an item stays or moves by the ISO week it was received in
  Given "Weekly digest #13" received <received> in the feed of "Newsletters"
  And it is <now>
  When the owner runs prune
  Then "Weekly digest #13" is in "<file>"

  Examples:
    | now                       | received                  | file                |
    | 2026-12-07T00:00:00Z      | 2026-12-07T00:00:00Z      | feed.xml            |
    | 2026-12-07T00:00:00Z      | 2026-12-06T23:59:59Z      | archive-2026w49.xml |
    | 2026-12-07T00:30:00+02:00 | 2026-12-06T23:00:00Z      | feed.xml            |
    | 2026-12-06T21:00:00-05:00 | 2026-12-06T23:00:00Z      | archive-2026w49.xml |
    | 2026-12-07T10:00:00Z      | 2026-12-06T21:00:00-05:00 | feed.xml            |
    | 2026-12-07T10:00:00Z      | 2026-12-07T00:30:00+02:00 | archive-2026w49.xml |
    | 2027-01-05T12:00:00Z      | 2026-12-31T12:00:00Z      | archive-2026w53.xml |
    | 2026-12-07T10:00:00Z      | 2021-01-02T12:00:00Z      | archive-2020w53.xml |
```

Black-box: the epic's prune pair.

Constraints:
- Prune stores its events, then writes its archives, then rewrites `feed.xml`.

Depends on: Keep my feed current with mail that arrives later.

## Dependency summary

| Story | Depends on |
|---|---|
| Slice 0: Prove the new service builds, serves and is tested end to end | — |
| Slice 1: See my Fastmail mailboxes nested as Fastmail nests them | Slice 0 |
| Slice 2: Publish a mailbox's unread mail the first time I tick it | Slice 1 |
| Slice 3: Keep my feed current with mail that arrives later | Slice 2 |
| Slice 4: Page back through earlier weeks' mail in weekly archives | Slice 3 |

All serial. Slices 2–4 share the event log and `feed.xml`, and slice 4 needs the items refresh puts in the feed.
