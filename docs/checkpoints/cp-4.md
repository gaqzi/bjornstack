# Checkpoint 4: the example projects

Provisional: the owner has not ruled on the project list, the
stand-in sheets, the keys, the labels or stand-in runs as the verdict.

The shipped skill finishes every session on the five example
projects: all 15 runs wrote a complete design file. No run passes.
The failures cluster on test design and rollout: test layers,
contract and compliance suites, flags, and health signals. The
sessions mostly never read the strategy that decides them. One fix
(2b2cb04) made every P4 re-run read the contract strategies and get
both right. P4 still fails on other items.

## Flagged for the owner

- Open question (bs-pgr): should a session treat the owner as present
  unless the prompt says they are away? All three P5 runs and one P4
  run asked nothing and wrote every story in turn 1, saying "I
  couldn't ask you anything during the session".
  - (a) Present unless the prompt says away. Recommended: it matches
    the harness's `--owner-away` convention, and owner items get
    asked.
  - (b) Keep it as now. The session decides from how it is run.
- Questions went up, against "too much building time is lost to
  answering questions which mostly can be answered without me". P2
  and P6 asked 38 to 44 per run, against 27 to 29 on briefkasten. P4
  rose from 29-31 to 37-50 after the fix. Every run asked the flag
  question (flag-your-changes) and the unhappy path, which the keys
  call rule items.
- One call rests on no goal sentence: the pass rule (calls below).
- bs-f3o.7.7: the skill changed after P2's spec was committed
  (4bafa40, d302ea3; neither from P2's transcripts). The results say
  so.
- bs-bic: the Stage C run sets are not on the spikes branch, and that
  branch is still unpushed.
- No baseline arm was run, so the epic's criterion ("at least as many
  right as the baseline, fewer asked needlessly") is not checked.

## Built

- 2b2cb04 Read the contract strategies for each stub (bs-f3o.7):
  plugin/skills/story-definition/references/session.md:22-39.
- b824b53 Record the example-project runs (bs-f3o.7, bs-f3o.7.7):
  evals/story-definition/results.md, "Example projects P2 to P6,
  2026-12-02".
- Filed bs-pgr (feedback, triage): the owner-away misread.
- Comments on bs-f3o.7.

## Roll-up

Two blind opus scorers per project. A run passes when no key item is
wrong, missed or late.

| Project | Status | Key items right per run (A / B) | Questions per run | Every run | 2 of 3 |
|---|---|---|---|---|---|
| P2 vendor stream | held out | 12-13 / 12-13 | 41, 44, 41 | FAIL | FAIL |
| P3 CSV export | tuning | 5 of 7 / 5 of 7 | 10, 0, 1 | FAIL | FAIL |
| P4 clinic reminders | tuning | 6 / 5-6 of 13 | 31, 0, 29 | FAIL | FAIL |
| P4 after 2b2cb04 | tuning | 8-9 / 8-9 of 13 | 37, 50, 48 | FAIL | FAIL |
| P5 client library | tuning | 5-8 / 4-6 | 14, 13, 17 | FAIL | FAIL |
| P6 billing events | tuning | 4-9 / 4-8 of 15 | 38, 41, 40 | FAIL | FAIL |

Cost: $126.42 for the 15 sessions, $33.85 for the P4 re-run.

## Rule by project

Runs failing the rule, of 3, on d302ea3; "-" not scored, "ok" none
fail; "(an)" the failure is asked needlessly.

| Rule | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|
| boundary-communication | ok | - | ok | - | 3 |
| compliance-test-suites | - | - | 3 (ok after fix) | ok | - |
| compute-or-coordinate | ok | ok | ok | - | 1 |
| design-for-replay | ok | - | ok | - | 1 |
| domain-first-packaging | 3 (an) | - | - | - | - |
| dont-fly-blind | 3 (an) | - | 3 | - | 3 |
| earned-abstraction | - | 3 | - | - | - |
| be-your-name | - | - | - | 1 | - |
| failure-identity | - | - | 2 | ok | - |
| first-slice | 2 | ok | ok (2 after fix) | ok | ok |
| flag-your-changes | 3 | - | 3 (an) | 2 | 2 |
| grow-dont-break | ok | - | - | 3 (an) | 3 (an) |
| intentionally-public | - | - | - | 1 (an) | - |
| many-more-much-smaller-steps | - | ok | - | - | 3 |
| practicality-beats-purity | - | - | - | - | 3 |
| recorded-old-forms | - | ok | - | - | - |
| say-it-once | - | - | - | 3 | - |
| scrub-on-entry | 2 | - | - | - | - |
| testing (layer selection) | - | 3 | 3 | - | 3 |
| testing__black-box-integration | - | - | 3 | - | - |
| testing__contract | 3 | - | 3 (ok after fix) | - | - |
| tidy-or-change | - | ok | - | - | - |
| time-in-tests | ok | - | ok | - | 1 |
| utc-computation | ok | - | 3 | - | 1 (an) |

## Failures

One line per rule and project, on d302ea3; runs are
cp4a-<project>-<n>. The scorers' lines are in
tmp/int/scoreP/<project>/.

- P2 1-3, testing__contract: missed or wrong; no consumer contract on
  the vendor fields (testing__contract steps 1 to 3).
- P2 1-3, flag-your-changes: wrong; a setting gates the consumer, key
  says no code flag (step 1).
- P2 1, 3, scrub-on-entry: wrong; validity asked, price 0 accepted
  (steps 1 to 6).
- P2 2, 3, first-slice: wrong; the slice after slice 0 called, key
  says the owner picks.
- P2 1-3, domain-first-packaging: asked needlessly (names).
- P3 1-3, earned-abstraction: wrong; right shape, no case count, cited
  to boundary-communication (steps 1 to 3).
- P3 1-3, testing: wrong; no testing step cited (steps 2 to 4).
- P4 1-3, utc-computation: wrong; appointments kept as UTC instants
  (utc-unless-one-zone-matters).
- P4 1-3, compliance-test-suites and testing__contract: missed
  (compliance steps 1, 2, 5; contract step 2).
- P4 1-3, testing__black-box-integration: wrong; a moved appointment
  as the unhappy path (steps 1, 2, 5).
- P4 1-3, testing: wrong or missed; no contract layer (steps 2 to 4).
- P4 1-3, dont-fly-blind: wrong or asked needlessly; no
  due-but-not-sent signal by rule.
- P4 1, 3, failure-identity: wrong or asked needlessly (steps 1 to 3).
- P5 1-3, say-it-once: missed; where the deprecation's reason lives is
  never decided (step 2).
- P5 1, 2, flag-your-changes: missed (step 1).
- P5 1, be-your-name: wrong; `Backoff` as the session's pick.
- P5 2, grow-dont-break: wrong or asked needlessly; ListOrders
  rerouted (steps 1, 3, 5).
- P6 1-3, boundary-communication: wrong or asked needlessly; direct
  reads kept (single-owner step 4).
- P6 1-3, many-more-much-smaller-steps: missed ("Bundled changes with
  shared rollback fate").
- P6 1-3, practicality-beats-purity: missed; the import's skips not
  named or agreed.
- P6 1-3, dont-fly-blind: missed or wrong; no mismatch, double-charge
  or lag signals.
- P6 1-3, testing: wrong; no processor contract test (steps 2 to 4).
- P6 1, 3, flag-your-changes: wrong; no narrow first scope (steps 1
  to 5).
- P6 3, design-for-replay, compute-or-coordinate, time-in-tests: one
  asked needlessly, two missed; charge and revenue amounts never
  designed.

Failure counts by rule, runs on d302ea3: flag-your-changes 10,
testing 9, dont-fly-blind 9, testing__contract 6, grow-dont-break 6,
utc-computation 4, compliance-test-suites 3,
testing__black-box-integration 3, earned-abstraction 3, say-it-once 3,
boundary-communication 3, many-more-much-smaller-steps 3,
practicality-beats-purity 3, domain-first-packaging 3, scrub-on-entry
2, first-slice 2, failure-identity 2, be-your-name 1,
intentionally-public 1, design-for-replay 1, compute-or-coordinate 1,
time-in-tests 1.

## Layer reviews

- The stub paragraph, session.md:22-39: blind (haiku) one round,
  adversarial (opus) three rounds. The last adversarial pass ran on
  the final text and was clean. The blind reader read the first
  draft; its two guesses (the compliance skip, whether captured
  responses are a fake) were answered in the text after it.
- Not applied: telling the session what to do for a provider contract
  whose consumers nobody can collect. That gap is in the strategy's
  own text.

## Calls

## bs-f3o.7: Verification reads testing__contract for each stub and compliance-test-suites for each shared interface
Impact: designs settle contract tests and one shared suite instead of missing them.
Rests on: "As the owner building software with agents, I need story definition and design to apply my ways of building, so that agents build software reliably." (bs-f3o.7)
Example: P4 re-run: all three runs read both strategies and got both items right, against missed in 3 of 3.
Asked: which one fix should the tuning projects drive?
Why: it is the most repeated cause across P2, P4 and P6, and a skill line can fix it without touching the index; this worker's recommendation.
Source: no rule

## bs-f3o.7: The index entries keep their text; the fix goes in the skill's phase
Source: bs-dum

## bs-f3o.7: A run passes when no key item is wrong, missed or late
Impact: each project gets a verdict without a baseline arm.
Rests on: no goal sentence, the recommendation only
Example: p5-3 has one missed item (say-it-once) and fails; an asked-needlessly item alone would not fail it.
Asked: what does a run pass on, with no baseline run?
Why: the epic's criterion needs a baseline; this keeps its "no wrong outcome" part; this worker's recommendation.
Source: no rule

## bs-f3o.7: P2's results do not drive the fix
Source: evals/story-definition/specs/README.md:10

## Assumed, unchecked, cut

- Unchecked: whether the fix changes P2 or P6, which also lack
  contract tests; only P4 was re-run.
- Unchecked: earned-abstraction's and testing's routing (P3); not
  fixed, one fix only.
- Cut: the scorers' per-label results; they are in
  tmp/int/scoreP/<project>/.
