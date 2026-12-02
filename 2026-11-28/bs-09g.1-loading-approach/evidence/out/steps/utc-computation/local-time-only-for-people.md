# UTC Computation, step local-time-only-for-people
TENET: Consistent Beats Correct

4. Show local time only to people, converted as the last step before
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
