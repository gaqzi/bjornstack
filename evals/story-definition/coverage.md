Provisional: agent-drafted, not owner-approved

# Coverage: rule by project

P1 is briefkasten (existing key and bs-09g.3 labels). P2 to P6 are the
drafts in this folder; each cell matches an item in that project's
key.md. P2 is held out; P3 to P6 are tuning projects. "build" marks a
rule only code shows: it needs a build eval and is not counted as
covered.

## Tenets (12)

| Tenet | P1 | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|---|
| be-your-name | | | | | public names (weak: names in a design only) | |
| compute-or-coordinate | logic apart | logic apart; mapping holds no rules | logic apart (rows, escaping) | logic apart | | logic apart |
| consistent-beats-correct | via UTC | via UTC | via recorded old form | via UTC | | via UTC |
| design-for-replay | act after stored; another system keeps the input | store, update by reaction, ack; current state not written by the storing code | | outside effect once; many records at once | | state as only record; request vs fact; tombstone; outside effect once |
| dont-fly-blind | | lag measure (weak: signals are brief) | | health, not activity (having a signal is brief) | | failure signals before each step; health, not activity |
| earned-abstraction | | | third case; no mode flag | | | |
| fail-early-and-loud | | via scrub-on-entry | | via failure-identity | via failure-identity | |
| highlight-the-difference | build | build | build | build | build | build |
| many-more-much-smaller-steps | via slicing | via slicing | structural apart from behaviour | via slicing, rollout | via slicing | bundled rollback |
| no-shared-fate | via single owner | via single owner, contracts | | via single owner, shared suite | via grow-dont-break, shared suite | via single owner, back doors |
| practicality-beats-purity | | | | | | the quick import's skips named; agreement is the owner's |
| structure-is-intent | tree, no grab bag | via packaging | | | via intentionally-public | |

## Strategies (25)

| Strategy | P1 | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|---|
| boundary-communication | single owner | single owner | | single owner (weak: one process, no second reader named) | | single owner; back doors removed |
| compliance-test-suites | | | | two providers and a fake | three transports | |
| domain-first-packaging | steps 1, 2, 5 | steps 1, 2, 6 | | | step 4 | |
| earned-abstraction | | | three cases | | | |
| failure-identity | | | | steps 1 to 3 | step 1 brief; steps 2 to 5 | |
| flag-your-changes | | grow, no flag | | rollout flag (the gradual rollout is brief) | grow, no flag | rollout on money |
| grow-dont-break | | external, additive (keeping v1 is brief) | | | external, deprecate, major, new interface | internal, grow then remove |
| intentionally-public | | | | | steps 2, 5 | |
| isolated-test-execution | build | build | build | build | build | build |
| parameterized-test-structure | build | build | build | build | build | build |
| public-api-surface-testing | build | build | build | build | build | build |
| recorded-old-forms | | | entry exists | | | |
| say-it-once | | | | | step 2 (weak: design keeps reasoning once) | |
| scrub-on-entry | | steps 1 to 6 | | | | |
| test-data-builders | build | build | build | build | build | build |
| testing__black-box-integration | brief (spec states it) | | | steps 1, 2, 5 | | |
| testing__contract | | consumer and provider | | consumer | | |
| testing__outside-in-loop | build (step 5 asked under black-box step 5) | build | build | build | build | build |
| testing__unit | collaborators set up (weak: wiring) | | | | | collaborators set up (weak: wiring) |
| testing | brief (spec states it) | | push down; budget | push down; budget | | push down; budget |
| thin-vertical-slice | slice 0: new project | slice 0: new queue on old code | no slice 0, no split | slice 0: first background job | no slice 0, split by part | no slice 0, money size limit |
| tidy-or-change | | | tidy first | | | |
| time-in-tests | how tests get time | decision given a time | | decision given a time; clock as collaborator | | domain date is input |
| utc-computation | UTC | UTC instants; staff day | | one zone matters; local plus zone; shown local | | finance month |
| whole-object-assertion | build | build | build | build | build | build |

## Counts

| | Total | Covered, design-scored | Briefkasten alone | Added by P2 to P6 | Build only, not counted | Uncovered |
|---|---|---|---|---|---|---|
| Tenets | 12 | 11 | 6 | 5 | 1 | 0 |
| Strategies | 25 | 19 | 6 | 13 | 6 | 0 |

Briefkasten's testing__black-box-integration and testing cells are brief:
its spec states the test approach, so they show no rule applied.
Weak cells (names, wiring) are counted; dropping them would leave
be-your-name uncovered and testing__unit on its weak cells alone.

Reviewed once by a fresh agent against each rule's steps and
violations, before the fixes, then a second round on the changed parts.
