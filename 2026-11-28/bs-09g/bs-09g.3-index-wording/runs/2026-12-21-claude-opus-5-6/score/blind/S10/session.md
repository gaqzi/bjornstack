# Session S10

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the guidance but haven't written the file yet, because some choices are yours to make. Answer the questions below and I'll write the design and stories. "Rec" accepts my recommendation.

## Questions

**Purpose**

1. **What are the feeds for, and what reads them?** For example, you in a feed reader, or a script or AI agent. Does it read the files from disk, or must the service serve them over HTTP?
2. **Where does the service run, and who can reach the page?** If it's only on localhost, it needs no login. If it's on a network, we have to design access control.
3. **What goes in each entry?** This depends on question 1.
   - a) Subject, sender, date and full body, with attachments listed by name only (rec)
   - b) The same, but with a short preview instead of the body
   - c) The full body plus saved attachments

**Behaviour**

4. **How do refresh and prune start?**
   - a) Buttons on the page, covering all selected folders (rec)
   - b) Commands for cron
   - c) A built-in schedule
   - d) A combination of these
5. **When does prune move an item?** "Older than 1 week" and "feed.xml always points to the current week" give different results.
   - a) **Whole weeks (rec):** once an ISO week ends, all its items move together. Each archive is written once and never changes, but an item from Sunday can move on Monday.
   - b) **Rolling 7 days:** each item moves when it is 7 days old. One week's items then move over several prunes, so existing archives get reopened.
6. **Which date sets an item's age and week?**
   - a) When it was added to the feed (rec): late additions never reopen an old archive
   - b) When Fastmail received it: the archive name matches the email's date, but an old email moved into a folder can reopen an old archive
7. **Does an older email moved into a selected folder count as new?** This could be moved by you or by a rule. I recommend yes.
8. **Do you ever delete these emails from Fastmail?** If so, the service must keep its own copy of the content to be able to rebuild a feed. If not, the email's ID is enough.
9. **What if one email in a batch is unusable, such as one with no received date?**
   - a) Save the valid ones, and report the bad one on every refresh until it's fixed (rec)
   - b) Reject the whole batch for that folder
10. **What if a selected mailbox is renamed or moved in Fastmail?**
    - a) Keep its original output directory, so readers' paths still work (rec)
    - b) Move the directory to match, which breaks those paths

**Names**

11. **What is the service called?**
    - `mailfeed`: mail in, feeds out
    - `mailarchive`: puts the long-term record first
    - Your own name
12. **What do we call the part that owns which folders are selected and what has already been fetched from each?**
    - `subscription`: both the choice and the progress (rec)
    - `selection`: only the checkboxes, so progress needs another home
    - `tracking`: mainly the progress

## Already decided

You don't need to confirm these, but correct any that are wrong.

| Choice | Decision | Settled by |
|---|---|---|
| Other packages | `mail` owns mailboxes and emails and hides JMAP. `feed` owns entries, Atom files and the archive chain. Neither imports the other; a coordinator connects them. | `domain-first-packaging#name-for-domain`, `#no-sibling-domain-imports`, `#wrap-external-at-boundary` |
| File ownership | Only `feed` writes the XML files. | `boundary-communication#single-owner` |
| Fastmail access | Read-only: the service never marks, moves or deletes mail. | Your brief asks for no changes to mail |
| What refresh finds | All new emails, read or unread. Only the first save is limited to unread. | Your brief |
| Unchecking a folder | Refresh skips it and its files stay. Checking it again doesn't repeat the initial fetch. | Your brief: the fetch is "on first save"; it asks for no deletion |
| Stopping halfway | Each change is stored as an event before any XML is written. A rerun finishes the work without duplicates. | Design for Replay tenet, `act-only-after-stored` |
| Prune write order | The new archive is written before `feed.xml` points to it, so the chain never has a broken link. | Your archive chain rules |
| Week boundaries | ISO weeks in UTC. Tell me if the weeks should follow your local clock. | `utc-computation#utc-unless-one-zone-matters` |
| Clock | Read once per refresh or prune and passed in as data. No test setting overrides the time. | `time-in-tests#clock-in-coordination-only`, `#controlled-clock-as-collaborator` |
| Browser tests | One Playwright test per page interaction, against the real service with JMAP faked at the network. | Your brief; `testing__web-ui#browser-test-per-interaction`, `testing__black-box-integration#real-inside-stub-outside` |
| Unit tests | Feed construction, week grouping and the archive chain. | Your brief; `testing#push-tests-down` |
| First story | A slice 0 that only proves the new service builds, starts and answers a health check. | `thin-vertical-slice#needs-slice-zero`, `#slice-zero-wires-only` |

Questions 1, 2 and 4 affect the stories most. If you're short on time, answer those three and say "rec" for 3, 5–7, 9, 10 and 12. I'd still need a yes or no on 8 and a name for 11.

## Answer 1 (owner)

t1: For me, in a feed reader. The service should serve the XML files over HTTP as well as writing them to disk.
t2: On my own machine, localhost only, so no login.
t3: a, full body with attachments listed by name only.
t4: a, buttons on the page covering all selected folders.
t5: a, whole weeks.
t6: a, the date it was added to the feed.
t7: Yes, it counts as new.
t8: Yes, I sometimes delete emails in Fastmail, so keep the service's own copy of the content.
t9: a, save the valid ones and keep reporting the bad one until it's fixed.
t10: a, keep the original output directory.
t11: `mailfeed`.
t12: `subscription`.
The "Already decided" table is fine, except that the time zone for week boundaries isn't decided yet, so go by your own rules there. Put the design and stories in one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. Each decision says who made it: you, a cited strategy step, or me where neither covered it.

**Week boundaries:** weeks change at midnight UTC. The week only decides which file holds an entry, and your reader follows the chain across files, so your local midnight doesn't matter here (`utc-computation#utc-unless-one-zone-matters`).

**Stories, in build order**
- **0:** The service starts and answers a health check.
- **1:** Choose folders, save, and read their unread email in your feed reader.
- **2:** Refresh.
- **3:** Prune.
- **4:** One bad email doesn't block the rest of its folder. Until this story is built, a bad email stops that folder from saving or refreshing, and the page tells you.
- **5:** Folders renamed, moved or deleted in Fastmail.

**My choices worth checking**
- **Browser protection (1.3):** the service rejects requests that come from other websites. With no login, a site open in your browser could otherwise press the buttons or read your mail.
- **Finding new email (5.4):** refresh compares email IDs instead of dates, because a date check would miss older email you move into a folder.
- **Several weeks at once (9.2):** if you haven't pruned for a while, each past week with entries gets its own archive.
- **Email stored in plain text:** because you delete email in Fastmail, the service keeps full copies in `events.jsonl`, readable only by your account on the machine.

**One question for you:** is it OK that you can't remove a single email from `mailfeed`? If you delete it in Fastmail, it stays in the feed and in the service's copy. The guidance expects removal to be built in from the start, but your brief didn't ask for it, so I listed it as a known limit. If you want it, I'll add a story; if not, I'll record that you accepted the limit.

## Answer 2 (owner)

t1: Yes, that's fine. I accept the limit: no story for removing a single email, just record it as a known limit I agreed to. Your other choices look good as written.

## Turn 3 (session)

I've recorded the limit in `mailfeed-design.md` under "Known limits" as your decision, in your own words. I also noted that you reviewed my other choices and accepted them as written.

No design choices are left open, so the stories are ready to build, starting with Story 0.

## Answer 3 (owner)

DONE
