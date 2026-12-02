# Isolated Test Execution, step step-4
TENET: No Shared Fate

4. Validate parallel safety. Tests must pass when run concurrently with
   arbitrary other tests, on a database containing arbitrary other test
   data. If a test fails only when run alone (requires a clean database)
   or only when run with specific other tests (data collision), the
   scoping from step 1 is incomplete.
   - When a parallel failure occurs: identify which data the failing test
     reads or writes that isn't scoped under its unique identity, and
     scope it.
   - Clearing the database before a test run is fine — it resets
     accumulated data without affecting per-test isolation. Do not clear
     between individual tests or after a run — inter-test clearing is
     infrastructure isolation (not data scoping), and post-run data is
     valuable for debugging failures.
