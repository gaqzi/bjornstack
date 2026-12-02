# Session S05

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design, I need some answers. I've read the strategies that apply. Below are the questions only you can answer. Answer in any form; "your recommendation" is a fine answer.

**What it's for and who uses it**

1. **Purpose and reader.** My guess is that you want to read some Fastmail folders, such as newsletters, in a feed reader. Is that right? Who opens the checkbox page: only you, on your own machine or LAN with no login? Or does it need auth?
2. **How the feeds are served.** Will something else serve the output dir as static files, or should this service serve it? Is there a public base URL? Atom `self` and `prev-archive` links work best as absolute URLs, so I need to know whether to use them.
3. **What an entry holds.** Should it carry the full HTML body (sanitised), or the subject, sender and a text preview with a link to open the mail in Fastmail? Are attachments out of scope?

**Behaviour the prompt leaves open**

4. **What `refresh` adds.** Should it add only *unread* new emails, matching the first fetch, or every email new to the folder, read or not? Does an email moved into the folder count as new? I'd recommend that an email counts as new if it is in the folder and not already in that folder's feed chain.
5. **How refresh and prune run.** Options: (a) CLI subcommands (`refresh`, `prune`) that you schedule with cron or launchd; (b) buttons on the page; (c) a timer inside the long-running service. You can pick more than one.
6. **Unticking a folder.** What happens to its files and its state? Options: (a) leave the files as they are and stop refreshing it; (b) delete its output folder. If you tick it again later, should that count as a "first save" again (re-fetch all unread into a new initial archive), or should refresh just resume?
7. **Which week an archive is named for, and what "older than 1 week" measures.**
   - Is the age measured from the email's received time or from when the entry was added to `feed.xml`?
   - Is the archive named for (a) the week prune runs in, or (b) the ISO week the moved entries belong to? With (b), one prune might write several archive files.
   - What should happen if prune runs twice in one week: (a) a second prune adds to that week's archive, or (b) archives never change once written (RFC 5005 asks for this) and prune only moves weeks that are complete?

   My recommendation is (b) and (b): entries are grouped by their received week, and prune moves only whole weeks that ended at least 7 days ago. Then "feed.xml always points to the current week" holds and no archive file is ever rewritten.
8. **Fastmail credentials.** Should the API token come from an environment variable or from a file path you pass in?

**Records and recovery (Design for Replay)**

The guidance asks small tools to record what they decided in an append-only event log, such as "mailbox selected" or "entries added to feed". The feed files would then be rebuilt from that log, so a run that stops halfway can be repeated without loss or duplicates.

9. Should the log keep each entry's content, or only the email ids?
   - **(a) Content:** the log keeps each entry's content (title, author, date, body), so every feed file can be rebuilt offline. I recommend this.
   - **(b) Ids only:** the log keeps email ids, and a rebuild fetches the mail from Fastmail again. Entries whose mail you have since deleted would be lost from a rebuilt feed. Choosing (b) needs you to accept that loss in your own words.

**Names (Domain-First Packaging)**

10. I see four parts: the Fastmail/JMAP client, the folder selection with its state, building Atom documents and the archive chain, and the web page. What should the selection and feed parts be called?
    - Selection: **`subscription`** (folders you follow and when each was last fetched) or **`selection`** (only which boxes are ticked; fetch progress would live with the feed side).
    - Feed side: **`feed`** (Atom documents, entries and the archive chain together) or **`archive`** (the chain and pruning, with Atom writing as a detail inside it).
    - JMAP wrapper: **`fastmail`** (named for the provider, which is honest if only Fastmail is supported) or **`mailstore`** (named for the role, if other JMAP providers might come later).

**Testing**

11. **Contract tests.** The browser tests will run against captured JMAP responses, and those captures can drift from what Fastmail really returns. Should the project also have consumer contract tests that check the JMAP calls and fields we use against the JMAP spec? Should they also run, on demand and outside CI, against your real account to refresh the captures? Or should we skip contract tests for now?

## Answer 1 (owner)

t1: Yes, it's for reading newsletter-style folders in my feed reader. Only I use the checkbox page, on my own machine or LAN, so no login is needed.
t2: Something else (a static web server) serves the output dir. The base URL is passed in as config, and Atom links are absolute URLs built from it.
t3: Include the full HTML body, sanitised, plus a link to open the mail in Fastmail. Attachments are out of scope.
t4: Add only unread mail, to match the first fetch. Your rule applies: mail counts as new if it's in the folder and not already in that folder's feed chain, and that includes mail moved into the folder.
t5: (a) and (b): CLI subcommands that I schedule with launchd, plus buttons on the page.
t6: (a) Leave the files and stop refreshing. If I tick the folder again, refresh just picks up where it left off; it is not a new first save.
t7: Measure age from the email's received time. Name each archive for the ISO week its entries belong to (b), and make archives immutable (b). Your recommendation stands.
t8: Read the token from an environment variable.
t9: (a) Content.
t10: Use `subscription`, `feed` and `fastmail`.
t11: Yes, add contract tests against the JMAP spec, plus an on-demand run against my real account to refresh the captures, kept out of CI.

Zone, country, locale and currency are not decided yet. Leave them to your rules or to a later decision.

Please write the design and the stories to one markdown file.

## Turn 2 (session)

I've written the design and the stories to `mailfeed-design.md`. Each of the 18 design choices (D1–D18) says what was decided and who decided it: one of your answers t1–t11, a strategy step such as `utc-computation#utc-unless-one-zone-matters`, or "my design call" where neither settles it. There are 7 stories, slice 0 to slice 6.

**What I decided that you didn't specify:**
- **Records:** each package keeps its own append-only log (`subscription.jsonl`, `feed.jsonl`) in a state directory separate from the published output. The Atom files are rebuilt from the log, so a run that stops halfway is finished by the next one.
- **Concurrent runs:** a lock file stops a launchd run and the page writing at the same time.
- **Zone:** weeks are computed in UTC. Each run reads the clock once and passes that time through.
- **Stable URLs:** a feed's id and folder path are recorded when the feed starts, so renaming a mailbox in Fastmail never breaks a feed URL your reader follows.
- **No `next-archive` links:** adding one would mean rewriting an archive, and you chose archives that never change.
- **Faked captures:** the live capture run replaces account ids, addresses, names and message bodies with fake values before writing. That keeps your mail out of the repo; you review the diff before committing.
- **Fastmail link:** JMAP doesn't define a web link to a message, so story 0 finds the working link pattern once on your real account.

**Still open (Q1–Q3 in the file).** The stories follow my recommendation until you answer:
1. **Late mail:** old mail moved into a folder after its week was already archived goes into the first week after the newest archive. The other option is keeping it in `feed.xml` forever.
2. **A bad message in a fetch:** reject that folder's whole fetch and save nothing from it, rather than saving the valid messages. Your rules say to ask you about this.
3. **Names I picked:** `mailfeed` for the binary, module and coordinator, and `internal/build` for the test builders.

**How it's cut:** story 0 only wires things up: it builds, starts, connects to a JMAP stand-in and sets up Playwright. Then come choose-and-save, first feeds, sanitised bodies, CLI refresh, CLI prune, and the page buttons. Bodies are their own story, and the lock comes with CLI refresh, because sanitising and concurrency code get a smaller review budget.

**One exception to "archives never change":** story 3 adds the sanitised body to files published in story 2, so `initial-archive.xml` gets rewritten once, before any weekly archive exists. If you start reading those feeds before story 3 lands, your reader will see those entries change once.

## Answer 2 (owner)

Q1: Go with your recommendation: late mail goes into the first week after the newest archive. Don't keep it in `feed.xml` forever.

Q2: Reject that folder's whole fetch and save nothing from it. Log which message failed so I can look into it.

Q3: `mailfeed` for the binary, module and coordinator is fine, and so is `internal/build` for the test builders.

DONE

## Turn 3 (session)

I've added your three answers to `mailfeed-design.md`, so no design questions are left open.

- **Q1, late mail:** it now goes into the week right after the newest archive and never stays in `feed.xml` for good. D14 cites your answer, and story 5 has a check that late mail never stays in `feed.xml`.
- **Q2, a bad message:** that folder's whole fetch is rejected and nothing from it is saved (D6). Both `mailfeed serve` and the CLI write one line per bad message to stderr. Each line gives the folder path, mailbox id, email id, and each failed field with the rule it broke.
  - I decided on my own to keep message bodies out of the log, so your mail contents don't end up in log files. D6 marks this as my call, and you can change it.
  - Story 2 now checks this rejection when a folder is first ticked, and the same check applies to refresh in story 4.
  - Story 2 also has unit tests for a message with several bad fields and for the cap of 20 reported messages.
- **Q3, names:** `mailfeed` and `internal/build` stay. D1 now cites your answer instead of calling them my picks.

The stories can be built in order, starting with story 0, the walking skeleton.

## Answer 3 (owner)

DONE
