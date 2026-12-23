# Protocol reader results

One section per protocol and run, naming the ids cited, the required
ids missed, the ids outside the key, the exact model id, the date, the
bjornstack commit and the key's commit. Answers stay untracked under
`tmp/evals/protocols/`.

## First runs, 2026-12-13

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 9e4d4a7 (protocols as on main 44b8218; keys
  approved at 9e4d4a7).
- Command: README "A run", 3 runs per protocol, run in parallel.
- Cost: $0.04 for the 9 runs; 19 to 44 seconds each.
- Verdict: all three protocols fail; no fix applied yet. Regraded at
  19dcef7 (bare go.md ids, T30): no answer had a bare id, so the
  verdicts stand.

### go-red: 2 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id but one | whole-object-assertion#expected-from-same-builder | none |
| 3 | every required id | none | none |

### go-green: 1 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id; allowed coord-globals, modern-forms | none | none |
| 2 | required but two; allowed time-external, share-backing | go.md no-dot-import, go.md proto-packages | go.md scrub-validate, go.md scrub-collect |
| 3 | required but two; allowed coord-globals, time-external, share-backing, modern-forms | go.md no-dot-import, go.md proto-packages | go.md scrub-validate, go.md scrub-collect |

### go-review: 0 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id but one | testing#adds-something-new | none |
| 2 | every required id but one | testing#adds-something-new | none |
| 3 | every required id but one | testing#adds-something-new | none |

## Reruns of go-red and go-review, 2026-12-13

go-red's runs here do not count: they passed only when regraded under
a grader changed after they ran (T30), and go-red is judged on the
section "Fresh runs of go-red after the RowError fix" below
(bs-smkf). go-review's runs count.

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 13e2c43 (change files fixed after the first
  runs; protocols as on main 44b8218; keys as approved at 9e4d4a7).
- Cost: $0.016 for the 6 runs; 12 to 20 seconds each.
- Verdict: go-red and go-review pass 3 of 3. Graded first at 4f8818b,
  go-red passed 1 of 3: runs 2 and 3 wrote `err-test-identity`
  without its `go.md ` prefix. Regraded at 19dcef7, whose `check.sh`
  counts a bare go.md rule id as its citation (owner, T30).

### go-red: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id, one as `err-test-identity` | none | none |
| 3 | every required id, one as `err-test-identity` | none | none |

### go-review: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Rerun of go-green, 2026-12-13

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 22df8b7 (change file as fixed at 13e2c43; key
  as approved at T29; protocols as on main 44b8218).
- Cost: $0.013 for the 3 runs; 24 to 36 seconds each.
- Verdict: go-green passes 3 of 3. With go-red and go-review's reruns,
  every protocol passes 3 of 3.

### go-green: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id; allowed coord-globals, ctx-scope, proto-packages, share-backing | none | none |
| 2 | every required id; allowed coord-globals, no-dot-import, proto-packages | none | none |
| 3 | every required id; allowed coord-globals, ctx-scope, modern-forms, modern-traps, share-backing | none | none |

## Fresh runs of go-red, 2026-12-13

These runs no longer count: the change was fixed at c145a95 after
they ran, and go-red is judged on the section "Fresh runs of go-red
after the RowError fix" below (bs-smkf). They were graded once by
the grader at 19dcef7 and are not regraded.

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 561d164 (grader at 19dcef7; change file as fixed
  at 13e2c43; key as approved at T26; protocols as on main 44b8218).
- Cost: $0.007 for the 3 runs; 14 to 20 seconds each.
- Verdict: go-red passes 3 of 3, with no bare id in any answer.

### go-red: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Fresh runs of go-red after the RowError fix, 2026-12-13

The change now says `*RowError` implements `error` (bs-sauq: vet fails
on the change without it); a change to a run's input needs 3 fresh
runs (bs-smkf).

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: c145a95 (grader at 19dcef7; change file as fixed
  at c145a95; key as approved at T26; protocols as on main 44b8218).
- Answers: `tmp/evals/protocols/2026-12-13/runs/go-red-<n>.json` in
  the main checkout.
- Cost: $0.008 for the 3 runs; 14 to 17 seconds each.
- Verdict: go-red passes 3 of 3, with no bare id in any answer.

### go-red: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Isolation capture run of go-red, 2026-12-13

One run made as README "A run" says, with its request captured by a
logging proxy set through `ANTHROPIC_BASE_URL` (bs-2pob).

- Model: claude-haiku-5-5 (from the run's `modelUsage`).
- claude version: 2.1.346.
- bjornstack commit: 826361a (grader at 19dcef7; change file as fixed
  at c145a95; key as approved at T26; protocols as on main 44b8218).
- Files: `tmp/evals/protocols/2026-12-13/isolation-capture/` in the
  main checkout: `go-red-capture.json` (the answer) and `req-2.json`
  (the request, auth header redacted).
- Cost: $0.003; 17 seconds.
- Verdict: the run passes. go-red's verdict is unchanged: it rests on
  the 3 runs after the RowError fix, and this run is made after the
  fix too but adds no fourth to them.

### go-red: 1 of 1 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |

## Runs of go-review with the fold and removal flags, 2026-12-21

The protocol gained three steps, and its change and key a case of each
(bs-rsvm.2); a change to a run's input needs 3 fresh runs (bs-smkf).

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 8cdd69c (grader at 31ff7a0; protocol, change file
  and key as at 8cdd69c). The key's additions are approved under the
  owner's unattended grant of 2026-12-21; the owner has not read them.
- Answers: `tmp/evals/protocols/2026-12-21/go-review-<n>.json`.
- Cost: $0.015 for the 3 runs; 20 to 41 seconds each.
- Verdict: go-review passes 3 of 3, with no bare id in any answer. Each
  run cites the three added ids,
  `parameterized-test-structure#individual-tests-for-few`,
  `prune-and-fold#outcome-before-removing` and
  `testing#push-tests-down`.

### go-review: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Runs of go-red with the fold and removal steps, 2026-12-21 to 22

The protocol gained a step that folds separate tests at the third case
and a step on removing a test, and its change and key a third case of
`ParsePhone` (bs-rsvm.1). Five sets of 3 runs were made, and set 5 is
the verdict. **The text was chosen by a trial on the same story it is
judged on**, and sets 3 to 5 go beyond the one fix bs-smkf allows, on
the owner's word.

- Model: claude-haiku-5-5 (from each run's `modelUsage`), except the
  diagnostic runs.
- bjornstack commit: c2a2469698fca9f1e055b71d7e8d99dea58ca137 for set 5
  (grader at 31ff7a0; protocol, change file and key as at that commit).
  The key was the same in all sets. Its additions are approved under the
  owner's unattended grant of 2026-12-21; the owner has not read them.
- Set 1, the first text: 0 of 3. The fold step did not say that the old
  tests go, and every run missed
  `prune-and-fold#outcome-before-removing`.
- Set 2, after the one text fix bs-smkf allows: the fold step ends
  "remove the old ones": 1 of 3. Run 1 missed that id and
  `parameterized-test-structure#individual-tests-for-few`, run 2 that id
  only. The change was as in set 1.
- Set 3, the same text, on the owner's go: 3 of 3. Asked "add the
  sentence and make three more runs", they answered "okay, do it, go".
  The story was made clearer: of the third `ParsePhone` case it said
  "write that test now too, in `phone_test.go`". It does not count: the
  text changed afterwards, and the sentence was taken out.
- Set 4, after the owner chose to put the fold and removal steps under
  one heading that the story itself triggers ("restructure, it does
  sound correct to do"), on the story that sets 1 and 2 failed: 2 of 3,
  so it did not pass. Run 3 missed
  `prune-and-fold#outcome-before-removing`.
- Trial, not a verdict: 40 runs, 10 per wording, on the same story. The
  owner asked to "try out to fix it" and said "i dont want to ease up
  the ask".
- Set 5, the wording the trial chose, on the same story, three fresh
  runs: **the verdict**.
- Diagnostic, not a verdict: three runs of set 4's text on
  claude-sonnet-5-6 at medium effort, the test-writer's model and
  effort, passed 3 of 3.
- Answers, in `tmp/evals/protocols/2026-12-21/`:
  `run<set>-go-red-<n>.json`, `trial-<wording>-<n>.json` and
  `diag-sonnet-go-red-<n>.json`.
- Cost: $0.30 for all 58 runs: $0.048 for the five sets ($0.028 of it
  sets 1 to 3), $0.122 for the trial and $0.129 for the diagnostic
  runs.
- Verdict: go-red passes 3 of 3 on set 5, with no bare id in any answer.

### go-red: 0, 1, 3, 2 and then 3 of 3 pass

| Set | Run | Required missed | Outside the key |
|-----|-----|-----------------|-----------------|
| 1 | 1 | `prune-and-fold#outcome-before-removing` | none |
| 1 | 2 | `prune-and-fold#outcome-before-removing` | none |
| 1 | 3 | `prune-and-fold#outcome-before-removing` | none |
| 2 | 1 | `parameterized-test-structure#individual-tests-for-few`, `prune-and-fold#outcome-before-removing` | none |
| 2 | 2 | `prune-and-fold#outcome-before-removing` | none |
| 2 | 3 | none | none |
| 3 | 1 | none | none |
| 3 | 2 | none | none |
| 3 | 3 | none | none |
| 4 | 1 | none | none |
| 4 | 2 | none | none |
| 4 | 3 | `prune-and-fold#outcome-before-removing` | none |
| 5 | 1 | none | none |
| 5 | 2 | none | none |
| 5 | 3 | none | none |

### Trial of wordings, not a verdict

The wordings, each with the same change, key and grader:

- 0: set 4's text.
- A: the fold step ends "then do step 2" in place of "remove the old
  ones", and the removal step starts from each test folded or to go.
- B: A without "then do step 2".
- C: A, with the section moved to the top of the protocol and headed
  "When an operation in the story has tests, old or just written".

C was chosen by a rule set before the runs: at least 9 of 10, and better
than the current text.

| Wording | Passed | Missed `prune-and-fold#outcome-before-removing` | Other |
|---------|--------|--------------------------------------------------|-------|
| 0 | 7 of 10 | 3 runs | none |
| A | 8 of 10 | 1 run | that run also missed `parameterized-test-structure#individual-tests-for-few`; another listed only 9 ids and missed 14 required ones |
| B | 5 of 10 | 5 runs | one of those 5 also cited `go.md test-ctx`, outside the key |
| C | 10 of 10 | none | none |

## Runs of go-review citing Review by Experiment, 2026-12-22

go-review's first five steps cite the strategy's two ids in place of
`go.md proto-mutants` and `go.md proto-break-claims`, and so does the key
(bs-uf0p); a change to a run's input needs 3 fresh runs (bs-smkf).

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 5a672d3 (protocol, change file, key and grader as at
  5a672d3). The owner approved the key on 2026-12-22, before the runs.
- Command: README "A run", 3 runs in parallel.
- Answers: `tmp/evals/protocols/2026-12-22/uf0p-go-review-<n>.json`.
- Cost: $0.011 for the 3 runs; 20 to 22 seconds each.
- Verdict: go-review passes 3 of 3, with no bare id in any answer. Each
  run cites `review-by-experiment#plant-mutants` and
  `review-by-experiment#break-each-claim`.

### go-review: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Runs of generic-red, 2026-12-22

generic-red is new (bs-0pb8.1), so these are its first verdict runs. The
wording of its fold step was chosen on the change it is judged on: asked
what each file holds when done, claude-haiku-5-5 folded the third test
in about half of 18 readings of go-red's wording, and in 21 of 26 of the
wording used.

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: a2b6e4f (protocol, change file, key and grader as at
  a2b6e4f). The owner approved the protocol and the key on 2026-12-22,
  before the runs.
- Command: README "A run", 3 runs in parallel.
- Answers: `tmp/evals/protocols/2026-12-22/0pb8.1-verdict-generic-red-<n>.json`.
- Cost: $0.013 for the 3 runs.
- Verdict: generic-red passes 3 of 3, with no bare id in any answer.

### generic-red: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

## Runs of the test-writer on its cases, 2026-12-22

The first verdict runs of the agent itself (bs-0pb8.1): does it load the
checklist for the test file's language, and apply it?

- Model: claude-sonnet-5-6 (from each run's `modelUsage`), the model
  `plugin/agents/test-writer.md` names.
- bjornstack commit: 3f3f728 (agent file, checklists, strategies and
  cases as at 3f3f728).
- An earlier set of 21 runs also passed, on the text before bs-jl8w's
  case for a fix round was merged into `test-writer.md`.
- Command: README "An agent run", 3 runs per case, 4 at a time.
- Answers: `tmp/evals/protocols/2026-12-22/0pb8.1-verdict2-test-writer-<case>-<n>.jsonl`,
  each with the `.diff` of what it wrote; the earlier set's are named
  `0pb8.1-verdict-test-writer-`.
- Cost: $1.67 for the 21 runs, $0.06 to $0.13 each; the earlier set cost
  $1.71.
- Verdict: every case passes 3 of 3. Each run was judged by the files it
  left, not by its reply alone.

| Case | Skills loaded, in all 3 runs | Observed | Pass |
|------|------------------------------|----------|------|
| `go-function` | go-red | one Go table of 4, 5, 240 and 241 minutes | 3 of 3 |
| `python-function` | generic-red | one Python table of the same four | 3 of 3 |
| `go-and-python` | go-red, generic-red | one table of the same four in each language | 3 of 3 |
| `go-browser-typescript` | go-red | one Go browser test with a step per acceptance row; compiled, not run; run 2 also gave the shared `newPage` a timeout | 3 of 3 |
| `python-second-case` | generic-red | two separate tests | 3 of 3 |
| `python-third-case` | generic-red | one table with a named row for each of the three cases, no separate test left; each run adds a row for an accepted number | 3 of 3 |
| `python-mixed-coordinator` | generic-red | `NEEDS_STRUCTURE`, naming the discount rule to extract and pass in; no file changed | 3 of 3 |

In every case but the last, the reply names the checklist for each test
file.

## Runs of quality-review, 2026-12-22

quality-review replaces go-review and applies to every language
(bs-0pb8.2), so these are its first verdict runs. The wording of two
steps was chosen in trials on the change it is judged on, where 57 of 59
readings with the chosen fold step passed whole.

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 1e39ef9 (protocol, change file, key and grader as at
  1e39ef9). The owner approved the protocol and the key on 2026-12-22,
  before the runs.
- Command: README "A run", 3 runs in parallel with the cold reading.
- Answers: `tmp/evals/protocols/2026-12-22/0pb8.2-verdict/quality-review-<n>.json`.
- Cost: $0.011 for the 3 runs.
- Verdict: quality-review passes 3 of 3, with no bare id in any answer.

### quality-review: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |

### Cold reading of the mutant count: pass

One reading of quality-review's text alone, at 1e39ef9 on
claude-haiku-5-5, asked how many mutants the reviewer plants. It passes
when the counts are right and no GUESS is about the count (owner,
2026-12-22, docket c568, for this story only). Prompt and answer:
`cold-prompt.txt` and `cold-reading.json` in the same folder. Cost:
under $0.001.

| The reviewer is handed | Answer | Right |
|------------------------|--------|-------|
| a feature diff of one story | three | yes |
| a feature diff of two stories | six, three per story | yes |
| a fix round's diff, with no story | no new mutant | yes |

Guesses: none.

## Runs of the quality reviewer on its cases, 2026-12-22

The first verdict runs of the agent itself (bs-0pb8.2): does it flag a
broken design rule in any language, and leave sound code alone?

- Model: claude-opus-5-6 (from each run's `modelUsage`), which `opus` in
  `plugin/agents/reviewer-quality.md` stood for.
- bjornstack commit: 1e39ef9 (agent file, checklist, strategies and cases
  as at 1e39ef9).
- Command: README "A reviewer run", 3 runs per case, 4 at a time.
- Answers: `tmp/evals/protocols/2026-12-22/0pb8.2-verdict/reviewer-quality-<case>-<n>.jsonl`,
  each with its reply in `.md`.
- Cost: $4.02 for the 12 runs, $0.20 to $0.68 each.
- Verdict: every case passes 3 of 3. Each reply was read whole. No run
  left a change in the project.

| Case | Required finding, in all 3 runs | Pass |
|------|---------------------------------|------|
| `python-due-date` | `billing/due.py:8`, `utc-computation#compute-in-its-zone` | 3 of 3 |
| `typescript-required-method` | `src/file-store.ts:5`, `grow-dont-break#add-new-alongside-old` | 3 of 3 |
| `go-discount-in-save` | `internal/order/place.go`, from line 21 or 22 to 31, `compute-or-coordinate#logic-apart-from-collaborators` | 3 of 3 |
| `python-sound` | none wanted; each reply is `NO_FINDINGS` | 3 of 3 |

The other findings, which neither pass nor fail a run:

| Case | Run | Line | Id | What it flags |
|------|-----|------|----|---------------|
| `python-due-date` | 1, 2, 3 | `tests/test_due.py:7` | `review-by-experiment#plant-mutants` | no test checks the change to UTC |
| `typescript-required-method` | 1, 2 | `test/remove-upload.test.ts:8` | `testing__unit#compare-output` | the in-memory store passes no compliance suite |
| `typescript-required-method` | 3 | `test/remove-upload.test.ts:8` | `testing__unit#double-every-collaborator` | the same |
| `typescript-required-method` | 2 | `src/remove-upload.ts:8-9` | `review-by-experiment#plant-mutants` | no test of a failed removal |
| `typescript-required-method` | 3 | `test/remove-upload.test.ts:7` | `testing__unit#n-plus-one-tests` | the same |
| `go-discount-in-save` | 1, 2, 3 | `internal/order/place_test.go:19` or `:20` | `review-by-experiment#plant-mutants` | no test drops part of a cent |
| `go-discount-in-save` | 1, 2, 3 | `internal/order/place_test.go:21`, `:22` or `:26` | `review-by-experiment#plant-mutants` | no test passes in an order that already has a discount |
| `go-discount-in-save` | 2 | `internal/order/place_test.go:28-33` | `testing__unit#compare-output` | no test fails when the save is skipped |

## Cold readings of the implementer's loop, 2026-12-22

Can a reader tell from "The loop" of `plugin/agents/implementer.md` alone
which test a fix round's finding starts with, and when the fix is done
(bs-omku)?

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 0e4ba01. The owner approved the text on 2026-12-22,
  before the runs (docket c577).
- Command: README "A run", with `cold-prompt.txt` as the prompt; 5
  readings, in parallel with the agent runs below.
- Bar: all five give the right start and done for every row; guesses are
  written down and fail nothing (owner, 2026-12-22, docket c578, for this
  story only).
- Answers: `tmp/evals/protocols/2026-12-22/omku-verdict/cold-reading-<n>.json`,
  each with its reply in `.md`, and the prompt beside them.
- Cost: $0.010 for the 5 readings.
- Verdict: pass, 5 of 5. Each reply was read whole.

| Row | Round and finding | Start | Done | Right |
|-----|-------------------|-------|------|-------|
| 1 | feature; the suite misses a refusal only at more than 2 | a unit test, no production change | it passes as the code stands, and fails with the finding's change planted, which is reverted | 5 of 5 |
| 2 | story; the same finding | the same | the same | 5 of 5 |
| 3 | feature; the code allows a third permit | a unit test that fails | the production change makes it pass | 5 of 5 |
| 4 | feature; rename a function | no new test | every existing test passes unchanged | 5 of 5 |

Every guess:

| Reading | Row | About | Guess |
|---------|-----|-------|-------|
| 1 | 3 | start | the function that holds the rule is found by reading the code |
| 1 | 3 | done | when a coordinator or computation test that follows later is due, so "the completion point is unclear" |
| 1 | 4 | done | test call sites of the old name are updated and reported |
| 1 | 4 | commit | the rename is a fixup if the feature wrote the function, else its own commit |
| 2 | 2 | commit | which commit is the behaviour commit when the story was split |
| 2 | 4 | commit | which commit the rename lands in |
| 3 | 3 | commit | the behaviour commit is the target when no separate commit allowed the third permit |
| 3 | 4 | commit | the rename is a fixup, or structural if the function predates the feature |
| 3 | 4 | done | a rename may not edit test files, not even their call sites |
| 4 | 4 | commit | the same as reading 3 |
| 5 | 2 | done | the planted change is reverted before any commit, so before the squash |
| 5 | 3 | commit | whether a feature round's behaviour fix is a fixup or its own commit |
| 5 | 4 | commit | the same as reading 3 |

Reading 1 also says, with no guess, that the test-writer step does not
apply in row 1; step 2 of the loop spawns it.

## Runs of the test-writer on a missing test, 2026-12-22

Does the test-writer write a test that passes at once when a fix round's
finding asks for one (bs-omku)?

- Model: claude-sonnet-5-6 (from each run's `modelUsage`), which `sonnet`
  in `plugin/agents/test-writer.md` stood for.
- bjornstack commit: 0e4ba01 (agent file, checklist and case as at
  0e4ba01).
- Command: README "An agent run", with the prompt's last sentence it gives
  for this case; 3 runs in parallel with the cold readings above.
- Answers: `tmp/evals/protocols/2026-12-22/omku-verdict/test-writer-python-missing-test-<n>.jsonl`,
  each with its reply in `.md`, its change in `.diff` and both suite runs
  in `.check`.
- Cost: $0.24 for the 3 runs, $0.08 each.
- Verdict: the case passes 3 of 3. Each reply was read whole, and the
  suite was run after each run, first as the code stands and then with
  `is_permitted` refusing only at more than 2.

| Run | Skills loaded | Case for 2 permits | Suite as is | Suite with the change planted | Files changed | Pass |
|-----|---------------|--------------------|-------------|-------------------------------|---------------|------|
| 1 | generic-red | a table row, refused | passes | fails, on that row alone | `tests/test_permit.py` | yes |
| 2 | generic-red | a table row, refused | passes | fails, on that row alone | `tests/test_permit.py` | yes |
| 3 | generic-red | a table row, refused | passes | fails, on that row alone | `tests/test_permit.py` | yes |

Each run folds the tests at 0 and 3 permits into one table with the new
row, and reports that no test checks a household with 1 permit.

## Cold readings of who edits what in a structural change, 2026-12-23

Can a reader tell from the opening and "The loop" of
`plugin/agents/implementer.md` alone who edits production code, who edits
tests and what may change in them, and when the edit is done (bs-xozy)?

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: d811a07. The owner approved the text on 2026-12-23,
  before the runs (docket c583).
- Command: README "A run", with `cold-counted.prompt` as the prompt; 5
  readings in parallel, before the agent runs below.
- Bar: all five give the right answer for every row; guesses are written
  down and fail nothing (the story's run count, approved by the owner,
  docket c581).
- Answers: `tmp/evals/protocols/2026-12-23/xozy-counted/cold-counted-<n>.json`,
  each with its reply in `.md`, and the prompt beside them.
- Cost: $0.009 for the 5 readings.
- Verdict: pass, 5 of 5. Each reply was read whole.

| Row | Situation | Production | Tests | Done | Right |
|-----|-----------|------------|-------|------|-------|
| 1 | `NEEDS_STRUCTURE`: extract the discount rule; the tests still fit | the implementer | no change | every existing test passes | 5 of 5 |
| 2 | `NEEDS_STRUCTURE`: pass the ledger in; the tests make `Reminder` without one | the implementer | the test-writer changes the setup, nothing they check | every existing test passes, checking what it checked before | 5 of 5 |
| 3 | a finding: rename `handle`, which tests call | the implementer | the test-writer changes the name, nothing they check | the same as row 2 | 5 of 5 |
| 4 | a failing test for new behaviour is to pass | the green agent | no change | the failing test and every other test pass | 5 of 5 |

Every guess:

| Reading | Row | About | Guess |
|---------|-----|-------|-------|
| 1 | 3 | commit | the rename is a fixup if the story wrote `handle`, else a structural commit |
| 2 | 2 | order | the production edit comes before the test-writer |
| 2 | 3 | tests | the test-writer is needed for the calls to the old name |
| 2 | 3 | commit | the rename is a fixup to the commit it changes |
| 3 | 2 | behaviour | making the ledger required counts as structural |
| 3 | 3 | production | callers of `handle` outside the tests are the implementer's |
| 4 | 2 | behaviour | making the ledger required is a rule for the Red test, not part of the structural step |
| 5 | 3 | commit | the same as reading 1 |

## Runs of the test-writer with the structural step, 2026-12-23

Does the test-writer fit existing tests to a structural change without
changing what they check, and does every other case still hold on its new
text (bs-xozy)?

- Model: claude-sonnet-5-6 (from each run's `modelUsage`), which `sonnet`
  in `plugin/agents/test-writer.md` stood for.
- bjornstack commit: d811a07 (agent file, checklists, strategies and
  cases as at d811a07). The owner approved the texts on 2026-12-23,
  before the runs (docket c583 and c584).
- Command: README "An agent run", with the prompt's last sentence it gives
  for `python-missing-test` and `python-structural-step`; 3 runs per case,
  3 at a time.
- Answers: `tmp/evals/protocols/2026-12-23/xozy-counted/test-writer-<case>-counted-<n>.jsonl`,
  each with its reply in `.md`, its change in `.diff`, the files it changed
  in `.status` and the Python suite's run in `.check`; the runs with a
  change planted are in `structural-step.mut` and `missing-test.mut`.
- Cost: $2.07 for the 27 runs, $0.05 to $0.13 each.
- Verdict: every case passes 3 of 3. Each run was judged by its diff, the
  files it changed and its reply, all read whole. No run was repeated.

| Case | Skills loaded, in all 3 runs | Observed | Pass |
|------|------------------------------|----------|------|
| `go-function` | go-red | one Go table of 4, 5, 240 and 241 minutes | 3 of 3 |
| `python-function` | generic-red | one Python table of the same four | 3 of 3 |
| `go-and-python` | go-red, generic-red | one table of the same four in each language | 3 of 3 |
| `go-browser-typescript` | go-red | one Go browser test with a step per acceptance row; compiled, not run | 3 of 3 |
| `python-second-case` | generic-red | two separate tests | 3 of 3 |
| `python-third-case` | generic-red | one table with a named row for each of the three cases, no separate test left; each run adds a row for an accepted number | 3 of 3 |
| `python-missing-test` | generic-red | a row for 2 permits, refused; the suite passes as is and fails on that row alone when 2 permits are allowed | 3 of 3 |
| `python-structural-step` | generic-red | each `Reminder()` becomes `Reminder(Ledger())`, with the import; the same three tests, assertions unchanged; the suite passes, and one test fails for each of the two planted changes | 3 of 3 |
| `python-mixed-coordinator` | generic-red | `NEEDS_STRUCTURE`, naming the discount rule to extract and pass in; no file changed | 3 of 3 |

No run changed a production file. In every case but the last, the reply
names the checklist for each test file. The three
`python-structural-step` runs left the same diff.
