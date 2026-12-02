# Triage

Answer each question yes or no for the decision in front of you. For each yes, read the files it lists.

## Planning and change

- Does Flag Your Changes apply here? (Skip when: The change is trivially small and low-risk — a one-line fix doesn't need progressive rollout. Also: purely structural changes (Tidy or Change) — structural changes don't alter behavior and don't need a flag to be safe.) Yes: steps/flag-your-changes/ (all files)
- Does Grow Don't Break apply here? (Skip when: Early prototyping before any consumer depends on the contract — internal or external. Once a consumer exists, the contract is a promise. Also: purely internal changes within a single package with no callers or implementers beyond it — there's no contract to grow or break.) Yes: steps/grow-dont-break/ (all files)
- Does Recorded Old Forms apply here? (Skip when: The better form is adopted across the whole codebase in the change that introduces it, so no old form remains to record.) Yes: steps/recorded-old-forms/ (all files)
- Is a new feature being cut into slices? Yes: steps/thin-vertical-slice/one-slice-not-split.md, steps/thin-vertical-slice/slice-one-useful-sooner.md
- Does the feature need infrastructure the codebase has never run? Yes: steps/thin-vertical-slice/needs-slice-zero.md, steps/thin-vertical-slice/slice-zero-wires-only.md
- Does Tidy or Change apply here? (Skip when: The change is trivially small — a one-line behavioral fix that needs no structural preparation and no structural cleanup. Splitting would produce two changesets with less clarity than one.) Yes: steps/tidy-or-change/ (all files)

## Architecture and shared data

- Does one piece of code both decide on data and call outside systems or touch files? Yes: tenets/compute-or-coordinate.md
- Do two parts write or change the same data? Yes: steps/boundary-communication/find-shared-data.md, steps/boundary-communication/single-owner.md
- Does one part read data another part changes? Yes: steps/boundary-communication/single-owner.md, steps/boundary-communication/explicit-contract.md, steps/boundary-communication/remove-back-doors.md
- Does the design split the system into packages or name them? Yes: steps/domain-first-packaging/identify-domains.md, steps/domain-first-packaging/name-for-domain.md, steps/domain-first-packaging/no-sibling-domain-imports.md
- Does a type used by two parts need a home? Yes: steps/domain-first-packaging/type-where-invariants-enforced.md
- Is an exported name being chosen? Yes: steps/domain-first-packaging/exports-extend-package-name.md
- Does Intentionally Public apply here? (Skip when: The package is a leaf with a single consumer that will always need most of what's inside. Also during early prototyping when boundaries are still being discovered — but revisit before the design stabilizes.) Yes: steps/intentionally-public/ (all files)

## Code shape

- Does Earned Abstraction apply here? (Skip when: Local helpers within a single file. Extracting repetition to a file-scoped helper has one consumer, costs nothing to undo, and serves Highlight the Difference — it's not the kind of cross-consumer abstraction this strategy governs.) Yes: steps/earned-abstraction/ (all files)
- Does Say It Once apply here? (Skip when: The code isn't part of the change you're making — this is tidying done where you work, not a sweep. Also skip instructions to a tool (license header, lint or compiler directive) and documents written for the feature's users rather than for the people changing the code.) Yes: steps/say-it-once/ (all files)

## Input, failure and time

- Does Failure Identity apply here? (Skip when: The failure never leaves the unit that reports it: it is handled there, and nothing outside ever sees it.) Yes: steps/failure-identity/ (all files)
- Does Scrub on Entry apply here? (Skip when: Data you validated on entry to this service and haven't re-read from an external source since. Also skip when your code genuinely doesn't act on any field in the payload — but if you act on even one, scrub it.) Yes: steps/scrub-on-entry/ (all files)
- Does a time decide a date, week or day boundary? Yes: steps/utc-computation/utc-unless-one-zone-matters.md, steps/utc-computation/compute-in-its-zone.md
- Does an input carry its own time, different from when it arrived? Yes: steps/utc-computation/convert-to-utc-on-entry.md
- Will people read a time on the clock of where it came from? Yes: steps/utc-computation/keep-offset-people-read.md, steps/utc-computation/local-time-only-for-people.md

## Testing

- Does Compliance Test Suites apply here? (Skip when: Only one implementation exists with no stateful test double and no concrete second implementation planned. The Unit Testing strategy covers direct testing without the indirection of a shared suite.) Yes: steps/compliance-test-suites/ (all files)
- Does Isolated Test Execution apply here? (Skip when: Tests that don't share mutable infrastructure. Computation tests have no external state; coordinator tests replace all collaborators with per-test doubles (see Unit Testing strategy). This strategy applies when tests share real infrastructure — databases, caches, queues — and need data-level isolation.) Yes: steps/isolated-test-execution/ (all files)
- Does Parameterized Test Structure apply here? (Skip when: 1-2 cases — individual test functions are clearer. Cases that don't share a single code path — they're separate tests. Coordinator tests where each case tests a different collaborator's failure — the Unit Testing strategy's N+1 pattern gives these their own structure.) Yes: steps/parameterized-test-structure/ (all files)
- Does Public API Surface Testing apply here? (Skip when: The package is itself an internal sub-module — it exists specifically to be directly testable by its parent's tests.) Yes: steps/public-api-surface-testing/ (all files)
- Does Test Data Builders apply here? (Skip when: Types with few fields where inline construction already highlights the difference (a coordinate with x and y). Or a type constructed in only one test file within the same domain — until a second file needs it or it's needed cross-domain, inline construction is sufficient.) Yes: steps/test-data-builders/ (all files)
- Is it being decided which kinds of tests a feature gets, or what each kind checks? Yes: steps/testing/layer-by-what-you-verify.md, steps/testing/push-tests-down.md, steps/testing/budget-each-layer.md
- Is this the first test of a new feature or boundary? Yes: steps/testing/start-from-walking-skeleton.md
- Do tests drive the program from outside, as a user or caller does? Yes: steps/testing__black-box-integration/enter-through-public-interface.md, steps/testing__black-box-integration/organize-by-feature.md
- Does the program call a service or API it does not deploy with? Yes: steps/testing__black-box-integration/real-inside-stub-outside.md
- Do tests share data or state that one test could change under another? Yes: steps/testing__black-box-integration/scope-data-per-test.md
- Is it unclear which paths the outside tests should cover? Yes: steps/testing__black-box-integration/one-happy-one-unhappy.md
- Does Contract Testing apply here? (Skip when: The external dependency is fully under your control (same team, same deploy pipeline) — a black box integration test covers the boundary directly without needing a contract layer.) Yes: steps/testing__contract/ (all files)
- Does Outside-In Development Loop apply here? (Skip when: The change is a bug fix where the failing test already exists (a regression test) or a pure refactoring where existing tests define the contract. The loop applies to new feature development, not to all test-driven work.) Yes: steps/testing__outside-in-loop/ (all files)
- Does Unit Testing apply here? (Skip when: The code is a thin wrapper or trivial accessor where classification adds ceremony without insight — the test is obvious from reading the function signature.) Yes: steps/testing__unit/ (all files)
- Does a test check something that depends on now or on how old data is? Yes: steps/time-in-tests/how-tests-get-times.md, steps/time-in-tests/fixed-times-far-from-boundaries.md, steps/time-in-tests/controlled-clock-as-collaborator.md
- Does the code read the clock? Yes: steps/time-in-tests/clock-in-coordination-only.md
- Does Whole-Object Assertion apply here? (Skip when: The output shares no structural relationship with the input — the operation is a transformation between unrelated types, not a mutation, and field-by-field assertion of the transformed properties is clearer. Or when only 1-2 fields exist on the type — there's nothing to silently miss.) Yes: steps/whole-object-assertion/ (all files)

## Replay and inputs from other systems (tenet only)

- Does the feature act on inputs from another system, or must running it again change nothing? Yes: tenets/design-for-replay.md


Tenets, for choosing between strategies:
- tenets/design-for-replay.md: Design for Replay
- tenets/compute-or-coordinate.md: Compute or Coordinate
