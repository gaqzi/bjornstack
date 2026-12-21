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
