# Session S2: the session's turns and the owner's answers

## Turn 1 (session)

Before I write anything down, I need answers to some questions. Your prompt covers what the service does, but these points decide how it gets built. Where I have a preferred option, I've marked it so you can reply "ok" or correct it.

**What it's for and how it runs**

1. **Who reads the feeds, and how do they get them?** My guess is that you are the only user and you read the feeds in a feed reader. The reader could get the files in three ways:
   - (a) this service serves the output dir over HTTP
   - (b) another web server serves the output dir
   - (c) the files sync to a local reader

   If it's (a) or (b), what's the base URL? The answer decides whether the `prev-archive` and `self` links are absolute URLs or relative ones. Also, does the checkbox page run only on localhost, or does it need a login?
2. **How are refresh and prune started?**
   - (a) CLI subcommands that you run from cron
   - (b) buttons on the checkbox page
   - (c) a schedule built into the service
   - (d) both (a) and (b)

   This also decides whether two runs can overlap on the same `feed.xml`.

**What goes in the feed**

3. **What does each entry contain?**
   - (a) Subject, sender, received time, the ~256-character JMAP preview, and a link that opens the email in Fastmail
   - (b) The same plus the full HTML/text body

   (b) makes the initial archive much larger and means the service stores email bodies.
4. **What counts as "new emails since last check" for refresh?**
   - (a) Any email that arrived in the folder since the last refresh, read or unread
   - (b) Only emails that are still unread when refresh runs

   Also: an old email that gets moved into a selected folder later. Is that "new"?
5. **How does prune measure age and name archives?** Three points are open:
   - Is "older than 1 week" measured from the email's received time or from when the entry was added to `feed.xml`?
   - Is an archive named for the week its entries fall in, which can mean one archive per week if prune hasn't run for a while? Or is it named for the week prune runs in?
   - What happens if prune runs twice in one week and `archive-2026w49.xml` already exists?
     - (i) Add the entries to that file
     - (ii) Make a second file with a suffix

   My preference for the first two is "received time" and "the entries' own week", which is what I take "feed.xml always points to the current week" to mean.
6. **What does unchecking a folder do?** For example: stop refreshing it and leave its files alone. And if you check it again later:
   - (a) Pick up from where it left off
   - (b) Start over with a new initial archive
7. **Nesting and renames.** Does checking a parent include its children? I'd say no: each checkbox controls one folder. If a folder is renamed in Fastmail, can the output directory keep its old name for now, so renames are out of scope?

**Recording history (design for replay)**

8. By default, the project's guidance for small tools is to keep an append-only event log in a JSON Lines file. It would hold entries like "mailbox selected", "email added to feed" (with the fields an entry needs) and "entries archived to week W". The XML files would be generated from that log, so a buggy prune could be fixed and the files rebuilt. The alternative is to keep only the XML files plus a small state file. That's simpler, but a bad prune or refresh can't be undone or traced. The guidance says I can only drop the log if you tell me, in your own words, that you accept losing that. Do you?

**Names.** A package's name says which area of the system it owns, so I'd like you to pick these:

9. **The selected-folder concept** (the checkbox state plus "last checked" for each folder):
   - `subscription`: you subscribe to folders
   - `selection`: closer to the UI wording
   - `watch`: you watch a folder
10. **The Atom documents and the archive chain:**
    - `feed`: covers `feed.xml` and the archives together
    - `archive`: names it after the chain, with feed.xml as its newest page
11. **The package that wraps Fastmail and turns JMAP types into our own types:**
    - `fastmail`: named for the provider
    - `jmap`: named for the protocol, which suits other JMAP hosts

**Testing**

12. Playwright will drive the real Go binary against a stub JMAP server that serves hand-written responses shaped like Fastmail's. I won't record them from your account, so your mail stays out of the repo. Should the project also have contract tests: consumer-side tests that write down which JMAP calls and fields we rely on and check our assumptions against that stub? Or are unit tests of the adapter against that stub enough?

## Answer 1 (owner)

1: Just me, in a feed reader. (a) This service serves the output dir over HTTP; use relative links so the base URL doesn't matter. The checkbox page is localhost-only, with no login.
2: (d) CLI subcommands for cron plus buttons on the page. Use a lock so runs never overlap on the same feed.xml.
3: (a) Subject, sender, received time, preview and a Fastmail link. No bodies.
4: (a) Anything that arrived since the last refresh, read or unread. An old email moved into a selected folder counts as new if it wasn't in the feed before.
5: Ok on received time and the entries' own week. (i) Add to the existing archive file.
6: Stop refreshing and leave the files alone. If I check it again: (a) pick up where it left off.
7: Ok, each checkbox controls one folder. Renames are out of scope.
8: Keep the event log. I want to be able to rebuild and trace.
9: `subscription`
10: `feed`
11: `jmap`
12: Yes, add contract tests against the stub.

Please write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. The design has 16 design choices (D1–D16), and each says what was decided and either the strategy step or your interview answer (Q1–Q12) behind it. The work is cut into slice 0 (project setup and test harness) and seven vertical slices:

1. See the folder tree.
2. Save the checkboxes.
3. First save creates `initial-archive.xml` and `feed.xml`.
4. CLI `refresh`.
5. CLI `prune`.
6. Refresh and Prune buttons on the page.
7. `rebuild`, which regenerates every feed file from the event log.

**Choices I made without asking.** Correct any of these and I'll update the file:
- **Names:**
  - The module and binary are called `mailfeed`.
  - A `mailbox` package holds the mailbox and message types. They can't live in `jmap`, because then the other packages would depend on the Fastmail adapter.
  - `eventlog` is the JSON Lines store and its lock.
- **Refresh uses JMAP's change tracking, not received time.** Received time can't see an old message moved into a folder, which you said counts as new. If Fastmail says the saved position is too old, it falls back to "received since last check", and that fallback misses old messages moved in.
- **Bad responses:** if any record in a response from Fastmail is invalid, the whole response is rejected. That's the guidance's default; you can choose to keep the valid records instead.
- **Week numbers are UTC and zero-padded** (`archive-2026w05.xml`), so the files sort in order.

**Please check the Fastmail link.** The default link template, `https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`, is a guess. Copy the URL of an email open in Fastmail and tell me if it differs. It's a single flag (`-fastmail-link`), so fixing it is one line.

**Side effects of your Q4/Q5 answers** (listed in D12, not changed):
- An old message moved into a folder goes into `feed.xml`, but the next prune moves it straight to an archive. If prune runs before your reader checks, you'll only find it in the archive.
- Adding entries to an archive that already exists changes a file that feed readers treat as final. A reader that already downloaded that archive won't see the new entries.
- An old message moved in can create or add to an old week's archive. That puts the archive chain out of date order, which the feed-archiving standard (RFC 5005) still allows.

**One naming point:** what you call "E2E" tests are called black-box integration tests in the guidance, because Fastmail is stubbed. The design notes this so the two terms don't get mixed up.

## Answer 2 (owner)

DONE. The names, change tracking, rejecting a whole bad response, and zero-padded week numbers are all fine as written. Keep the Fastmail link template behind the flag; I'll correct it later if it differs. The time zone isn't decided yet, so UTC can stand per your rules for now.

## Turn 3 (session)

I've added your review answers to `mailfeed-design.md`:

- **Accepted calls:** the names, refresh by change tracking, rejecting a whole bad response, and zero-padded week numbers are now marked as accepted by you on review. There's a note near the top and in the choices they belong to.
- **Fastmail link (D9):** the template stays behind `-fastmail-link` with the current default, which hasn't been checked against a real Fastmail URL. The design notes that you'll correct it if it's wrong.
- **Time zone (D8):** UTC stands for now because no zone of your own has been chosen. If you pick one later, it changes only the week names and the one-week cut-off. The design already keeps all week logic in a single function, and that function has tests for times just east and west of UTC.

Every design choice is now decided, so the stories can be built in order starting with slice 0.

## Answer 3 (owner)

DONE
