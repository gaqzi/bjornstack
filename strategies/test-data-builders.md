# Test Data Builders
TENET: Highlight the Difference

1. **builder-per-domain-type.** Define a builder per domain type, named for that type, never
   for its mechanism (such as "helpers", "utils", "fixture" or
   "state"), that produces a complete, valid instance with production-realistic defaults for every field — not
   zero values, not random data, not placeholder strings. This
   baseline is what all tests deviate from.
   - Bad: a builder whose user has an empty name, so every test sets
     one before use.
   - Each builder instantiation creates new, independent state.
     Nested structures — collections, maps, embedded objects — are
     fresh. No test can mutate another test's data through shared
     references.
   - When the domain type evolves (a field is added, a constraint
     tightens), the builder is the single place where the default
     is updated. Tests that don't care about the change continue
     to work.
2. **single-entry-point.** Organize all builders under a single, well-named entry point per
   project. The entry point provides discoverability — all available
   builders in one place — and the composition reads as a sentence
   describing the test's data: "a user, persisted, with email X."
   - A builder that one test file needs lives in that file: a
     function that returns the realistic default with the test's
     overrides applied, through a mutation function. A cluster of
     overrides that recurs (step 5) is a function in the same file
     that calls it with its own overrides first, named for the domain
     state. Named modifiers and edge cases (steps 4 and 6) come when
     it moves; step 4's rule on overrides that restate a default holds
     from the start. It moves under the entry point the moment a
     second test file in its domain needs it, or a test outside its
     domain does; not before.
   - Test doubles (Unit Testing step 3.3) stay in their test file.
     Each consumer depends only on the operations it calls, so its
     double is a few lines, often a single function. Copying one is
     fine.
   - The exception is a stateful double: one that keeps state, where
     a later call's result depends on an earlier one (marks a message
     read, then fetches unread), or where a test compares the state it
     ends with (Unit Testing step 3.6 case 2), such as an in-memory
     repository. Fetching, then marking what was fetched, is not
     stateful by the first test, since no call's result depends on
     another; it is by the second once a test compares the marks it
     keeps.
   - A stateful double implements the interface the real
     implementation provides, and lives under the same entry point
     once a second test file in that interface's domain needs it, or
     from the first test outside that domain. It moves only once it
     passes that interface's compliance suite (per Compliance Test
     Suites), since tests in other domains rely on it without
     reading it.
   - Before writing a stateful double, look under the entry point,
     then search the test files for a double standing in for the
     same real implementation. One found in another test file moves
     now; don't copy it.
3. **delegate-to-related-builders.** When a builder constructs a related domain object, delegate to
   that object's builder. An order builder that needs a user uses
   the user builder, not inline construction. Defaults stay
   consistent across the dependency chain, and a change to the
   user's defaults propagates automatically.
   - This holds however few fields the related type has: a
     coordinate inside an order gets its own builder, which the
     order's default calls, and a test that changes one of its
     fields passes an instance from that builder, never a literal.
   - Tests customize composed objects by passing pre-built instances
     as overrides (step 4): "an order, with user (a user, with
     email X)."
   - At build time, the builder resolves relationships between
     composed objects — cross-references, identifiers, and any
     mechanical wiring the domain requires. Tests don't manually
     wire foreign keys.
4. **named-modifiers.** Provide named modifiers for single-field overrides and a
   general-purpose mutation mechanism for one-off adjustments.
   - Each named modifier sets one field to a caller-specified
     value. Tests compose modifiers to express their scenario —
     the combination of modifiers IS the test's intent.
   - When a test needs a field combination that doesn't recur, use
     a mutation function rather than a dedicated modifier. This
     prevents the builder API from growing unbounded with
     single-use methods.
   - Give the modifiers a shared prefix, such as "with", so a
     composition reads as a sentence and modifiers stand apart from
     state methods and from the type's own accessors.
   - An override that sets a field to the value it already holds at
     that point in the composition says nothing about the test; it
     means a builder or state method is missing. Exception: a time the
     test is about (Time in Tests step 1).
   - Good: the overrides say what the test is about; such as
     `a.User(withEmail("x"))` composing named modifiers, or a mutation
     function for a one-off field combination.
5. **named-state-methods.** Extract named state methods for recurring multi-field overrides.
   When multiple tests need the same cluster of field changes,
   extract a method that applies all related fields together.
   Common categories include lifecycle states ("Persisted",
   "Expired") and business-case states ("Grandfathered",
   "OverLimit") — but name the state for what it represents in the
   domain, not for which category it falls into or for what a test
   checks. State methods compose with each other and with
   single-field modifiers.
6. **declare-edge-cases.** Declare the builder's edge cases: everything that isn't the happy
   path — invalid, unexpected, or merely quirky values a consumer has
   to handle, or at least be aware of. "Edge cases" is the one name
   for all of them.
   - Each edge case is a named variant built with the modifiers and
     state methods above. A test that needs one specific case calls
     the variant directly.
   - The builder also returns every edge case as a collection of name
     and fresh builder, for tests that must be robust to all of them:
     a `NoEmail` variant shows up as `NoEmail: <the builder NoEmail()
     returns>`. The collection is a convenience for iterating, not a
     second place to define cases. Returning builders lets the caller
     add its own overrides, such as a unique identifier, before
     building.
   - Find them by walking every field and asking what it can hold
     that the realistic default never does. A missing required
     field, empty and absent collections, timestamps in two different
     time zones, data as an older version stored it — these
     illustrate what the walk turns up, not a list to copy.
   - A type with no builder, such as a bare timestamp, still declares
     its edge cases under the entry point, as a collection of name
     and value, once an interface with a compliance suite takes or
     returns it.
7. **builders-for-input-and-expected.** Use builders for both test input and expected values. The same
   builder that creates setup data constructs the expected object
   for assertions. When a test overrides one field, the expected
   value uses the same builder with the same overrides — making the
   assertion highlight exactly what the operation should have
   changed.

OUTCOMES:
- Each test's setup shows only the fields relevant to its scenario,
  and builder composition reads as a sentence describing the test
  data — everything else is the builder's default.
- A bare builder call with no overrides produces a complete,
  production-realistic instance — each call creates a new,
  independent object, and overrides represent intentional deviations,
  not compensations for incomplete defaults.
- When a domain type gains a new field, one builder update absorbs
  the change — no test shows additional setup noise for fields it
  doesn't care about.
- Named state methods describe domain concepts ("Persisted",
  "Expired", "Grandfathered"), not field combinations — reading a
  test reveals intent, not mechanics.
- Every shared builder declares its edge cases by name, and its collection
  of them always matches the named variants — a test reaches every
  known edge case through one call.
- Assertions use the same builders as setup, making each assertion
  highlight exactly what the operation changed.
- No test file holds a copy of another file's stateful test double —
  one used by a second test file in its interface's domain, or
  outside that domain, lives under the entry point and passes its
  compliance suite.

MISAPPLICATIONS:
- Incomplete defaults — a builder that requires callers to set most
  fields before use because the defaults aren't realistic enough to
  stand alone. Every test still specifies five fields, just through
  a different API.
- Premature extraction — a builder for a type used in only one test,
  adding indirection without earning the "highlight the difference"
  benefit. A type nested in a value another builder constructs is
  used wherever that builder is (step 3).
- Test-specific state methods instead of domain states —
  "ForTestUserCreation" instead of "Persisted." State methods should
  name what the domain recognizes, not what a specific test needs.
SKIP WHEN: Take the first that fits:
1. A value a test changes inside a value another builder
   constructs: never skipped; the test passes an instance from its
   builder (step 3).
2. A value with few fields that a test passes on its own, as an
   argument, where inline construction already highlights the
   difference (a coordinate passed to a distance function): skip, in
   any number of test files.
3. A value constructed in only one test: skip — inline construction
   is sufficient.

---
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
