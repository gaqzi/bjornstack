# Earned Abstraction, step step-3
TENET: Earned Abstraction

3. At three or more cases, evaluate whether they share a genuine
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
