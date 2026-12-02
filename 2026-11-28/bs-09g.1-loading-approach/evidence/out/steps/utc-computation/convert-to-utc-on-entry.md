# UTC Computation, step convert-to-utc-on-entry
TENET: Consistent Beats Correct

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
