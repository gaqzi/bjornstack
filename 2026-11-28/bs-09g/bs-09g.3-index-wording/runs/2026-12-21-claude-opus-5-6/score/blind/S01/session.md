# Session S01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the file yet: nine choices need your answer first. The project directory has no conventions file or `go.mod`, so I'm treating this as a new project. Short replies like "1a, 2b" are fine.

## Questions

**1. What are the feeds for, and where does it run?** Who reads them, and with what: a feed reader, a script, or something else? Does it run on your own machine or on a server, and what serves the output directory to the reader? This settles login, link addresses and which address the service listens on.

**2. What goes in an entry?**
- a) Sender, subject, date and full body (HTML if present)
- b) Sender, subject, date and a short preview

Anyone who can read the feed can read this mail.

**3. Which emails count as new on refresh?**
- a) Everything that entered the folder since the last check, read or not, including mail moved in
- b) Only those still unread

I suggest (a), because with (b) a mail you open before a refresh never reaches the feed.

**4. What does "older than 1 week" mean for prune?**
- a) Everything from ISO weeks before the current one
- b) Anything over 7 days old

I suggest (a). It matches "feed.xml always points to the current week". With (b), one week's entries leave on different days, so a published archive keeps changing. Either way, if prune hasn't run for several weeks, I'd write one archive per week, linked in order.

**5. Which date puts an email in a week?**
- a) When it was added to the feed
- b) When Fastmail received it

I suggest (a), still showing the received date. With (b), an old mail moved into a folder belongs to a week that is already archived.

**6. What starts refresh and prune?** Buttons on the page, commands for cron, a built-in schedule, or a mix? If scheduled, how often?

**7. Do you delete mail from these folders, or does Fastmail expire it?** If so, the service must store its own copy of the content to be able to rebuild a feed. If not, the email's ID is enough.

**8. What should happen in these two cases?**
- **An email the service can't use**, such as one with no received date: (a) save the others and report that one, or (b) reject the folder's whole fetch. I suggest (a).
- **A folder renamed or moved in Fastmail**: (a) keep the output path, so subscriptions keep working, or (b) move it to match. I suggest (a).

**9. What should the packages be called?**

| Domain | Options |
|---|---|
| Folders and emails read from Fastmail | `mailbox` (folders and their mail), or `fastmail` (everything about that provider) |
| Entries, `feed.xml` and the archive chain | `feed` (all of it), or `feed` plus a separate `archive` |
| Which folders are ticked | `selection` (just the ticks), or `subscription` (ticks plus how far each folder has been read) |

I suggest `mailbox`, `feed` and `subscription`. Pruning changes the feed and the archive together, so I'd keep those in one package. The service also needs a name.

## Already decided

Correct any of these that are wrong; otherwise no reply is needed.

| Choice | Decision | Settled by |
|---|---|---|
| Fastmail access | Read-only: it never marks, moves or deletes mail | Your brief asks only for reading |
| JMAP types | Stay inside the package that talks to Fastmail | `domain-first-packaging#wrap-external-at-boundary` |
| Package imports | The three packages don't import each other; a coordinating layer connects them | `domain-first-packaging#no-sibling-domain-imports` |
| Feed files | Only the feed package writes them | `boundary-communication#single-owner` |
| Record of changes | Ticks, added emails and prunes are stored as append-only events before any feed file changes | Design for Replay tenet, points 2 and 3 |
| Stopping halfway | The next run finishes from the stored events, without duplicate entries | Design for Replay tenet, point 5 |
| Unticking, then re-ticking | Files stay and refresh stops. Re-ticking resumes, with no second initial archive | Your "on first save for a folder" |
| Week boundaries | ISO weeks in UTC | `utc-computation#utc-unless-one-zone-matters` |
| Browser tests | One Playwright test per page interaction, with one failure step where the server can fail | `testing__web-ui#browser-test-per-interaction`, `#page-shown-failure-step` |
| Fastmail in tests | Replaced at the network boundary, so the real client code runs; the tool is left open | `testing__black-box-integration#real-inside-stub-outside`, your brief |
| Unit tests | Feed construction, the archive chain and week decisions take the time as an input | `testing#push-tests-down`, `time-in-tests#clock-in-coordination-only` |
| First story | A slice 0 that proves the new service builds, starts and answers in a browser, with no mail features | `thin-vertical-slice#needs-slice-zero`, `#slice-zero-wires-only` |

Once you've answered, I'll settle what depends on it and write the design and stories to `story-definition.md` in the project directory.

## Answer 1 (owner)

1: They're for me, read in an ordinary feed reader. It runs on my own home server, the service serves the output directory itself over HTTP, listens on localhost by default with a configurable address and base URL, and needs no login.
2: a, full body, HTML if present.
3: a, everything that entered the folder since the last check, read or not.
4: a, everything from ISO weeks before the current one, with one archive per missed week, linked in order.
5: a, when it was added to the feed, still showing the received date.
6: Buttons on the page plus commands I can run from cron; no built-in schedule.
7: Yes, I sometimes delete mail, so store the service's own copy of the content.
8: a for both: save the others and report the bad one, and keep the output path when a folder is renamed or moved.
9: `mailbox`, `feed` and `subscription`, and call the service `mailfeed`.
Already decided: all fine. The time zone is not decided yet on my side, so leave week boundaries to your rules. One markdown file, `story-definition.md`, is right.

## Turn 2 (session)

I've written the design and six stories to `story-definition.md`. Every choice names your answer, your brief or a strategy step. Those marked **Agent** are mine, because nothing else settled them, so check those first.

**Your feed reader may not show the initial archive.** `feed.xml` starts empty, as you asked, and many readers don't follow `prev-archive` links. In such a reader:
- The unread mail from the first save won't appear. The page therefore also links to `initial-archive.xml`, so you can subscribe to it once.
- You'd also miss any entry pruned before the reader next checks the feed.

**The calls most worth checking:**
- **Commands need the service running.** `mailfeed refresh` and `mailfeed prune` ask the running service to do the work, so two processes never write the same files.
- **Finding new mail:** each refresh lists every email ID in the folder and compares it with the last check. This catches old mail you move in, but very large folders will refresh more slowly.
- **Prune includes unticked folders**, so every `feed.xml` holds only the current week.
- **Weeks with no entries get no archive file.** The chain links straight past them.
- **Deleting a mail in Fastmail leaves its entry in the feed.** Removing entries is out of scope.
- **No login means no protection on your network.** If you change the listen address from localhost, anyone who can reach it can read the mail in your feeds. The service does refuse requests triggered by other websites.

Since you left the time zone to my rules, week boundaries use UTC.

**Stories, in build order:**

| Story | What you get |
|---|---|
| 0 | The service starts and shows its page |
| 1 | Choose folders and save them |
| 2 | The first save fetches unread mail and creates both files |
| 3 | Refresh button |
| 4 | Prune button and the archive chain |
| 5 | `refresh` and `prune` commands for cron |

## Answer 2 (owner)

DONE
