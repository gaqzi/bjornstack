# Test Layer Selection, step push-tests-down
TENET: Don't Fly Blind

2. Push tests down to the cheapest layer that catches the failure. Unit
   tests are fast and precise — if a bug can be caught by testing a
   function in isolation, don't test it through an integration test.
   Integration tests are slow and broad — reserve them for behavior that
   unit tests can't see.
   - Good: the test sits at the cheapest layer that sees the failure;
     such as a unit test for a rounding error in a price calculation,
     or an integration test for a handler that is wired to the wrong
     collaborator.
   - Bad: an integration test for every input variation of a pure
     calculation.
