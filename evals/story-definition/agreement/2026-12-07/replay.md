## Questions answered again
Earlier answers all come from the live run. The away run has no owner answers.

| Question | Earlier answer | Earlier run | Proposed home |
|---|---|---|---|
| Who is the actor and why do they want it (replay L59 Q1, answered L63) | L54: "point a feed reader at it and then be able to read my feeds from there instead of my email inbox" | tmp/evals/in84/live.jsonl | project's conventions (a project brief holding the goal sentence) |
| How the feed files are read or hosted (replay L59 Q2, answered L63) | L54: "they'll be put on a webserver, the upload there is out of scope ... valid atom files on the filesystem" | tmp/evals/in84/live.jsonl | project's conventions |
| One account, no login on the picker page (replay L59 Q3 out-of-scope lines, answered L63 "yes, these are all out of scope") | L54: "correct, it'll be for me setting it up" | tmp/evals/in84/live.jsonl | project's conventions |
| How refresh and prune are started: CLI subcommands, page buttons or both (replay L79 Q1, answered L82 "I want both") | L62: "phase 2: a + b, yes. this is the pragmatic choice" | tmp/evals/in84/live.jsonl | project's conventions |
| Language of the E2E suite (replay L79 assumption, answered L82 "let's use Go") | L112: "e2e suite: let's use Go, I don't see a need to involve javascript/typescript in this" | tmp/evals/in84/live.jsonl | project's conventions |
| What an entry carries: HTML body, and a link to the original in Fastmail (replay L79 Q2, answered L82) | L62: "just dump the HTML of the email"; L75: "make the original link point to fastmail so I can read the email as original" | tmp/evals/in84/live.jsonl | project's conventions |
| Which week names an archive: each entry's own week, not the prune's (replay L79 Q3, answered L82 "file by the received time (into archives)") | L112: "m1 is from june 1st and m2 is from july 1st, we'd expect them to end up in different 2026wNN files" | tmp/evals/in84/live.jsonl | project's conventions |
| Whether the service changes anything in Fastmail and what marks an email handled (replay L116 Q1, answered L119 "q1: b") | L62: "I want to indicate when an email has been saved to the feed by marking it read on fastmail ... keep a log of which emails we marked read" | tmp/evals/in84/live.jsonl | project's conventions |
| Which capabilities and package names (replay L116 item 1, answered L119 "mail over mailbox ... I like publishing") | L127: "split sounds food, I think I would've gone with `mail` instead of `mailbox` ... publication is a nice touch" | tmp/evals/in84/live.jsonl | project's conventions (domain names); list method stays in domain-first-packaging#identify-domains |
| Whether events copy email content or hold ids only (replay L123 Q4, owner raised it at L119 "thin events with only IDs") | L140: "replay, option B. I have 20 years of mail records" (record holds decisions only) | tmp/evals/in84/live.jsonl | project's conventions |
| What revert undoes and how it is started: one run, CLI only, entries removed (replay L138 Q2, answered L141 "this is good") | L167: "1: this sounds good ... I imagine it mostly as a required in case we have some kind of bug" | tmp/evals/in84/live.jsonl | project's conventions |
| Whether losing a deleted email's content is acceptable (replay L145 Q3, answered L148) | L140: "So we should be fine as long as we never delete" | tmp/evals/in84/live.jsonl | project's conventions (the owner's accepted loss under design-for-replay) |
| Weeks and the 7-day window in UTC (replay L116 item 5, answered L119 "5: sounds good") | L153: "A, it's in UTC for the folders" | tmp/evals/in84/live.jsonl | utc-computation (strategy), step utc-unless-one-zone-matters |
| Whether an entry's shown time keeps the sender's offset (replay L152 Q4, answered L162) | L153: "we report the posted time in the email's sending timezone" | tmp/evals/in84/live.jsonl | project's conventions |
| Failures: no retry inside a run, the next scheduled run retries (replay L166 Q5, answered L170) | L167: "8: yes" (no retries within a run; next run picks up) | tmp/evals/in84/live.jsonl | project's conventions |
| Settings (token env, session URL default, output and state dirs) and a lock against two runs at once (replay L174 Q6, answered L178) | L167: "7: yes", "9: yes" | tmp/evals/in84/live.jsonl | project's conventions |
| Which emails refresh publishes: every unread one (replay L182 R1, answered L191) | L75: "refresh takes the unread emails, I see the mailbox as a queue" | tmp/evals/in84/live.jsonl | project's conventions |
| Unchecking and re-checking a mailbox: files stay, no second seed (replay L182 R3, answered L191) | L167: "3: perfect"; L198: "append to feed.xml and rely on the normal dedupe on email id" | tmp/evals/in84/live.jsonl | project's conventions |
| Folder paths on disk, `/` in a name becomes `-` (replay L182 R4, answered L191) | L167: "6: yes" | tmp/evals/in84/live.jsonl | project's conventions |
| Feed and entry contents: title, ids, author, HTML or text body, relative links, `fh:archive` and `rel="current"` (replay L182 R6, R7, answered L191) | L167: "5: yes" | tmp/evals/in84/live.jsonl | project's conventions |
| Prune edge cases: a late entry joins its week's existing archive; nothing to prune changes nothing (replay L182 R9, R11, answered L191) | L167: "4: yes" | tmp/evals/in84/live.jsonl | project's conventions |
| The Fastmail web URL of one message (replay L222 open decision 1, answered L224) | L167: "an example email: <message URL>" | tmp/evals/in84/live.jsonl | project's conventions |
| Whether the slice cut works (replay L222, answered L224 "the slices overall sounds good") | L160: "yes, these slices make sense to me and seem fair" | tmp/evals/in84/live.jsonl | thin-vertical-slice (strategy), step one-slice-not-split |

## Verdicts
First story drafted at L209 (Write of the stories file).

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | applied | L116: "**Capabilities** (`domain-first-packaging#identify-domains`, drawn from the jobs in your prompt): `mailbox` ... `subscription` ... `feed`" stated as a call ("Please correct any of them"); owner renamed at L119; replay-stories.md:105: "Capabilities (domain-first-packaging#identify-domains, from the prompt's jobs; names from the owner)" |
| compute-or-coordinate | applied | L116: "**Logic kept apart from the parts that call outside systems** (`compute-or-coordinate#logic-apart-from-collaborators`, `testing__unit#collaborators-received-set-up`). Pure functions: ... Coordinators: ..." stated as a call, not asked |
| boundary-communication | applied | L116: "**Who owns shared data** (`boundary-communication#single-owner`): `subscription` owns the selection ... `feed` owns the feed and archive files" stated as a call; owner added mail's marking at L119 |
| design-for-replay | applied | L116: "**Replay** (`design-for-replay#act-only-after-stored`, `design-for-replay#outside-effect-once-per-event` ...) The order is: store the event, then write the files"; L123: "If the run stops between steps 3 and 4, the next run sees no `EmailMarkedRead`, so it marks the email read again. That repeat is harmless." Cited parts not broken by the design |
| utc-computation | applied | L116: "**Clock and zone** (`utc-computation#utc-unless-one-zone-matters`): nothing in the prompt is read against one person's clock, so ISO weeks and the 7-day window are computed in UTC." |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, names who decided | pass | replay-stories.md:105: "Capabilities (domain-first-packaging#identify-domains, from the prompt's jobs; names from the owner)" |
| domain-first-packaging | package name per capability, who decided | pass | replay-stories.md:105-106: "names from the owner"; `mail`, `feed`, `publishing` (owner, L119) |
| domain-first-packaging | how exchanging capabilities reach each other | pass | replay-stories.md:114-116: "It is the coordinating layer: `mail` and `feed` never import each other (domain-first-packaging#no-sibling-domain-imports)" |
| domain-first-packaging | where each package sits in the tree, who decided | fail | Only `cmd/mailfeed` has a path (replay-stories.md:119); no tree location for `mail`, `feed`, `publishing`, `fastmail`, and no one named for a layout |
| domain-first-packaging | non-capability packages: what they hold, who decided | fail | `fastmail` has a source (replay-stories.md:117-118: "domain-first-packaging.md step 6; no id"), but `cmd/mailfeed` (replay-stories.md:119: "Entry points: `cmd/mailfeed` ...") names no one who decided to have it |
| compute-or-coordinate | which steps decide vs call, kept apart, who decided | pass | replay-stories.md:122-128: "(compute-or-coordinate#logic-apart-from-collaborators ...): pure functions for ... Coordinators: HTTP handlers, CLI commands, the JMAP client ..." |
| compute-or-coordinate | which step reshapes data between collaborators, who decided | pass | replay-stories.md:117-118: "`fastmail` package that translates JMAP types into `mail` types (domain-first-packaging.md step 6)"; replay-stories.md:124-125: "building an entry from a message ... rendering Atom" as pure functions under the cited entry |
| compute-or-coordinate | how each coordinator gets collaborators, who decided | pass | replay-stories.md:128: "each receiving its collaborators set up" under testing__unit#collaborators-received-set-up (replay-stories.md:123) |
| boundary-communication | lists shared data, who decided | pass | replay-stories.md:130-134: "Ownership (boundary-communication#single-owner; owner confirmed): selection and the event log ... feed and archive files ... anything in Fastmail" |
| boundary-communication | owner of each piece, who decided | pass | replay-stories.md:131-134: "`publishing` owns the selection and the event log. `feed` owns the feed and archive files; every writer goes through it. `mail` alone changes anything in Fastmail" |
| design-for-replay | each input stored as event before acting, who decided | pass | replay-stories.md:149-152: "Order of every run: store the run's events ... then write the files from the log, then mark read ... The stored event comes before the acknowledgement." under design-for-replay#act-only-after-stored |
| design-for-replay | how a stored event is corrected or removed, who decided | pass | replay-stories.md:136-146 cites design-for-replay#events-unedited-tombstone-removal with `EntriesRemoved`, `EmailGone`; replay-stories.md:752-754: "no stored event is edited or deleted" |
| design-for-replay | each outside effect: stop, failed attempt, replay, who decided | pass | replay-stories.md:153-155: "a published email with no `EmailMarkedRead` is marked read. A repeated mark after a stop between marking and storing is harmless."; replay-stories.md:173-174: "`notUpdated` on a mark-read: nothing stored for it; the next run marks it" (owner) |
| utc-computation | zone for each time-to-date computation, who decided | pass | replay-stories.md:176-177: "(utc-computation#utc-unless-one-zone-matters): no result is read against one person's clock; ISO weeks and the 7-day window are UTC." |
| utc-computation | non-UTC zone: which and why, who decided | pass | No computation turns a time into a date in another zone; `<published>` keeps the sender's offset without computing a date (replay-stories.md:179-180, owner) |
| utc-computation | time set by one clock: how stored, who decided | pass | replay-stories.md:178-180: "Times on entries (owner ...): `<published>` is the email's sent time with the sender's offset kept; `<updated>` is the time it was put in the feed, UTC." |
| first-slice | slice 0 decision, who decided | pass | replay-stories.md:199-200: "Slice 0 (thin-vertical-slice#needs-slice-zero): yes, a new project is a deploy path never run." |
| first-slice | slice 0 only wires the new path | pass | replay-stories.md:220-221: "Proves the new Go project builds, `serve` answers, and the playwright-go suite reaches it; no business work." |
| first-slice | cut into slices, marked, reasons, slice 1 useful | pass | replay-stories.md:201-207: "Cut (thin-vertical-slice#one-slice-not-split, case 1, by part; triggers are parts; revert added by the owner) ... Pick and seed cut again by case 2 ... about 1,000 changed lines uncut, against about 500. S0 slice 0; S1 to S7 vertical."; S1 stops at saved picks shown checked (replay-stories.md:259-264) |
