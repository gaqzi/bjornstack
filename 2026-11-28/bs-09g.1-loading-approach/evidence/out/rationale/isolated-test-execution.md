# Isolated Test Execution: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Data scoping, not infrastructure isolation

The intuitive approach to test isolation is giving each test its own
database — a clean slate guarantees no collisions. This is expensive,
slow, and doesn't match production. Production serves multiple tenants on
shared infrastructure; tests should do the same. Each test creates a
unique identity and operates within that identity's scope. Tests share
the database just like production users share the system.

This is why data scoping eliminates the need for per-test infrastructure:
when each test's data is invisible to other tests by design, the database
can contain anything and tests still pass. No teardown required, no
ordering dependencies, no "reset before each test."

### Deterministic data and No Shared Fate

Random test data introduces a form of shared fate between test success
and random state. A test that passes 99% of the time and fails when the
random name contains a special character is a non-deterministic failure —
exactly what NSF exists to prevent. Deterministic factories eliminate
this coupling: the same factory call always produces the same data, so
failures are always reproducible.

Deterministic data also makes tests self-describing. When the only
differences between a test and the factory defaults are the explicit
overrides, you can read the test and immediately see what matters — the
overrides ARE the test scenario. With random data, you can't tell what's
intentional and what's noise.

### Production-realistic defaults and Fail Early and Loud

Step 3's insistence on production-realistic field values is primarily a
FEAL concern that manifests in test setup. When factories produce zero
values, empty strings, or placeholder data that wouldn't exist in
production, tests exercise code paths that production never hits. Bugs
that surface with realistic data stay hidden.

The connection to NSF: if factories produce identical placeholder data
across tests (every user gets `Name: "test"`), secondary unique
constraints cause collisions between tests that appear properly scoped.
Incorporating the scoped identity into secondary unique fields (step 3)
is both a realism and an isolation technique.

Cross-reference: Scrub on Entry (FEAL) establishes the pattern of making
boundaries explicit. The same idea applies here — the boundary
between "what the factory provides" and "what the test overrides" should
be explicit and intentional.

### Transaction rollback as isolation

A common alternative to data scoping is wrapping each test in a
transaction and rolling back afterward. This looks like isolation — each
test sees a clean slate — but it changes transactional behavior compared
to production. Tests can't verify commit hooks, multi-transaction flows,
or concurrent access patterns. For unit-level adapter tests that need
speed, transaction rollback is a legitimate tradeoff. For integration
tests that need to prove the full path works, it masks the same class of
bugs as in-memory substitution — the test environment behaves differently
from production in ways that matter.

### Infrastructure fidelity is a test layer concern

This strategy prescribes data isolation, not infrastructure choice. Unit
tests should be fast — in-memory substitutes for databases are
appropriate at that layer. The adapter that bridges to real infrastructure
(e.g., a PostgreSQL adapter) should have its own integration tests that
run against real infrastructure and follow this strategy's isolation
technique. Not every unit test flows through real PostgreSQL — but a test
somewhere must verify the adapter works against real infrastructure. This
is a Test Layer Selection decision, not an isolation decision.

### Relationship to Unit Testing

The Unit Testing strategy classifies code as computation or coordination
and prescribes different testing approaches. This strategy operates at a
different level — it covers how test state is set up:

- **Computation tests**: Naturally isolated (no external state). This
  strategy's SKIP WHEN applies.
- **Coordinator tests**: Isolation through mocking (all collaborators
  replaced per-test, per Unit Testing step 3.3). This strategy's SKIP
  WHEN applies — mock lifecycle is per-test by design.
- **Integration tests**: Need explicit data scoping (this strategy's
  primary domain). Black Box Integration Testing step 3 references this
  strategy.

### Scaling

As test suites grow, isolation becomes critical. A small suite can
tolerate shared state and sequential execution — collisions are rare and
debugging is manageable. A large suite cannot. This strategy front-loads
the isolation investment so that adding tests doesn't increase pain.
When every test scopes its own data, the hundredth test is as safe to
add as the first. Parallel execution comes for free because isolation
was the design, not an afterthought.

### Cross-references

- **Test Data Builders** (downstream): Provides the pattern for how
  factories are structured — composable, override-friendly, maintainable.
- **Compliance Test Suites** (downstream): Uses factories to set up the
  state needed for compliance verification.
- **Parameterized Test Structure**: PTS step 4's uniform body ensures
  independent case execution; ITE provides the data-level isolation
  that makes parallel test execution safe.
- **Whole-Object Assertion**: WOA extends ITE's determinism tenet
  from setup to assertions — deterministic factories for test inputs
  pair with deterministic expected values.
