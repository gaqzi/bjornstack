# UTC Computation, step run-tests-in-other-zones
TENET: Consistent Beats Correct

6. Run the tests of every code path that reads the clock and turns
   the result into a date or a time of day with the machine's zone
   set east of UTC and again west of it.
   - Good: the real clock is read under a machine zone on each side of
     UTC; such as the whole suite run twice, with the machine's zone set
     to UTC+2 and to UTC-5, or each clock-reading test setting the
     process's zone to each side before it runs, so a path that leaves
     the clock in the machine's zone fails on the cases step 5 put on
     that side.
   - Bad: the tests and the machine are both set to UTC, so a path
     that never converts the clock passes.
