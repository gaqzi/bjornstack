# Time in Tests, step how-tests-get-times
TENET: Compute or Coordinate

1. Name what the test must show about time, then pick how the test
   gets its times. Take the first that fits:
   1. The test shows a decision that depends on the time, such as
      whether a trial has ended or which billing period a charge falls
      in. The
      decision is a computation: pass the current time and the other
      times in as data and test it there, with no clock.
   2. The test shows the system acting on data of some age, such as an
      expired coupon refused at checkout. The age comes from data the
      test supplies: an input's own timestamp, or stored state the test
      builds before the system starts. Build that data with fixed
      times and let the system read the real clock.
   3. The test shows behaviour that unfolds as time passes, such as an
      insurance policy across its whole term, a retry schedule, or a
      session expiring while it is open. Control the clock: the test
      sets it and moves it forward.
