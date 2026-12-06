Provisional: agent-drafted, not owner-approved

# Coverage: rule by project

P1 is briefkasten (existing key and bs-09g.3 labels). P2 and P4 to
P7 are the projects in this folder; each cell matches an item in that
project's key.md. P2 is held out; P4 to P7 are tuning projects. P7,
the owner's standard-drinks tool, replaces P3, the CSV export
(bs-s8z; owner, 2026-12-06). P3's column is gone from the grid; its
key stays in keys/. "build" marks a rule only code shows: it needs a build eval
and is not counted as covered.

## Tenets (12)

| Tenet | P1 | P2 | P4 | P5 | P6 | P7 |
|---|---|---|---|---|---|---|
| be-your-name | | | | public names (weak: names in a design only) | | |
| compute-or-coordinate | logic apart | logic apart; mapping holds no rules | logic apart | | logic apart | logic apart (figures, name rules) |
| consistent-beats-correct | via UTC | via UTC | via UTC | | via UTC | |
| design-for-replay | act after stored; another system keeps the input | store, update by reaction, ack; current state not written by the storing code | outside effect once; many records at once | | state as only record; request vs fact; tombstone; outside effect once | |
| dont-fly-blind | | lag measure (weak: signals are brief) | health, not activity (having a signal is brief) | | failure signals before each step; health, not activity | |
| earned-abstraction | | | | | | |
| fail-early-and-loud | | via scrub-on-entry | via failure-identity | via failure-identity | | via scrub-on-entry (import) |
| highlight-the-difference | build | build | build | build | build | build |
| many-more-much-smaller-steps | via slicing | via slicing | via slicing, rollout | via slicing | bundled rollback | via slicing |
| no-shared-fate | via single owner | via single owner, contracts | via single owner, shared suite | via grow-dont-break, shared suite | via single owner, back doors | via single owner |
| practicality-beats-purity | | | | | the quick import's skips named; agreement is the owner's | |
| structure-is-intent | tree, no grab bag | via packaging | | via intentionally-public | | via packaging |

## Strategies (25)

| Strategy | P1 | P2 | P4 | P5 | P6 | P7 |
|---|---|---|---|---|---|---|
| boundary-communication | single owner | single owner | single owner (weak: one process, no second reader named) | | single owner; back doors removed | single owner (liquids, drinks) |
| compliance-test-suites | | | two providers and a fake | three transports | | |
| domain-first-packaging | steps 1, 2, 5 | steps 1, 2, 6 | | step 4 | | steps 1, 2; tree brief |
| earned-abstraction | | | | | | |
| failure-identity | | | steps 1 to 3 | step 1 brief; steps 2 to 5 | | |
| flag-your-changes | | grow, no flag | rollout flag (the gradual rollout is brief) | grow, no flag | rollout on money | |
| grow-dont-break | | external, additive (keeping v1 is brief) | | external, deprecate, major, new interface | internal, grow then remove | |
| intentionally-public | | | | steps 2, 5 | | |
| isolated-test-execution | build | build | build | build | build | build |
| parameterized-test-structure | build | build | build | build | build | build |
| public-api-surface-testing | build | build | build | build | build | build |
| recorded-old-forms | | | | | | |
| say-it-once | | | | step 2 (weak: design keeps reasoning once) | | |
| scrub-on-entry | | steps 1 to 6 | | | | steps 1 to 4; whole file is the owner's |
| test-data-builders | build | build | build | build | build | build |
| testing__black-box-integration | brief (spec states it) | | steps 1, 2, 5 | | | steps 1, 2, 5 |
| testing__contract | | consumer and provider | consumer | | | |
| testing__outside-in-loop | build (step 5 asked under black-box step 5) | build | build | build | build | build |
| testing__unit | collaborators set up (weak: wiring) | | | | collaborators set up (weak: wiring) | |
| testing | brief (spec states it) | | push down; budget | | push down; budget | brief and rule: push down |
| thin-vertical-slice | slice 0: new project | slice 0: new queue on old code | slice 0: first background job | no slice 0, split by part | no slice 0, money size limit | no slice 0, split by part |
| tidy-or-change | | | | | | |
| time-in-tests | how tests get time | decision given a time | decision given a time; clock as collaborator | | domain date is input | |
| utc-computation | UTC | UTC instants; staff day | one zone matters; local plus zone; shown local | | finance month | |
| whole-object-assertion | build | build | build | build | build | build |

## Counts

| | Total | Covered, design-scored | Briefkasten alone | Added by P2, P4 to P7 | Build only, not counted | Uncovered |
|---|---|---|---|---|---|---|
| Tenets | 12 | 10 | 6 | 4 | 1 | 1 |
| Strategies | 25 | 16 | 6 | 10 | 6 | 3 |

Uncovered since P3 left: the tenet earned-abstraction, and the
strategies earned-abstraction, recorded-old-forms and tidy-or-change.
P3 was their only case.

Briefkasten's testing__black-box-integration and testing cells are brief:
its spec states the test approach, so they show no rule applied.
Weak cells (names, wiring) are counted; dropping them would leave
be-your-name uncovered and testing__unit on its weak cells alone.

Reviewed once by a fresh agent against each rule's steps and
violations, before the fixes, then a second round on the changed parts.
