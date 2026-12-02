# Session S01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all the strategies and both tenets. Before I write the design, a few things only you can settle. Where I have a recommendation, I've marked it. You can just reply with letters.

**Purpose and users**

1. **Who uses it, and how do the feeds reach a reader?** I'm assuming it's just you, running it on your own machine or server, and reading the feeds in a feed reader. How does the reader get the files in the output dir?
   - (a) This service serves the output dir over HTTP itself.
   - (b) Something else serves or syncs them, like nginx or Syncthing. The service only writes files.
   - Also: should the checkbox page be open to anyone who can reach the port, or does it need a login?

2. **What starts `refresh` and `prune`?**
   - (a) Buttons on the page.
   - (b) CLI subcommands, run by cron.
   - (c) A built-in schedule. If so, how often?
   - (d) A mix. Which?

3. **What counts as "new" for `refresh`?**
   - (a) Any email that arrived in the folder since the last check, read or unread.
   - (b) Only unread emails that aren't in the feed yet.

   Also, should the service ever change anything in Fastmail, like marking emails as read? I'm assuming it only ever reads.

4. **What goes in each feed entry?**
   - (a) The full HTML body.
   - (b) The plain-text body.
   - (c) A preview plus a link that opens the email in Fastmail.

**Selection lifecycle**

5. **Unticking a folder:**
   - (a) Stop refreshing it and leave its files as they are.
   - (b) Stop refreshing it and delete its files.

   If you tick it again later, does that count as a "first save" again, so it re-fetches all unread into a new initial archive? Or does it carry on with the existing feed?

6. **A folder that gets renamed or moved in Fastmail:**
   - (a) Its output directory moves to match.
   - (b) It stays at the path it got when it was first selected.

**Prune**

7. "Older than 1 week" and "feed.xml always points to the current week" pull in different directions when entries span more than one ISO week:
   - (a) **(recommended)** Move whole ISO weeks. Every entry from before the current ISO week goes into `archive-<ISO year>w<ISO week>.xml`, one file per week, chained oldest to newest. feed.xml holds only the current week. An archive file never changes once it's written, which is what RFC 5005 expects of archive documents.
   - (b) A literal 7-day cutoff, with archives named by each entry's ISO week. The last archived week can gain more entries on a later prune, so that archive file changes after it's written.

**Names**

The package names define the domains, so I'd like you to pick them.

8. **The domain that holds which mailboxes are followed and what has been captured from each:**
   - `subscription`: "you subscribe a mailbox to become a feed". It covers ticking and unticking, plus the "first save" rule.
   - `selection`: closer to the UI wording. It covers the checkbox state and nothing else, so the capture state would need its own package.
   - `follow`: a verb-ish domain name, covering the same ground as `subscription`.

9. **The append-only event store.** The Design for Replay tenet applies to small local tools by default, so I'll store events as JSON Lines and derive the feed files from them. What should that package be called?
   - `journal`
   - `ledger`
   - `history`

   For the other packages, I plan to use `fastmail` for the JMAP adapter, which keeps Fastmail's types out of the rest of the code, and `feed` for Atom documents and the archive chain. Tell me if you'd rather use other names.

10. **The service and binary name**, if you already have one in mind.

Once I have your answers, I'll write the design (each choice with who made it) and the stories to one markdown file in the working directory.

## Answer 1 (owner)

t1: (b) — the service only writes files; nginx serves them. No login, it listens on localhost only.
t2: (d) — a "Refresh now" button on the page, plus `refresh` and `prune` CLI subcommands run by cron.
t3: (b) — only unread emails not already in the feed. Yes, read-only; it never changes anything in Fastmail.
t4: (c) — a preview plus a link that opens the email in Fastmail.
t5: (a) — stop refreshing, leave the files. Re-ticking carries on with the existing feed; no new initial archive.
t6: (b) — it stays at the path it got when first selected.
t7: (a) — whole ISO weeks, as recommended.
t8: `subscription`.
t9: `journal`. `fastmail` and `feed` are fine.
t10: `mailfeed`.

Zone, country, locale and currency aren't decided yet; leave them to the session's rules or a later decision.

Please put the design and stories in one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. Every design choice says who decided it: one of your answers (t1–t10), or a strategy step, which you can overrule.

**Two things are still open.** The stories use a default for each, so building can start before you answer:
- **O1 – a mailbox fetch with one invalid email.** The default is to reject that folder's whole fetch for that run, and the other folders carry on. The other option is to save the valid emails and report the bad ones by id. The guidance says I have to ask you this rather than decide it myself.
- **O2 – the Fastmail link.** Please paste the URL your browser shows when you open an email in Fastmail. The link is built from a setting (`MAILFEED_MESSAGE_URL`), and the tests set their own value for it, but the real default needs this URL.

**Calls I made that you may want to check:**
- **Which week an entry belongs to.** Prune groups entries by when mailfeed added them to `feed.xml`, not by when the email arrived. You chose that archives never change once written. Grouping by arrival time would break that whenever an old unread email is moved into a folder.
- **What the stored log keeps.** Every change is stored as an event in an append-only file, and the feed files are built from those events. The events keep the subject, sender and preview, not just the email id, so the feeds can be rebuilt even after you delete mail in Fastmail.
- **Scope I added beyond your list:**
  - `mailfeed rebuild`, which regenerates every feed file from the stored events.
  - `mailfeed forget <emailId>`, which removes an entry everywhere and keeps a record of why.
  - The page refuses form posts from other websites. Without a login, any site open in your browser could otherwise post to it.

  The project's Design for Replay principle asks for the first two, and the third covers the no-login page. Each is its own slice or acceptance criterion, so any of them is easy to drop.
- **Testing:**
  - The Playwright tests run against a fake JMAP server written in Go.
  - Its sample data is written by hand, not captured from your account, so none of your mail ends up in the repo.
  - The prune test runs a test-only build with a clock the test controls. The shipped binary has no way to override the time.
- **Slicing.** There are nine stories:
  - **Slice 0:** the binary and test setup.
  - **Slices 1–3:** see your mailboxes, then save ticks, then get the initial feeds. This is split because it would be too big to review as one change.
  - **Slices 4–5:** refresh from the CLI, then the "Refresh now" button.
  - **Slices 6–8:** prune, rebuild, forget.

## Answer 2 (owner)

O1: Save the valid emails and report the bad ones by id; one bad email shouldn't hold back the rest of the folder.
O2: It looks like `https://app.fastmail.com/mail/Inbox/T1a2b3c4d5e6f7.M8g9h0i1j2k3l4?u=abcd1234`, so use `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}?u={accountId}` as the template, which is the format I see in my browser.
The other calls are fine: group by when the entry was added, keep the full events, and keep rebuild, forget and the cross-site post check. DONE

## Turn 3 (session)

I've updated `mailfeed-design.md`, and nothing in it is open any more.

- **O1 – invalid emails (§11, slices 3 and 4):** mailfeed saves the valid emails in the folder's write. It reports each rejected email by id, with the fields that failed. A rejected email isn't stored, so it stays unread and the next refresh tries it again. Two cases still fail the whole folder for that run: a bad mailbox list from Fastmail, or a failure like a refused connection.
- **O2 – the Fastmail link (§7, slice 3):** `MAILFEED_MESSAGE_URL` now defaults to `https://app.fastmail.com/mail/{mailboxName}/{threadId}.{emailId}?u={accountId}`, and every value is URL-escaped.

Each answer is cited as *Owner, O1* or *Owner, O2* where it's used. The open-items section is now a short "Settled follow-ups" list.

I also made three calls while working these in:

- **Folder name in links:** `{mailboxName}` is the name saved when you first ticked the folder, not its current name in Fastmail. That keeps a rebuild byte-identical and matches t6, where the output path stays put. The cost is that if you rename a folder in Fastmail, that feed's links keep the old name. If those links stop working after a rename, the fix is to use the current name and accept that a rebuild could then produce different files.
- **Exit status:** `mailfeed refresh` exits non-zero when any email was rejected, so cron reports it.
- **Ids in the link:** your example URL has a `T…` thread id and an `M…` email id. I've assumed Fastmail's JMAP ids already carry those prefixes, because that's what your template implies. The first real refresh will show whether the links open the right email.

## Answer 3 (owner)

DONE
