# Session S1: the session's turns and the owner's answers

## Turn 1 (session)

I've read all 25 strategies. The project is empty: there's no code and no `.bjornstack/conventions.md`. Most of the design is settled by the guidance and your brief, and I'll write those decisions up as calls in the document. Only you can settle the questions below. Where I have a recommendation, it's marked.

**1. Who uses it, and where does it run?**
I assume you're the only user and you read the feeds in a feed reader. Two facts I need:
- **Serving the feeds:** does this service serve the output directory over HTTP, or does something else publish it (nginx, a synced folder, etc.)?
- **Protecting the page:** the checkbox page controls your mail account. Should it listen on localhost only, or does it need its own login?

**2. What starts refresh and prune?**
- (a) Buttons on the page
- (b) CLI subcommands (`<binary> refresh`, `<binary> prune`) for cron to run
- (c) A schedule built into the service. If so, what interval?
- Some mix of these.

**3. How does prune decide what is "older than 1 week"?**
Two parts:
- **What gets moved:**
  - (a) *Calendar weeks.* Every entry from before the current ISO week moves into the archive for the week it falls in. If prune hasn't run for three weeks, it creates three archives, chained oldest first. That matches "feed.xml always points to the current week."
  - (b) *Rolling 7 days.* Entries older than 7 days move into one archive named for the week prune runs.
- **Which time is an entry's age measured from:**
  - (i) when this service added the entry to the feed (our clock)
  - (ii) the email's `receivedAt` (Fastmail's clock)

Recommended: **(a) + (i)**. With (ii), an old email moved into a folder today would land straight in a long-closed week's archive, out of order in the chain.

**4. What counts as "new" for refresh?**
- (a) Every email that reached the folder since the last check, read or unread
- (b) Only emails that are still unread

Should emails moved into the folder from elsewhere count as new? Recommended: (a), counting only newly received mail. That's a simple `receivedAt` query, and duplicates are skipped by email id.

**5. What goes in each feed entry?**
- (a) Subject, sender, date and Fastmail's ~256-character preview, plus a link to the message in Fastmail's web app
- (b) The same plus the full body. HTML bodies would then need cleaning before they go into the feed.

**6. What happens when a folder is unchecked, and later checked again?**
- **On uncheck:** stop refreshing it and keep its files, or delete its files?
- **On re-check:** is that a "first save" again (a fresh `initial-archive.xml`), or does refresh carry on from where it stopped?

**7. Malformed emails from Fastmail**
Scrub-on-entry#step-4 needs your call here. Say one email in a folder has no id or an unreadable date:
- (a) save the valid ones and list the skipped ones on the page
- (b) reject that folder's whole run so nothing is written

**8. Names**
- **Binary / project:** e.g. `mailfeed`, `inboxfeed`, or your choice.
- **The package that talks to Fastmail and hands out mailboxes and messages:**
  - `mail` (`mail.Mailbox`, `mail.Message`). It names the domain, with Fastmail as the one implementation behind it.
  - `fastmail` (`fastmail.Mailbox`). It names the provider; honest, since there will only ever be one.
- **The package that owns which folders are checked and when each was last checked:**
  - `subscription`: a folder you've subscribed to, with its last-check marker.
  - `selection`: narrower; just the checkbox state.
- **The package that coordinates first save, refresh and prune across the others:**
  - `mirror` (`mirror.Refresh`, `mirror.Prune`): mirrors mailboxes as feeds.
  - `syndication`: publishes mail as feeds.

Once you've answered, I'll write the design (calls with their citations, plus your answers) and the stories into one markdown file.

## Answer 1 (owner)

t1: Just me, read in a feed reader. The service serves the output directory over HTTP itself, and it listens on localhost only, no login.

t2: Mix of (a) and (b): buttons on the page, plus `refresh` and `prune` CLI subcommands for cron. No built-in schedule.

t3: (a) + (i), calendar weeks measured from when the service added the entry.

t4: (a), every newly received email, read or unread. Mail moved in from elsewhere doesn't count. Dedupe by email id.

t5: (a): subject, sender, date, preview, and a link to the message in Fastmail's web app. No full body.

t6: On uncheck, stop refreshing and keep the files. On re-check, refresh carries on from where it stopped; no new initial-archive.xml.

t7: (a): save the valid ones and list the skipped ones on the page.

t8: The binary is `mailfeed`. Packages: `fastmail`, `subscription`, `mirror`.

Zone, country, locale and currency aren't decided yet, so leave those to the session's rules or a later decision. Please put the design and the stories in one markdown file.

## Turn 2 (session)

I've written the design and the stories to `mailfeed-design.md`. Every choice names who made it: your answer (t1–t8), the brief, or the strategy step behind it.

**One thing you need to provide before story 2:** a real message URL from Fastmail's web app, with private parts replaced (F12). JMAP gives no web link, so I can't know its form. Everything else is settled.

**Calls I made that you may want to correct:**
- **Prune covers unchecked folders too** (F9). You keep their files, and it keeps "feed.xml holds only the current week" true everywhere.
- **Folder paths are fixed when a feed starts** (O8). Renaming a mailbox in Fastmail doesn't move its folder, so your feed reader's subscription keeps working.
- **One run at a time** (O2). The page and cron can overlap, so each run takes a lock file in the state directory; a second run waits.
- **Entry age is stored in Atom's `updated`** (F11). `updated` holds when mailfeed added the entry, and `published` holds the email's `receivedAt`.
- **Week numbers are two digits**, e.g. `archive-2026w05.xml` (F8), so the files sort in order.
- **Weeks are cut in UTC** (T1). No zone is decided yet, so this can change later.
- **Your "E2E" tests count as black-box integration tests** in the guidance's terms (X1). The real binary is driven through the browser and CLI with Fastmail stubbed. The stub is a small server inside the Playwright suite, answering from hand-written JMAP JSON in `testdata/jmap/`. The Go contract tests for `fastmail` use the same files.
- **Failures in one folder don't stop the others** (I5). Refresh and prune report each mailbox on its own, and the CLI exits non-zero if any failed.
- **Package and builder names:** the page handlers live in `cmd/mailfeed`, with no `web` package (S6). The feed package is `feed` (S4), and the test-data builders' entry point is `a` (X7).

**Stories:**
- **0 (slice 0):** the binary, the Playwright harness and the stub. The page shows "Connected as <user>".
- **1:** the nested mailbox list with checkboxes; saved choices survive a reload or restart.
- **2:** the first save starts a feed: folders, `initial-archive.xml` and `feed.xml`. It's close to the 500-line review limit but kept whole, because no smaller cut leaves something you can use.
- **3:** the refresh button.
- **4:** `mailfeed refresh`.
- **5:** the prune button.
- **6:** `mailfeed prune`.
- **7:** malformed records are skipped and listed (your t7).

I put the buttons before the CLI commands; swap them if cron matters more to you.

## Answer 2 (owner)

F12: a message link looks like `https://app.fastmail.com/mail/Inbox/T1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=abcd1234`, where the parts are mailbox name, then thread ID and email ID, then user ID. Your other calls are fine as they are, and buttons before CLI is right.

DONE

## Turn 3 (session)

I've added the message link to `mailfeed-design.md`, so nothing in the design is open now:

- **F12** now holds your link form. Recording it in the design is your decision.
- **I2:** each email's thread id is now a required field, checked when the email comes in from Fastmail, because the link needs it.
- **Story 2** has an acceptance criterion with your example link worked out in full. Its unit tests now build the link for a mailbox name containing a space and a `/`.

Your example doesn't settle two things, so I've written them down as assumptions:

- **The `u=` value** is assumed to be your Fastmail account id without its leading `u` (account ids look like `uabcd1234`).
- **For a nested mailbox**, the link is assumed to use just that mailbox's own name, not its full path.

If either is wrong, the fix is in one place in the `fastmail` package, and its contract test will show it. Opening one feed entry's link after story 2 lands will confirm both.

The other calls and the story order (buttons before CLI) stay as written.

## Answer 3 (owner)

DONE
