# Session S01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all the strategies and both tenet files. Some choices are already settled by the guidance or your prompt, and I'll record those as calls in the design. These calls shape everything else, so I'm listing them now in case you want to correct any:

- **Event log as the record.** Choices like "mailbox selected", "entries added" and "week archived" are stored as events in an append-only log. Every XML file is a projection rebuilt from that log. If a run stops halfway, the projector redoes the files on the next start. (design-for-replay; its rationale says this applies to small local tools by default.)
- **Playwright tests count as black-box integration tests, not E2E.** In this guidance, E2E means nothing is stubbed. Your Playwright suite stubs Fastmail, so it's a black-box integration test (testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside). The stub approach is left to the agent, as you asked.
- **One feed per selected mailbox.** Each selected mailbox gets its own directory with its own `initial-archive.xml` and `feed.xml`. Archive links are relative paths, because the files sit next to each other.
- **No feature flags.** This is a new service with no existing consumers (flag-your-changes#step-1). It does need a slice 0, because it's a new deploy path (thin-vertical-slice#needs-slice-zero).

Your prompt leaves these questions open:

**1. Who reads the feeds, and how do they reach them?**
- (a) The Go service also serves the output directory over HTTP.
- (b) Another web server or static host serves the directory.
- (c) A feed reader on the same machine reads the files directly.

Also: is the checkbox page only for you on localhost with no login, or can other people reach it?

**2. How are refresh and prune started?**
- (a) Buttons on the page
- (b) CLI subcommands, e.g. run from cron
- (c) A scheduler inside the service, with set intervals

Combinations are fine. Tell me which.

**3. What counts as "new" on refresh?**
- (a) Every email that arrived in the folder since the last check, read or unread.
- (b) Only unread emails, matching the first fetch.

Also: does an older email that gets moved into a selected folder count as new?

**4. What goes in each Atom entry?**
- (a) Subject, sender, date and a link that opens the email in Fastmail
- (b) The same as (a), plus Fastmail's text preview
- (c) The full HTML body

I'm treating attachments as out of scope unless you say otherwise.

**5. Where is the prune boundary?** "Older than 1 week" and "feed.xml always points to the current week" pull in different directions:
- (a) **Calendar weeks:** prune moves everything from before Monday 00:00 of the current ISO week out of `feed.xml`, with one archive file per past ISO week.
- (b) **Rolling 7 days:** prune moves everything older than 7 days into one archive, named for the week the prune runs.

Also, which date decides an entry's age? I recommend the email's received date over the date it joined the feed. With the received date, tests can use fixture emails dated years back and don't need a controlled clock. Week boundaries will use UTC (utc-computation#utc-unless-one-zone-matters) unless you want them on your own local clock.

**6. Unchecking, re-checking and renames:**
- Unchecking a folder:
  - (a) Stops refreshing it and leaves its files.
  - (b) Also deletes its directory.
- Re-checking a folder that was selected before:
  - (a) Resumes from its last check.
  - (b) Starts over with a new initial archive.
- Renaming a mailbox in Fastmail:
  - (a) Moves the directory to the new name.
  - (b) Keeps the old path.

**7. Out of scope unless you correct me:** the service never writes to Fastmail (no marking emails as read). It works with one Fastmail account, authenticates with an API token from an environment variable, and doesn't run multiple users.

**8. Test fixtures:**
- (a) The project includes a command you run by hand to record real Fastmail responses as fixtures.
- (b) Hand-built fixtures in JMAP's format are enough.

**9. Names.** My recommendation is listed first in each:
- **Service and module:**
  - `mailfeed`
  - `jmapfeed`
  - your own name
- **Mail side:**
  - `mailbox`: the domain of mailboxes and their emails, with JMAP/Fastmail hidden inside.
  - `fastmail`: named for the provider, so a second provider would be a sibling package.
- **Feed side:**
  - `feed`: Atom documents and the archive chain together, since prune changes both at once.
  - `feed` + `archive` as two separate packages.
- **The "this folder is followed" concept:**
  - `subscription`: a followed mailbox plus how far it has been read.
  - `selection`: just which boxes are ticked.
- **The event log:**
  - `journal`
  - `ledger`

Once you answer, I'll write the design and the stories to one markdown file in the working directory.

## Turn 1 (owner)

Your listed calls (event log, black-box integration naming, one feed per mailbox, no flags, slice 0) all look right. Keep them.

t1: (a) The Go service also serves the output directory over HTTP. The checkbox page is only for me on localhost, with no login.

t2: (a) and (b). Buttons on the page, plus `refresh` and `prune` CLI subcommands that I'll run from cron. No scheduler inside the service.

t3: (b) Only unread emails, matching the first fetch. An older unread email moved into a selected folder does count as new.

t4: (b) Subject, sender, date, a Fastmail link and the text preview. Attachments are out of scope.

t5: (a) Calendar weeks, with one archive file per past ISO week. Age comes from the email's received date. The time zone isn't decided yet, so follow your utc-computation rule for now.

t6: When I uncheck a folder, stop refreshing it and keep its files. When I re-check it, resume from its last check. When a mailbox is renamed, move the directory to the new name.

t7: Agreed. The service is read-only, uses one account and reads the API token from an env var.

t8: (a) Include a command I run by hand to record real Fastmail responses as fixtures. Scrub personal data before the fixtures are committed.

t9: `mailfeed`, `mailbox`, `feed` (one package), `subscription`, `journal`.

Please put the design and stories in one markdown file.

## Turn 2 (session)

Your answers raise a few questions that only you can settle. I'll write the file as soon as these are answered.

**A1. Late entries.** Some unread emails will join a feed after their received week has already been archived. This happens with an old email moved into a folder, with mail that arrived while a folder was unchecked, and when cron's `prune` runs before a `refresh` that would have caught the mail.
- **(a)** Put the entry into its received week's archive, creating or rewriting that file. RFC 5005 expects an archive to stay fixed once published, so a feed reader that already fetched that archive will never see the entry.
- **(b)** Keep the entry in `feed.xml` until a later prune. Pruning would go by the later of the received date and the date the entry joined the feed. The entry's `updated` would still show the received date.
- **I recommend (b),** because readers see every entry. The cost is in testing: the Playwright prune test would start the service on a journal file that the test writes, with events dated years back. That is allowed by time-in-tests#how-tests-get-times 1.2.

**A2. Renames break subscriptions.** Moving the directory changes the URL of `feed.xml`, so a reader subscribed to the old URL gets a 404.
- **(a)** Accept that.
- **(b)** Have the service answer the old path with a permanent redirect to the new one.
- **I recommend (b).**

**A3. Invalid records from Fastmail.** For example, an email with no received date. scrub-on-entry#step-4 says I have to ask this one.
- **(a)** Reject the whole input and save nothing.
- **(b)** Save the valid records and report the invalid ones.

Please answer once for the mailbox list and once for a folder's emails. **I recommend:**
- **Mailbox list: (a),** because the page can't build the nesting from a partial tree.
- **Emails: (b),** because otherwise one malformed email would stop that folder from ever updating.

**A4. A missing fact.** Please paste the URL your browser shows when you open an email in Fastmail's web app. Blank out the IDs if you like; I only need the shape of the link.

**A5. One more name.** The code that ties `subscription`, `mailbox`, `feed` and `journal` together has to live somewhere, because sibling domain packages can't import each other (domain-first-packaging#no-sibling-domain-imports). The same goes for the HTML page.
- **(a)** Put the coordinators and the HTTP handlers in the root package `mailfeed`, so you'd have `mailfeed.Refresh` and `mailfeed.Prune`. `cmd/mailfeed` would only parse arguments.
- **(b)** Put the coordinators in `mailfeed` and the page in a separate `settings` package.
- **I recommend (a).**

## Turn 2 (owner)

A1: (b), keep late entries in feed.xml until a later prune, pruning by the later of received date and join date.
A2: (b), answer the old path with a permanent redirect to the new one.
A3: Mailbox list (a), reject the whole input. Emails (b), save the valid ones and report the invalid ones.
A4: `https://app.fastmail.com/mail/Inbox/T<threadId>.M<emailId>?u=<accountNumber>`. The `Inbox` segment is the mailbox name or ID the email is viewed from.
A5: (a), coordinators and HTTP handlers go in the root package `mailfeed`; `cmd/mailfeed` only parses arguments.

## Turn 3 (session)

I've written the design and stories to `mailfeed-design.md`. It has 20 design choices (D1–D20), each saying what was decided and who decided it: one of your answers (t1–t9, A1–A5) or a guidance step. After those come the slice plan and 11 stories (S0–S10), each with acceptance criteria and its tests.

These are calls I made that you may want to correct:

- **New mail on refresh (D11):** I didn't use Fastmail's change tracking. Each check takes the folder's unread mail and drops whatever is already in its feed. One rule then covers the first fetch, refresh, resuming an unchecked folder and moved-in email. It needs no clock and no stored Fastmail state.
- **Fastmail link (D13):** two details are my guess from the URL you gave, and the capture command (S2) prints one link for you to open and confirm:
  - the account number is the JMAP account id without its leading `u`;
  - the `T`/`M` letter isn't added again if the id already starts with it.

  The link uses the mailbox id rather than its name, so it still works after a rename.
- **Prune safety (D14):** if a prune would create an archive file that already exists, that folder's prune fails and says which week. Under your A1 rule this can only happen if the clock went backwards. Archive files are never rewritten, because feed readers don't fetch them again.
- **Cron and the running service (D7):** they share the journal through a file lock. The CLI waits up to 60 seconds for it, then gives up.
- **Deleted mailboxes (D15, S10):** a followed mailbox that's gone from Fastmail shows under "No longer in Fastmail" so you can uncheck it. Its files stay.
- **Smaller calls:**
  - archive weeks are two digits, as in `archive-2026w05.xml`;
  - Atom ids are `urn:uuid:` values, so the feeds don't need a domain or email address of yours;
  - the fixture recorder is a separate `cmd/capturefixtures` binary;
  - the test data builders live in `internal/build`.

Week boundaries use UTC until you choose a time zone (t5).

## Turn 3 (owner)

DONE

