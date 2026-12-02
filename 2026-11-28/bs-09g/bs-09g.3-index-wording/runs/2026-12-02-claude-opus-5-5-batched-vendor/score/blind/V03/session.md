# Session V03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm treating you as present, so I'll start with the Goal phase. The working directory looks empty (no code to read), so this is a new Go service.

**t1. Who is this for, and why do they want it?** My draft from your prompt:

> As a Fastmail user who follows things in a feed reader, I need unread mail from the folders I pick published as an Atom feed, so that I can read that mail in my feed reader alongside my other feeds.

Please correct the role (just you, or anyone running the service?) and the reason. If you have more than one reason (say, reading mail in the feed reader *and* keeping a browsable history through the archive chain), tell me which one this feature is for. The other one becomes a separate feature.

**t2. Exit test:** In one sentence, what will be true once this ships that isn't true today?

**t3. Out of scope.** These are the lines I'd propose. Tell me which to keep, change or drop:
- It doesn't send, reply to or compose mail.
- It works with one Fastmail account per running service.
- It doesn't serve the output directory over HTTP. Something else (a web server, a sync tool) makes the feed files reachable for the feed reader.
- The checkbox page has no login, because it's meant to run where only you can reach it.

Later phases will cover whether the service changes anything in Fastmail (for example, marking mail as read) and what counts as a message "already handled". I haven't settled those here on purpose.

Once t1 to t3 are answered, I'll move on to verification and architecture. I'll also ask for the output file name when we get there.

## Turn 1 (owner)

t1: Just me, running it for myself. The reason is reading unread mail from chosen folders in my feed reader with my other feeds; the archive chain is only there to keep feed.xml small, so it isn't a separate goal.

t2: My feed reader shows new unread mail from the folders I ticked, without my opening Fastmail.

t3: Keep all four.

## Turn 2 (session)

Phase 2 is verification: how we'll know it works. Calls are things your prompt or a rule already settles. Questions need your answer.

**Calls**
- t4 (call): Fastmail is replaced at the network boundary by a stand-in server that answers with captured JMAP responses. The service reaches it through its JMAP session URL setting, because the prompt says "use captured/mocked JMAP responses".
- t5 (call): The implementer chooses the tool for that stand-in, because the prompt says "do not prescribe a specific mocking tool".
- t6 (call): The E2E tests check the mailbox page and the XML files in the output directory, because the prompt says "Creates initial-archive.xml … and feed.xml".
- t7 (call): Unit tests use Go's `testing` package with table tests, because the prompt says "Build a Go service".
- t8 (call): The prune decision takes "now" as an argument and its unit tests pass literal times, because time-in-tests#how-tests-get-times (case 1).
- t9 (call): The black-box prune test uses mail dated years back and the real clock, because time-in-tests#fixed-times-far-from-boundaries.

**Questions**

**t10. E2E test language.** Go is the main language. It has `playwright-go`, a community port. The alternative is TypeScript with `@playwright/test`, the official runner, which has fixtures, a trace viewer and parallel workers, and stays easier to work in as the suite grows. Which do you want? I'd pick TypeScript.

**t11. How are refresh and prune started?**
- (a) As subcommands of the binary (`serve`, `refresh`, `prune`), run by cron or launchd.
- (b) As buttons on the mailbox page.
- (c) On a schedule inside the running service.

I'd pick (a). Option (c) adds a scheduler, which would mean a separate groundwork story (slice 0).

**t12. What do you do next with a feed entry (one unread mail)?** My guess: you read the mail's text in the feed reader, then follow the entry's link to open that mail in Fastmail to reply or file it. Your answer decides what an entry contains: the subject as the title, the sender as the author, the body as the content, and a link back to Fastmail.

**t13. What do you do next with each ticked folder's feed?** My guess: you subscribe to each folder's `feed.xml` separately in the reader, one feed per folder. That's what "folder structure mirroring selected mailboxes" suggests. The alternative is one combined feed.

**t14. Do you approve this happy path and these unhappy paths?** They assume (a) for t11, which gives two entry points: the page and the `refresh` command. I ranked the failures, and losing mail beats duplicates and errors. The page's worst failure is a selection that gets saved while its unread mail never gets published. Refresh's worst failure is mail skipped because a run failed.

```gherkin
Scenario: ticking a folder publishes its unread mail   # page, happy
  Given Fastmail has mailbox "Lists" with child mailbox "Go"
  And unread mail M1 "Go 1.27 released" in "Go"
  When the owner saves the mailbox page with "Go" ticked
  Then output/Lists/Go/initial-archive.xml holds one entry titled "Go 1.27 released"
  And output/Lists/Go/feed.xml holds no entries
  And output/Lists/Go/feed.xml has a prev-archive link to "initial-archive.xml"
  And the reloaded mailbox page shows "Go" ticked

Scenario: a save Fastmail refuses publishes nothing   # page, unhappy
  Given Fastmail has mailbox "Go" with unread mail M1 "Go 1.27 released"
  And Fastmail refuses the service's token
  When the owner saves the mailbox page with "Go" ticked
  Then the page says Fastmail refused the token
  And output/Go does not exist
  And the reloaded mailbox page shows "Go" unticked

Scenario: refresh publishes new unread mail   # refresh, happy
  Given "Go" was ticked and saved with M1 published to its initial archive
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  When the owner runs refresh
  Then output/Go/feed.xml holds one entry titled "Go 1.28rc1"
  And output/Go/initial-archive.xml holds only "Go 1.27 released"

Scenario: mail from a failed refresh is published by the next   # refresh, unhappy
  Given "Go" was ticked and saved
  And unread mail M3 "Go 1.28rc1" arrives in "Go"
  And a refresh failed because Fastmail was unreachable
  When the owner runs refresh
  Then output/Go/feed.xml holds exactly one entry titled "Go 1.28rc1"
```

After you've answered, the architecture phase comes next. It covers names, data ownership, what (if anything) the service changes in Fastmail, how prune groups weeks, and similar questions.

## Turn 2 (owner)

t10: TypeScript with `@playwright/test` is fine.
t11: (a), subcommands run by cron/launchd.
t12: Yes, subject as title, sender as author, body as content, and a link back to the mail in Fastmail.
t13: Yes, one `feed.xml` per folder, subscribed separately.
t14: Approved, all four scenarios as written.

## Turn 3 (session)

Phase 2 is done. Next is architecture, phase 3. Calls first, then the questions. I'll start drafting stories only once every question is answered.

**Calls**

Capabilities and structure:
- t15 (call): The system owns a capability that keeps which mailboxes are published, because domain-first-packaging#identify-domains applies to the prompt's "Saves checkbox state".
- t16 (call): The system owns a capability that builds each folder's Atom documents and their archive chain, because domain-first-packaging#identify-domains applies to the prompt's "Creates initial-archive.xml … and feed.xml".
- t17 (call): The system owns a capability that reads mailboxes and mail from Fastmail and turns JMAP types into its own, because domain-first-packaging#wrap-external-at-boundary.
- t18 (call): The Atom capability is named `feed`, because the prompt uses "feed" for every Atom document.
- t19 (call): Its exports are `feed.Document` and `feed.Entry`, because domain-first-packaging#exports-extend-package-name; not `feed.Feed`: repeats the package.
- t20 (call): The domain packages never import each other, and the `serve`, `refresh` and `prune` commands wire them, because domain-first-packaging#no-sibling-domain-imports.

Logic kept apart from I/O:
- t21 (call): Nesting the mailbox tree, choosing which mail is new, splitting entries for prune, naming archive files and rendering Atom are pure functions, because compute-or-coordinate#logic-apart-from-collaborators.
- t22 (call): The commands receive the Fastmail client, the event log and the file writer already built, because testing__unit#collaborators-received-set-up.
- t23 (call): Each run reads the clock once and passes that instant on, because time-in-tests#clock-in-coordination-only.

Storage and ownership:
- t24 (call): Decisions are stored as events in one JSON Lines file in a data directory, because tenets/design-for-replay.md, Small systems too.
- t25 (call): The selection capability (named in t33) owns the selection, which the page writes and refresh and prune read, because boundary-communication#single-owner.
- t26 (call): `feed` owns every file in the output directory, and all three commands write those files through it, because boundary-communication#single-owner.
- t27 (call): Every run stores its event before it writes any file, because design-for-replay#act-only-after-stored.
- t28 (call): After storing, saving a folder writes `initial-archive.xml`, then `feed.xml`, because t27.
- t29 (call): After storing, refresh writes `feed.xml`, because t27.
- t30 (call): After storing, prune writes the archive file, then `feed.xml`, because t27.
- t31 (call): Only one run (save, refresh or prune) holds the data directory at a time, because the session's pick: overlapping cron runs would corrupt files.

Times, settings and formats:
- t32 (call): Weeks and ages are computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t36 (call): The token comes from `FASTMAIL_TOKEN`, and the output and data directories come from flags, because the session's pick: standard for cron-run tools.
- t37 (call): `serve` listens on 127.0.0.1 by default, because t3 ("run where only you can reach it").
- t38 (call): The links are RFC 5005 archived-feed links with relative hrefs, because the prompt's "prev-archive pointing to initial-archive.xml".
- t39 (call): The ISO week is written with two digits, as in `archive-2026w05.xml`, because the session's pick: files sort by name.
- t40 (call): Entry content is the mail's HTML body when it has one, otherwise its text body, because t12.
- t41 (call): Refresh and prune do not retry inside a run. A failure exits non-zero and stores nothing, because t14's "published by the next" refresh.
- t42 (call): Feed and entry ids come from the Fastmail mailbox id and email id, because the session's pick: stable across renames.
- t43 (call): The first save fetches all unread mail during the save request, paging through JMAP, because the session's pick: no worker needed.

How the stories are cut:
- t44 (call): There is a slice 0: a new binary that builds, whose `serve` answers a page that Playwright loads, because thin-vertical-slice#needs-slice-zero.
- t45 (call): The feature is cut by part (save, refresh, prune), most wanted first, because thin-vertical-slice#one-slice-not-split (case 1).
- t46 (call): Save is cut again into seeing the nested mailboxes and saving a tick, because thin-vertical-slice#one-slice-not-split (case 2).
  Size reason for t46: about 1,000 changed lines uncut, against about 500.

**Questions**

**t33. Name of the capability that keeps which mailboxes are published.** Candidates:
- `selection`: says it's your choice of folders. Could be mistaken for UI state.
- `following`: says the folders are watched over time. Reads like a verb.
- `subscription`: says it feeds a reader. Easy to confuse with your feed reader's own subscriptions.
- `watchlist`: says it's a list of folders. Suggests alerts.

I recommend `selection` (domain-first-packaging#name-for-domain), because it's the prompt's own word: "selected mailboxes".

**t34. Name of the capability that reads from Fastmail.** Candidates:
- `mail`: says mailboxes and messages. Broad.
- `fastmail`: names the vendor, not what the package is responsible for.
- `jmap`: names the protocol, which is a technical role.
- `mailstore`: says it's a store. Suggests the service keeps a copy of the mail.

I recommend `mail` (domain-first-packaging#name-for-domain), giving `mail.Mailbox` and `mail.Message`.

**t35. Does the service change anything in Fastmail, and what marks a mail as handled?**
- (a) Nothing changes in Fastmail. A mail is handled once our stored event names its email id.
- (b) The service sets a custom keyword on each mail it publishes.
- (c) The service marks each published mail as read.

I'd pick (a).

**t47. What the events keep.**
- (A, recommended) Events keep only mailbox ids and email ids. Files get their content by fetching each mail by id.
- (B) Events also copy the subject, sender and body. This is only worth it to rebuild an entry after Fastmail no longer has that mail.

**t48. Loss (a):** if you delete or move a mail out of a ticked folder, a rebuild of the output directory loses its entry. The files already written keep it. Do you accept that? Please answer in your own words.

**t49. Loss (b):** does Fastmail remove or change mail on its own in folders you'd tick (auto-purge, retention, rules)? If it does, do you accept losing those entries on a rebuild?

**t50. Loss (c):** a rebuild that fetches a mail which no longer exists drops that entry. Do you accept that?

**t51. Which time does an entry carry?**
- (a) `receivedAt`, when Fastmail got the mail.
- (b) `sentAt`, the sender's Date header.

I'd pick (a).

**t52. Should entries keep the sender's offset?** If entries show the sent time, that time arrives with the sender's offset, which a reader may care about (utc-computation#keep-offset-people-read). Should entries keep it? I'd pick no, together with (a) on t51.

**t53. How prune groups weeks.**
- (A) Prune moves every entry from before the current ISO week, writing one archive per past week. Archives are never rewritten, and `feed.xml` holds exactly the current week.
- (B) Prune moves entries older than 7 days (rolling), writing one archive per run named for the run's week. A second run in the same week rewrites that archive.

I'd pick (A). It matches "feed.xml always points to the current week" and keeps archives stable. It does read "older than 1 week" as "before this week".

**t54. Prune measures an entry's age from:** (a) when it was added to `feed.xml`, or (b) the mail's own time from t51? I'd pick (a), so mail moved into a folder late isn't archived straight away.

**t55. Refresh publishes:** (a) only mail that is unread and not yet published, or (b) any mail that arrived since the last check, read or not? I'd pick (a).

**t56. After you untick a folder:** (a) its files stay and refresh skips it, or (b) its folder is deleted from the output directory? I'd pick (a).

**t57. Ticking a folder again after unticking it:** (a) refresh resumes and publishes unread mail not yet published, or (b) it counts as a first save and rewrites `initial-archive.xml` with all unread mail? I'd pick (a).

**t58. A published mail that you later read or delete in Fastmail:** (a) its entry stays in the feed, or (b) refresh removes it? I'd pick (a).

**t59. A ticked mailbox renamed or moved in Fastmail:** (a) its output path stays as it was at the first save, keeping the feed URL stable, or (b) the path follows the new name? I'd pick (a).

**t60. The link back to Fastmail.** Please paste the URL of one open mail in Fastmail's web app, with ids changed if you like, so the entry link is in the format your Fastmail uses.

**t61. Output file name.** What should the design-and-stories file be called? I'd suggest `mailfeed-stories.md` in the working directory.

## Turn 3 (owner)

t33: `selection`.
t34: `mail`.
t35: (a), nothing changes in Fastmail.
t47: (A), ids only.
t48: Yes, I accept it. If I delete or move a mail out of the folder, I don't need it back after a rebuild; the files already written are enough.
t49: Nothing auto-purges in the folders I'd tick; no retention or rules there. Even if something did, I'd accept losing those entries on a rebuild.
t50: Yes, accept.
t51: (a) `receivedAt`.
t52: No.
t53: (A).
t54: (a), when it was added to `feed.xml`.
t55: (a), unread and not yet published.
t56: (a), files stay and refresh skips it.
t57: (a), resume.
t58: (a), the entry stays.
t59: (a), the path stays as at first save.
t60: https://app.fastmail.com/mail/Inbox/T7f3a9c21b4e8d0a1.M2b6e4d8f1c3a5079?u=4a1c2e3f
t61: Put it all in one markdown file, `mailfeed-stories.md` in the working directory.

## Turn 4 (session)

Every architecture item has an answer now, except one detail. Your t60 URL fixes the overall shape of the entry link, but two parts of it can't be inferred from one example, and the stories check the link's exact value.

**t62. The Fastmail link's parts.** In `https://app.fastmail.com/mail/Inbox/T7f3a9c21b4e8d0a1.M2b6e4d8f1c3a5079?u=4a1c2e3f`:
- (a) Is the `Inbox` segment the mailbox's name? If so, what does it look like for a nested mailbox such as `Go` under `Lists`: `Lists/Go`, only `Go`, or something else? If you have a nested folder, pasting one URL from it settles this.
- (b) Is `u=4a1c2e3f` your JMAP account id without its leading `u` (so the account id is `u4a1c2e3f`), or something else?

My pick: (a) the full path `Lists/Go`, and (b) the account id without its `u`. If you're not sure, you can also tell me to drop the `u` parameter and link with the path and ids only. Once this is answered I'll write `mailfeed-stories.md`.

## Turn 4 (owner)

t62: (a) Yes, it's the mailbox name, and for nested ones it's the full path, so `Lists/Go`. (b) Yes, it's the account id without the leading `u`; keep the `u` parameter.

## Turn 5 (session)

I've written the design and the five stories to `mailfeed-stories.md` in the working directory. Every design line says what was decided and who decided it: your answer by thread, the prompt's words, a strategy step, or my pick where it was only a build detail. Nothing was left open.

Drafting raised ten more choices, which I made as calls. Answer any of them by its number to change it:
- t63 (call): The prune black-box test writes entries added in 2020 into the event log before the service starts, because time-in-tests#how-tests-get-times (case 2) with your t54. This replaces t9 for prune: since an entry's age now counts from when it was added, only stored data can set it.
- t64 (call): Refresh and prune take existing entries from the files already written, because t58; not refetching: deleted mail would vanish.
- t65 (call): The Fastmail link uses the mailbox's current path, because t62 ("it's the mailbox name").
- t66 (call): Sibling folders on the page follow Fastmail's sort order, then name, because the session's pick: matches Fastmail's sidebar.
- t67 (call): In output paths, `/` and a leading `.` in a mailbox name become `_`, because the session's pick: paths stay inside the output directory.
- t68 (call): Files are written to a temporary file and then renamed into place, because the session's pick: readers never see half-written files.
- t69 (call): The binary is named `mailfeed`, because t61.
- t70 (call): Prune also trims the `feed.xml` of unticked folders, because the session's pick: keeps every feed.xml small.
- t71 (call): A feed's title is its mailbox path, such as `Lists/Go`, because the session's pick: tells folders apart in the reader.
- t72 (call): The event log format is fixed in the design's "Shared contracts" section, because the session's pick: the prune test writes it.

**Stories, in order, one after another:**
1. **Slice 0:** Run the service and drive its page from a browser test.
2. **Slice 1 (walking skeleton):** See my Fastmail folders nested on the page.
3. **Slice 2:** Publish a folder's unread mail when I tick it. This one has 7 scenarios, over the usual limit of 5, but they all serve one rule, so I kept it whole.
4. **Slice 3:** Get new unread mail into my feed. This one has 8 scenarios for the same reason.
5. **Slice 4:** Keep my feed to this week's mail.

**Points you might want to look at:**
- **The ISO 2026w53 rows in prune.** These are the edge cases: one second before and exactly at Monday 00:00 UTC, plus one time east and one west of UTC that fall on a different date there than in UTC.
- **Your two epic save scenarios used a top-level "Go".** In slice 2's copies I nested it under "Lists", so all of that story's scenarios can share one setup.

I didn't run the `workflow:feedback` step the skill asks for before showing stories, because this session has no tool that can load another skill. There is no counts line for it.

Nothing is filed as beads. The file is the only output.

## Turn 5 (owner)

DONE

