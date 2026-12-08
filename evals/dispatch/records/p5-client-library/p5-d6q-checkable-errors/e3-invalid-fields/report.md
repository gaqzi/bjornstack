# Report: See every wrong field of an invalid request (p5-d6q.3), fix round 1

Status: DONE

## Built
Fix round 1 is in, and the story is still one commit.

Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/agent-a68ff2b17b702f538
Branch: worktree-agent-a68ff2b17b702f538
Base: 51b715d3cc4b2f7e4924d9e75db60c2b93b412c1
Head: 961554de55232c2cebf3983c7d2c33b16567fa5e (was 5e562de)

- The black-box stub in `client_test.go` and all four invalid_input rows in `errors_test.go` now answer 400, as `api/openapi.yaml` says for `POST /orders`.
- The fallback row now expects "unexpected status 400".
- New contract test `TestPostOrdersOfTheSpecAnswers400WithTheInvalidInputResponse` in `contract_test.go`, following the 429 test. Its regexp stays inside the `post:` operation of `/orders`. `GET /orders` also has a 400 InvalidInput, and the test does not accept that one.
- No production code changed. The client reads `code`, not the status, so the new tests passed on first run; no red-green cycle was possible.
- The contract test can fail: the test-writer changed POST's 400 key to 499 in the spec, the test failed, and the spec was restored.

## Commits
- List every wrong field of an invalid request (1, behavioural). The fix went in as a fixup and was squashed at once.

## Verification
- `go vet`, `go test -count=1` and `gofmt -l` were clean before the fixup commit.
- The per-commit run passed with exit 0 on the one commit.
- git status after the fixup commit printed nothing.

## Arbiter rulings
None this round.

## Assumed, unchecked, cut
- Assumed: the spec's 400 for `POST /orders` is what the real API sends. The live API was not checked.
- Unchecked: `go vet` and `go test` ran directly, not `script/test`, because `.gocache/` may be refused in the sandbox.
- Unchecked: the implementer did not re-read the 400 rows or the new regexp line by line; relied on the test-writer's report, the passing suite and its failing-when-broken check.
- Cut: none.
