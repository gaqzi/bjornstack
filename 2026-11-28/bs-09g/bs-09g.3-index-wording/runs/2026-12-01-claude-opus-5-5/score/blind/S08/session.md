# Session S08

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design I need answers to some questions. Your prompt and the project's guidance settle everything else, and I'll record those decisions in the document as calls with the strategy step that settles each one.

**What it's for and who uses it**

1. **Who reads the feeds, and how do they get them?** I assume you read them yourself in a feed reader that follows the `prev-archive` links between feed files. Does this service also serve the output directory over HTTP, or does something else serve it (a static host, Syncthing, or local files)? This decides whether the `prev-archive` links are relative (`archive-2026w48.xml`) or absolute, built from a base URL you configure.
2. **Who uses the checkbox page?** Is it just you on localhost with one Fastmail account and an API token from an env var, or do other people or other machines use it too?
3. **How do refresh and prune start?** Pick one:
   - (a) CLI subcommands (`refresh`, `prune`) that you run from cron or launchd
   - (b) buttons on the page
   - (c) a timer inside the service
   - (d) more than one of these

**What goes into the feed**

4. **What does an Atom entry contain?** Pick one:
   - (a) subject, sender, received time and the JMAP preview text
   - (b) the same plus the full body (HTML or text)
   - (c) either of those plus a link that opens the message in Fastmail's web app
5. **Which emails does refresh pick up?** Only emails that are still unread, or every email that arrived in the folder since the last check, read or not? Does an email moved into a selected folder count as new?
6. **Should prune keep the last 7 days or the current ISO week?** Your prompt says both "older than 1 week" and "feed.xml always points to the current week", and the two disagree:
   - (a) feed.xml keeps the current ISO week. Prune moves every earlier entry out, one archive file per ISO week, named for the week the entries are in.
   - (b) feed.xml keeps the last 7 days. Prune moves older entries into one archive file named for the week the prune ran.

   If prune hasn't run for three weeks, should it write three archive files chained in order (this only makes sense with option (a))?
7. **Which clock decides an entry's week: UTC, or your zone (e.g. `Europe/Stockholm`)?** Is the week something you read against your own calendar? If it is, your zone becomes a configured input. If not, UTC.
8. **Which time decides an entry's age?** The email's received time, or the time refresh added it to the feed?

**Scope**

9. **What's out of scope?** Please confirm or correct this list:
   - Unchecking a folder stops future refreshes but leaves its output directory and files alone.
   - A folder renamed in Fastmail keeps the directory name it got at first save.
   - Only one account is supported.
   - The service never changes anything in Fastmail (no marking emails as read).

**Design choices that need you**

10. **Records between runs.** The service has to remember the checked folders and, for each folder, how far it has read. Our guidance's default for a small tool is an append-only event log (JSON Lines: "folder selected", "emails added to feed", "week archived"). The current state and the XML files are built from that log. This means a run that stops halfway can be finished by running it again, and you can see what the tool did and when. The alternative is one `state.json` that is overwritten on every save. That gives up the history and the replay in return for fewer parts. Which do you want? If you pick `state.json`, please say in your own words that you accept losing the history; I'll record that in the design.
11. **Package names.** I see three domains, plus one part that ties them together and serves the page:
    - Talking to Fastmail and turning JMAP data into our own types. Options:
      - `fastmail`: names the provider, and the right choice if you'll never add another provider.
      - `mailstore`: names the role, and leaves room for another JMAP or IMAP provider later.
    - Building Atom documents and maintaining the archive chain. Options:
      - `feed`: covers both building documents and the chain.
      - `archive`: puts the weekly chain first and keeps Atom writing inside it.
      - `feed` and `archive` as two packages: worth it only if you expect the chain logic to grow.
    - Which folders are checked and how far each one has been read. Options:
      - `subscription`: one folder you follow.
      - `selection`: the set of checked boxes.
    - The part that ties them together and serves the page. Options:
      - `mirror`: the service mirrors mailboxes into feeds.
      - `service`: a plain name for the coordinator.
12. **Playwright runner.** Should the browser tests use `playwright-go`, which keeps the repo Go-only, or Node Playwright under an `e2e/` directory with its own `package.json`?

You can answer briefly, for example "1: served by Caddy at https://x/feeds/; 3: d (a+b)". I'll write the design and stories into one markdown file once these are settled.

## Answer 1 (owner)

1: Just me, in a feed reader that follows prev-archive. Something else serves the output directory as static files, so use relative links.
2: Just me on localhost, one Fastmail account, API token from an env var.
3: d: CLI subcommands `refresh` and `prune` for cron/launchd, plus buttons on the page.
4: c: subject, sender, received time, full body (HTML preferred, text fallback), and a link that opens the message in Fastmail's web app.
5: Only emails that are still unread when refresh runs. An email moved into a selected folder counts as new if it's unread and not already in a feed.
6: a: feed.xml keeps the current ISO week, with one archive file per earlier ISO week, named for the week its entries are in. Yes, three missed weeks means three archive files chained in order.
7: The zone isn't decided yet. Leave it to the session's rules or a later decision.
8: The email's received time.
9: Confirmed, all four.
10: Append-only JSON Lines event log.
11: `mailstore`, `feed` (a single package), `subscription`, `mirror`.
12: playwright-go, to keep the repo Go-only.

Please write the design and stories into one markdown file.

## Turn 2 (session)

I've written the design and stories to `mail-feeds-design.md`, but two open questions and two missing facts still block four of the seven stories. They're listed in §0 of the file:

- **A: blocks slice 5 (prune).** When an email arrives for a week that already has an archive file, where does it go? For example, an unread email from three weeks ago is moved into a followed folder after that week was pruned.
  - (a) Rewrite that week's archive file. Feed readers that cached it won't see the new entry.
  - (b) Hold it in `feed.xml` and put it in the next archive that gets written, even though that file is named for a different week.
  - (c) Give it a new file with a suffix, like `archive-2026w45-2.xml`, added at the head of the chain. **I recommend (c):** archive files never change, and each file is still named for its entries' week.
- **B: blocks slices 3 and 4.** If one email fails validation during a refresh, does the whole run fail with nothing saved, or are the valid emails saved and the bad one reported? Our guidance requires you to choose. **I recommend saving the valid ones.** Otherwise one malformed email stops every feed until you read it. The bad one is tried again on each refresh anyway.
- **C: blocks slice 3 (a fact).** Please paste the URL your browser shows for one message in Fastmail's web app, with private parts edited out. That tells me how to build the entry link.
- **D: blocks slice 0 (a fact).** What Go module path should the repo use?

**What the file contains:**
- **Design choices (§1–16).** Each records what was decided and who decided it: one of your answers, or the strategy step that settles it.
- **Slices.** Slice 0 (skeleton) → 1 (see folders) → 2 (save selection) → 3 (first save writes `initial-archive.xml` and `feed.xml`) → 4 (refresh) → 5 (prune) → 6 (full email bodies). Each has acceptance criteria, one happy and one unhappy browser test, and the unit tests under it.

**Decisions I made that you may want to change:**
- **Week zone is UTC.** You left the zone to the rules. They say UTC unless the week is read against one person's clock, and nobody has said it is. If you later want your own zone, it becomes a setting, and archives already written keep their names.
- **The event log stores each entry's full content.** That includes the body once slice 6 lands. Fastmail doesn't keep emails once you delete or move them, so the log is the only source the feed files can be rebuilt from.
- **The binary is named `mirror`,** after your name for the package that ties everything together.
- **A week with no entries gets no archive file.**
- **Fastmail is never contacted in tests.** What your prompt calls "E2E" is recorded as black-box browser tests against a fake JMAP server. Tests that use real Fastmail are not adopted.

## Answer 2 (owner)

A: Go with (c); archive files never change, and suffixed files go at the head of the chain.
B: Save the valid ones and report the bad one; retry it on each refresh.
C: `https://app.fastmail.com/mail/Inbox/Txxxxxxxxxxxxxxxx.Myyyyyyyyyyyyyyyyyyyyyyyy?u=zzzzzzzz` (thread ID, then message ID, then account ID in `u`).
D: Use `mailfeeds` as the module path.
Week zone: the zone isn't decided yet. UTC under your rules is fine until I decide otherwise. The other decisions you listed are fine as written.

## Turn 3 (session)

I've added your answers to `mail-feeds-design.md`. All seven stories (slices 0–6) can now be built without further questions, and nothing is blocked. §0 now lists your follow-up answers.

**How each answer changed the design:**
- **A (suffixed archives):** Archive files are never rewritten. If a past week already has an archive, prune writes its late entries to `archive-<week>-2.xml`, then `-3`, and so on. Each new file goes at the head of the chain (§12). If one prune run writes several archives, they go into the chain oldest week first. I decided that ordering myself, from your answers. Slice 5's unit tests cover a single late entry, repeated late entries, and a mix of late and new weeks in one run.
- **B (save the valid emails):** A bad email is reported and left out, and the next refresh tries it again (§9). The CLI still exits 1 so cron reports the bad email, and the page shows a warning but returns 200 (§14). This applies only to emails. A bad mailbox in Fastmail's folder list still fails the whole page or save, because a folder tree with gaps would be misleading. Slices 3, 4 and 6 have acceptance criteria and tests for this.
- **C (Fastmail link):** The entry link is `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`, built by one function in `mailstore` (§13).
- **D (module path):** Slice 0 sets `module mailfeeds`.
- **Week zone:** The design now says UTC until you decide otherwise. A later switch only affects new archives, because existing archive files never change.

One small fact is still unconfirmed. Your example link is for `Inbox`, so I've assumed a nested folder appears in the link as its URL-escaped name. If you open a message in a subfolder and paste that URL, I can confirm it. If the format turns out different, only that one function changes, so it doesn't hold up any story.

## Answer 3 (owner)

DONE
