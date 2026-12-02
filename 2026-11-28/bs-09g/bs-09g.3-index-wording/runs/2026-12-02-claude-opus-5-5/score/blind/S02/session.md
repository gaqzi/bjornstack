# Session S02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design, I need you to settle a few things that only you can decide. I've read the guidance that applies: packaging, boundaries, UTC, testing layers, time in tests, scrub on entry, failure identity, vertical slices and the Design for Replay tenet.

## About the feature

1. **Who reads the feeds, and how do they get them?** Is it your own feed reader fetching `feed.xml` over HTTP? Does this service serve the output directory, or does something else publish it, like a static host or a synced folder? And is the checkbox page only for you on localhost, or does it need a login?
2. **How do refresh and prune run?** Options: CLI subcommands that cron or launchd runs, buttons on the page, or a schedule inside the running service. Where does the service run: your Mac, a server, or Docker?
3. **What goes in each Atom entry?** Options:
   - Subject, sender and date, with a link to the email in Fastmail
   - The same plus a text preview
   - The full body, including HTML
4. **What's out of scope?** I'd assume all of these are, unless you say otherwise:
   - Unchecking a folder. Does its folder stay and just stop updating?
   - Mailbox renames and moves
   - Marking emails read
   - More than one account

   Also: does "first save for a folder" mean the first time ever, or every time a folder goes from unchecked to checked?

## Design choices only you can settle

5. **What counts as new for refresh?** Should it pick up all new emails, or only unread ones? For "since last check" I recommend JMAP's `Email/queryChanges` with a stored query state per mailbox. Fastmail tracks what changed, so our clock never decides what's new. The alternative is `receivedAt` later than the last run time.
6. **How does prune decide what to move, and how is the archive named?** "Older than 1 week" and "feed.xml always points to the current week" read differently:
   - (a) Rolling: move entries more than 7 days old.
   - (b) Calendar: move everything that isn't in the current ISO week.

   Which week names `archive-<year>w<week>.xml`: the week prune runs, or the entries' week? If prune hasn't run for 3 weeks, do you want one file or one per week? Is an entry's age based on when the email was received or when it was added to the feed? (Week maths will be UTC, per `utc-computation#utc-unless-one-zone-matters`, unless you say a particular zone matters.)
7. **Where does state live, and what is the record of truth?** Design for Replay applies to small local tools by default. I recommend an append-only events file (JSON Lines), kept outside the published output directory, with events like "mailbox selected", "email added to feed" and "entries archived to archive-2026w48". The XML files would be built from those events. A prune that stops halfway then just rebuilds, and a bug in feed building can be fixed and re-run. The alternative is to treat the XML files plus a small state file as the only record. That gives up replay, and the tenet requires you to accept that loss in your own words.
8. **What if Fastmail sends a bad email record?** Example: an email with no `receivedAt`. Should the whole fetch be rejected, or the valid emails saved and the bad ones reported? (`scrub-on-entry#step-4`)
9. **Names.** What's the service called? For the packages I propose:
   - **JMAP wrapper:** `fastmail` (Fastmail's JMAP only), `jmap` (any JMAP server) or `mailsource` (any source of mail). It turns JMAP types into our own Mailbox and Message.
   - **Feed files and the archive chain:** `feed` (feed.xml, archives and the chain), `atom` (just the XML format) or `archive` (stresses the chain).
   - **Which mailboxes are selected:** `subscription` or `selection`.
10. **Contract tests.** Should the project adopt consumer contract tests for the four JMAP calls we use? They'd run against the captured responses, so differences show up when you re-capture from Fastmail. (`testing#layer-by-what-you-verify` makes this a per-project choice.)
11. **Playwright runner.** `@playwright/test` (Node) is the main runner and has the best tooling; I recommend it. `playwright-go` keeps everything in one toolchain.

## Calls I'm making (correct any you disagree with)

- **Slice 0:** There is one, because this is a new service with a deploy path that has never run (`thin-vertical-slice#needs-slice-zero`).
- **Test naming:** Your Playwright "E2E" tests count as black-box integration tests in the guidance's terms, because Fastmail is replaced by a stand-in (`testing#layer-by-what-you-verify`).
- **Fastmail stand-in:** A small fake JMAP HTTP server, started by the test harness, serves the captured responses. The service points at it through its JMAP session URL setting. You left this to me, and `testing__black-box-integration#real-inside-stub-outside` supports it.
- **Prune and time:** The prune decision is a function that takes "now" as an argument (`time-in-tests#clock-in-coordination-only`). The browser tests use emails dated years back (`time-in-tests#fixed-times-far-from-boundaries`). Week tests use times east and west of UTC, and the suite runs under both machine zones (`utc-computation#test-east-and-west`, `#run-tests-in-other-zones`).
- **Data checks and errors:** JMAP data is checked as it arrives (`scrub-on-entry`). The JMAP wrapper reports its own failures; the only distinct ones are "bad token", which the page shows, and "cannot calculate changes", which falls back to a full query (`failure-identity#step-1`, `#step-3`).
- **Token:** The Fastmail API token comes from an environment variable.

Once you answer, I'll write the design and stories to one markdown file.

## Turn 1 (owner)

1: My own feed reader fetches feed.xml. The service doesn't serve the output dir; it's a synced folder that a static host publishes. The checkbox page is localhost only, no login.

2: CLI subcommands (`serve`, `refresh`, `prune`) run by launchd/cron on my Mac. No Docker for now.

3: Subject, sender, date, a text preview, and a link to the email in Fastmail. No full body.

4: All four are out of scope. An unchecked folder keeps its files and just stops updating. "First save" means the first time ever. Re-checking a folder resumes from its stored state with no re-fetch.

5: Only unread emails. Use `Email/queryChanges` with a stored query state per mailbox.

6: (b) calendar: prune moves everything not in the current ISO week. Write one archive file per week, named by the entries' week, and base age on `receivedAt`. Zone, country and locale aren't decided yet; follow your rules (UTC) for now.

7: Use the append-only JSONL events file outside the output dir, with the XML built from it.

8: Save the valid emails and report the bad ones.

9: The service is `mailfeed`. Packages are `fastmail`, `feed` and `selection`.

10: Yes, adopt contract tests against the captured responses.

11: `@playwright/test`.

I agree with all your calls. Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`, but two questions are still open. Stories 0, 1, 3 and 4 can be built now; story 2 needs your answer to the first question, and story 5 needs the second.

**Questions for you** (also in §4 of the file):
1. **The Fastmail link.** Open one email in Fastmail's web app and paste its URL. I don't know the link format, and story 2 needs it for each entry's link. Nothing else waits on it.
2. **Late entries.** An email can reach `feed.xml` after its week already has an archive. For example, prune runs just after midnight on Monday before refresh picks up a Sunday-night email, or an old email is marked unread again. Feed readers usually fetch an archive only once. Which do you want?
   - **(a) A new archive with a suffix** (my recommendation), such as `archive-2026w48-2.xml`, added to the chain like any new archive. Readers see the email, but a file name no longer means exactly one week.
   - **(b) Rewrite the existing archive.** Names stay one per week, but a reader that already fetched that archive never sees the email.
   - **(c) Leave late entries in `feed.xml` for good.** Nothing is lost, but `feed.xml` no longer holds only the current week.

   Until you choose, prune leaves these emails in `feed.xml`. Story 5 is a placeholder for this.

**Calls I made that you didn't settle directly** (each one is marked in the file and can be changed):
- **Fastmail fallback:** When Fastmail can't say what changed since the last refresh, the `fastmail` package fetches all unread emails itself, and emails already in the feed are skipped. This replaces my earlier plan to report it as a distinct error. The guidance says that kind of fallback belongs in the package that talks to Fastmail, so nothing above it sees the failure.
- **Future dates:** Prune only moves weeks before the current one. An email dated later than this week stays in `feed.xml`, because Fastmail's clock and your Mac's can differ around midnight on Monday.
- **Same bytes on every rebuild:** Every command rebuilds all XML from the events file, and only changed files are written. Each file's `updated` time comes from the events, not from when it was written.
- **Folder names:** `/`, `%`, `.` and `..` in mailbox names are escaped. A save that would give two mailboxes the same folder, ignoring case, is refused, since macOS file systems usually ignore case.
- **Page security:** The page refuses a save submitted from another website.
- **Fixtures:** Test responses are captured from your Fastmail account once, with subjects, addresses, names and previews replaced by placeholders, so your mail stays out of the repository.
- **Concurrent runs:** A lock file stops `refresh`, `prune` and a page save from running at the same time.
- **Package for the events file:** The code for the events file sits inside the `internal/mailfeed` package rather than in a package of its own.

**Stories:**
- **Story 0:** The service starts, the Playwright harness and the fake JMAP server run, and the launchd files exist.
- **Story 1:** Choose mailboxes on the nested page.
- **Story 2:** The first save creates `initial-archive.xml` and an empty `feed.xml`.
- **Story 3:** `mailfeed refresh`.
- **Story 4:** `mailfeed prune`.
- **Story 5:** Late entries, waiting on question 2.

I split choosing mailboxes from creating the first feed because together they are well over the size one review can cover.

## Turn 2 (owner)

1: Here's one: `https://app.fastmail.com/mail/Inbox/T4f1c2a9b8e7d6c5a.M7b3e9d2f1a0c4b8e?u=8a3f21c7`. The pattern is `/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`.

2: Go with (a), the new archive with a suffix (`archive-2026w48-2.xml`), linked into the chain like any other archive.

The other calls are fine as you made them.

## Turn 3 (session)

I've updated `mailfeed-design.md` with both answers. All six stories (0–5) can now be built without coming back to you.

**The Fastmail link (§2.7, story 2):**
- Each entry links to `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`, with the account ID taken from Fastmail's session data.
- Story 2's unit test uses your sample URL exactly.

**Late entries (§2.6, §2.9, story 5):**
- An email whose week already has an archive goes into a new archive named with a suffix: `archive-2026w48-2.xml`, then `-3`, and so on.
- That archive joins the newest end of the chain like any other. Existing archives are never rewritten.
- Story 4 keeps late emails in `feed.xml` until story 5 lands, so nothing is lost in between.
- Story 5 makes old events, stored before it lands, read as the first archive of their week, so they still produce the same files.
- Its browser check extends the prune happy-path test rather than adding a third test, which keeps each feature's tests to one happy and one unhappy path. The extended test adds a late 2019 email and checks that `archive-2019w11-2.xml` holds it, `archive-2019w11.xml` is unchanged, and the chain runs through both.

**One fact still open (§4).** Your sample shows `Inbox` as the mailbox part of the link, which could be the folder's name or its role. I don't know what Fastmail puts there for other folders: the name, the full path, or the mailbox ID. For now, story 2 uses the folder's name there. If you paste the URL of an email in a nested folder, only that one link function and its test need to change, and nothing waits on it.

## Turn 3 (owner)

DONE

