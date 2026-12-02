# Tidy or Change
TENET: Many More Much Smaller Steps

1. **start-with-goal.** Start with the goal — what behavioral change is needed?
2. **find-structural-obstacles.** Read the code that will change. Identify structural obstacles to this
   specific goal — places where the current shape makes the behavioral
   change hard to write, review, or understand in a diff.
   - Good: each obstacle stands in the way of this goal; such as a
     rename that makes the pagination diff clearer, or a function
     extracted so the new behavior has one place to go.
   - Bad: "while I'm here, this other module could use cleanup."
3. **plan-changeset-sequence.** Plan the sequence: a tidy changeset for each structural obstacle,
   followed by a behavioral changeset for the actual change. Alternatively,
   change first when you won't know what tidying helps until the new
   behavior reveals the shape.
4. **execute-changesets-separately.** Execute each changeset separately and sequentially — commit one before
   starting the next.
5. **tests-pass-unmodified.** In a structural changeset, confirm tests pass without modification — if
   a test needs updating, behavior changed.
   - Good: the test logic stays the same; such as tests that pass
     untouched, or tests whose only edits are references renamed along
     with the type they name.
   - Bad: a tidy changeset that changes an assertion or a test's setup.
6. **behavioral-minimal-structure.** In a behavioral changeset, limit structural changes to the minimum the
   new behavior requires — any structural diff beyond that should have been
   a separate tidy changeset.

OUTCOMES:
- Before coding starts, the work is decomposed into a sequence of
  structural and behavioral changesets.
- Each changeset is classifiable as purely structural or purely behavioral.
- Reviewers can evaluate structural changes without considering behavioral
  correctness, and vice versa.
- Rolling back a behavioral change does not undo a structural improvement,
  and vice versa.

MISAPPLICATIONS:
- Sneaking behavior into a structural changeset — a "tidy" PR that
  includes a behavioral fix "while I'm in here."
- Burying behavior under structure — a behavioral PR with extensive
  renaming that makes the actual change invisible in the diff.
- The refactoring trap — planning so many tidy steps that the
  sequence becomes a refactoring project that delays the actual
  goal.
SKIP WHEN: The change is trivially small — a one-line behavioral fix that
needs no structural preparation and no structural cleanup. Splitting would
produce two changesets with less clarity than one.
