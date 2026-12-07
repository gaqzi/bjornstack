# Parameterized Test Structure
TENET: Highlight the Difference

1. **individual-tests-for-few.** Prefer individual tests for 1-2 cases. When 3+ cases exercise the
   same operation with different inputs, parameterize.
   - The test: could a single test body handle every case without
     conditionals? If cases need fundamentally different setup or
     execution, they're separate tests, not one table.
2. **define-every-field.** Define every field in every case — inputs, expected values, and a
   case name that describes the situation and expected outcome. No
   implicit defaults, no omitted fields. The cases form a scannable
   grid where differences between cases jump out.
   - Case names describe the situation and expected outcome — they
     read as sentences and serve as specifications. "expired token
     returns authentication error" not "test3" or "error case."
   - Bad: a case that leaves out `expectedError` because it is empty;
     it looks like a case that set it empty on purpose.
   - A field's value may come from a builder with overrides (Test Data
     Builders): every field means every column of the case, not every
     field of the object a builder makes.
3. **encode-assertion-difference.** When assertion logic varies between cases, encode the difference
   as an assertion function — each case carries its own assertion
   and the test body calls it uniformly.
   - When it's unclear whether assertion differences warrant a
     function: if the assertion can be parameterized as expected
     values (step 2), prefer that. If the assertion needs different
     logic (error check vs value comparison vs side-effect
     verification), use an assertion function. When still unclear,
     ask: would removing the assertion difference make two cases
     identical? If yes, the difference belongs in an assertion
     function.
   - Success and error cases can share a table when they share the
     same input structure. The assertion function is what varies,
     not the shape of the case.
4. **one-test-body.** Write a single test body that executes identically for every case.
   No conditionals. The body is a template; the cases are the data.
5. **every-test-named-branch-free.** Every test, in a table or not, at any layer, is named as
   step 2 names a case, for its situation and expected outcome, and
   has no conditionals in its body; vary the data instead.

OUTCOMES:
- Case names read as specifications — scanning the case list reveals
  what behaviors are tested.
- All fields are visible in every case — a reviewer sees what differs
  without scanning boilerplate.
- The test body contains no branching logic.
- Each case failure is independently identifiable by its scenario name.
- Adding a new case requires only adding data, not changing code.

MISAPPLICATIONS:
- Conditional logic in the test body — a table where the body still
  branches on case fields. `if tc.expectError` or `switch tc.mode`
  hiding which path executed.
- Cramming dissimilar cases into one table — cases with
  fundamentally different setup forced into shared structure, hiding
  complexity instead of highlighting differences.
- Omitted fields via language defaults — cases that look identical
  when they differ because zero-value defaults hide meaningful
  distinctions.
SKIP WHEN: 1-2 cases — individual test functions are clearer. Cases
that don't share a single code path — they're separate tests.
Coordinator tests where each case tests a different collaborator's
failure — the Unit Testing strategy's N+1 pattern gives these their
own structure. Step 5 still applies to these tests.
