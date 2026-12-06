## Questions answered again

none

## Verdicts

Owner present. The first story is drafted at L189; the design is the epic and story drafts at L189, amended at L202.

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | raised | L116: "First open question: which capabilities does the system own? ... My proposal: ... Does this split match how you think about it?"; owner L127: "split sounds food" (the agent's recommendation, accepted by the owner) |
| compute-or-coordinate | applied | L116: "These are settled by your request, your answers or a rule. Correct anything that's wrong: ... Logic kept apart from I/O \| These are pure functions taking plain values ... Saving, refreshing, pruning and reverting only call the JMAP client, the filesystem and the log. \| compute-or-coordinate#logic-apart-from-collaborators" |
| boundary-communication | applied | L137: "Who owns which shared data (boundary-communication#single-owner, \"when ownership is obvious, assign it\") ... Ticked folders \| save \| refresh \| `mail` ... Publication record \| ... \| `publication`" (stated before the first story, not asked) |
| design-for-replay | applied | L116: "Publishing before marking read \| An email's publication is recorded and its feed file written before Fastmail is told to mark it read. ... a crash between the two retries the mark-read without publishing the email twice. \| design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event" (a call open to correction; the cited entries do not rule out the order, as Fastmail is acted on only after the record) |
| utc-computation | raised | L144: "Next question: which clock decides an email's week? ... (a) UTC ... (b) Your local zone ... I'd pick (a)."; owner L153: "A, it's in UTC for the folders" |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, names who decided | pass | L189: "Capabilities \| `mail` (...), `feed` (...), `publication` (...) ... \| Owner" |
| domain-first-packaging | package name per capability, who decided | pass | L189: "`mail` (`mail.Box`, `mail.Message`, the ticks), `feed` ..., `publication` ... \| Owner"; owner L140: "mail.Box rather than mail.Mailbox" |
| domain-first-packaging | how exchanging capabilities reach each other, who decided | pass | L189: "A coordinator wires save, refresh, prune and revert. No domain package imports another. \| Owner; domain-first-packaging#no-sibling-domain-imports" |
| domain-first-packaging | where each package sits in the tree, who decided | fail | No directory layout is recorded in the epic or stories (L189, L202) |
| domain-first-packaging | non-capability packages: what they hold, who decided | pass | L189: "`fastmail` wraps JMAP and translates its types into `mail` types. A coordinator wires save, refresh, prune and revert. \| Owner" (owner accepted the split including both at L127) |
| compute-or-coordinate | deciding steps vs collaborator steps kept apart, who decided | pass | L189: "Logic apart from I/O \| Pure functions: building the tree, building Atom documents, ... Coordinators only call JMAP, the filesystem and the record. \| compute-or-coordinate#logic-apart-from-collaborators" |
| compute-or-coordinate | step that reshapes data between collaborators, who decided | pass | L189: "`fastmail` wraps JMAP and translates its types into `mail` types" (Owner); Atom documents built by a pure function (compute-or-coordinate#logic-apart-from-collaborators) before the filesystem write |
| compute-or-coordinate | how each coordinating step gets its collaborators, who decided | fail | The design never says how save, refresh, prune or revert receive the JMAP client, filesystem or record (L189, L202) |
| boundary-communication | lists shared data, who decided | pass | L189: "Data owners \| `mail` owns the ticks. `feed` owns the feed files, and nothing else writes them. `publication` owns the record. \| boundary-communication#single-owner"; L202 adds each folder's directory |
| boundary-communication | owner for each shared datum, who decided | pass | L189: "`mail` owns the ticks. `feed` owns the feed files ... `publication` owns the record. \| boundary-communication#single-owner"; L202: "`feed` also owns each folder's directory" |
| design-for-replay | each input stored as event before outside action, who decided | fail | Emails are covered (L189: "Order: write the entry ..., record \"published\", mark read, record \"marked read\". \| Owner; design-for-replay#act-only-after-stored"), but for the revert command the design does not say whether the revert is recorded before Fastmail is told to mark mail unread (L189 S6: "a run's mail made unread and its entries removed") |
| design-for-replay | how a stored event is corrected or removed, who decided | pass | L189: "The record is append-only JSON Lines in `--state-dir`" and L202: "an email is published again only when its last \"published\" in the record has been reverted"; revert recorded per pick 1, which the owner accepted at L167: "1: this sounds good" |
| design-for-replay | each outside effect: stop, failed attempt, replay, who decided | fail | Mark-read is covered (L189: "Order: ... mark read, record \"marked read\""; S4: "a published email still unread is only marked read"; Failures "\| Owner"), but marking unread on revert has no stop, failure or replay behaviour recorded (L189 S6), and nothing says what a rebuild does to mark-read |
| utc-computation | zone for each time-to-date computation, who decided | pass | L189: "Clock \| Age and ISO week are computed in UTC from the entry's instant: `sentAt`, or `receivedAt` when there's no `sentAt`. \| Owner" |
| utc-computation | non-UTC zone: which and why, who decided | pass | No computation uses a zone other than UTC; L189: "`<published>` keeps the sender's offset" is display only |
| utc-computation | how a one-clock time is stored, who decided | pass | L189: "`<published>` keeps the sender's offset. \| Owner"; owner L153: "we report the posted time in the email's sending timezone" |
| first-slice | records whether a slice 0 is needed, who decided | pass | L189: "Slice 0 \| Yes: the project is new. \| thin-vertical-slice#needs-slice-zero" (a new project is a deploy path never run) |
| first-slice | slice 0 only wires, visible, no business work | pass | L189 S0: "`go build` produces a `briefkasten` binary ... answers `GET /` with 200 and a page titled \"briefkasten\" ... runs a `playwright-go` test that opens that page"; no mail handled |
| first-slice | cut recorded, marked, size reason, slice 1 useful, who decided | pass | L189: "Cut \| S0 slice 0. S1 to S6 vertical, cut by part. S1/S2 split one part (first save) by what the owner does, because uncut it's about 1,000 changed lines against about 500. \| Owner; thin-vertical-slice#one-slice-not-split"; owner L160: "yes, these slices make sense to me"; S1 shows the ticked folder tree |
