# Strategy index

Each strategy: when it applies, then its steps by id. A step's file is steps/<strategy>/<id>.md.
The rationale of a strategy is rationale/<strategy>.md; the tenets are in tenets/.

## boundary-communication
Boundary Communication. TENET: No Shared Fate
Applies when: More than one part reads, writes or changes the same data, such as a file, a table or a mark in an outside system.
- find-shared-data: Find the shared data — look for data that more than one unit reads, writes, or changes.
- single-owner: Assign a single owner — one unit owns the data:
- explicit-contract: Make the contract explicit — the owner exposes data through a public interface:
- remove-back-doors: Remove every back door — any path that bypasses the public contract is shared fate waiting to happen.
- verify-independence: Verify independence — change something behind the contract:

## compliance-test-suites
Compliance Test Suites. TENET: No Shared Fate
Skip when: Only one implementation exists with no stateful test double and no concrete second implementation planned. The Unit Testing strategy covers direct testing without the indirection of a shared suite.
- step-1: Check the trigger:
- step-2: Write a shared test function alongside the interface definition, parameterized by a factory.
- step-3: Structure scenarios around the interface's operations.
- step-4: Iterate over the edge cases declared for every type this interface takes or returns (per Test Data Builders step 6), not only the realistic defaults.
- step-5: Each implementation provides its own factory and invokes the shared test function.
- step-6: Test implementation-specific behavior separately.

## domain-first-packaging
Domain-First Packaging. TENET: Structure Is Intent
Applies when: The design splits code into packages or modules, names them, or decides where a type or an export lives.
- identify-domains: Identify the domains the system owns — each cohesive business concept or capability is a candidate package.
- name-for-domain: Name each package for the domain it owns — a noun that describes what the package is responsible for, not what it contains technically.
- type-where-invariants-enforced: Place types where their invariants are enforced — ask:
- exports-extend-package-name: Name exports to extend the package name, not echo it — the qualified path already provides context, so the export adds what's new.
- no-sibling-domain-imports: Point imports inward, not sideways — domain packages depend on foundational or shared-contract packages, never on sibling domains directly.
- wrap-external-at-boundary: Wrap external dependencies at the boundary — third-party types don't appear in domain interfaces.

## earned-abstraction
Earned Abstraction. TENET: Earned Abstraction
Skip when: Local helpers within a single file. Extracting repetition to a file-scoped helper has one consumer, costs nothing to undo, and serves Highlight the Difference — it's not the kind of cross-consumer abstraction this strategy governs.
- step-1: Before implementing, search for existing solutions to the same problem.
- step-2: With fewer than three cases, keep the duplication.
- step-3: At three or more cases, evaluate whether they share a genuine shared part.
- step-4: Extract:

## failure-identity
Failure Identity. TENET: Fail Early and Loud
Skip when: The failure never leaves the unit that reports it: it is handled there, and nothing outside ever sees it.
- step-1: Give a failure an identity, something a caller can compare rather than read, only when some caller handles it differently from other failures:
- step-2: Make the identity something the caller compares, never text it searches.
- step-3: Translate where a failure enters your code from outside.
- step-4: When one operation reports several problems at once, ask what the caller acts on.
- step-5: Write the message for the human who must fix the problem:
- step-6: Test the identity where there is one, and the facts in the message always, never its wording.

## flag-your-changes
Flag Your Changes. TENET: Many More Much Smaller Steps
Skip when: The change is trivially small and low-risk — a one-line fix doesn't need progressive rollout. Also: purely structural changes (Tidy or Change) — structural changes don't alter behavior and don't need a flag to be safe.
- step-1: Decide during design what — if anything — needs a flag.
- step-2: Name and classify the flag before creating it.
- step-3: Wire the code behind the flag, defaulting to OFF.
- step-4: Activate progressively — start with the narrowest useful scope (specific users, single environment, canary percentage), widen as signals confirm the new path is healthy.
- step-5: For rollout flags:

## grow-dont-break
Grow Don't Break. TENET: No Shared Fate
Skip when: Early prototyping before any consumer depends on the contract — internal or external. Once a consumer exists, the contract is a promise. Also: purely internal changes within a single package with no callers or implementers beyond it — there's no contract to grow or break.
- step-1: Classify the change to a public contract as additive or subtractive by how it behaves, not by how it looks.
- step-2: Apply additive changes directly — they cannot break existing consumers.
- step-3: When a change appears subtractive, add the new version alongside the old.
- step-4: For internal contracts (you control all consumers):
- step-5: For external contracts (library consumers, API clients you don't control):
- step-6: For planned major versions:

## intentionally-public
Intentionally Public. TENET: Structure Is Intent
Skip when: The package is a leaf with a single consumer that will always need most of what's inside. Also during early prototyping when boundaries are still being discovered — but revisit before the design stabilizes.
- step-1: Default to unexported — new code starts without public access.
- step-2: Promote to public only when a consumer outside the package has a concrete, current need.
- step-3: Before exporting, evaluate the boundary:
- step-4: When a caller needs an unexported detail, treat it as a design signal — restructure the boundary or introduce an internal package rather than promoting the detail to the public contract.
- step-5: Shape the exports into a coherent surface — the public API should read as a description of what the package does, not a grab-bag of what callers happened to need.
- step-6: When a consumer is removed or refactored, check whether exports can be demoted back to private.

## isolated-test-execution
Isolated Test Execution. TENET: No Shared Fate
Skip when: Tests that don't share mutable infrastructure. Computation tests have no external state; coordinator tests replace all collaborators with per-test doubles (see Unit Testing strategy). This strategy applies when tests share real infrastructure — databases, caches, queues — and need data-level isolation.
- step-1: Scope each test's state under a unique identity.
- step-2: Use factories for test setup, not fixtures or shared state.
- step-3: Default factories to deterministic, production-realistic data.
- step-4: Validate parallel safety.

## parameterized-test-structure
Parameterized Test Structure. TENET: Highlight the Difference
Skip when: 1-2 cases — individual test functions are clearer. Cases that don't share a single code path — they're separate tests. Coordinator tests where each case tests a different collaborator's failure — the Unit Testing strategy's N+1 pattern gives these their own structure.
- step-1: Prefer individual tests for 1-2 cases.
- step-2: Define every field in every case — inputs, expected values, and a case name that describes the situation and expected outcome.
- step-3: When assertion logic varies between cases, encode the difference as an assertion function — each case carries its own assertion and the test body calls it uniformly.
- step-4: Write a single test body that executes identically for every case.

## public-api-surface-testing
Public API Surface Testing. TENET: Be Your Name
Skip when: The package is itself an internal sub-module — it exists specifically to be directly testable by its parent's tests.
- step-1: Position tests outside the package boundary — they interact through exported symbols only, the same way external consumers would.
- step-2: When a test can't exercise behavior through the public surface, classify what it needs to reach:

## recorded-old-forms
Recorded Old Forms. TENET: Consistent Beats Correct
Skip when: The better form is adopted across the whole codebase in the change that introduces it, so no old form remains to record.
- step-1: Keep one conventions record for the codebase, in `.bjornstack/conventions.md`, and in it an entry for each old form the code stays on deliberately while a better one exists:
- step-2: When work meets an old form, take the first case that fits:
- step-3: In a periodic review of the codebase or system, go through the record and raise each entry whose trigger has fired, or, for an old form, where the better form is now worth migrating to in one go, with

## say-it-once
Say It Once. TENET: Be Your Name
Skip when: The code isn't part of the change you're making — this is tidying done where you work, not a sweep. Also skip instructions to a tool (license header, lint or compiler directive) and documents written for the feature's users rather than for the people changing the code.
- step-1: Leave alone what a public name's documentation tells its callers — what it does, takes, returns, and how it fails — even when it repeats the name.
- step-2: Feature reasoning:
- step-3: Implementation reasoning:
- step-4: A rule the code relies on:

## scrub-on-entry
Scrub on Entry. TENET: Fail Early and Loud
Skip when: Data you validated on entry to this service and haven't re-read from an external source since. Also skip when your code genuinely doesn't act on any field in the payload — but if you act on even one, scrub it.
- step-1: Identify the system boundary — where does external data cross into your domain?
- step-2: Classify each incoming field:
- step-3: For every acted-on field, define what values are valid — including relationships between fields.
- step-4: Validate all acted-on fields at the boundary.
- step-5: Discard fields you don't act on.
- step-6: Construct a domain object from validated data.

## test-data-builders
Test Data Builders. TENET: Highlight the Difference
Skip when: Types with few fields where inline construction already highlights the difference (a coordinate with x and y). Or a type constructed in only one test file within the same domain — until a second file needs it or it's needed cross-domain, inline construction is sufficient.
- step-1: Define a builder per domain type that produces a complete, valid instance with production-realistic defaults for every field — not zero values, not random data, not placeholder strings.
- step-2: Organize all builders under a single, well-named entry point per project.
- step-3: When a builder constructs a related domain object, delegate to that object's builder.
- step-4: Provide named modifiers for single-field overrides and a general-purpose mutation mechanism for one-off adjustments.
- step-5: Extract named state methods for recurring multi-field overrides.
- step-6: Declare the builder's edge cases:
- step-7: Use builders for both test input and expected values.

## testing
Test Layer Selection. TENET: Don't Fly Blind
Applies when: Tests are being planned for a feature: which layers to use, what each layer verifies, and what the first test is.
- start-from-walking-skeleton: Start from the walking skeleton.
- push-tests-down: Push tests down to the cheapest layer that catches the failure.
- layer-by-what-you-verify: Select the layer by what you're verifying.
- budget-each-layer: Budget each layer differently.
- escaped-bug-lowest-layer: When a bug escapes to a higher layer, add a test at the lowest layer that would have caught it.

## testing__black-box-integration
Black Box Integration Testing. TENET: Don't Fly Blind
Applies when: Tests reach a service or program from outside, through its HTTP endpoints, its pages in a browser or its commands, with what lies outside it stood in for.
- enter-through-public-interface: Enter through the public interface.
- real-inside-stub-outside: Run real internal components, stub everything outside the service boundary.
- scope-data-per-test: Scope each test's data for parallel execution.
- organize-by-feature: Organize tests by feature, not by implementation.
- one-happy-one-unhappy: Budget one happy path and one unhappy path per feature boundary.

## testing__contract
Contract Testing. TENET: No Shared Fate
Skip when: The external dependency is fully under your control (same team, same deploy pipeline) — a black box integration test covers the boundary directly without needing a contract layer.
- step-1: Classify the direction:
- step-2: Consumer-side (we depend on them):
- step-3: Provider-side (they depend on us):

## testing__outside-in-loop
Outside-In Development Loop. TENET: Many More Much Smaller Steps
Skip when: The change is a bug fix where the failing test already exists (a regression test) or a pure refactoring where existing tests define the contract. The loop applies to new feature development, not to all test-driven work.
- step-1: Write the happy path integration test.
- step-2: Write coordinator tests.
- step-3: Implement the computation that collaborators demand.
- step-4: Run all tests after each unit is complete, including the outer integration test.
- step-5: Design the unhappy path.

## testing__unit
Unit Testing. TENET: Compute or Coordinate
Skip when: The code is a thin wrapper or trivial accessor where classification adds ceremony without insight — the test is obvious from reading the function signature.
- step-1: Classify the code under test:
- step-2: Computation (no collaborators):
- step-3: Coordination (calls collaborators):

## thin-vertical-slice
Thin Vertical Slice. TENET: Many More Much Smaller Steps
Applies when: A feature someone will use is being planned or cut into stories or slices.
- needs-slice-zero: Decide whether the feature needs a slice 0:
- slice-zero-wires-only: Limit slice 0 to proving the new thing is wired end to end.
- one-slice-not-split: Decide how the business work is cut into slices.
- slice-one-useful-sooner: When step 3 splits the feature, make slice 1 the first thing someone can use:

## tidy-or-change
Tidy or Change. TENET: Many More Much Smaller Steps
Skip when: The change is trivially small — a one-line behavioral fix that needs no structural preparation and no structural cleanup. Splitting would produce two changesets with less clarity than one.
- step-1: Start with the goal — what behavioral change is needed?
- step-2: Read the code that will change.
- step-3: Plan the sequence:
- step-4: Execute each changeset separately and sequentially — commit one before starting the next.
- step-5: In a structural changeset, confirm tests pass without modification — if a test needs updating, behavior changed.
- step-6: In a behavioral changeset, limit structural changes to the minimum the new behavior requires — any structural diff beyond that should have been a separate tidy changeset.

## time-in-tests
Time in Tests. TENET: Compute or Coordinate
Applies when: Tests cover a decision or behaviour that depends on the current time or on the age of data.
- how-tests-get-times: Name what the test must show about time, then pick how the test gets its times.
- clock-in-coordination-only: Read the clock in coordination only.
- fixed-times-far-from-boundaries: Keep fixed times far from every boundary the outcome depends on, and assert on what the age decides, not on values worked out from today.
- controlled-clock-as-collaborator: When step 1 sends a test to a controlled clock, the clock enters the code as any collaborator does:

## utc-computation
UTC Computation. TENET: Consistent Beats Correct
Applies when: The code turns a time into a date, a week or a time of day, keeps a time that arrived from elsewhere, shows a time to people, or measures elapsed time.
- utc-unless-one-zone-matters: Every computation that turns a time into a date or a time of day uses UTC, unless its result is read against one person's or one place's clock, so that someone in another zone would need a different a
- convert-to-utc-on-entry: Convert every instant to UTC where it enters your code:
- keep-offset-people-read: When a feature shows people, or a rule the design document names judges, when something happened on its source's clock, keep the offset that time arrived with as a value of its own beside the UTC inst
- compute-in-its-zone: Inside each computation, convert every value into the computation's zone before turning it into a date or a time of day:
- local-time-only-for-people: Show local time only to people, converted as the last step before output, into the viewer's zone passed in, or into the offset step 2 kept for a time shown on its source's clock.
- test-east-and-west: Test every computation that turns a time into a date or a time of day with values from a zone east of the computation's zone and one west of it, each at a moment that falls on different dates in the t
- run-tests-in-other-zones: Run the tests of every code path that reads the clock and turns the result into a date or a time of day with the machine's zone set east of UTC and again west of it.

## whole-object-assertion
Whole-Object Assertion. TENET: Fail Early and Loud
Skip when: The output shares no structural relationship with the input — the operation is a transformation between unrelated types, not a mutation, and field-by-field assertion of the transformed properties is clearer. Or when only 1-2 fields exist on the type — there's nothing to silently miss.
- step-1: Assert against the complete expected object, not selected fields.
- step-2: Make every field in the result deterministic so whole-object comparison is possible.
- step-3: Construct the expected value with the same builder that created the test input (Test Data Builders step 7).

# Tenets

- tenets/design-for-replay.md: Design for Replay
- tenets/compute-or-coordinate.md: Compute or Coordinate
