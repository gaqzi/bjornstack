# Session S08

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I need nine answers from you before I can write the design, so I haven't created the file yet. I'm assuming this is a new project with no existing code; tell me if that's wrong.

## Questions

1. **What is it for, and who reads the feeds?** For example: you alone reading newsletters in a feed reader, or other people or programs too. If you know which reader, name it.
2. **How does the reader reach the files?** This decides what goes in the `prev-archive` links.
   - a) This service serves the output directory over HTTP.
   - b) Another web server or file sync publishes it. If so, what is the base URL?
3. **What starts refresh and prune?**
   - a) Buttons on the page
   - b) Commands run from cron or a systemd timer
   - c) A schedule inside the service
   - d) A combination of these
4. **When does an item leave `feed.xml`?** "Older than 1 week" and "always points to the current week" give different results.
   - a) **When its ISO week has ended (my pick).** `feed.xml` holds only this week, and each archive is normally written once.
   - b) **When it is 7 full days old.** One week's items leave over several prunes, so an existing archive has to be reopened.
5. **Which date gives an item its age and week?**
   - a) **When it was added to the feed (my pick).** Late or moved mail never lands in an archive your reader has already fetched.
   - b) **When Fastmail received it.** Weeks match the mail's dates, but late mail can reopen old archives.

   With either one, if prune hasn't run for three weeks, I'd write one archive per week, chained oldest to newest.
6. **What should an entry contain?** The options are the full HTML body, plain text only, or a short preview. Should attachments and inline images be left out, listed by name, or saved?
7. **If one email in a batch is unusable, what happens?** An example is one with no received date.
   - a) Save the valid ones and report the bad one.
   - b) Save nothing for that folder until it is fixed.
8. **What are the parts called?** I see three domains:
   - **Fastmail's folders and emails:** `mail` covers both, while `mailbox` suggests folders only. I lean towards `mail`.
   - **Which folders you ticked, and how far each has been read:** `subscription` covers both, while `selection` covers only the ticks. I lean towards `subscription`.
   - **Feed documents, the archive chain and pruning:** `feed` covers all of it, while `archive` would be a separate package for the chain. I lean towards `feed` alone.
9. **What is the program called?** `mailfeed` says what it makes, while `fastmail-feed` ties it to one provider.

## Already decided
You don't need to confirm these, but correct any that are wrong.

| Choice | Decision | Settled by |
|---|---|---|
| Week boundaries | ISO weeks are computed in UTC, so the server's time zone never matters | `utc-computation#utc-unless-one-zone-matters` |
| Package imports | The three domains never import each other; a coordinating layer connects them | `domain-first-packaging#no-sibling-domain-imports` |
| JMAP types | They stay inside the package that talks to Fastmail | `domain-first-packaging#wrap-external-at-boundary` |
| Feed files | Only the feed package reads or writes them | `boundary-communication#single-owner` |
| Saved state | Ticks and fetched emails are stored in an append-only event log before any feed file changes, so an interrupted run can resume without losing or duplicating entries | Design for Replay tenet |
| What counts as new | Refresh adds all mail new to the folder since the last check, even if you've already read it | Your brief: "new emails since last check" |
| First fetch | It happens only on a folder's first save. Unticking stops refreshes and keeps the files; ticking again resumes from the last check | Your brief: "on first save"; keeping the files is my reading |
| Fastmail in tests | The real JMAP client runs against a stand-in at the network boundary | Your brief, and `testing__black-box-integration#real-inside-stub-outside` |
| Browser tests | One Playwright test per page interaction, with the detailed rules in unit tests | `testing__web-ui#browser-test-per-interaction` |
| Time in tests | Prune takes the current time as an input; no test setting can change the clock in the shipped program | `time-in-tests#clock-in-coordination-only` |
| First story | A slice 0 proves the new service builds, starts and answers, with no mail features yet | `thin-vertical-slice#needs-slice-zero` |

Short replies like "4a, 5a" are fine. If your answers leave nothing open, I'll then write the design and stories to a single markdown file in this directory.

## Answer 1 (owner)

1: Just me, reading my newsletters in a feed reader (Miniflux). And yes, it's a new project with no existing code.
2: a, this service serves the output directory over HTTP, and the `prev-archive` links are relative.
3: d, buttons on the page plus commands I can run from cron. No scheduler inside the service.
4: a, an item leaves when its ISO week has ended.
5: a, the date it was added to the feed. One archive per missed week, chained oldest to newest, is right.
6: The full HTML body, sanitized, falling back to plain text if there is no HTML. List attachments and inline images by name, don't save them.
7: a, save the valid ones and report the bad one on the page and in the log.
8: `mail`, `subscription`, and `feed` alone, as you lean.
9: `mailfeed`.

The "Already decided" table is fine. The time zone is the one thing I haven't decided, so UTC weeks stand under your own rule, not as my choice. Put the design and stories in one markdown file in this directory.

## Turn 2 (session)

I've written the design and six stories to `mailfeed-design.md`. It has 54 decisions, each marked with who decided it: you, a strategy step or tenet, or me as designer. UTC weeks (D31) are credited to the strategy rule, with a note that you didn't choose a time zone.

**Stories, in build order**

0. The service starts and answers.
1. You choose folders, and the ticks are remembered.
2. You read a chosen folder's unread mail as a feed.
3. You get new mail with the Refresh button.
4. You archive ended weeks with the Prune button.
5. You run refresh and prune from cron.

**Check these first.** I made these decisions without asking you:

- **No login (D44):** the service only accepts connections from its own machine by default. If Miniflux runs in a container or on another machine, you'll need to change the address. Anyone who can reach that address can then read your feeds and use the page.
- **Mail copies are kept (D11):** mailfeed's log keeps the text of every email it fetches, even if you delete the email in Fastmail. The log keeps growing, and nothing in these stories removes old mail from it.
- **Renamed folders (D30):** renaming or moving a folder in Fastmail doesn't move its feed files, so your Miniflux subscription keeps working. The output directory then no longer matches Fastmail exactly.
- **Bad emails (D40):** an unusable email is tried again, and reported again, at every refresh until it works or leaves the folder.

**Miniflux and archives:** I don't expect Miniflux to follow `prev-archive` links, but I haven't tested it. If it doesn't:
- You'd subscribe to `initial-archive.xml` separately to see the first batch.
- Anything pruned before Miniflux polls would never show up there. The cron example therefore prunes on Monday at midday UTC, and story 2 includes a check of how Miniflux behaves.

## Answer 2 (owner)

DONE
