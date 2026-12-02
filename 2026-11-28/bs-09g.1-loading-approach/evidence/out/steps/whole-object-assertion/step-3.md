# Whole-Object Assertion, step step-3
TENET: Fail Early and Loud

3. Construct the expected value with the same builder that created the
   test input (Test Data Builders step 7). Apply only the overrides
   that represent the operation's intended effect — unchanged fields
   carry the builder's defaults.
   - When no builder exists, construct the expected value inline with
     all fields specified. If repeating every field across multiple
     tests creates noise, that's the signal to extract a builder (see
     Test Data Builders).
