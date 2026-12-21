# Session S11

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the strategies and both tenets. The design depends on five things only you can tell me, so I haven't written the file yet.

**1. What is this for, and who reads the feeds?**
For example, is it for reading newsletters in a feed reader, or for keeping a browsable archive of your mail? Is it only for you, or do other people subscribe? Do you want to read the whole mail in the feed, or just see the subject and a link to Fastmail?

**2. How does the reader get the files?**
- a) This service serves the output directory over HTTP.
- b) Something else publishes the directory, and the service only writes files.

If the feeds can be reached from outside your machine or network, tell me what protects them, since they contain private mail.

**3. What starts refresh and prune, and roughly how often?**
- a) Buttons on the page
- b) A command run by cron or a systemd timer
- c) A schedule inside the service

If you want more than one, which comes first? This also decides what happens when runs are missed.

**4. After the first save, which mails count as "new"?**
- a) Every mail that has arrived in the folder since the last check, even if you've already read it elsewhere
- b) Only those still unread at refresh

Should the service ever mark mail as read in Fastmail, or never change anything there?

**5. What should prune move, and which week names the archive?**
The brief says both "older than 1 week" and "feed.xml always points to the current week", and these differ. On a Wednesday, last Friday's mail is under 7 days old but belongs to last week.
- a) **By calendar week:** everything from before the current ISO week moves, into one archive per week the mails belong to. A missed prune then creates several archives, linked in order.
- b) **By age:** everything more than 7 days old moves into one archive, named for the week prune runs. A second prune in the same week would then need a rule, because that file already exists.

I recommend (a): it keeps `feed.xml` to the current week, and the file names say what is in them.

**Already decided, unless you correct me:**

| Decision | Settled by |
|---|---|
| ISO weeks are computed in UTC, so the machine's time zone never changes which archive a mail lands in. | `utc-computation#utc-unless-one-zone-matters` |
| Saved folder choices, imported mails and prunes are stored as events before any feed file is written. A run that stops halfway can then be finished without losing or repeating mails. | Tenet Design for Replay, `act-only-after-stored` |
| Playwright runs the real service against a fake JMAP server at the network boundary, so our own JMAP client code is tested too. | `testing__black-box-integration#real-inside-stub-outside`, and your rule that tests must not hit Fastmail |
| There is a slice 0, because this is a new project: it builds, starts and answers a health check, and does nothing with mail. | `thin-vertical-slice#needs-slice-zero` |

Your answers also shape the package names, so I'll ask about those next, along with anything your answers open up, such as what happens when you untick a folder. Then I'll write the design and stories to one file.

## Answer 1 (owner)

t1: It's for reading my newsletters in my own feed reader. I'm the only reader, and I want the whole mail in the feed, plus a link to the mail in Fastmail.

t2: (b). The service only writes files, and my existing web server publishes the directory on my private network, never on the public internet. The checkbox page should listen on localhost only.

t3: (b) first: a command for each, run by a systemd timer, with refresh hourly and prune weekly. Buttons on the page can come later. A missed run is simply caught up by the next one.

t4: (a), every mail that has arrived since the last check, even if I've already read it elsewhere. Never change anything in Fastmail, so use a read-only token.

t5: (a), by calendar week, with one archive per week the mails belong to, linked in order.

Your already-decided table is fine. I haven't decided on a time zone, so leave that to your rules. When you write it up, put the design and stories in one markdown file.

## Turn 2 (session)

Those answers settle the purpose, the triggers and the scope. Five questions are left, and then I can write the file.

**1. What should the parts be called?**
I'm using `feed` for the package that owns `feed.xml`, the archives and the links between them. Three names are yours to choose:

- **The program**, which you'll type in the systemd units:
  - `mailfeed`: any mail folder turned into a feed (my pick)
  - `newsfeed`: only about newsletters
- **The package that reads folders and mails from Fastmail:**
  - `mailbox`: owns what a folder and a mail are, with JMAP hidden inside (my pick)
  - `fastmail`: owns everything specific to that provider
- **The package that knows which folders you ticked and how far each has been read:**
  - `subscription`: the folders you follow, from when, and up to where (my pick, unless it sounds like the newsletter sign-ups themselves)
  - `selection`: only the ticks, so reading progress would need another home

**2. What happens when you untick a folder?**
- a) Its feed stops updating and its files stay. Ticking it again picks up everything that arrived in between. (my pick)
- b) As (a), but ticking it again starts from that moment and skips the gap.
- c) Its files are deleted, and ticking it again counts as a first save.

**3. Which week does a late mail belong to?**
Say Sunday's mail is only fetched on Monday, after prune has run, or you move an old mail into the folder by hand.
- a) **The week it was received.** Archives match the mail dates, but prune sometimes has to add to an archive that already exists.
- b) **The week it was added to the feed.** A finished archive never changes, but after a long outage all the missed mails share one week.

I recommend (a), because it fits your "week the mails belong to". Your reader will already have had the late mail in `feed.xml` before it moves to the older archive.

**4. Do you ever delete newsletters from Fastmail, or have them expire, while still wanting them in the feed?**
If so, the service must store its own copy of each mail. If not, it can store the mail's ID and fetch the mail again when needed.

**5. Which feed reader do you use, and does it follow `prev-archive` links?**
Many readers don't. Since `feed.xml` starts empty, your unread backlog would then never show up in the reader. If yours doesn't follow them, we should change how the backlog is delivered.

**Also decided, unless you correct me:**
- **Feeds:** each ticked folder gets its own directory and its own `feed.xml`. Ticking a parent doesn't tick its subfolders.
- **Renames:** if you rename a folder in Fastmail, its directory keeps the old name, so the address in your reader keeps working (`grow-dont-break#add-new-alongside-old`).
- **Attachments:** they stay out of the feed, and you open them through the Fastmail link. Images embedded in the mail body are included, because you want the whole mail.

## Answer 2 (owner)

t1: `mailfeed` for the program, `mailbox` for the Fastmail package, `subscription` for the ticked folders and reading progress.
t2: (a), the feed stops, its files stay, and ticking it again picks up everything from the gap.
t3: (a), the week it was received; adding to an existing archive is fine.
t4: Yes, I delete newsletters from Fastmail now and then and still want them in the feed, so store a full copy of each mail.
t5: I use NetNewsWire and I don't count on it following `prev-archive`. Keep `feed.xml` starting empty with the link to `initial-archive.xml` as I specified; I'll subscribe to or open the initial archive directly for the backlog.
The other three decisions (one feed per folder, directory keeps its old name on rename, attachments left out with embedded images included) are right as you have them. Write it all to one markdown file.

## Turn 3 (session)

I've written the design and stories to `mailfeed-design.md`. It has 51 design choices, each with who decided it, and five stories to build in order:

- **Story 0:** the program installs, starts and answers a health check.
- **Story 1:** tick a folder and read its unread backlog. This is the largest story, because a page that only lists folders is no use without a feed.
- **Story 2:** hourly refresh, including catching up after you tick a folder again.
- **Story 3:** weekly prune into linked archives.
- **Story 4:** folders renamed, moved or deleted in Fastmail.

**One question for you:** if Fastmail ever returns a mail without an ID or received time, should the rest of that folder's new mails still be saved? I should have asked this earlier. The design currently says no, so that folder gets nothing new until the problem is gone. It should be rare, and the file marks it as not yet confirmed by you.

**Three things to know:**
- **Your reader can miss mail.** I told you a late mail would already have reached your reader before being archived, but that isn't guaranteed. If NetNewsWire is off between a refresh and the next prune, the mail will only be in that week's archive. To make this less likely, I set prune to Mondays at 12:00 UTC instead of just after midnight, and you can change that.
- **Very late mail can change the middle of the chain.** If an old mail belongs to a week with no archive, its new archive is inserted in week order and the next newer file is relinked. For a new latest week, linking works exactly as you specified.
- **Some things need a check with your real account.** Tests never contact Fastmail, so story 1 includes a one-time manual check. It covers the read-only token, how mails look in NetNewsWire, and the Fastmail link format, which I haven't confirmed.

## Answer 3 (owner)

Yes, save the rest of that folder's new mails. Skip the one with no ID or received time, log a warning naming the folder, and don't let it block later refreshes. Mark that as confirmed by me, the owner. Monday 12:00 UTC for prune, inserting late archives in week order, and the one-time manual check are all fine.

## Turn 4 (session)

I've updated `mailfeed-design.md`, and nothing in it is waiting on you now.

- **Skipped mails:** choice 12 now says what you decided, marked as confirmed by you. A mail with no ID or received time is skipped with a warning naming the folder, and the folder's other new mails are saved. Stories 1 and 2 have matching acceptance criteria and unit tests, and the "To confirm" section is gone.
- **Your other confirmations:** the Monday 12:00 UTC prune, inserting late archives in week order, and the one-time manual check are now recorded as your decisions.

I filled in two details your answer left open:
- **A skipped mail isn't remembered as seen.** If Fastmail later returns it complete, the next refresh adds it. Until then, each hourly refresh logs the warning again.
- **A skipped mail doesn't count as a failure.** The refresh still exits successfully, so systemd won't show it as failed and the warning appears only in the log.

Story 0 is ready to build.

## Answer 4 (owner)

DONE
