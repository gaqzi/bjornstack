# Earned Abstraction
TENET: Earned Abstraction

1. **search-before-implementing.** Before implementing, search for existing solutions to the same
   problem.
   - Describe the abstract pattern your solution follows — what it
     does, not how.
   - If `.bjornstack/patterns.md` exists, consult it — is this
     pattern family already represented? If not, search the code
     directly.
   - Search using the vocabulary's established terms, or by purpose
     if no vocabulary exists.
   - Count the distinct cases found — implementations that solve a
     similar problem, not call sites using the same implementation.
     With one case, you can't distinguish pattern from accident.
     With two, you might overfit to what they share.
   - Bad: counting five call sites of one helper as five cases.
2. **keep-duplication-under-three.** With fewer than three cases, keep the duplication.
   - Name the implementation for the business problem it solves —
     that happens regardless of case count.
   - When the pattern is a plausible building block — something
     likely to recur across domains — register the pattern family
     in `.bjornstack/patterns.md` and annotate the implementation
     so the vocabulary's terms appear in searchable code. This is the
     signal that lets future implementations discover they're
     case #3. If the file doesn't exist yet, create it.
3. **evaluate-at-three.** At three or more cases, evaluate whether they share a genuine
   shared part. Identify what's stable across all cases and what
   varies. The stable part is the candidate abstraction; the varying
   parts are its extension points, not its parameters. If the
   analysis reveals a genuine shared part, proceed to step 4.
   - When the boundary is unclear, list the operations each case
     performs, diff them, and group: operations in all cases are
     stable; operations in some cases are varying. Present the
     grouping with the proposed boundary.
   - When cases vary at fundamentally different points — same
     mechanics but different reasons and different axes of change —
     there is no shared part worth extracting. Give them names
     that reflect their distinct purposes, group them as a pattern
     family in the vocabulary, and document why they're separate
     despite the mechanical similarity. Re-evaluate when new cases
     join the family — a new case may reveal a shared part that
     wasn't visible before.
4. **extract-shared-part.** Extract: the shared part becomes shared code; each varying
   behavior becomes a named collaborator — any unit of code the
   shared part delegates to, selected through composition rather
   than configuration.
   - Good: a caller selects behavior by which collaborator it supplies,
     never by a setting; such as email, webhook, and SMS dispatchers
     behind one "send notification" interface, or a plain function the
     shared part calls for the step that varies.
   - Bad: a config struct with fifteen fields where each caller sets a
     different three.
   - Before extracting, verify the design doesn't require callers
     to configure which behavior path to follow. Boolean
     parameters, enum switches, large config structs where each
     caller uses a different subset, or conditionals that select
     between fundamentally different behaviors all mean varying
     parts are still in the shared part. Each distinct path is a
     use case that needs its own collaborator, not another config
     field.
   - Name each concrete case for the business problem it solves,
     not its relationship to the shared part. Update the
     vocabulary to reflect the extraction.
   - When accommodating a new case would require existing callers
     to change, or would add configuration that existing callers
     must explicitly opt out of, the abstraction is no longer
     earned for this case. Copy the implementation out, make it
     independent, and document in the vocabulary why it diverged.

OUTCOMES:
- Every abstraction traces to three or more concrete cases that
  share a genuine shared part — not just mechanical similarity.
- No abstraction requires callers to configure which behavior
  path to follow — varying behavior is encapsulated in named
  collaborators, not booleans, enums, or caller-specific config.
- Non-abstracted cases remain duplicated with names that reflect
  their distinct purposes and documented reasoning in the
  vocabulary for why they're separate.
- Pattern families are registered in the vocabulary with consistent
  terms — search by those terms finds all members and any
  documented reasons for intentional separation.

MISAPPLICATIONS:
- Mechanical similarity as extraction trigger — treating three cases
  that look alike as an automatic extraction without evaluating
  whether they share a genuine shared part.
- Rigid rule of three — ignoring obvious patterns from two
  well-understood cases when a third is clearly imminent.
- Configuration bloat disguised as extraction — a type hierarchy
  that doesn't clarify what varies and what's shared, just adds
  indirection.
- Vocabulary as gatekeeping — using `.bjornstack/patterns.md` to
  decide what must exist rather than what does exist. It's a
  discovery aid, not a governance mechanism.
SKIP WHEN: Local helpers within a single file. Extracting repetition
to a file-scoped helper has one consumer, costs nothing to undo, and
serves Highlight the Difference — it's not the kind of cross-consumer
abstraction this strategy governs.
