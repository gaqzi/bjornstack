# Simple Over Easy
A set of tests, rules, steps and routines gives every outcome the work
needs and has no part it can do without:
1. an outcome only one part gives is kept: that part stays, however
   old, slow or unexplained, until a part that replaces it gives the
   outcome;
2. a part goes when the set without it, or with a lighter part in its
   place, still gives every outcome;
3. parts that share a lesson become one part that gives all their
   outcomes once about three of them show it, as in Earned
   Abstraction, and not before; the one part may be a rule, a
   parameterized test with a row per case, or a change that makes
   the cases impossible.

An outcome is what the work loses without the part: a failure it
catches that someone acts on, work it does, such as renewing a key, or
a choice it settles so that everyone makes it the same way.

- Good: a new need is met by what the set already has, or by a fold
  once the lesson shows; such as a review finding answered by citing
  the step that already holds it, or three rules that each patch one
  case of a shared lesson replaced by one rule that states it.
- Good: the only signal for a failure stays, as Don't Fly Blind asks,
  even when it looks like a repeat; such as a wiring test whose case a
  unit test checks, because only it shows the pieces connect, or an
  alert on a tested path, because only the alert sees production.
- Bad: every story adds browser tests for its own scenarios, and no one
  asks whether a unit test already pins the rule.

VIOLATIONS:
- **added-by-default.** A part added because adding is the easy step,
  without checking whether the set already gives its outcome, or
  whether a lighter part in its place would give it.
  Examples:
  - A browser suite grows to 231 tests and 2-3 minutes a run, when
    about 68 of them needed a browser.
  - A routine gains an approval step after one incident, when the
    check that would have caught it already exists and was skipped.
- **accreted-not-folded.** Parts that each patch one case of a shared
  lesson, kept side by side after about three of them show it. Adding
  them one at a time is part of the work; keeping them once the lesson
  shows is the violation.
  Examples:
  - A CLAUDE.md or SKILL.md gains one more line for each case found,
    and by the fourth line on the same theme no one has stepped back
    to write the pattern they share.
  - A 20th validation check is added for another kind of invalid
    input, when changing the input's format would make every one of
    those kinds impossible.
- **outlived-its-outcome.** A part kept after other parts came to give
  every outcome it gave.
  Examples:
  - A review checklist item kept after a guard enforces it
    mechanically.
  - A manual release step kept after a script does it.
- **removed-unexamined.** A part removed before anyone checked what the
  work would lose without it.
  Examples:
  - An old browser test is deleted for being slow, and with it goes the
    only check that the login form reaches the server.
  - A release step nobody could explain is cut, and it was the step
    that kept the signing key from expiring.

WHY: Every part that adds no outcome still costs each later change time
to run, read or follow, so a set where only the easy move is made slows
all work while looking thorough.

---
<!-- Rationale below — read when creating strategies, reviewing, or
questioning the tenet. Not needed for routine application. -->

## Rationale

Adding is local, looks like care and draws no objection; removing or
merging needs a look at the whole set. Simple is not easy (Rich
Hickey, "Simple Made Easy"): the simple set is the one that took
thought to reach. Folding parts that share a lesson into one leaves
later work less to run, read or follow.

### What the words mean

- **Part**: a test, check, rule, policy, routine or manual step a change
  must pass or a person must follow.
- **Outcome**: as defined in the tenet block above.
- **Lighter**: cheaper to run, read or follow; a unit test over a
  browser test, one rule over several rules that each patch one case.

### What this is not

- Not "test less": one browser test per interaction stays, because only
  it shows the wiring.
- Not a count: twenty tests, or twenty rows of one parameterized test,
  for twenty distinct cases are fine. Run time is what to watch.
- Not deleting what nobody understands: find the outcome a part gave
  before removing it (Chesterton's fence).

### Lineage

YAGNI and lean's "eliminate waste", applied to tests and process as
well as code; YAGNI stops a part before it is built, this tenet also
removes and folds the parts already there.

Kent Beck's "make the change easy (this may be hard), then make the
easy change" is the same trade: the hard work of folding or reshaping
comes first, so the change that follows is small.

### Cross-references

- **Don't Fly Blind** (tension): the only signal for a failure gives an
  outcome no other part gives, so it stays; when unsure whether another
  part catches the failure, DFB wins.
- **Earned Abstraction** (complementary): folding parts under their
  shared lesson is an abstraction; EA says when it is earned (about
  three cases show what varies), this tenet says to do it then.
