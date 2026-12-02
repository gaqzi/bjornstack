# Isolated Test Execution, step step-2
TENET: No Shared Fate

2. Use factories for test setup, not fixtures or shared state. Each test
   calls a factory that creates its scoped identity and any required
   state. Factories are invoked per-test — no package-level mutable
   variables, no suite-level setup, no test-file-level initialization
   that produces mutable state shared between tests. (Package-level
   constants and read-only configuration are fine — shared immutable
   state doesn't create coupling.)
   - Bad: a user created once in suite setup that several tests
     modify.
