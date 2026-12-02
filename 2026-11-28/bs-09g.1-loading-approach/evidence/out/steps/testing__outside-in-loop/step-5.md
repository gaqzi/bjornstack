# Outside-In Development Loop, step step-5
TENET: Many More Much Smaller Steps

5. Design the unhappy path. Review the feature for failure scenarios
   that need intentional handling — user-facing error messages, graceful
   degradation, designed error responses. If the mechanical propagation
   from the happy path is acceptable, the feature is done. If a failure
   scenario needs designed behavior, write one integration test that
   proves errors reach the user through the full stack, then run steps
   2–4 again.
   When an existing test already covers the same failure scenario,
   prefer reusing it over adding a new one.
   - Good: the failure scenario gets one integration test, not one per
     cause; such as a new test that the user sees a designed error when
     the fraud service is unreachable, or an existing failure test
     whose data is tightened to sit just outside a new boundary.
   - If the "error handling" introduces new business logic (new
     thresholds, fallback behaviors, alternative flows), it's a
     separate feature — give it its own loop from step 1.
   - Bad: adding "let payments under $5 through when the fraud service
     is down" as the payment feature's error handling.
