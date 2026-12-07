# Checkpoint 8: how a requested part works as a derived call

Provisional: the owner has not ruled on stand-in runs as the verdict
or on the grader (bs-f3o.7.5).

cp-8 measures case 2 extended to how a part the prompt asks for
works, under the owner's ruling bs-cgh: an easy-to-undo choice is a
call derived from what the part is for; a fact the owner holds and a
zone stay asks.

Class P (the owner only confirms the session's pick) fell in all four
projects, 152 to 93 over the twelve runs. Passes rose in P4, held in
P6 and P7 within scorer spread, and fell in P2 to 0 of 3: v1's
provider contract is not pinned in any P2 run.

## Flagged for the owner

- The undo test's "nothing outside the code that will rely on it,
  such as an API", added on review, sends "How does finance ask for a
  month's revenue?" back to an ask: it was asked in all three P6
  runs, each offering an endpoint. Choice: keep the test as written,
  or limit it to systems outside the team, which makes an interface
  only the team's own staff use a call.
- P2 testing__contract fails in all three runs under both scorers:
  each calls "no provider contract tests for v1" (run 2 cites "the
  session's pick", run 3 a rule, run 1 never pins v1). At cp7 it
  failed in one run.
- P2 scrub-on-entry fails in all three runs under scorer B only:
  currency is not an acted-on field with a known-currency check.
- P4 short-notice booking (p4.18): asked in runs 1 and 2, folded into
  "how late may a reminder still go out"; the owner offered it in
  run 3. No run made the purpose-derived call.
- P2 rate day: a call in runs 1 and 3 ("the latest daily rate"); run
  2 asked it as two readings of the owner's "that morning's rate".
- P2 is not held out (bs-f3o.7.7).

## Built

On integration/story-definition, after cp-7 (3eb14b6):

- 6f078c5: P2 flags and P6 slice 0 scored by the answer given.
- 4ffa0a1: the stand-in no longer invents facts.
- eb13d58: case 2 in references/session.md, "Technical choices the
  design points to", covers how a requested part works; a business
  fact no source gives is an ask; the two-readings, named-case and
  kept-data exclusions and the undo test are narrowed.

No label changed: no ask label in P2, P4, P6 or P7 becomes a call
under eb13d58 (p2.7, p2.12, p4.9, p6.5, p7.6 and p7.8b turn on
outside facts, named cases or data kept; p7.1 and p7.7 on
countries; p7.2 and p7.5 left as asks).

## Runs

12 runs, prefix cp8, frozen once at eb13d58. Every run's
plugin-commit.txt reads eb13d58. All exited 0. Scores:
`tmp/int/scoreP/<project>-cp8/`, A.txt and B.txt, two blind opus
scorers each.

## Roll-up

Runs passing, scorer A / scorer B. cp7 is after the rescore on
6f078c5 keys (cp-7.md's table predates it):

| Project | cp7 | cp8 |
|---|---|---|
| P2 vendor stream | 2 / 2 | 0 / 0 |
| P4 clinic reminders | 2 / 0 | 2 / 3 |
| P6 billing events | 2 / 2 | 2 / 1 |
| P7 standard drinks | 3 / 1 | 2 / 1 |

Failing items on cp8, by run:

- P2: testing__contract in all three, both; scrub-on-entry in all
  three, B.
- P4: daylight-saving test in run 3, A.
- P6: design-for-replay in run 1, both; first-slice in run 2, B.
- P7: first-slice in run 1, A; many-more-much-smaller-steps missed
  in runs 1 and 2, B.

## Questions

Per run, run 1 to 3. The classifier is a heuristic, off by about 3
per class.

| Project | cp7, classifier | cp8, classifier | cp8, scorers |
|---|---|---|---|
| P2 | 56, 53, 103 | 41, 47, 41 | 32 to 46 |
| P4 | 35, 44, 32 | 28, 34, 33 | 25 to 33 |
| P6 | 57, 50, 44 | 38, 47, 39 | 36 to 46 |
| P7 | 35, 27, 31 | 28, 23, 34 | 22 to 35 |

Class P, cp8 against cp7: P2 8/6/10 against 13/12/13; P4 8/6/5
against 10/10/8; P6 6/11/17 against 18/22/13; P7 6/4/6 against
9/13/11. Class H (the owner hands it back) rose, as the stand-in
change predicts: 10/6/8, 9/5/8, 6/5/7, 1/3/1 by blind packet.

Class-P kinds (93 asks, keyword sort): how a requested part works
13, an edge case the prompt does not mention 12, valid values 8,
scope 7, meaning of a term 6, rule asks 5, other 41. The largest
repeated ask is how finance gets a month's revenue and what counts
as one, in all three P6 runs.

## Calls

## bs-f3o.7: Work continues past the checkpoint without stopping for the owner
Source: bs-n6y

## bs-f3o.7: How a requested part works is a call when easy to undo
Source: bs-cgh

## Assumed, unchecked, cut

- Assumed: the scorers' item outcomes, read from A.txt and B.txt; no
  design was re-read against them.
- Unchecked: whether the P2 contract fall comes from eb13d58 or is
  run-to-run spread; the stand-in change (4ffa0a1) also lands first
  in cp8.
- Cut: per-label results; they are in A.txt and B.txt.
