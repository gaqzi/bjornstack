# UTC Computation, step test-east-and-west
TENET: Consistent Beats Correct

5. Test every computation that turns a time into a date or a time of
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
