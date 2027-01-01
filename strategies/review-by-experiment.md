# Review by Experiment
TENET: Don't Fly Blind

1. **plant-mutants.** As the reviewer of a story's diff, plant three
   mutants, one at a time. A mutant is a one-line change to any
   production line the diff touched that decides an outcome. When no
   input can tell a mutant from the original, plant another in its
   place, so that three remain. Run the test suite on each. Report only
   the mutants the suite still passes on, each as an input no test
   covers on which the mutant and the story differ, the result the
   story asks for as expected, and the mutant's result as actual.
   Revert every mutant before you report, so the diff is unchanged.
   - Good: the line decides an outcome; such as "at least 2" turned
     into "more than 2", or a returned failure turned into success.
   - Bad: a reworded log message, which decides nothing.
2. **break-each-claim.** As a reviewer who did not watch the change
   being written, try to break each claim of the story with concrete
   inputs, and run them. Report each failure as input, expected and
   actual. Remove the inputs you added before you report.
3. **check-left-mutants.** As the reviewer, when the author hands over
   mutants they left uncaught, each with a reason, read every reason. A
   reason does not hold when either of these is so:
   - an input exists on which the mutant and the code differ, and the
     difference breaks a rule of the story or is a failure somebody would
     meet;
   - nothing needs the code, so it should have been removed.

   Report each reason that does not hold as a finding on its line: the
   input, the result the story asks for and the mutant's result, or what
   shows that the code is not needed. Say nothing of a reason that holds.

OUTCOMES:
- Each mutant reported comes with an input that shows what no test
  would signal.
- Each claim of the story that fails is reported with an input that
  breaks it.
- Each reason for a left mutant that does not hold is reported with an
  input, or with what shows that the code is not needed.
- The diff is the same after the review as before it.

MISAPPLICATIONS:
- Mutants planted by hand by the change's author, who already knows what
  the suite checks. A tool may plant them for the author, as what it
  plants does not depend on what the author knows.
- A missed mutant reported without an input, so no one can turn it into
  a test.

SKIP WHEN: The change touches nothing that runs, such as a document
only people read.
