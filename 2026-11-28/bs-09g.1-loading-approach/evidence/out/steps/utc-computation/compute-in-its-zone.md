# UTC Computation, step compute-in-its-zone
TENET: Consistent Beats Correct

3. Inside each computation, convert every value into the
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
