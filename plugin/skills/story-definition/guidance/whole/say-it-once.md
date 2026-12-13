# Say It Once
TENET: Be Your Name

1. **leave-documented-names.** Leave alone what a public name's documentation tells its callers —
   what it does, takes, returns, and how it fails — even when it repeats
   the name. Callers read it instead of the code. A precondition the
   caller must meet is a rule, and a sentence about internals the caller
   can't observe isn't for callers: sort both. Sort everything else, in
   comments and in design documents, one claim at a time, taking the first
   bullet that fits:
   - A rule the code relies on but doesn't check — the caller holds a
     lock, a value is already normalised, another component never does X,
     a field stays because old clients still read it. This includes rules
     written in a caller's documentation: continue at step 4.
   - History that no longer explains the code, or a plan — what it
     replaced, what's left to do: continue at step 5.
   - Reasoning that would survive a rewrite with the same behaviour — what
     the feature must do and why: continue at step 2.
   - Anything else is about this implementation — why this structure, this
     value, this order: continue at step 3.
2. **feature-reasoning-in-design-doc.** Feature reasoning: keep it once, in the feature's design document, and
   keep the document to that. Code that exists because of a requirement
   states it in a sentence where it matters; point to the document only
   when a reader needs more than that sentence.
   - Good: reasoning that survives a rewrite with the same behaviour;
     such as "typing must not lag on files of a few hundred kilobytes",
     or "one loop owns every open document; nothing else touches one
     directly".
   - Bad: the design document says the gap grows by doubling, at least
     64 slots.
3. Implementation reasoning: keep it in the code, where the reader is when
   they need it.
   1. **delete-what-code-says.** Delete what the code already says. If the code can't be read without
      it, rename until the name says it.
   2. **why-in-one-sentence.** Say the rest in a sentence at the point of use: why this value, why
      this line is written the non-obvious way, which obvious alternative
      was rejected and why that still holds.
      - Good: the why, in one sentence where the reader needs it; such
        as "doubling keeps inserts cheap; 64 stops small files
        regrowing every few keystrokes" on a constant, or a sentence
        naming the rejected rope and why it still loses for edits in
        one place.
   3. **longer-why-in-nearest-overview.** When it takes more than a sentence, several places share it, or it
      is about the whole unit (why this data structure), write it once in
      the nearest overview that covers all of them — the function, then
      the type, then the file, then the module. A picture of how the parts
      relate goes there. An algorithm's parts may take short names when an
      overview of a function, type or file defines them and only that
      scope uses them. An overview of internals goes where people changing
      the code read it, not in the documentation callers read.
4. A rule the code relies on:
   1. **enforce-rule-in-code.** Make the code enforce it if you can — a type that can't hold a bad
      value, built where the data enters; a check that fails loudly;
      taking the lock inside instead of asking the caller to. Then delete
      the comment. This changes behaviour: make it its own change, with a
      test that the check fires.
   2. **write-rule-where-keeper-reads.** When this code can't enforce it, write it where the person who must
      keep it will read it — the caller's documentation for a rule callers
      follow, the code itself for one it relies on internally — saying what
      must hold and what breaks if it doesn't. When the rule spans
      components, each states it where it relies on it, and the feature's
      design document states the decision they all rely on. Where a test
      can catch the rule breaking, write that test.
      - Good: the rule where its keeper reads it, with what breaks;
        such as "takes no locks; two callers at once corrupt the text"
        in a type's documentation for callers, or "kept for v1 clients,
        which still read it" beside a field the code itself keeps.
5. **history-to-commit-or-tracker.** History and plans: move history that no longer explains the code to
   the commit message and a plan to the issue tracker, and delete both
   from the code and the design document.

OUTCOMES:
- Design documents hold only reasoning that would survive a rewrite with
  the same behaviour; nothing in them describes this implementation.
- A reader learns why a value, a structure or a non-obvious line is so
  without leaving the code: from a sentence at that line, or from the
  nearest overview.
- Every short name for an algorithm's parts is defined in an overview
  whose scope holds all its uses.
- Every rule a comment says the code relies on is enforced by the code, or
  is written where whoever must keep it reads, with what breaks — and a
  test catches it breaking where one can.
- No comment repeats the implementation or tells the story of a change.

MISAPPLICATIONS:
- A pointer where a sentence would do — the reader leaves the code for
  something one line could have said.
  Examples:
  - "Why 64: see the design doc, Growth" on a constant, when the reason is
    "doubling keeps inserts cheap; 64 stops small files regrowing every
    few keystrokes".
- A design document that walks through the implementation — the data
  structure, its constants, the order of operations — and goes stale on
  the next refactor.
- An overview that restates every function below it — a second copy of
  the code instead of the picture that ties it together.
- Deleting a rule that still holds — the next person to edit the line can
  no longer see it.
  Examples:
  - Removing "the caller holds the lock" when nothing inside takes it.
  - Moving "kept for v1 clients" to the commit message as history while
    v1 clients still exist.
- Stopping at step 4.2 when 4.1 was possible — the comment says "always
  UTC" or "never empty" and nothing in the code makes it so. A reader
  trusts the comment and the bug sits right next to it.

SKIP WHEN: The code isn't part of the change you're making — this is
tidying done where you work, not a sweep. Also skip instructions to a tool
(license header, lint or compiler directive) and documents written for the
feature's users rather than for the people changing the code.
