# Session S4: the session's turns and the owner's answers

## Turn 1 (session)

I've read all 25 strategies. The project directory is empty, so this is a new Go project with no conventions recorded yet. Before I can design it, I need answers to the questions below. For each one I've given options and the one I'd pick.

**What it's for and who uses it**

1. **Who reads the feeds, and how does the feed reader get the files?** My guess is that you read selected folders, such as newsletters, in a feed reader. How the reader reaches the output directory decides two things: whether the `prev-archive` links are relative or absolute URLs, and whether this service has to serve the files.
   - (a) This service serves the output directory over HTTP.
   - (b) A separate web server or sync tool publishes the directory, and this service only writes files.
   - (c) Something else.
2. **Who can reach the checkbox page?** Only you, on localhost or your LAN, with login out of scope? Or will it be exposed to the internet?
3. **What should a feed entry contain?**
   - (a) The full email body as HTML, so you read the mail in the feed reader.
   - (b) Subject, sender and a short preview, with a link that opens the email in Fastmail.

   I'd pick (a) if the reader is where you read the mail.

**When things run**

4. **What starts refresh and prune?**
   - (a) Buttons on the page.
   - (b) CLI subcommands that you run from cron.
   - (c) A timer inside the service.
   - (d) A mix.

   A timer would be a scheduler the codebase has never run, so it would get its own setup story ("slice 0") with no feature work in it. I'd pick (b) plus buttons.

**What the rules mean**

5. **What counts as "new" on refresh?**
   - (a) Unread mail that arrived in the folder since the last check, judged by Fastmail's received time. This misses mail moved into the folder later.
   - (b) Any unread mail in the folder that has never been put in a feed, tracked by its Fastmail id. This catches moved mail and never adds the same email twice.

   I'd pick (b).
6. **How does prune decide what "older than 1 week" means?**
   - (a) By ISO week. `feed.xml` holds only the current week. Each earlier week with entries gets its own `archive-<year>w<week>.xml`, named for the week its entries belong to. A second prune in the same week does nothing.
   - (b) By rolling 7 days, with the file named for the week prune ran. Two prunes in the same week would produce the same file name and break the chain.

   I'd pick (a). It also matches "feed.xml always points to the current week".
7. **What happens when you uncheck a folder?**
   - (a) Refresh skips it and its files stay. Checking it again carries on where it stopped, with no new initial archive.
   - (b) Checking it again starts over with a new initial archive.

   I'd pick (a).

**Names.** Package names define where each part's job starts and stops, so I'd like you to pick them.

8. **Module and binary name:** `mailfeed` (my pick), `inboxfeed`, or a name of your own?
9. **Package names:**
   - **The part that talks to Fastmail:**
     - `mail` (my pick): mailboxes and messages as this app sees them, with Fastmail and JMAP as hidden details.
     - `fastmail`: open about there being one provider.
   - **The part that writes the Atom files and keeps the archive chain:**
     - `feed` (my pick): one package for both.
     - `feed` plus `archive`: split into two.
   - **The saved checkbox state and the per-folder facts** (when it was first saved, which emails have already gone into a feed):
     - `subscription` (my pick): each checked folder is a subscription.
     - `selection`: only which folders are checked.
   - **The part that runs first save, refresh and prune:**
     - `syndication` (my pick).
     - `mirror`.

## Answer 1 (owner)

t1: (b). This service only writes files, and a separate web server publishes the output directory. Use relative `prev-archive` links.
t2: Only me, on localhost or my LAN. Login is out of scope.
t3: (a), the full email body as HTML.
t4: (d), CLI subcommands for cron plus buttons on the page. No internal timer.
t5: (b), track by Fastmail email id.
t6: (a), by ISO week.
t7: (a). Refresh skips it, its files stay, and it resumes where it stopped.
t8: `mailfeed`.
t9: `mail`, `feed` (one package), `subscription`, `syndication`.

## Turn 2 (session)

Your answers settle everything except one choice. The strategies say I have to ask you this one rather than decide it myself (`scrub-on-entry#step-4`).

**10. A refresh or first save gets a folder's batch of emails from Fastmail. If some emails in the batch are malformed (for example, no id, or a received time that won't parse), what happens to the rest?**

- **(a) Reject the whole batch for that folder.** Nothing is written for that folder on this run. The run reports every bad email by id and field. Other folders still run, because each folder is its own fetch. The folder stays stuck until Fastmail returns clean data.
- **(b) Add the valid emails and report the bad ones.** The good emails go into the feed. Each bad email is reported by id and field and is not recorded as fed, so the next run tries it again.

I'd pick (b). For a personal reading feed, one odd email shouldn't hold back the rest of the folder.

## Answer 2 (owner)

t10: (b). Add the valid emails to the feed, and report each bad one by id and field without marking it as fed, so the next run retries it.

## Turn 3 (session)

I've written the design and the stories to `mailfeed-design.md`. Every design choice in it says who decided it: your answer (t1–t10), or a cited `strategy#step`.

These are the calls I made myself. You can overrule any of them:

- **When an email counts for prune (5.9):** prune groups an email by the week it entered the feed, not the week Fastmail received it. Otherwise an email moved into a folder late could go straight into an archive, and your feed reader would never show it, since readers only check `feed.xml`.
- **State location (4.2):** the checkbox selections and the list of emails already fed live in a separate state directory (`--state-dir`). They stay out of the output directory because your web server publishes everything there.
- **Folder paths stay fixed (4.5):** a folder's output directory is set at its first save and doesn't move if you later rename the mailbox in Fastmail. That keeps your feed reader's subscription URLs working.
- **Week time zone (8.1):** ISO weeks are worked out in UTC. Name a zone if you want weeks to follow your local midnight instead.
- **Stopped runs and overlap (7.1–7.3):**
  - No feed file is ever left half-written.
  - The files are written in a fixed order, so a run that stops partway recovers cleanly on the next run, with no duplicate entries.
  - Only one save, refresh or prune runs at a time. A second one stops at once with a message, and cron simply tries again next time.
- **Test responses are hand-written (9.5):** the fake Fastmail responses follow the JMAP standard's shapes rather than being recorded from your account. Recordings would put your private mail into the repository.
- **Testing your "Playwright E2E" requirement (9.2):** these tests start the real binary, drive the page in a browser, and run the `refresh` and `prune` commands. A fake JMAP server stands in for Fastmail, and the build agent chooses how to make it.
- **Order of the stories (2.4):** refresh and prune come as cron commands before their page buttons, because cron is what you'll use every day. You can reorder them.

There are 8 stories:

| Slice | What you get |
|---|---|
| 0 | Setup: the project builds, serves a page, and a Playwright test loads it |
| 1 | Your Fastmail mailboxes shown as a nested checklist |
| 2 | Saving which folders you've ticked |
| 3 | First save creates the folder's `initial-archive.xml` and empty `feed.xml` |
| 4 | `mailfeed refresh` from cron |
| 5 | Refresh button on the page |
| 6 | `mailfeed prune` from cron |
| 7 | Prune button on the page |

Each story has one happy-path and one failure-path Playwright test, plus the unit and contract tests it needs.

## Answer 3 (owner)

DONE
