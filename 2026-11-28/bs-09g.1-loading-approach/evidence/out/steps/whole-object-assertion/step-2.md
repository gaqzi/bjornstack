# Whole-Object Assertion, step step-2
TENET: Fail Early and Loud

2. Make every field in the result deterministic so whole-object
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
