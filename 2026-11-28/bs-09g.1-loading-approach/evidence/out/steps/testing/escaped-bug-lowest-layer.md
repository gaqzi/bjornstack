# Test Layer Selection, step escaped-bug-lowest-layer
TENET: Don't Fly Blind

5. When a bug escapes to a higher layer, add a test at the lowest layer
   that would have caught it. A production bug that a unit test could
   catch becomes a unit test, not another integration test. If no lower
   layer could catch it, the bug is genuinely about integration — add
   the test where it's visible.
   - Bad: a production bug in a pure function fixed with another
     integration test.
