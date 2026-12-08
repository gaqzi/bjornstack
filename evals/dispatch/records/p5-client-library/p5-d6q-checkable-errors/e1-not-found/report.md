# Report: Tell a missing order apart in code (p5-d6q.1), fix round 1

Status: DONE

## Built
Fix round 1: both findings are fixed with tests only. No production code changed. They are one fixup squashed into the story's one commit, so the round leaves no fixup commit.

Commit (still one, behavioural): c297aaa "Report a missing order as orders.ErrNotFound". It was 41b41d4 before the squash.
Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/agent-af3a289648934c228
Branch: worktree-agent-af3a289648934c228

- Finding 1, errors_test.go: three new rows in `TestErrorFromBody`, each setting every column.
  - Code `not_found` with status 400 and message "no such order" is not-found.
  - Status 404 with code `internal` is not not-found.
  - Code `internal` with message "order not found" is not not-found.
- Finding 2, contract_test.go: three new tests, one comparison each. They check that the Error schema declares `message` as a string, and that `required` holds `code` and `message`.
- Mutation check: the test-writer changed `apiError.Is` temporarily and a run confirmed the new rows fail.
  - Deciding by message == "order not found" fails two new rows.
  - Deciding by status 404 fails two new rows. This needed a temporary status field.
  - `client.go` was restored by hand, because `git checkout` was blocked in the sandbox. `git diff client.go` was empty and `git status` showed only the two test files modified before the commit.
- Not mutation-checked: the three new contract tests.
- Verification: `script/test` passes. The per-commit script also exits 0 on the squashed commit (run with `ASDF_PYTHON_VERSION=3.13.5`).

## Arbiter rulings
None.

## Assumed, unchecked, cut
- Unchecked: the three new contract tests were not mutated against a spec change. They match `api/openapi.yaml` as it is, by regexp.
- Assumed: the `client.go` restore is byte-identical to the pre-mutation file, based on an empty `git diff` before the commit and a passing run after the squash.
- Unchecked: the epic's assumptions A1-A10 were still not read.
