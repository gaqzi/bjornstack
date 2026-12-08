# Report: Tell a rate-limited call apart (p5-d6q.2), fix round 1

Status: DONE

## Built
Both findings are fixed, and no fixup commit is left in the history. Branch worktree-agent-a4186d0c355f39e8b holds one commit on top of Base c297aaa, "Tell a rate-limited call apart, with its wait", head 51b715d3cc4b2f7e4924d9e75db60c2b93b412c1.
Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/agent-a4186d0c355f39e8b

Changes, all in tests; client.go is unchanged:
- Finding 2 (ruling applied): removed `TestGetOrderOfARateLimitedAPIIsTheRateLimitedKindWithTheRetryAfterAndTheAPIMessage` and its helpers from `client_test.go`. That file is now identical to the base.
- Finding 1: added `client_internal_test.go` (package `orders`). Its test, `TestGetOrderOfARateLimitedAPIIsTheRateLimitedKindWithTheWaitUntilTheRetryAfterDateAndTheAPIMessage`, uses a fake transport answering 429 with `Retry-After: Wed, 21 Oct 2026 07:28:00 GMT`. It sets `client.now` to 2026-10-21T07:27:30Z, calls `GetOrder`, and expects the rate-limited kind, a 30s wait and the message "rate limit exceeded". It reuses `failure` and `observe` from `errors_test.go` and makes one comparison.

## Checks
- Mutation 1: passing `time.Time{}` instead of `c.now()` in `errorFromResponse` makes the new test fail (`RetryAfter` huge, want 30s).
- Mutation 2: passing a nil header in `errorFromResponse` makes the new test fail (`RetryAfter` 0s, want 30s).
- Both mutations were reverted; client.go matched HEAD afterwards.
- `go vet` and `go test ./...` printed `ok example.com/orders`, with `GOCACHE=$TMPDIR/gocache`. The sandbox still refuses `.gocache/`, so `script/test` was not run.
- The per-commit script exited 0 after the squash.

Commit shape: one behavioural commit, no structural one.

## Arbiter rulings
None.

## Assumed, unchecked, cut
- Assumed: the mutation results come from the test-writer's report. The implementer did not re-run them, but checked that the tree is clean and the suite is green after the squash.
- Unchecked: `script/test` was not run (the sandbox refused `.gocache/`).
- Unchecked: epic assumptions A1-A10 were still not read (carried over from round 0).
- Cut: nothing.
