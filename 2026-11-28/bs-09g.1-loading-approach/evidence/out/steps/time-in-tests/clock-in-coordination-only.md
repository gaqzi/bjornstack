# Time in Tests, step clock-in-coordination-only
TENET: Compute or Coordinate

2. Read the clock in coordination only. The code reads the current
   time once per piece of work, such as per request, per message or
   per pass of a loop, and passes that instant to every computation
   that needs it, so every decision can be tested as step 1.1 says.
   - Good: computations take the current time as an argument; such as
     a function that picks the overdue invoices given the invoices and
     "now", or a request handler that reads the clock once
     and hands the instant to pricing and to the audit record.
   - Bad: a computation reads the clock itself, so its tests need a
     controlled clock to see one boundary.
