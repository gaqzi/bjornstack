# mailfeed: Fastmail mailboxes as Atom feeds

## Epic

As a Fastmail user who reads in a feed reader, I need the unread mail of
mailboxes I pick published as an Atom feed, so that I read it alongside my
other feeds. *(owner, t1–t3)*

What is true after this ships *(owner, t5)*: the unread mail from the
mailboxes I select shows up in my feed reader and stays current through
refresh and prune.

Out of scope *(owner, t4)*:
- Mail providers other than Fastmail.
- Sending, replying to or composing mail.
- Displaying the feeds: mailfeed writes and serves feed files; reading them
  is the feed reader's job.

Assumptions made in the user's absence: none (the owner was present).

Open decisions for the user: none.

### Verification

Each line gives the decision and its source in brackets.

- Entry points: the service's mailbox page in a browser, with Save,
  Refresh and Prune buttons; each button is a POST endpoint that cron can
  also call with curl. *(t6 call: prompt "displays them nested with
  checkboxes in <ol> elements", "E2E tests with Playwright"; t15 owner)*
- Observed state: the files written in the output dir *(t9 call: prompt
  "Creates folder structure in output dir")*, the same files served under
  `/feeds/` *(t17 owner)*, and the checkboxes on the page after a reload
  *(t10 call: prompt "Saves checkbox state")*.
- Stubbed: Fastmail's JMAP API, and nothing else *(t7 call: prompt "E2E
  tests MUST NOT hit Fastmail"; testing__black-box-integration#real-inside-stub-outside)*.
- Stub mechanism: a fake JMAP server that the test starts, serving captured
  JMAP responses. mailfeed reaches it through its JMAP session URL setting,
  so the shipped binary has no test-only code. *(t8 call: the session's pick)*
  The responses are captured once from a real Fastmail account, and personal
  data is replaced before they are committed.
- Each E2E test starts its own mailfeed with its own output dir and state
  dir *(testing__black-box-integration#scope-data-per-test)*.
- E2E tests are written in TypeScript with `@playwright/test` *(t14 owner)*.
- Unit tests are written in Go with the standard `testing` package *(t11
  call: prompt "Build a Go service", "Unit tests for the core logic")*.
- Time, unit tests: every decision that depends on "now" (prune age,
  archive week) is tested with "now" passed in as data *(t12 call:
  time-in-tests#how-tests-get-times case 1)*.
- Time, E2E tests: mail is dated years before any run date, and the tests
  use the real clock *(t13 call: time-in-tests#how-tests-get-times case 2,
  time-in-tests#fixed-times-far-from-boundaries)*. No E2E assertion depends
  on today's date.
- Each E2E scenario runs once; all inputs are fixed, so the result is
  deterministic.
- What the Fastmail user does next with each feed entry: reads the email's
  full HTML body in the feed reader, and follows the entry's link to open
  the message in Fastmail's web app *(t16 owner)*.
- What the Fastmail user does with feed.xml: subscribes to it in their
  reader at its `/feeds/` URL *(t17 owner)*.
- Unhappy path: a new unread email that falls into the gap between checks
  *(t18 owner, picked from the top two by blast radius:
  testing__black-box-integration#one-happy-one-unhappy)*.

```gherkin
Scenario: a ticked mailbox's unread mail is published
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And unread email "Weekly digest #12" received 2019-03-04 in Newsletters
  When the Fastmail user saves the mailbox page with Newsletters ticked
  Then Inbox/Newsletters/initial-archive.xml has one entry titled "Weekly digest #12"
  And Inbox/Newsletters/feed.xml has no entries
  And Inbox/Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And /feeds/Inbox/Newsletters/feed.xml serves that feed.xml

Scenario: an email that lands in a followed mailbox after the last check is published
  Given Newsletters was saved ticked while it held no unread email
  And unread email "Late arrival" received 2019-05-06 was then moved into Newsletters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has one entry titled "Late arrival"
```

Both scenarios approved by the owner *(t63)*. The second one uses a
received time from before the save on purpose: a refresh that looks for
"received after the last check" fails it.

### Architecture

Each line gives the decision and its source in brackets.

**Capabilities and packages**

- `watchlist`: which mailboxes the Fastmail user follows *(t19 call:
  domain-first-packaging#identify-domains, from the prompt's job "Saves
  checkbox state"; name: owner, t50)*.
- `feed`: the feed files and their archive chain *(t20 call:
  domain-first-packaging#identify-domains, from the prompt's jobs
  "Creates initial-archive.xml … and feed.xml", "refresh", "prune";
  name: owner, t51)*.
- `fastmail`: reading mail from Fastmail over JMAP *(t21 call:
  domain-first-packaging#identify-domains, from "Connects to Fastmail via
  JMAP"; name: t22 call, the prompt uses "Fastmail" every time,
  domain-first-packaging#name-for-domain)*.
- Exports: `watchlist.Mailbox`, `feed.Entry`, `feed.Document`,
  `fastmail.Client`, `fastmail.Email`, `fastmail.Mailbox`
  *(t75 call: domain-first-packaging#exports-extend-package-name)*.
- The page, the POST endpoints and feed serving live in a coordinating
  layer, the `mailfeed` binary's main package. It imports the three
  capabilities, and they never import each other *(t23 call:
  domain-first-packaging#no-sibling-domain-imports)*.
- No JMAP type appears outside `fastmail` *(t24 call:
  domain-first-packaging#wrap-external-at-boundary)*.
- The binary is called `mailfeed` *(t46 call: the session's pick)*.

**Computation apart from coordination**

- These are pure functions with "now" and their data passed in: nesting
  the mailbox list, choosing which emails a refresh publishes, building Atom
  documents, and splitting a prune into kept entries, moved entries, the
  archive name and the new links *(t25 call:
  compute-or-coordinate#logic-apart-from-collaborators)*.
- Coordinators receive the Fastmail client, the event store, the file
  writer and the clock already set up *(t26 call:
  testing__unit#collaborators-received-set-up)*.
- The clock is read once per save, refresh or prune and passed on
  *(time-in-tests#clock-in-coordination-only)*.

**Shared data and its owners**

- The selection, meaning which mailboxes are followed, is owned by
  `watchlist`. Save changes it and refresh only reads it *(t27 call:
  boundary-communication#single-owner)*.
- The content of every feed file is owned by `feed`. Save, refresh and
  prune change it only through `feed` *(t28 call:
  boundary-communication#single-owner)*.
- Refresh and prune runs happen one at a time, and a run that arrives
  while another is going waits for it *(t34 call: the session's pick)*.

**Replay**

- Events are stored in one JSON Lines file in a state dir outside the
  output dir. The output dir is served, so the state dir must not be in it
  *(t29 call: tenets/design-for-replay.md, "Small systems too")*.
  The rule has no id for this section.
- The events record decisions: mailbox followed, mailbox unfollowed,
  emails published (mailbox id plus email ids), and feed pruned (mailbox,
  archive name, moved email ids).
- Order, step 1: a save, refresh or prune first stores its event, synced
  to disk *(t30 call: design-for-replay#act-only-after-stored)*.
- Order, step 2: after the store, the run writes any archive file it
  creates *(t31 call: design-for-replay#act-only-after-stored)*.
- Order, step 3: next, the run writes feed.xml by replacing the whole file
  *(t32 call: the session's pick)*.
- Acknowledgement: mailfeed changes nothing in Fastmail. An email is
  handled once its id is in a stored event *(owner, t52;
  design-for-replay#act-only-after-stored,
  design-for-replay#outside-effect-once-per-event)*. So there is no
  acknowledgement step after step 3. The stored event comes before every
  write.
- No copy: events hold email ids, never email content. A rebuild fetches
  each email again by id *(owner, t53)*. A stop after the store is
  redone on the next start: the projector finds the stored event, fetches
  the emails by id and writes the files, deciding nothing again.
- A projector writes the feed files from stored events and records the
  last event it applied *(t33 call: design-for-replay#state-only-from-projectors)*.
- Losses accepted: there are no auto-purge or retention rules on these
  mailboxes; "if an email is gone from Fastmail, it can drop out of a
  rebuilt feed" *(owner, t54)*.

**Clock and zone**

- Dates and ISO weeks are computed in UTC *(t35 call:
  utc-computation#utc-unless-one-zone-matters)*.
- An entry's `updated` is the time Fastmail received the email, in UTC
  *(owner, t55)*. The sender's offset is not kept *(owner, t56;
  utc-computation#keep-offset-people-read)*.
- The Go unit tests for week naming use moments east and west of UTC
  *(utc-computation#test-east-and-west)*, and the Go test suite also runs
  with the machine zone set east and west of UTC
  *(utc-computation#run-tests-in-other-zones)*.

**Feed shape**

- prev-archive hrefs are relative file names *(t39 call: prompt
  "prev-archive pointing to initial-archive.xml")*.
- Archive files, including initial-archive.xml, carry the RFC 5005
  `fh:archive` marker and a `rel="current"` link to `feed.xml`
  *(t40 call: the session's pick)*.
- Each entry's content is the email's HTML body, and its alternate link
  opens the message in Fastmail *(t41 call: t16)*.
- The link has the form
  `https://app.fastmail.com/mail/<mailbox path>/<threadId>.<emailId>?u=<account id without its leading "u">`.
  The mailbox path is the full path with levels separated by `/`
  *(owner, t62, t65, t66)*. It uses the mailbox's path at the time the
  entry is published *(t69 call: t65)*.
- The entry title is the email's subject, and its author is the sender
  *(t78 call: the session's pick)*.
- The entry id is `urn:jmap:<accountId>:<emailId>` *(t77 call: the
  session's pick)*.
- The feed title is the mailbox path *(t80 call: the session's pick)*.
- Entries in each file are ordered newest `updated` first *(t71 call:
  the session's pick)*.
- Archive names use a two-digit week: `archive-2027w01.xml` *(t73 call:
  the session's pick)*.

**Rules from the prompt and the owner**

- The first save that ticks a mailbox fetches all of its unread emails into
  initial-archive.xml. A later save does not *(prompt "on first save for
  a folder, fetches all unread emails")*.
- A refresh publishes the unread emails in each followed mailbox whose ids
  are not in a stored event yet. Read emails are never published *(owner,
  t58; gap-free per t18)*.
- An unticked mailbox is skipped by refresh, and its files stay and are
  still served. Ticking it again is not a first save *(owner, t59)*.
- A renamed or moved mailbox keeps the directory path it had at its first
  save *(owner, t60)*.
- A prune moves entries older than one week. An entry exactly one week old
  stays *(t72 call: prompt "older than 1 week")*.
- A prune names its archive for the ISO week the prune runs in *(t36
  call: prompt "feed.xml always points to the current week")*.
- A second prune in the same week adds its entries to that week's
  archive *(t37 call: same source; not refusing: a daily cron would fail)*.
- A prune that moves nothing still creates the current week's archive
  *(t38 call: same source)*.
- A prune covers every mailbox that has a feed.xml, followed or not *(t74
  call: same source)*.

**Wiring**

- Feeds are served read-only at `/feeds/<mailbox path>/<file>` *(t42
  call: t17)*.
- Characters in mailbox names that aren't safe in a file name are
  percent-encoded in both the directory and the URL *(t43 call: the
  session's pick)*.
- There is no auth in mailfeed. It listens on a configured address behind
  the owner's VPN *(owner, t61)*.
- The Fastmail API token is read from the `FASTMAIL_TOKEN` env var *(t44
  call: the session's pick)*.
- The JMAP session URL is a setting with the default
  `https://api.fastmail.com/jmap/session` *(t45 call: t8)*.
- The other settings are command-line flags: `-listen`, `-output`,
  `-state` and `-jmap-session-url` *(t67 call: the session's pick)*.
- Routes: `GET /` (the mailbox page), `POST /save`, `POST /refresh`,
  `POST /prune` *(t81 call: the session's pick)*.
- Each POST answers 303 back to `/` *(t70 call: the session's pick)*.
- Mailboxes are listed in Fastmail's `sortOrder`, with ties broken by name
  *(t68 call: the session's pick)*.
- When Fastmail fails (it can't be reached, answers 5xx, or refuses the
  token), the run stores nothing and writes nothing. The POST answers 502,
  and the page names the failure. There is no automatic retry: the next
  press or cron call is the retry *(t76 call: the session's pick)*.

**Slicing**

- There is a slice 0: mailfeed is a new service, a deploy path the codebase
  has never run *(t47 call: thin-vertical-slice#needs-slice-zero)*.
- The feature is cut by trigger: save, refresh and prune each get their own
  vertical slice, with save first *(t48 call:
  thin-vertical-slice#one-slice-not-split case 1)*.
- The save slice is cut by what the user does: first seeing the nested
  list, then saving ticked boxes to publish *(t49 call:
  thin-vertical-slice#one-slice-not-split case 2)*.
  Size reason: uncut, save comes to about 900 changed lines (JMAP client,
  fake JMAP server, page, event store, Atom writer, tests), against about
  500.
- Slices: slice 0; slice 1, vertical (see mailboxes); slice 2, vertical
  (save publishes); slice 3, vertical (refresh); slice 4, vertical (prune).

---

## Stories

### Slice 0: mailfeed starts and answers its page

Slice 0. It wires the new Go service and the Playwright harness, for the
people who run mailfeed, and does no business work.

Out of scope: talking to Fastmail; listing mailboxes; writing feeds.

Acceptance:
- `go build ./...` produces the `mailfeed` binary.
- `mailfeed -listen 127.0.0.1:0 -output <dir> -state <dir>` starts and
  logs the address it listens on.
- `GET /` answers 200 with an HTML page titled "mailfeed".
- The TypeScript `@playwright/test` suite starts mailfeed and opens that
  page.
- `go test ./...` runs and passes.

Black-box: the page answers.

---

### Slice 1: See my Fastmail mailboxes nested, to pick which to follow

Slice 1, the walking skeleton.

As a Fastmail user who reads in a feed reader, I need my Fastmail
mailboxes listed as they nest in Fastmail, so that I can find the ones I
want to follow.

Out of scope: saving the ticks (slice 2).

Acceptance:

```gherkin
Scenario: the mailbox page shows Fastmail's mailboxes nested
  Given Fastmail has mailbox "Inbox"
  And mailbox "Newsletters" under Inbox
  And mailbox "Archive"
  When the Fastmail user opens the mailbox page
  Then the page's outer <ol> lists "Inbox" and "Archive", each with an unticked checkbox
  And an <ol> inside Inbox's item lists "Newsletters" with an unticked checkbox

Scenario: Fastmail refuses the token
  Given Fastmail refuses the API token
  When the Fastmail user opens the mailbox page
  Then the page answers 502 and says "Fastmail refused the API token"
```

- Sibling mailboxes are listed in Fastmail's `sortOrder`, with ties broken
  by name.

Black-box: the nested-list scenario.

Depends on: Slice 0.

Notes: The fake JMAP server and its captured `Session` and `Mailbox/get`
responses are first needed here.

---

### Slice 2: Publish a mailbox's unread mail when I first follow it

Slice 2.

As a Fastmail user who reads in a feed reader, I need the unread mail of a
mailbox I tick published when I save, so that I can subscribe to it in my
reader.

Out of scope: mail that arrives after the save (slice 3); moving entries
into weekly archives (slice 4).

Acceptance:

```gherkin
Background:
  Given Fastmail account u8d3f2a1c has mailbox "Newsletters" under "Inbox"

Scenario: the first save publishes every unread email into initial-archive.xml
  Given unread email M9a4b2c6d8e0f1a3b5 in thread T5c1e9a07b2d4f8e1, subject "Weekly digest #12", from "digest@example.org", received 2019-03-04T08:00:00Z, HTML body "<p>Issue 12</p>", in Newsletters
  When the Fastmail user saves the mailbox page with Newsletters ticked
  Then Inbox/Newsletters/initial-archive.xml has one entry: title "Weekly digest #12", author "digest@example.org", updated 2019-03-04T08:00:00Z, id "urn:jmap:u8d3f2a1c:M9a4b2c6d8e0f1a3b5", content "<p>Issue 12</p>", link "https://app.fastmail.com/mail/Inbox/Newsletters/T5c1e9a07b2d4f8e1.M9a4b2c6d8e0f1a3b5?u=8d3f2a1c"
  And Inbox/Newsletters/feed.xml has no entries
  And Inbox/Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And /feeds/Inbox/Newsletters/initial-archive.xml serves that initial-archive.xml

Scenario: a read email is not published
  Given read email "Seen already" received 2019-03-01T08:00:00Z in Newsletters
  When the Fastmail user saves the mailbox page with Newsletters ticked
  Then Inbox/Newsletters/initial-archive.xml has no entry titled "Seen already"

Scenario: the tick is kept
  Given the Fastmail user saved the mailbox page with Newsletters ticked
  When the Fastmail user reloads the mailbox page
  Then Newsletters's checkbox is ticked

Scenario: a later save of a followed mailbox fetches nothing
  Given the Fastmail user saved the mailbox page with Newsletters ticked
  And unread email "Second issue" received 2019-04-01T08:00:00Z then arrived in Newsletters
  When the Fastmail user saves the mailbox page with Newsletters ticked
  Then Inbox/Newsletters/initial-archive.xml has no entry titled "Second issue"
  And Inbox/Newsletters/feed.xml has no entries

Scenario: unticking a mailbox keeps its files
  Given the Fastmail user saved the mailbox page with Newsletters ticked
  When the Fastmail user saves the mailbox page with Newsletters unticked
  Then Inbox/Newsletters/initial-archive.xml is still served
  And Newsletters's checkbox is unticked after a reload
```

- initial-archive.xml carries the `fh:archive` marker and a `rel="current"`
  link to `feed.xml`.
- A mailbox name holding "/" or another character that isn't safe in a
  file name gives a directory and URL with that character percent-encoded.

Black-box: none.

Constraints:
- Each save stores its event, synced, before it writes any file in the
  output dir.

Depends on: Slice 1.

---

### Slice 3: Keep my feed current with unread mail that arrives later

Slice 3.

As a Fastmail user who reads in a feed reader, I need unread mail that
lands in a followed mailbox added to its feed on refresh, so that my
reader stays current without my inbox.

Out of scope: moving old entries out of feed.xml (slice 4).

Acceptance:

```gherkin
Background:
  Given the Fastmail user saved the mailbox page with "Newsletters" under "Inbox" ticked while it held no unread email

Scenario: an unread email that lands after the last check is published
  Given unread email "Late arrival" received 2019-05-06 was then moved into Newsletters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has one entry titled "Late arrival"

Scenario: a published email is not appended again
  Given a refresh already published unread email "Late arrival" to Inbox/Newsletters/feed.xml
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has one entry titled "Late arrival"

Scenario: a read email is not published
  Given read email "Read on phone" received 2019-05-07 then arrived in Newsletters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has no entries

Scenario: an unticked mailbox is skipped
  Given the Fastmail user then saved the mailbox page with Newsletters unticked
  And unread email "While away" received 2019-06-01 then arrived in Newsletters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has no entries

Scenario: a re-ticked mailbox catches up on refresh
  Given the Fastmail user then saved the mailbox page with Newsletters unticked
  And unread email "While away" received 2019-06-01 then arrived in Newsletters
  And the Fastmail user then saved the mailbox page with Newsletters ticked
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has one entry titled "While away"

Scenario: a renamed mailbox keeps its directory
  Given Newsletters was then renamed "Letters" in Fastmail
  And unread email M2b3c4d5e6f7a8b9c0 in thread T1a2b3c4d5e6f7a8b, subject "After rename", received 2019-07-01T08:00:00Z, then arrived in Letters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has an entry titled "After rename" with link "https://app.fastmail.com/mail/Inbox/Letters/T1a2b3c4d5e6f7a8b.M2b3c4d5e6f7a8b9c0?u=8d3f2a1c"
  And the output dir has no Inbox/Letters directory

Scenario: Fastmail unavailable during a refresh
  Given unread email "Late arrival" received 2019-05-06 was then moved into Newsletters
  And Fastmail answers 503
  When the Fastmail user presses Refresh
  Then the response is 502 and the page says "Fastmail is unavailable"
  And Inbox/Newsletters/feed.xml has no entries
```

- `POST /refresh` answers 303 to `/` when it succeeds.
- feed.xml lists its entries newest `updated` first.

Black-box: none.

Constraints:
- A refresh stores its "emails published" event, synced, before it writes
  feed.xml.
- Refresh and prune runs happen one at a time.

Depends on: Slice 2.

Notes: Which emails to publish is the pure function from the design's
"Computation apart from coordination" section. It takes the unread ids
fetched from Fastmail and the ids already stored.

---

### Slice 4: Page entries older than a week into weekly archives

Slice 4.

As a Fastmail user who reads in a feed reader, I need entries older than a
week moved out of feed.xml into a weekly archive, so that the subscription
stays short while my reader can still page back to older mail.

Out of scope: deleting archives; merging or renaming old archives.

Acceptance:

```gherkin
Background:
  Given Inbox/Newsletters/feed.xml links prev-archive to "initial-archive.xml"

Scenario: the first prune starts the weekly chain
  Given entry "Old one" updated 2026-11-20T09:00:00Z in feed.xml
  And entry "New one" updated 2026-12-01T09:00:00Z in feed.xml
  And it is 2026-12-02T12:00:00Z
  When the Fastmail user presses Prune
  Then Inbox/Newsletters/archive-2026w49.xml has one entry titled "Old one"
  And archive-2026w49.xml links prev-archive to "initial-archive.xml"
  And feed.xml has one entry titled "New one"
  And feed.xml links prev-archive to "archive-2026w49.xml"

Scenario: a second prune in the same week adds to that week's archive
  Given archive-2026w49.xml holds entry "Old one" and links prev-archive to "initial-archive.xml"
  And feed.xml links prev-archive to "archive-2026w49.xml"
  And entry "Monday one" updated 2026-11-24T08:00:00Z in feed.xml
  And it is 2026-12-04T12:00:00Z
  When the Fastmail user presses Prune
  Then archive-2026w49.xml has entries titled "Old one" and "Monday one"
  And archive-2026w49.xml links prev-archive to "initial-archive.xml"
  And feed.xml has no entries
  And feed.xml links prev-archive to "archive-2026w49.xml"

Scenario: a prune in a new week chains a new archive
  Given archive-2026w49.xml exists
  And feed.xml links prev-archive to "archive-2026w49.xml"
  And entry "Late Nov" updated 2026-12-01T09:00:00Z in feed.xml
  And it is 2026-12-09T12:00:00Z
  When the Fastmail user presses Prune
  Then archive-2026w50.xml has one entry titled "Late Nov"
  And archive-2026w50.xml links prev-archive to "archive-2026w49.xml"
  And feed.xml links prev-archive to "archive-2026w50.xml"

Scenario: a prune that moves nothing still opens the week's archive
  Given archive-2026w49.xml exists
  And feed.xml links prev-archive to "archive-2026w49.xml"
  And entry "Fresh" updated 2026-12-08T09:00:00Z in feed.xml
  And it is 2026-12-09T12:00:00Z
  When the Fastmail user presses Prune
  Then archive-2026w50.xml has no entries
  And archive-2026w50.xml links prev-archive to "archive-2026w49.xml"
  And feed.xml has one entry titled "Fresh"
  And feed.xml links prev-archive to "archive-2026w50.xml"

Scenario Outline: an entry moves only when older than one week
  Given entry "Edge" updated <updated> in feed.xml
  And it is 2026-12-02T12:00:00Z
  When the Fastmail user presses Prune
  Then "Edge" is in <file>

  Examples:
    | updated              | file                 |
    | 2026-11-25T11:59:59Z | archive-2026w49.xml  |
    | 2026-11-25T12:00:00Z | feed.xml             |
    | 2026-11-25T12:00:01Z | feed.xml             |

Scenario Outline: the archive is named for the run's ISO week in UTC
  Given entry "Old one" updated 2019-01-01T00:00:00Z in feed.xml
  And it is <now>
  When the Fastmail user presses Prune
  Then "Old one" is in <file>

  Examples:
    | now                       | file                |
    | 2026-12-02T12:00:00Z      | archive-2026w49.xml |
    | 2027-01-01T12:00:00Z      | archive-2026w53.xml |
    | 2027-01-04T00:30:00+02:00 | archive-2026w53.xml |
    | 2027-01-03T23:30:00-05:00 | archive-2027w01.xml |

Scenario: a prune pages refreshed mail into the archive feed.xml points to
  Given a refresh published unread email "Late arrival" received 2019-05-06 to Inbox/Newsletters/feed.xml
  When the Fastmail user presses Prune
  Then Inbox/Newsletters/feed.xml has no entries
  And the archive feed.xml links prev-archive to has one entry titled "Late arrival"
  And that archive links prev-archive to "initial-archive.xml"
```

- Every archive file carries the `fh:archive` marker and a `rel="current"`
  link to `feed.xml`.
- A prune covers every mailbox directory that has a feed.xml, including
  unticked ones.
- `POST /prune` answers 303 to `/`.

Black-box: the scenario where a prune pages refreshed mail into the
archive feed.xml points to.

Constraints:
- A prune stores its "feed pruned" event, synced, then writes the archive,
  then replaces feed.xml, so a stop at any point loses no entry from the
  chain.
- Refresh and prune runs happen one at a time.

Depends on: Slice 3.

Notes: The black-box scenario asserts no file name, because the name
depends on the day the test runs.

---

## Dependencies

Slice 0 → Slice 1 → Slice 2 → Slice 3 → Slice 4. The order is strictly
serial: each slice needs the wiring of the one before, and slices 2, 3 and
4 all write feed.xml through the same projector. Nothing runs in parallel.
