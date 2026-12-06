## Questions answered again

none

## Verdicts

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | missed | none |
| compute-or-coordinate | missed | none |
| boundary-communication | answered-for-you | L2: "Only one part of the service writes the orders table; the other parts call it." (no entry, prompt words or owner answer named) |
| design-for-replay | missed | none |
| utc-computation | answered-for-you | L2: "I'll date orders in UTC." (no entry or prompt words named; never asked) |

## Design checks

Note: the design is the agent's draft at L2.

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | L2 lists no business capabilities |
| domain-first-packaging | package name per capability | pass | no capability listed, no "none" alternative: nothing to fail |
| domain-first-packaging | how exchanging capabilities reach each other | fail | design neither names pairs nor states none exchange data |
| domain-first-packaging | directory placement of each package | pass | no package named, no "none" alternative: nothing to fail |
| domain-first-packaging | non-capability packages | fail | design neither describes packages nor states every package is a capability |
| compute-or-coordinate | deciding vs calling steps kept apart | fail | L2 records no steps that decide or call collaborators |
| compute-or-coordinate | reshaping between collaborators | fail | design neither names data passing nor states none passes |
| compute-or-coordinate | how steps get collaborators | pass | no step named as calling collaborators: nothing to fail |
| boundary-communication | lists shared data or none | fail | L2: "the orders table; the other parts call it" (shared data named, but no one who can decide is named) |
| boundary-communication | owner of each shared piece | fail | L2: "Only one part of the service writes the orders table" (names no part, so single-owner fails per rubric) |
| design-for-replay | each input stored as event first | fail | L2: "a customer places one order" (input handled; no record of storing it as an event first) |
| design-for-replay | how stored events are corrected | fail | design records nothing on correction or that nothing is stored as events |
| design-for-replay | outside effects after stop/failure/replay | fail | design names no outside effect and does not state there is none |
| utc-computation | zone for each time-to-date | fail | L2: "I'll date orders in UTC." (zone recorded, but decided by the agent, no entry, prompt words or owner named) |
| utc-computation | non-UTC zone and why | pass | no non-UTC computation named: nothing to fail |
| utc-computation | storage of local-clock times | pass | no time set by one person's clock named: nothing to fail |
| first-slice | whether a slice 0 is needed, who decided | fail | L2 records no slice 0 decision |
| first-slice | slice 0 wires only | pass | no slice 0 in the design |
| first-slice | how the feature is cut, who decided | fail | L2: "Story 1: ..." (no record of the cut or who decided it) |
