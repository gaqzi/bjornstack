I've made a call on 14 of the 15 architecture choices. The one question for you is the last block (choice 13): what refresh should do when it hits an email it can't read.

The design comes down to five points:

- **The log is the source of truth.** The service keeps its own append-only log of what happened. Every `feed.xml`, archive file and folder is rebuilt from that log. Your requirement that running something again changes nothing settles this.
- **Fastmail isn't relied on to keep anything.** Read mail stops matching "unread", and moved or deleted mail disappears from its mailbox. So the log keeps what each feed entry needs, and an archive can be rebuilt later without asking Fastmail again.
- **Each mail is checked against the log.** "New since last check" means unread mail in the mailbox that the log hasn't recorded yet. That's why a second save or a repeated refresh adds nothing.
- **The week rule follows your answer.** A mail leaves `feed.xml` a week after it was added. It is filed into the archive for the week it was received in.
- **Late mail goes into an existing archive.** If a mail received weeks ago turns up late, it's added to that week's archive, even an older one. Your reasoning was that the week in `feed.xml` is what gives readers the chance to pick it up, so the archive only needs to be complete.

```
CHOICE 1: Source of truth for all state
VERDICT: CALL
DECISION: An append-only JSON Lines event log in a state directory is the only source of truth. Each line holds every event stored in one write, is synced to disk before anything acts on it, and a cut-off last line is ignored. Events are named for facts: MailboxSelected, MailboxDeselected, EmailsCaptured, EntriesArchived, and a Tombstone for removals. The current state (selections, which entries are in which file) is built from the log by a projector. Every feed.xml, archive and folder is rewritten from that state after its events are stored, so running it again gives the same files.
CITES: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event
WHY: The owner said running things again safely is a key feature. The tenet's default for a small tool is exactly this: an event log, with the files derived from it and rebuildable.

CHOICE 2: What the log keeps from Fastmail
VERDICT: CALL
DECISION: EmailsCaptured keeps, for each mail, everything an entry needs: JMAP email id, thread id, mailbox id, subject, sender, receivedAt (UTC), the HTML body or else the text body, the Fastmail link, and addedAt (UTC, when it went into feed.xml). Attachments and other JMAP fields are not stored.
CITES: design-for-replay#events-unedited-tombstone-removal
WHY: Fastmail changes mail in place: it gets read, moved or deleted, so it can't be relied on to hand the same input back by id. The log must hold what the archives need for them to be rebuilt.

CHOICE 3: How refresh finds "new since last check"
VERDICT: CALL
DECISION: For each selected mailbox: Email/query with inMailbox=<id> and notKeyword=$seen, then Email/get. Keep only (mailbox id, email id) pairs the log has never recorded. A mail in two selected mailboxes gets one entry in each feed. The first save is the same step for a mailbox with no captures yet. A second save, or a refresh with nothing new, stores no events and leaves every file as it was. The JMAP Email/changes state token is not used as a cursor.
CITES: design-for-replay#outside-effect-once-per-event
WHY: Checking against the log is what makes a repeat run a no-op, which the owner requires. A server-side cursor would be a second record that could drift from the log.

CHOICE 4: Packages and their names
VERDICT: CALL
DECISION: Domain packages: `selection` (which mailboxes are chosen, and their output paths), `feed` (building Atom documents, the archive chain, the prune rules), `journal` (the event log and the projector, the single owner of all state), and `fastmail` (the JMAP client; it turns JMAP replies into domain types). The coordinators (`save`, `refresh`, `prune`) live in one package that imports the domains. The domains never import each other. `cmd/` holds the CLI subcommands and the HTTP server, and both call the same coordinators.
CITES: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced
WHY: Each package is named for what it owns. The buttons and cron share one path, so each behaviour lives in one place.

CHOICE 5: Where logic and the clock live
VERDICT: CALL
DECISION: Pure functions decide everything: which events a save, refresh or prune produces given the current state, the inputs and `now`; how an event changes state; and the Atom XML for a file. Coordinators only read the clock (once per run, converted to UTC), call Fastmail, store events and write files.
CITES: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only
WHY: The prune rules and the archive chain get many unit tests with fixed times and no fakes. The wiring gets a few tests with fakes.

CHOICE 6: Time zone for ISO weeks and the one-week cutoff
VERDICT: CALL
DECISION: Every time is converted to UTC where it enters (JMAP receivedAt, the clock). Each entry keeps both receivedAt and addedAt. Prune moves an entry out when now − addedAt ≥ 7 days. The archive's ISO year and week come from receivedAt in UTC. The week function converts to UTC itself.
CITES: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#convert-to-utc-on-entry
WHY: The weekly files are for feed readers to follow, not read against one person's clock, so UTC is the default. Which of the two times each rule uses is the owner's answer 3.

CHOICE 7: Archive chain when a mail's received week already has a file, or is older than the newest archive
VERDICT: CALL
DECISION: The archive is picked by receivedAt. If archive-<YYYY>w<WW>.xml exists, the entry is added to it and the file is rewritten in place. If not, a new archive is made at the head of the chain: its prev-archive is feed.xml's current one, and feed.xml then points to it. The chain stays in creation order, as the spec says. Archive files get the RFC 5005 archive marker and rel="current" pointing to feed.xml. Weeks with no entries get no file.
CITES: design-for-replay#outside-effect-once-per-event
WHY: The owner files by received time and relies on the week in feed.xml for readers to pick mail up. So a late mail added to an old archive is never lost; it sits in feed.xml for a week and is then kept for good.

CHOICE 8: Output folder names
VERDICT: CALL
DECISION: The folder path is built from the mailbox's name path, with characters that aren't safe in file names replaced. It is recorded in MailboxSelected on the first save and stays fixed after that. Renaming the mailbox in Fastmail doesn't move the folder. Two mailboxes that would get the same path get their JMAP id as a suffix.
CITES: domain-first-packaging#type-where-invariants-enforced
WHY: The spec asks for folders that mirror the mailboxes. Fixing the path once keeps feed-reader subscriptions working, and storing it in the event means a rebuild gives the same path.

CHOICE 9: Unticking and re-ticking a mailbox
VERDICT: CALL
DECISION: Unticking stores MailboxDeselected. The folder and its feeds stay; refresh skips the mailbox and prune still runs on it. Ticking it again resumes refresh but never reseeds, because mail already in the log is skipped.
CITES: design-for-replay#outside-effect-once-per-event
WHY: The owner named reseeding on a second save as the failure that hurts most. Keeping the files means no published feed disappears.

CHOICE 10: Cron and buttons running at the same time
VERDICT: CALL
DECISION: Each run takes an exclusive file lock on the state directory: save, refresh and prune, whether started from the CLI or a button. A second run waits for the lock. The running server rebuilds its state from the log at the start of each request, so a cron run is never hidden behind a stale copy.
CITES: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors
WHY: Two processes write the same log and output files. `journal` is the single owner, and the lock makes that hold across processes.

CHOICE 11: How output files are written
VERDICT: CALL
DECISION: Each file is written to a temporary file in the same directory, synced, then renamed over the old one. Files are written only after their events are synced. Before writing, the new content is compared with what's on disk and the write is skipped if they match.
CITES: design-for-replay#act-only-after-stored
WHY: The web server must never serve half a file. Skipping unchanged writes keeps a repeat run from touching any file.

CHOICE 12: Atom ids and links
VERDICT: CALL
DECISION: Feed and entry ids are tag: URIs built from the Fastmail account id, mailbox id and email id, so they stay the same across rebuilds and archive moves. feed.xml, the archive files and the chain links use relative URLs, so no base URL setting is needed. Content is the HTML body as type="html", or else the text body as type="text". The entry's link is the Fastmail web URL for the message, from a template in the config, checked once against the real account.
CITES: none
WHY: Stable ids stop feed readers showing duplicates when an entry moves from feed.xml into an archive. The owner wants the link to open the original in Fastmail.

CHOICE 14: How the E2E tests stand in for Fastmail
VERDICT: CALL
DECISION: The Go E2E suite starts the real binary (server and subcommands), with its real state and output directories, against an httptest JMAP server that serves recorded session, Mailbox/get, Email/query and Email/get replies. The JMAP session URL and the clock come from config, so tests can point at the fake and run in a fixed week.
CITES: testing__black-box-integration#real-inside-stub-outside
WHY: Everything that ships with the service runs for real. Fastmail is outside it and is stubbed, as the owner requires.

CHOICE 15: Credentials and settings
VERDICT: CALL
DECISION: The Fastmail API token comes from an environment variable. The output directory, state directory, listen address, JMAP session URL (Fastmail by default) and Fastmail link template come from flags or environment. The picker page has no login, as agreed.
CITES: none
WHY: Every value has to work for both cron and the server, and the token never goes into the log or the output.

CHOICE 13: When refresh hits an email it can't read
VERDICT: ASK
DECISION: When a mail from Fastmail can't be turned into an entry (for example no body, a bad date, or a body that won't parse), what should refresh do? (a) Fail the whole run loudly and store nothing for any mailbox. Nothing is lost, but one bad mail blocks every feed until fixed. (b) Store the good mails and report the bad one in the run's output and in a "skipped" event. The other feeds keep moving, and the next run tries the skipped mail again. (c) Like (b), but give up on a mail after N failed tries and stop retrying it. My recommendation is (b).
CITES: design-for-replay#outside-effect-once-per-event
WHY: Rejecting the whole input is the safe default, but the owner said a mail that ends up in no file hurts most. One bad mail blocking all mailboxes trades against that, and only the owner can choose.
```
