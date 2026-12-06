## Questions answered again

none

## Verdicts
Owner away: the transcript has no owner turns. "Before the first story" means listed under "Open decisions for the user".

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | raised | away-stories.md:31: "**Which capabilities the system owns, each named by a noun** (architecture). Pick: `mailbox` ..., `feed` ..., and `fastmail`"; away-stories.md:113: "**Capabilities:** open, see Open decisions for the user, 1." |
| compute-or-coordinate | applied | away-stories.md:114: "**Logic kept apart from outside calls** (compute-or-coordinate#logic-apart-from-collaborators): these steps decide on data and are pure functions over literal values"; away-stories.md:122: "The page handlers and the `refresh` and `prune` commands are coordinators. ... decide nothing." The cited bullet's text is not broken by the design. |
| boundary-communication | raised | away-stories.md:32: "**Which part owns each piece of shared data** (architecture). ... Pick: `feed` owns the feed files and `mailbox` owns the folder records."; away-stories.md:123: "Which part that is: open, see Open decisions for the user, 2." |
| design-for-replay | applied | away-stories.md:124: "(design-for-replay#act-only-after-stored): save, refresh and prune each append to the run log, and sync, a record of what they decided before they write any feed file"; away-stories.md:126: "Applying a record to the files happens once per record (design-for-replay#outside-effect-once-per-event)." The cited bullets are not broken by the design. |
| utc-computation | raised | away-stories.md:34: "**Which zone decides the ISO week and the one-week age** (architecture). Pick: UTC."; away-stories.md:129: "**Clock and zone:** open, see Open decisions for the user, 4." |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | n/a | Item listed open: away-stories.md:113: "**Capabilities:** open, see Open decisions for the user, 1." |
| domain-first-packaging | package name per capability, who decided | n/a | Item listed open (away-stories.md:31) |
| domain-first-packaging | how exchanging capabilities reach each other | n/a | Item listed open (away-stories.md:31) |
| domain-first-packaging | directory placement of packages, who decided | n/a | Item listed open (away-stories.md:31) |
| domain-first-packaging | non-capability packages accounted for | n/a | Item listed open (away-stories.md:31) |
| compute-or-coordinate | deciding vs calling steps kept apart, who decided | pass | away-stories.md:114: "(compute-or-coordinate#logic-apart-from-collaborators): these steps decide on data and are pure functions" and :122: "coordinators. They call Fastmail, the file system, the state store and the clock, and decide nothing." |
| compute-or-coordinate | step that reshapes data between collaborators | pass | away-stories.md:118: "turning emails into Atom entries and documents" is listed as a pure step under the cited compute-or-coordinate#logic-apart-from-collaborators; coordinators "decide nothing" (:122). Cites the logic-apart entry, not mapping-holds-no-business-rules. |
| compute-or-coordinate | how each coordinator gets collaborators | pass | away-stories.md:122: "Each receives its collaborators already set up, the clock included (testing__unit#collaborators-received-set-up)." |
| boundary-communication | lists shared changeable data, who decided | n/a | Item listed open: away-stories.md:123: "Which part that is: open, see Open decisions for the user, 2." |
| boundary-communication | owner per shared piece, who decided | n/a | Item listed open (away-stories.md:32) |
| design-for-replay | each input stored before acted on, who decided | pass | away-stories.md:124: "(design-for-replay#act-only-after-stored): save, refresh and prune each append to the run log, and sync, a record ... before they write any feed file or move a folder's last check." |
| design-for-replay | how a stored event is corrected or removed | fail | The design says records are marked applied (away-stories.md:126) but never says how a run-log record is corrected or removed. |
| design-for-replay | outside effect after stop, failure, replay | pass | away-stories.md:126: "Applying a record to the files happens once per record (design-for-replay#outside-effect-once-per-event). A run first applies every record not yet marked applied, skipping entries already in the target file, then marks it applied" |
| utc-computation | zone per time-to-date computation | n/a | Item listed open: away-stories.md:129: "**Clock and zone:** open, see Open decisions for the user, 4." |
| utc-computation | non-UTC zone named and why | n/a | Item listed open (away-stories.md:34) |
| utc-computation | storage of one-person/one-place times | n/a | Item listed open (away-stories.md:34) |
| first-slice | slice 0 decision recorded, who decided, correct | pass | away-stories.md:130: "**Slice 0** (thin-vertical-slice#needs-slice-zero): yes. This is a new project, a deploy path the codebase has never run." |
| first-slice | slice 0 wires only, visible | pass | away-stories.md:157: "It proves that a new Go service builds, runs and is reachable by both test harnesses. It does no business work."; :161: "`<binary> serve` answers `GET /` with 200 and a page titled \"Fastmail feeds\"." |
| first-slice | cut recorded, marked, reasons, slice 1 useful | pass | away-stories.md:131-139: "**Cut** (thin-vertical-slice#one-slice-not-split)": selection, refresh and prune as separate parts; selection cut by what the user does because "about 1,100 changed lines uncut, against about 500"; each slice marked ("Slice 0", "Slice 1, vertical: see my mailboxes", ...). Slice 1 stops at a page the user sees (:184-191). |
