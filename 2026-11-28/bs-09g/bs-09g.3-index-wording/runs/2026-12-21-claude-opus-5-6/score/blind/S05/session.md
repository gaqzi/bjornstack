# Session S05

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

This is a new project with no recorded conventions. The guidance and your prompt settle a good deal, but I need these answers before I write the design.

**1. What is it for, and who reads the feeds?** For example, reading newsletters in a feed reader, or keeping an archive. Which reader do you use, and how does it reach the files: from local disk, or over HTTP from a server (at what base URL)? This decides the form of the links, how much depends on the reader following `prev-archive`, and whether the service must serve the feeds itself.

**2. What starts refresh and prune?**
- a) Buttons on the page
- b) CLI commands you run from cron
- c) A schedule inside the service
- d) Some mix of these

Will only you use the page, on your own machine, or does it need a login?

**3. Which emails should refresh add?**
- a) Every email that is new in the folder since the last check, even if you've already read it
- b) Only those still unread when refresh runs

**4. What goes in a feed entry?** Is it the full HTML body, plain text, or just subject, sender and a preview? Should it link back to the email in Fastmail?

**5. Do you delete emails from these folders, or does Fastmail expire them?** By default I'd store only email IDs and fetch the content again if a feed has to be rebuilt. If emails disappear, I need to store the content too, or you need to accept that those entries can't be rebuilt.

**6. When does an item leave `feed.xml`?** "Older than 1 week" and "always points to the current week" can disagree. Take a prune on Monday 21 Dec 2026 (week 52), with items from Wed 9 Dec (w50) and Tue 15 Dec (w51):
- a) **Calendar weeks:** both move, into `archive-2026w50.xml` and `archive-2026w51.xml`. A Sunday item can leave the feed on Monday.
- b) **Strict 7 days:** only the 9 Dec item moves. A midweek prune can split a week, so an archive may have to be reopened later.
- c) **Whole weeks, once every item is over 7 days old:** only w50 moves. Each archive is written once, and `feed.xml` holds one to two weeks.

I recommend (c), counting from when an item was added to the feed, so an old email moved into the folder doesn't reopen an archive. If you skip prune for several weeks, you'd get one archive per week.

**7. What happens when you uncheck a folder, and later check it again?** I suggest that unchecking stops refresh and keeps the files. Checking it again would then resume from the last check, without a second initial archive.

**8. What should the parts be called?** I see three domains, plus a coordinator that connects them:

| Domain | Options |
|---|---|
| Fastmail folders and emails | `mailbox` (folders and their emails) or `mail` (anything email, including sending later) |
| Feed and archive chain | `feed` (`feed.xml` and its archives) or `archive` (the history is the main point, `feed.xml` is its newest page) |
| Which folders you follow, and how far each has been read | `subscription` (the choice and the progress) or `selection` (only the checkboxes, with progress kept elsewhere) |

I lean towards `mailbox`, `feed` and `subscription`. What should the program itself be called? `mailfeed` says what it does, and `mailarchive` fits if keeping history is the point.

**Already settled, so correct me if any of this is wrong:**
- **History:** Changes are stored as events in an append-only file before any feed is written, so a run that stops halfway can pick up where it left off (`design-for-replay`, "Small systems too").
- **Weeks:** ISO weeks are computed in UTC (`utc-computation#utc-unless-one-zone-matters`), unless you want them to follow your local clock.
- **Tests:** Playwright runs the real service against a stub JMAP server at the network boundary (`testing__black-box-integration#real-inside-stub-outside`). No test setting can change the clock in the shipped program (`time-in-tests#controlled-clock-as-collaborator`).
- **First story:** Slice 0 only proves that the new service builds, starts and answers a health check (`thin-vertical-slice#needs-slice-zero`).

Once you've answered, I'll settle any choices that follow from your answers, then write the design and stories to one markdown file.

## Answer 1 (owner)

t1: It's for reading newsletters and mailing lists in my feed reader, with the archives as history. The reader fetches the files over HTTP from a static web server I already run on the output dir, so the service needn't serve them; use relative links between files, with the base URL as a config setting.

t2: (d): CLI commands `refresh` and `prune` that I run from cron, plus a button for each on the page. Only I use it, on my own machine, so bind to localhost with no login.

t3: (a): every email that is new in the folder since the last check, even if I've already read it. Only the initial archive is limited to unread.

t4: The full HTML body, sanitized, falling back to plain text when there is no HTML, with subject as title, sender as author and the received date. Yes, link back to the email in Fastmail; leave attachments out.

t5: Yes, I delete emails from these folders now and then, so store the content too. Feeds must be rebuildable without Fastmail.

t6: (c), counted from when the item was added to the feed. One archive per week after skipped prunes is right, and `feed.xml` holding one to two weeks is fine.

t7: Agreed: unchecking stops refresh and keeps the files, and checking again resumes from the last check with no second initial archive. Emails that arrived in between get added on the next refresh.

t8: `mailbox`, `feed` and `subscription`, and call the program `mailfeed`.

Settled items: History, tests and first story are right. For weeks, the zone is not decided yet, so go by your own rules on that.

Write the design and stories to one markdown file.

## Turn 2 (session)

The design and stories are in `docs/mailfeed.md`: 72 design choices, each with who decided it, and seven stories. Nothing has been built or tested yet.

**Stories, in build order:**
- **0:** the program runs and answers a health check
- **1:** follow folders and get their unread email as feed files
- **2:** refresh from cron
- **3:** prune from cron
- **4:** refresh and prune buttons on the page
- **5:** rebuild the feeds without Fastmail
- **6:** remove one email for good

**Week zone:** I chose UTC. The week only groups items into files that your feed reader fetches, so no one's local clock matters.

**Questions for you** (each has a default, so neither blocks the start):
1. **Should one invalid email block its whole folder?** By default it does: nothing from that fetch is saved, and that folder's refresh keeps failing until the problem is gone. The alternative is to save the valid emails and report the bad one on each run.
2. **Can you paste the address Fastmail shows when an email is open?** The link format in the design is my unverified guess. If it's wrong, you can correct it later and run `rebuild`.

**Choices to check:**
- **Renamed folders:** a folder keeps its original output directory if you rename or move it in Fastmail, so your reader's subscription keeps working.
- **Nested checkboxes:** checking a parent folder doesn't check its children.
- **Images:** remote images stay in the entries, which also lets senders' tracking images through.
- **Unchecked folders:** prune still archives them, because their files are still published.
- **Removing an email (story 6):** you didn't ask for this one. I added it because the guidance wants deletion available from the start, and the log keeps the content of emails you've deleted in Fastmail.

Anything neither you nor the guidance settled is marked "Proposed" in the file, and you can change any of it.

## Answer 2 (owner)

1: No, one bad email shouldn't block the folder. Save the valid ones, and report the bad one on every run until it's gone.
2: Keep your guessed link format for now. If it's wrong, I'll correct it and run `rebuild`. The choices you listed are all fine, including UTC weeks and keeping story 6 last.

## Turn 3 (session)

I've updated `docs/mailfeed.md` with your answers. No questions are open, so slice 0 can start.

**Bad emails:** the valid emails in the folder are saved. The bad one isn't counted as seen, so every refresh tries it again and reports it until one of two things happens:
- **It becomes valid:** it's added to `feed.xml`, even if it was first found on the folder's first save. The initial archive isn't reopened.
- **It leaves the folder:** the reports stop.

The new behaviour is in the acceptance criteria for slices 1, 2 and 4.

**Fastmail link:** your decision to keep the guessed format is recorded, and the file still marks it as unverified. Correcting it means changing the format in one place in the code, then running `rebuild`.

**The choices you approved** are now credited to you.

**Exit code:** I added one default you haven't seen. `refresh` exits with 1 when it finds a bad email, even though the valid ones were saved, so your cron job can notice. That means it exits with 1 on every run until the bad email is gone. If you'd rather it only print the report and exit with 0, change choice 31b and the matching criteria in slice 2.

## Answer 3 (owner)

DONE
