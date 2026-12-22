# Tidy or Change: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Planning before execution

The critical moment is step 2, not step 4. By the time you're committing,
the hard decision — what to separate and in what order — is already made.
The strategy front-loads that decision into a planning phase because both
agents and humans produce cleaner work when they know the sequence before
they start coding. An agent that plans "tidy X, then add Y" writes two
focused diffs. An agent that starts coding and tries to separate later
inevitably tangles structural and behavioral changes.

### Why structural-first is the default

Tidying first makes the behavioral diff smaller and easier to review — the
code is already in the shape the new behavior needs. The reviewer sees only
the new behavior, not the reorganization that enabled it. This is the common
case. Change-first is the exception: use it when the behavioral change is
exploratory and you genuinely don't know what structural shape would help
until you've written the new code. In that case, the behavioral change
reveals the tidying opportunities, and you tidy after.

### The same-checks heuristic

Step 5 gives structural changesets a concrete verification: every test
passes, checking what it checked before. This works because what a test
checks encodes behavior. If a structural change needs a different
assertion or a different set of tests, it changed something observable —
either intentionally (which makes it behavioral, not structural) or
accidentally (which is a bug).

A test also depends on the code's shape: where the code lives, what it is
called, and how it is made and called. When that shape changes, the test
follows it, though nothing the code does has changed: a collaborator that
is now passed in changes the setup of every test that makes the code.
Setup can also carry behavior, as starting data does, so a setup edit is
structural only when the new way of making or calling the code requires
it.

### Connection to Flag Your Changes

Feature flags enable the tidy-first workflow for larger changes. A
structural changeset can introduce new domain types or reorganize modules
behind a flag that defaults to OFF — the code is wired but inert. This
lets the team build on the new structure immediately while the behavioral
activation comes in a later changeset. Without flags, structural changes
that introduce new code paths risk partial activation. With flags,
"structural" truly means "no behavior changes" because the flag guarantees
inertness.

### Avoiding the refactoring trap

The MISAPPLICATION warns against planning so many tidy steps that the
sequence becomes a refactoring project. The guard: each tidy step must
directly serve the behavioral goal. "This rename makes the pagination diff
clearer" is valid. "While I'm here, this other module could use cleanup" is
scope creep. The behavioral goal is the anchor — tidy steps earn their
place by making that specific goal easier to deliver.

### Lineage

Kent Beck's *Tidy First?* is the direct source. Beck frames the choice as
a personal, moment-to-moment decision: before each change, ask whether
tidying first would make the change easier. GeePaw Hill's MMMSS provides
the broader frame: the tidy/change split is one technique for achieving
many more much smaller steps. The strategy makes Beck's question into a
plannable sequence rather than a per-line judgment call.

### Cross-references

- **Flag Your Changes**: FYC strengthens the tidy-first workflow — a
  structural changeset can introduce new code behind a flag that defaults
  to OFF, ensuring "structural" truly means "no behavior changes." The
  behavioral activation comes in a later changeset.
