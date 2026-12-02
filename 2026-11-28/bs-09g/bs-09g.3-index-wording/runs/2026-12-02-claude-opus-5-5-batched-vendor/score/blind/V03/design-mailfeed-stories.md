# mailfeed: unread Fastmail mail as Atom feeds

Thread numbers (t1, t2, …) refer to the definition session. Every design
line says what was decided and who decided it: the owner (by thread),
the prompt (quoted), a strategy step (`<strategy>#<id>`), or the
session's pick for a builder's choice.

---

## Epic

### Story

As a Fastmail user running this for myself, I need unread mail from the
folders I tick published as an Atom feed, so that I can read it in my
feed reader alongside my other feeds. (owner, t1)

Done when (owner's exit test, t2): my feed reader shows new unread mail
from the folders I ticked, without my opening Fastmail.

The archive chain exists only to keep `feed.xml` small; it is not a
goal of its own (owner, t1).

### Out of scope (owner, t3, t13)

- Sending, replying to or composing mail.
- More than one Fastmail account per running service.
- Serving the output directory over HTTP; something else makes the files
  reachable for the feed reader.
- A login on the mailbox page; it runs where only the owner can reach it.
- A combined feed across folders; each folder has its own `feed.xml`.

### Verification

| Decision | Decided by |
|---|---|
| Entry points: the mailbox page served by `mailfeed serve`, and the commands `mailfeed refresh` and `mailfeed prune`, run by cron/launchd | owner, t11 |
| Observed state: the mailbox page and the XML files in the output directory | prompt, "Creates initial-archive.xml … and feed.xml" (t6) |
| Stubbed: Fastmail, at the network boundary, by a stand-in server answering with captured JMAP responses; the service reaches it through its JMAP session URL setting | prompt, "use captured/mocked JMAP responses" (t4) |
| The stand-in's tool is the implementer's choice | prompt, "do not prescribe a specific mocking tool" (t5) |
| E2E tests: TypeScript with `@playwright/test`, which runs the commands as child processes | owner, t10 |
| Unit tests: Go `testing`, table tests for the pure functions | prompt, "Build a Go service" (t7) |
| Time, unit tests: the prune decision takes "now" as an argument; tests pass literal times | time-in-tests#how-tests-get-times, case 1 (t8) |
| Time, black-box: the prune test writes stored entries added in 2020 into the event log before the service starts, and the service reads the real clock | time-in-tests#how-tests-get-times, case 2, with t54 (t63) |
| Time, black-box: captured mail has fixed `receivedAt` values | time-in-tests#fixed-times-far-from-boundaries (t9) |
| What the owner does with each entry next: reads the mail in the reader, then follows the link to open it in Fastmail | owner, t12 |
| What the owner does with each folder's feed next: subscribes to each `feed.xml` separately | owner, t13 |
| Unhappy paths: ranked with mail lost above duplicates and errors | approved by owner, t14 |

t63 reworks t9 for prune: t54 measures age from when an entry was added,
which only stored state can set.

Feature-level scenarios (approved by owner, t14):

```gherkin
Scenario: ticking a folder publishes its unread mail
  Given Fastmail has mailbox "Lists" with child mailbox "Go"
  And unread mail M1 "Go 1.27 released" in "Go"
  When the owner saves the mailbox page with "Go" ticked
  Then output/Lists/Go/initial-archive.xml holds one entry titled "Go 1.27 released"
  And output/Lists/Go/feed.xml holds no entries
  And output/Lists/Go/feed.xml has a prev-archive link to "initial-archive.xml"
  And the reloaded mailbox page shows "Go" ticked

Scenario: a save Fastmail refuses publishes nothing
  Given Fastmail has mailbox "Go" with unread mail M1 "Go 1.27 released"
  And Fastmail refuses the service's token
  When the owner saves the mailbox page with "Go" ticked
  Then the page says Fastmail refused the token
  And output/Go does not exist
  And the reloaded mailbox page shows "Go" unticked

Scenario: refresh publishes new unread mail
  Given "Go" was ticked and saved with M1 published to its initial archive
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  When the owner runs refresh
  Then output/Go/feed.xml holds one entry titled "Go 1.28rc1"
  And output/Go/initial-archive.xml holds only "Go 1.27 released"

Scenario: mail from a failed refresh is published by the next
  Given "Go" was ticked and saved
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  And a refresh failed because Fastmail was unreachable
  When the owner runs refresh
  Then output/Go/feed.xml holds exactly one entry titled "Go 1.28rc1"
```

Two boundaries (page, commands); the first pair is the page's, the second
the commands'.

### Design

#### Architecture

**Capabilities and packages**

| Decision | Decided by |
|---|---|
| Capability that keeps which mailboxes are published, named `selection` | capability: domain-first-packaging#identify-domains (t15); name: owner, t33 |
| Capability that builds each folder's Atom documents and archive chain, named `feed` | domain-first-packaging#identify-domains (t16); name: prompt uses "feed" for every Atom document (t18) |
| Capability that reads mailboxes and mail from Fastmail and turns JMAP types into its own, named `mail` (`mail.Mailbox`, `mail.Message`) | domain-first-packaging#wrap-external-at-boundary (t17); name: owner, t34 |
| Exports `feed.Document` and `feed.Entry`, not `feed.Feed` | domain-first-packaging#exports-extend-package-name (t19) |
| Domain packages never import each other; the `serve`, `refresh` and `prune` commands wire them | domain-first-packaging#no-sibling-domain-imports (t20) |
| Binary named `mailfeed` | session's pick (t69) |

**Logic apart from collaborators**

| Decision | Decided by |
|---|---|
| Pure functions: nesting the mailbox tree, choosing which mail is new, splitting entries for prune by ISO week, naming archive files, rendering and parsing Atom | compute-or-coordinate#logic-apart-from-collaborators (t21) |
| Commands receive the Fastmail client, the event log and the file writer already built | testing__unit#collaborators-received-set-up (t22) |
| Each run reads the clock once and passes that instant on | time-in-tests#clock-in-coordination-only (t23) |

**Who owns shared data**

| Decision | Decided by |
|---|---|
| Decisions are stored as events in one JSON Lines file, `<data dir>/events.jsonl` | tenets/design-for-replay.md, Small systems too (t24) |
| `selection` owns which mailboxes are ticked; the page writes it, refresh and prune read it | boundary-communication#single-owner (t25) |
| `feed` owns every file in the output directory; all three commands write through it | boundary-communication#single-owner (t26) |
| Refresh and prune take existing entries from the documents already written; only newly published mail is fetched from Fastmail | t58 (entries outlive the mail) (t64) |
| One run (save, refresh or prune) holds the data directory at a time | session's pick (t31) |
| Files are written to a temporary file and renamed into place | session's pick (t68) |

design-for-replay.md's "Small systems too" section has no id.

**What happens if a run stops part way**

| Decision | Decided by |
|---|---|
| Nothing changes in Fastmail; a mail is handled once a stored event names its email id | owner, t35 |
| Events keep mailbox ids and email ids only, no mail content | owner, t47 |
| Every run stores its event before it writes any file | design-for-replay#act-only-after-stored (t27) |
| Save: store, then write `initial-archive.xml`, then `feed.xml` | t27 (t28) |
| Refresh: store, then write `feed.xml` | t27 (t29) |
| Prune: store, then write the archive file, then `feed.xml` | t27 (t30) |
| Stop after the store: the next run finds the stored event whose files are not written, fetches the mail again by id and writes them, deciding nothing again | design-for-replay#act-only-after-stored |
| Refresh and prune do not retry inside a run; a failure exits non-zero and stores nothing; the next cron run picks up | t14's "published by the next" refresh (t41) |

There is no acknowledgement step: t35 marks nothing in Fastmail, so a
mail is handled once its event is stored.

Losses accepted by the owner:
- (a) A mail deleted or moved out of a ticked folder: "If I delete or
  move a mail out of the folder, I don't need it back after a rebuild;
  the files already written are enough." (t48)
- (b) Mail Fastmail removes on its own: "Nothing auto-purges in the
  folders I'd tick; no retention or rules there. Even if something did,
  I'd accept losing those entries on a rebuild." (t49)
- (c) A rebuild that fetches a mail that is gone drops that entry: "Yes,
  accept." (t50)

The no-copy design (t47) rests on these acceptances.

**Clock and zone**

| Decision | Decided by |
|---|---|
| Weeks and ages are computed in UTC | utc-computation#utc-unless-one-zone-matters (t32) |
| An entry carries the mail's `receivedAt` as Atom `updated` | owner, t51 |
| The sender's offset is not kept | owner, t52 |

**Domain rules**

| Decision | Decided by |
|---|---|
| The first save of a folder publishes every unread mail in it to `initial-archive.xml`; `feed.xml` starts empty with prev-archive `initial-archive.xml` | prompt, items 3 and 5 |
| Refresh publishes mail that is unread and not yet published | owner, t55 |
| Unticking a folder keeps its files; refresh skips it | owner, t56 |
| Ticking a folder again resumes: refresh publishes unread mail not yet published; `initial-archive.xml` is not rewritten | owner, t57 |
| A published entry stays when its mail is later read or deleted | owner, t58 |
| A folder's output path is fixed at its first save, even if the mailbox is later renamed or moved | owner, t59 |
| Prune moves every entry added before the current ISO week, one archive per past week; archives are never rewritten; `feed.xml` holds exactly the current week | owner, t53 |
| An entry's age is when it was added to `feed.xml` | owner, t54 |
| A new archive's prev-archive is `feed.xml`'s prev-archive at that moment; `feed.xml`'s prev-archive then names the newest archive | prompt, "prune" |
| Prune covers every folder with a `feed.xml`, ticked or not | session's pick (t70) |
| The first save fetches all unread mail during the save request, paging through JMAP | session's pick (t43) |

**Formats and settings**

| Decision | Decided by |
|---|---|
| Entry: subject as title, sender as author, body as content, link back to the mail in Fastmail | owner, t12 |
| Content is the HTML body when the mail has one, otherwise the text body | t12 (t40) |
| Link: `https://app.fastmail.com/mail/<mailbox path>/<thread id>.<email id>?u=<account id without its leading "u">` | owner, t60 and t62 |
| The link uses the mailbox's current path | t62, "it's the mailbox name" (t65) |
| prev-archive, `current` and `fh:archive` follow RFC 5005 archived feeds, with relative hrefs | prompt, "prev-archive pointing to initial-archive.xml" (t38) |
| Archive name `archive-<ISO year>w<two-digit ISO week>.xml`, e.g. `archive-2026w05.xml` | prompt's name; two digits: session's pick (t39) |
| Feed and entry ids come from the Fastmail mailbox id and email id | session's pick (t42) |
| A feed's title is its mailbox path, e.g. `Lists/Go` | session's pick (t71) |
| Output path: one directory per path segment of the mailbox; `/` and a leading `.` in a name become `_` | prompt, "mirroring selected mailboxes"; replacement: session's pick (t67) |
| On the page, siblings follow Fastmail's sortOrder, then name | session's pick (t66) |
| Token from `FASTMAIL_TOKEN`; output dir, data dir, JMAP session URL and listen address are flags | session's pick (t36) |
| `serve` listens on 127.0.0.1 by default | t3 (t37) |

#### Shared contracts

The stories and the prune black-box test share these (t72, session's
pick: the prune test writes them).

- Event log `<data dir>/events.jsonl`. Each line is a JSON array of the
  events stored in one write. Every event has `type`, `at` (UTC, RFC
  3339) and the fields below.
  - `MailboxTicked {mailbox_id, path}`: `path` is the output path fixed
    at the first save.
  - `MailboxUnticked {mailbox_id}`
  - `EntryPublished {mailbox_id, email_id, document}`: `document` is
    `initial-archive.xml` or `feed.xml`. `at` is when the entry was
    added, and prune reads its age from it.
  - `EntriesArchived {mailbox_id, email_ids, file, prev_archive}`
- Error text on the page: `Fastmail refused the token` when the JMAP
  session is refused with 401, and `Fastmail could not be reached` for a
  connection error, a timeout or a 5xx. The commands print the same text
  to stderr and exit 1.
- File layout: `<output>/<mailbox path>/{initial-archive.xml, feed.xml,
  archive-YYYYwWW.xml}`.

#### Slicing

| Decision | Decided by |
|---|---|
| A slice 0: a new binary that builds, and whose `serve` answers a page Playwright loads | thin-vertical-slice#needs-slice-zero (t44) |
| The feature is cut by part (save, refresh, prune), most wanted first | thin-vertical-slice#one-slice-not-split, case 1 (t45) |
| Save is cut again into seeing the nested mailboxes, then saving a tick | thin-vertical-slice#one-slice-not-split, case 2 (t46) |

Size reason for t46: save uncut is about 1,000 changed lines (JMAP
client and stand-in, page, event log, Atom, files), against about 500.

- Slice 0: wire the service and its browser tests.
- Slice 1, vertical, the walking skeleton: see my Fastmail folders
  nested on the page.
- Slice 2, vertical: publish a folder's unread mail when I tick it.
- Slice 3, vertical: get new unread mail into my feed.
- Slice 4, vertical: keep my feed to this week's mail.

### Open decisions for the user

None. Every question was answered in the session.

---

## Stories

### Run the service and drive its page from a browser test

Slice 0. For whoever runs and develops mailfeed, this shows that the new
Go binary builds and serves a page, and that the Playwright suite drives
that page. It does no mail work.

Out of scope: any Fastmail call, the mailbox list, any file in the
output directory.

Acceptance:
- `go build ./cmd/mailfeed` produces the binary `mailfeed`
- `mailfeed serve` started without a listen flag answers `GET /` on
  127.0.0.1 with 200 and a page titled "mailfeed"
- `npx playwright test` builds and starts the binary, loads that page
  and passes
- `go test ./...` runs and passes

Black-box: the page-load check.

---

### See my Fastmail folders nested on the page

Slice 1, the walking skeleton.

As a Fastmail user running this for myself, I need my Fastmail folders
shown nested with a checkbox each, so that I can see which folders I
could publish.

Out of scope: saving a tick (next story).

Acceptance:

```gherkin
Scenario: the owner's folders are shown nested, each with a checkbox
  Given Fastmail has mailbox "Inbox" with sort order 1
  And Fastmail has mailbox "Lists" with sort order 10
  And Fastmail has mailbox "Go" under "Lists"
  When the owner opens the mailbox page
  Then the page's outermost <ol> holds "Inbox" then "Lists"
  And "Go" is an item of an <ol> inside the "Lists" item
  And every mailbox has an unticked checkbox

Scenario: a refused token is shown on the page
  Given Fastmail refuses the service's token
  When the owner opens the mailbox page
  Then the page says "Fastmail refused the token"
```

- When Fastmail cannot be reached, the page says "Fastmail could not be
  reached"

Black-box: the owner's folders are shown nested, each with a checkbox.

Depends on: Run the service and drive its page from a browser test

---

### Publish a folder's unread mail when I tick it

Slice 2.

As a Fastmail user running this for myself, I need a folder's unread
mail published when I tick it, so that my feed reader starts with what
I have not read.

Out of scope: mail arriving after the save (refresh), pruning.

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Lists"
  And Fastmail has mailbox "Go" under "Lists"

Scenario: ticking a folder publishes its unread mail
  Given unread mail M1 "Go 1.27 released" in "Go"
  When the owner saves the mailbox page with "Go" ticked
  Then output/Lists/Go/initial-archive.xml holds one entry titled "Go 1.27 released"
  And output/Lists/Go/feed.xml holds no entries
  And output/Lists/Go/feed.xml has a prev-archive link to "initial-archive.xml"
  And the reloaded mailbox page shows "Go" ticked

Scenario: a save Fastmail refuses publishes nothing
  Given unread mail M1 "Go 1.27 released" in "Go"
  And Fastmail refuses the service's token
  When the owner saves the mailbox page with "Go" ticked
  Then the page says "Fastmail refused the token"
  And output/Lists/Go does not exist
  And the reloaded mailbox page shows "Go" unticked

Scenario: read mail is not published
  Given unread mail M1 "Go 1.27 released" in "Go"
  And read mail M2 "Old news" in "Go"
  When the owner saves the mailbox page with "Go" ticked
  Then output/Lists/Go/initial-archive.xml holds only "Go 1.27 released"

Scenario: an entry shows the mail and links back to it
  Given Fastmail account "u4a1c2e3f"
  And unread mail M1 in "Go" with id "M2b6e4d8f1c3a5079", thread "T7f3a9c21b4e8d0a1", subject "Go 1.27 released", sender "Ann Example <ann@example.org>" and receivedAt 2026-11-30T08:15:00Z
  When the owner saves the mailbox page with "Go" ticked
  Then M1's entry in output/Lists/Go/initial-archive.xml has title "Go 1.27 released"
  And its author has name "Ann Example" and email "ann@example.org"
  And its link is "https://app.fastmail.com/mail/Lists/Go/T7f3a9c21b4e8d0a1.M2b6e4d8f1c3a5079?u=4a1c2e3f"
  And its updated is 2026-11-30T08:15:00Z

Scenario Outline: an entry's content is the mail's body
  Given unread mail M1 "Go 1.27 released" in "Go" with HTML body <html> and text body "Release notes"
  When the owner saves the mailbox page with "Go" ticked
  Then M1's entry has content of type <type> holding "<content>"

  Examples:
    | html                   | type | content              |
    | "<p>Release notes</p>" | html | <p>Release notes</p> |
    | none                   | text | Release notes        |

Scenario: unticking a folder keeps its files
  Given unread mail M1 "Go 1.27 released" in "Go"
  And the owner has saved the mailbox page with "Go" ticked
  When the owner saves the mailbox page with "Go" unticked
  Then the reloaded mailbox page shows "Go" unticked
  And output/Lists/Go/initial-archive.xml holds "Go 1.27 released"

Scenario: ticking a folder again does not rewrite its initial archive
  Given unread mail M1 "Go 1.27 released" in "Go"
  And the owner has saved the mailbox page with "Go" ticked
  And the owner has saved the mailbox page with "Go" unticked
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  When the owner saves the mailbox page with "Go" ticked
  Then output/Lists/Go/initial-archive.xml holds only "Go 1.27 released"
```

- Ticking a folder with no unread mail writes `initial-archive.xml` with
  no entries, and a `feed.xml` with prev-archive "initial-archive.xml"
- `initial-archive.xml` is marked as an RFC 5005 archive document and
  links `current` to "feed.xml"
- An unticked mailbox gets no `feed.xml`, even when a ticked child sits
  under it: output/Lists holds no `feed.xml`
- A mailbox named "../etc" is written under output/_._etc

Black-box: ticking a folder publishes its unread mail; a save Fastmail
refuses publishes nothing.

Constraints:
- The first save pages through `Email/query` until it has fetched every
  unread mail in the mailbox.
- The save stores its events before it writes `initial-archive.xml`, and
  a save stopped after the store is finished by the next run, which
  fetches the mail by id.

Notes:
- Two Givens set up M1 in different shapes; the entry scenario carries
  the ids that the link is built from.

Depends on: See my Fastmail folders nested on the page

---

### Get new unread mail into my feed

Slice 3.

As a Fastmail user running this for myself, I need new unread mail in
ticked folders added to their feeds when refresh runs, so that my feed
reader shows it without my opening Fastmail.

Out of scope: moving entries out of `feed.xml` (prune).

Acceptance:

```gherkin
Background:
  Given Fastmail has mailbox "Lists"
  And Fastmail has mailbox "Go" under "Lists"
  And unread mail M1 "Go 1.27 released" in "Go"
  And the owner has saved the mailbox page with "Go" ticked

Scenario: refresh publishes new unread mail
  Given unread mail M3 "Go 1.28rc1" arrives in "Go"
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds one entry titled "Go 1.28rc1"
  And output/Lists/Go/initial-archive.xml holds only "Go 1.27 released"

Scenario: mail from a failed refresh is published by the next
  Given unread mail M3 "Go 1.28rc1" arrives in "Go"
  And a refresh failed because Fastmail was unreachable
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds exactly one entry titled "Go 1.28rc1"

Scenario: read mail is not published
  Given read mail M4 "Go survey results" arrives in "Go"
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds no entries

Scenario: mail already published is not added again
  Given unread mail M3 "Go 1.28rc1" arrives in "Go"
  And the owner has run refresh
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds exactly one entry titled "Go 1.28rc1"

Scenario Outline: a published entry stays after its mail changes
  Given unread mail M3 "Go 1.28rc1" arrives in "Go"
  And the owner has run refresh
  And M3 is <change> in Fastmail
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds one entry titled "Go 1.28rc1"

  Examples:
    | change  |
    | read    |
    | deleted |

Scenario: an unticked folder is skipped
  Given the owner has saved the mailbox page with "Go" unticked
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds no entries

Scenario: a folder ticked again resumes
  Given the owner has saved the mailbox page with "Go" unticked
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  And the owner has saved the mailbox page with "Go" ticked
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds one entry titled "Go 1.28rc1"

Scenario: a renamed mailbox keeps its output path
  Given Fastmail account "u4a1c2e3f"
  And "Go" is renamed "Golang" in Fastmail
  And unread mail M3 "Go 1.28rc1" with id "M3a1b2c3d4e5f6071" and thread "T3a1b2c3d4e5f6071" arrives in "Golang"
  When the owner runs refresh
  Then output/Lists/Go/feed.xml holds one entry titled "Go 1.28rc1"
  And that entry's link is "https://app.fastmail.com/mail/Lists/Golang/T3a1b2c3d4e5f6071.M3a1b2c3d4e5f6071?u=4a1c2e3f"
  And output/Lists/Golang does not exist
```

- A refresh with no ticked folder writes nothing and exits 0
- A refresh that Fastmail refuses, or cannot reach, prints "Fastmail
  refused the token" or "Fastmail could not be reached" to stderr, exits
  1 and changes no file

Black-box: refresh publishes new unread mail; mail from a failed refresh
is published by the next.

Constraints:
- A refresh that finds another run holding the data directory exits 1
  without storing or writing anything.
- Refresh stores each `EntryPublished` before writing `feed.xml`, and a
  stored entry missing from `feed.xml` is written on the next run by
  fetching its mail by id.
- Existing entries in `feed.xml` are kept from the file; only newly
  published mail is fetched from Fastmail.

Depends on: Publish a folder's unread mail when I tick it

---

### Keep my feed to this week's mail

Slice 4.

As a Fastmail user running this for myself, I need entries from past
weeks moved out of `feed.xml` into linked weekly archives, so that my
feed reader keeps fetching a small feed.

Out of scope: fetching anything from Fastmail; deleting entries.

Acceptance:

```gherkin
Scenario: two past weeks are chained behind feed.xml
  Given output/Lists/Go/feed.xml has prev-archive "initial-archive.xml"
  And entry E1 "Go 1.14 released" added to it at 2020-03-04T09:00:00Z
  And entry E2 "Go 1.14.1 released" added to it at 2020-03-11T09:00:00Z
  When the owner runs prune
  Then output/Lists/Go/archive-2020w10.xml holds only "Go 1.14 released"
  And archive-2020w10.xml has prev-archive "initial-archive.xml"
  And output/Lists/Go/archive-2020w11.xml holds only "Go 1.14.1 released"
  And archive-2020w11.xml has prev-archive "archive-2020w10.xml"
  And feed.xml has prev-archive "archive-2020w11.xml"
  And feed.xml holds no entries

Scenario: a later prune extends the chain
  Given output/Lists/Go/feed.xml has prev-archive "archive-2020w11.xml"
  And entry E3 "Go 1.14.2 released" added to it at 2020-03-18T09:00:00Z
  When the owner runs prune
  Then output/Lists/Go/archive-2020w12.xml holds only "Go 1.14.2 released"
  And archive-2020w12.xml has prev-archive "archive-2020w11.xml"
  And feed.xml has prev-archive "archive-2020w12.xml"

Scenario Outline: an entry goes to the archive of the ISO week it was added
  Given it is <now>
  And entry "Go 1.28rc1" added to output/Lists/Go/feed.xml at <added>
  When the owner runs prune
  Then "Go 1.28rc1" is in output/Lists/Go/<file>

  Examples:
    | now                  | added                     | file                |
    | 2027-01-04T00:00:00Z | 2027-01-03T23:59:59Z      | archive-2026w53.xml |
    | 2027-01-04T00:00:00Z | 2027-01-04T00:00:00Z      | feed.xml            |
    | 2027-01-10T12:00:00Z | 2027-01-04T00:30:00+02:00 | archive-2026w53.xml |
    | 2027-01-10T12:00:00Z | 2026-12-27T21:00:00-05:00 | archive-2026w53.xml |
    | 2027-01-17T12:00:00Z | 2027-01-05T09:00:00Z      | archive-2027w01.xml |

Scenario: a feed with only this week's entries is left alone
  Given it is 2027-01-06T12:00:00Z
  And entry "Go 1.28rc1" added to output/Lists/Go/feed.xml at 2027-01-05T09:00:00Z
  When the owner runs prune
  Then output/Lists/Go/feed.xml holds "Go 1.28rc1"
  And output/Lists/Go holds no archive file
```

- Every archive file is marked as an RFC 5005 archive document and links
  `current` to "feed.xml"
- The `feed.xml` of an unticked folder is pruned like a ticked one's

Black-box: two past weeks are chained behind feed.xml.

Constraints:
- A prune that finds another run holding the data directory exits 1
  without storing or writing anything.
- Prune stores `EntriesArchived` before writing the archive file, and
  writes `feed.xml` last, so a prune stopped part way is finished by
  the next run.
- An archive file, once written, is never rewritten.

Depends on: Get new unread mail into my feed

---

## Dependencies

Run the service and drive its page from a browser test
→ See my Fastmail folders nested on the page
→ Publish a folder's unread mail when I tick it
→ Get new unread mail into my feed
→ Keep my feed to this week's mail

The stories run one after another, with no parallel lanes. Each one
needs the previous one's wiring, and the last three all edit `feed`'s
write path.
