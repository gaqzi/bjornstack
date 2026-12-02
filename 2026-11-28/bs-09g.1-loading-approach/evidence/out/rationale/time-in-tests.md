# Time in Tests: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Why fixed data comes before a controlled clock

A controlled clock is the first tool many reach for, because it makes
any test about time possible. It also costs the most: every
coordination that reads the time needs a way to take a clock, the
test has to set it before the system starts, and an end-to-end test
often ends up with a setting in the shipped program that changes
"now". Most tests about time do not need any of that. A decision
about time is a computation, and Compute or Coordinate already asks
for it to take its inputs as data. What is left is seeing the system
act on old or new data, and data dated far from today shows that
without touching the clock.

A controlled clock earns its cost when time passing is the subject:
the order of states over a policy's term, or how retries space out.
There, fixed data shows each state but not the movement between them.

A unit test of a coordinator that reads the clock still replaces the
clock with a fixed double, as Unit Testing asks for any collaborator.
That double never moves; it is not the controlled clock of step 1.3.

### Choosing the margin

A margin is safe when no day the test could run on moves the data
across a boundary. One boundary is easy: date the data years away
from it. Two boundaries close together, such as a trial that has ended
but is still inside its grace period, leave no such margin, which
is why step 3 sends that decision to a test that passes the times in.

### Cross-references

- **UTC Computation**: steps 5 and 6 there say which moments and
  machine zones a test of a time-to-date computation needs; this
  strategy says how the test gets its times at all.
- **Unit Testing**: a computation given the current time as data is
  tested as Unit Testing says, with no clock to set up; a coordinator
  that reads the clock gets a fixed double like any collaborator.
- **Test Data Builders**: a test whose subject is age sets the time on
  the builder itself, at step 3's margin, rather than relying on the
  builder's default.
