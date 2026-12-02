# UTC Computation, step keep-offset-people-read
TENET: Consistent Beats Correct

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
