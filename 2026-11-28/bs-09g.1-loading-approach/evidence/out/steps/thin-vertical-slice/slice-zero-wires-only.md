# Thin Vertical Slice, step slice-zero-wires-only
TENET: Many More Much Smaller Steps

2. **slice-zero-wires-only.** Limit slice 0 to proving the new thing is
   wired end to end. It is done when it shows the new path working end
   to end, in a way someone can see; how it shows that is open. It
   does no business work: the work the feature exists for starts in
   slice 1.
   - Good: the new path carries something and nothing more; such as a
     message that is sent, received and logged by a worker that does
     nothing else with it, or a new project that builds, deploys and
     answers a health check.
   - Bad: since the message already reaches the worker, slice 0's
     worker also does the first part of the real job.
