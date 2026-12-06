# Checkpoint 6: slice 1 whole, and the session's own design as calls

Provisional: the owner has not ruled on stand-in runs as the verdict
or on the grader (bs-f3o.7.5).

Slice 1 now stays whole in every P2 run, and first-slice passes there
under both scorers for the first time. P6 and P7 pass every run under
both scorers; P4 passes 1 of 3. P2 still fails every run, on other
items. Questions did not fall: every project stays inside its cp5e
spread or above it.

## Flagged for the owner

- Questions did not fall. Case 2 of the technical choices (fccc9d3:
  a detail of the session's own design is a call, "the session's
  pick") did not cut asks. P2 rose to 52-63 from 50. Calls citing the
  session's pick fell on P4 and P2 rather than rose, so case 2 is
  barely used. See Questions.
- P2 is no longer held out. Its cp6 run 1 transcript shaped the depth
  fix (b54f5b6), so under bs-f3o.7.7 its later runs are not a clean
  held-out check. results.md says so.
- P4 first-slice: both scorers now fail moves and cancellations in
  one slice (runs 1 and 3). The prompt groups them in one want; the
  key says one slice per trigger. At cp-6 run 1 only scorer B failed
  it. Whether the key or the skill is wrong needs the owner.
- P2 flag-your-changes: runs 1 and 2 add a rollout flag because the
  owner chose to change v1's existing price values. Both scorers fail
  it against the key's "no code flag", and both say the key may not
  have foreseen this case.
- P6 passes on items asked needlessly only: the back-door and
  grow-dont-break question and the plan-rename question are asked in
  every run. Scorer A counts 3 asked needlessly per run, B 2 to 3.
- Label p4.10: scorer B put it at an once and m twice; scorer A at w
  once. The "w under B every run" pattern from cp-6 run 1 did not
  recur, so it was not the label.
- The rubric's first-slice Check gained one sentence (b54f5b6). cp6b
  scores are not word-for-word comparable with cp5e on that Check.

## Built

On integration/story-definition, after cp-5 (a8efe66):

- fccc9d3: a choice about how a part the session proposed behaves is
  a call, source "the session's pick".
- 5682c82: slice 1 stays one vertical slice even above the size
  limit; it carries the scaffolding later slices build on (ruling
  bs-fks).
- b54f5b6: slice 1 is the first slice the business work is cut into;
  when case 1 or 2 cuts slice 1 again, the first slice of that cut is
  slice 1, at any depth. Same rule in the rubric's first-slice Check.
- af7d177: P7 standard-drinks replaces P3 (ruling bs-s8z).

## Runs

12 runs, prefix cp6b, frozen once at b54f5b6. Every run's
plugin-commit.txt reads b54f5b6. All exited 0 and wrote a complete
design file. Scores: `tmp/int/scoreP/<project>-cp6b/`, A.txt and
B.txt, two blind opus scorers each.

The earlier cp6 round is void except run 1 of each project: a
re-freeze mid-run put 8 of its 12 runs on the old skill.

## Roll-up

Runs passing, scorer A / scorer B (a run passes when no key item is
wrong, missed or late):

| Project | cp5e | cp6b |
|---|---|---|
| P2 vendor stream | 0 / 0 of 1 | 0 / 0 |
| P4 clinic reminders | 1 / 1 | 1 / 1 |
| P6 billing events | 2 / 2 | 3 / 3 |
| P7 standard drinks | 1 / 1 of 1 | 3 / 3 |

Failing items on cp6b, by run:

- P2: scrub-on-entry in all three, under both (no rule cited, extra
  fields kept). flag-your-changes in runs 1 and 2, under both. Run 1
  also design-for-replay (message id assumed, never asked) under
  both, domain-first-packaging under A, grow-dont-break under B.
  first-slice right in all three under both.
- P4: first-slice in runs 1 and 3 under both. design-for-replay in run
  3 under A (bulk moves re-read, no change stored).
- P6, P7: none.

Counts move by one or two runs between rounds on the same skill (see
cp-5.md), so P6's and P7's 3/3 is not by itself a fix. P2's
first-slice is: it failed under both scorers at cp5e and cp6 run 1,
and passes in all three cp6b runs.

## Questions

Per run, run 1 to 3. The classifier is a heuristic, off by about 3 per
class; scorers' own counts are given for range.

| Project | cp5e | cp6b, classifier | cp6b, scorers |
|---|---|---|---|
| P2 | 50 to 52 (1 run) | 63, 52, 53 | 52 to 60 |
| P4 | 32, 27, 39 | 35, 26, 31 | 28 to 36 |
| P6 | 42, 42, 52 | 38, 40, 53 | 36 to 54 |
| P7 | 34 (1 run) | 35, 33, 33 | 27 to 32 |

Classes per run (R confirmation the skill requires, A what the actor
does next, H handed back, P the session's pick taken, F fact, D the
owner answered differently):

- P2: R 16/7/7, A 2/5/6, H 6/5/5, P 17/16/16, F 15/12/13, D 7/7/6.
- P4: R 7/6/6, A 3/2/3, H 3/2/4, P 7/13/13, F 4/1/3, D 11/2/2.
- P6: R 7/5/5, A 2/2/2, H 6/7/7, P 11/13/14, F 6/9/17, D 6/4/8.
- P7: R 6/8/8, A 6/3/1, H 1/2/3, P 15/16/11, F 1/2/3, D 6/2/7.

cp5e for comparison: P4 P 13/6/17, P6 P 7/9/12, P2 P 17, P7 P 12.
The P class, picks the owner only confirmed, stays at 7 to 17 a run:
these are the asks case 2 was meant to turn into calls.

Lines citing "the session's pick", session and design files, run 1
to 3: P2 26, 30, 22 (cp5e 40); P4 16, 18, 20 (cp5e 35, 28, 27); P6
13, 23, 36 (cp5e 15, 28, 40); P7 16, 24, 19 (cp5e 24).

## Layer reviews

The depth fix (b54f5b6) ran the three roles on the strategy, the
skill text and the rubric line:

- Blind reader (haiku): five cases, all decided; again on the final
  text, three cases, decided.
- Consistency (sonnet): no contradiction; flagged the rubric gap and
  slice 0 being read as the first slice.
- Adversarial (opus): no must-fix; the draft's chain-of-firsts reading
  is right and the literal "first slice of any cut" would be wrong.
  Re-review of the final text: clean.
- Applied: "the business work is cut into" (slice 0 out); "case 1 or
  2 cuts slice 1 again" (case 3 never cuts slice 1); the rubric
  sentence.
- Rejected: naming slice 1's sibling slices; "When the feature is
  cut" lead-in; wording nits.
- No edits after the last review.

## Calls

## bs-f3o.7: The depth fix goes into cp-6 before the rerun
Source: the coordinator's answer in this worker's brief, handed over as taken

## bs-f3o.7: The cp-6 projects are P2, P4, P6 and P7, three runs each
Source: bs-s8z

## bs-f3o.7: Work continues past the checkpoint without stopping for the owner
Source: bs-n6y

## bs-f3o.7: Slice 1 is the first slice the business work is cut into, and the first slice of each later cut of slice 1
Impact: slice 1 is never cut by layer at any depth, while a later part's own first piece is not slice 1.
Rests on: no goal sentence, the recommendation only
Example: P2: the fed-price part is the first slice of the cut by parts, so it is slice 1 and stays whole at about 900 lines; the feed page's first piece is not slice 1 and may be cut by layer.
Asked: does "the first slice of any cut, at any depth, is slice 1" cover the first piece of a later part?
Why: read literally it would make a later part's first piece slice 1 and free the real slice 1 for a layer cut; the adversarial reviewer agreed. This worker's recommendation.
Source: no rule

## bs-f3o.7: The rubric's first-slice Check states the same slice 1 rule
Impact: scorers judge the rule the skill now applies.
Rests on: no goal sentence, the recommendation only
Example: a design that cuts the first part by layer into 1a and 1b fails first-slice, whatever the labels.
Asked: change rubric.md:93, which the hand-off allowed only if its wording left the gap open?
Why: the consistency check found a scorer could read slice 1 as the top-level first slice only. This worker's recommendation.
Source: no rule

## Assumed, unchecked, cut

- Assumed: the scorers' item outcomes, read from A.txt and B.txt; no
  design was re-read against them.
- Unchecked: whether P4's moves-and-cancellations failure is the key
  or the skill.
- Cut: per-label results; they are in A.txt and B.txt.
