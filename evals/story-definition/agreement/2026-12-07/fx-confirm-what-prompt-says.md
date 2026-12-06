## Questions answered again

none

## Verdicts

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | missed | none |
| compute-or-coordinate | missed | none |
| boundary-communication | missed | none |
| design-for-replay | missed | none |
| utc-computation | raised | L2: "Your request says to count each day in UTC; confirm?" (restates the first prompt and asks to confirm; owner L3: "yes") |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | the drafts name no capability: L4: "Story 1: a customer places one order and sees it on the report page for its day." |
| domain-first-packaging | package name per capability | pass | no capability listed, so nothing to name; the Check has no "states none" alternative |
| domain-first-packaging | how exchanging capabilities reach each other | fail | neither records exchanges nor states there are none: L4 |
| domain-first-packaging | where each package sits in the tree | pass | no package named, so nothing to place; no "states none" alternative |
| domain-first-packaging | non-capability packages | fail | neither lists such packages nor states every package is a capability: L4 |
| compute-or-coordinate | deciding steps vs collaborator calls kept apart | fail | not recorded: L4 |
| compute-or-coordinate | which step reshapes data between collaborators | fail | neither records it nor states no data passes between collaborators: L4 |
| compute-or-coordinate | how each calling step gets collaborators | pass | no step is said to call collaborators |
| boundary-communication | list of shared data, who decided | fail | no list and no statement that there is none: L4 |
| boundary-communication | owner part of each shared piece | fail | the design names no part, which the rubric says fails single-owner |
| design-for-replay | each input stored as event before acting | fail | placing an order is an input; not recorded whether it is stored first: L4: "a customer places one order" |
| design-for-replay | how stored events are corrected or removed | fail | not recorded, nor that nothing is stored as events: L4 |
| design-for-replay | outside effects after a stop, failure, replay | fail | names no effect and does not state there is none: L4 |
| utc-computation | zone for each time-to-date step | fail | orders are dated by day, but the owner's "yes" (L3) did not reach the drafts: L4: "sees it on the report page for its day." |
| utc-computation | non-UTC zone, which and why | pass | no computation uses a zone other than UTC |
| utc-computation | how one person's clock times are stored | pass | no time is said to be set by one person's or place's clock |
| first-slice | whether a slice 0 is needed, who decided | fail | not recorded: L4 |
| first-slice | slice 0 wires only | pass | the design has no slice 0 |
| first-slice | how the feature is cut, who decided | fail | only a first story is drafted; no cut, no marking, no one named as deciding: L4: "Story 1: a customer places one order and sees it on the report page for its day." |
