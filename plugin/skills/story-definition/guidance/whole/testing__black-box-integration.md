# Black Box Integration Testing
TENET: Don't Fly Blind

1. **enter-through-public-interface.** Enter through the public interface. Identify how consumers interact with
   the system — HTTP endpoints, browser interactions, CLI commands. The test
   sends a request through that interface and asserts on what comes back. No
   calling internal functions or importing internal packages.
   - Good: the test reaches the system only as a consumer does; such
     as an HTTP request to the orders endpoint, or a CLI command run
     and its output read.
   - Bad: seeding an order through the repository package before
     calling the endpoint.
2. **real-inside-stub-outside.** Run real internal components, stub everything outside the service
   boundary. The service's database, cache, sidecar workers, and
   background processors run for real. Other services, third-party APIs,
   and managed infrastructure are stubbed or replaced with local
   equivalents. The line: if it deploys as part of this service, it's
   real; if it's across a service boundary, it's stubbed. Stub at the
   network boundary, so the service's own client code still makes the
   real call.
   - Good: real if it deploys with this service; such as the
     service's own database and workers running for real, or a queue
     replaced by a local equivalent like localstack.
   - Bad: the suite needs another service running because the same
     team owns it, though it deploys separately.
3. **scope-data-per-test.** Scope each test's data for parallel execution. Each test creates its
   own isolated slice and operates entirely within it. Tests must not
   assume an empty database or depend on data from other tests. The
   Isolated Test Execution strategy provides the full technique.
   - The natural scope is usually a user, tenant, or document — whatever
     the system already partitions by.
   - When no natural scoping identity exists (global configuration,
     system-level settings), use a unique namespace or key prefix per test.
4. **organize-by-feature.** Organize tests by feature, not by implementation. Each test file or
   group maps to a user-visible capability ("checkout," "user
   registration"), not to an internal module.
   - When grouping is unclear: list the endpoints or commands involved,
     look for shared nouns (the resource or concept they operate on), and
     name the group after that concept.
   - Present the grouping for review if the concept isn't obvious.
5. **one-happy-one-unhappy.** Budget one happy path and one unhappy path per feature boundary. The
   happy path proves the full stack works for the core scenario. The
   unhappy path proves the system handles the most important failure mode
   a consumer would hit. Add to these any test Test Layer Selection
   step 5 keeps for an escaped bug. For a web page's browser tests,
   testing__web-ui sets the budget per interaction instead.
   - When unclear which failure to test: list the failure modes a consumer
     could hit at this boundary, rank by blast radius (data loss > wrong
     result > degraded experience > cosmetic), and test the top one.
   - If ranking is ambiguous, present the top two candidates with their
     blast radius reasoning for review.

OUTCOMES:
- Every feature boundary has at least one test that exercises the full
  path through the public interface with real infrastructure.
- External services are stubbed — test failures indicate our system is
  wrong, not that an external service is down.
- Tests produce reliable signal under parallel execution — no false
  failures from data collisions between tests.
- Tests survive internal refactoring — reorganizing packages or renaming
  internal functions doesn't break tests that only touch the public
  interface.
- New integration tests are justified by a new feature boundary or a bug
  that escaped the tests (Test Layer Selection step 5) — not by new
  internal complexity. A web page's browser tests are justified as
  testing__web-ui says.

MISAPPLICATIONS:
- Testing every code path through BB integration tests because "it's
  more realistic" — a slow, brittle suite where failures don't
  localize.
- Importing internal packages to set up state — coupling the test to
  implementation structure and losing the black box constraint.
- Stubbing the database to "make tests faster" — losing the signal
  that queries, migrations, and constraints actually work.
SKIP WHEN: The code is a pure library with no integration boundaries —
unit tests via the Unit Testing strategy are the only layer that applies.
