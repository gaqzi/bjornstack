# Session S5: the session's turns and the owner's answers

## Turn 1 (session)

I've read all 25 strategies. Before I write the design down, I need some answers that only you can give. Most choices I can settle from the guidance, such as having a slice 0 because this is a new service, working out ISO weeks in UTC, and writing each prune file atomically. The questions below are the ones the guidance can't settle. Each has my recommendation, so you can just say "agree" where it fits.

**What it's for and how it runs**

1. **Who reads the feeds, and how do they get them?** I assume you read your unread mail in a feed reader. Does the Go service also serve the output directory over HTTP, or does something else publish it (nginx, rsync to a host)? This decides whether links are absolute (and need a base URL setting) or relative.
2. **What should start refresh and prune?**
   - (a) buttons on the page
   - (b) CLI subcommands (`refresh`, `prune`) run from cron
   - (c) a schedule inside the service

   I recommend (a) plus (b). The buttons give Playwright something to drive, and the subcommands fit cron.
3. **What does an entry carry?** Subject, sender and received time at minimum. Should the body be the full HTML, the text body, or Fastmail's ~256-character preview? Should each entry link back to the message in Fastmail's web app?

**Which emails count**

4. **What does "new emails since last check" mean for refresh?**
   - (a) Anything that arrived in the mailbox since the last check, read or unread, tracked with JMAP's own change state, so no clock is involved. Mail moved into the folder counts too.
   - (b) Only emails that are *unread* at refresh time.
   - (c) Something else.

   I recommend (a).
5. **Which date decides "older than 1 week" in prune?** The email's received time, or the time refresh added it to `feed.xml`? This matters for (4a): mail moved in with an old received date would otherwise be pruned straight away. I recommend the time it was added.
6. **Which week names the archive file?** Is it the ISO week prune *runs* in, or the week of the items themselves? With the item's week, one prune could write several `archive-YYYYwWW.xml` files, chained oldest to newest. Also, "feed.xml always points to the current week": do you mean `feed.xml`'s `prev-archive` always names the newest archive, or something more?
7. **What happens when you uncheck a folder?** Leave its files as they are and stop refreshing it, or delete its folder? And if you re-check it later, is that a "first save" again, with a new `initial-archive.xml`?

**Failure and storage**

8. **What if one email in a JMAP response is malformed** (for example, it has no received time)? Should refresh reject the whole run and write nothing, or write the valid emails and report the bad ones by id? The guidance makes me ask you this (scrub-on-entry#step-4). I recommend rejecting the whole run per mailbox: other mailboxes still go ahead, and the failed one is retried next time.
9. **Where does the saved state live** (checkbox selections and each mailbox's last-check marker)? If the output directory is published, I'd keep the state in a separate state directory set by a flag, so it never gets published.

**Names** (each package name says which part of the problem it owns)

10. The package that talks to Fastmail and turns JMAP data into this service's own types:
    - `fastmail`: says it's Fastmail-specific.
    - `jmap`: covers any JMAP server, which is what the fake server in tests is.
    - `mailbox`: named for what it provides (mailboxes and their emails) rather than the protocol.

    I lean `mailbox`.
11. The package that owns the selected mailboxes and their last-check markers:
    - `subscription`: these are mailboxes you follow.
    - `selection`: these are the boxes you ticked.

    I lean `subscription`.
12. The package that coordinates the work (first save, refresh, prune) across the other three:
    - `digest`
    - `mirror`
    - `sync`

    I lean `mirror`, since it mirrors mailboxes into feeds.

    The Atom documents and the archive chain go in `feed`. I'm treating that name as settled.

Once I have these answers, I'll write the design and stories into one markdown file in the working directory.

## Answer 1 (owner)

t1: Something else publishes it (nginx serving the output dir), so the service doesn't serve feeds; use relative links between feed files, with an optional base URL flag for absolute entry links.
t2: Agree, (a) plus (b).
t3: Subject, sender, received time, and the text body (fall back to the preview if there's no text part); yes, link each entry back to the message in Fastmail's web app.
t4: Agree, (a).
t5: Agree, the time refresh added it.
t6: The ISO week prune runs in, so one file per prune; and yes, I just mean feed.xml's prev-archive always names the newest archive.
t7: Leave its files as they are and stop refreshing; re-checking later resumes from the saved marker, not a new first save.
t8: Agree, reject the whole run per mailbox and retry next time.
t9: Agree, a separate state directory set by a flag.
t10: Agree, `mailbox`.
t11: Agree, `subscription`.
t12: Agree, `mirror`.

Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. It has 30 design choices (D1–D30), each saying what was decided and who decided it: your answer (t1–t12), a guidance step, or "my call" where neither settled it. Then it has five slices:

| Slice | What you get |
|---|---|
| 0 | The service runs and shows "Connected as …" from a fake JMAP server; the Playwright tests run against it. |
| 1 | Your mailboxes shown as nested `<ol>` checkboxes; the ticks you save are still there after a reload. |
| 2 | First save writes each mailbox's folder, `initial-archive.xml` and `feed.xml`. |
| 3 | Refresh, as a page button and as `mailfeed refresh`. |
| 4 | Prune, as a page button and as `mailfeed prune`, with the weekly archive chain. |

There's a slice 0 because this is a new service. Following mailboxes is split into slices 1 and 2 because as one slice it would be too large to review.

**Calls I made that you may want to correct:**
- **D1:** I read "absolute entry links" in t1 as making links between feed files absolute when `-base-url` is set. Links back to Fastmail are always absolute.
- **D10:** a feed's folder path is fixed at first save. Renaming a mailbox in Fastmail then doesn't move or break its feed's URL.
- **D11:** if JMAP says it can no longer list changes since the saved point, refresh falls back to emails received after the last check time.
- **D14:**
  - Entry ids are tag URIs.
  - An entry's `updated` holds the time refresh added it.
  - The Fastmail message link comes from a `-message-url` template. I'm not sure the default is Fastmail's real link format, so slice 2 requires checking it against a real message link before merging.
- **D18:** a second prune in the same week merges into that week's archive and keeps its existing `prev-archive`, so the archive never points to itself.
- **D19:**
  - Every file is written to a temporary file and then renamed into place.
  - Feed files are written before the saved state moves.
  - A lock file keeps the cron job and a button press from running at once.
- **D24:**
  - The fake JMAP server is written in Go.
  - Its test data follows the JMAP RFC response shapes rather than captured Fastmail responses.
  - Risk: if Fastmail's real responses differ from the RFC, the tests won't catch it. Replace the test data with scrubbed captures when you have some.
- **D25:** I chose `playwright-go` so the browser tests run under `go test` with everything else.
- **D5:** I named the binary `mailfeed` without asking you; rename it freely.

## Answer 2 (owner)

DONE
