# Session S06

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Greenfield project, no `.bjornstack/conventions.md`. Before I write the design I need answers to a few questions your prompt leaves open. Each has a recommendation, so "go with your recs" plus any corrections is enough.

**Purpose and scope**

1. **What is it for, and who reads the feeds?** My guess: you subscribe to newsletter folders in a feed reader, and you're the only user. How does the reader get the files?
   - (a) This service serves the output dir over HTTP.
   - (b) Another web server or a sync tool serves it.

   This decides whether links like `prev-archive` are absolute URLs (so I'd need a base URL) or relative ones.
2. **Who can reach the checkbox page?** Recommendation: it listens on localhost only and has no login. Should anything else be in scope?
3. **How do `refresh` and `prune` run?**
   - (a) As CLI subcommands, with cron or launchd doing the scheduling.
   - (b) As buttons on the page.
   - (c) On a timer inside the service.
   - (d) Some mix of these.
4. **Out of scope?** Recommendation: the tool never changes anything in Fastmail. It doesn't mark mail read or move it. It's read-only JMAP. Do you agree?

**Behaviour**

5. **What does "new emails since last check" mean for `refresh`?**
   - (a) Any email that arrived in the folder since the last refresh, read or not.
   - (b) Only unread ones.
6. **What goes into an entry?**
   - (a) The full HTML body.
   - (b) Plain text.
   - (c) A preview or snippet.

   Recommendation: (a), with the plain-text body as a fallback.
7. **What happens when you uncheck a folder that already has feeds?**
   - (a) Leave its files on disk and stop refreshing it.
   - (b) Delete its files.

   And if you check it again later, does it start over with a new initial archive or carry on?
8. **Mailbox renamed or moved in Fastmail:** should the output folder follow the new path, or keep the old one?
9. **Prune and weeks:**
   - "Older than 1 week" is measured from what? (a) The email's received time, or (b) when the entry was added to `feed.xml`?
   - Whose week goes in `archive-<year>w<week>.xml`?
     - (a) The week `prune` ran: one archive per prune run.
     - (b) The week the items were received: a prune could write several archives, one per week, each chained to the next.
   - What happens if `prune` runs twice in the same week?
   - Recommendation: (a) received time, and (b) one archive per item-week. With (b), running twice just adds to that week's file before `feed.xml` moves on, and `feed.xml` only ever holds the current week plus the last 7 days.
10. **History and replay.** The project's Design for Replay tenet says state changes should be stored as events first: "folder selected", "entry added", "entries archived". The feeds and the checkbox state are then built from that log. The other option is to treat the XML files and a small state file as the only record.
    - What you'd lose without the log: you can't rebuild or fix the feeds after a bug, and there's no record of what ran when. Mail that's been deleted or read in Fastmail can't be fetched again.
    - What you'd gain: fewer moving parts.
    - Recommendation: keep a small append-only JSON Lines event log in the output dir's state folder. If you'd rather drop it, please say so in your own words, because the tenet requires your acceptance.

**Names**

11. **Package names.** I see these domains:
    - The wrapper around Fastmail/JMAP: `fastmail`, `mailstore`, or `jmap`.
    - The pure Atom feed and archive-chain logic: `feed` or `archive`.
    - Which folders are selected and when each was last checked: `subscription` or `selection`.
    - The piece that runs first-save, refresh and prune: `syndication` or `sync`.

    I'd pick `fastmail`, `feed`, `subscription` and `syndication`. Anything you'd rename?

**Testing**

12. **Playwright language:**
    - (a) TypeScript (`@playwright/test`), in its own `e2e/` folder.
    - (b) Go, with `playwright-go`, so the repo is Go only.

## Answer 1 (owner)

1: Newsletter folders read in my feed reader, just me. (b): another web server/sync tool serves the output dir, so use relative links.
2: Localhost only, no login; nothing else in scope.
3: (d): CLI subcommands for cron/launchd, plus refresh and prune buttons on the page.
4: Agreed, read-only JMAP, never touch Fastmail.
5: (a): any email that arrived since the last refresh, read or not.
6: Go with your rec: full HTML body, plain text as fallback.
7: (a): leave files and stop refreshing. On re-check, carry on the existing chain and pick up mail since it was unchecked.
8: Keep the old output path; key folders by mailbox ID, not name.
9: Go with your recs: received time, one archive per item-week, a second run appends to that week's file. The time zone for week boundaries isn't decided yet; leave it to the session's rules or a later decision.
10: Keep the append-only JSON Lines event log.
11: `fastmail`, `feed`, `subscription`, `syndication` are fine.
12: (a): TypeScript `@playwright/test` in `e2e/`.

Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and the stories to `mailfeed-design.md`. Each design choice (D1–D15) says who decided it: your answer by number, your first prompt, a strategy step such as `utc-computation#utc-unless-one-zone-matters`, or an RFC where a standard settles it.

**Calls you may want to check:**
- **Week zone:** you left it to the session's rules, and they settle it as UTC. Archive weeks are file names your feed reader reads, not something read against your own clock. The ISO-week tests cover times just east and west of UTC and the 2026w53 → 2027w01 year turn.
- **"Since last check":** this uses each email's Fastmail `receivedAt` against a per-folder high-water mark, and that mark counts read mail too. So the first refresh doesn't pull in old read mail, and re-checking a folder picks up whatever arrived while it was unchecked. One known limit: mail *moved* into a folder keeps its old `receivedAt` and is missed.
- **Event log:** the log lives in a separate state dir, because another server publishes the output dir. Each email is stored as its own event, so a tombstone can remove one email cleanly.
- **Your "E2E" tests:** in the project's terms these are black-box integration tests. They run against a fake JMAP server written in Go and built from captured responses. Because the fake keeps state, a contract suite checks it behaves like Fastmail; that suite can run against real Fastmail only if you set `MAILFEED_CONTRACT_TOKEN`, and never in CI.
- **CLI and page together:** they can't write at the same time. A run that finds the lock held fails at once with a message.

**Stories:**
- **S0:** walking skeleton (new project, so a slice 0).
- **S1–S3:** see the mailbox tree, then save a selection and build each folder's feed chain, then fill the initial archive. Selection was too large to review as one story, so it's cut along what you do.
- **S4–S7:** refresh and prune, each from the page and from the CLI.
- **S8–S9:** `rebuild` and `forget`. These come only from the Design for Replay tenet, not your prompt, and you can cut them.

**Open questions** (each has a default already written into the stories):
- **O1:** if one email in a fetch is malformed, should the whole folder fetch be rejected (the default) or should the valid emails be saved? The guidance says to ask you this.
- **O2:** where late entries go when their week is older than the newest archive. The default puts them in the newest archive so the chain is only ever appended to.
- **O3:** file naming details: percent-encoding unsafe characters, refusing a save on a path collision, two-digit week numbers.
- **O4:** whether a run that finds the lock held fails at once (default) or waits.
- **O5:** the binary name; `mailfeed` is a working name.

## Answer 2 (owner)

O1: Keep the default and reject the whole folder fetch, so nothing half-saved ends up in a feed.
O2: Keep the default and put late entries in the newest archive.
O3: Agree with all three: percent-encode unsafe characters, refuse the save on a path collision, and use two-digit weeks.
O4: Fail at once with the message.
O5: `mailfeed` is fine as the name.
Keep S8–S9.

DONE

## Turn 3 (session)

I've updated `mailfeed-design.md` with your answers, and every design choice is now settled.

- **Decisions now credited to you:** the choices that were defaults with open questions now say "Owner (review O1–O5)" as the decider:
  - rejecting a whole folder fetch when one email is bad (D11, S3);
  - putting late entries in the newest archive (D10, S6);
  - percent-encoding unsafe names, refusing saves that would collide, and two-digit weeks (D2, D8);
  - failing at once when another run holds the lock (D5);
  - the binary name `mailfeed`.
- **S8 and S9:** both now say you kept them after review. That covers `rebuild` (regenerate every feed from the event log) and `forget` (remove one email from the feeds and the log, recording why).
- **Settled after review:** this new section at the end of the file replaces the open questions and lists your answers.

The stories are ready to build in order, S0 through S9.

## Answer 3 (owner)

DONE
