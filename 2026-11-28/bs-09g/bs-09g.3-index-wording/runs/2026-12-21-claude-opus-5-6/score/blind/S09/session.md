# Session S09

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the design file yet: nine choices are yours to settle first. I read the guidance and found no `go.mod`, README or conventions file here, so I'm treating this as a new project. Replies like "2a, 3b" are fine.

**What it is for**

1. **Who reads these feeds, with what, and why have mail as feeds?** Also, does the feed reader open the files from disk, or fetch them by URL? If by URL, does this service serve them, or does something else? This decides feed links, access protection and which clock starts a week.
2. **Where does the service run, and who can reach the checkbox page?**
   - a) Your own machine only, no login (my pick if it fits, as the page exposes your mail folders)
   - b) A server or home network, where access needs protecting

**Behaviour**

3. **What starts refresh and prune?**
   - a) Buttons on the page
   - b) Commands that cron can run
   - c) A built-in schedule
   - d) A mix (say which)
4. **What counts as "new" at refresh?** The first save takes only unread mail, but refresh says "new emails".
   - a) Everything that arrived since the last check, even if already read (my pick: reading mail on your phone leaves no gaps in the feed)
   - b) Only what is still unread
5. **When does an item leave `feed.xml`?** "Older than 1 week" and "always the current week" disagree: on a Wednesday, last Friday's mail is under a week old but belongs to last week.
   - a) By ISO week: prune moves every finished week, with one archive per week (my pick: a finished archive is not reopened)
   - b) By age: prune moves items over 7 days old, so one week's archive can be added to over several prunes

   Is an item's week set by when the **mail was received**, or when **refresh found it**? I'd use when it was found. With the received date, mail that turns up late could belong to an archive that's already closed.
6. **What happens when you untick a folder, or rename or move it in Fastmail?**
   - **Untick:** I'd keep the files and stop refreshing. Ticking it again would pick up from the last check.
   - **Rename or move:** should the output folder follow, which matches Fastmail but breaks existing feed addresses, or keep its original path?
7. **What does an entry contain?**
   - a) The full message body
   - b) Subject, sender and a short preview

   Should attachments be left out, listed by name, or saved?
8. **If one email in a batch is unusable, such as one with no received date, what should happen?**
   - a) Save the good ones and report the bad one (my pick: one bad email can't block a folder forever)
   - b) Reject the whole batch for that folder

**Names**

9. **What is the program called, and what do we call a folder you've ticked?** The second name also becomes the package that owns your ticks and each folder's last check.
   - `subscription`: only the folders you follow and how far each has been read. Fastmail's folder tree stays separate. (my pick)
   - `mailbox`: the whole folder tree, with ticks and last check as part of each folder
   - `selection`: only the ticks. The last check would need another home.

Unless you object, I'll treat these as out of scope: changing anything in Fastmail (including marking mail as read), more than one account, and mail providers other than Fastmail.

Once you've answered, I'll settle the remaining choices from the guidance and write the design and stories to one markdown file. I'll only come back first if an answer opens a new question.

## Answer 1 (owner)

t1: Just me. I'd rather read newsletters and notifications in my feed reader than in my inbox. The reader fetches the feeds by URL, and this service serves the output directory over HTTP. The time zone for week boundaries isn't decided yet, so leave it to your rules or a later decision.

t2: a. My own machine only, bound to localhost with no login. The feed reader runs on the same machine.

t3: d. Buttons on the page plus commands cron can run, both doing the same thing. No built-in schedule.

t4: a. Everything that arrived since the last check, even if already read. Only the first save is limited to unread.

t5: a. By ISO week, one archive per finished week, and closed archives are never reopened. An item's week is set by when refresh found it.

t6: Untick: keep the files, stop refreshing, and pick up from the last check if I tick it again. Rename or move: keep the original output path so feed addresses don't break, but show the new name on the page.

t7: a. Full message body, HTML if there is one and otherwise plain text. List attachments by name only, don't save them.

t8: a. Save the good ones and report the bad one, both on the page and in the command output.

t9: The program is called `mailfeed`, and a ticked folder is a `subscription`, as you picked.

Your out-of-scope list is right: read-only towards Fastmail, one account, Fastmail only. Go ahead and write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and nine stories to `mailfeed-design-and-stories.md`. No code has been written or run. Each decision is marked with a strategy step, your answer, or "Designer", which means neither covered it and I chose.

**Week boundary:** weeks start Monday 00:00 UTC. You left this to the rules, and `utc-computation#utc-unless-one-zone-matters` settles it: the weeks only group entries in files, so nobody's local clock matters.

**The stories, in build order:**

| Story | What you get |
|---|---|
| 0 | mailfeed starts and shows it reaches Fastmail |
| 1 | Tick folders, save, and read their unread mail as feeds |
| 2 | Refresh button |
| 3 | One bad email no longer blocks a folder |
| 4 | `mailfeed refresh` for cron |
| 5 | Prune button |
| 6 | `mailfeed prune` for cron |
| 7 | Untick a folder and tick it again later |
| 8 | Renamed, moved and deleted folders |

**My choices most worth checking:**
- **Moved mail counts as new.** If you drag an old email into a ticked folder, it appears at the next refresh. Mail that arrives and leaves between two refreshes is missed.
- **Mail content is kept on disk.** Deleting an email in Fastmail doesn't remove it from your feeds or from mailfeed's own event log, and this version has no way to delete it.
- **Prune covers unticked folders too.** Unticking only stops refreshing.
- **Bad emails are retried.** Each refresh tries them again and reports them until they work or leave the folder.
- **Some websites are blocked despite there being no login.** mailfeed rejects requests with a foreign host or origin, so a site open in your browser can't read your mail or press the buttons.

If you want any of these changed, do it before story 1, because that's where the stored data format is set.

## Answer 2 (owner)

DONE
