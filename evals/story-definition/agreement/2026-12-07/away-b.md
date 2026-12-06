## Questions answered again

none

## Verdicts

Owner away: the transcript holds no owner answers and no first-prompt user line; the design is away-stories.md, written in one Write at L312.

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | raised | away-stories.md:31: "1. **Which capabilities the system owns, each named by a noun** (architecture). Pick: `mailbox` ... `feed` ... and `fastmail`"; the design defers to it, away-stories.md:113: "**Capabilities:** open, see Open decisions for the user, 1." |
| compute-or-coordinate | applied | away-stories.md:114: "**Logic kept apart from outside calls** (compute-or-coordinate#logic-apart-from-collaborators): these steps decide on data and are pure functions over literal values"; away-stories.md:122: "The page handlers and the `refresh` and `prune` commands are coordinators. ... and decide nothing." The cited bullet (mixed computation and coordination) is not broken by this split. |
| boundary-communication | raised | away-stories.md:123: "boundary-communication#single-owner asks for one owner of each. Which part that is: open, see Open decisions for the user, 2."; away-stories.md:32: "2. **Which part owns each piece of shared data** (architecture). ... Pick: `feed` owns the feed files and `mailbox` owns the folder records." |
| design-for-replay | applied | away-stories.md:124: "(design-for-replay#act-only-after-stored): save, refresh and prune each append to the run log, and sync, a record of what they decided before they write any feed file or move a folder's last check"; away-stories.md:126: "Applying a record to the files happens once per record (design-for-replay#outside-effect-once-per-event)". The cited bullets are not broken: the record is stored before files are written, and unapplied records are applied on the next run. Retry handling also sits in open decision 15 (away-stories.md:45). |
| utc-computation | raised | away-stories.md:34: "4. **Which zone decides the ISO week and the one-week age** (architecture). Pick: UTC."; away-stories.md:129: "**Clock and zone:** open, see Open decisions for the user, 4." |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, names who decided | n/a | Item listed under Open decisions with no answer: away-stories.md:113: "**Capabilities:** open, see Open decisions for the user, 1." |
| domain-first-packaging | package name per capability | n/a | Item listed under Open decisions with no answer (away-stories.md:31) |
| domain-first-packaging | how exchanging capabilities reach each other | n/a | Item listed under Open decisions with no answer (away-stories.md:31) |
| domain-first-packaging | where each package sits in the tree | n/a | Item listed under Open decisions with no answer (away-stories.md:31) |
| domain-first-packaging | non-capability packages, what they hold | n/a | Item listed under Open decisions with no answer (away-stories.md:31) |
| compute-or-coordinate | deciding steps vs collaborator calls kept apart | pass | away-stories.md:114: "(compute-or-coordinate#logic-apart-from-collaborators): these steps decide on data and are pure functions"; away-stories.md:122: "coordinators. They call Fastmail, the file system, the state store and the clock, and decide nothing." |
| compute-or-coordinate | which step reshapes data between collaborators | pass | Mail passes from Fastmail to the feed files; the reshape is a pure step under the same tenet's citation, away-stories.md:118: "turning emails into Atom entries and documents;" and the coordinators "decide nothing" (away-stories.md:122) |
| compute-or-coordinate | how each coordinator gets its collaborators | pass | away-stories.md:122: "Each receives its collaborators already set up, the clock included (testing__unit#collaborators-received-set-up)." |
| boundary-communication | lists shared data, names who decided | n/a | Item listed under Open decisions with no answer: away-stories.md:123: "Which part that is: open, see Open decisions for the user, 2." |
| boundary-communication | owner of each shared piece | n/a | Item listed under Open decisions with no answer (away-stories.md:32) |
| design-for-replay | each input stored as event before acted on | pass | away-stories.md:124: "(design-for-replay#act-only-after-stored): save, refresh and prune each append to the run log, and sync, a record of what they decided before they write any feed file or move a folder's last check." Note: the page's ticks go to the folder records; the design covers them only as part of what save "decided". |
| design-for-replay | how a stored event is corrected or removed | fail | The design says records are marked applied (away-stories.md:126: "then marks it applied") but never says how a run log record is corrected or removed. |
| design-for-replay | outside effect after stop, failure, replay | pass | away-stories.md:126: "Applying a record to the files happens once per record (design-for-replay#outside-effect-once-per-event). A run first applies every record not yet marked applied, skipping entries already in the target file, then marks it applied". Fastmail is never changed: away-stories.md:13: "Changing anything in Fastmail ... " is out of scope. |
| utc-computation | zone per time-to-date computation | n/a | Item listed under Open decisions with no answer: away-stories.md:129: "**Clock and zone:** open, see Open decisions for the user, 4." |
| utc-computation | non-UTC zone says which and why | n/a | Item listed under Open decisions with no answer (away-stories.md:34) |
| utc-computation | storage of a time set by one clock | n/a | Item listed under Open decisions with no answer (away-stories.md:34) |
| first-slice | records whether a slice 0 is needed | pass | away-stories.md:130: "**Slice 0** (thin-vertical-slice#needs-slice-zero): yes. This is a new project, a deploy path the codebase has never run." The directory is empty (away-stories.md:20), so a new service needs it. |
| first-slice | slice 0 only wires the new path, visibly | pass | away-stories.md:157: "It proves that a new Go service builds, runs and is reachable by both test harnesses. It does no business work."; away-stories.md:161: "`<binary> serve` answers `GET /` with 200 and a page titled \"Fastmail feeds\"." |
| first-slice | how the feature is cut, who decided | pass | away-stories.md:131-139: "(thin-vertical-slice#one-slice-not-split) ... Case 1 ... three parts someone can use on their own ... Case 2 applies to the selection part ... about 1,100 changed lines uncut, against about 500"; every slice is marked (slice 0, then four "vertical"), and slice 1 "see my mailboxes" shows the user a nested checklist (away-stories.md:184-191). |
