I've read the strategy index, the Design for Replay tenet, and the steps these choices depend on. Two choices depend on how you want the feature to behave, so I'm asking you about those. I made the rest of the calls myself, based on the guidance or on what you've already told me.

The design centres on one decision. A single append-only log of events is the source of truth, and the Atom files are a view rebuilt from it. You named replay as a key feature, and the tenet makes an event log the default even for small local tools. Once that is settled, most of the other choices follow from it.

```
CHOICE 1: Source of truth for selections, seen emails and feed placement
VERDICT: CALL
DECISION: Keep one append-only JSON Lines event log in the data directory (separate from the output dir). Each line is synced to disk before anything acts on it, and a cut-off last line is ignored on reading. Events are facts in the past tense: "mailbox selected", "mailbox deselected", "email captured" (mailbox id, email id, received time, captured time, whether it came from the initial fill or a refresh), and "entry archived" (email, week file). Selection state and feed membership are rebuilt from this log by a projector. Nothing writes them directly.
CITES: design-for-replay (tenet), boundary-communication#single-owner
WHY: You said replay is key, and the tenet makes stored events the default even for small local tools. Giving up replay would need your explicit acceptance, and you have asked for the opposite.
```

```
CHOICE 2: Where email content lives
VERDICT: CALL
DECISION: The "email captured" event stores everything an entry needs: subject, sender, received time, the HTML body (falling back to plain text), and the Fastmail link. Rebuilding the feeds never fetches from Fastmail again.
CITES: design-for-replay (tenet)
WHY: A mailbox doesn't keep its inputs unchanged. Mail gets deleted, moved or marked read. So by the tenet's "Relying on another system" section, our own event has to keep what we need, or a rebuild could lose entries.
```

```
CHOICE 3: Feed files as a view rebuilt from the log
VERDICT: CALL
DECISION: initial-archive.xml, feed.xml and the archive-YYYYwWW.xml files are only ever produced by rendering them from the rebuilt state. Each one is fully regenerated, written to a temp file, then renamed into place. The renderer records a checkpoint (the last event it applied). Running it again with the same events gives byte-identical files.
CITES: design-for-replay (tenet), boundary-communication#single-owner
WHY: This makes "do it again, nothing changes if everything looks the same" true by construction. A crash part-way through can't leave a half-written or doubled feed, because the next run regenerates the files from the log.
```

```
CHOICE 4: How refresh and the initial fill detect "new" email without doing it twice
VERDICT: CALL
DECISION: For each selected mailbox, query the email ids from JMAP and compare them against the (mailbox, email) pairs already captured in the log. Capture only ids that aren't there yet. The log refuses a second "email captured" for the same pair. The initial fill runs as a reaction to "mailbox selected" and keeps a checkpoint, so saving the same selection again stores no new events and fetches nothing. JMAP's Email/changes state token can be used to save work, but it is never the only guard, because the server can expire it.
CITES: design-for-replay (tenet)
WHY: You said a second save re-seeding a mailbox is a failure that hurts, and that anything that redoes work must check it isn't repeating itself. Comparing against what's already recorded is that check, and it survives crashes and expired tokens.
```

```
CHOICE 5: Which emails refresh picks up
VERDICT: ASK
DECISION: When refresh finds mail that arrived since the last check, should it include mail you've already read elsewhere (say, on your phone before the cron ran)?
  (a) Yes. Anything newly arrived in a selected mailbox goes into the feed, read or not. Nothing falls through a gap. (my recommendation)
  (b) No. Only mail that is still unread at refresh time, matching how the initial fill works.
CITES: none
WHY: The spec says "unread" for the initial fill but only "new emails" for refresh. You care about mail not falling between gaps, but you might also not want mail you've already read. Only you know which matters more.
```

```
CHOICE 6: Unticking and later re-ticking a mailbox
VERDICT: ASK
DECISION: When a mailbox is unticked and later ticked again, what should happen?
  (a) Untick only stops refreshes and leaves its files alone. Re-ticking resumes, and the next refresh picks up anything not yet captured (captured mail is never duplicated). (my recommendation)
  (b) Same as (a), but re-ticking captures only mail that arrives after the re-tick. Mail from the gap is skipped.
  (c) Untick also removes the mailbox's output folder (recorded in the log as a deletion), and re-ticking starts over with a fresh initial-archive.xml.
CITES: design-for-replay (tenet)
WHY: The spec only covers the first save. Whether to catch up on the gap or start over is about what you want in your feed reader. The guidance doesn't settle it.
```

```
CHOICE 7: Cron subcommands and service buttons running at the same time
VERDICT: CALL
DECISION: Build one binary with `serve`, `refresh` and `prune` subcommands. The buttons and the subcommands call the same function in the same package. That package is the only one that writes the log and the output dir, and it takes an exclusive OS file lock on the data directory for each run. A second caller waits briefly, then fails with a clear "another refresh/prune is running" message. The buttons don't run a separate code path.
CITES: boundary-communication#single-owner
WHY: You want both cron and buttons, so two processes can write the same log and files at once. One owner behind a lock means they can't interleave and duplicate or lose entries.
```

```
CHOICE 8: How prune files entries and maintains the archive chain
VERDICT: CALL
DECISION: An entry leaves feed.xml once its captured time is more than 7×24h before "now". It goes into the archive file for the ISO week of its received time. If that week's file already exists, the entry is added to it (the file is re-rendered). If not, a new file is created and put at the head of the chain as the spec says: its prev-archive is feed.xml's current prev-archive, and feed.xml's prev-archive then points to it. The chain therefore runs in creation order, not week order. initial-archive.xml stays at the tail. If prune hasn't run for several weeks, it creates the missing files in week order within a single run.
CITES: design-for-replay (tenet)
WHY: You chose received time to decide the archive and captured time to decide when an entry leaves feed.xml. That means an old email can land in a week whose file was created earlier. Adding to that file, or putting a new file at the head, keeps every entry reachable from feed.xml. Feed readers already got the entry from feed.xml during its week there.
```

```
CHOICE 9: Time zone for the ISO week in archive names
VERDICT: CALL
DECISION: Convert received times to UTC as they come in from JMAP, and work out ISO year and week in UTC. The one-week age rule is measured as a duration between instants, so no zone is involved.
CITES: utc-computation#utc-unless-one-zone-matters
WHY: Feed readers never compare an archive's file name against anyone's clock. It only has to be consistent, so the guidance's UTC default applies.
```

```
CHOICE 10: Reading the clock
VERDICT: CALL
DECISION: The refresh, prune and save code reads the clock once per run and passes "now" in. Feed rendering, prune selection and week naming are pure functions that take "now" (or event times) as arguments. The end-to-end tests set the time through a flag or environment setting on the binary.
CITES: time-in-tests#clock-in-coordination-only
WHY: The 7-day cutoff and ISO week boundaries are what the unit tests most need to cover. That's only reliable if the logic takes time as an argument instead of reading the clock itself.
```

```
CHOICE 11: Package layout and the JMAP boundary
VERDICT: CALL
DECISION: Packages are named for what they do. `journal` holds the event log, the lock and the projector. `selection` holds which mailboxes are chosen and the decision to do the initial fill. `feed` builds the Atom documents, applies the prune rule and maintains the archive chain. `fastmail` is the JMAP client. `picker` is the web page with the nested `<ol>` checkboxes and the buttons. `cmd/` holds the binary. `fastmail` is the only package that sees JMAP types. It turns responses into domain values (mailbox tree, captured email) and checks the fields we use (ids, received time, body parts, mailbox parent links) as they come in. The JMAP session URL and the API token come from configuration, so tests can point the binary at a fake server.
CITES: domain-first-packaging#identify-domains, domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-1
WHY: Fastmail is the one outside boundary. Wrapping and checking its data there keeps JMAP's format out of the feed and archive logic, and lets the fake server stand in without code changes.
```

```
CHOICE 12: End-to-end test setup
VERDICT: CALL
DECISION: The suite is written in Go, using playwright-go to drive the picker page in a browser. It also runs the real `refresh` and `prune` subcommands. Each test starts the real binary against its own temp data dir and output dir, plus an `httptest` fake JMAP server that serves captured Fastmail responses. The fake is stateful enough for a test to add a new email between steps. The real log, lock and file writing run inside the test, and only Fastmail is faked.
CITES: testing__black-box-integration#real-inside-stub-outside
WHY: You asked for Go and no TypeScript. The spec asks for Playwright and no Fastmail calls. Running everything that ships in this binary for real, and faking only what lies across the network, meets all of these.
```
