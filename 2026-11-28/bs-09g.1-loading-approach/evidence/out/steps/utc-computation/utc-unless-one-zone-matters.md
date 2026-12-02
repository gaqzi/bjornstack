# UTC Computation, step utc-unless-one-zone-matters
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
