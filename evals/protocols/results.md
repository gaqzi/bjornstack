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
- Verdict: all three protocols fail; no fix applied yet.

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

- Model: claude-haiku-5-5 (from each run's `modelUsage`).
- bjornstack commit: 13e2c43 (change files fixed after the first
  runs; protocols as on main 44b8218; keys as approved at 9e4d4a7).
- Cost: $0.016 for the 6 runs; 12 to 20 seconds each.
- Verdict: go-review passes 3 of 3. go-red fails by `check.sh`: runs
  2 and 3 cite every required id but write `err-test-identity`
  without its `go.md ` prefix, which `check.sh` counts as a miss and
  an id outside the key. Read as ids, go-red would pass 3 of 3.

### go-red: 1 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id, one as `err-test-identity` | go.md err-test-identity | err-test-identity |
| 3 | every required id, one as `err-test-identity` | go.md err-test-identity | err-test-identity |

### go-review: 3 of 3 pass

| Run | Cited | Required missed | Outside the key |
|-----|-------|-----------------|-----------------|
| 1 | every required id | none | none |
| 2 | every required id | none | none |
| 3 | every required id | none | none |
