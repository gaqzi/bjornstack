# Session S02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the file yet, because these questions are yours to settle. Short answers are fine, such as "1: just me, 2: a, ...".

**Purpose and use**

1. **What is this for, and who reads the feeds?** For example, reading newsletters in a feed reader, or keeping a lasting archive. Is it only you, and does the service run on your own machine or somewhere others can reach?
2. **How does the feed reader get the files?**
   - a) This service serves the output directory over HTTP.
   - b) Another web server does. If so, what is the base URL?
   - c) It reads them straight from disk.
3. **What starts refresh and prune?** Options are buttons on the page, commands you run from cron, a timer inside the service, or a mix.

**What goes in the feeds**

4. **Which emails does refresh add?**
   - a) Everything that arrived since the last check, even if you've already read it.
   - b) Only those still unread.

   Should the service ever mark mail as read in Fastmail, or never change anything there?
5. **What does an entry hold?** Options are the full HTML body, plain text only, or a short preview. Should attachments be left out, listed by name, or saved?
6. **What happens when you untick a folder?** I'd stop refreshing it and keep its files, then on re-ticking continue from the last check. The alternatives are deleting the files or starting again with a new initial archive.

**Prune**

7. **Which rule decides what moves?** "Older than 1 week" and "feed.xml always points to the current week" conflict. On a Wednesday, last Thursday's mail is under 7 days old but belongs to last week.
   - a) **Whole ISO weeks (my recommendation):** everything from before the current week moves, with one archive per week. Normally each archive is written once and never changes.
   - b) **Rolling 7 days:** `feed.xml` spans two weeks, and frequent prunes reopen the same week's archive.
8. **Which date sets an email's week?** It could be when Fastmail received it or when refresh added it to the feed. With the received date, mail picked up late can belong to a week that's already archived. With the added date, it can't.

**Names**

9. **What should the Go packages be called?** I see three domains:

| Domain | Options |
|---|---|
| Fastmail's folder tree and emails | `mailbox` (folders first, with their emails) or `mail` (messages first, with folders as a detail) |
| Which folders are ticked, and how far each has been checked | `subscription` (both the choice and the progress) or `selection` (only the ticks, so progress needs another home) |
| `feed.xml`, the archives and the links between them | `feed` (the live feed, with archives as its older pages) or `archive` (the lasting record, with `feed.xml` as its newest page) |

I lean towards `mailbox`, `subscription` and `feed`, but if the lasting record is the point, `archive` fits better. What should the program itself be called?

**Already settled unless you correct me**

- **ISO weeks are computed in UTC**, so the machine's time zone never changes which archive an email lands in (`utc-computation#utc-unless-one-zone-matters`). If you want weeks to turn over at your local midnight, tell me your zone.
- **The first story is wiring only**, because this is a new service: it builds, starts and answers a health check (`thin-vertical-slice#needs-slice-zero`, `#slice-zero-wires-only`).
- **Playwright runs the real service against a stand-in JMAP server**, swapped in at the network boundary so our own JMAP client is tested too (`testing__black-box-integration#real-inside-stub-outside`). The builder chooses the tool, as you asked.
- **Each page interaction gets one browser test**, with the finer cases in unit tests (`testing__web-ui#browser-test-per-interaction`, `#rest-as-unit-rows`).
- **Prune's rule takes the current time as an argument**, so week boundaries can be tested without a fake clock (`time-in-tests#how-tests-get-times`).

Once you've answered, I'll settle the remaining choices, including what happens when a run stops halfway, and write the design and stories to one markdown file. I'll come back first only if an answer opens a new question.

## Answer 1 (owner)

1: Just me, reading newsletters and other folder mail in my feed reader. It runs on my own machine and isn't reachable from outside.
2: a, the service serves the output directory over HTTP.
3: A mix: buttons on the page, plus commands I can run from cron. No timer inside the service.
4: a, everything that arrived since the last check, read or not. Never change anything in Fastmail, including marking mail as read.
5: Full HTML body, sanitized, falling back to plain text when there's no HTML. List attachments by name only, don't save them.
6: As you suggest: stop refreshing, keep the files, and continue from the last check when I re-tick it.
7: a, whole ISO weeks, one archive per week.
8: The date refresh added it to the feed, so a written archive never changes. Still show the received date on the entry.
9: `mailbox`, `subscription` and `feed`, since reading is the point. Call the program `mailfeed`.
Already settled: all fine. My zone is not decided yet, so stay with your UTC rule. Put the design and stories in one markdown file.

## Turn 2 (session)

I've written the design and six stories to `mailfeed-design.md`. Every choice says who decided it: your answer, a cited strategy step, or me from a stated fact where neither applied.

**Stories, in build order**
- **Story 0:** the program builds, starts and answers a health check.
- **Story 1:** see your folders, tick some, and the choice is kept.
- **Story 2:** a ticked folder gets its initial archive and feed.
- **Story 3:** the Refresh button.
- **Story 4:** the Prune button.
- **Story 5:** both as commands for cron.

**Choices you may want to correct**
- **Renamed folders:** if you rename or move a folder in Fastmail, its directory keeps the old name, so your feed reader's address doesn't break.
- **Email content is stored locally:** mailfeed keeps its own sanitized copy, so the feeds can be rebuilt even if you delete the mail in Fastmail.
- **Remote images stay in entries:** newsletters need them, but opening an entry may tell the sender you read it.

**Questions for you** (none blocks building)
1. If Fastmail returns one malformed email in a batch, should the valid ones still be saved? For now, nothing from that batch is saved, and the folder reports an error until it's fixed.
2. Is it OK that you can't erase an email from mailfeed? The guidance asks for a way to do this, but it would mean changing written archives, which you ruled out. I left it out, so mail you delete in Fastmail stays in mailfeed's files.
3. Does your feed reader follow `prev-archive` links? Many don't. If yours doesn't:
   - Subscribe to `initial-archive.xml` as well, or you won't see the initial unread mail.
   - Let the reader poll between a refresh and the next prune, or it can miss mail that prune has already archived.

## Answer 2 (owner)

t1: Yes, save the valid emails, skip the malformed one, log it and show a warning on the folder; one bad email shouldn't block the rest.
t2: Yes, that's fine; written archives stay as they are, and mail I delete in Fastmail can remain in mailfeed's files.
t3: Yes, my reader follows `prev-archive` links, so subscribing to `feed.xml` alone is enough; keep a short note in the README for readers that don't.

## Turn 3 (session)

All three answers are now in `mailfeed-design.md`. No questions are open, so story 0 can start.

- **Malformed emails:** the valid emails are saved. The bad one is skipped and logged, and its folder shows a warning saying what was wrong. Stories 2, 3 and 5 now have acceptance criteria for this, and story 2 has the unit tests.
- **Erasing emails:** the design records that there is no way to do this, and that you accepted it.
- **Feed reader:** you subscribe to `feed.xml` alone. Story 2 includes a short README note for readers that don't follow `prev-archive` links.

Your first answer left some details open, so I settled them. Correct any you disagree with:

- **No retries:** a skipped email isn't tried again, and its warning stays on the folder's row for good.
- **Not a failure:** a skipped email doesn't hold back the initial archive. In cron, the command prints the warning but still exits with 0.
- **Folders are stricter:** if Fastmail returns a malformed *folder*, the whole folder list is rejected with an error, because a tree with missing parents can't be shown correctly.

## Answer 3 (owner)

DONE
