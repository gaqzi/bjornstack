# Thin Vertical Slice, step needs-slice-zero
TENET: Many More Much Smaller Steps

1. **needs-slice-zero.** Decide whether the feature needs a slice 0:
   technical groundwork done before any business work starts. Ask
   whether the feature's path needs infrastructure, a runtime or a
   deploy path the codebase has never run, such as a new process, a
   message broker, a new kind of store or a scheduler. A new service
   or project counts: it is a deploy path the codebase has never run.
   When the path needs any of these, plan a slice 0 for what is new.
   A new implementation behind something already wired is ordinary
   new code: there is no slice 0, and the first story is slice 1, the
   feature's walking skeleton. Record the decision in the feature's
   design, and who made it.
   - Good: a slice 0 only for something the codebase has never run;
     such as the first cache server, a kind of store the codebase has
     not used before, or the first scheduled job.
   - Bad: a slice 0 for a new database table. The table is new; the
     database it lives in is already wired.
