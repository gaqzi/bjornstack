# Session S08

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the guidance that applies here: packaging, boundary ownership, UTC, the testing layers, time in tests, failure identity, scrub-on-entry and slicing. The guidance or your prompt settles most of the design, and I'll record each of those decisions as a call in the document. These questions are the ones only you can answer:

**What it's for and who uses it**

1. **What reads the feeds, and how do they reach it?**
   - (a) A feed reader on the same machine reads the files directly.
   - (b) A web server serves the output dir at a base URL. If so, what's the URL?
   - (c) This service should serve the output dir itself.

   The answer decides whether `prev-archive` links are relative or absolute.
2. **Who uses the checkbox page?** Is it only you, on localhost or a private network, with login out of scope?
3. **How are refresh and prune started?**
   - (a) Buttons on the page
   - (b) CLI subcommands run by cron
   - (c) A timer inside the service. If so, at what intervals?

   You can pick more than one.

**Prune and dates**

4. **Prune rule.** "Older than 1 week" and "feed.xml always points to the current week" disagree. Which do you mean?
   - **A. Week buckets.** feed.xml holds only entries from the current ISO week. Prune moves each earlier week's entries into that week's `archive-YYYYwWW.xml`, and the archives chain oldest to newest. Running prune twice gives the same result.
   - **B. Rolling.** Prune moves entries older than 7 days into one archive named for the week prune runs in. Two prunes in one week would collide on the file name.

   I recommend A.
5. **Which time dates an entry for age and week?**
   - (a) When Fastmail received the email (`receivedAt`)
   - (b) When refresh added it to feed.xml

   I recommend (b) for the archive date and `receivedAt` as the entry's `published`. With (a), an email moved into a folder late would belong in an archive that's already written.
6. **Week zone.** Should weeks be cut in UTC (the guidance's default) or in your own zone? If yours, which zone? This only matters for entries near midnight between Sunday and Monday.

**Content and scope**

7. **Entry content.**
   - (a) Subject, sender, Fastmail's ~256-character preview, and a link to the message in Fastmail's web app
   - (b) The full message body
8. **Which emails does refresh add?**
   - (a) Every email newly in the folder, including read ones and ones moved in
   - (b) Only new unread ones
9. **Unchecking a folder.**
   - (a) Refresh stops for it and its files stay. Checking it again resumes from where refresh stopped, with no second backfill.
   - (b) Unchecking deletes the folder's output.

   Are folder renames and moves in Fastmail out of scope, with the directory fixed at first save?
10. **One malformed email in a JMAP response.**
    - (a) Reject that folder's whole refresh. Nothing is saved and the error is shown, so the feed stays stuck until the email is fixed or moved.
    - (b) Save the valid emails and report the rejected ones by email ID. The bad one is then skipped for good.

**Names**

11. **Names.**
    - **The package that wraps Fastmail:**
      - `fastmail` (honest that there is one provider)
      - `jmap` (claims any JMAP server works)
      - `mailstore` (hides the protocol)
    - **A mailbox you've ticked:**
      - `subscription` (with `subscription.Store`)
      - `follow`
      - `selection`
    - **Binary and module name:**
      - `mailfeed`
      - `inboxfeed`
      - something else

Once you've answered, I'll write the design and the stories to one markdown file.

## Turn 1 (owner)

1: (c) The service serves the output dir itself; keep `prev-archive` links relative so the files also work if I later put them behind another server.
2: Only me, on localhost or my private network; login is out of scope.
3: (a) and (b): buttons on the page, plus `refresh` and `prune` CLI subcommands that I'll run from cron. No internal timer.
4: A, week buckets.
5: Agreed. Use the time refresh added the entry for the archive week, and `receivedAt` as `published`.
6: My zone isn't decided yet. Use the guidance's UTC default for now; I may change it later.
7: (a) Subject, sender, preview, and a link to the message in Fastmail's web app.
8: (b) Only new unread ones.
9: (a) Refresh stops, the files stay, and there is no second backfill when I check it again. Yes, renames and moves are out of scope, and the directory is fixed at first save.
10: (b) Save the valid emails and report the rejected ones by email ID.
11: Package `fastmail`, ticked mailbox `subscription` with `subscription.Store`, and binary and module `mailfeed`.

Please put the design and stories in one markdown file.

## Turn 2 (session)

The design and the stories are in `mailfeed-design.md`, in one file. It records 16 design choices (D1–D16), and each one says what was decided and who decided it: one of your answers, the strategy step it cites, or the spec (JMAP, Atom, RFC 5005).

**The stories, all vertical except Story 0:**
- **Story 0 (setup):** the binary builds and serves a page, Playwright drives it, and CI runs the tests in two time zones (Auckland and Los Angeles). It does no mail work. It's needed because mailfeed is a new project.
- **Story 1:** see your Fastmail mailboxes as a nested tree with checkboxes.
- **Story 2:** tick mailboxes, save, and the choice persists.
- **Story 3:** the first save fetches all unread mail and creates the folder, `initial-archive.xml` and `feed.xml`.
- **Story 4:** refresh, as a button and a CLI subcommand.
- **Story 5:** prune into weekly archives, as a button and a CLI subcommand.

**Decisions you didn't make directly that are worth a look:**
- **Two runs at once (D4):** because the page and cron can both write `feed.xml` from different processes, every save, refresh and prune takes a lock file in the state dir.
- **Runs that stop halfway (D8, D10, D12):** files are written to a temp file and renamed into place, in an order that makes a repeat run safe. Duplicate entries are dropped by ID. Prune skips an archive file that already exists with identical content, and stops if one exists with different content.
- **New mail (D10):** refresh asks Fastmail for emails created since its last check. Unread mail moved into a folder counts as an update, not a creation, so it isn't added. That's how I read your "only new unread ones."
- **Tests (D15):** the prune browser test builds its old entries (dated 2001) as files before the service starts. That avoids putting a test clock in the shipped program. The test fixtures are made up, never captured from your account.

**Still open:**
- **Message link default:** I don't know the format of a Fastmail web-app message link, so the link is built from a template flag (`-message-url`) with no default yet. Send me the URL of an open message in app.fastmail.com and I'll fill it in.
- **Ticking a mailbox again (D9):** this restarts refresh from that moment, so unread mail that arrived while it was unticked isn't added. That's my reading of "no second backfill."
- **Archive file names (D12):** week numbers are zero-padded (`archive-2026w05.xml`) so the files sort by name.

## Turn 2 (owner)

Use `https://app.fastmail.com/mail/{mailboxName}/{emailId}` as the `-message-url` default. Your readings are right: re-ticking restarts from that moment with no second backfill, and zero-padded week numbers are good. DONE

## Turn 3 (session)

I've updated `mailfeed-design.md` with your answers:

- **Message link (D11):** the `-message-url` default is now `https://app.fastmail.com/mail/{mailboxName}/{emailId}`, and `{mailboxName}` is a new placeholder. It's the ticked mailbox's own name, not its full path. I made one call here: the name is escaped in the link, so `Sent Items` becomes `Sent%20Items`, because names can contain spaces. Story 3 now checks the link's exact form in its Playwright test and tests a name with a space in its unit tests.
- **Re-ticking (D9) and zero-padded week numbers (D12):** both are now recorded as your decisions instead of my readings.
- **Open items:** only the week time zone is left. Weeks stay in UTC until you pick a zone. Changing it later only touches `feed.WeekOf`, and the design doc should then record which zone and why.

The design and Stories 0–5 are ready to build.

## Turn 3 (owner)

DONE

