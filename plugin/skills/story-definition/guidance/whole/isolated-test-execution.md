# Isolated Test Execution
TENET: No Shared Fate

1. **unique-identity-per-test.** Scope each test's state under a unique identity. Create a fresh user,
   tenant, or document — whatever the system naturally partitions by — and
   run all test operations within that scope. When no natural scoping
   identity exists (global configuration, system-level settings), use a
   unique namespace or key prefix.
   - Good: everything the test reads or writes sits under its own
     identity; such as a fresh tenant whose documents only that test
     queries, or a unique key prefix on a global setting.
   - When the natural scope isn't obvious: list the entities the test
     creates or modifies, identify which entity other operations are
     queried through, and scope under that entity.
2. **factories-not-fixtures.** Use factories for test setup, not fixtures or shared state. Each test
   calls a factory that creates its scoped identity and any required
   state. Factories are invoked per-test — no package-level mutable
   variables, no suite-level setup, no test-file-level initialization
   that produces mutable state shared between tests. (Package-level
   constants and read-only configuration are fine — shared immutable
   state doesn't create coupling.)
   - Bad: a user created once in suite setup that several tests
     modify.
3. **realistic-deterministic-defaults.** Default factories to deterministic, production-realistic data. Given
   the same scoped identity, the factory should produce the same state
   every time — realistic field values, correct relationships,
   production-appropriate defaults. Not zero values, not random data,
   not placeholder strings. When a test needs a specific value, it
   overrides that field explicitly — the override is the only thing
   that differs from the factory default, making the test's intent
   visible at a glance. Secondary unique fields (emails, slugs) should
   incorporate the scoped identity from step 1 to prevent collisions
   across tests.
   - Bad: every user gets `Name: "test"`; two properly scoped tests
     still collide on a unique email.
4. **validate-parallel-safety.** Validate parallel safety. Tests must pass when run concurrently with
   arbitrary other tests, on a database containing arbitrary other test
   data. If a test fails only when run alone (requires a clean database)
   or only when run with specific other tests (data collision), the
   scoping from step 1 is incomplete.
   - When a parallel failure occurs: identify which data the failing test
     reads or writes that isn't scoped under its unique identity, and
     scope it.
   - Clearing the database before a test run is fine — it resets
     accumulated data without affecting per-test isolation. Do not clear
     between individual tests or after a run — inter-test clearing is
     infrastructure isolation (not data scoping), and post-run data is
     valuable for debugging failures.

OUTCOMES:
- Each test operates within its own scoped slice of shared infrastructure
  — no test can observe or affect another test's data.
- Given the same scoped identity, test factories produce the same state
  on every call — test-specific overrides are explicit and visible in
  the test.
- No package-level mutable variables exist in test files.
- Tests pass regardless of execution order, in parallel, on a database
  with existing data.

MISAPPLICATIONS:
- Infrastructure isolation instead of data scoping — a factory that
  creates "isolated" state but relies on a clean database to avoid
  collisions. The isolation is through infrastructure (empty DB per
  test), not data scoping (unique identity on shared infrastructure).
- Random data for variation — non-deterministic factory data
  introduces non-deterministic failures, and every debugging session
  starts with "what data did the factory produce this time?" instead
  of "what did my code change?"
SKIP WHEN: Tests that don't share mutable infrastructure. Computation
tests have no external state; coordinator tests replace all collaborators
with per-test doubles (see Unit Testing strategy). This strategy applies
when tests share real infrastructure — databases, caches, queues — and
need data-level isolation.
