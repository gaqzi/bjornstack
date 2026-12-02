# Session S12

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design, I need answers to a few things your prompt leaves open. I've read the guidance that applies: packaging, boundary communication, UTC, testing layers, time in tests, scrub-on-entry, failure identity, thin slices and the Design for Replay tenet. Everything that guidance settles I'll decide myself and cite in the design. These are the questions only you can answer:

**Purpose and use**

1. **Who reads the feeds, and how do they get them?** For example: a feed reader polls files that this Go service serves over HTTP, a separate web server publishes the output dir, or the files sync somewhere. This decides whether `prev-archive` links are relative or absolute (and if absolute, the base URL). It also decides whether the output dir is public, which determines whether internal state can sit beside it.
2. **What goes in each entry?** (a) the full HTML body, sanitized; (b) the plain-text body; or (c) subject, sender and a short preview with a link to the message in Fastmail.
3. **How are refresh and prune started?** Buttons in the web UI, CLI subcommands (`refresh`, `prune`), a schedule built into the service, or some mix?

**What the features mean**

4. **What counts as "new since last check" for refresh?** (a) every email that landed in the folder since the last refresh, read or unread, including ones moved in; or (b) only unread ones. I'm also assuming the service never changes anything in Fastmail (no marking as read). Is that right?
5. **Unchecking a folder:** I'd stop refreshing it and keep its files. If it's checked again later, is that a new "first save" that builds a new initial-archive, or does it pick up where it left off?
6. **How should prune split items into archives?**
   - (a) **One archive per item week:** each pruned item goes into the archive for its own ISO week, and the archives chain oldest to newest. Running prune twice in a week adds to an existing week's file.
   - (b) **One archive per run:** each prune run makes one archive named for the week it runs in. A second run in the same week needs a rule.

   Also, is "older than 1 week" measured from the email's received time or from when it entered feed.xml? And does "feed.xml always points to the current week" mean feed.xml holds only the current ISO week's items, or a rolling 7 days?
7. **Which clock decides the week?** I recommend UTC (`utc-computation#utc-unless-one-zone-matters`). Pick your own zone instead if you want weeks to roll over at your local Monday midnight; that zone then becomes a setting.
8. **One malformed email in a fetch** (for example, missing a received time): reject the whole fetch for that folder and record nothing, or record the valid emails and report the bad ones? `scrub-on-entry#step-4` requires me to ask you this.

**Names**

9. **Names:**
   - **The service and binary:** `mailfeed`, `inboxatom`, or a name you have in mind?
   - **The package that talks to the mail server:** `fastmail` (Fastmail-specific, including session discovery and the API token) or `jmap` (any JMAP server; Fastmail is only the configured URL).
   - **The package that owns which folders are selected and how far each has been read:** `subscription` (you subscribe to a folder as a feed), `selection` (closer to the checkboxes) or `watch`.
   - **The package that builds Atom documents and manages the archive chain:** one `feed` package, or `feed` (documents and entries) plus `archive` (chain and pruning).

## Answer 1 (owner)

1: A separate static web server publishes the output dir to my feed reader, so use relative `prev-archive` links. The output dir is public, so keep internal state outside it.

2: (c) Subject, sender and a short preview, with a link to the message in Fastmail.

3: Both buttons in the web UI and CLI subcommands `refresh` and `prune`. I'll schedule the CLI with cron, so no built-in scheduler.

4: (b) Only unread emails. Yes, the service never changes anything in Fastmail.

5: Pick up where it left off. No new initial-archive, and the emails it missed while unchecked aren't backfilled.

6: (a) One archive per item week, chained oldest to newest. Age is measured from the email's received time. feed.xml holds only the current ISO week's items.

7: The zone isn't decided yet. Follow your UTC rule for now and I'll decide later.

8: Record the valid emails and report the bad ones.

9: Service and binary `mailfeed`. Packages: `jmap`, `subscription`, and `feed` plus `archive`.

Please put everything in one markdown file.

## Turn 2 (session)

I've written the design and the stories to `mailfeed-design.md`. Every design choice there says who made it: your answer, the original prompt, a guidance step, or my own call. You can correct any of them.

**Calls you should know about:**

- **State is an event log.** The guidance's Design for Replay rule applies to small tools by default, so all state lives in `<state-dir>/events.jsonl`. The Atom files are rebuilt from that log after every command, so a run that stops halfway is fixed by the next command. The log also keeps each entry's fields, so feeds survive mail being deleted in Fastmail.
- **"New" is measured by Fastmail's clock.** Each folder keeps a cursor: the newest received time from Fastmail. Refresh asks for unread mail at or after it and skips any email already recorded. Ticking a folder again moves the cursor to that folder's newest mail, so nothing is backfilled.
  - **Side effect:** an unread email moved into a folder with an older received time isn't picked up. Say if you want that mail too.
- **How prune follows your answer to Q6:** `feed.xml` keeps only the current UTC ISO week. Other entries go to their own week's archive (`archive-2026w03.xml`, zero-padded so names sort), and a late week is slotted into the chain in order.
  - **Prune covers unticked folders too,** so every `feed.xml` holds only the current week. It never contacts Fastmail.
- **Archive markers.** Archive files also get `<fh:archive/>` and a `current` link back to `feed.xml`, as RFC 5005 (the archived-feeds standard) requires.
- **Coordinator package.** The code that runs save, refresh and prune lives in the module-root package `mailfeed`. The CLI and the HTTP handlers sit in `cmd/mailfeed`, so there's no package named for a technical role.
- **Failures.**
  - Only "another run holds the lock" gets its own error: the page answers 409 and the CLI exits 1.
  - Refresh reports each folder's failure and carries on with the others.
  - The CLI exits 0 even when some emails were rejected, and lists them on stderr, which cron mails to you.
- **Tests.** Your "E2E" tests count as black-box integration tests under the guidance. Each Playwright test starts its own fake JMAP server written in Node, with fictional data. Prune tests use mail received in 2020, so they pass whatever day they run. The Go tests and Playwright each run under UTC+2 and UTC−5.

**Open fact:** I couldn't confirm the URL format for a message in Fastmail's web app. The link template is a flag (`--message-url`) with a guessed default. Please open one entry's link after Story 2 and fix the default if it's wrong.

**Stories:**

| # | Story |
|---|---|
| 0 | Skeleton (`mailfeed serve` builds, starts and shows a page) |
| 1 | Folder tree with checkboxes |
| 2 | Subscribe and get the first feed |
| 3 | Refresh button |
| 4 | `mailfeed refresh` |
| 5 | Prune button |
| 6 | `mailfeed prune` |
| 7 | Untick and tick again |

Each story lists its happy-path and failure-path Playwright tests and its unit tests.

## Answer 2 (owner)

Moved-in older unread mail: no need to pick it up; the side effect is fine. I'll check the message link after Story 2. DONE

## Turn 3 (session)

I've recorded both answers in `mailfeed-design.md`:

- **Moved-in mail:** §6 now quotes your answer as the decision. Unread mail moved into a folder with an older received time won't be picked up.
- **Message link:** §7 notes that you'll open one link after Story 2 and fix the default if it's wrong.

Nothing is left to decide, and the stories are ready to build, starting with Story 0.

## Answer 3 (owner)

DONE
