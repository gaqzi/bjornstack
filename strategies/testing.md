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
   unit tests can't see. Keep one higher-layer test, such as a wiring
   or black-box test, for each path no other layer can reach, even
   when it looks like it duplicates a unit test, such as step 4's
   happy and unhappy paths. Step 5's test for an escaped bug is kept
   too, except on a web page, where testing__web-ui says what is kept.
   Otherwise, a higher-layer test that only re-proves a rule a
   lower-layer test already covers is removed.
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
     this verifies our behavior, not theirs. For a web page,
     testing__web-ui says which of its tests run in the browser.
   - Agreements with external parties → contract test. Either validate
     a contract provided by an external party, or provide consumer-driven
     contract tests for what we depend on. If we provide something for
     others, validate our integration per their contracts as well.
   - Full flows with all real dependencies → end-to-end test. Nothing
     stubbed — the system talks to real services, real databases, real
     third-party APIs. Runs against production or a non-prod environment
     that mirrors production's dependency graph.
4. **budget-each-layer.** Budget each layer differently. Black box integration tests: one
   happy path and one unhappy path per boundary — they're slow, so
   each must earn its place. The unhappy path checks one error case,
   which proves errors are rendered and passed on; the other error
   cases are not repeated there, but left to the lower layer that
   covers them, except a test step 5 keeps. Contract tests: cover what
   we actually use and depend on. End-to-end tests: major flows and
   areas with the most risk. The balance requires judgment — when
   unclear, ask what failure would be most expensive to miss, and test
   that path. For a web page, testing__web-ui sets the browser
   budget, the test for an escaped bug included. Beside these budgets,
   watch each layer's run time against the project's targets. A missed
   target starts a step back (prune-and-fold#run-time-targets) and
   never changes these budgets.
5. **escaped-bug-lowest-layer.** When a bug escapes the tests, first prove it, as a rule, with a
   black box integration test of what the user did. It shows the bug
   as the user met it, and it finds where in the stack the failure is,
   which is often not where you expected. That test covers its own
   case, what the user did, and stays, even beside step 4's one error
   case; on a web page, testing__web-ui#escaped-bug-where-it-lived
   says what stays. Then dig down and add a test at the lowest layer
   that would have caught it: a bug a unit test could catch gets a
   unit test, not only another integration test. If no lower layer
   could catch it, the bug is genuinely about integration, and the
   black box test is its test.
   - Bad: a production bug in a pure function fixed with only another
     integration test.
6. **adds-something-new.** Each test adds something new and says it as
   narrowly as it can. Check two things of every test: it covers a case
   or piece of logic no other test in the suite covers, and its setup
   and assertions write out only what that case needs. The rest comes
   from defaults, so a whole-object comparison still checks every field
   (whole-object-assertion#assert-complete-object). Combine a test that
   fails the first check with the test that covers its case, or drop it;
   cut from a test whatever its case does not need. A limit is the one
   exception to the first check: test at least two values where the
   outcome first changes, the first and the next, such as 2 and 3 for
   "refused at 2 or more"; together they count as one case and show a
   range. The last value before the change, such as 1, is a case of its
   own. Do not add a value picked far past them to show the range.
   Beyond that, use judgement: a range too complex for a few examples
   needs a property-based test, not more example tests. The number of
   tests is not the measure: many tests are fine when each covers its
   own case.
   - Good: each test covers its own case with only what that case
     needs; such as one test per branch of a discount rule, or a
     date-parsing test that builds only the date string it parses.
   - Bad: six tests drafted for a story where two cover the outcomes
     that matter, and the other four repeat the same cases with other
     values, beyond the two that show a limit.
7. **no-test-logic.** Keep logic out of tests, because a simple,
   static test is less likely to hold a programming bug of its own.
   Take the first case that fits:
   1. A test double, a benchmark's timing loop, or test
      infrastructure kept in a helper, such as a wait for a service to
      be ready or a helper that collects a stream's results into a
      list: outside this step.
   2. A property-based or fuzz test: as case 3, except that a
      framework makes its inputs, it may loop to hand the framework
      its seed inputs, and it checks a property of the result instead
      of an expected value, in an assertion function that may loop
      over the result and skip an input the code rejects.
   3. Any other test: its body holds no loops or conditionals, except
      the loop that runs a table's cases
      (parameterized-test-structure#one-test-body,
      parameterized-test-structure#every-test-named-branch-free), such
      as a loop over a type's declared edge cases whose decision for
      each case is its assertion function
      (compliance-test-suites#declared-edge-cases). Any other
      conditional sits only in an assertion function
      (parameterized-test-structure#encode-assertion-difference),
      which holds no loop: a check that needs one calls a named helper
      reused across tests. A helper that builds inputs keeps to the
      same rule, beyond applying a builder's overrides. Inputs are
      realistic, fixed data
      (test-data-builders#builder-per-domain-type,
      isolated-test-execution#realistic-deterministic-defaults).
      Expected values are never computed, in the body or in any helper
      or builder: they are literals, values the test set up or
      captured (whole-object-assertion#deterministic-fields), or
      builder defaults with such overrides
      (whole-object-assertion#expected-from-same-builder). A
      constructor or library call on literal arguments, such as a
      date, counts as a literal.
   - Good: each expected value is written out, never worked out; such
     as an expected total written as 42.50, or an expected order from
     the order builder with its status overridden to "paid".
   - Bad: a test of an order total that computes its expected total
     as the sum of each line's price times quantity, the same formula
     as the code under test, so a bug in the formula passes.

OUTCOMES:
- Every new feature has at least one black box integration test proving
  the path works before unit tests are written underneath.
- Each test exists at the cheapest layer that can catch its failure class.
- Black box integration tests stub everything outside the service boundary.
- Bug fixes include a test at the lowest layer that would have caught
  the bug, beside the black box test that proved it; on a web page,
  testing__web-ui says which tests a bug fix adds.
- Each test covers a case or piece of logic no other test covers, and
  writes out only what that case needs. Its body has no loop but a
  table's, a fuzz test's loop over its seeds or a benchmark's timing
  loop, no conditional outside an assertion function, and none of its
  expected values is computed.

MISAPPLICATIONS:
- Unit tests only, no black box integration test proving the wiring —
  all the parts work in isolation but the system doesn't work.
- BB integration tests for everything because "it's more realistic" —
  a slow, brittle suite where failures don't localize and every
  investigation starts with "which layer broke?"
- Distinct cases merged into one test that no longer names each case,
  to cut the count — a failure no longer says which case broke.
- A black-box test dropped because a unit test checks the same outcome,
  when no other black-box test runs its path — a unit test does not run
  the wiring.
SKIP WHEN: The code is a pure library with no integration boundaries —
unit tests are the only layer that applies, and the Unit Testing strategy
covers it directly. adds-something-new and no-test-logic still apply.

---
<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Walking skeleton first

The MMMSS walking skeleton — "the smallest deployable thing that proves
the path works end-to-end" — maps directly to step 1. The first test for
a feature is the integration test that proves the wiring works. This test
exists before any unit tests, because a system where all the parts work
in isolation but aren't wired correctly is a system that doesn't work.
Unit tests fill in underneath: once the path is proven, push detail tests
down to the cheapest layer.

### The outside-in development loop

Steps 1 and 2 compose into a development cycle. The integration test is
written first and fails — the feature doesn't exist yet. That failing test
defines "done." Development proceeds inward: unit tests drive the logic
the integration test needs to pass, each one a small step (MMMSS) toward
making the outer test green. When it passes, the feature works end-to-end.

This is the BDD outside-in cycle emerging naturally from the strategy's
steps. The integration test isn't just verification — it's a goal-setting
mechanism that gives the team a concrete completion signal.

### Why Don't Fly Blind, not No Shared Fate

The strategy is about *having signals at each level* — knowing when
something is broken. That's DFB. NSF is a secondary benefit: BB
integration tests don't break when externals change because they're
stubbed, which is isolation (NSF). But the driver is signal coverage,
not isolation. You choose test layers to ensure you can see failures at
every relevant boundary, not primarily to decouple test suites from each
other.

### Why black box integration tests stub externals

A BB integration test answers: "does our system do what it should?" If
external dependencies are real, a test failure might mean our code is
broken, or it might mean an external service is down. The signal becomes
unreliable — you can't tell whose fault it is. Stubbing externals
isolates the signal to our behavior. Contract tests and e2e tests exist
as separate layers precisely for this: contracts verify external
agreements, e2e verifies the full chain. Each layer has a clear signal.

### Black box tests are organized by feature, not implementation

BB integration tests verify behaviors and features, not internal
structure. They exercise the system through its public interface and
shouldn't depend on internal packages. This means they're naturally
organized by what the system does (features, user flows) rather than
by how the code is structured (packages, modules). The physical
organization reinforces the black box constraint — when tests can't
reach internals, they can't accidentally test them. Language-specific
protocols determine where these tests live in the filesystem.

### Budget is judgment, not formula

Step 4 gives heuristics, not rules. The "2 per boundary" heuristic for
BB integration tests is a starting point. Contract test coverage follows
from what we actually depend on. E2e test count follows from risk
assessment — the payment flow gets more coverage than the settings page.
When the right budget is unclear: identify which failure would be most
expensive to miss, start there, and expand only when a gap is
demonstrated by step 5.

### Sub-strategies serve their own tenets

This meta-strategy orchestrates test layers under Don't Fly Blind.
Sub-strategies each serve their own primary tenet. This isn't a
conflict — the meta-strategy selects the layer, the sub-strategy
provides the technique.

### The test ice cream cone

The default failure mode is an inverted pyramid: many e2e tests, few
unit tests. This happens when teams start testing from the user's
perspective (natural and well-intentioned) without pushing tests down.
The result is a slow, flaky suite where every failure requires
investigation to localize. Step 2 exists specifically to counteract
this — always ask "could a cheaper test catch this?"

### Cross-references

- **Prune and Fold**: before a test is added and when work closes, PaF
  checks this strategy's push-tests-down and adds-something-new again,
  and watches each layer's run time beside budget-each-layer's budgets.
