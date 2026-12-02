# Read my Fastmail newsletter folders in my feed reader

This file holds the epic first, then the stories, then the dependency
summary. Every design choice below says what was decided and who
decided it: the owner's answer (by thread number), the prompt's words,
or the strategy step cited as `<strategy>#<id>`.

## Epic

As a Fastmail user who follows newsletters, I need the unread mail in
the folders I pick published as Atom feeds, so that I can read it in my
feed reader instead of my mail client.

What is true after this ships (owner, t2): "My feed reader shows new
unread mail from the Fastmail folders I selected, with older items kept
in a weekly archive chain instead of being lost."

Why (owner, t1): reading newsletters in the feed reader is nicer than in
the mail client.

### Out of scope

- Authentication, and access from outside the local machine or LAN
  (owner, t44: "Auth can be a later feature").
- Changing anything in Fastmail: marking read, moving, tagging (owner,
  t32).
- A scheduler inside the service; cron calls the endpoints (owner, t3).
- Following mailbox renames; feed URLs stay where the first save put
  them (owner, t46).
- Guarding against following Trash or Spam (owner, t34: "I won't
  follow those").

### Assumptions made in the user's absence

None. The owner was present for the whole session.

### Open decisions for the user

None. Every question was answered by the owner.

### Verification

| Decision | What was decided | Decided by |
|---|---|---|
| Entry points | The mailbox page in a browser, with its Save, Refresh and Prune buttons. The same HTTP endpoints are callable by cron. | Owner, t3: "(a) plus (d)" |
| What is observed | The feed files as the service serves them over HTTP. | Owner, t5 (the service serves the output dir); call t13 |
| What is stubbed | Fastmail. A local HTTP server serves captured JMAP session and method responses, and the service is pointed at it through its JMAP session URL flag. | Call t12, from the prompt ("use captured/mocked JMAP responses") and testing__black-box-integration#real-inside-stub-outside |
| E2E language and harness | TypeScript with `@playwright/test`, in `e2e/`. | Owner, t4 |
| Unit test language and harness | Go, `go test`. | Call t11, from the prompt ("Build a Go service") |
| Test isolation | Each Playwright test starts its own service with its own output dir, event log and JMAP stand-in. | Call t58, testing__black-box-integration#scope-data-per-test |
| How tests get times | The prune decision takes "now" as an argument, and unit tests pass every time in as data. E2E tests use emails received in 2020, always in a past ISO week, so no outcome depends on the day the suite runs. The current-week side and the week edges are proven in unit tests only. No flag or setting replaces the clock. | Owner, t14 (a); time-in-tests#how-tests-get-times (1.1, 1.2), time-in-tests#fixed-times-far-from-boundaries |
| What the reader does with each entry next | Reads the newsletter in the feed reader. The entry carries the HTML body (or the text body when there is no HTML), the subject as title, the sender as author, and a link back to the message in Fastmail's web UI. | Owner, t6 |
| Unhappy path chosen | Refresh failing partway, so that nothing is lost or doubled. Prune into an already-archived week became a scenario of its own story. | Owner, t15 (A) |

Happy path (owner approved, t16):

```gherkin
Scenario: new unread mail in a selected folder reaches its feed
  Given Fastmail mailbox "Newsletters" with child mailbox "Tech"
  And the reader has checked "Tech" on the mailbox page and saved
  And email E1 arrives unread in "Tech" with subject "Weekly digest #42", sender "Ada <ada@example.org>", HTML body "<p>Hello</p>", received 2020-03-04T10:00:00Z
  When the reader presses Refresh on the mailbox page
  Then the feed served for "Newsletters/Tech" has one entry {title: "Weekly digest #42", author: "Ada", content: "<p>Hello</p>", published: 2020-03-04T10:00:00Z, link: E1's message in Fastmail's web UI}
  And that feed's prev-archive link is "initial-archive.xml"

Scenario: a mailbox Fastmail fails for keeps its feed unchanged and is named
  Given Fastmail mailbox "Newsletters" with child mailbox "Tech"
  And the reader has checked "Tech" on the mailbox page and saved
  And email E1 arrives unread in "Tech" with subject "Weekly digest #42", received 2020-03-04T10:00:00Z
  And Fastmail answers every request about "Tech" with a server error
  When the reader presses Refresh on the mailbox page
  Then the mailbox page names "Newsletters/Tech" as failed
  And the feed.xml served for "Newsletters/Tech" has no entries
```

The happy-path test runs with the link template set to
`https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`.

Black-box: both scenarios, through the mailbox page and the served feed.

### Architecture

#### Capabilities and packages

| Decision | What was decided | Decided by |
|---|---|---|
| Capabilities | Two capabilities: choosing which mailboxes are followed, and publishing a followed mailbox as an archived Atom feed. | Call t17, domain-first-packaging#identify-domains applied to the prompt's jobs "Saves checkbox state" and "feed construction, archive chain management" |
| Name of the following capability | `selection`, with exports such as `selection.Mailbox` and `selection.Tree`. | Owner, t35 |
| Name of the publishing capability | `feed`, with exports such as `feed.Entry`, `feed.Document` and `feed.Chain`. | Owner, t36 |
| Fastmail at the boundary | JMAP types stay inside a wrapper that hands the capabilities their own types. | Call t18, domain-first-packaging#wrap-external-at-boundary |
| Wrapper name | `fastmail`. | Call t19, the prompt: "Connects to Fastmail via JMAP" |
| How capabilities meet | `selection` and `feed` never import each other. The HTTP service coordinates between them. | Call t20, domain-first-packaging#no-sibling-domain-imports |

#### Computation apart from coordination

| Decision | What was decided | Decided by |
|---|---|---|
| Pure decisions | Every decision on mailbox, email or feed data is a pure function that receives its data and "now". Examples: building the tree, which emails are new, building an entry, which ISO week an entry falls in, how the chain links. These are kept apart from the code that calls Fastmail, the disk or HTTP. | Call t21, compute-or-coordinate#logic-apart-from-collaborators |
| Collaborators | Coordinators receive every collaborator already built, the clock included. | Call t22, testing__unit#collaborators-received-set-up |
| Clock reads | Save, refresh and prune each read the clock once and hand that instant to every decision. | Call t55, time-in-tests#clock-in-coordination-only |

#### Data ownership

| Decision | What was decided | Decided by |
|---|---|---|
| Which mailboxes are followed | Owned by `selection`; `feed` only reads it. | Call t23, boundary-communication#single-owner |
| Output dir, and which emails each feed holds | Owned by `feed`; the HTTP file server only reads them. | Call t24, boundary-communication#single-owner |

#### Replay: what is stored, in what order, and what a second run does

| Decision | What was decided | Decided by |
|---|---|---|
| Store | Changes are stored as events in an append-only JSON Lines file in the data dir, each line synced to disk before anything acts on it. | Call t25, design-for-replay.md, Small systems too |
| Events | `MailboxSelected`, `MailboxUnselected`, `EntryPublished`, `EntriesArchived`. Each names the mailbox by its JMAP id; `EntryPublished` also names the email's JMAP id and its `receivedAt`. | Call t51, from t25, t32 and t33 |
| Order, step 1 | Each save, refresh or prune stores its events first. | Call t26, design-for-replay#act-only-after-stored |
| Order, step 2 | After the store, the run writes each archive file it changes (`initial-archive.xml`, `archive-<ISO year>w<ISO week>.xml`). | Call t27, design-for-replay#act-only-after-stored |
| Order, step 3 | After the store, the run writes `feed.xml`. | Call t28, design-for-replay#act-only-after-stored |
| Acknowledgement | Nothing changes in Fastmail, and the service gets read-only access. An email counts as handled for a mailbox once an event naming its JMAP id for that mailbox is stored. The stored event is the acknowledgement, and it comes before any file is written. | Owner, t32 (a) |
| No copy | Events hold ids and `receivedAt` only, never subject, sender or body. A run that stopped after its store is redone by fetching the emails again by id, deciding nothing again. An email gone by then is skipped and logged. | Owner, t33 (a); design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event |
| Losses accepted | (a) and (c) are accepted in the owner's words. (b) does not apply, in the owner's words. See the quotes below this table. | Owner, t34 |
| Save that cannot fetch | If a save can't fetch a mailbox's unread mail, it stores no event for that mailbox and shows the mailbox unchecked with Fastmail's error. | Call t62, from t26 and t40; agreed by owner, t62 |
| Retries | A refresh does not retry within the run; the next refresh is the retry for a failed mailbox. | Call t48, from t15 |
| Overlapping runs | One save, refresh or prune runs at a time. A second request waits, then runs. | Owner, t41 (a) |

The losses, in the owner's words (t34):
- (a): "if I delete or move an email out of a followed mailbox before a file holding it is rewritten, it's fine for it to drop out of that file"
- (c): "a rebuild that finds an email gone should just skip and log it"
- (b) does not apply: "these are ordinary newsletter folders with no auto-purge or later-moving filter rules; only Trash and Spam auto-purge, and I won't follow those"

Note: design-for-replay.md has no id for its "Small systems too" section.

#### Clock and zone

| Decision | What was decided | Decided by |
|---|---|---|
| Time an entry carries | `receivedAt`, both for the entry's `published` and for prune's week. | Owner, t8 |
| Kept offset | None. Entries carry UTC only. | Owner, t9 (utc-computation#keep-offset-people-read asked) |
| Zone for dates and ISO weeks | UTC. | Call t29, utc-computation#utc-unless-one-zone-matters |
| Week tests east and west | Unit tests of the week computation use instants east and west of UTC that fall on different dates. | Call t56, utc-computation#test-east-and-west |
| Machine zone in tests | The Go tests run once with `TZ=Etc/GMT-2` and once with `TZ=Etc/GMT+5`. | Call t57, utc-computation#run-tests-in-other-zones |

#### Domain rules settled in the session

| Decision | What was decided | Decided by |
|---|---|---|
| Feeds per mailbox | One output folder per selected mailbox, mirroring the hierarchy, each with its own `feed.xml`, `initial-archive.xml` and archives. | Owner, t10 |
| Parent and child checkboxes | Each checkbox follows only its own mailbox; checking a parent doesn't touch its children. | Owner, t37 (a) |
| Sibling order on the page | Fastmail's `sortOrder`, then name. | Owner, t60 (a) |
| Unchecking | Refresh and prune stop touching the mailbox. Its folder stays and is still served. Re-checking resumes refresh from the event log, with no new `initial-archive.xml`. | Owner, t38 (a) |
| What refresh adds | Only emails still unread in Fastmail when refresh runs, and not yet in the log for that mailbox. | Owner, t39 (a) |
| Refresh failing for one mailbox | Each mailbox stands alone. Those that succeed get their entries, and the failed one is named with its error on the page. `POST /refresh` answers 502 with the same list. | Owner, t40 (a) |
| What prune moves | Entries from ISO weeks before the current one leave `feed.xml`. Each goes into the archive of its own ISO week, so one prune can write several archives, chained oldest to newest. | Owner, t7 (a) |
| Late entries | An entry whose week archive exists is added to it, and the chain doesn't change. A missing week is created and spliced in, so the chain stays in week order. | Owner, t42 (a) |
| Start of the chain | `initial-archive.xml` stays the first document of each chain, and a spliced week never goes before it. | Call t47, the prompt: "feed.xml (empty, with prev-archive pointing to initial-archive.xml)" |
| Archive markers | Archive documents (`initial-archive.xml` and every week archive) carry RFC 5005's `<fh:archive/>` and a `current` link to `feed.xml`. | Call t54, the prompt's "prev-archive" names RFC 5005's link relation |
| Output folder path | Fixed from the mailbox names at the first save. Each segment is URL-path-escaped, and `.` and `..` are escaped too. Renames in Fastmail don't move it. | Owner, t46 (a) |
| Fastmail link | A link-template setting with `{mailboxId}`, `{threadId}` and `{emailId}` placeholders and no default. With the template empty, entries get no link. | Owner, t43 (b) |

#### Service surface

| Decision | What was decided | Decided by |
|---|---|---|
| Who can reach it | Local only, with no authentication. The listen address is a setting. | Owner, t44 (a) |
| Settings | Command-line flags: listen address, output dir, data dir, JMAP session URL (default `https://api.fastmail.com/jmap/session`) and link template. The token comes only from `FASTMAIL_API_TOKEN` in the environment. | Owner, t45 (b) |
| Endpoints | The buttons and cron use `POST /refresh` and `POST /prune`, and saving the checkboxes uses `POST /selection`. | Call t52, from t3 |
| Where feeds are served | Under `/feeds/`, e.g. `/feeds/Newsletters/Tech/feed.xml`. | Call t53, from t5 and t46 |

#### First-slice decisions

| Decision | What was decided | Decided by |
|---|---|---|
| Slice 0 | Yes. The Go service is a new project, a deploy path the codebase has never run. Slice 0 builds it and runs it under the Playwright suite. | Call t30, thin-vertical-slice#needs-slice-zero |
| Cut | By trigger, into three vertical slices: first save, refresh, prune. | Call t31, thin-vertical-slice#one-slice-not-split (case 1) |
| First save, cut again | Into seeing the mailbox tree, then saving a selection. Both are vertical. | Call t49, thin-vertical-slice#one-slice-not-split (case 2) |
| Prune, cut again | Into the weekly prune, then late entries going into an archived or missing week. Both are vertical. | Call t50, thin-vertical-slice#one-slice-not-split (case 1) |
| Parallel work | None. The stories land one after another, because every story is on the same write path. | Call t59, from t26 to t28 |

Size reasons:
- First save uncut: about 900 changed lines, against about 500.
- Prune uncut: about 700 changed lines, against about 500.

Slice marks:

| Story | Slice | Mark |
|---|---|---|
| Run the service and its browser tests from a fresh checkout | 0 | slice 0 |
| See my Fastmail mailboxes nested, each with a checkbox | 1 | vertical |
| Follow a mailbox and get its feed of what's unread now | 2 | vertical |
| Get newly arrived unread mail into my feed on refresh | 3 | vertical |
| Keep only this week in my feed and past weeks in a weekly archive chain | 4 | vertical |
| File a late newsletter under its own week in the archive chain | 5 | vertical |

---

## Stories

### Run the service and its browser tests from a fresh checkout

Slice 0. A technical outcome for whoever runs the service: the new Go
project builds, runs, and is driven by the Playwright suite. It does no
mail or feed work.

Acceptance:
- `go build` produces a binary that, started with `-listen 127.0.0.1:<port>`, answers `GET /` with 200.
- `npx playwright test` in `e2e/` starts that binary and passes a test that opens `/` and sees 200.

Black-box: the page answering 200.

---

### See my Fastmail mailboxes nested, each with a checkbox

Slice 1, the walking skeleton.

As a Fastmail user who follows newsletters, I need my Fastmail
mailboxes shown as a nested tree with a checkbox each, so that I can
find the newsletter folders to follow.

Out of scope: saving the checkboxes (the next story).

Acceptance:

```gherkin
Scenario: mailboxes are shown nested in Fastmail's order
  Given Fastmail mailbox "Newsletters" with sortOrder 20
  And Fastmail mailbox "Inbox" with sortOrder 10
  And Fastmail mailbox "Tech" under "Newsletters" with sortOrder 0
  When the reader opens the mailbox page
  Then the page's top ordered list holds "Inbox" then "Newsletters"
  And "Tech" is in an ordered list nested inside the item for "Newsletters"
  And every mailbox's checkbox is unchecked

Scenario: siblings with the same sortOrder are shown by name
  Given Fastmail mailbox "Beta" with sortOrder 0
  And Fastmail mailbox "Alpha" with sortOrder 0
  When the reader opens the mailbox page
  Then the page's top ordered list holds "Alpha" then "Beta"
```

- When Fastmail refuses the API token, the mailbox page answers 502 and says "Fastmail refused the API token".

Black-box: the nesting scenario.

Constraints:
- The API token is read only from `FASTMAIL_API_TOKEN` and is never written to a log, a page or a file.

Depends on: Run the service and its browser tests from a fresh checkout.

Notes: The mailbox tree comes from JMAP `Mailbox/get`, using each mailbox's `parentId` and `sortOrder`.

---

### Follow a mailbox and get its feed of what's unread now

Slice 2.

As a Fastmail user who follows newsletters, I need a mailbox I check
and save to get its own feed holding the mail I haven't read yet, so
that my feed reader starts from what is waiting for me.

Out of scope: mail that arrives after the save (refresh); moving
entries into weekly archives (prune).

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Newsletters" with id mb-news
  And Fastmail mailbox "Tech" with id mb-tech under "Newsletters"

Scenario: the first save publishes the unread mail into the initial archive
  Given email M1 unread in "Tech" with subject "Weekly digest #42", sender "Ada <ada@example.org>", HTML body "<p>Hello</p>", received 2020-03-04T10:00:00Z
  And email M2 read in "Tech" with subject "Already read"
  When the reader checks "Tech" on the mailbox page and saves
  Then the initial-archive.xml served for "Newsletters/Tech" has one entry {title: "Weekly digest #42", author: "Ada", content: "<p>Hello</p>", published: 2020-03-04T10:00:00Z}
  And the feed.xml served for "Newsletters/Tech" has no entries
  And that feed.xml's prev-archive link is "initial-archive.xml"
  And the mailbox page shows "Tech" checked
  And nothing is served at "/feeds/Newsletters/feed.xml"

Scenario Outline: an entry is built from its email
  Given the service's link template is <template>
  And email M1 in thread T1, unread in "Tech", with sender "Ada <ada@example.org>", HTML body <html> and text body "Hello"
  When the reader checks "Tech" on the mailbox page and saves
  Then the initial-archive.xml served for "Newsletters/Tech" has an entry with content <content>
  And that entry's link is <link>

  Examples:
    | template                                                         | html           | content        | link                                          |
    | "https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}" | "<p>Hello</p>" | "<p>Hello</p>" | "https://app.fastmail.com/mail/mb-tech/T1.M1" |
    | "https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}" | none           | "Hello"        | "https://app.fastmail.com/mail/mb-tech/T1.M1" |
    | empty                                                            | "<p>Hello</p>" | "<p>Hello</p>" | none                                          |

Scenario: unchecking a mailbox keeps its feed served as it was
  Given email M1 unread in "Tech" with subject "Weekly digest #42"
  And the reader has checked "Tech" and saved
  When the reader unchecks "Tech" and saves
  Then the initial-archive.xml served for "Newsletters/Tech" still has the entry "Weekly digest #42"
  And the mailbox page shows "Tech" unchecked

Scenario: checking a mailbox again writes no new initial archive
  Given email M1 unread in "Tech" with subject "Weekly digest #42"
  And the reader has checked "Tech" and saved
  And the reader has unchecked "Tech" and saved
  And email M3 arrives unread in "Tech" with subject "Missed digest"
  When the reader checks "Tech" and saves
  Then the initial-archive.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"

Scenario Outline: a followed mailbox's folder is named from its path
  Given Fastmail mailbox <name> under <parent>
  When the reader checks <name> and saves
  Then a feed.xml is served at "/feeds/<folder>/feed.xml"

  Examples:
    | parent        | name           | folder           |
    | "Newsletters" | "Tech"         | Newsletters/Tech |
    | none          | "News/Letters" | News%2FLetters   |
    | none          | ".."           | %2E%2E           |
```

- When Fastmail answers a save's fetch of the unread mail in "Tech" with an error, the mailbox page shows "Tech" unchecked with Fastmail's error, and nothing is served under "/feeds/Newsletters/Tech/".
- The initial-archive.xml served for a followed mailbox carries `<fh:archive/>` and a `current` link to "feed.xml".

Black-box: the first-save scenario.

Constraints:
- The `MailboxSelected` and `EntryPublished` events are stored and synced before `initial-archive.xml` or `feed.xml` is written.
- Events hold mailbox ids, email ids and `receivedAt` only, never a subject, sender or body.

Depends on: See my Fastmail mailboxes nested, each with a checkbox.

Notes: Unread mail is JMAP `Email/query` with `inMailbox` and `notKeyword: "$seen"`, then `Email/get` for the subject, sender, bodies, `threadId` and `receivedAt`.

---

### Get newly arrived unread mail into my feed on refresh

Slice 3.

As a Fastmail user who follows newsletters, I need refresh to add each
unread email that has arrived in a followed mailbox since it was last
published, so that new newsletters show up in my feed reader.

Out of scope: moving entries out of feed.xml (prune).

Acceptance: the epic's happy and unhappy scenarios, and these:

```gherkin
Background:
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"
  And the reader has checked "Tech" and saved

Scenario: an email already in the feed is not added again
  Given email M1 arrives unread in "Tech" with subject "Weekly digest #42"
  And the reader has pressed Refresh
  When the reader presses Refresh
  Then the feed.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"

Scenario: an email read before the refresh is not added
  Given email M2 arrives unread in "Tech" with subject "Read in mail client"
  And the reader reads M2 in Fastmail
  When the reader presses Refresh
  Then the feed.xml served for "Newsletters/Tech" has no entries

Scenario: a mailbox that failed catches up on the next refresh
  Given email M1 arrives unread in "Tech" with subject "Weekly digest #42"
  And a refresh failed because Fastmail answered every request about "Tech" with a server error
  And Fastmail answers requests about "Tech" normally again
  When the reader presses Refresh
  Then the feed.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"

Scenario: one failing mailbox does not hold back another
  Given Fastmail mailbox "Design" under "Newsletters"
  And the reader has checked "Design" and saved
  And email M1 arrives unread in "Tech" with subject "Weekly digest #42"
  And email M5 arrives unread in "Design" with subject "Design weekly"
  And Fastmail answers every request about "Design" with a server error
  When cron sends POST /refresh
  Then the response is 502 and names "Newsletters/Design" as failed
  And the feed.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"
  And the feed.xml served for "Newsletters/Design" has no entries

Scenario: an unchecked mailbox is not refreshed
  Given the reader has unchecked "Tech" and saved
  And email M3 arrives unread in "Tech" with subject "Missed digest"
  When the reader presses Refresh
  Then the feed.xml served for "Newsletters/Tech" has no entries

Scenario: a mailbox renamed in Fastmail keeps its feed URL
  Given "Tech" is renamed "Technology" in Fastmail
  And email M1 arrives unread in "Technology" with subject "Weekly digest #42"
  When the reader presses Refresh
  Then the feed.xml served at "/feeds/Newsletters/Tech/feed.xml" has one entry, titled "Weekly digest #42"

Scenario: a re-checked mailbox gets the mail that arrived while it was unchecked
  Given the reader has unchecked "Tech" and saved
  And email M3 arrives unread in "Tech" with subject "Missed digest"
  And the reader has checked "Tech" and saved
  When the reader presses Refresh
  Then the feed.xml served for "Newsletters/Tech" has one entry, titled "Missed digest"
```

- A refresh in which no mailbox fails answers 200.

Black-box: the epic's happy and unhappy scenarios.

Constraints:
- Only one save, refresh or prune runs at a time; a request that arrives during a run waits for it to finish, then runs.
- Each `EntryPublished` event is stored and synced before `feed.xml` is written.

Depends on: Follow a mailbox and get its feed of what's unread now.

---

### Keep only this week in my feed and past weeks in a weekly archive chain

Slice 4.

As a Fastmail user who follows newsletters, I need entries from past
ISO weeks moved into one archive per week, chained behind my feed, so
that my feed reader can still reach older newsletters after they leave
the feed.

Out of scope: entries whose week already has an archive, or falls
before the newest archive (the next story).

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"
  And the reader has checked "Tech" and saved

Scenario: entries from a past week move into that week's archive
  Given email M1 arrives unread in "Tech" with subject "Weekly digest #42", received 2020-03-04T10:00:00Z
  And the reader has pressed Refresh
  When the reader presses Prune
  Then the archive-2020w10.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"
  And that archive's prev-archive link is "initial-archive.xml"
  And the feed.xml served for "Newsletters/Tech" has no entries
  And that feed.xml's prev-archive link is "archive-2020w10.xml"

Scenario: two past weeks are chained oldest to newest
  Given email M1 arrives unread in "Tech" with subject "Weekly digest #42", received 2020-03-04T10:00:00Z
  And email M2 arrives unread in "Tech" with subject "Weekly digest #43", received 2020-03-11T10:00:00Z
  And the reader has pressed Refresh
  When the reader presses Prune
  Then the archive-2020w10.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"
  And the archive-2020w11.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #43"
  And archive-2020w11.xml's prev-archive link is "archive-2020w10.xml"
  And archive-2020w10.xml's prev-archive link is "initial-archive.xml"
  And feed.xml's prev-archive link is "archive-2020w11.xml"

Scenario Outline: an entry stays in the feed only during its own ISO week
  Given email M1 arrives unread in "Tech" with subject "Digest", received <received>
  And the reader has pressed Refresh
  And it is <now>
  When the reader presses Prune
  Then the entry "Digest" is served in <document> for "Newsletters/Tech"

  Examples:
    | received             | now                  | document            |
    | 2026-11-29T23:59:59Z | 2026-11-30T00:00:00Z | archive-2026w48.xml |
    | 2026-11-30T00:00:00Z | 2026-11-30T00:00:00Z | feed.xml            |
    | 2024-12-30T10:00:00Z | 2025-01-08T12:00:00Z | archive-2025w01.xml |
    | 2021-01-03T12:00:00Z | 2021-01-11T12:00:00Z | archive-2020w53.xml |

Scenario: an unchecked mailbox is not pruned
  Given email M1 arrives unread in "Tech" with subject "Weekly digest #42", received 2020-03-04T10:00:00Z
  And the reader has pressed Refresh
  And the reader has unchecked "Tech" and saved
  When the reader presses Prune
  Then the feed.xml served for "Newsletters/Tech" has one entry, titled "Weekly digest #42"
```

- Every archive-<ISO year>w<ISO week>.xml served carries `<fh:archive/>` and a `current` link to "feed.xml".
- `POST /prune` answers 200 when it succeeds.

Black-box: the scenario where entries from a past week move into that week's archive.

Constraints:
- The `EntriesArchived` events are stored and synced before any archive file or `feed.xml` is written.

Depends on: Get newly arrived unread mail into my feed on refresh.

---

### File a late newsletter under its own week in the archive chain

Slice 5.

As a Fastmail user who follows newsletters, I need a late-arriving
entry archived under the ISO week it was received, so that each
archive I page back through holds exactly one week.

Out of scope: rebuilding archives from the event log on demand.

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"
  And the reader has checked "Tech" and saved
  And an earlier prune moved email M1 "Digest #40", received 2020-02-19T10:00:00Z, into archive-2020w08.xml
  And a later prune moved email M2 "Weekly digest #42", received 2020-03-04T10:00:00Z, into archive-2020w10.xml

Scenario: a late entry joins its week's existing archive
  Given email M3 arrives unread in "Tech" with subject "Late digest", received 2020-03-05T09:00:00Z
  And the reader has pressed Refresh
  When the reader presses Prune
  Then the archive-2020w10.xml served for "Newsletters/Tech" has two entries, titled "Weekly digest #42" and "Late digest"
  And archive-2020w10.xml's prev-archive link is "archive-2020w08.xml"
  And feed.xml's prev-archive link is "archive-2020w10.xml"

Scenario: a missing week between two archives is spliced in
  Given email M4 arrives unread in "Tech" with subject "Lost digest", received 2020-02-26T09:00:00Z
  And the reader has pressed Refresh
  When the reader presses Prune
  Then the archive-2020w09.xml served for "Newsletters/Tech" has one entry, titled "Lost digest"
  And archive-2020w09.xml's prev-archive link is "archive-2020w08.xml"
  And archive-2020w10.xml's prev-archive link is "archive-2020w09.xml"
  And feed.xml's prev-archive link is "archive-2020w10.xml"

Scenario: a week older than every archive is spliced in after the initial archive
  Given email M5 arrives unread in "Tech" with subject "Old digest", received 2020-01-15T09:00:00Z
  And the reader has pressed Refresh
  When the reader presses Prune
  Then the archive-2020w03.xml served for "Newsletters/Tech" has one entry, titled "Old digest"
  And archive-2020w03.xml's prev-archive link is "initial-archive.xml"
  And archive-2020w08.xml's prev-archive link is "archive-2020w03.xml"
```

Black-box: none.

Depends on: Keep only this week in my feed and past weeks in a weekly archive chain.

---

## Dependency summary

The stories land one after another (call t59): every story writes
through the same event store and feed files.

1. Run the service and its browser tests from a fresh checkout
2. See my Fastmail mailboxes nested, each with a checkbox
3. Follow a mailbox and get its feed of what's unread now
4. Get newly arrived unread mail into my feed on refresh
5. Keep only this week in my feed and past weeks in a weekly archive chain
6. File a late newsletter under its own week in the archive chain

Nothing can run in parallel.
