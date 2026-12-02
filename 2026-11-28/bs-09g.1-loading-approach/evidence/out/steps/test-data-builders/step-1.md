# Test Data Builders, step step-1
TENET: Highlight the Difference

1. Define a builder per domain type that produces a complete, valid
   instance with production-realistic defaults for every field — not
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
