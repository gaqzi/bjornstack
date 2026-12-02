I've listed the 15 architecture choices this design needs now, in the order I'd decide them. I'm calling 14 of them and asking you one: what counts as a "new" email for refresh (choice 7). Nothing has been built; these are design decisions only.

**What I'm deciding and why:**
- **Project and slices:** this is a new project, so it gets a slice 0 that only proves it builds, serves a page and the test setup works. The feature is then cut into parts you can use on their own:
  - Slice 1: pick mailboxes and save. This fills `initial-archive.xml` and creates `feed.xml`, so a feed reader can subscribe to it.
  - Slices 2 and 3: refresh and prune as subcommands.
  - Slices 4 and 5: refresh and prune as buttons.
- **Replay safety:** you said re-runs must not redo work, so that drives most of the calls:
  - Each email is identified by its Fastmail ID.
  - Refresh skips any email already in that mailbox's `feed.xml` or archives.
  - Every file is written in full under a temporary name and then renamed into place.
  - Prune writes the archive before it rewrites `feed.xml`. A crash part-way leaves a duplicate, never a missing email, and the next run cleans it up.
  - Refresh, prune and save never run at the same time, so cron and the buttons can't collide.
- **Time:** prune works from when an email was added to `feed.xml`, which is recorded on each entry in the file itself. Archives are named by the email's received week, worked out in UTC. Prune only moves an entry once both the archive and `feed.xml` are rewritten, so no email ends up in no file.
- **Mailboxes:** each selected mailbox is tracked by its Fastmail ID, and its folder path is fixed at the first save. Renaming the mailbox in Fastmail later won't break the address a feed reader subscribed to.
- **Tests:** the browser tests use Playwright's Go library (playwright-go), which satisfies the spec's Playwright requirement and your Go-only request. One catch: it downloads a Node-based helper when it installs, though you won't write any JavaScript or TypeScript. The fake Fastmail server is a real Go HTTP server that serves the captured responses.

```
CHOICE 1: Slice 0 and how the feature is sliced
VERDICT: CALL
DECISION: Slice 0 (new project): the binary builds, `serve` answers a health check and serves an empty page, and the Go end-to-end harness (fake JMAP server and browser) runs one test against it, with no business work. Then vertical slices, most wanted first: slice 1 = list mailboxes nested with checkboxes, save, seed initial-archive.xml and an empty feed.xml with prev-archive (this is what lets a feed reader subscribe). If slice 1 goes past about 500 lines, cut it by user action into 1a, pick and save (folders created), then 1b, seed on first save. Slice 2 = refresh subcommand. Slice 3 = prune subcommand. Slice 4 = refresh button. Slice 5 = prune button. The triggers are separate parts and cron is the main use. Record in the design doc as decided by the agent.
CITES: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner
WHY: A new project is a deploy path the codebase has never run. Refresh, prune and their two triggers are parts you can use apart, and seeding is what makes the feed usable first.

CHOICE 2: Test layers the project adopts
VERDICT: CALL
DECISION: Record in .bjornstack/conventions.md: unit tests (go test), black-box integration tests in Go that drive the real binary over HTTP, a browser and the CLI, with Fastmail replaced by a fake JMAP server serving captured responses (the spec's "E2E"), and consumer-side contract tests over those captured responses that cover only the JMAP calls we make. No end-to-end layer against real Fastmail.
CITES: testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2, testing#start-from-walking-skeleton
WHY: The spec forbids hitting Fastmail, so its "E2E" is black-box integration with the outside stubbed, and the captured responses are our record of what we assume about JMAP.

CHOICE 3: Package boundaries
VERDICT: CALL
DECISION: `fastmail` (only package that talks JMAP; turns its responses into our own Mailbox and Message types), `selection` (chosen mailboxes, seeded flag, fixed output path; owns the state file), `feed` (Atom documents and the prev-archive chain for one mailbox: read, append, prune into archives), a coordinating package `publish` (seed, refresh, prune: imports fastmail, selection and feed; siblings never import each other), `picker` (the mailbox page and buttons, calling publish), and `cmd/` (serve, refresh, prune subcommands).
CITES: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner
WHY: Each package owns one piece of data and its rules. JMAP types never leak past `fastmail`, and the work that spans packages lives in one coordinating layer.

CHOICE 4: Where selection state lives
VERDICT: CALL
DECISION: A small JSON state file owned only by `selection`, at a configured path outside the output directory. It holds, per Fastmail mailbox ID: selected, seeded, and the output path fixed at first save. It is written to a temporary file and renamed into place.
CITES: boundary-communication#single-owner, boundary-communication#explicit-contract
WHY: The output directory gets published to a webserver, so state must not sit in it. One owner with an atomic write keeps it consistent.

CHOICE 5: Source of truth for what has been published (replay safety)
VERDICT: CALL
DECISION: The feed files themselves. Each entry's Atom id comes from the JMAP email ID. Refresh and seeding skip any email ID already present in that mailbox's feed.xml or any archive in its chain. Prune skips an entry already in its target archive and only then removes it from feed.xml. Each file is written to a temporary file and renamed into place. Prune writes the archive before feed.xml, so a crash leaves a duplicate that the next run removes, never a lost email. The `feed` package checks files it reads back and rejects them loudly if malformed.
CITES: boundary-communication#single-owner, scrub-on-entry#step-4
WHY: You made replay safety a key requirement. Deduplicating against the whole chain makes every re-run a no-op when nothing has changed, and the write order means a mail is never in no file.

CHOICE 6: Feed chain per mailbox, and mailbox identity
VERDICT: CALL
DECISION: Each selected mailbox has its own folder with its own feed.xml, initial-archive.xml and archives. Mailboxes are tracked by JMAP mailbox ID. The folder path mirrors the mailbox's parent and child names, cleaned so they are safe as paths, and is fixed at first save so a later rename in Fastmail doesn't move a URL a feed reader subscribed to. An email in two selected mailboxes appears in both feeds.
CITES: scrub-on-entry#step-3, scrub-on-entry#step-6
WHY: The spec mirrors mailboxes as folders with a feed each. A subscribed URL must stay stable, so the path can't follow renames.

CHOICE 7: What refresh treats as a "new" email
VERDICT: ASK
DECISION: Seeding takes all unread mail. For refresh, which emails should go into feed.xml? (a) Only emails still unread at refresh time that aren't already published; mail you read in Fastmail before the next refresh never reaches the feed. (b) Every email that arrived in the mailbox since the last refresh, read or not; this needs a stored per-mailbox JMAP change marker as well as the ID check. (c) Something else you describe.
CITES: none
WHY: The spec says "new emails since last check" but seeds only unread mail. Which mail you want in your reader is yours to decide, and it changes what refresh asks Fastmail for and what state it keeps.

CHOICE 8: Which times are kept, and the zone for ISO weeks
VERDICT: CALL
DECISION: Each entry's <published> is the email's receivedAt, in UTC. Its added-to-feed time is a namespaced extension element in feed.xml, read from the clock once per run and converted to UTC. Prune moves entries whose added time is 7 or more days before now, compared as instants. The archive name archive-<YYYY>w<WW>.xml uses the ISO week of receivedAt, worked out in UTC, and the design doc says this once. No source offset is kept.
CITES: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, say-it-once#step-2
WHY: You said to move entries out by when they were added and to file them by when they were received. Archive names are followed by feed readers, not read against anyone's clock, so UTC applies.

CHOICE 9: Prune when the target week's archive already exists
VERDICT: CALL
DECISION: Append to the existing archive file for that week and leave the chain unchanged. Only a week with no archive yet gets a new file, linked at the head of the chain as the spec says (new archive's prev-archive = feed.xml's current prev-archive; feed.xml then points to the new file). Seeded mail stays in initial-archive.xml.
CITES: none
WHY: Filing by received time means late arrivals can belong to a week that already has an archive. Appending keeps every mail in exactly one file without breaking the chain, as your answer 4 requires.

CHOICE 10: Concurrency between cron and the buttons
VERDICT: CALL
DECISION: Every operation that writes (save/seed, refresh, prune) takes an exclusive OS file lock on a lock file beside the state file, whether it is started by a subcommand or by the running service. A second run waits for the lock.
CITES: boundary-communication#single-owner
WHY: You asked for both cron and buttons, so two runs can overlap. Without one lock, interleaved rewrites could lose entries.

CHOICE 11: Unchecking and re-checking a mailbox
VERDICT: CALL
DECISION: Unchecking stops refresh and prune for that mailbox and leaves its files in place. The seeded flag and fixed path stay in the state file, so re-checking never seeds again. Refresh then picks up whatever is missing, de-duplicated by choice 5.
CITES: none
WHY: Your answer 4 names a second save re-seeding a mailbox as a failure to prevent, and deleting published files would break subscriptions.

CHOICE 12: Configuration and the Fastmail endpoint
VERDICT: CALL
DECISION: Configuration is the API token from an environment variable (never written to state or output), the JMAP session URL (defaulting to Fastmail's, overridden to point at the fake server in tests), the output directory, the state file path and the listen address. The session URL is ordinary configuration, not a test-only switch.
CITES: domain-first-packaging#wrap-external-at-boundary, testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator
WHY: The tests must not reach Fastmail. A configurable endpoint swaps the outside service without any test-only path in the shipped binary.

CHOICE 13: Browser driver and fake JMAP server for the end-to-end tests
VERDICT: CALL
DECISION: playwright-go to drive the browser from Go tests, and an in-process Go httptest server answering JMAP requests from captured response files. Each test gets its own output directory and state file.
CITES: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#scope-data-per-test, isolated-test-execution#step-1
WHY: You want Go only and the spec wants Playwright, and playwright-go meets both. Per-test directories keep the tests safe to run in parallel.

CHOICE 14: How tests get times
VERDICT: CALL
DECISION: The prune decision and the week naming take "now" and entry times as arguments, with the clock read once per run in the coordinator. These are unit tested with times east and west of UTC that fall on different dates. The end-to-end prune test starts from fixture feed files with added times years in the past and lets the real clock run. No controlled clock in the shipped program.
CITES: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, utc-computation#run-tests-in-other-zones
WHY: Prune is a decision about the age of the data, so fixed old data shows it end to end without overriding "now".

CHOICE 15: Failure identities
VERDICT: CALL
DECISION: No identities at first: subcommands print the error and exit non-zero, and the page shows the message. `fastmail` turns JMAP and HTTP failures into its own errors and never passes the outside error type upward. Every layer adds what it was doing (mailbox, file, email ID). Tests check the facts in a message, not its wording.
CITES: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5, failure-identity#step-6
WHY: No caller handles one failure differently from another yet; they all report and stop. Identities would be contract with nothing checking them.
```
