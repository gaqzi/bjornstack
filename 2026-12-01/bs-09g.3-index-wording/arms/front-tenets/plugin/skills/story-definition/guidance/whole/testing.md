# Test Layer Selection
TENET: Don't Fly Blind

1. **start-from-walking-skeleton.** Start from the walking skeleton. The first test for a new feature or
   boundary proves the path works end-to-end — a request enters through
   its public interface, passes through coordination, and produces a
   result. This is a black box integration test.
   - Good: the test enters through the public interface and reaches a
     result through the real wiring; such as an HTTP request to an API,
     or a command run against a CLI.
2. **push-tests-down.** Push tests down to the cheapest layer that catches the failure. Unit
   tests are fast and precise — if a bug can be caught by testing a
   function in isolation, don't test it through an integration test.
   Integration tests are slow and broad — reserve them for behavior that
   unit tests can't see.
   - Good: the test sits at the cheapest layer that sees the failure;
     such as a unit test for a rounding error in a price calculation,
     or an integration test for a handler that is wired to the wrong
     collaborator.
   - Bad: an integration test for every input variation of a pure
     calculation.
3. **layer-by-what-you-verify.** Select the layer by what you're verifying. Unit tests and black box
   integration tests apply to nearly every project. Contract and
   end-to-end tests are adopted per-project based on need; decide at
   setup which ones the project adopts, and record that choice in
   `.bjornstack/conventions.md`.
   - Logic and computation → unit test (per Unit Testing strategy).
   - Behavior as consumers see it → black box integration test. Test
     through the public interface (HTTP for an API, browser for a UI,
     commands for a CLI). Everything outside the service boundary is stubbed —
     this verifies our behavior, not theirs.
   - Agreements with external parties → contract test. Either validate
     a contract provided by an external party, or provide consumer-driven
     contract tests for what we depend on. If we provide something for
     others, validate our integration per their contracts as well.
   - Full flows with all real dependencies → end-to-end test. Nothing
     stubbed — the system talks to real services, real databases, real
     third-party APIs. Runs against production or a non-prod environment
     that mirrors production's dependency graph.
4. **budget-each-layer.** Budget each layer differently. Black box integration tests: one happy
   path and one unhappy path per boundary — they're slow, so each must
   earn its place. Contract tests: cover what we actually use and depend
   on. End-to-end tests: major flows and areas with the most risk. The
   balance requires judgment — when unclear, ask what failure would be
   most expensive to miss, and test that path.
5. **escaped-bug-lowest-layer.** When a bug escapes to a higher layer, add a test at the lowest layer
   that would have caught it. A production bug that a unit test could
   catch becomes a unit test, not another integration test. If no lower
   layer could catch it, the bug is genuinely about integration — add
   the test where it's visible.
   - Bad: a production bug in a pure function fixed with another
     integration test.

OUTCOMES:
- Every new feature has at least one black box integration test proving
  the path works before unit tests are written underneath.
- Each test exists at the cheapest layer that can catch its failure class.
- Black box integration tests stub everything outside the service boundary.
- Bug fixes include a test at the lowest layer that would have caught
  the bug.

MISAPPLICATIONS:
- Unit tests only, no black box integration test proving the wiring —
  all the parts work in isolation but the system doesn't work.
- BB integration tests for everything because "it's more realistic" —
  a slow, brittle suite where failures don't localize and every
  investigation starts with "which layer broke?"
SKIP WHEN: The code is a pure library with no integration boundaries —
unit tests are the only layer that applies, and the Unit Testing strategy
covers it directly.
