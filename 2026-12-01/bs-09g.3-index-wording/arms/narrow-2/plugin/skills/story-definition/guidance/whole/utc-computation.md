# UTC Computation
TENET: Consistent Beats Correct

1. **utc-unless-one-zone-matters.** Every computation that turns a time into a date or a time of day
   uses UTC, unless its result is read against one person's or one
   place's clock, so that someone in another zone would need a
   different answer. Then that zone is an input of the computation,
   times set by that clock are kept as local date and time plus the
   zone's name, and the feature's design document says once which
   zone and why.
   - Good: UTC wherever no one zone's clock is the point; such as log
     files rotating by UTC day for programs and on-call staff in
     several zones, or a daily quota that resets at UTC midnight for
     users all over the world.
   - Good: one clock that matters becomes an input, with the reason
     written once; such as opening hours that follow the shop's zone,
     so "is the shop open now?" takes `Pacific/Auckland` as an
     argument, or a clock fixed by a contract or a law: settlement days
     follow the exchange's city because its rules say so, and invoices
     are dated by the seller country's calendar because its tax law
     does.
   - Good: a time set by a clock is kept as local date and time plus
     the zone's name; such as a meeting set for 09:00 in Auckland next
     March, or a reminder every morning at 08:00, each occurrence
     converted to UTC when it is needed.
   - Bad: the server's own zone decides the date because that is where
     it runs.
2a. **convert-to-utc-on-entry.** Convert every instant to UTC where it enters your code: parsed
   input, values read back from storage, and the clock. Asking the
   clock for the time is reading an input. Values that step 1 keeps
   as local time plus a zone name stay as they are. An input can
   carry when something happened at its source, a different instant
   from when it reached the system; when a feature uses the source's
   time, the design document says which of the two it keeps. Elapsed
   time and timeouts within one process are measured with a monotonic
   clock, one that setting the system time does not move, and its
   readings are not instants and are never converted. A deadline that
   is stored or sent to another process is an instant.
   - Good: every instant is UTC from the moment it enters, whatever its
     source; such as a command that reads the clock, converts the
     result to UTC and passes that on, or `2026-03-02T01:30:00+02:00`
     from a request that becomes `2026-03-01T23:30:00Z` when it is
     parsed.
   - Bad: timestamps are converted to UTC when written to storage, but
     the current time is passed on in the machine's zone.
2b. **keep-offset-people-read.** When a feature shows people, or a rule the design document names
   judges, when something happened on its source's clock, keep the
   offset that time arrived with as a value of its own beside the UTC
   instant, and say once in the design document which times keep it
   and why. Offsets nobody reads that way, such as those on logs from
   servers in several regions, are dropped.
   - Good: an offset people read the time by is kept beside the
     instant; such as a photo's capture time from the camera stored as
     `2026-03-02T07:00:00Z` with `+02:00`, so the album shows it was
     taken at 09:00 where it was taken, or a chat message stamped by
     the sender's phone, so a reader sees it was written at 03:00 on
     the sender's clock.
3. **compute-in-its-zone.** Inside each computation, convert every value into the
   computation's zone before turning it into a date or a time of day:
   UTC, the zone step 1 made an input, for a value kept local the
   zone stored with it, or for a rule step 2 names, the offset kept
   with that value, at that value's own instant only. Never rely on
   the zone a value happens to carry.
   - Good: the computation converts into its own zone itself; such as
     a week-grouping function that converts each entry and the current
     time to UTC, then works out their weeks, or "is the shop open
     now?" converting the current time into the zone it was passed.
   - Bad: the week-grouping function trusts its callers to have
     converted, so the one caller that forgets mixes two zones.
4. **local-time-only-for-people.** Show local time only to people, converted as the last step before
   output, into the viewer's zone passed in, or into the offset step 2
   kept for a time shown on its source's clock. Output that programs
   read is UTC with the offset written out, the instant written in
   the offset step 2 kept, or local time with its zone
   name for values step 1 keeps local.
   - Good: only people see local time without its zone; such as a page
     that shows each entry in the reader's zone while the file behind
     it stores `2026-03-01T23:30:00Z`, or a calendar export that writes
     the Auckland meeting as `2027-03-10T09:00` with
     `Pacific/Auckland`.
   - Bad: a local time is written to a file without its zone and later
     parsed back to compute with.
5. **test-east-and-west.** Test every computation that turns a time into a date or a time of
   day with values from a zone east of the computation's zone and one
   west of it, each at a moment that falls on different dates in the
   two zones.
   - Good: each test's moment falls on different dates in its zone and
     the computation's; such as a week-grouping test in UTC where the
     current time is 00:30 on a Monday at UTC+2, still Sunday in UTC,
     and another at 21:00 on a Sunday at UTC-5, already Monday in UTC,
     or an invoice-dating test in the seller's Stockholm zone with
     `2026-12-31T23:30:00Z`, already the new year there, and
     `2027-01-01T00:30:00+03:00`, still the old year there.
   - Bad: every test builds its times in UTC, so a computation that
     relies on the values' own zone passes.
6. **run-tests-in-other-zones.** Run the tests of every code path that reads the clock and turns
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

OUTCOMES:
- Every computation that turns a time into a date or a time of day
  uses UTC, or a zone it takes as an input with the reason written
  down once, or, for a rule the design document names, a value's
  kept offset at its own instant.
- Every instant is UTC from the point it enters the code, the current
  time included, unless step 1 keeps it local with its zone name.
  An offset kept beside an instant is a value of its own, kept only
  where the design document says people read the time by it or a
  named rule judges it.
  Durations within one process come from a monotonic clock.
- Changing the zone the inputs carry, or the zone the machine is set
  to, changes no stored value and no computed result, apart from
  values step 1 keeps local, offsets step 2 keeps and the results a
  named rule reads in them, and output for people.
- Local time without its zone name appears only in output for people.
- Every computation that turns a time into a date or a time of day
  has tests on both sides of its zone, and every path that reads the
  clock for one runs under a machine zone east and west of UTC.

MISAPPLICATIONS:
- Converting some entry points and not others. Values from storage
  agree with each other and the clock does not, so the code is wrong
  for a few hours on either side of every boundary and right the rest
  of the time.
- Keeping UTC for a computation whose meaning is local.
  Examples:
  - A "daily" report cut at UTC midnight for users who all live in one
    city nine hours away, so their day ends in the middle of their
    afternoon.
  - A future appointment set by local clock time stored only as UTC.
    If the zone's rules change before the appointment, the stored
    instant no longer matches the time the person chose.
- Dropping an offset people read the time by, such as a photo's
  capture time stored as UTC alone, so the album shows a time the
  camera's clock never read.
- Using a kept offset as a zone, such as adding a day to a time in its
  kept offset to get "the same time tomorrow", which is an hour off
  across a daylight saving change.
- A calendar date with no time, such as a birthday or an invoice date,
  turned into midnight UTC. Shown west of UTC it becomes the day
  before. A date with no time is not an instant and stays a date.
- Durations and timeouts measured as the difference between two
  readings of the system time, in UTC or any zone: elapsed time has
  no zone, and such readings jump when the system time is set.

SKIP WHEN: The code never turns an instant into a date or a time of
day and measures no elapsed time: it only handles calendar dates
that have no time, or passes a timestamp on without reading it.
