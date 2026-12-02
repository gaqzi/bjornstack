# Session S6: the session's turns and the owner's answers

## Turn 1 (session)

I've read the guidance that applies (packaging, shared data, UTC, the testing layers, time in tests, slicing and the replay tenet). Before I list the design choices, I need some answers from you. These are only the things your prompt leaves open:

**What it's for and who uses it**

1. **Who reads the feeds, and how do they get them?** For example, you read them in a feed reader, and the output dir is served by a static web server. This decides whether `prev-archive` and `self` links are relative (`initial-archive.xml`) or absolute (which base URL?).
2. **What goes in each Atom entry?** Pick one:
   - (a) The headers only: subject, from, date, plus a link to open it in Fastmail.
   - (b) The above plus the text preview.
   - (c) The full body, sanitised HTML or plain text.
3. **Who triggers refresh and prune?** Pick one:
   - (a) CLI subcommands, run by cron or by hand.
   - (b) Buttons in the web UI.
   - (c) A scheduler inside the long-running service.
   - (d) Some mix of these.
4. **Who can reach the web UI?** Only localhost, or is it exposed and so needs auth? Out of scope for now?
5. **Does the service ever change anything in Fastmail,** such as marking emails as read? I'm assuming it's read-only.

**What the words mean**

6. **"New since last check":** is it (a) any email that appeared in the folder, moved-in ones included, or (b) only *unread* new emails? And do emails that you have since read, or that left the folder, stay in the feed? I'm assuming they stay, because the feed is append-only.
7. **Nested folders:** does each selected mailbox get its own `feed.xml` holding only its own emails, with no roll-up of children into the parent?
8. **Prune:** "older than 1 week" and "feed.xml always points to the current week" can be read two ways. Pick one:
   - (a) **By ISO week.** feed.xml keeps only entries from the current ISO week. Prune puts each earlier week's entries into that week's `archive-YYYYwWW.xml`, so one run may create several archives, chained oldest to newest.
   - (b) **By rolling 7 days.** Entries older than 7 days go into one archive named after the week prune runs in.

   If an archive for that week already exists, for example because prune ran twice, I plan to merge into it rather than overwrite it.
9. **Which time puts an entry in a week?** Pick one:
   - (a) The email's `receivedAt`.
   - (b) When the service added it to the feed. With (a), a late refresh can add an entry that belongs to a week that's already archived.
10. **Which clock decides the ISO week?** Is it UTC, or one person's zone? If yours, which zone? (Our UTC strategy says a single reader's week can justify a named zone, but I need you to say so.)
11. **Unchecking a folder:** does it (a) stop refreshing it and keep its files, (b) delete its output dir, or is it (c) out of scope?
12. **Renamed or moved mailboxes in Fastmail:** do they move the output folder, or is that out of scope? I'd key everything by JMAP mailbox id either way.

**Design-level asks**

13. **Replay / stored events.** By default, our guidance (the *Design for Replay* tenet, which applies to small local tools too) keeps an append-only event log, e.g. a JSON Lines file. It would hold events like `mailbox selected`, `email added to feed <mailbox, email id>` and `week archived`. feed.xml, the archives and the checkbox state would be rebuilt from that log, so a crash in the middle of prune or refresh can be fixed by running it again. The alternative is to treat the XML files plus a small state file as the only record. That gives up replay, and the tenet needs you to accept that loss in your own words. Which do you want?
14. **Names.** What's the program called? For packages, I'd propose:
    - `fastmail`: a JMAP client that turns JMAP into our types.
    - `feed`: Atom documents, the archive chain and the prune split.
    - `subscription`: which mailboxes are selected and what each has seen. Alternatives: `selection` or `follow`.
    - Coordinating layer: `mirror` or `sync`, plus the web UI.

    Do these names fit how you think about it?
15. **Contract tests.** E2E never hits Fastmail. Do you also want an opt-in, manually run check that re-captures the JMAP responses from real Fastmail? It would show when the recordings drift. Or is that out of scope?

Answer as many as you like. If you say "your call" on any of them, I'll decide it, write down the reason and say it was mine.

## Answer 1 (owner)

t1: I read them in my own feed reader; the output dir is served as-is by a static web server, so use relative links (`initial-archive.xml`) for prev-archive and self.
t2: (b) Subject, from, date, a link to open it in Fastmail, plus the text preview.
t3: (d) CLI subcommands for cron, plus "Refresh" and "Prune" buttons in the web UI that call the same code.
t4: Localhost only; auth is out of scope.
t5: Read-only; it never changes anything in Fastmail.
t6: (b) Only unread emails that are new to the folder, moved-in ones included. Once added, entries stay even if read or moved out.
t7: Yes, each selected mailbox gets its own feed.xml with only its own emails, and children are not rolled up into the parent.
t8: (a) By ISO week, with one archive per earlier week, chained oldest to newest. Merging into an existing archive is right.
t9: (a) `receivedAt`. If a late entry belongs to an already archived week, merge it into that week's archive.
t10: The zone isn't decided yet; follow your UTC strategy for now, and I may decide later.
t11: (a) Stop refreshing it and keep its files.
t12: Out of scope for now. Key everything by mailbox id, as you plan.
t13: Use the append-only JSON Lines event log, and rebuild the XML and checkbox state from it.
t14: Call the program `mailfeed`. Your package names fit; use `subscription` and `sync`.
t15: Yes, add an opt-in, manually run re-capture check against real Fastmail.

Please write the design and the stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to one file: `mailfeed-design.md`.

**What's in it:**
- **Scope (P1–P10):** your answers t1–t12.
- **Design choices (D1–D19):** each says what was decided and who decided it: your answer, a guidance step (e.g. `utc-computation#convert-to-utc-on-entry`) or a standard such as RFC 5005.
- **Stories (S0–S6):**
  - S0: the program builds and serves a page; no business logic.
  - S1: see your mailboxes as a nested checklist.
  - S2: save which mailboxes you follow.
  - S3: the first save produces `initial-archive.xml` and `feed.xml`.
  - S4: refresh, from the CLI and the button.
  - S5: prune, including late entries going into archived weeks.
  - S6: the opt-in check against real Fastmail.

  Each story has a Playwright happy and unhappy path and the unit tests under it.

**Calls I made that you may want to change:**
- **Every feed file is a full rebuild from the journal.** A run that stops halfway is fixed by running it again, and running refresh or prune twice changes nothing.
- **A lock lets only one run write at a time.** A cron refresh and a button press at the same moment can't both write. The second one fails at once (409 on the page) and stores nothing.
- **"New" email is found by comparing ids.** Refresh lists the folder's unread email and keeps the ids not already in the journal. That catches moved-in email without keeping a JMAP state string. One side effect: an email that was read before you selected the folder and later marked unread again counts as new.
- **Selecting a mailbox again after unchecking it doesn't re-fetch all its unread email.** Only the first save does; the next refresh catches up.
- **Prune skips unchecked mailboxes too,** not just refresh. Their files stay exactly as they are.
- **The UI handlers live in `cmd/mailfeed`,** not in a package of their own.
- **The journal goes outside `--out`,** so the web server never serves it.
- **Committed JMAP captures must be synthetic or redacted.** Captures of your real mailbox would put your mail in the repo.

**Things to know:**
- `sync` has the same name as Go's standard library `sync` package, so any file that uses both needs an import alias. It's in D3.
- Your Playwright tests are what the guidance calls black-box integration tests, because Fastmail is stood in for. They still match what you asked for.

**Still open (Part 3). The stories use the default shown until you answer:**
- **A1:** If one email in a Fastmail response is malformed, should the whole run fail (the default, nothing stored), or should the valid entries be stored and the bad ones reported? The guidance says you have to make this choice.
- **A2:** The event-log package is called `journal`. The alternatives are `ledger` or `history`.
- **A3:** I'm not sure of the Fastmail web link format. Could you paste the URL of one email opened in Fastmail?
- **A4:** The zone for ISO weeks: UTC until you pick one (t10).

## Answer 2 (owner)

A1: Store the valid entries and report the bad ones (id and reason) in the run output and on the page; don't fail the whole run over one malformed email.
A2: `journal` is fine, keep it.
A3: Use the form `https://app.fastmail.com/mail/<mailboxId>/<emailId>`, built from the JMAP ids.
A4: The zone isn't decided yet; keep UTC per the session's rules until I pick one later.

The calls you made are all fine as written.

## Turn 3 (session)

I've updated `mailfeed-design.md` with your four answers, and no asks are open now.

- **A1 (malformed email):** a bad email is now skipped and reported instead of failing the run. The rules are in D11, with the halfway-stop note in D13 and new acceptance criteria in S3 and S4:
  - The valid emails are stored and the run succeeds.
  - Each skipped email is reported with its mailbox, id and every problem found in it.
    - **CLI:** the report goes to stderr so cron mails it, and the exit status is still 0.
    - **Page:** it shows in an alert list next to the summary, and the page still returns 200.
  - A skipped email never goes into the journal. While it stays unread in the folder, every refresh tries it again, and it's added once it's valid. If it was first skipped during a folder's first save, it ends up in `feed.xml`, not `initial-archive.xml`.
  - **One call I made inside your answer:** if Fastmail's session, mailbox list or unread-id query is itself malformed, the whole run still fails and stores nothing. Your answer was about one bad email, and those responses hold no email that could be kept.
- **A2:** the event-log package stays `journal` (D3).
- **A3:** the Fastmail link is `https://app.fastmail.com/mail/<mailboxId>/<emailId>`, built from the JMAP ids (D16).
- **A4:** ISO weeks stay in UTC (D9). If you pick a zone later, D9 must name it and the reason. Because the feeds are rebuilt from the journal, every entry will move to its new week consistently, but archive files you've already published may get new names.

Part 3 is now a table of these answers and where each one is recorded. The rest of the design and the stories are unchanged. The stories are ready to build, starting with S0.

## Answer 3 (owner)

DONE
