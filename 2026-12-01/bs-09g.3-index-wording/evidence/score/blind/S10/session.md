# Session S10

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the guidance that applies. This is a new project (there's no `.bjornstack/conventions.md`). Before I write the design, I need you to settle some things the prompt leaves open. Short answers are fine, and you can reply by number.

**What it's for and who uses it**

1. **Who reads the output, and how?** My guess: you alone, pointing a feed reader at a static host that serves the output dir, with each selected mailbox becoming its own feed (`<out>/<mailbox path>/feed.xml` plus its archives). Is that right? Also, is the web UI only for you on localhost, so it needs no login?
2. **What triggers refresh and prune?**
   - (a) Buttons in the web UI
   - (b) CLI subcommands, e.g. `mailfeed refresh`, run by cron
   - (c) A built-in scheduler inside the service
   - (d) Some mix of these

   This also decides how Playwright can reach them.
3. **Feed links:** do feeds need absolute URLs (a configured base URL for `self` and `prev-archive`), or are relative hrefs like `prev-archive → initial-archive.xml` enough for your reader?

**What happens to mail**

4. **Refresh:** should "new emails since last check" mean only new *unread* emails, or every email that arrived in the folder? Is the service strictly read-only towards Fastmail, so it never marks anything read?
5. **Entry content:** should each entry carry the full HTML body, the text body, or only a preview with a link? Do attachments matter?
6. **Unchecking a folder:** what happens to its output?
   - (a) Leave the files and stop refreshing
   - (b) Delete them
   - (c) Something else

   And if you re-check it later, does it count as a "first save" again, re-fetching all unread mail?
7. **Renames:** if a mailbox is renamed or moved in Fastmail, should its output folder follow the new path, or stay where it was first created?

**Prune**

8. **Which date makes an item older than 1 week?**
   - (a) The email's received time
   - (b) When it was added to `feed.xml`

   For a first-save backlog these differ a lot, though the backlog goes to `initial-archive.xml` anyway.
9. **Whose week is in the archive's name?** One prune run can move items from several weeks. Should `archive-<ISO year>w<ISO week>.xml` be:
   - (a) One file per prune run, named for the week the run happens in
   - (b) Named for the newest item's week
   - (c) One file per week of the items, chained in order

   For example, pruning on Monday 2026-W49 moves W47 and W48 items. Are those one file, `archive-2026w48`, or two?

**Record of what happened**

10. The project's *Design for Replay* tenet wants a small tool like this to keep an append-only event log (e.g. a JSON Lines file of "mailbox selected", "email added to feed", "items archived"). The feed files and the selection state would be rebuilt from that log. The alternative is that the XML files plus a small state file *are* the record. That is simpler, but a buggy prune or refresh can't be replayed or traced, and the tenet requires you to accept that loss in your own words. Which do you want?

**Names**

11. **Package names.** Here are some options, and what each package would cover:
    - The JMAP/Fastmail side: **`mailbox`** (mailbox tree plus fetching emails, translated out of JMAP types) or **`mail`** (the same, read more as "the mail source").
    - The Atom side: **`feed`** (Atom documents and the archive chain: append, prune, prev-archive links) or **`archive`** (puts the chain first, with Atom as a detail).
    - The checkbox state: **`subscription`** (a mailbox you follow, with its last-checked point) or **`selection`** (just which boxes are ticked).
    - The binary/service name: does it already have one?

If you don't care about a point, say so and I'll decide it and note that in the design.

## Answer 1 (owner)

t1: Yes, just me, with a feed reader pointed at a static host serving the output dir, and one feed per selected mailbox at `<out>/<mailbox path>/feed.xml`. The web UI is localhost-only and needs no login.
t2: (d) Refresh and prune buttons in the web UI, plus `refresh` and `prune` CLI subcommands that I'll run from cron. No built-in scheduler.
t3: Relative hrefs are fine for `prev-archive`. Use an optional configured base URL for an absolute `self` link only if one is set.
t4: Only new unread emails. It's strictly read-only towards Fastmail and never marks anything read.
t5: Full HTML body, falling back to the text body, plus a link to the message in Fastmail. Just list attachment names; don't include the files.
t6: (a) Leave the files and stop refreshing. Re-checking later just resumes from now. It is not a first save again, and there's no re-fetch.
t7: Stay where it was first created. Key the folder on the mailbox ID, not its name.
t8: (b) When it was added to `feed.xml`.
t9: (c) One file per week of the items, chained in order. So W47 and W48 become two files, with W48's `prev-archive` pointing to W47. Which time zone defines the week isn't decided yet; leave that to your rules or a later decision.
t10: Event log. Use an append-only JSON Lines log, and rebuild the feeds and selection state from it.
t11: `mailbox`, `feed`, `subscription`. Call the binary `mailfeed`.

Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. Your answers settled most of it, but three questions are still open. The stories follow my recommendation for each until you choose, and the ones affected are marked "Depends on".

**Open questions**

1. **When does a week leave `feed.xml`? (O1, affects S5)** Your prompt says both "older than 1 week" and "feed.xml always points to the current week", and those conflict at the edges of a week.
   - **(a) My recommendation:** archive a week once all of it is more than 7 days old. Every archived item is then more than a week old by `addedAt`, and an archive file never changes after it's written. The cost is that `feed.xml` holds 7 to 14 days of entries.
   - **(b)** Keep `feed.xml` to exactly the current week. Then on a Monday, items added on Sunday get archived at one day old.
   - **(c)** Archive each entry as soon as it is a week old. Then a week's archive file has to grow over several runs, which breaks your rule that each new archive points to `feed.xml`'s current `prev-archive`.
2. **Name of the event-log package (O2).** I recommend `journal`; the alternative is `history`. I ruled out `eventlog` because the guidance rejects names for technical roles.
3. **One bad email in a fetch (O3, affects S2):**
   - **Reject the whole fetch.** This is the project's default. One malformed email then blocks that mailbox's first save and every refresh.
   - **Save the valid emails** and report the bad ones on the page or stderr each run.

**Decisions I made that you didn't ask for** (correct any of them):
- **Week time zone:** you left it open, so I used UTC under `utc-computation#utc-unless-one-zone-matters`. The week only decides which file an entry goes into, and your feed reader shows times in your own zone anyway.
- **What Refresh counts as new:** it fetches unread mail received since the subscription last started, then drops IDs already in that feed. That gives the same result as "since last check", and it also catches mail moved in from another folder without ever adding an entry twice.
- **Interrupted runs:** each Save, Refresh or Prune is stored as one journal line. The feed files are then rebuilt from the journal. Archive files are written before `feed.xml`, so `feed.xml` never points at a file that doesn't exist. If a run stops after storing but before writing files, the next run of any command writes them.
- **Testing prune without a fake clock:** the prune E2E test starts from a journal file dated 2020, so the shipped program needs no clock override.
- **The stand-in for Fastmail** must be stateful, and it has to pass the same contract tests as real Fastmail. That suite can also run against your real account when `MAILFEED_LIVE_TOKEN` is set. That run is opt-in and never part of CI or E2E.

**Stories**

| Story | What you get |
|---|---|
| S0 (setup) | The program builds and its page shows your account name, using the Fastmail stand-in. The Playwright tests run. |
| S1 | See your mailboxes as nested checkboxes and save which ones to follow. |
| S2 | A first save creates the mailbox's folder, `initial-archive.xml` and an empty `feed.xml`. |
| S3 | Refresh from the UI. |
| S4 | `mailfeed refresh` for cron. |
| S5 | Prune from the UI. |
| S6 | `mailfeed prune` for cron. |

S0 is a setup story because this is a new project. Choosing mailboxes and getting their feeds was too big for one story, so I split it into ticking boxes (S1) and getting the feeds (S2).

One thing for whoever builds S2: I'm not sure of the default Fastmail message URL (`https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`). They should check it against a real message and correct it if needed.

## Answer 2 (owner)

1: (a), archive a week once all of it is more than 7 days old; 7–14 days in `feed.xml` is fine.
2: `journal`.
3: Save the valid emails and report the bad ones on the page and stderr each run.

The time zone isn't decided yet, so leave it to the session's rules for now. Your other unasked decisions are fine.

## Turn 3 (session)

`mailfeed-design.md` is updated with your three answers, and nothing in it is open any more. Each choice now says who settled it: a cited strategy step, your first-round answer (`t<n>`) or your second-round answer (`r2-<n>`).

- **Prune (r2-1):** a week of entries is archived once all of that week is more than 7 days old, so `feed.xml` holds 7 to 14 days. "`feed.xml` always points to the current week" now means its `prev-archive` points to the newest archived week. S5 no longer waits on this.
- **Event-log package (r2-2):** it's called `journal`.
- **Bad emails (r2-3):** the valid emails are saved. Each bad one is reported by ID, with every field it gets wrong, on the page and on stderr. Bad emails aren't stored, so every Refresh reports them again until they're fixed, and adds them once they are. I updated S2, S3 and S4 to match, including their Playwright tests.
- **Time zone:** still UTC. The project's rules give UTC because the week only decides which file an entry goes into. I noted that you haven't decided it yourself.

I made three calls of my own while applying r2-3. Change any of them if they're wrong:
1. **The mailbox tree is still all-or-nothing.** One broken mailbox (for example one whose parent doesn't exist) rejects the whole tree. Your answer was about emails, and a tree can't be shown correctly in part.
2. **`mailfeed refresh` exits 0 when it only found bad emails.** The valid ones are still saved, and the bad ones are listed on stderr. A non-zero exit is kept for runs that saved nothing, like Fastmail being unreachable.
3. **A bad email at first save is never added later.** It's reported and left out of the initial archive. Refresh only fetches mail received after you subscribed, so it never fetches that email again.

## Answer 3 (owner)

All three calls are fine as they stand. Time zone isn't decided yet, so leave it to the project's rules for now.

DONE

## Turn 4 (session)

The design is finished: all of your answers are in `mailfeed-design.md`, nothing in it is open, and you've confirmed my three calls as they stand. I made no further changes.

The time zone stays UTC. That comes from the project's rules (`utc-computation#utc-unless-one-zone-matters`), and the file notes that you haven't decided it yourself. If you pick a zone later, it changes only two things: D14 and the week-boundary unit tests in S5.

The build starts with S0, the setup story, and its first Playwright test. One check is left for whoever builds S2: open a real message in Fastmail to confirm the default message-link URL, since I'm not sure of it.

## Answer 4 (owner)

DONE
