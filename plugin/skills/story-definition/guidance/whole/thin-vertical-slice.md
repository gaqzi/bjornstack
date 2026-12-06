# Thin Vertical Slice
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
3. **one-slice-not-split.** Decide how the business work is cut into
   slices. A slice is one story that delivers one thing of value.
   Slice 0 (step 1) and a cut by layer (case 3) are the exceptions,
   each used only when its own condition holds. A vertical slice
   crosses every layer the feature touches; a horizontal slice is one
   layer. Ask of the whole feature, then again of each slice a case
   makes, and take the first case that fits. Slice 1 is the first
   slice the business work is cut into; when case 1 or 2 cuts slice 1
   again, the first slice of that cut is slice 1, however many times
   it is cut.
   1. It has parts someone can use apart, such as kinds, cases or
      triggers: each part is its own vertical slice, the most wanted
      first.
   2. It is too large to review, and the user does it in several
      actions or it covers many of something: cut it along what the
      user does (ask, wait, receive) or by how much it covers (one
      tenant, then all).
      Each slice still crosses every layer and stops at a point the
      user can see, like a page saying it will reload when the result
      is ready.
   3. It is too large to review and no such cut is left. When it is
      slice 1, or the whole feature that would become slice 1, it
      stays one vertical slice: slice 1 may be larger than the sizes
      below, because it also carries the scaffolding later slices
      build on. Any other slice: cut it by layer, behind a flag.
      Nothing reaches the user until the last of these slices lands.
   4. Otherwise it stays one slice; for the whole feature, that is
      slice 1.

   Too large to review depends on the work: about 500 changed lines
   for ordinary application code with its tests; about half that for
   code that handles money, security or concurrency; more for
   generated code or test data. When a slice mixes kinds, use the
   smallest; judge other kinds against these. Record the cut in the
   feature's design, and who made it. When the feature is split, mark
   each slice as slice 0, vertical or horizontal, and for each cut
   made because something was too large to review, say why.
   - Good: each slice crosses every layer and ends where the user sees
     something; such as refunds cut into full, partial and exchange,
     with full refunds first, or a slow report cut into asking for it
     and receiving it.
   - Bad: the CSV export of yesterday's orders split into an endpoint
     that returns an empty file and a later slice that fills it. It
     is one part and small enough to review, so it is one slice.
4. **slice-one-useful-sooner.** When step 3 splits the feature, make
   slice 1 the first thing someone can use: the most wanted part, or
   the first thing the user does in that part. It shows use, not just
   wiring, and stops at a point the user can see, even though it does
   less than was wanted.
   It lands sooner than the whole feature would, so you see what works
   before building the rest. Slice 1 is never cut by layer (step 3,
   case 3). Later slices each add the next thing the user does, or
   the next part.
   - Good: slice 1 is usable and leaves the rest out; such as reports
     for three kinds of account where slice 1 covers one kind, or a
     report request that ends on a page saying it will reload when the
     report is built, before anything builds it.
   - Bad: slice 1 is only the storage for the feature, and nothing
     anyone can use. This is about the slice, not the changes inside
     it: landing the storage as its own change within slice 1 is
     still a valid small step.

OUTCOMES:
- A slice 0 exists only for a feature whose path needs infrastructure,
  a runtime or a deploy path the codebase has never run, and it
  contains no business work.
- The feature's design records whether it has a slice 0 and how it
  is cut, and who made each decision. A split marks each slice as
  slice 0, vertical or horizontal, and says why each cut made because
  something was too large to review was needed.
- Slice 0, when there is one, shows its new path working end to end in
  a way someone can see.
- A feature that one slice delivers lands as one slice.
- When a feature has more than one slice, slice 1 is usable by someone
  it was built for, stops at a point they can see, crosses every layer
  the feature touches, even when it is larger than the size limits,
  and lands before the rest of the feature.

MISAPPLICATIONS:
- A slice 0 in front of ordinary work. The feature follows paths the
  codebase already has, but a setup story comes first anyway, and it
  delivers nothing the next story couldn't have built for itself.
- A slice 0 that grows past wiring.
  Examples:
  - The first piece of business work rides along because the path is
    already there.
  - Every layer is set up in full, with routes, settings and helpers
    that nothing passes through yet.
- A feature that one slice delivers, split anyway. Each piece is too
  small to use, and the split only adds stories to review and land.
- A missing split. The request has parts someone could use apart, or
  one part too large to review, and slice 1 carries all of it, so
  nothing is seen working until all of it is done.
- A cut by layer where a cut by part, by what the user does or by
  coverage would do. Each slice is one layer, and nobody can use any
  of it until the last lands.
- Slice 1 cut by layer because its estimate is over the size limit.
  Its first layers give nobody anything, and the path is not proven
  until the last lands; slice 1 is allowed to be larger instead.
- A slice 1 cut so thin that nobody can use it: a part that only
  makes sense once the next slice lands, or a first thing the user does
  that ends where they see nothing.

SKIP WHEN: The change is not a feature someone will use, such as a
bug fix or a structural change. Tidy or Change covers how to sequence
a structural change.
