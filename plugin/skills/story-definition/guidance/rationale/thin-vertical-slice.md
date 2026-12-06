# Thin Vertical Slice: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Two concerns, two slices

A feature's first slice can be asked to do two different jobs. One is
groundwork: proving that new infrastructure, a new runtime or a new
deploy path, one the codebase has never run, is connected end to
end. The other is business work: doing a first useful part of
what the feature is for. Mixing the two makes the first slice too
large to check, or too thin to be useful. Slice 0 takes the first job
and slice 1 the second, and slice 0 exists only when there is
groundwork to do.

"Too large" for slice 0 means doing business work. For slice 1 it
means carrying parts someone could use apart. "Too small" for slice 1
means nothing anyone can use. A feature can fail by being split when it
should not be, or by not being split when it should; step 3 checks
both.

### Vertical first, by layer last

A cut by part, by what the user does or by coverage keeps every slice
something the user can see working, so each one is checked against what
was wanted. A cut by layer gives nobody anything until its last layer
lands, so it comes last, for a piece that cannot be made smaller any
other way. Too large is measured by what a reviewer can read with care.
Code that handles money, security or concurrency needs closer reading,
so less of it fits; generated code and test data need less, so more
fits. Code is cheap to produce in bulk, but a large change is rarely
good, and small steps keep the work from running ahead of what has
been checked.

Slice 1 is never cut by layer. It is the walking skeleton: it proves
the feature's path end to end and sets the pattern later slices copy,
and a layer of it proves neither. The first real slice is usually
larger than later ones, because it carries the feature's first
scaffolding, so it may go past the size limits rather than be cut.

### Serving Many More Much Smaller Steps

Each slice is a step that can be landed and reviewed on its own.
Slice 0 is the smallest thing that proves the new path works: wired
but inert, which the tenet's rationale counts as a valid small step.
Slice 1 is the walking skeleton that rationale names: the first
deployable step on the feature's path. It lands a useful part of the
feature before the rest exists, so the next slices are shaped by what
was learned from it. Splitting a feature that one
slice delivers adds steps without making any of them cheaper to
review or reverse, which is why step 3 keeps it whole.

### Serving Consistent Beats Correct

Slice 0 is the plumbing every later story builds on, and the first
code to use new infrastructure, a new runtime or a new deploy path is
the pattern the rest copy.
Consistent Beats Correct notes that in new work the first module sets
the pattern, so it needs deliberate review. Kept lean and apart from
business work, slice 0 is small enough to check that it points in the
right direction. A large slice 0 lets in habits nobody thought
through, and later stories build on them.

### Relationship to the Skeleton step of story definition

This strategy and the story-definition skill's Skeleton step both
start with a thin story that proves a path end to end, and add no
setup story when the path already exists. Slice 0 proves new
infrastructure, a runtime or a deploy path, and does no business
work, so it can ship but gives no user anything new. Slice 1 is the
feature's walking skeleton: the thinnest pass that proves the
feature's path, working end to end for the business side, fleshed
out by later slices when step 3 splits the feature. When step 3 cuts
by what the user does, slice 1 may be only the first thing the user
does in a part, such as asking for a report and seeing that it is
being built. With no slice 0, the first story is slice 1.

### Where the terms come from

Slice 0 matches the practice of "iteration zero". Limiting it to a
path that needs something the codebase has never run, and ending it
in a path visibly working, answers George Dinwiddie's criticism that
iteration zero produces no working software. Slice 1 matches
Cockburn's walking skeleton and the first row of Jeff Patton's story
map: the thinnest end-to-end slice of real function, fleshed out by
later slices when step 3 splits the feature. Hunt and Thomas's tracer
bullets sit between the two: thin code that does a little real work,
kept and grown.

### Cross-references

- **Tidy or Change**: when existing code must be reshaped before a
  slice can reach it, that reshaping is a structural change that lands
  before the slice.
- **Flag Your Changes**: a slice 0 or a slice 1 can ship
  wired but switched off, and be turned on when it is ready.
- **Earned Abstraction**: slice 0 is wiring, not abstraction. It
  builds only what its one path needs, and shared pieces wait until
  later slices show what repeats.
