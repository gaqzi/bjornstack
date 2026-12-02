# Session S06

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I read the guidance that applies here: packaging, boundary communication, UTC, time in tests, the testing layers, slicing, failure identity, scrub on entry and the Design for Replay tenet. Most of the design can be decided from that guidance. Before I write anything, I need your answers to these:

**Purpose and scope**

1. **Who reads the feeds, and how do they get them?** For example, you in a feed reader, with this service serving `output/` over HTTP, or another web server or sync tool publishing the directory. This decides whether `prev-archive` links are relative paths or absolute URLs, and whether serving the feeds is part of the service.
2. **What starts refresh and prune?**
   - (a) A CLI subcommand, e.g. from cron
   - (b) A button in the web UI
   - (c) A timer inside the service
   - (d) Some mix of these

   Whether refresh and prune can run at the same time depends on this.
3. **Out of scope: should the service ever change anything in Fastmail?** For example, marking items read once they're in the feed. Or is it read-only?

**What an entry is**

4. **What does each Atom entry contain?**
   - (a) Subject, sender, date and the JMAP `preview` snippet
   - (b) The full HTML or text body
   - (c) (a) plus a link that opens the message in Fastmail's web UI
5. **What counts as a "new email" for refresh?**
   - (a) Any email that has arrived in a selected mailbox since the last check, including ones a rule or you moved there later, read or unread
   - (b) Only new *unread* emails, to match the initial fetch

**Prune and weeks.** Your prompt can be read two ways, and the answer changes the archive files:

6. **Which rule decides what prune moves?**
   - (a) **Rolling 7 days:** entries older than 7 days move out, into archive files named after each entry's own ISO week. One prune can write several archive files, chained in order.
   - (b) **Calendar week:** feed.xml holds only the current ISO week. Each earlier week's entries move into their own `archive-YYYYwWW.xml`.
   - (c) Something else
7. **An entry's age comes from which time?**
   - (a) The email's `receivedAt` in Fastmail
   - (b) When this service added it to the feed

   The two differ for mail moved into a folder late, and for the initial archive.

**Folder lifecycle**

8. **What happens when you uncheck a folder that already has feeds?**
   - (a) Keep its files and stop refreshing it
   - (b) Delete its directory

   And when you re-check it later: does it get a fresh initial archive of all unread mail, or does it carry on from where it stopped?

**Names.** Here are the package names I'd suggest. Pick from each set or give your own:

9. **The Fastmail/JMAP side** (wraps JMAP and turns it into our own types):
   - `mailbox`: covers mailboxes and the emails in them
   - `mail`: broader; mailboxes, messages and fetching
   - `fastmail`: names the provider, not the domain
10. **The Atom side** (builds entries, feed documents and the archive chain):
    - `feed`: covers feed.xml and the archive files
    - `atom`: names the format
    - `archive`: names only the chain
11. **The saved checkbox state and the per-folder "last checked" marker:**
    - `subscription`: the folders you follow
    - `selection`: names only the checkbox state

**Tooling**

12. **Playwright in Node or in Go?**
    - (a) Node `@playwright/test`, the standard runner, which adds a Node toolchain
    - (b) `playwright-go`, so the whole project stays on Go

These I'll decide from the guidance unless you object:

- ISO weeks are worked out in UTC (utc-computation#utc-unless-one-zone-matters).
- The E2E suite runs the real service against a fake JMAP server that replays captured responses (testing__black-box-integration#real-inside-stub-outside).
- Each run records what it did (folder selected, entries added, entries archived) as stored events, and the XML files are rebuilt from those events. A run that stops halfway can then just be run again (Design for Replay tenet).
- Each package's own feed files have a single owner (boundary-communication#single-owner).

## Turn 1 (owner)

t1: Me, in a feed reader. A separate web server publishes `output/`, so use relative `prev-archive` links. Serving the feeds is not part of the service.
t2: (d). Refresh and prune are CLI subcommands run from cron, and the web UI also has a button for each. They must never run at the same time, so use a lock.
t3: Read-only. The service never changes anything in Fastmail.
t4: (c). Subject, sender, date, the preview snippet, and a link that opens the message in Fastmail.
t5: (b). Only new unread emails, to match the initial fetch.
t6: (b). Calendar week: feed.xml holds only the current ISO week, and each earlier week goes into its own `archive-YYYYwWW.xml`.
t7: (a). The email's `receivedAt`.
t8: (a). Keep its files and stop refreshing it. If I re-check it later, it carries on from where it stopped instead of starting a fresh initial archive.
t9: `mailbox`
t10: `feed`
t11: `subscription`
t12: (b). `playwright-go`, so the project stays all Go.
No objections to the four items you'll decide from the guidance.

## Turn 2 (session)

Thanks. Your answers settle most of the design. Seven choices are still open, and only you can settle them:

**Names**

1. **Coordinating package.** This package runs save, refresh and prune: it takes the lock, reads the clock once, asks `mailbox` for mail and hands the results to `feed` and `subscription`. Those three domain packages never import each other. Options:
   - `mirror`: copies the selected mailboxes into feeds
   - `relay`: passes mail on to the feeds
2. **The stored events.** This is an append-only JSON Lines file of what each run did (folder subscribed, entries added, week archived). The feed files are rebuilt from it. Options:
   - `journal`: covers appending, reading and per-projection checkpoints
   - `ledger`: the same scope, with an accounting feel
3. **Project, module and binary name**, e.g. `mailfeed`, `fastfeed`, or your own.

**Facts and behaviour**

4. **Fastmail message link.** Please paste a link to any message, copied from Fastmail's web UI, with the ids left in or replaced. I need the URL format for the entry link.
5. **The lock is held when a second run starts.** For example, cron's refresh fires while you clicked Prune.
   - (a) Fail at once with "busy". The CLI exits non-zero, the UI says a run is in progress, and cron's next tick tries again.
   - (b) Wait for the lock, with a timeout of a few minutes, then fail.
6. **A refresh finds an unread email whose week has already been archived.** This happens when an older message is moved into the folder late.
   - (a) It goes into feed.xml anyway, and the next prune puts it in a **new** archive for that week. That archive is chained in again, and the old one stays unchanged because archive documents are meant to be stable.
   - (b) The next prune rewrites the existing `archive-YYYYwWW.xml` to add it.
   - (c) It stays in feed.xml until the current week ends, and is archived with the current week.
7. **Bad records from Fastmail.** Say a refresh gets 30 unread emails and one has no `receivedAt` or a broken `from`:
   - (a) Save the 29 valid ones and report the bad one
   - (b) Reject that folder's refresh and save nothing for it

   Other folders go ahead either way.
8. **Directory names when a folder is renamed in Fastmail.**
   - (a) The output path is fixed when you first select the folder, so a rename never breaks your feed reader's subscription URL.
   - (b) The path follows the current name and moves with it.

   Either way, characters that aren't safe in a path are replaced, e.g. `/` becomes `-`.

## Turn 2 (owner)

1: `mirror`.
2: `journal`.
3: `mailfeed` for the project, module and binary.
4: `https://app.fastmail.com/mail/Inbox/Tf1a2b3c4d5e6f7a8.M0123456789abcdef01234567?u=abcd1234` (ids replaced; the path segment is the mailbox name, then `T<threadId>.M<emailId>`, then `?u=<accountId>`).
5: (a). Fail at once with "busy".
6: (a). Put it in a new archive for that week and leave the old archive unchanged.
7: (a). Save the 29 valid ones and report the bad one.
8: (a). The path is fixed when the folder is first selected.

## Turn 3 (session)

I've written the design and six stories to `mailfeed-design.md`. Each design choice says who decided it: a cited strategy step, or your answer (R1.n for the first round of questions, R2.n for the second).

**Design highlights**
- **Packages:** `mailbox`, `subscription`, `feed`, `journal` and `mirror`, with the CLI and web UI in `cmd/mailfeed`. The three domain packages never import each other; `mirror` connects them.
- **Nothing like a "last checked" time is stored.** An email counts as new when it is unread and its id hasn't been added to that folder yet. This also gives your "re-checking carries on where it stopped" for free.
- **The journal is the record of what happened.** It is an append-only JSON Lines file in `--state-dir`, which must not be inside `output/` because your web server publishes that directory. Every file under `output/` is rebuilt from it, so a run that stops halfway is put right by the next one.
- **The lock** lives in the state dir. When a second run starts while it's held, that run fails at once and exits with code 75, which cron understands as "try again later".
- **Weeks are calendar weeks in UTC**, based on each email's `receivedAt`. A late email for a week that's already archived gets a new suffixed archive (`archive-2026w47-2.xml`) at the head of the chain, and the old archive is never rewritten.
- **The tests you called "E2E" stub Fastmail.** Under the guidance that makes them black-box integration tests. They run the real binary with playwright-go against a fake JMAP server inside the test process, which mailfeed reaches through `--session-url`, so the shipped binary has no test hooks.

**Stories**
- **0:** the project builds and serves a page, and one browser test sees it. This is setup only, because the project is new.
- **1:** see the nested mailbox checklist.
- **2:** your folder selection is remembered.
- **3:** the first save of a folder creates its feeds.
- **4:** refresh.
- **5:** prune.

Choosing folders and receiving their feeds are split into stories 2 and 3 because together they would be about 800 lines, too large to review as one change.

**Still to check**
- **Fastmail links for nested folders.** Your example link used Inbox, so for nested folders I assumed the link uses the folder's own name (`Go` rather than `Lists/Go`). Story 3 includes checking one such link by hand against real Fastmail.
- **Your Fastmail account id will be visible.** The `?u=<accountId>` part of every entry link ends up in the files your web server publishes. That follows from the link format you gave, but you may want to know it's there.

## Turn 3 (owner)

DONE

