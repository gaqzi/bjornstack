# Time in Tests, step fixed-times-far-from-boundaries
TENET: Compute or Coordinate

3. Keep fixed times far from every boundary the outcome depends on,
   and assert on what the age decides, not on values worked out from
   today. When two boundaries sit too close together for a safe
   margin, test that decision under step 1.1 and keep the end-to-end
   test to what fixed data can show.
   - Good: the outcome cannot change whatever day the test runs; such
     as an order from years back checked to show as overdue, or a
     token that expires decades from now checked to be accepted.
   - Bad: a charge made two days ago checked to be in this month's
     statement, which fails on the first and second of each month.
