# UTC Computation: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### The intent: no surprises across zones and daylight saving

The point of this strategy is not UTC itself. It is that code which
handles time gives the same answer wherever it runs, whoever reads
the result, and whether or not a daylight saving change falls in
between. A stored value does not shift when a server moves to
another region. A date does not depend on the hour of the day the
code runs. A duration does not gain or lose an hour, or go negative,
because a clock was changed. UTC is the means for instants and dates:
it has no daylight saving, every library supports it, and most
systems already store it. A monotonic clock is the means for
durations.

### Why one default

Consistent Beats Correct asks for one default that every reader can
assume, with deviations visible. UTC is that default. The interesting
cases are the exceptions, and step 1 makes each one an explicit input
with a written reason, so a reader who sees a zone other than UTC
knows it was chosen. A computation that quietly uses local time is
exactly the difference Consistent Beats Correct warns about: the
reader cannot tell whether it is meant or accidental. UTC itself
needs no written reason, because it is the default. Any other reason
to deviate falls under Consistent Beats Correct and is stated once,
in the design document, in the same way.

Step 1 comes first because whose calendar a computation follows
decides what step 2 must keep at entry: a local time and its zone's
name, or UTC alone, plus an offset when a feature shows or judges the
source's clock. Converting first throws that away before anyone has
asked.

### Instants and calendars

In most languages two time values compare correctly whatever zones
they carry: they are the same instant or they are not. The trouble
starts when a value becomes a date, a week, a month or a time of day,
because that conversion uses the value's own zone. Two values that
agree as instants can disagree as dates. That is why steps 3 and 5
are about turning a time into a date or a time of day, and not about
comparisons.

Steps 2 and 3 overlap on purpose, and step 2 is the rule the rest of
the code relies on: stored values, comparisons, logs and output are
right only when every instant is UTC from entry. Step 3 is the second
line of defence, and it covers calendars only. It keeps a date from
depending on every caller having followed step 2, so a missed entry
point has to be missed twice before a date comes out wrong. A computation
that passes because of step 3 does not make step 2 optional.

### Relationship to Fail Early and Loud

Fail Early and Loud asks for problems to surface where they happen. A
mixed-zone computation raises no error: it gives the right answer most
of the day and the wrong one for the hours between UTC midnight and
local midnight. Tests written in UTC and run on a machine set to UTC
cannot see it. The clock is the entry point most often missed, because
many languages return the current time in the machine's zone, and
only a test that reads the real clock on a machine set elsewhere sees
it. Steps 5 and 6 are the two ways to make the mistake fail where
someone is looking. A zone east of UTC shows the mistake late at
night in UTC and a zone west of it early in the UTC morning, which is
why steps 5 and 6 each ask for both sides.

### Local values that stay local

A time a person chose by the clock on their wall, such as a meeting at
09:00 or a reminder every morning at 08:00, is a local time by
definition. Storing it only as UTC fixes the instant using today's
zone rules; if those rules change, the meeting moves. That is why step
1 keeps such values as local date and time plus the zone's name, and
step 2 leaves them alone. For a repeating time, each occurrence is
converted to UTC when it is needed, using the zone's rules for that
date.

An offset that arrives with an instant is different. It is not a
zone: it says nothing about daylight saving or about any other date.
It records what the clock at the source read at that one moment, and
that can be the point. When a letter was posted can matter more than
when it reached us, and a reader may need the time the sender saw.
The time something happened at its source and the time it reached
the system are two instants; keep the one the feature needs, or both.
Step 2 keeps such an offset beside the UTC instant. Code never uses a
kept offset for any instant but its own: no calendar arithmetic, no
other dates. Where a rule counts the date at the source, such as a
deadline judged by the postmark, the design document names that
rule, and the date is read in the kept offset at that instant. That
is safe because daylight saving only changes the offset of other
instants.

### Edge cases

- Code whose callers are unknown, such as a library function that
  groups values by week, cannot answer step 1's question itself. It
  takes the zone as an input and leaves the choice to its caller.
- Output read by both people and programs, such as log lines that a
  collector also parses, counts as output for programs.
- A value that arrives with no zone at all, such as a database column
  without one or a timestamp in a CSV file, cannot be converted until
  it is given one. Its zone is the one the source's contract names;
  when the contract names none, that is a gap in the contract, not a
  reason to assume the machine's zone.
- Calendar arithmetic in a named zone, such as "the same time
  tomorrow", belongs to step 1's computations: across a daylight
  saving change a local day is 23 or 25 hours long. A local time that
  does not exist or occurs twice on that day needs a stated rule in
  the same design document, and a test at a moment inside the
  transition hour.

### Language quirks

Some languages' time values carry a zone; others carry none and leave
the zone to convention. Where values carry none, the protocol for that
language states that they are UTC and makes it true at the entry
points in step 2, since nothing in the value will say so. Most test
runners take the machine's zone from the environment, which is how
step 6 is done.

Some languages' defaults break the intent in ways that are easy to
miss, and the protocol for each says how the steps get around them.
Some that protocol authors must plan for:

- Go: a time read from the clock carries a second, monotonic reading
  that is used only to measure elapsed time and is not affected by
  changes to the system clock. Converting the time to UTC, or to any
  other zone, removes that reading, and the difference between two
  times falls back to the wall clock when either lacks it. A duration
  measured from converted readings jumps, or goes negative, when the
  system clock is adjusted.
- Python: a datetime with no zone, called naive, is what the current
  time comes back as unless a zone is asked for, and it holds the
  machine's local time. Many methods treat a naive value as local
  time, and subtracting two naive values works on the clock face, so
  an interval across a daylight saving change is an hour off. Two
  values that carry the same named zone subtract on the clock face
  too; only values in UTC, or in different zones, are subtracted as
  instants.
- JavaScript: a Date holds a UTC instant, but its basic methods for
  reading a date or a time of day work in the machine's zone, and an
  ISO date-and-time string without an offset is parsed as local time
  while an ISO date-only string is parsed as UTC.

### Cross-references

- **Scrub on Entry** (FEAL): converting to UTC happens at the same
  entry point where Scrub on Entry builds the domain object, so the
  domain object holds UTC from the start.
- **Boundary Communication**: a time value in a boundary's contract is
  part of that contract; the contract states that it is UTC, or names
  the zone when step 1 keeps it local.
- **Say It Once**: a comment saying "always UTC" is a rule the code
  relies on; steps 2 and 3 are how the code enforces it, as Say It
  Once step 4.1 asks.
- **Test Data Builders**: a builder's edge cases can include timestamps
  in other zones (TDB step 6); step 5 says which moments those edge
  cases need when the type reaches a computation turning times into
  dates.
- **Time in Tests**: it says how a test gets its times, from data or
  from a controlled clock; steps 5 and 6 here say which moments and
  machine zones those times need.
