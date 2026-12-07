# Outside-In Development Loop
TENET: Many More Much Smaller Steps

1. **happy-path-integration-test.** Write the happy path integration test. Before any implementation
   exists, write a black box integration test that exercises the
   feature's success path through its public interface. This test
   fails — the feature doesn't exist yet. The failing test defines
   "done."
   - Good: the test enters where a user would, through the feature's
     entry point; such as an HTTP request to the handler, or a message
     published to the consumer's queue.
2. **coordinator-tests.** Write coordinator tests. The integration test implies a top-level
   coordinator. Write unit tests for it first, mocking every
   collaborator. Each mocked collaborator is a contract: "I need
   something that does this." Interfaces emerge from the coordinator's
   needs, not from speculation about what computation will be required.
   These unit tests, and those of step 3, are part of every feature,
   whether or not its story names them.
3. **computation-collaborators-demand.** Implement the computation that collaborators demand. Write unit tests
   for each computation node, then implement it. Computation only
   exists because a coordinator wants to collaborate with it. Errors
   propagate mechanically — every error is returned, never ignored, but
   no effort goes into user-facing messages or graceful degradation.
   - Bad: a node that catches a collaborator's error and
     turns it into a friendly message during the happy path.
4. **run-all-after-each-unit.** Run all tests after each unit is complete, including the outer
   integration test. The integration test may still fail, but the
   failure message changes as more pieces connect. A changing failure
   message is progress signal. When the integration test goes green,
   the happy path is done.
5. **design-unhappy-path.** Design the unhappy path. Review the feature for failure scenarios
   that need intentional handling — user-facing error messages, graceful
   degradation, designed error responses. If the mechanical propagation
   from the happy path is acceptable, the feature is done. If a failure
   scenario needs designed behavior, write one integration test that
   proves errors reach the user through the full stack, then run steps
   2–4 again.
   When an existing test already covers the same failure scenario,
   prefer reusing it over adding a new one.
   - Good: the failure scenario gets one integration test, not one per
     cause; such as a new test that the user sees a designed error when
     the fraud service is unreachable, or an existing failure test
     whose data is tightened to sit just outside a new boundary.
   - If the "error handling" introduces new business logic (new
     thresholds, fallback behaviors, alternative flows), it's a
     separate feature — give it its own loop from step 1.
   - Bad: adding "let payments under $5 through when the fraud service
     is down" as the payment feature's error handling.

OUTCOMES:
- The integration test exists before any implementation code.
- Coordinator tests are written before computation tests — interfaces
  emerge from what coordinators need, not from bottom-up guessing.
- Computation nodes exist only because a coordinator requires them as
  collaborators — no speculative code.
- No error is silently dropped in happy path code — every error is
  returned, even when the response isn't yet user-facing.
- The unhappy path adds intentional error handling as a distinct
  development pass — user-facing messages, graceful degradation, and
  recovery logic are features, not afterthoughts.
- One unhappy path integration test per feature boundary — the
  coordinator's unit tests cover consistent error handling across
  collaborators.

MISAPPLICATIONS:
- Write-then-forget — writing the BB integration test, then building
  the entire feature in one pass, then running the integration test
  at the end. The loop's value is the frequent check against the
  outer test, not just writing it first.
- Bottom-up construction — starting from the computation leaves and
  building up, forcing you to guess at interfaces rather than
  discovering them from what the coordinator needs.
- Skipping the unit test layer — the BB integration test defines
  what needs to exist, then implementation jumps straight to making
  it green without coordinator and computation tests driving the
  internal design.
SKIP WHEN: The change is a bug fix where the failing test already exists
(a regression test) or a pure refactoring where existing tests define
the contract. The loop applies to new feature development, not to all
test-driven work.
