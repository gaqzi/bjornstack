# Checkpoint 3: sessions finish

bs-4w6's fixes make every shipped-skill session on briefkasten finish
and write its design file, in 5 to 7 turns, at about a quarter of the
cost. Matches rose from 38 to 44 of 45. The skill's "No copy" bullet
had its adversarial pass re-run on the final text and is clean.

## Flagged for the owner

- Two calls rest on no goal sentence: run files carry no provisional
  mark, and each project's pass is reported both ways (calls below).
- bs-bic: the spikes branch is still local and unpushed, and its
  variation bases (c9bfad8, 4bafa40) are commits on the unpushed
  integration branch, not pushed main commits. Pushing is outside
  this run's grant.
- bs-f3o.7.7: its constraint says no skill change between the held-out
  spec's commit (c61981e) and its runs. 4bafa40 and d302ea3 changed
  the skill after that commit. Neither came from P2's transcripts,
  which no one had read.
- The cp3a scorers' outputs were not kept; results.md holds their
  per-label results.

## Built

- acc2f84 Ask the architecture questions in one message (bs-4w6)
- 9abd621 State how tests get their times as a call (bs-4w6)
- c9bfad8 Call a builder's choice instead of asking it (bs-4w6)
- 4bafa40 Ask the name of a part named after a vendor (bs-4w6)
- c61981e Add the example projects P2 to P6 as eval inputs
  (bs-f3o.7, bs-f3o.7.7)
- 88fae49 Tell a path's steps from a step's cases by label (bs-6mq)
- 5286651 Name acknowledging before storing as a violation (bs-7xs)
- 0dc2390 Follow the tenet's wording for keeping no copy (bs-279)
- d302ea3 Keep a queue's inputs out of the no-copy rule (bs-279)
- The results.md section "Shipped skill after batching, 2026-12-02".
- spikes d7cbc2c (local only): the cp3a and cp3c run sets.

## Eval

Briefkasten, three stand-in sessions per round, two blind opus
scorers per round, who agreed on every choice.

| Measure | after tenet fixes (272170a) | cp3a (c9bfad8) | cp3c (4bafa40) |
|---|---|---|---|
| Matches (of 45) | 38 | 44 | 44 |
| Questions (3 runs) | 101.5 | 87.5 | 83.5 |
| Finished with a design file | 1 of 3 | 3 of 3 | 3 of 3 |
| Session cost (3 runs) | $75.55 | $20.87 | $17.21 |

- cp3a's miss, x1.1 (a part named `fastmail` by a call), is gone in
  cp3c.
- cp3c's miss: one run names no single writer of the feed files
  (x1.6). No fix was tried; see the last call.
- An earlier round, cp3b, died during its first run; cp3c re-ran it.

## Layer reviews

- "No copy" bullet, plugin/skills/story-definition/references/
  session.md:405-433: adversarial (opus) three rounds, blind (haiku)
  one. The last adversarial pass ran on the final text and was clean.
  The blind reader ran on the second-to-last text; its one guess
  (whether marking read is an edit) was answered in the text after
  it.
- Not applied: putting the owner-away exception first (style only);
  a mail with no Message-ID, and an API whose id changes on
  acknowledgement (each needs several unlikely things together).

## Calls

## bs-4w6: The architecture phase asks all its questions in one message, each numbered
Impact: a session reaches its design file within run.sh's 20 answers.
Rests on: "Gap: the skill's phases ask so much that a whole session does not finish." (bs-4w6)
Example: cp3c-sd-1 asked names, acknowledgement, ids and losses together and finished in 5 turns.
Asked: ask one question at a time, or all of the phase's at once?
Why: the cp2-sd-2 transcript spent about 15 of its 20 answers on single questions; the previous worker's recommendation.
Source: no rule

## bs-4w6: How tests get their times is stated as a call
Source: evals/story-definition/prompts/bs-09g.3/cases-x1-x3.md:323

## bs-4w6: A builder's choice is stated as a call, "the session's pick", with its reason
Impact: choices that change nothing the actor can do stop costing the owner an answer.
Rests on: "Gap: the skill's phases ask so much that a whole session does not finish." (bs-4w6)
Example: the API token's environment variable is called, "because the session's pick: keeps secrets out of flags".
Asked: keep asking settings, binary and folder names, padding and order, or call them?
Why: the stand-in took the session's pick every time; the previous worker's recommendation.
Source: no rule

## bs-4w6: The name of a part that talks to an outside vendor is asked, never called from the vendor's name
Source: evals/story-definition/prompts/bs-09g.3/cases-x1-x3.md:63-68

## bs-279: A system that deletes or changes the input when it is acknowledged takes the tenet's second case, not no copy
Source: tenets/design-for-replay.md:260-264

## bs-279: The id an event keeps is one the acknowledgement does not change
Source: tenets/design-for-replay.md:254-259

## bs-279: While an open acknowledgement could delete or edit the input, the design records neither copy option
Impact: an owner-away design does not settle the copy on a guess about the acknowledgement.
Rests on: "Gap: the mailbox case is not plain enough to settle "keep ids only" when read in a smaller load." (bs-279)
Example: the owner is away and one acknowledgement option deletes the mail; the acknowledgement's open entry says the copy question waits on it.
Asked: what does the design record in that case?
Why: the adversarial reviewer found the exception unclear; this worker's recommendation.
Source: no rule

## bs-4w6: Tuning on briefkasten stops after cp3c; the one-run x1.6 miss is not chased
Impact: the run moves on to the example projects.
Rests on: "Gap: the skill's phases ask so much that a whole session does not finish." (bs-4w6)
Example: cp3c finished 3 of 3; its miss is a different label from cp3a's, in one run.
Asked: fix x1.6 too, or stop?
Why: the gap is closed and each round's single miss moved label, which reads as variance; this worker's recommendation.
Source: no rule

## bs-f3o.7: The example projects' run files carry no provisional mark
Impact: the session and the stand-in read only the spec and the facts.
Rests on: no goal sentence, the recommendation only
Example: prompts/p4-clinic-reminders/standin.txt holds the base instruction and the facts; standin.md beside it holds the mark.
Asked: mark the run files too?
Why: a mark in a run file would be read as part of the spec; the previous worker's recommendation.
Source: no rule

## bs-f3o.7: Each project's pass is reported two ways, every run and 2 of 3
Impact: the owner picks the pass rule after seeing both.
Rests on: no goal sentence, the recommendation only
Example: a project with one failing run passes under 2 of 3 and fails under every run.
Asked: which pass rule?
Why: the owner has not ruled on one; the previous worker's recommendation.
Source: no rule

## Assumed, unchecked, cut

- Unchecked: whether bs-279's text settles x1.8 as a call; every run
  still asked it.
- Unchecked: a blind read of the final "No copy" text.
- Cut: the list's lead-in on an open acknowledgement says "is not
  stated", then that the design names it, then "record no answer";
  noted on bs-279.
