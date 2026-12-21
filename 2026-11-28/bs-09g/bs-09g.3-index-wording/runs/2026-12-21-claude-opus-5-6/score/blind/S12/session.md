# Session S12

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I have five questions before I can write the design. I haven't written a file yet, because these answers change what gets built.

**1. What are the feeds for, and who reads them?**
For example, you in a feed reader, other people, or a program. How does the reader get the files: from this service over HTTP, from another web server or synced folder, or straight from disk? This decides how much of each email goes in an entry, whether archive links are relative or absolute, and what access protection is needed.

**2. Which emails does refresh add?**
The first save takes only unread mail. For later refreshes, should it add:
- **a)** every email that arrived since the last check, even if you've already read it elsewhere
- **b)** only those still unread at refresh time

**3. What starts refresh and prune?**
Options are a button on the page, a command that cron can run, a schedule inside the service, or some mix. If it's a schedule, how often?

**4. When does an email leave `feed.xml`?**
"Older than 1 week" and one archive per ISO week conflict if prune runs midweek. On Wednesday of week 52, only Monday's and Tuesday's mail from week 51 is over a week old. Thursday's prune would then have to reopen `archive-2026w51.xml`, which feed readers may already have fetched and treat as final.
- **a) Whole weeks (my recommendation):** once an ISO week has ended, all its mail moves together. Each archive is written once, and `feed.xml` holds only the current week. Sunday's mail can move after just a day.
- **b) Whole weeks, a week later:** a week moves once all its mail is over 7 days old. Archives are still written once, but `feed.xml` holds up to two weeks.
- **c) Strict 7 days:** mail moves as soon as it's 7 days old, and existing archives get added to.

**5. What happens when you untick a folder you had saved?**
- **a)** Its files stay and it stops updating. Ticking it again picks up where it left off, including mail that arrived in between.
- **b)** Its files stay, but ticking it again skips the mail in between.
- **c)** Its files are deleted, and ticking it again starts over.

**Already settled (correct me if any of these are wrong):**
- **ISO weeks use UTC**, not the server's zone (`utc-computation#utc-unless-one-zone-matters`). If you want weeks to turn over at your own midnight, tell me the zone.
- **The first story only proves the wiring**, because this is a new service: it builds, starts and shows a page in the Playwright test (`thin-vertical-slice#needs-slice-zero`).
- **The Playwright tests run the real service** with only Fastmail replaced (`testing#layer-by-what-you-verify`). How to replace it is left to the building agent, as you asked.

Once I have your answers, I'll come back with name options for the service and its packages, since those depend on what the feeds are for. Then I'll write the design and stories.

## Answer 1 (owner)

t1: They're for me alone, reading my newsletters and other mail in my own feed reader. A separate web server I already run serves the output directory, so use relative archive links and put the full email body in each entry; access protection is handled by that web server, not this service.
t2: a) Every email that arrived since the last check, even if I've already read it elsewhere.
t3: Both a button on the page and a command cron can run, for refresh and for prune. No schedule inside the service.
t4: a) Whole weeks. Each archive is written once and `feed.xml` holds only the current week; Sunday's mail moving after a day is fine.
t5: a) Its files stay and it stops updating; ticking it again picks up where it left off, including the mail in between.
Settled items: the zone is not decided yet, so keep UTC under your rule. The wiring-only first story and running the real service with only Fastmail replaced are both right. Put the design and stories in one markdown file.

## Turn 2 (session)

Those answers settle most of the design. Five questions are left: two on names, and three your answers opened up.

**1. What should the service be called?** It's also the command cron runs, as in `<name> refresh`.
- **`mailfeed`** (my pick): says mail goes in and feeds come out
- **`newsfold`**: newsletters by folder, but undersells your other mail
- **`folderfeed`**: stresses one feed per folder, but doesn't mention mail

**2. What should the packages be called?**
- **Which folders you've ticked and where each left off:** `subscription` (my pick, what you follow and how far you've got), or `selection` (only the ticks, so the position fits less well)
- **Folders and emails as read from Fastmail:** `mailbox` (my pick, the folder tree and its mail, with JMAP hidden inside), or `fastmail` (everything about that provider)
- **Entries, `feed.xml`, archives and their links:** `feed` (my pick, covers the whole chain), or `feed` plus a separate `archive` (splits the prev-archive links across two packages)

**3. If one email can't be read properly, what happens to the rest?**
- **a)** Add the good ones, report the bad one by subject and ID, and try it again next refresh (my pick)
- **b)** Add nothing from that folder until it's fixed

**4. What about images and attachments?** Images linked from the web work either way. Images embedded in the email would show as broken unless they're handled.
- **a)** Save embedded images beside the feed and list attachments by name only (my pick)
- **b)** Save both, with links to the attachments
- **c)** Leave out both

**5. If you rename or move a ticked folder in Fastmail, what happens to its output folder?**
- **a)** It keeps its original path, so your reader's subscription keeps working (my pick)
- **b)** It moves to match Fastmail, and you resubscribe

**Settled by your answers (correct me if any are wrong):**
- **An email's week is the week it was added to the feed**, not the week it arrived. Otherwise, mail picked up late could belong to an archive that's already written, and you want each written once. Entries still show the arrival date. After a long gap, older mail goes into the archive for the week it was picked up.
- **Mail you move into a ticked folder counts as new.** Each email is added only once per folder.
- **The service keeps its own copy of each email it adds**, so feeds can be rebuilt even if you delete the mail in Fastmail (`tenets/design-for-replay.md`).
- **The page is reachable only from the machine it runs on by default**, because it has no login. The address is configurable.

You can answer with just the letters and names, or say "your picks". Then I'll write the file.

## Answer 2 (owner)

t1: `mailfeed`.
t2: Your picks: `subscription`, `mailbox` and `feed`.
t3: a. Add the good ones, report the bad one by subject and ID, and retry it next refresh.
t4: a. Save embedded images beside the feed and list attachments by name only.
t5: a. Keep the original path so my reader's subscription keeps working.
The settled points are all correct. The time zone that decides where a week starts and ends isn't decided yet, so leave that to your rules or a later decision. Go ahead and write the design and stories to one markdown file.

## Turn 3 (session)

I've written the design and stories to `/home/ba/workspace/bjornstack-evals/live/jc8k1-w-3/mailfeed.md`. It has 36 design choices, each marked with your answer or the strategy step that settled it, and six stories:

| # | Story |
|---|---|
| 0 | The service starts and reaches Fastmail (wiring only) |
| 1 | Tick folders and read their unread mail as feeds |
| 2 | See embedded images |
| 3 | Refresh, by button and command |
| 4 | Prune, by button and command |
| 5 | Rebuild the feeds from mailfeed's own record |

**I decided these without asking, so check you agree:**
- **Images come before refresh.** Archives are written once, so mail added before the image story never gets its embedded images. Wait until story 2 is done before ticking folders you care about.
- **I added a `mailfeed rebuild` command.** You agreed feeds should be rebuildable, and this is how you'd do it. You can drop story 5 without affecting the others.
- **A bad email from the first save goes into `feed.xml` later**, once it can be read, because `initial-archive.xml` is already final.
- **Bad emails don't make the cron command fail.** They're printed as errors, but only a failed run, such as Fastmail being unreachable, returns a failure code.
- **Embedded SVG images are listed by name, not saved**, because they can contain scripts and your web server would be serving them.

**Still open (none of these blocks the work):**
- **Time zone for weeks:** the file records this as undecided, with UTC used for now under the strategy rule. It's easiest to change before your first prune.
- **Relative image links:** some feed readers may not load them. Story 2 includes a check in your own reader.
- **Deleting stored mail:** mailfeed keeps its copy of every email it adds, with no way yet to remove one. If you want that, it needs its own story.

## Answer 3 (owner)

DONE
