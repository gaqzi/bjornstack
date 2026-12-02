# Parameterized Test Structure, step step-1
TENET: Highlight the Difference

1. Prefer individual tests for 1-2 cases. When 3+ cases exercise the
   same operation with different inputs, parameterize.
   - The test: could a single test body handle every case without
     conditionals? If cases need fundamentally different setup or
     execution, they're separate tests, not one table.
