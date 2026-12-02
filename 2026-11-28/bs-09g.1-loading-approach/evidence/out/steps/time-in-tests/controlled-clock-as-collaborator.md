# Time in Tests, step controlled-clock-as-collaborator
TENET: Compute or Coordinate

4. When step 1 sends a test to a controlled clock, the clock enters
   the code as any collaborator does: passed in where the coordination
   is built. A black-box test of time passing builds the program in
   the test, or starts it, with a clock the test controls. A date the
   domain itself defines, such as "run billing as of" or a policy's
   effective date, is input, not a test setting. Nothing in the
   shipped program reads a test setting to change the current time.
   - Bad: an environment variable that the service reads to override
     "now", present in production builds so that end-to-end tests can
     set it.
