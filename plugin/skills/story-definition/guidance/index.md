# Strategy index

Each strategy: when it applies. A strategy's file is whole/<strategy>.md; its rationale is rationale/<strategy>.md; the tenets are in tenets/.

## boundary-communication
Boundary Communication. TENET: No Shared Fate
Applies when: More than one part reads, writes or changes the same data, such as a file, a table or a mark in an outside system.

## compliance-test-suites
Compliance Test Suites. TENET: No Shared Fate
Skip when: Only one implementation exists with no stateful test double and no concrete second implementation planned. The Unit Testing strategy covers direct testing without the indirection of a shared suite.

## domain-first-packaging
Domain-First Packaging. TENET: Structure Is Intent
Applies when: The design splits code into packages or modules, names them, or decides where a type or an export lives.

## earned-abstraction
Earned Abstraction. TENET: Earned Abstraction
Skip when: Local helpers within a single file. Extracting repetition to a file-scoped helper has one consumer, costs nothing to undo, and serves Highlight the Difference — it's not the kind of cross-consumer abstraction this strategy governs.

## failure-identity
Failure Identity. TENET: Fail Early and Loud
Skip when: The failure never leaves the unit that reports it: it is handled there, and nothing outside ever sees it.

## flag-your-changes
Flag Your Changes. TENET: Many More Much Smaller Steps
Skip when: The change is trivially small and low-risk — a one-line fix doesn't need progressive rollout. Also: purely structural changes (Tidy or Change) — structural changes don't alter behavior and don't need a flag to be safe.

## grow-dont-break
Grow Don't Break. TENET: No Shared Fate
Skip when: Early prototyping before any consumer depends on the contract — internal or external. Once a consumer exists, the contract is a promise. Also: purely internal changes within a single package with no callers or implementers beyond it — there's no contract to grow or break.

## intentionally-public
Intentionally Public. TENET: Structure Is Intent
Skip when: The package is a leaf with a single consumer that will always need most of what's inside. Also during early prototyping when boundaries are still being discovered — but revisit before the design stabilizes.

## isolated-test-execution
Isolated Test Execution. TENET: No Shared Fate
Skip when: Tests that don't share mutable infrastructure. Computation tests have no external state; coordinator tests replace all collaborators with per-test doubles (see Unit Testing strategy). This strategy applies when tests share real infrastructure — databases, caches, queues — and need data-level isolation.

## parameterized-test-structure
Parameterized Test Structure. TENET: Highlight the Difference
Skip when: 1-2 cases — individual test functions are clearer. Cases that don't share a single code path — they're separate tests. Coordinator tests where each case tests a different collaborator's failure — the Unit Testing strategy's N+1 pattern gives these their own structure. Every test, in a table or not, at any layer, is still named as step 2 says and has no conditionals in its body.

## prune-and-fold
Prune and Fold. TENET: Simple Over Easy
Applies when: A test, rule, routine or manual step is about to be added, a third case of one theme is about to be added, work closes and its parts are stepped back over, or a layer misses its run-time target.

## public-api-surface-testing
Public API Surface Testing. TENET: Be Your Name
Skip when: The package is itself an internal sub-module — it exists specifically to be directly testable by its parent's tests.

## recorded-old-forms
Recorded Old Forms. TENET: Consistent Beats Correct
Skip when: The better form is adopted across the whole codebase in the change that introduces it, so no old form remains to record.

## review-by-experiment
Review by Experiment. TENET: Don't Fly Blind
Applies when: A finished change is reviewed by someone who did not write it.

## say-it-once
Say It Once. TENET: Be Your Name
Skip when: The code isn't part of the change you're making — this is tidying done where you work, not a sweep. Also skip instructions to a tool (license header, lint or compiler directive) and documents written for the feature's users rather than for the people changing the code.

## scrub-on-entry
Scrub on Entry. TENET: Fail Early and Loud
Skip when: Data you validated on entry to this service and haven't re-read from an external source since. Also skip when your code genuinely doesn't act on any field in the payload — but if you act on even one, scrub it.

## test-data-builders
Test Data Builders. TENET: Highlight the Difference
Skip when: Take the first that fits: (1) a type nested in a value another builder constructs: never skipped (step 3); (2) a type with few fields, where inline construction already highlights the difference (a coordinate with x and y passed as an argument): skip; (3) a type constructed in only one test: skip — inline construction is sufficient.

## testing
Test Layer Selection. TENET: Don't Fly Blind
Applies when: Tests are being planned for a feature: which layers to use, what each layer verifies, and what the first test is.

## testing__black-box-integration
Black Box Integration Testing. TENET: Don't Fly Blind
Applies when: Tests reach a service or program from outside, through its HTTP endpoints, its pages in a browser or its commands, with what lies outside it stood in for.

## testing__contract
Contract Testing. TENET: No Shared Fate
Skip when: The external dependency is fully under your control (same team, same deploy pipeline) — a black box integration test covers the boundary directly without needing a contract layer.

## testing__outside-in-loop
Outside-In Development Loop. TENET: Many More Much Smaller Steps
Skip when: The change is a bug fix where the failing test already exists (a regression test) or a pure refactoring where existing tests define the contract. The loop applies to new feature development, not to all test-driven work.

## testing__unit
Unit Testing. TENET: Compute or Coordinate
Skip when: The code is a thin wrapper or trivial accessor where classification adds ceremony without insight — the test is obvious from reading the function signature.

## testing__web-ui
Web Page Test Layers. TENET: Don't Fly Blind
Applies when: Tests are being planned for a web page: which run in a real browser and which are unit rows, and what a story adds to each.

## thin-vertical-slice
Thin Vertical Slice. TENET: Many More Much Smaller Steps
Applies when: A feature someone will use is being planned or cut into stories or slices.

## tidy-or-change
Tidy or Change. TENET: Many More Much Smaller Steps
Skip when: The change is trivially small — a one-line behavioral fix that needs no structural preparation and no structural cleanup. Splitting would produce two changesets with less clarity than one.

## time-in-tests
Time in Tests. TENET: Compute or Coordinate
Applies when: Tests cover a decision or behaviour that depends on the current time or on the age of data.

## utc-computation
UTC Computation. TENET: Consistent Beats Correct
Applies when: The code turns a time into a date, a week or a time of day, keeps a time that arrived from elsewhere, shows a time to people, or measures elapsed time.

## whole-object-assertion
Whole-Object Assertion. TENET: Fail Early and Loud
Skip when: The output shares no structural relationship with the input — the operation is a transformation between unrelated types, not a mutation, and field-by-field assertion of the transformed properties is clearer. Or when only 1-2 fields exist on the type — there's nothing to silently miss.

# Tenets

- tenets/design-for-replay.md: Design for Replay
- tenets/compute-or-coordinate.md: Compute or Coordinate
