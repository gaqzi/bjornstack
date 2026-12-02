# Session S03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all the strategies and both tenets. The prompt settles most things. The questions below are the ones only you can answer. Each has options, and the one I'd pick is marked **(rec)**.

**What it's for**

1. **Who reads the feeds, and how do they get them?** The `prev-archive` links depend on the answer.
   - a) The service serves the output dir itself over HTTP. Links are relative (`initial-archive.xml`).
   - b) Something else serves the output dir, like a static host or synced folder. I'd need the public base URL so links can be absolute.
   - Also: does this run on your own machine on localhost only, or on a server? And where should the Fastmail API token come from (env var **(rec)**, or a file)?

2. **What starts refresh and prune?**
   - a) Buttons in the web UI. Playwright can then drive the whole flow.
   - b) CLI subcommands (`refresh`, `prune`) run by cron.
   - c) Both, plus a built-in schedule.
   - **(rec)** a) plus b): the same operations, reachable both ways. No built-in scheduler.

**Behaviour**

3. **The prune rule.** "Older than 1 week" and "feed.xml always holds the current week" can disagree. Which is it?
   - a) Prune moves every item whose ISO week is before the current ISO week. Each past week gets its own `archive-YYYYwWW.xml`, and they're chained oldest to newest. **(rec)**: this keeps "feed.xml = current week" true.
   - b) Prune moves items older than 7 days into one archive, named for the week the prune runs.
   - Second part: is an item's week set by when the email was **received**, or by when it was **added to the feed**? I'd pick received.

4. **What counts as new on refresh, and what does an entry show?**
   - New: (a) every email that arrived in a selected folder since the last check, or (b) only those still unread when refresh runs.
   - Entry content: (a) the full HTML body inline, (b) a text preview plus a link to open it in Fastmail, or (c) both.

5. **Unchecking a folder.** Should it (a) stop refreshing and leave its files in place, or (b) also delete its output folder? If you check it again later, should it fetch all unread again or pick up from where it stopped?

6. **One bad email in a batch.** If one email from Fastmail fails validation (for example, it has no `receivedAt`), should refresh (a) reject the whole batch and add nothing, or (b) add the valid emails and report the bad ones?

**Names**

7. **Project and package names.** Here's my proposal; correct anything:
   - Project/binary: `mailfeed`, `jmapfeed`, or your name.
   - `fastmail`: the JMAP client. It turns Fastmail's types into our own, and nothing else imports JMAP types.
   - `feed`: Atom documents and the archive chain (pure computation: building entries, prune split, `prev-archive` rewiring).
   - The selected folders and how far each has been read. Possible names:
     - `subscription`: the folders you follow, with each one's read position.
     - `selection`: just which boxes are checked.
     - `watch`: folders being watched.
     - **(rec)** `subscription`. It's the only one of the three that also covers the read position.

**Testing**

8. **Where do the stubbed JMAP responses come from?** I can't reach your account.
   - a) Hand-written fixtures that follow RFC 8621 (JMAP Mail).
   - b) You run a small capture command once against your account, and we commit a cleaned copy.
   - **(rec)** a) now, with b) added later if Fastmail's actual responses turn out to differ.

Once you've answered, I'll write the design (decisions and the guidance or answer behind each) and the stories into one markdown file.

## Turn 1 (owner)

t1: a) The service serves the output dir itself over HTTP with relative links. It runs on my own machine, localhost only. The token comes from an env var.

t2: a) plus b), as you recommend. No built-in scheduler.

t3: a), one archive per past ISO week, chained oldest to newest. An item's week is set by when the email was received. The timezone used for ISO weeks isn't decided yet, so follow your rules or leave it for later.

t4: (a) every email that arrived since the last check. Entries should have (c) both the full HTML body and a preview with a link to Fastmail.

t5: (a) stop refreshing and leave the files in place. When rechecked, pick up from where it stopped.

t6: (b) add the valid emails and report the bad ones.

t7: `mailfeed` for the project and binary. `fastmail`, `feed` and `subscription` are all fine.

t8: a) now, with b) later if needed.

Please write it all to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. The design part has 26 decisions in dependency order, each citing your answer (t1–t8), a guidance step, or a named fact. The stories part has Slice 0 plus 8 vertical slices, each with acceptance criteria.

These are the calls I made on my own; any of them is yours to correct:

- **ISO weeks in UTC (D14).** You left this to my rules. The rules say UTC because a feed reader reads the archive names, not a person against a local clock. If you want your own time zone, it becomes an input to the week calculation.
- **Every change is stored as an event first (D6).** A journal file is written before anything else, and the feed files are rebuilt from it. Email HTML is kept in that journal so the files can still be rebuilt after you delete mail in Fastmail.
- **New mail is found by receive time (D9).** Refresh asks Fastmail for mail received since each folder's checkpoint, instead of using JMAP's change tracking. That way, re-checking a folder after any length of pause still works. The cost: an old email moved into a folder later is not picked up.
- **Late arrivals (D13).** An email that arrives after its week was already archived goes into that week's existing archive, and the chain doesn't change. Prune also covers paused folders, so `feed.xml` always holds only the current week.
- **The CLI goes through the running service (D2).** `mailfeed refresh` and `prune` send their request to `serve` rather than opening the data themselves, so there is only ever one writer.
- **Extra package names (D4):** `journal`, `site`, `internal/a` and `internal/jmapstub`.
- **Naming details:** archive weeks have two digits (`archive-2026w05.xml`, so they sort by date), and folder names are cleaned up so they can't escape the output folder.

One fact is still open: the exact format of a link that opens an email in Fastmail's web app. It's built in one place, and Story 3 asks you to click one entry's link to confirm it works.

On testing: Playwright tests run against a fake Fastmail server and never reach the real one. The design calls them "black box integration" tests, because in the guidance "end-to-end" means nothing is faked.

## Turn 2 (owner)

DONE

