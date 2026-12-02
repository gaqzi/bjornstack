## convert-to-utc-on-entry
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
## keep-offset-people-read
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
