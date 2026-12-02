# Session S3: the session's turns and the owner's answers

## Turn 1 (session)

I've read the guidance that applies here: packaging, boundary ownership, scrub-on-entry, UTC, time in tests, the test layers, thin slices and the Design for Replay tenet. Before I list the design choices, I need some answers that your brief doesn't give.

**What it's for and who uses it**

1. **Who reads the feeds, and how?** I assume you subscribe to each folder's `feed.xml` in a feed reader so you can read newsletters there instead of in Fastmail. Is that right? Does anyone besides you use the web page or the feeds?
2. **How does the reader get to the files?** Does this service serve the output dir over HTTP, or does something else serve it (nginx, a static host, a synced folder)? Atom's `prev-archive` and `self` links need URLs. If they should be absolute, what is the base URL (for example `https://feeds.example.com/`)?
3. **Where does it run, and who can reach the checkbox page?** For example, only localhost on your machine, or a server behind auth you already have.

**Behaviour your brief leaves open**

4. **How are refresh and prune triggered?**
   - (a) CLI subcommands that you run from cron or launchd
   - (b) buttons on the page
   - (c) a scheduler inside the service
   - (d) a mix of these
5. **What counts as a "new email" for refresh?**
   - (a) Anything that arrived in the folder since the last check, even if you've already read it in Fastmail
   - (b) Only what is still unread at refresh time

   Also: does an older email that you move into a selected folder count as new?
6. **What goes in each entry?** Subject as the title, and sender as the author. For the body, is it the full HTML body, the plain-text body, or just a short preview with a link back to Fastmail?
7. **Prune with weeks of backlog.** Suppose prune hasn't run for three weeks. Do you want:
   - (a) one archive file per ISO week of the entries (three files, chained oldest to newest), or
   - (b) one archive named for a single week, holding everything older than 7 days?

   Related: does "older than 1 week" mean a rolling 7 days, or "before the start of the current ISO week"? Your line "feed.xml always points to the current week" suggests the second.
8. **Unchecking a folder.** What happens to its output dir and feeds? Options: left as they are and no longer refreshed, or deleted. If you check it again later, does it start over with a new initial archive?

**Out of scope.** I plan to treat all of these as out of scope; correct me if any belong in:
- marking emails read or changing anything else in Fastmail
- more than one Fastmail account
- attachments
- auth on the web page itself (beyond what you say in question 3)

**One design question that's yours to decide.** By default the guidance (the *Design for Replay* tenet) wants the tool to keep its own append-only event log, with entries like "mailbox selected", "email captured" and "week pruned". The feed XML files and the saved checkbox state would be built from that log, so they can be rebuilt if a bug corrupts them. The alternative is to treat the XML files and a small state file as the only record. That's fewer parts, but you lose two things:
- a feed broken by a bug can't be rebuilt, because Fastmail may no longer hold an email you've since deleted
- there's no history of what the tool did

You'd need to accept that loss in your own words. Which do you want?

## Answer 1 (owner)

1: Yes, just me, reading newsletters per folder in my feed reader; nobody else uses the page or feeds.
2: The service serves the output dir over HTTP itself; use a configurable absolute base URL (e.g. https://feeds.example.com/), with links built from it.
3: On my home server, checkbox page bound to localhost/LAN only, no other auth.
4: (d) CLI subcommands for cron, plus refresh and prune buttons on the page.
5: (a) anything that arrived since the last check, read or not; an older email moved into a selected folder does not count.
6: Full HTML body (sanitized), falling back to plain text, plus a link back to Fastmail.
7: (a) one archive per ISO week, chained oldest to newest; "older than 1 week" means before the start of the current ISO week.
8: Left as they are and no longer refreshed; re-checking resumes from where it stopped, no new initial archive.
Out of scope list: agreed, all four out.
Design for Replay: keep the append-only event log and rebuild feeds and state from it.
Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and the stories to `fastmail-feeds-design.md`. Each decision says who made it: one of your answers (Q1–Q8), a guidance step cited as `strategy#step`, or a published spec such as the Atom, feed-archiving or JMAP RFCs.

**Five questions are still open** (section 0 of the file). Each has a recommended default, and the stories are written against those defaults, so they can be built now:
- **A1, tool name:** `mailfeeds`, `letterbox` or `fmfeeds`. Default: `mailfeeds`.
- **A2, name of the package that runs select, refresh and prune:** `follow`, `capture` or `subscription`. Default: `follow`.
- **A3, invalid data from Fastmail:**
  - A mailbox whose name can't be a folder name: save the valid mailboxes, and show the bad one with its checkbox disabled.
  - An email with no usable received date: reject that folder's whole fetch and retry next run, so the "last checked" point never moves past an email that was skipped.
- **A4, Playwright suite language:** `@playwright/test` in TypeScript (default) or `playwright-go`.
- **A5, a fact I need:** the URL format Fastmail uses for one email, for the link back from each entry. Please open an email at app.fastmail.com and paste its URL with the ids blanked out. The default template in the file is a guess, not verified.

**Decisions I made that you may want to correct:**
- **Single writer:** the CLI commands don't write any files. They send a request to the running server, which is the only thing that writes the event log and the feeds. Feeds and the checkbox page are on separate ports, so putting the feeds behind your public URL doesn't expose the page.
- **Refresh:** "new" is based on Fastmail's received time. I add a 5-minute overlap to cover clock differences and skip email ids it has already seen, so nothing is missed or duplicated. If one folder fails, the others still refresh, and the failed folder's "last checked" point doesn't move.
- **Weeks are counted in UTC** (Monday 00:00Z), not your local zone.
- **Feed URLs are fixed** at first selection, so renaming a folder in Fastmail doesn't change the URL your reader is subscribed to.
- **Late emails:** if a refresh brings in an email from a week that has already been archived, prune adds it to that week's existing archive file.
- **Sanitizing keeps remote images**, which newsletters often use for tracking.

**How the work is cut:**
- **Slice 0:** the service builds and runs on your home server.
- **Slices 1–2:** choose and save folders, then get each folder's `feed.xml` and `initial-archive.xml`. I split this into two because as one change it was too big to review.
- **Slice 3:** refresh.
- **Slice 4:** prune.
- **Slice 5:** rebuild every feed from the event log.

The Playwright tests point the service at a stand-in for Fastmail through the JMAP session URL setting, and the setup fails if that URL's host is `api.fastmail.com`.

## Answer 2 (owner)

A1: `mailfeeds`.
A2: `follow`.
A3: Both defaults are fine: disable the bad mailbox's checkbox, and reject and retry the whole folder when an email has no usable received date.
A4: `@playwright/test` in TypeScript.
A5: `https://app.fastmail.com/mail/Inbox/T<threadId>.M<emailId>?u=<accountId>`. The path segment is the mailbox name.

The other decisions stand as written. The time zone for weeks is not decided yet, so leave it to the session's rules or a later decision.

DONE

## Turn 3 (session)

I've added your answers to `fastmail-feeds-design.md`, and every design choice except the week time zone is now settled.

**Changes from your answers:**
- **Section 0** now lists your five answers, attributed to you as A1–A5, in place of the open questions.
- **A1 and A2:** the tool is `mailfeeds` and the package that runs select, refresh and prune is `follow`, marked as your decisions in the packages table.
- **A3:** the invalid-data rules in §6 now cite your answer.
- **A4:** slice 0 now says the Playwright suite is `@playwright/test` in TypeScript.
- **A5:** the default link template is now `https://app.fastmail.com/mail/{mailboxName}/T{threadId}.M{emailId}?u={accountId}`. Each value is URL-escaped when it's filled in.

**One addition A5 required:** the link needs the Fastmail account id, so the "mailbox selected" event now stores it (§3). A rebuild only reads the event log, so the id has to be in it.

**Time zone for weeks:** §8 now says your weeks are counted in UTC. That's the guidance's default (`utc-computation#utc-unless-one-zone-matters`), not your decision. If you pick a named zone later, it becomes an input to the week and prune calculations, and §8 should record which zone and why.

**Decision for you:** the link uses the folder's name from when you first selected it. I chose that so a rebuild gives the same files every time. The catch is that after you rename a folder in Fastmail, links in earlier entries keep the old name and may stop opening the email. If that matters, the alternative is to look up the current name at render time, but then a rebuild would depend on Fastmail and not just on the log.

## Answer 3 (owner)

Keep the folder name from when I first selected it. I rarely rename folders, and a rebuild that depends only on the log matters more to me. Record that as my decision in the doc. The time zone isn't decided yet, so UTC stays as the default for now.

## Turn 4 (session)

I've recorded your decision in §10 of `fastmail-feeds-design.md`. The link back to Fastmail uses the folder's name from when you first selected it, and Fastmail is never asked for the current name. The doc credits this to you, along with your reason: you rarely rename folders, and a rebuild that depends only on the log matters more to you. It also records that you accept possibly broken links after a rename.

§8 already said what you want for the time zone, so I didn't change it. UTC is the guidance's default, the doc marks it as not decided by you, and you can pick a named zone later.

All other design choices are settled, so slices 0–5 can be built as written.

## Answer 4 (owner)

DONE
