# Tidy or Change, step step-5
TENET: Many More Much Smaller Steps

5. In a structural changeset, confirm tests pass without modification — if
   a test needs updating, behavior changed.
   - Good: the test logic stays the same; such as tests that pass
     untouched, or tests whose only edits are references renamed along
     with the type they name.
   - Bad: a tidy changeset that changes an assertion or a test's setup.
