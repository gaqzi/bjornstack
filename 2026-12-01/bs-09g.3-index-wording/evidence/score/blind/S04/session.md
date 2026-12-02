# Session S04

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the relevant guidance (packaging, boundary ownership, UTC, time in tests, test layers, slicing, replay). The request leaves some decisions that only you can make, so I have questions before I write the design file.

**Purpose and scope**
1. **What is this for?** My guess: you want to read unread mail from selected folders (for example, newsletters) in a feed reader instead of in Fastmail. Is that right? Is anyone else using it?
2. **How do the feeds reach your reader?**
   - (a) This service serves the output directory over HTTP.
   - (b) Something else serves it, such as nginx or a synced folder.
   - (c) Only local files for now.

   I also need to know whether the `prev-archive` links can be relative (`archive-2026w48.xml`) or need an absolute base URL.
3. **How are refresh and prune triggered?**
   - (a) CLI subcommands that you schedule with cron or launchd.
   - (b) Buttons in the web page.
   - (c) A timer inside the service.
   - (d) More than one of these.
4. **Unchecking a folder:** what happens to its output folder and feeds? Leave them, delete them, or stop updating them only?
5. **Fastmail side effects:** should anything ever happen on Fastmail, such as marking mail read or moving it? Or is it strictly read-only?

**What goes in the feed**
6. **Entry content:** the full HTML body, the text body, or only a preview plus a link that opens the message in Fastmail?
7. **What counts as "new since last check":**
   - (a) any email that arrived in the folder since the last refresh, read or unread
   - (b) only new mail that is still unread at refresh time

   Should the initial import's "all unread" rule apply to refresh too?
8. **Mail moved into a selected folder later:** if an old email is moved in, is it "new"? With JMAP change tracking, it shows up as new. With a filter on received date, it doesn't.

**Prune and weeks**
9. **"Older than 1 week" is measured from which time?** The email's received time, or the time refresh added it to feed.xml?
10. **What "feed.xml always points to the current week" means:**
    - (a) feed.xml holds the current ISO week. Prune moves every item from earlier weeks out, one archive file per past week, each named for the week its items belong to. If prune hasn't run for three weeks, it writes three archives, chained in order.
    - (b) feed.xml holds a rolling 7 days. Each prune writes one archive, named for the week the prune runs. If prune runs twice in one week, it adds to the same file.

    I lean towards (a). It makes the file names match their contents, and it makes running prune again harmless.
11. **Time zone for ISO weeks:** UTC, or your local zone? If local, which zone? A week boundary at UTC midnight on Sunday falls at 01:00 Monday in Stockholm, for example.

**Recovery and naming**
12. **Run history:** by default, the guidance says the tool keeps an append-only event log, for example "folder selected", "email added to feed" and "entries archived to week W". The feed files are then rebuilt from that log, and a crashed refresh or prune can be resumed or replayed. The cheaper choice is to keep only the feed files plus a small state file. What that gives up: if a run crashes halfway, entries can be lost or duplicated. There's also no record to rebuild the feeds from after a bug. Do you want the log, or do you accept that loss? If you accept it, tell me in your own words so I can record it.
13. **Package names.** Here are my proposals; correct any you'd name differently:
    - `mailbox`: a Fastmail/JMAP client turned into our own Mailbox and Message types.
    - `feed`: Atom documents and the archive chain. The other choice is to split it into `feed` (the Atom format) and `archive` (prune and the prev-archive chain).
    - `selection`: which folders are checked and how far each has been fetched. Alternatives are `subscription` or `follow`.
    - A small coordinating package that wires these together for the web UI and the commands, maybe `sync`.
14. **Fastmail login:** is an API token in an environment variable (for example `FASTMAIL_TOKEN`) fine?

Answer whatever you like; anything you skip, I'll decide myself and say so in the doc.

## Answer 1 (owner)

t1: Yes. I want to read newsletters and similar unread mail from chosen folders in my feed reader. It's just me.
t2: (b). nginx serves the output directory. Use relative prev-archive links.
t3: (d). CLI subcommands that I schedule with cron, plus refresh and prune buttons on the web page.
t4: Stop updating the folder and leave its existing output files in place.
t5: Strictly read-only on Fastmail.
t6: Full HTML body (fall back to the text body), plus a link that opens the message in Fastmail.
t7: (b). Only new mail that is still unread at refresh time, so the "all unread" rule applies to refresh too.
t8: Yes. If an unread email is moved into a selected folder, it counts as new.
t9: The email's received time.
t10: (a), as you lean.
t11: The zone isn't decided yet. Follow your guidance's default (UTC) for now, and I'll decide later.
t12: I want the append-only event log.
t13: Fine as proposed. Split `feed` and `archive`, use `selection`, and name the coordinator `sync`.
t14: Yes, `FASTMAIL_TOKEN` in the environment is fine.

Please put the design and the stories in one markdown file.

## Turn 2 (session)

I wrote the design and five stories to `mailfeed-design.md`. Each design choice says who decided it, by strategy step or your interview answer. Some acceptance criteria are marked "pending" because they depend on four open questions.

**Open questions:**
- **Q1 – an entry that arrives after its week was archived.** Because unread mail moved into a folder counts as new (your t8), an entry can reach feed.xml after its received week already has an archive. I recommend option B: use the received week unless that week is already archived, otherwise use the week the entry was added. That keeps the chain in week order and means archives are never rewritten.
- **Q2 – one email in a batch fails validation.** Save the valid emails and report the bad one, or reject the folder's whole batch? I recommend saving the valid ones; otherwise one broken newsletter blocks its folder forever. The guidance says you have to make this call.
- **Q3 – the message URL.** Please paste the URL of any message open in Fastmail's web app. The entry link uses that pattern; until then it's a placeholder setting.
- **Q4 – two names you weren't asked about.** I named the program `mailfeed` and the event-log package `journal`. Correct them if you'd rather something else.

**Choices I made from the guidance that you may want to correct:**
- **What counts as new:** refresh compares Fastmail's unread mail with the email ids already recorded in the event log, rather than tracking Fastmail's change state. That catches mail moved in, and running refresh twice adds nothing the second time.
- **Who writes the files:** refresh and prune only add events to the log. The `archive` package is the only thing that writes `feed.xml` and the archives, and it can rebuild them from the log after a crash.
- **One run at a time:** every command and every button press locks the state directory, so a cron run and the web page can't write at once.
- **Testing time:** the prune test has to show weeks passing. It uses a test-only build with a clock the test can move forward; the program you run has no way to override the time.
- **Test naming:** your Playwright "E2E" tests are called black-box integration tests in the guidance, because Fastmail is replaced by a small fake server. The project's conventions file will record that.
- **Your name `sync`:** it clashes with Go's standard `sync` package, so any file that needs both has to rename one on import. The design notes this but keeps your name.

**Stories:**
- **Slice 0:** setup. The page shows which Fastmail account it connected to.
- **Slice 1:** choose folders, save them, and the output folders appear.
- **Slice 2:** the first save creates `initial-archive.xml` and an empty `feed.xml` that points to it.
- **Slice 3:** refresh, by button and from cron.
- **Slice 4:** prune and the archive chain, by button and from cron.

I split choosing folders from the initial feeds because together they're too large to review as one change.

## Answer 2 (owner)

Q1: Go with B: use the received week unless that week is already archived, otherwise the week the entry was added. Archives are never rewritten.

Q2: Save the valid emails and report the bad one.

Q3: Here's one: `https://app.fastmail.com/mail/Inbox/Tc1a2b3c4d5e6f7a8.M9f8e7d6c5b4a3210?u=a1b2c3d4`. Make the link pattern `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`.

Q4: `mailfeed` and `journal` are both fine.

The other choices are fine as you have them. Keep `sync`, and keep the clash note in the design.

## Turn 3 (session)

I've updated `mailfeed-design.md` with your four answers. No questions are left open, so every story can now be built without coming back to you.

- **Q1:** Late entries go by option B. The prune rule (choice 8) and the slice 4 test cases now cite your answer.
- **Q2:** If one email in a batch fails validation, the valid emails are saved and the bad one is reported by its email id. Choice 5 and the slice 2 acceptance criteria now cite your answer.
- **Q3:** Each entry links to `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<accountId>`. This pattern is now built into the code, so I removed the `--message-url` flag. Slice 2 now has a worked example of the link.
- **Q4:** `mailfeed` and `journal` are recorded as your choices. `sync` stays, with the note that it clashes with Go's standard `sync` package.

One assumption in the link: your sample URL only shows `Inbox`. I read `<mailbox>` as the folder's own name in Fastmail, URL-escaped, so a folder called `Read Later` becomes `Read%20Later`. I haven't checked what Fastmail puts there for a nested folder: it might be the full path or a folder id. Opening one nested-folder message in Fastmail would settle it. If it differs, only that link line and its example in slice 2 change.

## Answer 3 (owner)

DONE
