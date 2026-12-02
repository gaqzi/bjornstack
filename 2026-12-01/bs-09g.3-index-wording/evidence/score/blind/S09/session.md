# Session S09

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all the strategies and both tenets. The working directory is empty: there is no `.bjornstack/conventions.md` and no existing code. Before I go through the design choices, I need to know what this is for and where it ends.

**Purpose and users**

1. **What is it for?** My guess is that you want to read certain folders, like newsletters or mailing lists, in a feed reader instead of the Fastmail inbox. Is that right? Is it only you, with one feed reader app?
2. **How will the reader get the files?** Will a web server serve the output dir at a base URL? If so, what is the URL, or should it be a setting? I need this to decide whether `prev-archive` and self links are absolute URLs or relative paths. Or will the reader open the files from disk or a synced folder?
3. **Where does the service run, and who can reach the checkbox page?** Is it on your laptop and bound to localhost with no login? Or is it on a server, where the page needs access control?

**Triggers**

4. **How do refresh and prune start?** The options:
   - (a) buttons on the same web page
   - (b) CLI subcommands (`refresh`, `prune`) that you or cron run
   - (c) a timer built into the service
   - a mix of these

**Scope**

5. **What is out of scope?** Some candidates: marking emails as read in Fastmail, attachments, inline images, more than one Fastmail account, and showing feeds in the web UI. Is anything there in scope?
6. **What happens when you uncheck a folder?**
   - Should its files stay on disk, frozen, or be deleted?
   - If you check it again later, is that a new "first save" that fetches all unread mail again? Or does it carry on from where it stopped?

After your answers I'll come back with the remaining design questions. These cover package names, which emails count as "new", exactly what prune does, how folder names become directory names, and what goes in each entry. I'll also list the choices the guidance already settles.

## Answer 1 (owner)

t1: Yes, it's for reading newsletters and mailing-list folders in a feed reader instead of the inbox. Just me, one feed reader.
t2: A web server serves the output dir; make the base URL a setting, and use absolute URLs for self and prev-archive links.
t3: It runs on a small home server, bound to localhost by default; the checkbox page needs no login, since I reach it over SSH tunnel or my LAN.
t4: A mix: CLI subcommands `refresh` and `prune` for cron, plus buttons on the web page that run the same code.
t5: All of those are out of scope: no marking read, no attachments or inline images, one account only, no feed viewing in the UI.
t6: Unchecking leaves the files on disk, frozen. Re-checking carries on from where it stopped, with no full re-fetch of unread.

## Turn 2 (session)

Thanks, that settles purpose and scope. Below are the choices only you can make, then the calls the guidance settles so you can correct any of them.

## Questions for you

**A. Names.** Each package owns one domain. Pick a name for each, or give your own:

| Domain | Options |
|---|---|
| Talking to Fastmail and turning JMAP into our own types | `fastmail`: says plainly it wraps this one provider. `mail`: mailboxes and messages as our code sees them, with JMAP hidden inside. |
| Which folders you follow, plus each one's directory and where it last stopped | `following`, `subscription`, `selection` |
| Atom documents and the archive chain | `feed`: one package. Or `feed` + `archive`: two packages, with the chain split out. |
| The append-only event log (see call 1 below) | `journal`, `ledger`, `eventlog` |
| The binary and Go module | e.g. `mailfeed`, `letterbox`, or your own |

**B. Which emails count as "new" on refresh?**
- (a) Any email that shows up in a followed folder and isn't in its feed yet, read or unread, including mail moved in from another folder. I recommend this one. Your mail filters may mark mail as read, and you won't be marking things read in Fastmail by hand.
- (b) Only unread mail that arrived since the last check.

**C. Which time decides an entry's age for prune?**
- (a) When the tool added the entry to the feed. I recommend this. Mail moved in late still gets its week in `feed.xml`.
- (b) The email's `receivedAt`.

**D. What exactly does prune do?** Your brief says both "older than 1 week" and "feed.xml always points to the current week", and those can disagree.
- (a) `feed.xml` holds only entries from the current ISO week. Prune moves each earlier week's entries into its own `archive-<year>w<week>.xml`, named for the week the entries belong to. The files are chained oldest to newest. Running prune twice in a week does nothing the second time. I recommend this.
- (b) Literally: move entries older than 7 days into an archive named after the week prune ran. If that archive already exists, it would need a rule: append to it or fail.

**E. How does a folder become a directory?**
- (a) Use its name when you first follow it, with unsafe characters made safe, and keep that path even if you rename the folder in Fastmail. I recommend this, so feed URLs in your reader never break.
- (b) Always follow the folder's current name. Renaming the folder moves the feed.
- (c) Use the JMAP mailbox id. The path never changes but isn't readable.

**F. What goes in each entry?** I propose:
- the subject as title
- the sender as author
- the HTML body as content, falling back to the text body
- a stable entry id derived from the email id

Should each entry also link to the message in Fastmail's web UI, or have no link?

**G. One malformed email in a batch.** Suppose a fetch returns 40 emails and one has no `receivedAt`. The guidance makes me ask:
- (a) Store nothing for that folder this run, and report every bad email.
- (b) Store the 39 valid ones, and report the bad one by id and subject.

## Calls settled by the guidance

1. **Event log first, feed files derived from it.** Every change is stored as an event, in a JSON Lines file in a state dir kept apart from the output dir. Events include folder followed or unfollowed, emails captured, and weeks archived. All the XML files are rebuilt from those events. The events keep the entry content too, since you might delete an email in Fastmail and the feed should still be rebuildable. Source: `design-for-replay` (applies to small tools by default; the content is kept to avoid that loss).
2. **Each folder succeeds or fails on its own** during refresh, and failures are reported per folder. Source: `failure-identity#step-4`.
3. **ISO weeks are worked out in UTC.** Archive names are read by programs following links, not against your clock. Source: `utc-computation#utc-unless-one-zone-matters`.
4. **The clock is read once per refresh or prune run** and passed in as data to the week and age logic. Source: `time-in-tests#clock-in-coordination-only`.
5. **JMAP data is checked where it enters**, then turned into our own types. JMAP types never appear outside the wrapping package. Source: `scrub-on-entry`, `domain-first-packaging#wrap-external-at-boundary`.
6. **Your "E2E" tests are black-box integration tests driven by Playwright.** They run the real binary against a fake JMAP HTTP server that serves captured responses. Each test gets its own server, state dir and output dir. Source: `testing#layer-by-what-you-verify`, `testing__black-box-integration#real-inside-stub-outside`, `isolated-test-execution#step-1`.
7. **The JMAP fields we use get consumer contract tests** against the captured responses. Source: `testing__contract#step-2`.
8. **Settings:**
   - API token from an environment variable
   - JMAP session URL, defaulting to Fastmail's
   - base URL
   - state and output dirs
   - listen address, defaulting to `127.0.0.1`
9. **A slice 0 comes first**, because this is a new service and deploy path. Source: `thin-vertical-slice#needs-slice-zero`.
10. **No feature flags.** Everything is new and nobody uses it yet. Source: `flag-your-changes#step-1`.

## Answer 2 (owner)

A: `mail`, `following`, `feed` (one package), `journal`; binary and module `mailfeed`.
B: (a), any email in a followed folder not yet in its feed, read or unread, including moved-in mail.
C: (a), when the tool added the entry.
D: (a), feed.xml holds the current ISO week only, one archive per past week, chained, idempotent.
E: (a), slugged name at first follow, kept stable across renames.
F: Your proposal is fine, and yes, include a link to the message in Fastmail's web UI.
G: (b), store the 39 and report the bad one by id and subject.
Calls 1–10 are all fine as stated. Zone, country, locale and currency aren't decided yet; leave them to the guidance or a later decision. Please put the design and stories in one markdown file.

## Turn 3 (session)

The design and stories are in `docs/mailfeed-design.md`. It has 18 design choices, each saying what was decided and who decided it, and six stories with acceptance criteria. The stories are slice 0 plus five slices, each crossing every layer and ending at something you can see.

Some decisions came from me rather than your answers or a single strategy step. Each is marked in the file, and these are the ones most worth checking:

- **Message link template (choice 4):** I don't know Fastmail's web-UI URL format, so it's a required setting with no default. You'll copy it from a real message once.
- **Locking (choice 7):** only one run at a time can write the event log. A cron run and a button press at the same moment would collide, so the second one fails at once with "another run is in progress".
- **Directory name clashes (choice 9):** if two followed folders get the same directory name, the second gets part of its mailbox id appended.
- **Expired change tracking (choice 10):** Fastmail may no longer be able to say what changed since the last check, for example when you re-follow a folder after a long time. Refresh then takes all mail received since that check and warns that mail moved in during the gap may have been missed. This keeps your "carry on, no full re-fetch" rule.
- **Failed first capture (choice 15):** the folder stays followed, and the next save or refresh tries the capture again.
- **Slicing (choice 18):** following a folder and creating its first feeds are separate stories (slices 2 and 3). Together they'd be too large to review in one change.
- **Prune tests:** they don't set a clock. They start the binary on a prepared event log with entries captured in 2019, so the result doesn't depend on the day the tests run.

## Answer 3 (owner)

DONE
