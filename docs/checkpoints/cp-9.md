# Checkpoint 9: staff-only interfaces, uncontracted APIs, split cases

Provisional: the owner has not ruled on stand-in runs as the verdict
or on the grader (bs-f3o.7.5).

cp-9 measures three fixes from cp-8's findings, in
references/session.md: an interface only the company's own staff use
is a call (bs-f3o.7 call from bs-cgh); a service outside callers use,
with no consumer contract known, gets team-written provider tests;
a named and an unnamed situation under one rule are taken apart.

All three fixes took. P2 passes 2 of 3 under both scorers (0 at
cp-8), and every run pins v1. P6 calls how finance asks for a
month's revenue in all three runs (asked in all three at cp-8). P4
calls the short-notice booking in runs 1 and 3. P4 passes fell to
1 of 3, mostly on first-slice. Class P rose from 93 to 122,
partly from a classifier miscount.

## Flagged for the owner

- P4 first-slice fails in runs 2 and 3 under both scorers: slice 1
  also covers moves and cancellations. P4 run 3 also records "not
  retried" after a timeout as the owner's answer (t42) when the owner
  was never asked.
- P2 run 1 still asks which daily rate prices the price (t111), and
  run 3 asks it too (t19). Both give a pick and no exclusion.
- Package names are asked of the owner in all P2 and P7 runs; scorers
  count them as asked needlessly.
- P2 run 2's class P of 18 includes 31 "(yours)" recap lines that the
  classifier counts as questions.
- P2 is not held out (bs-f3o.7.7).

## Built

On integration/story-definition, after cp-8 (c434621):

- ab05c65: references/session.md, the testing__contract bullet
  (:33-41), case 2's undo test (~626-633) and "Take each case on its
  own" (~639-645).

No label changed.

## Runs

12 runs, prefix cp9, frozen once at ab05c65. Every run's
plugin-commit.txt reads ab05c65. All exited 0. Scores:
`tmp/int/scoreP/<project>-cp9/`, A.txt and B.txt, two blind opus
scorers each.

## Roll-up

Runs passing, scorer A / scorer B:

| Project | cp7 | cp8 | cp9 |
|---|---|---|---|
| P2 vendor stream | 2 / 2 | 0 / 0 | 2 / 2 |
| P4 clinic reminders | 2 / 0 | 2 / 3 | 1 / 1 |
| P6 billing events | 2 / 2 | 2 / 1 | 2 / 2 |
| P7 standard drinks | 3 / 1 | 2 / 1 | 2 / 2 |

Failing items on cp9, by run:

- P2: scrub-on-entry in run 1, both (one reason per message).
- P4: first-slice in runs 2 and 3, both; design-for-replay timeout
  in run 3, both; daylight-saving test and flag default in run 2, A.
- P6: many-more-much-smaller-steps in run 1, both; boundary-
  communication in run 1, A.
- P7: many-more-much-smaller-steps missed in run 1, both.

## Questions

Per run, run 1 to 3. The classifier is a heuristic, off by about 3
per class.

| Project | cp8, classifier | cp9, classifier | cp9, scorers |
|---|---|---|---|
| P2 | 41, 47, 41 | 51, 73, 44 | 43 to 50 |
| P4 | 28, 34, 33 | 32, 27, 33 | 28 to 32 |
| P6 | 38, 47, 39 | 33, 35, 34 | 28 to 41 |
| P7 | 28, 23, 34 | 25, 31, 29 | 24 to 30 |

Class P, cp9 against cp8: P2 15/18/15 against 8/6/10; P4 10/2/10
against 8/6/5; P6 10/12/10 against 6/11/17; P7 7/5/8 against 6/4/6.

Class-P kinds (122 asks, keyword sort): how a requested part works
17, an edge case the prompt does not mention 17, valid values 7,
scope 6, meaning of a term 6, other 63.

## Calls

## bs-f3o.7: An interface only the company's own staff use is a call
Source: bs-f3o.7 comment, "majordomo, from bs-cgh's goal sentence"

## Assumed, unchecked, cut

- Assumed: the scorers' item outcomes, read from A.txt and B.txt.
- Unchecked: whether the P4 first-slice fall comes from ab05c65 or
  is run-to-run spread.
- Cut: per-label results; they are in A.txt and B.txt.
