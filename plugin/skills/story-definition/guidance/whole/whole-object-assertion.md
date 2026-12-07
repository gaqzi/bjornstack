# Whole-Object Assertion
TENET: Fail Early and Loud

1. **assert-complete-object.** Assert against the complete expected object, not selected fields.
   When an operation returns or modifies a structure, compare the full
   result to a fully-specified expected value — every unchecked field
   is a silent failure waiting to happen.
   - Good: every field is either checked or explicitly accounted for;
     such as an exact comparison against a fully specified expected
     value, or a full comparison where a generated ID was captured,
     verified, and substituted (step 2).
   - Bad: asserting only the status and total of an order that has ten
     fields.
   - The compared value is the subject's whole state, including what
     it changes besides its return value, such as stored data, emitted
     events or a URL, each as a nested part of the value. Make the
     state of code you design readable as one value; when it can't
     be, change that design rather than asserting on its parts. A
     single value, such as a number or the element that has focus in
     an interaction test, is the same comparison with one field. For
     state held outside the code's own values, such as a rendered
     page, a running process or a real store, read it, through what
     the test's layer may touch (in a black-box test, the public
     interface: Black Box Integration step 1), into the expected
     value's shape before comparing; when such a subject's
     inputs can't be passed as one argument, apply them through its
     real interface from the same value. In a coordinator's unit
     test, what reaches a double follows Unit Testing step 3.6.
   - Compare once per test. A test that seems to need a second
     comparison is missing a field in the compared value: add it.
     The checks step 2 makes while preparing a field are part of
     that one comparison, best kept inside the helper it describes.
2. **deterministic-fields.** Make every field in the result deterministic so whole-object
   comparison is possible. Prefer approaches higher in this hierarchy:
   - **Inject a controlled source**: replace the non-deterministic
     source (clock, UUID generator) with one the test controls. The
     expected value uses the same deterministic value. Strongest
     coverage — the exact value is checked.
   - **Capture and verify**: when injection isn't feasible, let the
     real source run. Capture the value from the actual result, verify
     it meets expectations (non-zero, changed from input, within valid
     range), then substitute it into the expected object for
     whole-object comparison. This checks that the value was produced
     correctly *and* that all other fields match.
   - **Zero both sides**: when neither injection nor meaningful
     verification is possible, check that the field is populated,
     then zero it on both actual and expected before comparison.
     Weakest — a bug that produces the wrong value passes silently.
   - Can the non-deterministic source be passed as a parameter? If
     yes, inject it. If unclear, check whether the source is created
     inside code you own (inject) or inside a third-party dependency
     (capture or zero). If still unclear, present the tradeoff:
     injection checks the exact value, capture-and-verify checks
     validity, zeroing only checks presence.
   - The test should make the chosen approach explicit. A helper that
     captures, validates, and substitutes in one step prevents the
     "forgot to check it actually changed" failure mode.
3. **expected-from-same-builder.** Construct the expected value with the same builder that created the
   test input (Test Data Builders step 7). Apply only the overrides
   that represent the operation's intended effect — unchanged fields
   carry the builder's defaults.
   - Write each override as a literal, or as a value the test itself
     set up (an input, a double's response, a value captured per step
     2), never computed from them: a helper that computes the expected
     value reimplements the code under test.
   - When no builder exists, construct the expected value inline with
     all fields specified. If repeating every field across multiple
     tests creates noise, that's the signal to extract a builder (see
     Test Data Builders).
4. **prove-default-first.** Where the compared value is built from builders, the first test in
   each test file proves the default:
   1. The default input is the bare builders' values, and, for a
      coordinator, a bare builder's value as every double's response,
      except as the bullet below changes them. An argument with no
      builder takes a realistic value the test names once. For a
      coordinator the default holds the responses; each test sets up
      from them only the calls it expects (Unit Testing step 3.3). A
      stateful double's default is the state it starts with, from its
      builders, and the default expected value holds the state it ends
      with.
   2. The default expected value is the compared value's builders
      with only the overrides that default input calls for.
   3. Both are functions in the file (Test Data Builders steps 2
      and 5).
   4. The first test runs the code under test on the default input
      and compares the result with the default expected value. Make it
      pass, with every collaborator doubled for a coordinator, before
      any other test.

   For a coordinator this test is its happy-path test (Unit Testing
   step 3.4), not one more. Every other test starts from these
   defaults, so its overrides mean only what differs.
   - When a value in the output could have come from either of two
     places in these defaults because they hold the same value, such
     as two doubles' responses, a response and an input, two fields
     of one input, or one field in each, change one of them as part
     of that default, and the expected value with it, so the output
     traces to each. Leave values the domain requires to match, such
     as the ID a lookup is called with and the ID of the record it
     returns. The changed input or response lives in a function in
     the file beside the default expected value, so every test starts
     from it.

OUTCOMES:
- Every field is either fully checked or explicitly accounted for — no
  field is silently ignored.
- Non-deterministic values don't prevent whole-object comparison —
  they're controlled at their source or explicitly excluded.
- Deviations between expected and actual are visible whether they occur
  in intended changes or in fields the operation shouldn't have touched.
- Each test makes one comparison, against an expected value whose
  overrides are literals or values the test set up.
- Each test file whose compared value is built from builders opens
  with a test that proves the default against the code under test.

MISAPPLICATIONS:
- Whole-object assertion on a type with volatile metadata (database
  row versions, system-generated timestamps) without injecting,
  capturing, or zeroing those fields — the assertion is flaky, not
  thorough.
- Asserting on serialized representations (JSON string comparison)
  when the language provides structural comparison — field ordering
  and formatting differences create false failures.
SKIP WHEN: The output shares no structural relationship with the
input — the operation is a transformation between unrelated types, not
a mutation, and field-by-field assertion of the transformed properties
is clearer. Or when the whole compared state (step 1), what the
subject changes besides its return value included, has only 1-2
fields — there's nothing to silently miss.
