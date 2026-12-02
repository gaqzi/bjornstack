# Session S11

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design, I need some answers that only you can give. I've read the project guidance that applies here: packaging, boundaries, UTC computation, time in tests, test layers, thin slices, scrub on entry, failure identity and design for replay.

**What it's for and who uses it**

1. **What is it for, and who reads the feeds?** I'm guessing you want to read some Fastmail folders (newsletters?) in a feed reader, and you're the only user. Where does the feed reader get the files?
   - (a) This service serves the output dir over HTTP.
   - (b) Something else publishes the output dir, such as a sync to a static host.

   This decides whether the service serves the feeds and whether links need a base URL.
2. **Is it single-user with no login on the checkbox page, run locally or on your own server?** Is anything else out of scope, for example marking emails as read in Fastmail? I assume the service only reads from Fastmail.
3. **What goes in each entry?**
   - (a) The full HTML body.
   - (b) The text body.
   - (c) The preview plus a link that opens the email in Fastmail.

**Behaviour**

4. **What starts refresh and prune?**
   - (a) Buttons on the page.
   - (b) CLI subcommands, run by cron.
   - (c) A timer inside the service. If so, how often?
5. **Which emails does refresh add?** Every email that arrived since the last check, or only those that are still unread?
6. **How does pruning date and group entries?** Three parts:
   - **(a) Which time dates an entry?** When Fastmail received the email, or when the email was added to the feed?
   - **(b) What counts as "older than 1 week"?**
     - A rolling 7 days.
     - Anything before the start of the current ISO week.
   - **(c) Which week names the archive file?** The week the entries belong to, which gives several archives if prune hasn't run for a while, or the week prune runs?

   **My recommendation:** date by when the email was added to the feed, cut at the start of the current ISO week, and write one archive per past week, chained oldest first. That makes "feed.xml always holds the current week" true, and an email that arrives late can never belong to a week that's already been archived.
7. **What happens when you uncheck a folder?** Do its files stay but stop updating, or are they deleted? If you check it again later, does it fetch all unread emails again or carry on from where it stopped?
8. **What does the service keep as its record?**
   - **(a) An append-only event log, my recommendation.** The log records events such as "folder selected", "email added to feed" and "week archived", with what each entry needs. The XML files are rebuilt from it. A run that stops halfway is repaired by rebuilding, and refresh can't add an email twice.
   - **(b) The XML files and a small state file are the only record.** This is simpler, but you give up rebuilding the feeds. If an email is deleted in Fastmail, its entry exists only in the XML. Our guidance needs your own words to accept that loss.
9. **What if Fastmail returns an email that fails our checks,** for example one with no received time?
   - (a) Reject that folder's whole refresh.
   - (b) Add the valid emails and report the rest.

**Names**

These names decide where each part of the code begins and ends.

10. **Packages:**
    - **Selected folders and when each was last checked:** `subscription` or `selection`.
    - **Fastmail access** (it turns JMAP into our own types, Mailbox and Message): `fastmail` (named after where the mail comes from) or `mail` (named after what it provides).
    - **Atom documents, the archive chain and the pruning rule:** `feed` or `archive`. I'd use `feed` and keep "archive" as a word inside it, as in `feed.Archive`.
    - **The service and binary:** `mailfeed`, `jmapfeed` or a name you prefer.

**Decided by the guidance**

You can correct any of these, but I won't ask about them:
- Week numbers and dates are worked out in UTC (utc-computation#utc-unless-one-zone-matters).
- A new project needs a slice 0 first (thin-vertical-slice#needs-slice-zero). It's a service that builds, runs and answers a health check, with Playwright running against it.
- The Playwright tests count as black-box integration tests. Fastmail is replaced by a fake JMAP server, and the service is pointed at it through its normal JMAP session URL setting (testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator).
- Old entries in tests use fixed dates far from any week boundary, not a fake clock (time-in-tests#fixed-times-far-from-boundaries).
- The fake JMAP responses are hand-made in the shape of real ones, not captured from your account. Your emails stay out of the repo.

Once I have your answers, I'll write the design and the stories to one markdown file.

## Answer 1 (owner)

t1: Newsletters into my feed reader, just me. (b) Something else publishes the output dir (I sync it to a static host), so links need a configurable base URL.
t2: Yes, single-user, no login, run locally. Read-only against Fastmail; no marking as read or anything else.
t3: (a) Full HTML body, plus a link to open the email in Fastmail.
t4: (b) CLI subcommands run by cron; the checkbox page is its own `serve` subcommand.
t5: Every email that arrived since the last check, read or not.
t6: Go with your recommendation: date by when added to the feed, cut at the start of the current ISO week, one archive per past week chained oldest first.
t7: Files stay but stop updating. Re-checking carries on from where it stopped, no refetch of all unread.
t8: (a) Append-only event log.
t9: (b) Add the valid emails and report the rest.
t10: `subscription`, `fastmail`, `feed` (with `feed.Archive`), and the binary is `mailfeed`.

Zone, country, locale and currency aren't decided yet; leave them to the guidance's rules. Please write the design and stories to one markdown file.

## Turn 2 (session)

I wrote the design and stories to `mailfeed-design.md`. Every design choice says what was decided and who decided it: the strategy step, or your answer as `owner: tN`. Anything not settled by either is marked as my call, with the facts it rests on; correct any you disagree with.

**Calls worth checking:**
- **Fastmail link format (6.6):** each entry links to the email in Fastmail through a configurable template, `--message-url`. I couldn't confirm Fastmail's URL format, so the default is a guess. Compare it with a URL copied from your browser.
- **Slice 5, erase an entry:** you didn't ask for this. The guidance wants a way to remove stored entries (a tombstone event) from the start, so I added it as the last story. Drop it if you don't want it.
- **Mail moved in by hand (5.3):** `refresh` fetches emails Fastmail received after the folder's last check. An old email you move into a folder later won't show up. Newsletters filed by a rule on delivery are caught.
- **Renamed folders (4.6):** a folder's output path is fixed when you first select it. If you rename it in Fastmail, its files don't move, so your feed reader's subscription keeps working.
- **Where state lives (2.4):** the selection and the event logs go in a state dir (`--state`) apart from the output dir. You sync the output dir to a public host, so anything in it gets published.
- **Weeks use UTC (7.1):** archive weeks start Monday 00:00 UTC. You left zones to the guidance, and it says UTC when no single person's clock is the point. Tests run with the machine's zone set east of UTC (UTC+2) and west (UTC−5).
- **Playwright in TypeScript (8.2):** I picked the official Node runner over the Go port, which is a community project.
- **Your "E2E" tests (8.1):** in the guidance's terms these are black-box integration tests, because Fastmail is replaced by a fake JMAP server. That fake is shared by the Go and Playwright tests, and its sample emails are written by hand, so none of your mail goes into the repo. The prune test needs entries to age, so it uses a test-only build with a clock the test sets; the shipped binary never reads a test setting for the time.

**Stories:**
- **Slice 0:** the binary builds, `serve` answers, and both test suites run against it.
- **Slice 1:** choose folders. The page shows them nested with checkboxes, and your choice survives a restart.
- **Slice 2:** selecting a folder for the first time creates its `initial-archive.xml` and `feed.xml`.
- **Slice 3:** `refresh` adds new emails to `feed.xml`.
- **Slice 4:** `prune` moves past weeks into chained weekly archives.
- **Slice 5:** erase an entry (optional, see above).

Choosing folders and getting their first feeds are separate slices because together they'd be too large to review. Slice 2 is still somewhat over the guidance's ~500-line size, so it may land as two changes inside the slice.

## Answer 2 (owner)

DONE
