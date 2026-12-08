# Brief: Feature fix round 1 for epic p5-d6q, "Errors callers can check in code"

## Findings
The feature review selected this finding. Fix only what the Coordinator's
ruling below asks; the reviewer's ceiling suggestion is not part of this
round.

Verbatim from reviewer-security:

/Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-d6q-checkable-errors/client.go:182 [should] security
- Says: the `RetryAfter` doc (client.go:87) and the README promise "how long the API asked the caller to wait". The `retryAfter` comment says a negative value is no wait. The README example passes it straight to `time.Sleep`.
- Does: `time.Duration(seconds) * time.Second` overflows int64 with no check. A run confirmed it:
  - `Retry-After: 9223372037` gives `-2562047h47m16s`, a negative wait the doc says cannot happen.
  - `18446744074` wraps round to `290ms`.
  - `99999999` gives `27777h` (about 3 years), with no limit.
  - Line 188 does the same for a far-future HTTP date: `Sub` saturates at about 292 years.
  - So a buggy or hostile server, or a man in the middle on a plain-HTTP base URL, can make a caller that follows the README hang its goroutine for years, or skip the wait entirely.
- Do: reject a seconds value that would overflow. For example, treat `seconds > math.MaxInt64/int64(time.Second)` as unparseable, which means no wait, or saturate it. Then decide whether to clamp both branches to a documented ceiling. A ceiling is a product call for the coordinator or owner. The overflow fix is not. Either way, add rows to `TestRetryAfter` for an overflowing seconds value.

Coordinator's ruling (a call, recorded in calls.md):
- A Retry-After seconds value too large for a `time.Duration` counts as
  unparseable and gives no wait (RetryAfter 0), the same as any other
  unparseable value in `retryAfter`. Do not saturate.
- Add no ceiling, to either the seconds or the date branch. A ceiling is
  the owner's call and is raised separately.
- Add `TestRetryAfter` rows for overflowing seconds values, at least
  "9223372037" and "18446744074", each expecting 0.

## Epic context
Epic p5-d6q, read with `bd show p5-d6q` (read only). Its three stories
landed on the feature branch:
- p5-d6q.1 not-found: `orders.ErrNotFound`.
- p5-d6q.2 rate-limited: `orders.ErrRateLimited`, `*orders.RateLimitedError`
  with `RetryAfter time.Duration`, zero when the API sent none (owner t24).
  A Retry-After date is converted to UTC where it is read; the wait is
  that instant minus now, and zero if it has passed (t53). Retry-After as a
  date is tested in a unit test with "now" passed in, not through a clock
  (t18).
- p5-d6q.3 invalid input: `orders.ErrInvalidInput`, `*orders.InvalidInputError`
  with `Fields`.
Story briefs and reports, for background:
/Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-d6q-checkable-errors/.dispatch/p5-d6q-checkable-errors/{e1-not-found,e2-rate-limited,e3-invalid-fields}/{brief,report}.md

## Codebase
Entry point: `retryAfter` in client.go (around line 178-188), tested by
`TestRetryAfter` in errors_test.go.
Existing patterns to follow: the `TestRetryAfter` table in errors_test.go.
Conventions: CLAUDE.md and AGENTS.md at the repo root.
Test command: script/test
(it may be refused `.gocache/` in the sandbox; the stories ran
`go vet ./...` and `go test ./...` with `GOCACHE=$TMPDIR/gocache GOTOOLCHAIN=local`)
Worktree: the feature's worktree,
/Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-d6q-checkable-errors,
branch worktree-p5-d6q-checkable-errors, branch point main at
432e3afb9b0fb9a5c762714d9f1354f79a356efa (main moved from f00f961; the
feature must be rebased onto 432e3af). Work and commit only there, by
absolute path. Its `.dispatch/p5-d6q-checkable-errors/` directory is the
coordinator's: do not edit it.
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
(it needs python3; with asdf and no version set, run it with
`ASDF_PYTHON_VERSION=3.13.5`). Run it as `<path> f00f961522e0e67d31b6345f4e71941d57cb9ed9 '<test command>'`.
Commits: the fix corrects commit 51b715d "Tell a rate-limited call apart,
with its wait". Commit it as `git commit --fixup=51b715d3cc4b2f7e4924d9e75db60c2b93b412c1`
and squash it into that commit at once (autosquash onto the branch
point), so the branch is again three commits with no fixup. Each
message gives the story's why from the story, in the user's words.
Merging is the coordinator's.
Tracker: the coordinator holds the tracker state; claim, close or update
nothing in the tracker.

## Decisions already made
- Callers compare identities with `errors.Is`, and read the wait and the
  wrong fields as data with `errors.As`. (t36)
- Turning an error body into its kind is a pure function. (t45)
- Each error's message stays exactly today's README string. (t40)
- No new export unless a caller uses it. (t58)
- No new package. (t34)

Memories: run `bd memories retry` for project facts that bear on asking
the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0`
for the user's earlier rulings on a like question.

## Rulings

## Output
Ledger: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-d6q-checkable-errors/.dispatch/ledger.md
Report: in your hand-back

## Escalation packet
When you stop with NEEDS_DECISION, put this in the report:
  Asked: <what the story requires, one sentence>
  Blocked by: <the fact or conflict, one sentence>
  Options:
    1. <option> — <consequence>
    2. <option> — <consequence>
  Recommendation: <one option and why, two sentences at most>
  Evidence: <file:line, test name, story line>
