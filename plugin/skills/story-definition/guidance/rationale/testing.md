# Test Layer Selection: rationale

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
