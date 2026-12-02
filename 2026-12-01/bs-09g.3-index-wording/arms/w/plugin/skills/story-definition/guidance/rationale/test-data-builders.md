# Test Data Builders: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Origin

This strategy is derived from the test data builder pattern in Jay
Fields' *Working Effectively with Unit Tests*. The core insight — test
setup should highlight what's unique about each test by hiding shared
construction behind sensible defaults — is the foundation everything
else builds on. The "a" entry point convention also originates from
WEWUT: the builder reads as natural language, making tests
self-describing.

### Three tenets, one technique

The primary tenet is Highlight the Difference: builders exist so
tests show only what varies. But the technique serves two secondary
tenets through the same mechanism:

**No Shared Fate** — When a domain type evolves, every test that
constructs it inline breaks. Builders absorb structural changes in
one place. Each instantiation creates independent state, so tests
can't corrupt each other through shared references — particularly
important for nested structures like slices and maps.

**Fail Early and Loud** — Production-realistic defaults prevent bugs
where tests pass because they exercise code paths that only exist
with zero or empty values. Named edge cases make FEAL explicit in
the other direction: a test using "no email" is loudly declaring
which rule it expects to be broken, where a single catch-all invalid
object can't say which.

If a builder accumulates many state methods, that's a signal about
the domain type, not the builder — a type with ten distinct named
states may be carrying too many responsibilities.

### Build-time relationship resolution

Step 3's build step does more than return an object — it resolves
relationships between composed objects. When an order builder
composes a user builder, the build step sets the order's user
identifier to the user's identifier and handles any mechanical
relationship setup the domain requires.

This makes step 7 more powerful than it appears: when the same
builder constructs expected values, relationships are resolved
identically. Tests don't manually wire expected foreign keys — the
builder handles it for both setup and assertions, so assertions
highlight domain changes, not relationship mechanics.

### Relationship to Earned Abstraction

EA's rule of three is relaxed for builders because the cost of NOT
having one — repeated construction, shared-reference bugs, type
evolution fragility — is higher than for most abstractions:

- **Same domain**: once a second test file constructs the same type,
  extract.
- **Cross domain**: from the first use — the builder encapsulates
  construction knowledge that shouldn't leak across boundaries.

EA step 1 still applies: before creating a builder, check whether
one already exists. The progression before a shared builder is:
inline construction (one test) → local helper (multiple tests, one
file) → shared builder (multiple files or cross-domain). Stateful test
doubles climb the same progression and need a compliance suite before
they move; other doubles stay in their test file (step 2).

### Builder composition, not inheritance

Builders compose, not inherit. Each builder is independent. When it
needs a related object (step 3), it delegates to that object's
builder. Shared construction patterns across types are a recurring
concept, not a reason for a shared base class.

### Cross-references

- **Whole-Object Assertion** (downstream): Builds on step 7 —
  asserting against the full builder output catches unintended
  side effects.
- **Parameterized Test Structure** (downstream): Uses builders to
  create the varying inputs in each test case row.
- **Compliance Test Suites** (downstream): Uses builders to
  construct the state needed for compliance verification across
  implementations, and iterates the edge cases (step 6) of the types
  its interface takes or returns, so each implementation gives the
  same answer for them.
- **Isolated Test Execution**: ITE steps 2-3 prescribe factories
  with deterministic, realistic data. This strategy provides the
  structural pattern for those factories.
- **Earned Abstraction**: EA's rule of three is relaxed for
  builders — see threshold discussion above.
- **Be Your Name**: State method naming is BYN applied to test
  helpers.
- **Domain-First Packaging**: Builders and shared stateful doubles live
  in a shared package (step 2), not per-domain. DFP governs the
  domain types builders construct, not where builders themselves
  live.
- **UTC Computation**: a builder's edge cases (step 6) can include
  timestamps in other zones; UTC Computation step 5 says which moments
  they need when the type reaches a computation that turns times into
  dates: one on each side of the computation's zone, falling on
  different dates in the two.
- **Time in Tests**: a test whose subject is age sets the time on the
  builder itself, far from every boundary the outcome depends on (its
  step 3), rather than relying on the builder's default.
