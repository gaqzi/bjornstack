# mailfeed: read my unread Fastmail folder mail in my feed reader

Every design choice below names who decided it: the owner's answer (by
thread number), the prompt's words, a strategy step as
`<strategy>#<id>`, or "the session's pick" for a builder's choice.

---

## Epic

### Story

As a reader of mail that piles up in Fastmail folders, I need the unread
mail in folders I choose delivered as an Atom feed, so that I can read it
in my feed reader instead of my inbox.

What is true once this ships (owner, t2): every unread message in the
folders the reader has ticked shows up as an entry in a static Atom feed
their reader can subscribe to, with older entries kept in weekly archives.

### Out of scope

- Changing anything in Fastmail: the service only reads mail; it does not
  move messages or mark them read (owner, t1).
- Serving the output dir to the feed reader; the owner publishes it with
  their own web server or sync (owner, t18).
- Any mail account other than one Fastmail account (owner, t18).
- Inline images and attachments in entries (owner, t18).
- Editing or deleting entries once written, other than `prune` moving them
  (owner, t18).

### Assumptions made in the user's absence

None. The owner was present for the whole session.

### Open decisions for the user

None.

---

## Verification

### Entry points

- **The mailbox page**, served by `mailfeed serve` on `127.0.0.1`, driven
  in a browser (prompt: "displays them nested with checkboxes"; owner,
  t17).
- **`mailfeed refresh`** and **`mailfeed prune`**, CLI subcommands run
  from cron, driven by the test suite starting the binary (owner, t9).

### What is observed

- The feed files in the output dir, parsed as XML (t23, because the prompt
  says "Creates initial-archive.xml ... and feed.xml").
- The mailbox page as reloaded in the browser.
- The exit status and stderr of `refresh` and `prune` (t76).

### What is stubbed

- Fastmail only. E2E tests point the service's `--jmap-url` at a local
  fake JMAP server that replays captured responses (t7, the session's
  pick: no test-only code in the binary; the prompt leaves the tool to the
  agent). The fake server is written in TypeScript inside the Playwright
  suite (t21, the session's pick, because of t8; not Go: a second
  toolchain for tests).
- The captured responses are recorded once from a real Fastmail account,
  with private content replaced, and checked in beside the suite.
- The E2E tests never reach Fastmail (prompt: "E2E tests MUST NOT hit
  Fastmail").

### Test languages and harnesses

- E2E: TypeScript with `@playwright/test` (owner, t8; the main language
  is Go, and `@playwright/test` was offered for its official runner).
- Unit: Go with `go test` (t3, because the prompt says "Build a Go
  service" and "Unit tests for the core logic").
- Every scenario is deterministic, so one run of each must pass.

### Time in tests

- Unit tests prove the "which week" and "past week" decisions with "now"
  passed in as data (t4, time-in-tests#how-tests-get-times, case 1).
- E2E tests take messages' ages from captured responses whose
  `receivedAt` dates are years from any run date (2019, 2099), while the
  service reads the real clock (t5, time-in-tests#how-tests-get-times,
  case 2; t25, time-in-tests#fixed-times-far-from-boundaries).
- Nothing in the shipped binary reads a test setting for the current time
  (time-in-tests#controlled-clock-as-collaborator).

### What the reader does with each output next

- **An entry** (in `initial-archive.xml`, `feed.xml` or an archive): the
  reader reads the whole message in their feed reader, and follows the
  link back to the message in Fastmail when they want to act on it
  (owner, t10).
- **A folder's `feed.xml`**: the reader subscribes to it. Their reader
  pages back through older entries by following `prev-archive` links
  (prompt; RFC 5005).

### Feature-level scenarios

These are the definition of done. Each entry point has one success and
one failure scenario. The owner approved the success scenarios (t28) and
chose the failure scenarios for the page (t26) and for prune (t27). The
refresh failure scenario is the highest-ranked failure: losing a message
ranks above wrong content, which ranks above a duplicate.

```gherkin
Scenario: ticking a folder publishes its unread mail
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"
  And unread email "Weekly Go #300" in "Tech", received 2019-03-05T08:00:00Z
  And read email "Weekly Go #299" in "Tech"
  When the reader saves the mailbox page with only "Tech" ticked
  Then Newsletters/Tech/initial-archive.xml holds one entry, titled "Weekly Go #300"
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml has a prev-archive link to "initial-archive.xml"
  And the mailbox page, reloaded, shows "Tech" ticked

Scenario: a failed first fetch leaves the folder unticked
  Given Fastmail mailbox "Tech" under "Newsletters"
  And Fastmail fails when asked for the unread mail in "Tech"
  When the reader saves the mailbox page with only "Tech" ticked
  Then the page shows an error naming "Tech"
  And the mailbox page, reloaded, shows "Tech" unticked
  And the output dir has no Newsletters/Tech directory

Scenario: refresh adds mail that arrived since the last check
  Given "Tech" under "Newsletters" was ticked and saved while it held no unread mail
  And unread email "Weekly Go #301" then arrives in "Tech", received 2019-03-12T08:00:00Z
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"

Scenario: a refresh that failed does not lose mail
  Given "Tech" under "Newsletters" was ticked and saved while it held no unread mail
  And unread email "Weekly Go #301" then arrives in "Tech"
  And a refresh that ended with Fastmail unreachable
  When the reader runs `mailfeed refresh` with Fastmail reachable
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"

Scenario: prune moves past weeks into a weekly archive
  Given "Tech" under "Newsletters" is ticked
  And entry "Weekly Go #301" in Tech's feed.xml, received 2019-03-12T08:00:00Z
  And entry "Weekly Go #302" in Tech's feed.xml, received 2099-06-02T08:00:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w11.xml holds one entry, titled "Weekly Go #301"
  And Newsletters/Tech/archive-2019w11.xml has a prev-archive link to "initial-archive.xml"
  And Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #302"
  And Newsletters/Tech/feed.xml has a prev-archive link to "archive-2019w11.xml"

Scenario: a late entry for an archived week gets an archive of its own
  Given "Tech" under "Newsletters" is ticked
  And Tech's archive-2019w11.xml, with a prev-archive link to "initial-archive.xml"
  And Tech's feed.xml, with a prev-archive link to "archive-2019w11.xml"
  And entry "Weekly Go #303" in Tech's feed.xml, received 2019-03-17T23:59:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w11-2.xml holds one entry, titled "Weekly Go #303"
  And Newsletters/Tech/archive-2019w11-2.xml has a prev-archive link to "archive-2019w11.xml"
  And Newsletters/Tech/archive-2019w11.xml is unchanged
  And Newsletters/Tech/feed.xml has a prev-archive link to "archive-2019w11-2.xml"
```

---

## Design

### Domain rules decided by the owner

| Decision | Who decided |
|---|---|
| `refresh` and `prune` are CLI subcommands run from cron | owner, t9 |
| An entry carries the whole message, with a link back to Fastmail; no inline images or attachments | owner, t10, t18 |
| An entry's time is the message's `receivedAt` (UTC) | owner, t11 |
| Entries do not keep the sender's `Date` offset (utc-computation#keep-offset-people-read was asked) | owner, t12 |
| `prune` cuts at the start of the current ISO week: `feed.xml` holds only this week's entries, and each earlier week with entries gets one archive; an archive never changes once written | owner, t13 |
| Each checkbox selects only its own mailbox; ticking a parent does not include its children | owner, t14 |
| Unticking stops refreshing a mailbox and keeps its files | owner, t15 (a) |
| Re-ticking continues where it stopped; it is not a first save and writes no new `initial-archive.xml` | owner, t15 (c) |
| Only unread messages enter a feed; a message read before the refresh that would have found it never enters | owner, t16 |
| The page listens on `127.0.0.1` only and has no login | owner, t17 |
| A first save whose fetch fails stores nothing, leaves the box unticked and shows an error on the page | owner, t26 |
| An entry for a week that already has an archive goes into a new archive `archive-<year>w<week>-2.xml` (then `-3`, …), chained in as the newest | owner, t27 |
| A message is handled once a stored event names its mailbox and message id; a message moved into a second ticked folder appears in both feeds | owner, t60 (a) |
| A renamed or moved ticked mailbox keeps writing to its original directory | owner, t66 (a) |
| `prune` covers every folder with a `feed.xml`, ticked or not | owner, t77 (a) |

### Architecture

#### Which business capabilities the system owns

- t29: `selection` records which mailboxes the reader follows
  (domain-first-packaging#identify-domains; name: owner, t57).
- t30: `feed` writes the feed documents and their archive chain
  (domain-first-packaging#identify-domains; name: owner, t58).
- t31: `mail` reads mailboxes and messages from Fastmail over JMAP and
  passes out the service's own types, never JMAP's
  (domain-first-packaging#wrap-external-at-boundary; name: owner, t59).
- t32: the `serve`, `refresh` and `prune` commands live in a coordinating
  package, `cmd/mailfeed`, which imports all three capabilities. The
  capabilities never import each other
  (domain-first-packaging#no-sibling-domain-imports).
- Exports (domain-first-packaging#exports-extend-package-name):
  - t67: `selection.Ticked`, the set of ticked mailboxes.
  - t68: `feed.Document`, one Atom file.
  - t69: `feed.Entry`, one entry.
  - t70: `mail.Mailbox`.
  - t71: `mail.Message`.

#### Which steps decide on data, kept apart from steps that call outside systems

- t33: Building the nested mailbox tree from Fastmail's flat list is a
  pure function (compute-or-coordinate#logic-apart-from-collaborators).
- t34: Choosing which unread messages are new is a pure function: given
  the unread ids in a mailbox and the ids already handled, it returns the
  new ones (compute-or-coordinate#logic-apart-from-collaborators).
- t35: Rendering an Atom document from its entries and links is a pure
  function (compute-or-coordinate#logic-apart-from-collaborators).
- t36: Grouping entries into weekly archives, naming them (including the
  `-2` suffix) and linking the chain is a pure function given the
  entries, the existing archive names and "now"
  (compute-or-coordinate#logic-apart-from-collaborators).
- t37: Each command reads the clock once and passes that instant on
  (time-in-tests#clock-in-coordination-only).
- t38: Each coordinator receives its Fastmail client, event store, file
  writer and clock already set up
  (testing__unit#collaborators-received-set-up).

#### Which one part owns each piece of shared data

- t39: `feed` is the only writer of files in the output dir. A first
  save, `refresh` and `prune` write through it
  (boundary-communication#single-owner).
- t40: `selection` owns the ticked state. `refresh` only reads it
  (boundary-communication#single-owner).
- t75: Stored events identify a mailbox by its Fastmail id and record its
  directory once, at first save (owner, t66).

#### What happens if a run stops between acting on an input and recording that it did

- t41: Every run records what it decided as events appended to a JSON
  Lines file (design-for-replay#state-as-only-record). Each line holds the
  events of one write and is synced before anything acts on it. A cut-off
  last line is ignored on reading.
- t42: The event file and other state live in a `--state` dir apart from
  the `--out` dir, because t18 says the owner publishes the output dir.
- Inputs live in Fastmail, a system the service does not own. The service
  changes nothing there (owner, t1). What marks a message handled is the
  stored event naming its mailbox and message id (owner, t60). This is
  decided under design-for-replay#act-only-after-stored and
  design-for-replay#outside-effect-once-per-event, with
  design-for-replay's "Relying on another system" section as context.
- No copy (owner, t61): events hold the message's id, mailbox id,
  `receivedAt` and which file it went into, never the message's content.
  Fastmail is the source of truth.
- The order in each run (design-for-replay#act-only-after-stored):
  - t43: A first save fetches the unread mail before storing anything, so
    a failed fetch stores nothing (because t26).
  - t44: Every run stores its events before writing any file.
  - t45: After storing, a first save writes `initial-archive.xml`.
  - t46: A first save then writes `feed.xml`.
  - t47: After storing, `refresh` writes `feed.xml`.
  - t48: After storing, `prune` writes its new archive files before
    rewriting `feed.xml`. The runner-up, `feed.xml` first, was rejected
    because a stop would lose entries.
  - No acknowledgement step: nothing is marked in Fastmail (owner, t1;
    t60).
- t49: A run that starts after a stop writes the files that stored
  events name, deciding nothing again
  (design-for-replay#outside-effect-once-per-event). It fetches a
  message again by its id when it needs the content (no copy, t61).
- t79: `prune` takes the entries it moves from `feed.xml` and calls
  Fastmail only to finish a file that a stopped run left unwritten (the
  session's pick: prune works while Fastmail is down).
- Losses the owner accepted, in their own words:
  - (a) A message deleted in or moved out of Fastmail is missing from a
    rebuild (t62): "Yes, I accept that. If I deleted or moved it, I don't
    need it back in a rebuilt feed."
  - (b) Messages Fastmail removes on its own (t63): "Not in the folders
    I'd tick. I have no auto-purge or delete-after-N-days rules there. If
    that ever changes, I accept the same loss as t62."
  - (c) A message gone before a stopped run fetches it again is never
    written (t64): "Yes, I accept that. A message gone that fast isn't
    one I needed in the feed."

#### Which clock and zone decides the date a time falls on

- t6: The ISO week an entry falls in is computed in UTC
  (utc-computation#utc-unless-one-zone-matters). The prompt names no
  result read against one person's or one place's clock.
- Every instant is converted to UTC where it enters the code
  (utc-computation#convert-to-utc-on-entry).
- No offset is kept beside `receivedAt` (owner, t12).

#### Other technical choices

- t19: `serve`, `refresh` and `prune` are subcommands of one binary
  (because t9).
- t20: The binary is named `mailfeed` (the session's pick: short, says
  what it does).
- t22: Week numbers in archive names are zero-padded to two digits, as
  in `archive-2019w03.xml` (the session's pick: sorts like ISO 8601
  weeks).
- t24: `prev-archive` links are relative hrefs (because the prompt says
  "prev-archive pointing to initial-archive.xml").
- t50: A save, `refresh` and `prune` each hold a lock file in the state
  dir while they run (the session's pick: cron runs can overlap).
- t51: Each mailbox name becomes a directory name, with characters that
  are unsafe in paths or URLs percent-encoded (the session's pick: keeps
  subscription URLs valid).
- t52: Archive documents carry RFC 5005's `<fh:archive/>` marker (the
  session's pick: RFC 5005 marks archives so).
- t53: The Fastmail API token is read from `MAILFEED_FASTMAIL_TOKEN` (the
  session's pick: keeps secrets out of flags).
- t72: The link to a message in Fastmail comes from a `--message-url`
  template with `{emailId}` and `{mailboxId}` placeholders (owner, t65;
  the flag form is the session's pick: settings as flags).
- t73: Every subcommand takes `--out` and `--state` for the output and
  state dirs (the session's pick: same flags everywhere).
- t74: The JMAP session URL is a `--jmap-url` flag defaulting to
  Fastmail's (because t7).
- t76: `refresh` and `prune` exit non-zero and write the failure to
  stderr when they cannot finish (the session's pick: cron reports
  failing jobs).

#### First-slice decisions

- t54: There is a slice 0, because the project is a new service and so a
  deploy path the codebase has never run
  (thin-vertical-slice#needs-slice-zero).
- t55: The work is split by trigger into three vertical parts: first
  save, `refresh` and `prune`, with first save first
  (thin-vertical-slice#one-slice-not-split, case 1).
- t56: First save is cut again, by what the reader does, into saving
  ticks and publishing the unread mail
  (thin-vertical-slice#one-slice-not-split, case 2).
- Size reason for t56: done as one change, first save is about 900
  changed lines (JMAP client, tree page, event store, fake JMAP server,
  two feed files and their tests), against a limit of about 500.
- Within the `refresh` part, the entry's content, the refresh rule, and
  untick, re-tick and rename are separate stories, each with its own
  rule.
- Slice marks: story 0 is slice 0. Stories 1 to 6 are vertical slices.
- No owner decision breaks a thin-vertical-slice step.

#### Collisions between parallel stories

- Each story declares the event kinds it adds in its own file under the
  package that decides them, so stories 5 and 6 do not edit the same
  event list.
- Stories 3 and 4 both change how `mail` fetches messages by id, so they
  run in sequence.

---

## Stories

### 0. Start the mailfeed service and see its page from a browser test

Slice 0. This proves that the new Go service builds, serves on
`127.0.0.1`, and can be driven by the TypeScript Playwright suite. Slice 1
needs it.

Acceptance:
- `mailfeed serve` answers `GET /` on `127.0.0.1` with a page headed
  "mailfeed".
- The Playwright suite starts `mailfeed serve`, opens its page and sees
  the heading "mailfeed".
- The README names the one command that runs the Playwright suite.

Black-box: the page-opens check.

### 1. Tick the Fastmail folders I want followed

Slice 1, the walking skeleton.

As a reader of mail that piles up in Fastmail folders, I need to tick
folders in a nested list of my mailboxes, so that only the folders I
choose become feeds.

Out of scope: writing any feed file on save (story 2).

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Inbox"
  And Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"

Scenario: the mailbox page nests folders as Fastmail does
  When the reader opens the mailbox page
  Then the top-level ol holds "Inbox" and "Newsletters", each with a checkbox
  And the "Tech" checkbox sits in an ol inside the list item of "Newsletters"
  And no checkbox is ticked

Scenario: a saved tick is shown when the page is opened again
  When the reader saves the mailbox page with only "Tech" ticked
  Then the mailbox page, reloaded, shows "Tech" ticked
  And the reloaded page shows "Newsletters" unticked

Scenario: a tick survives a restart of the service
  Given "Tech" was saved ticked before the service restarted
  When the reader opens the mailbox page
  Then the page shows "Tech" ticked

Scenario: a saved untick is shown
  Given "Tech" was saved ticked
  When the reader saves the mailbox page with nothing ticked
  Then the mailbox page, reloaded, shows "Tech" unticked

Scenario: Fastmail cannot be reached when the page opens
  Given Fastmail is unreachable
  When the reader opens the mailbox page
  Then the page shows "Fastmail could not be reached"
```

Black-box: a saved tick is shown when the page is opened again.

Constraints:
- `mailfeed serve` listens on `127.0.0.1` only and the page has no login.

Depends on: Start the mailfeed service and see its page from a browser
test.

### 2. Publish a folder's unread mail when I first tick it

As a reader of mail that piles up in Fastmail folders, I need the unread
mail already in a folder published when I first tick it, so that my feed
reader starts with everything I haven't read there.

Out of scope: mail that arrives after the save (story 4); entry content
beyond the title (story 3).

Acceptance: the epic's scenarios "ticking a folder publishes its unread
mail" and "a failed first fetch leaves the folder unticked", and:

```gherkin
Background:
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"

Scenario: a folder with no unread mail starts with empty documents
  When the reader saves the mailbox page with only "Tech" ticked
  Then Newsletters/Tech/initial-archive.xml holds no entries
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml has a prev-archive link to "initial-archive.xml"

Scenario: ticking a child publishes nothing for its parent
  Given unread email "Go Weekly digest" in "Newsletters"
  When the reader saves the mailbox page with only "Tech" ticked
  Then the output dir has no Newsletters/feed.xml
  And the output dir has no Newsletters/initial-archive.xml

Scenario: saving again keeps the first archive
  Given "Tech" was saved ticked while it held unread email "Weekly Go #300"
  And unread email "Weekly Go #301" then arrives in "Tech"
  When the reader saves the mailbox page with only "Tech" ticked
  Then Newsletters/Tech/initial-archive.xml holds one entry, titled "Weekly Go #300"
  And Newsletters/Tech/feed.xml holds no entries

Scenario Outline: a mailbox's directory mirrors its path in Fastmail
  Given a Fastmail mailbox at path <path>
  When the reader saves the mailbox page with only that mailbox ticked
  Then the output dir holds <directory>/feed.xml

  Examples:
    | path                     | directory         |
    | "Newsletters" > "Tech"   | Newsletters/Tech  |
    | "Inbox"                  | Inbox             |
    | "Lists" > "Old/2019"     | Lists/Old%2F2019  |
    | "Lists" > "C# news"      | Lists/C%23%20news |
```

Black-box: the epic's two page scenarios; no others.

Depends on: Tick the Fastmail folders I want followed.

### 3. Read the whole message in my feed reader

As a reader of mail that piles up in Fastmail folders, I need each entry
to carry the whole message, so that I can read it without opening
Fastmail.

Out of scope: inline images and attachments.

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Tech"

Scenario Outline: an entry carries the message
  Given unread email "Weekly Go #300" in "Tech", from "Go Weekly <hi@golangweekly.com>", received 2019-03-05T08:00:00Z, with <body>
  When the reader saves the mailbox page with only "Tech" ticked
  Then Tech/initial-archive.xml's entry has title "Weekly Go #300"
  And the entry has author name "Go Weekly"
  And the entry has author email "hi@golangweekly.com"
  And the entry has updated 2019-03-05T08:00:00Z
  And the entry has content of type <type> holding <content>

  Examples:
    | body                                           | type | content        |
    | HTML body "<p>Hello</p>" and text body "Hello" | html | "<p>Hello</p>" |
    | only text body "Hello"                         | text | "Hello"        |

Scenario Outline: an entry links to the message in Fastmail
  Given the service links messages as <template>
  And unread email "Weekly Go #300" with id "Mf3a9" in "Tech", whose mailbox id is "mbT1"
  When the reader saves the mailbox page with only "Tech" ticked
  Then Tech/initial-archive.xml's entry links to <link>

  Examples:
    | template                                     | link                               |
    | "https://mail.example/m/{emailId}"           | "https://mail.example/m/Mf3a9"     |
    | "https://mail.example/{mailboxId}/{emailId}" | "https://mail.example/mbT1/Mf3a9"  |
```

Black-box: the HTML-body row of "an entry carries the message".

Depends on: Publish a folder's unread mail when I first tick it.

Notes:
- Entries that `refresh` adds (story 4) use the same entry rendering.

### 4. Add mail that arrived since the last check to a followed folder's feed

As a reader of mail that piles up in Fastmail folders, I need
`mailfeed refresh` to add each new unread message in my ticked folders to
their feed, so that my feed reader keeps up as mail arrives.

Out of scope: unticked and renamed folders (story 5); moving entries out
of `feed.xml` (story 6).

Acceptance: the epic's scenarios "refresh adds mail that arrived since the
last check" and "a refresh that failed does not lose mail", and:

```gherkin
Background:
  Given Fastmail mailbox "Tech" under "Newsletters"
  And "Tech" was ticked and saved while it held no unread mail

Scenario: a message already in the feed is not added again
  Given unread email "Weekly Go #301" arrived in "Tech" and was added by a refresh
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"

Scenario: a message read before the refresh is left out
  Given email "Weekly Go #301" arrived in "Tech" and was read
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds no entries

Scenario: a message moved into a second ticked folder appears in both feeds
  Given Fastmail mailbox "Go", ticked and saved
  And unread email "Weekly Go #301" in "Tech" was added to Tech's feed by a refresh
  And "Weekly Go #301" then moved to "Go", still unread
  When the reader runs `mailfeed refresh`
  Then Go/feed.xml holds one entry, titled "Weekly Go #301"
  And Newsletters/Tech/feed.xml still holds one entry, titled "Weekly Go #301"

Scenario: a message deleted before its entry was written is skipped
  Given a refresh that stopped after recording "Weekly Go #301" and before writing Tech's feed.xml
  And "Weekly Go #301" then deleted from Fastmail
  When the reader runs `mailfeed refresh`
  Then the refresh exits with status 0
  And Newsletters/Tech/feed.xml holds no entries
```

Black-box: the epic's two refresh scenarios; no others.

Depends on: Read the whole message in my feed reader.

### 5. Keep a folder's feed where I subscribed when I untick, re-tick or rename it

As a reader of mail that piles up in Fastmail folders, I need a folder's
feed to stay where my feed reader subscribed to it, so that pausing or
renaming the folder never breaks or restarts my subscription.

Out of scope: deleting a folder's files (owner, t15).

Acceptance:

```gherkin
Background:
  Given Fastmail mailbox "Tech" under "Newsletters"
  And "Tech" was ticked and saved while it held unread email "Weekly Go #300"

Scenario: unticking keeps the folder's files
  When the reader saves the mailbox page with nothing ticked
  Then Newsletters/Tech/initial-archive.xml still holds one entry, titled "Weekly Go #300"
  And the output dir still holds Newsletters/Tech/feed.xml

Scenario: an unticked folder is not refreshed
  Given "Tech" then saved unticked
  And unread email "Weekly Go #301" then arrives in "Tech"
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds no entries

Scenario: a re-ticked folder catches up at the next refresh
  Given "Tech" then saved unticked
  And unread email "Weekly Go #301" then arrives in "Tech"
  And "Tech" then saved ticked again
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"
  And Newsletters/Tech/initial-archive.xml holds one entry, titled "Weekly Go #300"

Scenario: a renamed folder keeps its directory
  Given "Tech" then renamed "Golang" in Fastmail
  And unread email "Weekly Go #301" then arrives in "Golang"
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"
  And the output dir has no Newsletters/Golang directory
```

Black-box: none.

Depends on: Add mail that arrived since the last check to a followed
folder's feed.

### 6. Roll each folder's feed over into weekly archives

As a reader of mail that piles up in Fastmail folders, I need
`mailfeed prune` to move entries from past ISO weeks into weekly archives,
so that `feed.xml` holds only the current week while my reader can still
page back through older mail.

Out of scope: changing an archive once it is written (owner, t13, t27).

Acceptance: the epic's scenarios "prune moves past weeks into a weekly
archive" and "a late entry for an archived week gets an archive of its
own", and:

```gherkin
Background:
  Given Fastmail mailbox "Tech" under "Newsletters"
  And "Tech" is ticked

Scenario: two past weeks become two chained archives
  Given entry "Weekly Go #300" in Tech's feed.xml, received 2019-03-05T08:00:00Z
  And entry "Weekly Go #301" in Tech's feed.xml, received 2019-03-12T08:00:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w10.xml holds one entry, titled "Weekly Go #300"
  And Newsletters/Tech/archive-2019w10.xml has a prev-archive link to "initial-archive.xml"
  And Newsletters/Tech/archive-2019w11.xml holds one entry, titled "Weekly Go #301"
  And Newsletters/Tech/archive-2019w11.xml has a prev-archive link to "archive-2019w10.xml"
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml has a prev-archive link to "archive-2019w11.xml"

Scenario: a prune with nothing from past weeks writes no archive
  Given entry "Weekly Go #302" in Tech's feed.xml, received 2099-06-02T08:00:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech holds no archive file
  And Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #302"
  And Newsletters/Tech/feed.xml has a prev-archive link to "initial-archive.xml"

Scenario: an unticked folder's feed is still rolled over
  Given "Tech" then saved unticked
  And entry "Weekly Go #301" in Tech's feed.xml, received 2019-03-12T08:00:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w11.xml holds one entry, titled "Weekly Go #301"

Scenario Outline: the ISO week an entry falls in decides where it goes
  Given it is <now>
  And an entry in Tech's feed.xml, received <received>
  And Tech's existing archives are <existing>
  When the reader runs `mailfeed prune`
  Then the entry is in <file>

  Examples:
    | now                  | received                  | existing                                 | file                  |
    | 2026-12-07T00:00:00Z | 2026-12-06T23:59:59Z      | none                                     | archive-2026w49.xml   |
    | 2026-12-07T00:00:00Z | 2026-12-07T00:00:00Z      | none                                     | feed.xml              |
    | 2026-12-08T12:00:00Z | 2026-12-07T00:30:00+02:00 | none                                     | archive-2026w49.xml   |
    | 2026-12-08T12:00:00Z | 2026-12-06T21:00:00-05:00 | none                                     | feed.xml              |
    | 2021-01-04T12:00:00Z | 2021-01-03T12:00:00Z      | none                                     | archive-2020w53.xml   |
    | 2025-01-06T12:00:00Z | 2024-12-30T12:00:00Z      | none                                     | archive-2025w01.xml   |
    | 2019-03-19T12:00:00Z | 2019-03-17T23:59:00Z      | archive-2019w11.xml, archive-2019w11-2.xml | archive-2019w11-3.xml |
```

Black-box: the epic's two prune scenarios; no rows of the outline, since
"now" is passed in there.

Depends on: Add mail that arrived since the last check to a followed
folder's feed.

---

## Dependencies

- Start the mailfeed service and see its page from a browser test
  → Tick the Fastmail folders I want followed
  → Publish a folder's unread mail when I first tick it
  → Read the whole message in my feed reader
  → Add mail that arrived since the last check to a followed folder's feed.
- After that story, two can run in parallel:
  - Keep a folder's feed where I subscribed when I untick, re-tick or
    rename it.
  - Roll each folder's feed over into weekly archives.
- Shared resources for that pair are settled in the design under
  "Collisions between parallel stories".
