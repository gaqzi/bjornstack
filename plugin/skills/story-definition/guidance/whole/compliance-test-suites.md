# Compliance Test Suites
TENET: No Shared Fate

1. **two-implementations-one-contract.** Check the trigger: a boundary interface has two or more
   implementations that must honor the same behavioral contract.
   - Multiple production implementations are the strongest case —
     Redis vs. SQS vs. RabbitMQ as message queues, Postgres vs.
     SQLite as stores. The suite is written once; each
     implementation proves compliance.
   - A stateful test double (per Test Data Builders step 2) also
     counts — without shared verification, coordinator tests have
     shared fate with the double's fidelity. Spies and stubs that
     only record calls or return fixed values don't count.
   - One implementation, no stateful test double → test directly per
     Unit Testing strategy.
   - Two or more → continue at step 2.
2. **shared-test-function.** Write a shared test function alongside the interface definition,
   parameterized by a factory. The factory creates a ready-to-use
   implementation with isolated state per call. The test function
   exercises the interface's behavioral contract — what the interface
   promises, not how any implementation fulfills it.
   - Good: no call sees or changes state any other call writes; such
     as a fresh in-memory instance per call, or a shared database
     scoped to a namespace unique to that call.
3. **scenarios-per-operation.** Structure scenarios around the interface's operations. For each
   operation the interface declares:
   - One success path exercising the core behavior.
   - Each error condition the interface contract specifies (not-found,
     duplicate, invalid input — whatever the types and documentation
     declare).
   - Boundary behavior the contract implies, such as idempotent
     re-calls. Unusual input values — empty collections, zero values
     — come from the builders' edge cases (step 4).
   - Mutation scenarios verifying the implementation returns
     independent copies, not references to stored state.
   - When the boundary between contract behavior and implementation
     detail is unclear: if it's visible through the interface's types
     and return values, it's contract; if it requires knowing the
     underlying mechanism, it's implementation. If still ambiguous,
     the interface contract is underspecified — flag for review.
   Use builders (per Test Data Builders) to construct scenario inputs
   and expected outputs — the compliance suite delegates object
   construction, it doesn't own it. When a scenario needs one specific
   edge case, use the builder's named variant for it, so the same
   value is also in the collection every other suite iterates.
4. **declared-edge-cases.** Iterate over the edge cases declared for every type this interface
   takes or returns (per Test Data Builders step 6), not only the
   realistic defaults. Run each case through the operations that take
   it and, where the interface accepts it, read it back. Decide what
   this interface promises: accept it, reject it, normalize it, or
   record that it doesn't apply. What an edge case should produce is
   the contract's decision, not the type's.
   - Record the decision for each case by name in the suite,
     including "doesn't apply". A case the suite has no decision for
     fails, so a newly declared edge case stays red in every suite
     until someone decides how that contract handles it.
   - Assert what comes back, not just that the operation succeeded,
     and not just equality. Equality can hide the exact difference an
     edge case exists to show — the same instant in two different
     time zones compares equal — so assert the properties the
     contract cares about.
     - Good: the assertion checks the property the contract promises
       for that case; such as the zone a timestamp comes back in, when
       the contract keeps zones, or the order of a list, when the
       contract promises an order.
   - When a type can hold something the realistic default never holds
     and nothing declares it yet, add the edge case where that type's
     edge cases are declared, not to the suite. Values the contract
     never pinned down are where two implementations are free to
     differ, and eventually will.
     - Bad: a millisecond timestamp, which no builder declares yet,
       written inline in one suite's scenario; no other suite whose
       interface takes that type ever sees it.
5. **factory-per-implementation.** Each implementation provides its own factory and invokes the shared
   test function. The factory handles infrastructure setup, data
   scoping (per Isolated Test Execution), and cleanup.
6. **specific-behavior-apart.** Test implementation-specific behavior separately. Behavior beyond
   the interface contract — performance characteristics, storage-
   specific behavior, migration compatibility — lives in the
   implementation's own test file, not the compliance suite. If a
   consumer can observe it through the interface, it is contract even
   when storage causes it: a reordered list or truncated precision
   belongs in the compliance suite.

OUTCOMES:
- Every implementation of a boundary interface passes the same
  behavioral test suite — behavioral divergence between
  implementations is caught automatically.
- Adding a new implementation requires only providing a factory —
  test scenarios already exist.
- Interface contract changes surface as failures across all
  implementations simultaneously — no implementation silently
  inherits assumptions from an older version.
- The compliance suite contains no implementation-specific logic —
  it tests what the interface promises, not how.
- The suite iterates the edge cases of every type the interface takes
  or returns and states what each should produce — every
  implementation is held to the same answer for values a happy-path
  fixture never reaches.
- Stateful test doubles used in coordinator tests pass the same suite
  as production implementations — coordinator test results don't
  depend on double fidelity.

MISAPPLICATIONS:
- Testing storage details instead of behavioral contract — row
  counts, query plans, cache hit rates. The suite tests what goes
  in and what comes out, not how.
- A compliance suite for a single-implementation interface with no
  stateful test double — the technique earns its keep through shared
  verification.
- A suite so exhaustive it duplicates tests that belong in the
  implementation's own file — implementation-specific behavior
  tested in the compliance suite couples all implementations to
  one's details.
- Every fixture a well-formed happy-path value — the same whole-second
  timestamp, the same already-sorted list, in every scenario. The
  suite is blind on every axis its fixtures hold constant.
  Examples:
  - A suite whose only list fixture holds one element. An
    implementation that sorts on write and one that preserves
    insertion order both pass.
- Marking edge cases "doesn't apply" to turn the suite green.
  The decision exists to force an explicit, considered judgment
  about what the contract promises; a blanket dismissal leaves the
  contract as unexamined as recording no decision at all.
SKIP WHEN: Only one implementation exists with no stateful test double
and no concrete second implementation planned. The Unit Testing
strategy covers direct testing without the indirection of a shared
suite.
