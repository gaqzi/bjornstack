Notes on a few calls before the blocks:

- **Source of truth:** I chose a transactional store, with the Atom files rebuilt from it. This follows from your answer 4, that replay must not redo anything. It also follows from your worry that a mail could end up in no file. An Atom file can't record when an entry was added to feed.xml, and prune needs that time.
- **Asks:** Four choices are left to you. Each depends on what you want, and the spec and your answers don't decide it:
  - which mail refresh picks up
  - what unchecking a folder and checking it again does
  - how the archive chain works when mail is filed by received week
  - whether the Go end-to-end tests drive a real browser

  Each has a recommendation.
- **Order:** The asks come early because the store's layout (choice 3) and the refresh mechanism depend on them. Choices 6 and 7 may need adjusting once you've answered.

```
CHOICE 1: Package layout by domain
VERDICT: CALL
DECISION: One Go module with domain packages: `fastmail` (JMAP client; turns JMAP types into domain types), `mailbox` (mailbox tree and which ones are selected), `feed` (Atom entries, feed.xml and archive files, the archive chain, prune rules), `ledger` (the store; see choice 3), `sync` (coordinates seeding and refresh), `web` (picker page and buttons), and `cmd/<binary>` (subcommands that wire it all together). Sibling domains never import each other. Only `sync`, `web` and `cmd` import more than one of them.
CITES: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary
WHY: The spec has separate business ideas (mailbox selection, feeds and archives, syncing with Fastmail). Packages named after them, with coordinators on top, are what the packaging strategy prescribes.
```

```
CHOICE 2: JMAP client
VERDICT: CALL
DECISION: Write a small client of our own over net/http, covering only the calls we use: session, Mailbox/get, Email/query, Email/get (and Email/changes if choice 4 needs it). It returns domain types, and no JMAP type is visible above `fastmail`. The session URL and API token are passed in, so tests can point it at a fake JMAP server.
CITES: domain-first-packaging#wrap-external-at-boundary, failure-identity#step-3, earned-abstraction#step-1
WHY: We use only a few methods, the fake server will serve captured JSON anyway, and the wrapper has to translate JMAP types and failures into ours whichever library sits underneath.
```

```
CHOICE 3: Source of truth and storage
VERDICT: CALL
DECISION: A SQLite store using a pure-Go driver (no cgo), owned only by `ledger`. It lives in a state directory separate from the output directory, so it is never published. It holds: selected mailboxes and when each was seeded; refresh progress per mailbox; and every entry (JMAP email id, mailbox, received time, time added to feed.xml, content, and the file it is currently in). Every Atom file is rebuilt from the store; nothing ever reads Atom files back.
CITES: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, thin-vertical-slice#needs-slice-zero
WHY: Prune moves entries by when they were added but files them by when they were received, and you said replay and "no mail in no file" are the failures that hurt most. One transactional owner per change makes both safe; Atom files as storage would not.
```

```
CHOICE 4: Which mail refresh picks up
VERDICT: ASK
DECISION: What should refresh add to a mailbox's feed.xml? (a) Every email that arrived in the mailbox since the last check, read or unread. (b) Only emails that are still unread at refresh time; mail you already read in Fastmail is skipped. (c) Like (a), but also emails moved into the mailbox later, even if they arrived long ago. Recommendation: (c), using JMAP's change tracking and skipping any email id the mailbox already has. Nothing then slips through between checks, and a rerun adds nothing twice.
CITES: none
WHY: Your answers fix what goes into the first seed (unread mail) but not what "new" means for refresh. Each option needs a different query and a different record of how far refresh has got.
```

```
CHOICE 5: Unchecking a folder, and checking it again
VERDICT: ASK
DECISION: When you uncheck a mailbox and save, what happens? (a) Refresh stops, but its files and history stay where they are. (b) Its output folder is deleted too. When you check it again later: (i) no new seed; refresh picks up from where it stopped, including mail that arrived while it was unchecked; (ii) no new seed; refresh starts from now; (iii) it counts as a first save again and seeds all unread mail. Recommendation: (a) with (i). Seeding stays a once-per-mailbox event recorded in the store, which avoids the re-seeding you named as the worst failure.
CITES: none
WHY: The spec only covers the first save. Re-checking is exactly where an accidental re-seed or a missed mail could happen, and only you can say which you'd rather have.
```

```
CHOICE 6: Entry identity and protection against replay
VERDICT: CALL
DECISION: An entry is identified by (mailbox id, JMAP email id). Its Atom `<id>` is a fixed URN built from the account id and email id. Seeding, refresh and prune check against the store, so a rerun with nothing changed does nothing and rebuilds byte-identical files. A feed's `<updated>` comes from its newest entry, not from the current time. Each feature's tests include "running it twice gives the same result".
CITES: boundary-communication#single-owner, test-layer-selection#push-tests-down
WHY: You said redoing work must be safe when nothing has changed. A stable key, plus output built only from stored data, makes that true by construction and easy to test.
```

```
CHOICE 7: Output folder names and mailbox renames
VERDICT: CALL
DECISION: The store tracks mailboxes by JMAP mailbox id. Each output folder mirrors the mailbox's path of names (parent/child) as it was on first save, with characters that aren't safe in file names escaped. That folder path is stored and kept, so renaming the mailbox in Fastmail doesn't move the feed's URL.
CITES: boundary-communication#single-owner
WHY: The spec says the folders mirror the mailboxes, and the files exist so a feed reader can subscribe to them. A rename that moved feed.xml would quietly break the subscription.
```

```
CHOICE 8: Archive chain when mail is filed by received week
VERDICT: ASK
DECISION: Mail is filed by received time, so prune can move an entry into an older week whose archive already exists, or into an old week with no archive yet. What should the chain do? (a) Add entries to an existing week file without touching its links. Link new week files in the order they're created, as the spec says; feed.xml points at the newest one created, even when that is an older week. (b) Keep the chain in week order: insert new older weeks in their place and rewrite the neighbouring files' links. feed.xml points at the latest week. (c) Always create the current ISO week's archive at prune, even if it is empty, so feed.xml always points at this week. Recommendation: (a). Every entry stays reachable and few files are rewritten. Readers see new mail in feed.xml during its week there either way.
CITES: none
WHY: Your answer 3 (file by received week) conflicts with the spec's rule that each new archive is linked behind the previous one and with "feed.xml always points to the current week". Only you can say which wins.
```

```
CHOICE 9: Time handling
VERDICT: CALL
DECISION: Each run, request or button press reads the clock once, converts it to UTC, and passes that time to every calculation. receivedAt is converted to UTC when it comes in from JMAP. "Older than a week" means the time added to feed.xml is at least 7×24h before that time; no time zone is involved. The archive's ISO year and week come from the received time in UTC. Week-naming tests use times east and west of UTC on either side of a week boundary. Tests use fixed, old times and don't control the clock.
CITES: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries
WHY: Archive file names are internal links in the chain and nobody reads them by their own clock, so UTC is correct. Reading the clock once keeps prune's decision testable with plain data.
```

```
CHOICE 10: Order of writes and crash safety
VERDICT: CALL
DECISION: Each operation (seed, refresh, prune) first commits its changes to the store in one transaction. It then rebuilds the Atom files those changes affect, writing each to a temporary file and renaming it into place. Every run rebuilds any file whose contents differ from what the store says, so a crash between commit and rename is repaired by simply running again.
CITES: boundary-communication#single-owner, scrub-on-entry#step-4
WHY: Committing to the store first, then writing files that can always be rebuilt, means a crash part-way never leaves a mail in no file. Running again is how you recover.
```

```
CHOICE 11: Process model and running at the same time
VERDICT: CALL
DECISION: One binary with subcommands `serve` (picker page plus Refresh and Prune buttons), `refresh` and `prune`. The buttons call the same `sync`/`feed` code as the subcommands. Every operation that writes takes an exclusive file lock in the state directory. If a second writer finds the lock held, it fails at once and says another run is in progress; it doesn't wait.
CITES: domain-first-packaging#no-sibling-domain-imports, boundary-communication#remove-back-doors
WHY: You want cron and buttons both, so a cron refresh and a button press can overlap. A single writer at a time keeps the store and files consistent.
```

```
CHOICE 12: Failure identities and per-mailbox failures
VERDICT: CALL
DECISION: Refresh and prune handle each mailbox on its own. One mailbox's failure doesn't stop the others: the run lists every failure by mailbox and exits non-zero, and the button page shows the same list. Failures get an identity only where some caller acts on it differently: "mailbox no longer exists in Fastmail" (shown as such, and its selection kept) and "JMAP can't compute changes" (choice 4 falls back to a full check), if those are used. Everything else carries a plain message naming the mailbox, the value and what was expected.
CITES: failure-identity#step-1, failure-identity#step-3, failure-identity#step-4, failure-identity#step-5
WHY: Mailboxes are independent, so failures should be reported per mailbox. Identities a caller never acts on would only be contract to maintain.
```

```
CHOICE 13: Checking input on entry
VERDICT: CALL
DECISION: Inside `fastmail`, the client checks only the JMAP fields we use: email id, receivedAt, mailbox ids, HTML or text body, subject and sender, and mailbox id, name and parent id. It then builds domain values and drops every other field. The picker form's submitted mailbox ids are checked against the mailbox list before anything is saved.
CITES: scrub-on-entry#step-1, scrub-on-entry#step-2, scrub-on-entry#step-5, scrub-on-entry#step-6
WHY: Data enters from Fastmail and from the form; with the store as the only source of truth, those are the only entry points that need checking.
```

```
CHOICE 14: Configuration and credentials
VERDICT: CALL
DECISION: The Fastmail API token comes from an environment variable. The JMAP session URL (defaults to Fastmail's; tests point it at the fake server), output directory, state directory and listen address are flags. None of these is a test-only override.
CITES: time-in-tests#controlled-clock-as-collaborator, black-box-integration-testing#real-inside-stub-outside
WHY: The tests need the session URL configurable anyway, and that is a real setting, not a test hook. Keeping the token out of flags keeps it out of cron lines and process listings.
```

```
CHOICE 15: Test layers to adopt
VERDICT: CALL
DECISION: Record in `.bjornstack/conventions.md`: unit tests (`go test`) and Go black-box integration tests for the spec's "e2e" requirement. Those integration tests run the real binary or server with a real store and a fake JMAP server that replays captured Fastmail responses. They also include consumer-side contract tests for the JMAP calls and fields we use, run against those captured responses. No tests that hit real Fastmail. The feature's first test is a walking skeleton through `serve` or a subcommand.
CITES: test-layer-selection#layer-by-what-you-verify, test-layer-selection#start-from-walking-skeleton, black-box-integration-testing#real-inside-stub-outside, contract-testing#step-2
WHY: The spec forbids hitting Fastmail, and you chose Go for those tests. Fastmail is an outside service we depend on, so our assumptions about it belong in consumer contract tests.
```

```
CHOICE 16: Browser driver for the Go end-to-end tests
VERDICT: ASK
DECISION: The spec says Playwright; you said the suite should be Go. How should the tests reach the picker page? (a) playwright-go: Go code, but it downloads Playwright's Node-based driver and its browsers. (b) Plain Go HTTP: request the page, parse the HTML, post the form; no browser. (c) chromedp: Go driving a local Chrome directly, with no Node. Recommendation: (b), with the page built as plain HTML forms and no JavaScript. Then nothing on the page needs a browser to test.
CITES: none
WHY: The spec and your answer pull in different directions here. Whether "Playwright" was a firm requirement is your call.
```

```
CHOICE 17: Feature flags
VERDICT: CALL
DECISION: No feature flags. It is a new program, and each capability is a new subcommand, page or button.
CITES: flag-your-changes#step-1
WHY: Everything is new and opt-in, so there is no existing behaviour to protect.
```

```
CHOICE 18: Slice 0 and how the work is cut (decided by the agent)
VERDICT: CALL
DECISION: Slice 0 (wiring only): the module and binary build, `serve` starts, and a black-box test with the fake JMAP server shows the session fetched and logged. Slice 1 (vertical): picker page, saving selections, seeding on first save, folder layout, initial-archive.xml and an empty feed.xml. Slice 2 (vertical): the refresh subcommand. Slice 3 (vertical): the prune subcommand. Slice 4 (vertical): the Refresh and Prune buttons on `serve`. A slice that goes over about 500 changed lines is cut again by what the user does.
CITES: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner
WHY: A new project is a deploy path the codebase has never run, so it gets a slice 0. Seeding, refresh, prune and the buttons can each be used on their own, and seeding comes first because the others need its output.
```
