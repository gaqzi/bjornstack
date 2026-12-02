# Isolated Test Execution, step step-3
TENET: No Shared Fate

3. Default factories to deterministic, production-realistic data. Given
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
