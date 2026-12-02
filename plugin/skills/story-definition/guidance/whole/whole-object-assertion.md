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
     verification is possible, zero the field on both actual and
     expected before comparison. Assert the field is populated
     separately. Weakest — a bug that produces the wrong value passes
     silently.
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
   - When no builder exists, construct the expected value inline with
     all fields specified. If repeating every field across multiple
     tests creates noise, that's the signal to extract a builder (see
     Test Data Builders).

OUTCOMES:
- Every field is either fully checked or explicitly accounted for — no
  field is silently ignored.
- Non-deterministic values don't prevent whole-object comparison —
  they're controlled at their source or explicitly excluded.
- Deviations between expected and actual are visible whether they occur
  in intended changes or in fields the operation shouldn't have touched.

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
is clearer. Or when only 1-2 fields exist on the type — there's
nothing to silently miss.
