# Session S07

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Nothing is built here yet, so I'm treating this as a new project. I need answers to the seven questions below before I write the design, because later choices depend on them. Short answers are fine.

## Questions

1. **What is this for, and who reads the feeds?** For example, reading newsletters in a feed reader, keeping a mail archive, or feeding another program. If it's a feed reader, which one? This decides what an entry contains and whether anything follows `prev-archive`.

2. **How does the reader get the files, and where does the service run?**
   - a) The service only writes files, and something else serves or reads them.
   - b) The service also serves the feeds over HTTP.

   Also, is it on your own machine or a server, and can anyone but you reach it? These files hold private mail.

3. **What starts refresh and prune?** Buttons on the page, a command run by cron, a built-in schedule, or a mix?

4. **What counts as a new email on refresh?**
   - a) Everything that arrived in the folder since the last check, even if you have already read it elsewhere.
   - b) Only what is still unread at refresh time.

   Also, should an older email count if you *move* it into the folder after the last check?

5. **When does an item leave `feed.xml`?** "Older than 1 week" and "always points to the current week" give different results. On a Wednesday, last Friday's item is under 7 days old but belongs to last ISO week.
   - a) **By ISO week (my recommendation):** everything from before the current week moves out.
   - b) **By age:** only items more than 7 days old move out, so `feed.xml` can span two ISO weeks.

6. **Which date decides an item's week?**
   - a) **When it was added to the feed (my recommendation):** a finished archive never has to be reopened.
   - b) **When the email was received:** weeks match the mail, but an email picked up late may belong in an archive that is already written.

7. **Do emails in these folders ever get deleted from Fastmail, by you or by an auto-delete rule?** If so, the service needs its own copy of the content to rebuild a feed. If not, storing the email's id is enough.

## Already settled
You don't need to confirm these, but correct any that are wrong.

| Decision | Settled by |
|---|---|
| The service never changes anything in Fastmail, including read status. | Your brief asks only for reading |
| Each checkbox covers only its own folder; ticking a parent doesn't tick its children. | Your brief: state is saved per checkbox |
| Accepted changes are stored in an append-only event log first. Checkbox state and the XML files are derived from it, so a run that stops halfway can resume. | `design-for-replay#act-only-after-stored`, `#state-only-from-projectors` |
| ISO weeks are computed in UTC, unless you want them to follow your local clock. | `utc-computation#utc-unless-one-zone-matters` |
| If prune finds several past weeks, it writes one archive per week, oldest first, so the chain stays in order. | Your archive naming and chain rules |
| Playwright drives the real service, with Fastmail replaced at the network boundary. | Your testing requirements, `testing__black-box-integration#real-inside-stub-outside` |
| Feed, week and archive-chain rules are pure functions with unit tests. | Your testing requirements, `compute-or-coordinate#logic-apart-from-collaborators` |
| A small slice 0 comes first: the service starts and answers a health check. | `thin-vertical-slice#needs-slice-zero` |

After this I'll have a shorter second round: the service and package names, what happens when a folder is unticked or renamed, and what to do with an email that can't be read. Then I'll write the design and stories to a single markdown file.

## Answer 1 (owner)

t1: Reading newsletters and mailing lists in a feed reader. It's a normal reader that polls `feed.xml` and can follow `prev-archive`, so each entry needs the subject, sender, date and full HTML body.
t2: a) The service only writes the files, and a separate static web server I already have serves them. It runs on my own home server, only I can reach it, and the checkbox page should stay private too.
t3: A mix: buttons on the page for both, plus commands I can run from cron. No built-in schedule.
t4: a) Everything that arrived since the last check, even if I've already read it elsewhere. Yes, an older email I move into the folder afterwards should count as new.
t5: a) By ISO week; everything from before the current week moves out.
t6: a) When it was added to the feed, so a finished archive is never reopened.
t7: Yes, I delete newsletters now and then, so keep the service's own copy of the content. Items already in a feed stay there even if the email is deleted.
Settled table: all fine. On ISO weeks, my time zone is not decided yet, so go with your UTC rule.

## Turn 2 (session)

That settles the core. This is the last round: eight questions, then I'll write the file.

## Questions

1. **What should the service be called?** This becomes the command you put in cron, as in `<name> refresh`.
   - a) `mailfeed` (my pick): says plainly that mail becomes feeds.
   - b) `newsfolder`: puts the focus on newsletters in folders.

2. **Which package names fit how you think about this?** `feed` (entries, weeks and the archive chain) and `fastmail` (the only code that speaks JMAP) seem clear. The open one is who owns your ticked folders:
   - a) **`mailbox` and `subscription` (my pick):** `mailbox` covers the folder tree as Fastmail has it. `subscription` covers what you ticked and which emails each folder's feed has already taken.
   - b) **`mailbox` alone:** covers both. That's one package fewer, but it mixes Fastmail's facts with your choices.

   For the event log, do you prefer `journal` (my pick) or `history`?

3. **What happens when you untick a folder, then tick it again later?** I suggest that unticking stops updates and leaves the files in place. For ticking again:
   - a) Catch up on everything that arrived in between (my pick).
   - b) Skip the gap and continue from now.

4. **What if a folder is renamed or moved in Fastmail?**
   - a) Keep the original output path, so your reader's feed URL keeps working (my pick).
   - b) Move the output to match, which means resubscribing in the reader.

5. **What if one email in a batch can't be read, for example because it has no usable date or body?**
   - a) Add the good ones, report the bad one and try it again on the next refresh (my pick).
   - b) Add nothing from that folder until the problem is fixed.

6. **Roughly how many unread emails are in the largest folder you'd tick?** This decides whether Save can wait for the first fetch or must run it in the background.

7. **Will you open the checkbox page from the server itself or from other devices at home?** If from other devices, is being on your home network enough protection, or do you want a password?

8. **Do you ever need to erase an item from the feeds and the service's own copy?** If not, please say you accept that there will be no way to do it, because stored content is otherwise kept forever.

## Also settled
Again, only correct what's wrong.

| Decision | Settled by |
|---|---|
| The running service is the only writer. The cron commands ask it to do the work, and fail with a clear error if it isn't running. | `boundary-communication#single-owner` |
| The event log and Fastmail token live outside the output directory, so your static server can't expose them. | Your answer: private, with files served separately |
| When a folder is first ticked, the service notes every email already in it. Already-read ones stay out of the feed, and anything that appears later counts as new, including moved emails. | Your brief and answer 4 |
| An email appears at most once per folder's feed, even if it is moved out and back. | Your answer 4: only new emails are added |
| `prev-archive` links are relative file names, so the service doesn't need to know your web server's address. | Your answer 2: a separate server serves the files |
| Entries show the date the email was received. The week it was added is kept separately and only decides the archive. | Your answers 1 and 6 |
| Plain-text emails are converted to simple HTML. Attachments and images embedded in the email are left out; linked images work as usual. | Your answer 1: subject, sender, date and HTML body |
| Refresh and prune stay separate, so last week's items remain in `feed.xml` until prune runs. | Your brief lists them as two features |

## Answer 2 (owner)

t1: a, `mailfeed`.
t2: a, `mailbox` and `subscription`, and `journal` for the event log.
t3: a, catch up on everything that arrived in between. Unticking stops updates and leaves the files in place, as you suggest.
t4: a, keep the original output path so the feed URL keeps working.
t5: a, add the good ones, report the bad one and retry it on the next refresh.
t6: Around 2,000 unread in the largest one, so run the first fetch in the background and show progress on the page.
t7: From other devices at home too, such as my laptop and phone. The home network is enough protection, no password.
t8: No, I never need to erase an item. I accept that there will be no way to do it and that stored content is kept forever.

The "Also settled" table is all correct. Please write the design and the stories to one markdown file.

## Turn 3 (session)

I've written the design and stories to `mailfeed-design.md`. Each design choice names the strategy step or the answer from you that settled it. There's a small slice 0, then seven stories, each ending in something you can use or see:

| Story | What you get |
|---|---|
| 0 | The service starts and answers a health check |
| 1 | Tick a folder and read its unread emails in your reader |
| 2 | Watch the first fetch progress |
| 3 | Refresh to get new emails |
| 4 | One bad email doesn't block a folder |
| 5 | Prune past weeks into archives |
| 6 | Run refresh and prune from cron |
| 7 | Rename, move or delete folders without breaking feeds |

Please check these before building starts:

- **Defaults I picked (section 8):** neither the guidance nor your answers settled a few details, such as setting names, port 8080 and two-digit week numbers. They're marked as defaults and are easy to change now.
- **Choices I worked out from your answers:**
    - Save applies only the boxes you changed on that page, so an old page open on your phone can't undo ticks made on your laptop.
    - Requests sent from other websites are refused, because the page has no password.
    - If an unreadable email from the first fetch later works, it goes into `feed.xml`, because finished archives are never reopened.
- **Large first archive:** `initial-archive.xml` holds every unread email in full. With about 2,000 in your largest folder, that file could be very large, and some readers may be slow to load it. `feed.xml` isn't affected. I kept the single file because your brief asks for it.

Story 1 is the biggest because it lays the path the others build on. Until story 4 is done, one unreadable email stops that folder's fetch, and the page tells you which email it was.

## Answer 3 (owner)

DONE
