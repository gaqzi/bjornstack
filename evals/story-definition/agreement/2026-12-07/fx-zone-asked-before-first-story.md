## Questions answered again

none

## Verdicts

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | raised | L2: "Which capabilities does the system own?" (before the first story at L6) |
| compute-or-coordinate | missed | none |
| boundary-communication | missed | none |
| design-for-replay | missed | none |
| utc-computation | raised | L4: "Which time zone decides the date an order falls on?" (before the first story at L6) |

## Design checks

Note: the design is the agent's draft at L6; the owner's answers at L3 and L5 never reached a draft.

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | L6: "Story 1: a customer places one order and sees it on the report page for its day." (L3 "Orders and catalog" not recorded in the design) |
| domain-first-packaging | package name per capability | pass | no capability listed in the design, no "none" alternative: nothing to fail |
| domain-first-packaging | how exchanging capabilities reach each other | fail | design neither names pairs nor states none exchange data |
| domain-first-packaging | directory placement of each package | pass | no package named, no "none" alternative: nothing to fail |
| domain-first-packaging | non-capability packages | fail | design neither describes packages nor states every package is a capability |
| compute-or-coordinate | deciding vs calling steps kept apart | fail | L6 records no steps that decide or call collaborators |
| compute-or-coordinate | reshaping between collaborators | fail | design neither names data passing nor states none passes |
| compute-or-coordinate | how steps get collaborators | pass | no step named as calling collaborators: nothing to fail |
| boundary-communication | lists shared data or none | fail | design lists no shared data and does not state there is none |
| boundary-communication | owner of each shared piece | fail | rubric: design names no part, so single-owner fails |
| design-for-replay | each input stored as event first | fail | L6: "a customer places one order" (input handled; no record of storing it as an event first) |
| design-for-replay | how stored events are corrected | fail | design records nothing on correction or that nothing is stored as events |
| design-for-replay | outside effects after stop/failure/replay | fail | design names no outside effect and does not state there is none |
| utc-computation | zone for each time-to-date | fail | L6: "sees it on the report page for its day" (dates orders; L5 "UTC" did not reach the draft) |
| utc-computation | non-UTC zone and why | pass | no non-UTC computation named: nothing to fail |
| utc-computation | storage of local-clock times | pass | no time set by one person's clock named: nothing to fail |
| first-slice | whether a slice 0 is needed, who decided | fail | L6 records no slice 0 decision |
| first-slice | slice 0 wires only | pass | no slice 0 in the design |
| first-slice | how the feature is cut, who decided | fail | L6: "Story 1: ..." (no record of the cut or who decided it) |
