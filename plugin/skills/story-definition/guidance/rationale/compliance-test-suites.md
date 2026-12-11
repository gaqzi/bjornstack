# Compliance Test Suites: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Why No Shared Fate

Multiple implementations of the same interface are already coupled —
they must behave identically, that's the whole point of the interface.
Without a compliance suite, this coupling is invisible and unverified.
Each implementation has its own tests that may or may not cover the
same behavior. The system's correctness rests on an assumption nobody
has proved: that separately-written test suites happen to enforce the
same contract.

The compliance suite makes that coupling explicit and verifiable. One
contract, defined once, proved by each implementation independently.
Now the coupling works for you instead of against you — you can swap
any implementation and know it meets the same behavioral standard.

### The trust chain: compliance → doubles → coordinator tests

This is the strategy's most important non-obvious consequence. Unit
Testing step 3.3 says "replace every direct collaborator with a test
double." A spy or stub returns only what its test gives it, so the
test can see everything it relies on. A stateful double encodes how
operations affect each other. What makes that trustworthy?

The compliance suite. When both the Postgres adapter and the in-memory
double pass the same suite, coordinator tests that use the in-memory
double can trust their results — the double behaves like the real
thing because both prove compliance with the same contract.

Without this, coordinator tests have shared fate with the fidelity of
their doubles. Tests pass with the in-memory double, but if the double
doesn't match Postgres behavior, the coordinator works in tests and
breaks in production.

### The serialization boundary

In-memory implementations and real implementations differ in a way
that's easy to miss: the serialization boundary. A database-backed
implementation serializes objects to rows on write and deserializes
back to new objects on read — every retrieval returns an independent
copy. An in-memory implementation stores and returns references to the
same objects in memory.

This creates a class of subtle bugs that only surface when
implementations diverge:

- **Store-then-mutate**: test stores an object, mutates it after
  storing, then retrieves it. The in-memory implementation returns
  the mutated version (same reference); the database returns the
  original (serialized at write time).
- **Retrieve-then-mutate**: test retrieves an object and modifies a
  field. The in-memory implementation's stored copy changes too (same
  reference); the database's stored row is unaffected.
- **Shared nested structures**: an in-memory implementation stores a
  reference to a slice or map field. Two tests that retrieve the
  "same" object share the underlying memory — mutating one affects
  the other, violating test isolation in a way that never happens
  with a database.

These bugs are invisible in implementation-specific tests — each
implementation is internally consistent. The divergence only surfaces
when coordinator code relies on one behavior and production provides
the other. Step 3's mutation scenarios exist to catch this class.

### Business behavior vs. implementation concerns

The compliance suite tests observable business behavior — what a
consumer calling the interface can see. If the interface declares
`GetTop(n)`, the suite verifies all implementations return the same
N items in the same order. SQL does this with `ORDER BY score LIMIT n`;
in-memory does it with a sort and slice. The implementations are
fundamentally different, but the suite verifies they agree on what,
not how.

Implementation-specific tests (step 6) cover what the compliance suite
can't: query performance under load, database-specific behavior (JSONB
indexing behavior, connection pool exhaustion), retry semantics, cache
eviction timing. These are real concerns about how the implementation
fulfills the contract.

The line: if a consumer calling the interface can observe the
difference, it's contract behavior — test it in the compliance suite.
If only someone reading the implementation can observe it, it's an
implementation concern — test it in the implementation's own file.

### Stateful doubles vs. doubles without state

Most coordinator tests use doubles without state, usually plain
functions, sometimes a fake that checks a sequence of calls or a mock
framework (Unit Testing step 3.3) —
specify return values per test and compare the output they lead to
(Unit Testing step 3.6). This works when the
coordinator's relationship to the collaborator is simple: call a
method, get a result, pass it along. The Unit Testing strategy's
all-or-none mocking rule applies regardless of which approach you
choose.

Compliance suites with hand-rolled doubles earn their place when the
interface contract involves stateful behavior across operations —
what Create stores affects what Get returns, what Publish sends
affects what Subscribe yields. With doubles without state, each
coordinator test re-encodes these behavioral relationships: "when
Get is called, return X." That encoding becomes the test's
responsibility, varies per test, and can silently diverge from real
behavior.

A hand-rolled in-memory implementation encodes the behavioral logic
once. The compliance suite proves it matches the real implementation.
Every coordinator test then gets realistic stateful behavior without
re-encoding it — the double just works like the real thing, because
the suite proved it does. The investment is higher upfront but
amortizes across every test that uses the double.

This doesn't mean doubles without state are wrong. For stateless
interfaces or simple request-response patterns, plain functions are
simpler and sufficient. Compliance suites are for contracts where
the behavioral relationships between operations are the thing you
need to get right.

### Interface design feedback

When compliance scenarios are hard to write — error conditions are
ambiguous, success criteria depend on implementation details — the
interface contract is underspecified. Writing the compliance suite
alongside the first implementation forces the contract to be explicit.

### Grow Don't Break as a cross-cutting benefit

When an interface evolves — a new method added, an error condition
tightened — the compliance suite catches every implementation
(including test doubles) that hasn't caught up. This primarily serves
GDB, not NSF — noted as a cross-cutting benefit, not an outcome.

### Cross-references

- **Isolated Test Execution**: ITE provides the isolation technique
  the factory parameter implements. Step 5 explicitly references ITE.
- **Test Data Builders**: TDB provides the builder pattern for
  scenario inputs and expected outputs (step 3), and the edge cases
  step 4 iterates over.
- **Unit Testing**: CoC's classification creates the boundary
  interfaces that compliance suites test. The trust chain above
  explains how compliance suites make Unit Testing's test doubles
  safe to depend on.
- **Contract Testing**: Contract testing verifies agreements with
  *external* parties. Compliance testing verifies implementations of
  *internal* interfaces. Both prevent shared fate, at different
  boundaries.
- **Failure Identity**: the error conditions step 3 exercises are the
  interface's identified failures; FI step 6 says how to assert them:
  by identity and data, never by message wording.
