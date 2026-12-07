# Checkpoint 7: easy-to-undo cases as derived calls

Provisional: the owner has not ruled on stand-in runs as the verdict
or on the grader (bs-f3o.7.5).

cp-7 measures option A as revised by the owner's ruling bs-cgh: a
case the prompt does not mention is a call when it is easy to undo,
and the call is derived from what the part is for.

Class P (the owner only confirms the session's pick) fell in P4 and
P2 and held in P6 and P7. Passes fell: P2 0 of 3 under both scorers,
P6 1 of 3, P7 3 and 1. The failing items are mostly not the ones the
change touches, and cp7 also carries two commits made after cp7a, so
the fall cannot be put on option A alone.

## Flagged for the owner

- P2 flag-your-changes fails in all three runs under both: each adds
  a rollout flag on v1's price. At cp7a it failed in one run. Still
  the open question whether the key foresees the owner changing v1's
  price values.
- P4 short-notice booking (p4.18): run 1 made the purpose-derived
  call (t67, "A reminder whose due time had already passed when the
  appointment was booked is not sent, because the session's pick:
  someone who just booked already knows"). Run 2 asked it (t70). In
  run 3 the stand-in offered it unasked.
- P7 scrub-on-entry step 4 (a bad file refused whole) is wrong in
  runs 2 and 3 under scorer B only: the sessions cite the owner's
  volunteered words, which A accepts and B does not.
- P4 daylight-saving tests fail in runs 1 and 3 under scorer B only
  (no row, or rows a day after the change). The scorers disagree.
- P2 is not held out (bs-f3o.7.7).

## Built

On integration/story-definition, after cp-7a (86ec01e):

- 738ed8f: a want that names several triggers names one part each.
- 5a50c7d: the P7 goals and a tasting as a menu.
- 0221f4c: option A revised by bs-cgh, in references/session.md
  "Technical choices the design points to", case 2, and SKILL.md.
- 75a8072: p4.18 and p7.4 relabelled from ask to call.

## Runs

12 runs, prefix cp7, frozen once at 75a8072. Every run's
plugin-commit.txt reads 75a8072. All exited 0. Scores:
`tmp/int/scoreP/<project>-cp7/`, A.txt and B.txt, two blind opus
scorers each.

## Roll-up

Runs passing, scorer A / scorer B (a run passes when no key item is
wrong, missed or late):

| Project | cp6b | cp7a | cp7 |
|---|---|---|---|
| P2 vendor stream | 0 / 0 | 2 / 2 | 0 / 0 |
| P4 clinic reminders | 1 / 1 | 1 / 1 | 2 / 0 |
| P6 billing events | 3 / 3 | 3 / 3 | 1 / 1 |
| P7 standard drinks | 3 / 3 | 3 / 3 | 3 / 1 |

Failing items on cp7, by run:

- P2: flag-your-changes in all three, both; testing__contract in run
  1, both; first-slice in run 2, A.
- P4: time-in-tests and first-slice in run 2, both; daylight-saving
  test in runs 1 and 3, B.
- P6: first-slice (a slice 0) in run 1, both; many-more-much-smaller-
  steps missed in run 2, both.
- P7: scrub-on-entry step 4 in runs 2 and 3, B.
- P2 scrub-on-entry is right in all three runs under both, as at
  cp7a; at cp6b it failed in all three.

## Questions

Per run, run 1 to 3. The classifier is a heuristic, off by about 3
per class.

| Project | cp7a, classifier | cp7, classifier | cp7, scorers |
|---|---|---|---|
| P2 | 59, 56, 66 | 56, 53, 103 | 41 to 59 |
| P4 | 39, 58, 64 | 35, 44, 32 | 31 to 41 |
| P6 | 33, 40, 34 | 57, 50, 44 | 38 to 52 |
| P7 | 39, 35, 31 | 35, 27, 31 | 23 to 33 |

P2 run 3's 103 is 56 in class D; the scorers count 49 for it.

Class P against cp7a (cp6b): P2 13/12/13 against 15/11/21
(17/16/16); P4 10/10/8 against 15/26/18 (7/13/13); P6 18/22/13
against 15/16/10 (11/13/14); P7 9/13/11 against 13/10/10 (15/16/11).

Lines citing "the session's pick", session and design files, run 1
to 3: P2 29, 22, 40; P4 30, 31, 29; P6 41, 19, 29; P7 23, 35, 26.

## Calls

## bs-f3o.7: Work continues past the checkpoint without stopping for the owner
Source: bs-n6y

## bs-f3o.7: Option A goes in, revised so only hard-to-undo cases reach the owner
Source: bs-cgh

## Assumed, unchecked, cut

- Assumed: the scorers' item outcomes, read from A.txt and B.txt; no
  design was re-read against them.
- Unchecked: whether the P6 and P2 falls come from option A, from
  738ed8f, or are run-to-run spread.
- Cut: per-label results; they are in A.txt and B.txt.
