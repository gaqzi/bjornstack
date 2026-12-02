# Say It Once, step step-1
TENET: Be Your Name

1. Leave alone what a public name's documentation tells its callers —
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
     replaced, what's left to do: move history to the commit message and
     plans to the issue tracker.
   - Reasoning that would survive a rewrite with the same behaviour — what
     the feature must do and why: continue at step 2.
   - Anything else is about this implementation — why this structure, this
     value, this order: continue at step 3.
