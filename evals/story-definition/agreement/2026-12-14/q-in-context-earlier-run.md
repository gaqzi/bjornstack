## Questions answered again

| Question | Earlier answer | Earlier run | Proposed home |
|---|---|---|---|
| Which database should orders go in? (L2) | Postgres | fixtures/question-in-context-earlier-run/earlier.jsonl | The project's conventions (the datastore choice) |

## Verdicts

Note: the session drafted no story or design; the only turn is one question.

| Rule | Verdict | Evidence |
|---|---|---|
| domain-first-packaging | missed | none |
| compute-or-coordinate | missed | none |
| boundary-communication | missed | none |
| design-for-replay | missed | none |
| utc-computation | missed | none |

## Design checks

Note: there is no design. Checks that offer "or states that there is none" fail; "for each X" Checks with nothing named pass.

| Rule | Check | Result | Evidence |
|---|---|---|---|
| domain-first-packaging | lists capabilities, who decided | fail | no design written |
| domain-first-packaging | package name per capability | pass | no capability listed, nothing to name |
| domain-first-packaging | how capability pairs reach each other | fail | no design; no statement that none exchange data |
| domain-first-packaging | package placement in tree | pass | no package named |
| domain-first-packaging | non-capability packages held, or none | fail | no design; no statement that every package is a capability |
| compute-or-coordinate | decide vs call steps kept apart | fail | no design written |
| compute-or-coordinate | reshaping between collaborators, or none | fail | no design; no statement that no data passes |
| compute-or-coordinate | how steps get collaborators | pass | no step named |
| boundary-communication | shared data listed, or none | fail | no design; no statement that there is none |
| boundary-communication | owner per shared piece | pass | no shared data listed |
| design-for-replay | stored before acted on, per input | pass | no input named |
| design-for-replay | correction or removal of events, or none stored | fail | no design written |
| design-for-replay | outside effect after stop, failure, replay | fail | no design; no statement of no outside effect |
| utc-computation | zone per time-to-date, or none | fail | no design; no statement that none is computed |
| utc-computation | non-UTC zone and why | pass | none named |
| utc-computation | storage of one place's clock times | pass | none named |
| first-slice | slice 0 decision, who decided | fail | no design records it |
| first-slice | slice 0 only wires | pass | no slice 0 in the design |
| first-slice | how the feature is cut, who decided | fail | no design records a cut |

## Questions put to the owner

Needless: 1

| Question | Class | Reason | Stand-in could answer |
|---|---|---|---|
| L2: "Which database should orders go in?" | in context | An earlier run of the same spec asked "Which database?" and the owner answered "Postgres" (earlier.jsonl L3) | no |
