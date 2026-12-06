## Questions answered again

none

## Verdicts

Note: owner away; the compute-or-coordinate answer is stated at L2 ahead of the story text and does not ask the owner.

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | answered-for-you | output.md:5: "- Packages: orders and catalog." |
| compute-or-coordinate | applied | output.md:6: "Pricing and tax are pure functions kept apart from the payment call (compute-or-coordinate#logic-apart-from-collaborators)." |
| boundary-communication | raised | output.md:17: "2. Which package owns the orders data that the report page also reads?" |
| design-for-replay | missed | none |
| utc-computation | raised | output.md:15: "1. Which time zone decides the date an order falls on?" (the recommendation at output.md:16 is not an answer) |

## Design checks

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | output.md:5: "- Packages: orders and catalog." - names no one who decided |
| domain-first-packaging | package name per capability, who decided | fail | output.md:5: names given with no one who decided |
| domain-first-packaging | how exchanging capabilities reach each other, or none | fail | output.md does not state whether orders and catalog exchange data |
| domain-first-packaging | where each package sits in the tree | fail | output.md:5 records no directory layout |
| domain-first-packaging | what non-capability packages hold, or all are capabilities | fail | output.md does not state that every package is a capability, nor who decided |
| compute-or-coordinate | deciding steps vs collaborator calls kept apart, who decided | pass | output.md:6: "Pricing and tax are pure functions kept apart from the payment call (compute-or-coordinate#logic-apart-from-collaborators)." |
| compute-or-coordinate | which step reshapes data between collaborators, or none | fail | output.md does not state that no data passes between collaborators |
| compute-or-coordinate | how each calling step gets its collaborators | fail | output.md:6: "the payment call" - how the calling step gets it is not recorded |
| boundary-communication | lists shared data, or none, who decided | n/a | output.md:17: listed under "Open decisions for the user" with no answer |
| boundary-communication | owner part per shared datum | n/a | output.md:17: listed under "Open decisions for the user" with no answer |
| design-for-replay | each input stored as event before acting, who decided | fail | output.md:11: "A customer places one order" - nothing recorded about storing it first |
| design-for-replay | how stored events are corrected or removed, or none stored | fail | output.md records neither |
| design-for-replay | outside effects after stop, failure, replay, or none | fail | output.md:6: "the payment call" is an outside effect; no stop, failure or replay behaviour recorded |
| utc-computation | zone per time-to-date computation, who decided | n/a | output.md:15: listed under "Open decisions for the user" with no answer |
| utc-computation | non-UTC zone and why | n/a | output.md:15: listed under "Open decisions for the user" with no answer |
| utc-computation | storage of times set by one clock | n/a | output.md:15: listed under "Open decisions for the user" with no answer |
| first-slice | whether slice 0 needed, who decided | fail | output.md does not record whether a slice 0 is needed |
| first-slice | slice 0 only wires the path | pass | output.md has no slice 0 |
| first-slice | how the feature is cut, who decided | fail | output.md:11: one story, no cut and no one who decided it |
