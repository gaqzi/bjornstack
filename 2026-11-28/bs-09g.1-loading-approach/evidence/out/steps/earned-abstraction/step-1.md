# Earned Abstraction, step step-1
TENET: Earned Abstraction

1. Before implementing, search for existing solutions to the same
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
