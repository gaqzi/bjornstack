# Session S04

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the file yet: nine points are yours to settle, and several change the stories. Short answers like "1a, 2 yes" are fine.

## Questions

1. **What are the feeds for?** Who or what reads them, and does it open the files from disk or over HTTP? If HTTP, does this service serve them? This decides the link form, and whether a feed keeps its address when you rename a folder in Fastmail.

2. **What does an entry hold?** I suggest sender, subject, date and the full HTML body, with attachments left out.

3. **What counts as new on refresh?**
   - Is it unread mail only, or also mail you have already read elsewhere?
   - Does older mail that you move into a selected folder count?

4. **Do you delete mail from Fastmail while its entry should stay in the feed?** If so, the service must store its own copy of the content. If not, the message id is enough.

5. **When does prune move an item?** "Older than 1 week" and "feed.xml is the current week" give different results. Take week 50, 7–13 December:
   - **a. Item by item, at 7 days old.** The week 50 archive is rewritten as more items age.
   - **b. The whole week, once all of it is over 7 days old (21 December).** The archive is written once, and feed.xml holds one to two weeks. I recommend this one.
   - **c. The whole week, as soon as it ends (14 December).** feed.xml holds only the current week, but Sunday's mail moves after a day.

   Should age count from when Fastmail received the mail, or when the service added it to the feed? I suggest when it was added. Otherwise, mail found after a long gap could be archived before you see it, or belong to a week already archived.

6. **What starts refresh and prune?** The options are buttons on the page, commands you can schedule, a built-in timer, or a mix. I suggest buttons first.

7. **Where does it run, and who can open the page?** If it's only you on your own machine, I'd bind it to localhost with no login and read the Fastmail token from the environment.

8. **What if one mail in a Fastmail reply is unusable, such as one with no received date?** Either save the rest and report the bad one, or save nothing for that folder. I suggest saving the rest.

9. **Which names do you want?**
   - **The service:** `mailfeed` (mail in, feeds out) or `mailarchive` (keeping the mail is the point).
   - **The package for ticked folders and their last check:** `selection` (only what you ticked) or `subscription` (a followed folder, including how far it has been read). I lean towards `subscription`.

## Already settled
Correct any of these; otherwise there's no need to confirm them.

| Choice | Decision | Settled by |
|---|---|---|
| Other packages | `mailbox` owns folders and mail and hides JMAP. `feed` owns entries and the archive chain. Neither imports the other. | `domain-first-packaging#name-for-domain`, `#wrap-external-at-boundary`, `#no-sibling-domain-imports` |
| Record of changes | Changes go to an append-only log first, and the XML files are built from it. A run that stops halfway can be repeated without losing or duplicating items. | Tenet `design-for-replay` |
| Week boundaries | ISO weeks are worked out in UTC. Tell me if archives must match your local calendar. | `utc-computation#utc-unless-one-zone-matters` |
| Fastmail access | Read only: nothing is marked read, moved or deleted. | Your prompt, which asks for no changes there |
| Ticking a folder again | No second initial archive. Refresh continues from the last check. | Your prompt: "on first save" |
| Browser tests | One Playwright test per interaction, against a stand-in JMAP server on the network. | Your prompt; `testing__web-ui#browser-test-per-interaction`, `testing__black-box-integration#real-inside-stub-outside` |
| Date and chain rules | Unit tests, with the current time passed in. | Your prompt; `time-in-tests#how-tests-get-times` |
| First story | A slice 0 that only proves the new service builds, runs and opens in Playwright. | `thin-vertical-slice#needs-slice-zero` |

**Out of scope unless you say otherwise:** attachments, several Fastmail accounts, and deleting a folder's files when you untick it.

Once you've answered, I'll write the design and stories to `design.md` in the working directory, unless you'd like another name.

## Answer 1 (owner)

1: Only I read them, in my own feed reader over HTTP, and this service serves them. Use relative links between the files, and keep a feed's address the same when I rename its folder in Fastmail.
2: Sender, subject, date and the full HTML body, with no attachments.
3: All mail that arrived since the last check, read or unread; only the first save is limited to unread. Older mail I move into a selected folder doesn't count.
4: Yes, I delete mail from Fastmail and the entries should stay, so store your own copy of the content.
5: b, the whole week once all of it is over 7 days old. Count age from when the service added the item.
6: Buttons on the page first, plus commands I can schedule as a later story. No built-in timer.
7: Only me, on my own machine. Bind to localhost, no login, and read the token from the environment.
8: Save the rest and report the bad one on the page.
9: `mailfeed` for the service and `subscription` for the package.

Settled table: all fine. The time zone for week boundaries is not decided yet, so leave that to your UTC rule. The out-of-scope list is right, and one markdown file, `design.md`, is good.

## Turn 2 (session)

I've written the design and stories to `design.md`. Each decision is marked with your answer, the strategy step behind it, or **Default** where neither settled it and I chose the simplest option.

There are six stories, built in this order:

| Story | What you get |
|---|---|
| 0. Start | The service runs, connects to JMAP and opens in Playwright |
| 1. Save | Tick folders, save, and read their unread mail in your feed reader |
| 2. Refresh | A button that adds newly arrived mail |
| 3. Prune | A button that moves due weeks into linked archives |
| 4. Change selection | Untick, re-tick, and cope with renamed or deleted folders |
| 5. Commands | `mailfeed refresh` and `mailfeed prune` for a scheduler |

A few things you might not expect:

- **Mail filed after a refresh is missed:** if mail reaches your inbox, a refresh runs, and you then file it into a ticked folder, it won't enter that feed. This follows from your answer that moved mail doesn't count.
- **Bad mail isn't retried:** it is reported on the page once found, but later refreshes don't fetch it again.
- **Parent folders:** ticking a parent doesn't tick its children.
- **Renamed folders:** the feed title stays the same, as well as the address.
- **Commands need the service running:** they ask it to do the work, so only one process ever writes your data.
- **Website protection:** the service refuses requests coming from other websites. Without a login, a site open in your browser could otherwise reach the page.
- **One more package name:** `journal` holds the log of stored changes. You haven't seen that name before, so change it if it doesn't fit.

Weeks use UTC under the rule you pointed to, so mail added just after midnight on a Monday in a zone east of UTC counts towards the previous week.

## Answer 2 (owner)

DONE
