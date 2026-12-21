# Prune and Fold
TENET: Simple Over Easy

1. **check-set-before-adding.** Before adding a test, rule, routine or
   manual step, name the outcome it is to give and look for what in the
   set already gives it. Take the first that fits:
   1. The set already gives the outcome, by one part or several
      together: cite those parts and add nothing.
   2. A lighter part would give the outcome: add the lighter part. For
      a test, that is the cheapest layer that catches the failure
      (testing#push-tests-down), covering a case no other test covers
      (testing#adds-something-new).
   3. An existing part gives the outcome in part: change that part
      only as fold-at-three allows; before the new case is the third of
      its theme, add the new part beside it.
   4. Otherwise: add the part.
   - Good: the need is met by what the set already has; such as a
     review finding answered by citing the step that holds it, or a
     manual step dropped because a script the routine runs already
     does it.
   - Bad: a story adds a browser test for each of its scenarios, and no
     one asks whether a unit test already pins the rule.
2. **step-back-on-cadence.** Step back over a body of work as a whole
   and the parts beside it, not only the lines it changed, at each of
   these times:
   - when a run-time target is missed (run-time-targets);
   - when the part about to be added would be the third case of one
     theme, over the parts of that theme (fold-at-three);
   - when the work closes (take the first that fits):
     1. Work inside a larger body of work, such as a story in an epic:
        it waits, and the step back runs when the larger body closes.
     2. Work that stands alone, such as a story with no epic: the step
        back runs when it closes.
3. **outcome-before-removing.** For each part in the step back, name
   every outcome it gives: each failure it catches that someone acts
   on, including that the pieces connect (testing#push-tests-down) and
   what only production shows; work it does; and each choice it
   settles. Take the first that fits:
   1. No outcome can be named and why it was added is unknown: look
      for why, in its history and the record of the work that added
      it; if that does not say, ask the project's owner. Keep the part
      until its outcomes are known.
   2. It is unclear whether another part catches one of its failures:
      keep it (Don't Fly Blind).
   3. Only this part gives one of its outcomes: keep it, however old,
      slow or unexplained, until a replacement gives that outcome.
   4. Other parts, or a lighter part in its place, give every outcome
      it gives: remove it, or replace it with the lighter part.
4. **fold-at-three.** Once about three cases of one theme show,
   counting the case about to be added as the third, decide whether
   they share a lesson as earned-abstraction#evaluate-at-three does:
   what is stable across them and what varies. Take the first that
   fits:
   1. They vary at different points, so the shared theme is no shared
      lesson: keep them apart and record why they are separate, as
      that step says for cases with no shared part.
   2. They share a lesson: fold them, the new case included, into one
      part that gives all their outcomes, such as a rule that states
      the lesson, a parameterized test with a named row per case, a
      test with a named step per case
      (testing__web-ui#browser-test-per-interaction), or a change that
      makes the cases impossible.
   Before about three cases show, keep the parts side by side.
   - Good: one part states the lesson the others patched; such as three
     rule lines that each patch one case replaced by the rule they
     share, or three tests of one parser made one table with a named
     row each.
5. **run-time-targets.** Measure a test suite by its run time, not its
   count of tests. A project sets a run-time target for each layer and
   records it in `.bjornstack/conventions.md` beside its layer choice
   (testing#layer-by-what-you-verify). Where no target is recorded,
   ask the project's owner to set one and record it; until then, no
   target starts a step back. A missed target starts a step back on
   the layer that missed it, and the project's owner raises the target
   only when that step back finds nothing to remove, fold or make
   lighter.
   - Bad: a target raised each time it is missed, so it no longer sets
     a target.
6. **look-where-slow-collects.** When a layer misses its target
   (run-time-targets), rank its tests, and the areas they group into (a
   feature, a directory), by run time; rank the areas also by how many
   tests they hold, as a place to look and not a measure. Step back
   over the top of each ranking first. In each area, look in this
   order: tests that re-prove a rule a lower layer pins
   (testing#push-tests-down); separate tests for cases of one rule that
   one table holds (testing#adds-something-new); time a test spends on
   what its case does not need, such as setup it never uses or a fixed
   wait. Each test this finds goes through outcome-before-removing
   before it is removed or made lighter.

OUTCOMES:
- A change that meets a need the set already meets cites the part that
  meets it instead of adding one.
- Each part removed had its outcome named, and that outcome was shown
  to be given by other parts or by a lighter replacement, before it
  went.
- After a step back, no lesson is patched by three or more parts side
  by side.
- No layer's run time grows past its recorded target without a step
  back on that layer.

MISAPPLICATIONS:
- Pruning by count: distinct cases merged into one test that no longer
  names each one, or tests cut to reach a number.
- The only signal removed: a browser test that looks like a repeat of a
  unit test is dropped, and with it the only check that the pieces
  connect.
- Folding before the lesson shows: two parts merged on a guess, then
  patched when the third case does not fit.
- A step back made into an audit of the whole system at every close,
  costing more than the parts it removes.

SKIP WHEN: The part lives and dies with one task, such as a spike's
throwaway test or a one-off script, and never joins the set that later
changes pay for.

---
<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Why targets are set early

A target set when a project starts gives it something to aim at before
the suite is slow, and the project's owner adjusts it as the project
grows.

### Rules and routines

check-set-before-adding through fold-at-three apply to rules, routines
and manual steps as written: a rule's step back is a review of the
rules beside it, and its fold is a redraft from the lesson they share.

### Cross-references

- **Test Layer Selection**: push-tests-down and adds-something-new
  decide where a test goes and whether it adds a case; this strategy
  checks them before adding and again when stepping back.
  budget-each-layer budgets what each layer proves; run-time-targets
  watches what it costs.
- **Earned Abstraction**: evaluate-at-three says when a fold is earned,
  what it keeps, and when cases stay apart; fold-at-three applies it to
  tests, rules and routines at the step back.
