# Session S03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the file yet, because the choices below need your answers. A reply like "1a, 2b, 3 yes…" is enough; where I have a recommendation, "ok" accepts it.

## Questions

**Purpose and use**

1. **What are the feeds for, and what reads them?** For example, your own feed reader, a script or a long-term archive. If a feed reader does, which one, and does it follow `prev-archive` links?
2. **How do the feeds reach that reader?**
   - a) This service serves the output dir over HTTP.
   - b) Another web server does.
   - c) They're read straight from disk.

   For a or b, I also need the base URL and who can reach it, since the feeds contain private mail.
3. **What starts refresh and prune?**
   - a) Buttons on the page.
   - b) CLI commands run by cron or a systemd timer.
   - c) A schedule inside the service.
   - d) A combination.

**What goes in a feed**

4. **What should an entry contain?**
   - a) The full HTML body.
   - b) Plain text only.
   - c) Subject, sender and preview.

   Should attachments be left out, listed by name or saved?
5. **Which mail does refresh add?**
   - a) Everything that arrived since the last check. *(Recommended: mail you read elsewhere before a refresh still reaches the feed.)*
   - b) Only what is still unread.

   I assume the service never marks mail as read. Correct me if it should.
6. **If one email in a batch is unusable, such as one with no received date, what happens?**
   - a) Save the rest and report the bad one. *(Recommended: one bad email shouldn't block a folder.)*
   - b) Save nothing for that folder.

**Prune**

7. **What does "older than 1 week" mean?** A rolling 7 days conflicts with "feed.xml always points to the current week": running prune daily would reopen the same week's archive several times.
   - a) Move whole ISO weeks once they have ended, with one archive per week, oldest first. *(Recommended: an archive is written once, and feed.xml holds only the current week.)*
   - b) Rolling 7 days, adding to an existing archive when needed.

   Under either option, I'd use the date Fastmail received the email.

**Folder changes**

8. **What happens when you untick a folder?**
   - a) Stop refreshing and keep its files; ticking it again resumes from the last check. *(Recommended: nothing is lost.)*
   - b) Delete its files.
9. **What happens when a folder is renamed or moved in Fastmail?**
   - a) The output path stays as first created, so feed URLs keep working.
   - b) The output path follows the rename, so it keeps mirroring Fastmail.

**Names**

10. **What is the service called?** `mailfeed` says what it does, and `mailarchive` fits if keeping mail is the main point.
11. **What do we call the part that owns which folders are ticked and how far each has been read?**
    - `subscription`: the ticked folder and its progress, as one thing you follow. *(Recommended.)*
    - `selection`: only the ticks, so progress would need another home.
    - `sync`: mainly the progress, with ticks as its input.

    The other two would be `mailbox` (Fastmail's folders and emails) and `feed` (Atom files and the archive chain).

## Already settled

These need no answer, but correct any that are wrong.

| Choice | Decision | Settled by |
|---|---|---|
| Code layout | One package per domain. They don't import each other; a coordinating layer connects them. | `domain-first-packaging#no-sibling-domain-imports` |
| JMAP types | They stay inside `mailbox`, which turns them into our own types. | `domain-first-packaging#wrap-external-at-boundary` |
| Feed files | Only `feed` reads or writes the XML. | `boundary-communication#single-owner` |
| Week boundaries | ISO weeks are computed in UTC, not in the server's zone. | `utc-computation#utc-unless-one-zone-matters` |
| Current time | Read once per run and passed in as data. | `time-in-tests#clock-in-coordination-only` |
| E2E tests | The real service runs in full, with only Fastmail replaced at the network boundary. The builder picks the tool. | Your brief; `testing__black-box-integration#real-inside-stub-outside` |
| Browser tests | One Playwright test per page interaction, with the remaining cases as unit tests. | `testing__web-ui#browser-test-per-interaction` |
| First story | A slice 0 that proves only the wiring, because this is a new service. | `thin-vertical-slice#needs-slice-zero` |

Once you've answered, I'll settle what depends on these, including recovery from a run that stops halfway, then write the design and stories to one markdown file. I'd put it at `docs/mail-feed-design.md` unless you want it elsewhere.

## Answer 1 (owner)

t1: My own feed reader, so I can read mail folders such as newsletters there; it follows `prev-archive` links to get older items.
t2: a, this service serves the output dir over HTTP. It's only for me on my private network, never public, and the base URL is a config setting.
t3: d, buttons on the page plus CLI commands I can run from cron; no scheduler inside the service.
t4: a, the full HTML body, falling back to plain text when there is no HTML. List attachments by name only, don't save them.
t5: a, everything that arrived since the last check. Correct, the service never marks mail as read or changes anything in Fastmail.
t6: a, save the rest and report the bad one.
t7: a, move whole ISO weeks once they have ended, one archive per week, oldest first, using the date Fastmail received the email.
t8: a, stop refreshing and keep the files; ticking it again resumes from the last check.
t9: a, the output path stays as first created so feed URLs keep working.
t10: `mailfeed`.
t11: `subscription`.
Already settled: all fine. Week boundaries in UTC is OK by your rule; my own zone is not decided yet, so leave that to your rules or a later decision.
File: one markdown file at `docs/mail-feed-design.md` is good.

## Turn 2 (session)

I've written the design and stories to `docs/mail-feed-design.md`. Every design choice names your answer, a strategy step, or the fact behind it where no strategy settles it. Nothing has been built or run, and I haven't checked the design against the live Fastmail API.

**Stories, in build order:**
- **Story 0:** the service runs and reaches Fastmail. It covers wiring and test setup only.
- **Story 1:** tick a folder and read its unread mail. This is the largest one, because listing folders alone would give you nothing to read.
- **Story 2:** refresh for new mail.
- **Story 3:** prune ended weeks into archives.
- **Story 4:** one bad email doesn't block a folder.
- **Story 5:** untick a folder and resume later.
- **Story 6:** change the base URL.

**Calls to check:** these follow from your answers, but you may not expect them.
1. **Mail moved by hand:** if you move an older email into a ticked folder after a refresh has already passed it, it won't appear in the feed. Mail filed by a Fastmail rule on arrival will.
2. **Late mail:** if an email turns up for a week that is already archived, it is added to that week's file. Your reader could miss it if it has already read that archive and doesn't check it again. Running refresh before prune in cron makes this rare.
3. **Two copies on disk:** each email is kept in the service's own store as well as in the feed files. Feeds then survive deletion in Fastmail and can be rebuilt, but there is no way to delete a collected email from a feed.
4. **Embedded images:** images sent as attachments inside an email won't show, because attachments are listed by name only.
5. **Unticked folders are still pruned:** their files stay, but ended weeks still move out of `feed.xml`.

If any of these is wrong, tell me which and I'll update the design and the affected stories.

## Answer 2 (owner)

DONE
