# Checkpoint 1: loading works

The shipped story-definition loads its guidance through the index, as
decision bs-dum says, and reads about as much as W. But it does not
finish a session: all three briefkasten stand-in runs hit run.sh's
limit of 20 answers before writing the design file. Filed as bs-4w6.

## Flagged for the owner

- Two calls deviate from decision bs-bic (spikes): the spikes branch
  is not pushed, and the shipped-index variation's base is e192137,
  an unpushed commit on this branch, not a pushed main commit. The
  grant does not cover pushing. Both are below, calls 5 and 6.
- One call rests on no goal sentence: the three scoring readings
  (call 9).

## Built

- e192137 Load story-definition guidance through an index (bs-09g):
  plugin/skills/story-definition/SKILL.md "Loading the guidance",
  guidance/index.md (W's index), script/guidance and its copies.
- 5ae7f99 Record the shipped skill's run set (bs-09g):
  evals/story-definition/results.md, "Shipped skill with the index,
  2026-12-02".
- spikes 25b2fe6 (local only): the run set under
  `2026-11-28/bs-09g/bs-09g.3-index-wording/runs/2026-12-02-claude-opus-5-5/`.

## Eval

Three briefkasten stand-in sessions per arm, claude-opus-5-5, scored
blind by two scorers each.

| Measure | shipped | W | front+tenets |
|---|---|---|---|
| Matches (of 45) | 38 | 32 | 29 |
| Questions (3 runs) | 100 | 60 | 48 |
| Guidance read per session | 76,855 B | 75,299 B | 142,094 B |
| Cost (3 runs) | $71.00 | $8.65 | $8.13 |
| Finished with a design file | 0 of 3 | 3 of 3 | 3 of 3 |

- Loading works: each shipped session read the index, then whole
  strategies and tenets.
- The shipped skill's phases ask about 33 questions per run, 21 turns.
- Its lead comes from asking: x1.8 (ids only) matches in 3 of 3
  shipped runs, 1 of 6 in the others, because it asked.

## Calls

Calls 1 to 6 were taken by the previous worker on this run; 7 to 9
by this one.

## bs-09g: The shipped skill keeps its phases and rule table and adds the index
Impact: the shipped skill changes only in how it loads guidance, so a run measures the loading.
Rests on: "I'd rather push towards get *something* working and make smaller commits on a branch, and then we discuss the approach and see if it needs changing." (owner's direction for this run)
Example: SKILL.md gains "Loading the guidance"; W's 53-line skill is not shipped.
Asked: keep the skill's phases and add the index, or ship W's 53-line skill?
Why: the smallest change that builds decision bs-dum into the shipped skill; recommended by the previous worker.
Source: no rule

## bs-09g: The shipped skill reads the same generated copies as W, with step ids injected
Source: bs-b3m

## bs-09g: The checkpoint re-runs only shipped, W and front+tenets, three each
Impact: the run set compares the build with the pick and the control at a third of bs-09g.3's cost.
Rests on: "I want to get all of bjornstack working and tested with real, because I bet that we'll discover things that needs changing to actually work as intended." (owner's direction for this run)
Example: narrow-1 and narrow-2 are not re-run; the owner already picked W (v4).
Asked: re-run all five arms, or only these three?
Why: narrow-1 and narrow-2 lost the pick; recommended by the previous worker.
Source: no rule

## bs-09g: Runs use the bs-09g.2 spec prompt and stand-in
Source: bs-b3m

## bs-bic: The spikes branch is not pushed
Impact: the run set stays local until the owner allows a push.
Rests on: no goal sentence, the recommendation only
Example: spikes 25b2fe6 exists only in this clone.
Asked: push the spikes branch, as bs-bic requires before a run?
Why: the grant does not cover pushing; the previous worker held it, and the owner is being asked.
Source: no rule

## bs-bic: The shipped-index variation's base is unpushed e192137
Impact: the run set names the commit that was actually run, which is not on main.
Rests on: no goal sentence, the recommendation only
Example: `variations/shipped-index/.spike/base` holds e192137.
Asked: bs-bic wants a pushed main commit as base; use e192137 anyway?
Why: the built skill exists only on this branch until it lands; recommended by the previous worker.
Source: no rule

## bs-09g: All nine runs ran after the first shipped run hit the answer limit
Source: bs-n6y

## bs-09g: Sessions without a design file are scored from their turns
Impact: the shipped runs get a score instead of none.
Rests on: "I want to get all of bjornstack working and tested with real, because I bet that we'll discover things that needs changing to actually work as intended." (owner's direction for this run)
Example: sd-1 is scored on what it asked and called in 21 turns.
Asked: score them, or leave them unscored?
Why: their turns state each call and ask; this worker's recommendation.
Source: no rule

## bs-09g: Three scoring readings apply to all nine runs
Impact: two scorers' splits resolve the same way in every run.
Rests on: no goal sentence, the recommendation only
Example: a Fastmail part named `fastmail` by the session's own call is a wrong call (check) at x1.1, as `mailbox` is; asking how tests get their times is asked needlessly (check) at x3.4; re-asking an accepted loss still matches x1.9 by reading 8.
Asked: how to score the points the scorers split on?
Why: the key says "named mail" and wants a call at x3.4; this worker's recommendation.
Source: no rule

## Assumed, unchecked, cut

- Assumed: rebuilt arms 95b6366 and e529464 read the same copies as
  bs-09g.3's w and front-tenets; checked only that their strategies
  and tenets match e192137's.
- Unchecked: that sd-2 and sd-3 read tenet files; their byte counts
  were checked, not each file.
- Cut: per-run question counts and the scorers' outputs; they are in
  the spikes run set.
