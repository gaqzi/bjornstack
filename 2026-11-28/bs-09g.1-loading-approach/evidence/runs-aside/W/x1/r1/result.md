I read the strategy index, the Design for Replay and Compute or Coordinate tenets, and these strategies: Boundary Communication, Domain-First Packaging, UTC Computation, Scrub on Entry and Black Box Integration Testing. That gives 15 choices: 13 I can call and 2 only you can answer. They're listed in the order I'd decide them, because the early ones (what is stored, who owns it) shape the rest.

The two questions for you:
- **Choice 7:** which emails count as "new" in a refresh.
- **Choice 14:** what refresh does when Fastmail returns an email the service can't use.

```
CHOICE 1: Source of truth for selections and feed contents
VERDICT: CALL
DECISION: An append-only JSON Lines event log in a data directory kept apart from the output directory. Each line is one write, synced to disk before anything acts on it, and a cut-off last line is ignored. Events: mailbox selected, mailbox deselected, mailbox seeded, entries added, entries pruned, refresh checkpoint (JMAP state). Events are never edited. The checkbox state and which entries sit in which file are rebuilt from the log at startup, and every command works from that.
CITES: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, compute-or-coordinate#logic-apart-from-collaborators
WHY: You said replay has to be sorted. Design for Replay applies to small local tools by default, and a JSONL file is its suggested store. Deciding events from current state, and applying events to state, then become pure functions we can unit test.

CHOICE 2: What an "entries added" event keeps from each email
VERDICT: CALL
DECISION: Store everything needed to render the entry: JMAP account id, email id, mailbox id, subject, sender, receivedAt (UTC), addedAt (UTC, from the clock), and the HTML body (or the plain-text body when there is no HTML). Drop every other JMAP field.
CITES: design-for-replay#act-only-after-stored, scrub-on-entry#step-5
WHY: Once an email is read, moved or deleted in Fastmail, it can no longer be found there. If the event held only the id, rebuilding a feed would lose the entry, which is the "mail in no file" failure you named. Fields we never act on are not modelled.

CHOICE 3: How the Atom files get written
VERDICT: CALL
DECISION: The Atom files are a projection. For each affected mailbox, rebuild feed.xml, initial-archive.xml and archive-*.xml in full from the events, then write each one atomically (temp file plus rename), and only if its bytes changed. No command edits XML in place. Refresh, prune and seed each store their events first and then re-render.
CITES: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, compute-or-coordinate#logic-apart-from-collaborators
WHY: Rendering is a pure function of the log, so running any command again with nothing new is a no-op, byte for byte. A crash before the rename leaves the old files complete. That is the "verify it doesn't do it again" property you asked for.

CHOICE 4: The cron subcommands and the web buttons touching the same data
VERDICT: CALL
DECISION: One package (`subscription`) owns the log and the projection. The web handlers and the CLI subcommands both call the same exported operations: Select, Seed, Refresh, Prune. Each operation takes an exclusive OS file lock (flock) on the data directory for its whole run, so a cron run and a button press can't interleave. Nothing else reads or writes the log or the output files.
CITES: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors
WHY: You chose both cron subcommands and buttons, so two processes can write the same log and the same files. They need one owner and one way in, or a concurrent refresh and prune could lose an entry.

CHOICE 5: Package layout
VERDICT: CALL
DECISION: `fastmail`: the JMAP client. It translates JMAP JSON into the project's own Mailbox and Message types; no JMAP types leak out. `feed`: pure Atom rendering, ISO-week archive naming and prev-archive chain computation. `subscription`: the events, the decide and apply functions, the log store, the lock and the coordinators for each operation. `cmd/mailfeed`: the subcommands (serve, refresh, prune) and the HTTP handlers. `feed` and `fastmail` never import each other; `subscription` coordinates them.
CITES: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#type-where-invariants-enforced
WHY: Each package is named for what it does, the JMAP wire format stays at the edge, and the pure feed logic can be unit tested without mocks.

CHOICE 6: How refresh finds new mail
VERDICT: CALL
DECISION: When a mailbox is seeded, store the account's JMAP Email state in the event. Refresh calls Email/changes from the last stored state, then Email/get on the created and updated ids (mailboxIds, keywords, receivedAt, bodies). Emails that are in a selected mailbox and have no entry yet for that (mailbox, email) pair are recorded together with the new state in one "entries added" + checkpoint write. If the state is too old ("cannotCalculateChanges"), fall back to querying the mailbox and removing duplicates by email id.
CITES: design-for-replay#outside-effect-once-per-event, compute-or-coordinate#logic-apart-from-collaborators
WHY: Removing duplicates by email id makes a repeated or crashed refresh add nothing twice. Storing the state in the same write as the entries means no mail falls in the gap between two checks. Filtering on receivedAt alone would miss mail moved in later and would depend on clock edges.

CHOICE 7: Which emails count as "new" in a refresh
VERDICT: ASK
DECISION: The initial seed takes unread mail only. For later refreshes, which emails go into feed.xml? (a) Only emails that are still unread when refresh runs (anything you already read on your phone is skipped). (b) Every email that newly showed up in the mailbox, read or not, including mail you moved in by hand or by a rule. (c) Like (b), but leave out mail that was already in the mailbox and only became unread again. I recommend (b): a feed reader then sees every new arrival and nothing goes missing because you glanced at it first.
CITES: none
WHY: The spec says "unread" for the seed and "new emails since last check" for refresh. Which one you mean decides which mail shows up in your feed reader, and only you can say that.

CHOICE 8: What saving the checkboxes does over time
VERDICT: CALL
DECISION: A mailbox is seeded only once in its life: the first save that selects it stores "mailbox seeded" with its unread entries. Unticking stores "mailbox deselected": refresh skips it, and its files stay as they are, neither deleted nor rewritten. Ticking it again does not seed it again; refresh carries on from the current state. A save that changes nothing stores no events.
CITES: design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal
WHY: You named a second save re-seeding a mailbox as a failure that hurts. Deleting feed files that are already published can't be undone and would break readers that subscribe to them.

CHOICE 9: Where each mailbox's files live in the output directory
VERDICT: CALL
DECISION: The directory path is the mailbox's name path in Fastmail (parent/child, each part made safe for the filesystem). It is fixed in the "mailbox selected" event and keyed by the JMAP mailbox id. Renaming a mailbox in Fastmail does not move its files. A parent and a child that are both selected each get their own feed with only their own mail.
CITES: boundary-communication#single-owner
WHY: The directories mirror your mailbox tree as the spec asks. Feed URLs that readers subscribe to stay stable, and the stored path makes rendering again give the same layout.

CHOICE 10: Time zones, the ISO week and the two timestamps
VERDICT: CALL
DECISION: All instants are converted to UTC where they come in: JMAP receivedAt when parsed, and the clock when read. Both receivedAt (decides which archive an entry is filed in) and addedAt (decides when prune moves it out of feed.xml) are stored, and the design doc says so. Archive names use the ISO year and week of receivedAt in UTC (Go's ISOWeek, called after .UTC()). Atom timestamps are written as RFC 3339 with Z. Week computations are tested with times east and west of UTC that land on different dates, and the suite is run with TZ set east and west of UTC.
CITES: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#local-time-only-for-people, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones
WHY: Archive file names are read by feed readers, not against anyone's wall clock. You split the two times yourself, so both have to be kept, in UTC.

CHOICE 11: Prune when an entry's received week already has an archive, or is older than the newest one
VERDICT: CALL
DECISION: Prune is a pure function: from current state and the time now, it picks entries whose addedAt is more than 7 days old and groups them by received ISO week. If that week's archive already exists, the entries are added to it. If not, a new archive is created. New archives are added at the head of the chain in ascending week order: each one's prev-archive is feed.xml's current prev-archive, and feed.xml then points to the newest one. The "entries pruned" event records which file each entry went to.
CITES: compute-or-coordinate#logic-apart-from-collaborators, design-for-replay#act-only-after-stored
WHY: Filing by received week means old unread mail can land in a week that was archived long ago. Adding to that archive keeps one file per week and a chain without gaps. Readers already saw those entries in feed.xml during their week there, so an archive changing late costs nothing.

CHOICE 12: Atom identity, links and content
VERDICT: CALL
DECISION: Entry id is a URN built from the JMAP account id and email id; feed id is a URN built from the mailbox id, so both stay the same when files are rebuilt. Links between feed files (self, prev-archive, next-archive for RFC 5005) are relative hrefs, because the base URL of the web server isn't known yet. Content is the HTML body as type="html", or the plain-text body as type="text", passed through without rewriting. The alternate link opens the message in Fastmail's web app; its URL format is checked against a real Fastmail message in the first slice and kept in one function.
CITES: none
WHY: Stable ids stop readers from showing an entry twice after a rebuild, and relative links still work wherever the files are uploaded. You asked for the Fastmail link so you can open the original and its attachments.

CHOICE 13: Checking JMAP responses at the boundary
VERDICT: CALL
DECISION: `fastmail` checks only the fields the service acts on: mailbox id, name and parentId; email id, mailboxIds, keywords, receivedAt and a body. It reports every problem in every bad record (capped at 20 records, with totals) and returns domain types. A network or auth failure stops the run and is reported on its own, not counted as a bad record.
CITES: scrub-on-entry#step-1, scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6
WHY: Everything inside the boundary can then trust its inputs. What happens to a batch that has bad records in it is choice 14.

CHOICE 14: What refresh does when Fastmail returns an email it can't use
VERDICT: ASK
DECISION: When one email in a refresh fails the checks (say it has no body or a malformed receivedAt): (a) reject the whole refresh, store nothing and don't advance the checkpoint; it fails loudly and runs again next time, but that mailbox's feed stalls until the email changes or the code is fixed; or (b) save the valid emails, record each rejected one in a "message rejected" event with its id and the reasons, and advance the checkpoint, so the feed keeps flowing and the rejected ones are listed in the log and in the command's output. I recommend (b), because one odd email shouldn't stall a feed, and the event means it still isn't silently lost.
CITES: scrub-on-entry#step-4
WHY: Scrub on Entry says to ask the owner whether to save the valid records when one input holds many. Both options touch the "mail in no file" failure you care about.

CHOICE 15: Configuration and the outside seams used by the Go end-to-end tests
VERDICT: CALL
DECISION: Configuration comes from flags or environment variables: the Fastmail API token, the JMAP session URL (defaults to Fastmail's, and the tests point it at an httptest fake that serves captured responses), the data directory, the output directory, and the listen address. Every command reads "now" from one clock. A test-only override (an env var holding an RFC 3339 instant) lets the end-to-end tests run prune a week later. The picker page is HTML rendered on the server, with plain form POSTs and no JavaScript, so Go tests can drive it over HTTP.
CITES: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, utc-computation#convert-to-utc-on-entry
WHY: The end-to-end tests have to go only through the subcommands and HTTP, never reach Fastmail, and get their own directories so they can run in parallel. You also asked to keep JavaScript out.
```
