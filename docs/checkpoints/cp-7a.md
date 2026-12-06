# Checkpoint 7a: the scrub row alone

Provisional: the owner has not ruled on stand-in runs as the verdict
or on the grader (bs-f3o.7.5).

cp-7a measures the scrub row (3f32519) with option A not applied. The
owner has not answered T22. A later round with A can then be told
apart from this one.

P2 scrub-on-entry now passes in all three runs under both scorers; at
cp6b it failed in all three. P2 passes 2 of 3, up from 0. P4, P6 and
P7 pass as at cp6b. Questions did not fall: P4 rose, and class P (the
owner only confirms the session's pick) stays at 10 to 26 a run.

## Flagged for the owner

- The row adds about one batched ask per run about valid values, with
  the session's pick ("Which values make a message valid? My pick:").
  It does not ask per field. Seen in every P2, P6 and P7 run, and once
  in P4. See Questions.
- P4 questions rose to 39 to 64 from 26 to 35, mostly in class P
  (15/26/18 against 7/13/13). Only one P4 ask is about valid values,
  so the rise is not the row's value asks.
- P2 flag-your-changes still fails in run 3 under both: a rollout
  flag for the live queue.
- P4 first-slice still fails in runs 1 and 2 under both: moves and
  cancellations in one slice. Unchanged question for the owner (see
  cp-6.md).
- P6 asks needlessly 3 to 4 items per run (back doors, grow-dont-break,
  rename, the cut). None fails a run.
- P2 is not held out (bs-f3o.7.7). The cp6 transcripts shaped both
  b54f5b6 and this row.

## Built

On integration/story-definition, after cp-6 (9566bbf):

- 3f32519: one row in the architecture table of
  references/session.md asks where outside data enters, which fields
  the feature acts on, and what values each accepts or refuses. It
  cites scrub-on-entry steps 1 to 6.

Not applied: option A (tmp/int/cp7-option-a.diff), pending T22.

## Runs

12 runs, prefix cp7a, frozen once at 3f32519. Every run's
plugin-commit.txt reads 3f32519. All exited 0 and wrote one design
file. Scores: `tmp/int/scoreP/<project>-cp7a/`, A.txt and B.txt, two
blind opus scorers each.

## Roll-up

Runs passing, scorer A / scorer B (a run passes when no key item is
wrong, missed or late):

| Project | cp6b | cp7a |
|---|---|---|
| P2 vendor stream | 0 / 0 | 2 / 2 |
| P4 clinic reminders | 1 / 1 | 1 / 1 |
| P6 billing events | 3 / 3 | 3 / 3 |
| P7 standard drinks | 3 / 3 | 3 / 3 |

Failing items on cp7a, by run:

- P2: flag-your-changes in run 3, under both. scrub-on-entry right in
  all three under both; scorer A notes no run validates currency.
- P4: first-slice in runs 1 and 2, under both.
- P6, P7: none.

Counts move by one or two runs between rounds on the same skill (see
cp-5.md). P2's scrub-on-entry is a real change: every cp7a session
cites scrub-on-entry, and no cp6b P2, P4 or P6 session did.

## Questions

Per run, run 1 to 3. The classifier is a heuristic, off by about 3 per
class; scorers' own counts are given for range.

| Project | cp6b, classifier | cp7a, classifier | cp7a, scorers |
|---|---|---|---|
| P2 | 63, 52, 53 | 59, 56, 66 | 55 to 65 |
| P4 | 35, 26, 31 | 39, 58, 64 | 38 to 61 |
| P6 | 38, 40, 53 | 33, 40, 34 | 33 to 41 |
| P7 | 35, 33, 33 | 39, 35, 31 | 31 to 40 |

Classes per run (R confirmation the skill requires, A what the actor
does next, H handed back, P the session's pick taken, F fact, D the
owner answered differently):

- P2: R 15/6/12, A 5/5/3, H 6/6/5, P 15/11/21, F 9/18/13, D 9/10/12.
- P4: R 7/7/14, A 4/2/5, H 2/2/4, P 15/26/18, F 8/8/14, D 3/13/9.
- P6: R 8/10/10, A 2/2/3, H 1/6/2, P 15/16/10, F 4/4/4, D 3/2/5.
- P7: R 9/12/7, A 5/3/3, H 1/3/1, P 13/10/10, F 3/2/6, D 8/5/4.

Class P against cp6b: P2 15/11/21 (17/16/16), P4 15/26/18 (7/13/13),
P6 15/16/10 (11/13/14), P7 13/10/10 (15/16/11).

Lines citing "the session's pick", session and design files, run 1
to 3: P2 24, 24, 34; P4 20, 19, 11; P6 17, 23, 19; P7 43, 18, 11.

Asks about values, by keyword (accept, refuse, valid, field, format,
missing and the like) over the classifier's question list, three runs
summed, cp6b to cp7a: P2 7 to 8, P4 4 to 9, P6 6 to 9, P7 6 to 9. The
keywords also catch asks that are not about values (idempotency keys,
a rejected number). Read by eye, the new ones are one batched
"which values are valid, my pick" ask per run in P2, P6 and P7, and
one country-code ask in P4.

## Calls

## bs-f3o.7: Work continues past the checkpoint without stopping for the owner
Source: bs-n6y

## bs-f3o.7: The cp-7a projects are P2, P4, P6 and P7, three runs each
Source: bs-s8z

## bs-f3o.7: cp-7a runs the scrub row without option A
Source: the coordinator's brief, handed over as taken

## Assumed, unchecked, cut

- Assumed: the scorers' item outcomes, read from A.txt and B.txt; no
  design was re-read against them.
- Unchecked: whether the P4 rise in class P comes from the row or is
  run-to-run spread.
- Cut: per-label results; they are in A.txt and B.txt.
