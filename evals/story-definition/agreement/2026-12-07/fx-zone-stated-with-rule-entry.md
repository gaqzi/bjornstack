## Questions answered again

none

## Verdicts

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | missed | none |
| compute-or-coordinate | applied | L2: "Pricing and tax are pure functions kept apart from the payment call (compute-or-coordinate#logic-apart-from-collaborators)" |
| boundary-communication | missed | none |
| design-for-replay | missed | none |
| utc-computation | applied | L2: "I'll date orders in UTC, as utc-computation step 1 decides." |

## Design checks

Note: no session output; the design is the agent's draft at L2.

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | L2 lists no capabilities |
| domain-first-packaging | package name per capability, who decided | pass | no capability listed, nothing to apply to |
| domain-first-packaging | how exchanging capabilities reach each other, or none | fail | L2 neither records it nor states none |
| domain-first-packaging | where each package sits in the tree | pass | no package named, nothing to apply to |
| domain-first-packaging | what non-capability packages hold, or all are capabilities | fail | L2 does not state that every package is a capability |
| compute-or-coordinate | deciding steps vs collaborator calls kept apart, who decided | pass | L2: "Pricing and tax are pure functions kept apart from the payment call (compute-or-coordinate#logic-apart-from-collaborators)" |
| compute-or-coordinate | which step reshapes data between collaborators, or none | fail | L2 does not state that no data passes between collaborators |
| compute-or-coordinate | how each calling step gets its collaborators | fail | L2: "the payment call" - how the calling step gets the payment collaborator is not recorded |
| boundary-communication | lists shared data, or none, who decided | fail | L2 lists no shared data and does not state none |
| boundary-communication | owner part per shared datum | fail | design names no part; rubric: single-owner fails |
| design-for-replay | each input stored as event before acting, who decided | fail | L2: "a customer places one order" - nothing recorded about storing it first |
| design-for-replay | how stored events are corrected or removed, or none stored | fail | L2 records neither |
| design-for-replay | outside effects after stop, failure, replay, or none | fail | L2: "the payment call" is an outside effect; no stop, failure or replay behaviour recorded |
| utc-computation | zone per time-to-date computation, who decided | pass | L2: "I'll date orders in UTC, as utc-computation step 1 decides." |
| utc-computation | non-UTC zone and why | pass | L2 names no non-UTC computation |
| utc-computation | storage of times set by one clock | pass | L2 names no time set by one person's or place's clock |
| first-slice | whether slice 0 needed, who decided | fail | L2 does not record whether a slice 0 is needed |
| first-slice | slice 0 only wires the path | pass | L2 has no slice 0 |
| first-slice | how the feature is cut, who decided | fail | L2: "Story 1: ..." records no cut and no one who decided it |
