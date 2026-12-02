# mailfeed: read chosen Fastmail folders in a feed reader

## Epic

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Exit test (owner, t2): Unread mail from the folders I pick shows up in my
feed reader, and new mail keeps arriving there after each refresh.

The weekly archive serves the same reason, keeping feed.xml small, and is
not a second feature (owner, t1).

### Out of scope (owner, t3)

- Serving the output directory over HTTP. The service writes files, and something else publishes them.
- More than one Fastmail account per service instance.
- Sending, replying to or otherwise composing mail.
- Attachments in feed entries. An entry carries the message text and none of its attachments.
- Restricting who can open the checkbox page. It's assumed to run on a trusted host or network.

### Assumptions made in the user's absence

None. The owner was present for every question.

### Open decisions for the user

None.

---

## Verification

Each line gives what was decided and who decided it.

### Entry points, observation and stubs

- There are two feature boundaries, the web page and the CLI (`mailfeed refresh`, `mailfeed prune`). Each gets one happy and one unhappy E2E scenario. Source: owner, t10 ("Both. Buttons for manual use, and CLI subcommands for cron"); testing__black-box-integration#one-happy-one-unhappy (t18).
- Mailbox selection happens only on the web page. Source: the prompt ("displays them nested with checkboxes"); owner, t10.
- Every E2E test stubs Fastmail's JMAP API at the network boundary, and the implementer picks how. Source: the prompt ("E2E tests MUST NOT hit Fastmail — use captured/mocked JMAP responses (do not prescribe a specific mocking tool; let the agent choose its approach)") (t4).
- The E2E tests judge the result by the files written to the output directory. Source: the prompt ("Creates initial-archive.xml (Atom feed with all unread) and feed.xml (empty, with prev-archive pointing to initial-archive.xml)") (t5).
- The unhappy path at both boundaries is a refresh that would miss mail. Source: owner, t17, picked over "prune breaks the chain" (t21).

### E2E language and harness

- The E2E tests are TypeScript with `@playwright/test`. Source: owner, t9, choosing it over Go with `playwright-go`.
- The CLI's E2E tests live in the same `@playwright/test` suite and run the binary as a child process. Source: the session's pick: one E2E suite, one harness (t19).
- The suite builds and starts `mailfeed`, pointing its JMAP session URL setting at the stub. Source: t4, t46.

### Unit layer

- Unit tests are written in Go and run with `go test`. Source: the prompt ("Build a Go service", "Unit tests for the core logic") (t6).
- Every decision on data is a pure function and is unit-tested with literal inputs (see Architecture, t28).

### Time in tests

- The prune's one-week decision and the archive week are unit-tested by passing "now" and the entries' times in as data. Source: time-in-tests#how-tests-get-times (t7).
- Each refresh and each prune reads the clock once and passes that instant to every decision it makes. Source: time-in-tests#clock-in-coordination-only (t8).
- E2E tests that touch the one-week rule use emails received in 2020, years before any run date, with the real clock. Source: time-in-tests#how-tests-get-times (t20).
- Scenarios that start "it is …" are proven in Go unit tests where "now" is passed in, never in the black-box layer.
- No flag, variable or setting replaces the clock in the shipped program.

### What the actor does with each output next

- **A feed entry:** the reader reads the message in the feed reader. The entry's link opens that message in Fastmail's web app. Title = subject, author = sender, plus the received time, the body (HTML, falling back to text) and the Fastmail link. Source: owner, t11.
- **A ticked folder:** the reader may untick it. Refresh stops reading it and its files stay. Re-ticking carries on from its last check. Source: owner, t12.
- **The one-week rule** is measured from the email's received time in Fastmail. Source: owner, t13.
- **A weekly archive** is named for the ISO week the prune runs in. A second prune in the same week adds to that week's archive, which keeps its prev-archive, and feed.xml's prev-archive is unchanged. Source: owner, t14.
- **A prune with nothing older than a week** writes nothing. Source: owner, t15.
- **A folder's feed** holds only that folder's own mail, not its children's. Source: owner, t16.

### The E2E pair (approved by the owner, t22)

```gherkin
# Web page boundary
Scenario: a folder ticked for the first time is published with its unread mail
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" holds unread email E1 "Weekly digest" from "news@example.com" received 2020-03-04T10:00:00Z
  When the reader ticks "Newsletters" on the mailbox page and saves
  Then Inbox/Newsletters/initial-archive.xml holds one entry titled "Weekly digest" by "news@example.com"
  And Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/feed.xml has a prev-archive link to initial-archive.xml

Scenario: Refresh publishes mail that reached the folder after its last check, whatever its received time
  Given "Newsletters" was saved with E1 published
  And email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

# CLI boundary
Scenario: refresh from the command line publishes new mail
  Given "Newsletters" was saved with E1 published
  And email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When cron runs the refresh command
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"

Scenario: refresh from the command line publishes mail that reached the folder after its last check, whatever its received time
  Given "Newsletters" was saved with E1 published
  And email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When cron runs the refresh command
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"
```

---

## Architecture

The phase ran because the work builds code. Each line gives the decision
and its source.

### Capabilities and packages

- **`selection`** follows the folders the reader picked. It is a capability by domain-first-packaging#identify-domains (t23). The name is the owner's (t56), picked over `subscription`, `following` and `watchlist`. Exports: `selection.Folder`, `selection.Save`.
- **`feed`** publishes Atom feeds and their archive chain. It is a capability by domain-first-packaging#identify-domains (t24). The name is the owner's (t57), picked over `archive`, `syndication` and `publication`. Exports: `feed.Document`, `feed.Entry`, `feed.Prune`.
- **`mail`** reads mail from Fastmail. It is a capability by domain-first-packaging#identify-domains (t25). The name is the owner's (t58), picked over `mailbox`, `fastmail` and `jmap`. Exports: `mail.Message`, `mail.Box`, not `mail.Mailbox`. Source for the export names: domain-first-packaging#exports-extend-package-name.
- The `mail` package wraps JMAP, so no JMAP type appears outside it. Source: domain-first-packaging#wrap-external-at-boundary (t26).
- Save, refresh and prune are coordinated in the binary's command package. It imports `selection`, `feed` and `mail`, and none of those imports another. Source: domain-first-packaging#no-sibling-domain-imports (t27).

### Logic apart from collaborators

- Every decision on data is a pure function in a capability package, with no Fastmail, file or clock access. That covers which emails are new, the entry contents, what a prune moves, the archive's week and the relinking of prev-archive. Source: compute-or-coordinate#logic-apart-from-collaborators (t28).
- Coordinators receive every collaborator already set up, the clock included. Source: testing__unit#collaborators-received-set-up (t29).

### Ownership of shared data

- `selection` owns which folders are selected. Refresh and prune only read it. Source: boundary-communication#single-owner (t30).
- `feed` owns the content of every feed and archive file. Coordinators write files only from what it returns. Source: boundary-communication#single-owner (t31).
- A lock file in the state directory lets only one save, refresh or prune write at a time, whether it was started from the page or the CLI. Source: the session's pick: page and CLI share files (t32).

### What happens if a run stops between acting and recording

- Events are stored in one append-only JSON Lines file. Source: tenets/design-for-replay.md, Small systems too (t33).
  - That section has no id.
- The event file lives in a state directory apart from the output directory. Source: the session's pick: output may be published (t34).
- **Acknowledgement:** nothing changes in Fastmail. An email is handled once a stored event names its id for that folder, and refresh publishes any id in the folder that no event names yet. Source: owner, t59 ("read-only; nothing changes in Fastmail"). The stored event is itself the acknowledgement, so no step follows it in Fastmail.
- **No copy:** events keep each email's id and what was decided, never its content. Subject, sender and body are fetched from Fastmail by id when a file is written. A second run after a stop finds the stored event, fetches again by id and decides nothing anew. Source: owner, t60, accepting design-for-replay#act-only-after-stored and design-for-replay#outside-effect-once-per-event as applied.
- **Losses**, each accepted by the owner (t61):
  - (a) "if I delete or move it before the file is written, I don't want it in the feed anyway."
  - (b) "Trash and Spam auto-purge after 30 days, but I won't follow those folders, so I accept that loss."
  - (c) "if it's gone from Fastmail, I don't need it rebuilt."
- Each run fetches from Fastmail everything it will write before it stores its event. Source: owner, t64 (t68).
- Every run stores its event before writing any file. Source: design-for-replay#act-only-after-stored (t35).

The order of steps is: store the event, then write the files. The stored event is the acknowledgement.

- After a first save's event is stored, the run writes initial-archive.xml. Source: design-for-replay#act-only-after-stored (t36).
- A first save writes feed.xml after initial-archive.xml. Source: the session's pick: link target exists first (t37).
- After a refresh's event is stored, the run rewrites feed.xml. Source: design-for-replay#act-only-after-stored (t38).
- After a prune's event is stored, the run writes the week's archive file. Source: design-for-replay#act-only-after-stored (t39).
- A prune rewrites feed.xml after the archive file. Source: the session's pick: link target exists first (t40).
- The file writer records the last event it finished, and a second run writes only from later events. Source: design-for-replay#outside-effect-once-per-event (t41).
- Each file is written under a temporary name and renamed into place. Source: the session's pick: readers never see half files (t42).
- The first save's event records every id in the folder, read or unread, so only mail that arrives later counts as new. Source: owner, t63 ("publish everything new to the folder after the first save") (t67).
- A published email's event keeps its id and its received time. Source: owner, t13 (t69).

### Clock and zone

- The one-week age and the archive's ISO week are computed in UTC. Source: utc-computation#utc-unless-one-zone-matters (t43). The prompt names no result read against one person's or one place's clock.
- Kept offset: entries carry only the received time in UTC, and the sender's Date-header offset is not kept. Source: owner, t62, asked under utc-computation#keep-offset-people-read.
- An entry exactly one week old stays in feed.xml. Source: the prompt ("older than 1 week") (t70).

### Other technical choices

- Feed and archive documents follow RFC 5005 archived feeds: archives are marked as archives and link to feed.xml as current. Source: the prompt ("prev-archive") (t44).
- prev-archive links are relative file names. Source: the prompt ("prev-archive pointing to initial-archive.xml") (t45).
- Fastmail's JMAP session URL is a setting that defaults to Fastmail's own. Source: t4 (t46).
- Settings are flags with environment-variable fallbacks: API token, output directory, state directory, listen address and JMAP session URL. Source: the session's pick: usual for cron and services (t47).
- The binary is `mailfeed`, with subcommands `serve`, `refresh` and `prune`. Source: the session's pick: short, says what it does (t48).
- The week in an archive name is two digits, as in `archive-2026w05.xml`. Source: the session's pick: names sort in order (t49).
- Entries are ordered newest received first. Source: the session's pick: readers sort anyway (t50).
- Each entry's Atom id is a tag URI built from the JMAP email id. Source: the session's pick: stable across rewrites (t51).
- A selected child whose parent isn't selected gets the parent's directory with no feed files in it. Source: owner, t16 (t52).
- An entry's link is `https://app.fastmail.com/mail/<mailbox>/<emailId>`. The owner judged the guess right but asked the implementer to confirm it (t66).
- A Fastmail failure is not retried within a run. Nothing is stored and no file changes. The page shows the error, the CLI exits non-zero, and cron's next run tries again. Source: owner, t64.
- A followed mailbox keeps its output path from first save. Refresh skips a deleted mailbox and reports it. Source: owner, t65.
- A CLI refresh that skips a deleted mailbox reports it on stderr and exits 0. Source: the session's pick: a skip isn't a failure (t72).
- Prune skips unticked folders. Source: owner, t12 ("Files stay") (t71).
- Each feed's title is its mailbox path, as in "Inbox/Newsletters". Source: the session's pick: it matches the directory (t73).

### First-slice decisions

- There is a slice 0: the new Go binary and the Playwright suite, showing the served page answering. Source: thin-vertical-slice#needs-slice-zero (t53), because a new project is a deploy path the codebase has never run.
- The feature is cut by part, with each trigger of each job as its own vertical slice. Source: thin-vertical-slice#one-slice-not-split, case 1 (t54).
- Publishing on first save is cut again by what the reader does: first seeing and keeping the folder ticks, then publishing on first save. Source: thin-vertical-slice#one-slice-not-split, case 2 (t55).
  - Size reason: about 1,400 changed lines uncut, against about 500.
- Slices:
  - Slice 0, slice 0: Serve the mailfeed page from a built binary
  - Slice 1, vertical (the walking skeleton): See my Fastmail folders nested and keep the ones I tick
  - Slice 2, vertical: Publish a folder's unread mail the first time I tick it
  - Slice 3, vertical: Get mail that reached a followed folder since its last check
  - Slice 4, vertical: Let cron refresh my feeds
  - Slice 5, vertical: Keep feed.xml to this week by moving older entries into a weekly archive
  - Slice 6, vertical: Let cron prune my feeds

### What parallel agents would collide on

- "Let cron refresh my feeds" owns the CLI subcommand dispatch. "Keep feed.xml to this week by moving older entries into a weekly archive" owns the page's handlers. These two can run in parallel.
- The event file's format and the file writer's checkpoint are set by "Publish a folder's unread mail the first time I tick it". Later stories add event kinds without changing existing ones.

---

## Stories

### Serve the mailfeed page from a built binary

Slice 0. For whoever runs the service: proves that the new Go binary builds,
starts with `serve` and answers a browser driven by the Playwright suite.
It does no business work.

Acceptance:
- `mailfeed serve`, started by the Playwright suite, answers GET / with 200 and a page titled "mailfeed"
- `go test ./...` passes in the repository

Black-box: the page answers.

### See my Fastmail folders nested and keep the ones I tick

Slice 1, the walking skeleton.

As a Fastmail user who reads through a feed reader, I need to pick folders
from my Fastmail mailbox tree, so that I can read that mail in my feed
reader instead of my mail client.

Out of scope: publishing anything (that is "Publish a folder's unread mail the first time I tick it").

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Inbox"
  And mailbox "Newsletters" under "Inbox"

Scenario: the mailbox tree is shown nested
  When the reader opens the mailbox page
  Then "Newsletters" has a checkbox in an <ol> inside the list item of "Inbox"
  And "Inbox" has a checkbox in the top-level <ol>
  And every checkbox is unticked

Scenario: a saved tick is kept
  When the reader saves the page with "Newsletters" ticked
  Then the mailbox page, opened again, shows "Newsletters" ticked

Scenario: a saved untick is kept
  Given "Newsletters" was saved ticked
  When the reader saves the page with "Newsletters" unticked
  Then the mailbox page, opened again, shows "Newsletters" unticked
```

- When Fastmail refuses the API token, the mailbox page shows an error naming Fastmail and no checkboxes

Black-box: a saved tick is kept.

Depends on: Serve the mailfeed page from a built binary

### Publish a folder's unread mail the first time I tick it

Slice 2.

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" holds unread email E1 "Weekly digest" from "news@example.com" received 2020-03-04T10:00:00Z
  And "Newsletters" holds read email E0 "Already read" received 2020-03-02T10:00:00Z

Scenario: the first save publishes the unread mail into the initial archive
  When the reader saves the page with "Newsletters" ticked
  Then Inbox/Newsletters/initial-archive.xml holds one entry titled "Weekly digest" by "news@example.com"
  And Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/feed.xml has a prev-archive link to initial-archive.xml

Scenario: ticking a folder again does not publish it again
  Given "Newsletters" was published and later saved unticked
  And unread email E5 "While away" received 2020-04-01T10:00:00Z arrived in "Newsletters" after that
  When the reader saves the page with "Newsletters" ticked
  Then Inbox/Newsletters/initial-archive.xml holds no entry titled "While away"
  And Inbox/Newsletters/feed.xml holds no entries

Scenario: a Fastmail failure during the first save changes nothing
  Given Fastmail is failing
  When the reader saves the page with "Newsletters" ticked
  Then the page shows an error naming Fastmail
  And no directory Inbox/Newsletters exists
  And the mailbox page, opened again, shows "Newsletters" unticked

Scenario Outline: an entry carries the HTML body, falling back to text
  Given "Newsletters" holds unread email E7 with <body>
  When the reader saves the page with "Newsletters" ticked
  Then the entry of E7 has content of type <type> holding "<content>"

  Examples:
    | body                                     | type | content   |
    | HTML "<p>Hi</p>" and text "Hi"           | html | <p>Hi</p> |
    | text "Hi only" and no HTML               | text | Hi only   |
```

- Each entry's link is `https://app.fastmail.com/mail/<mailbox>/<emailId>` for its message
- Each entry's updated time is the email's received time in UTC
- initial-archive.xml is marked as an RFC 5005 archive and links to feed.xml as current

Black-box: the first save publishes the unread mail into the initial archive (the epic's web-page happy path).

Depends on: See my Fastmail folders nested and keep the ones I tick

Notes: Confirm Fastmail's message URL form against the web app before relying on it (owner, t66).

### Get mail that reached a followed folder since its last check

Slice 3.

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario Outline: mail new to the folder is published, read or not
  Given <state> email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"
  And Inbox/Newsletters/initial-archive.xml holds only the entry titled "Weekly digest"

  Examples:
    | state  |
    | unread |
    | read   |

Scenario: mail moved in with an earlier received time is published
  Given email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

Scenario: a published email is not published twice
  Given a refresh published E3 "Next issue"
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds exactly one entry titled "Next issue"

Scenario: mail already read at the first save is never published
  Given read email E0 "Already read" was in "Newsletters" at the first save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entry titled "Already read"

Scenario: an unticked folder is not refreshed and its files stay
  Given "Newsletters" was saved unticked
  And email E3 "Next issue" arrived in "Newsletters" after that
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/initial-archive.xml holds the entry titled "Weekly digest"

Scenario: a re-ticked folder carries on from its last check
  Given "Newsletters" was saved unticked
  And email E5 "While away" arrived in "Newsletters" after that
  And "Newsletters" was saved ticked again
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "While away"

Scenario: a deleted mailbox is skipped and reported
  Given "Newsletters" was deleted in Fastmail
  When the reader presses Refresh on the mailbox page
  Then the page reports "Newsletters" as skipped because it is no longer in Fastmail
  And Inbox/Newsletters/feed.xml is unchanged

Scenario: a Fastmail failure during refresh changes nothing
  Given email E3 "Next issue" arrived in "Newsletters" after that save
  And Fastmail is failing
  When the reader presses Refresh on the mailbox page
  Then the page shows an error naming Fastmail
  And Inbox/Newsletters/feed.xml holds no entries
```

Black-box: mail moved in with an earlier received time is published (the epic's web-page unhappy path).

Depends on: Publish a folder's unread mail the first time I tick it

### Let cron refresh my feeds

Slice 4.

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario: refresh from the command line publishes new mail
  Given email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When cron runs `mailfeed refresh`
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"

Scenario: refresh from the command line publishes mail moved in with an earlier received time
  Given email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When cron runs `mailfeed refresh`
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

Scenario: a Fastmail failure fails the command
  Given Fastmail is failing
  When cron runs `mailfeed refresh`
  Then the command exits non-zero
  And stderr names Fastmail
  And Inbox/Newsletters/feed.xml holds no entries

Scenario: a deleted mailbox is reported without failing
  Given "Newsletters" was deleted in Fastmail
  When cron runs `mailfeed refresh`
  Then the command exits 0
  And stderr reports "Newsletters" as skipped because it is no longer in Fastmail
```

Black-box: refresh from the command line publishes new mail; refresh from the command line publishes mail moved in with an earlier received time (the epic's CLI pair).

Depends on: Get mail that reached a followed folder since its last check

### Keep feed.xml to this week by moving older entries into a weekly archive

Slice 5.

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario: the first prune starts the weekly chain
  Given Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z
  When the reader presses Prune on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entries
  And feed.xml's prev-archive names archive-<ISO year>w<ISO week>.xml for the week the prune ran
  And that archive holds the entry titled "Next issue"
  And that archive's prev-archive is initial-archive.xml

Scenario Outline: only entries older than one week move
  Given it is 2026-12-02T12:00:00Z
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received <received>
  When the reader presses Prune on the mailbox page
  Then the entry titled "Next issue" is in <file>

  Examples:
    | received             | file                |
    | 2026-11-25T12:00:00Z | feed.xml            |
    | 2026-11-25T11:59:59Z | archive-2026w49.xml |
    | 2026-12-01T09:00:00Z | feed.xml            |

Scenario Outline: the archive is named for the UTC ISO week the prune runs in
  Given it is <now>
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z
  When the reader presses Prune on the mailbox page
  Then feed.xml's prev-archive is "<file>"

  Examples:
    | now                       | file                |
    | 2026-12-07T01:30:00+02:00 | archive-2026w49.xml |
    | 2026-12-06T21:00:00-05:00 | archive-2026w50.xml |
    | 2027-01-01T12:00:00Z      | archive-2026w53.xml |
    | 2026-01-05T12:00:00Z      | archive-2026w02.xml |

Scenario: a second prune in the same week adds to that week's archive
  Given a prune at 2026-12-01T12:00:00Z moved E3 "Next issue" into archive-2026w49.xml
  And Inbox/Newsletters/feed.xml holds E6 "Older still" received 2020-04-01T10:00:00Z
  And it is 2026-12-04T12:00:00Z
  When the reader presses Prune on the mailbox page
  Then archive-2026w49.xml holds the entry titled "Next issue"
  And archive-2026w49.xml holds the entry titled "Older still"
  And archive-2026w49.xml's prev-archive is initial-archive.xml
  And feed.xml's prev-archive is archive-2026w49.xml

Scenario: a prune in a later week links the new archive to the previous one
  Given a prune at 2026-12-01T12:00:00Z created archive-2026w49.xml
  And Inbox/Newsletters/feed.xml holds E6 "Older still" received 2020-04-01T10:00:00Z
  And it is 2026-12-09T12:00:00Z
  When the reader presses Prune on the mailbox page
  Then archive-2026w50.xml holds the entry titled "Older still"
  And archive-2026w50.xml's prev-archive is archive-2026w49.xml
  And feed.xml's prev-archive is archive-2026w50.xml

Scenario: a prune with nothing older than a week writes nothing
  Given it is 2026-12-02T12:00:00Z
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2026-12-01T09:00:00Z
  When the reader presses Prune on the mailbox page
  Then no archive-*.xml file exists in Inbox/Newsletters
  And feed.xml's prev-archive is initial-archive.xml
```

- Each weekly archive is marked as an RFC 5005 archive and links to feed.xml as current
- A Fastmail failure during a prune shows an error naming Fastmail and leaves every file in Inbox/Newsletters unchanged
- An unticked folder's files are unchanged by a prune

Black-box: the first prune starts the weekly chain.

Depends on: Get mail that reached a followed folder since its last check

### Let cron prune my feeds

Slice 6.

As a Fastmail user who reads through a feed reader, I need the unread mail
in the folders I pick published as an Atom feed, so that I can read that
mail in my feed reader instead of my mail client.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z

Scenario: prune from the command line moves older entries
  When cron runs `mailfeed prune`
  Then Inbox/Newsletters/feed.xml holds no entries
  And feed.xml's prev-archive names an archive holding the entry titled "Next issue"

Scenario: a Fastmail failure fails the command
  Given Fastmail is failing
  When cron runs `mailfeed prune`
  Then the command exits non-zero
  And Inbox/Newsletters/feed.xml holds the entry titled "Next issue"
```

Black-box: prune from the command line moves older entries.

Depends on: Let cron refresh my feeds; Keep feed.xml to this week by moving older entries into a weekly archive

---

## Dependencies

```
Serve the mailfeed page from a built binary
  └─ See my Fastmail folders nested and keep the ones I tick
      └─ Publish a folder's unread mail the first time I tick it
          └─ Get mail that reached a followed folder since its last check
              ├─ Let cron refresh my feeds ───────────────────────────────┐
              └─ Keep feed.xml to this week by moving older entries ──────┤
                 into a weekly archive                                    │
                                                    Let cron prune my feeds
```

The chain is serial up to "Get mail that reached a followed folder since
its last check". After that, "Let cron refresh my feeds" and "Keep feed.xml
to this week by moving older entries into a weekly archive" can run in
parallel: the first owns the CLI dispatch and the second owns the page's
handlers. "Let cron prune my feeds" lands after both.
