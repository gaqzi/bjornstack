# Brief: feature fix round for p5-tis (List a large account's orders page by page)

## Findings to fix
Selected from the feature's security and quality review, verbatim. Paths
are in the feature worktree named on the Worktree line.

### Security finding S1 (should)
- **Where:** order_iterator.go:33-45 (`Next`'s `for len(it.buffer) == 0` loop).
- **Failure:** If the API keeps returning empty pages with a non-empty `next_cursor`, one call to `Next()` sends requests forever and never returns. This can come from a buggy, compromised or proxied API, or a hand-edited recording. A cursor that cycles (for example `c-100` back to `c-0`) gives an endless run of duplicate orders. `RecordedTransport` ignores `ctx` (recorded_transport.go:76), so cancelling does not stop the spin there either.
- **What to do instead:**
  - End the iteration with an error when a page's `NextCursor` equals the cursor just sent.
  - Check `it.ctx.Err()` before each fetch, so a cancelled context stops the loop even with a transport that ignores ctx.

Coordinator's scope note: the reviewer's optional third point (end with an
error on an empty page that has a next cursor) is not selected; keep the
existing empty-middle-page behaviour and its test. Do not edit the
client's error translation (`call`, `errorFromResponse`).

### Quality finding Q2 (should)
all_orders_test.go:117-127 (`TestListOrders_ARecordingFromTheCurrentReleaseReplaysUnchanged`)
- Rule: an existing pattern was not followed. client_test.go `TestARecordedListOrdersReplaysWithoutTheAPI` makes a recording by running `NewRecordingTransport` against a stub API. This test hand-writes the recording JSON and copies the private file-naming rule from recorded_transport.go `recordingFile` (`url.PathEscape("GET /orders")+".json"`) into a black-box test.
- Two costs:
  - If the naming or format changes, the test breaks for a reason unrelated to ListOrders.
  - The implementer had to list as unchecked whether the file matches what the release writes.
- Instead: record through `orders.NewRecordingTransport` against `stubAPI`, answering `{"orders":[...],"next_cursor":"c-100"}`, close the API, then replay, as client_test.go does. NewRecordingTransport is unchanged by this feature, so it still writes what the current release writes.
- Keep what the test proves today: a ListOrders that follows cursors fails it (the recorded body carries a non-empty next_cursor).

### Quality finding Q1 (should)
order_iterator.go:24-28
- Rule: an existing pattern was not followed. Every other `Client` method (ListOrders, ListOrdersPage, GetOrder, CreateOrder) lives in client.go, and the L2 brief names client.go as the entry point. `AllOrders` sits in order_iterator.go, so a reader scanning client.go for the Client's methods misses it.
- Instead: move `AllOrders` into client.go beside `ListOrdersPage`. Keep `OrderIterator` and `newOrderIterator` in order_iterator.go.

### Quality finding Q4 (should)
Comments that narrate the change. Instead: delete these phrases and keep only what explains the code as it stands. Base code carries no tracker IDs or process notes.
- all_orders_test.go:3, "(p5-tis.2)", and paged_orders_test.go:3, "(p5-tis.1)": tracker IDs.
- all_orders_test.go:8-9 and paged_orders_test.go:8-9, "which is why the file is small": defends the change to a reviewer.
- all_orders_test.go:116, "It passes before AllOrders exists.": describes the TDD sequence, not the test.

## Epic context
Epic p5-tis (`bd show p5-tis`; run bd outside the sandbox if it fails with
"operation not permitted"). Stories p5-tis.1 (ListOrdersPage) and p5-tis.2
(AllOrders, ListOrders deprecation) are on the feature branch; their
briefs are in .dispatch/p5-tis-paged-orders/l1-orders-page/brief.md and
l2-all-orders/brief.md in the feature worktree, with the decisions
already made. Honour those decisions; the ones that bear here:
- `Client.AllOrders(ctx)` is a scanner-style iterator (`Next`, `Order`, `Err`).
- No retry of a failed page inside the listing.
- `ListOrders(ctx)` keeps sending exactly the request it sends today.
- Lane L must not edit the error translation.
- A new export exists only where a caller uses it; test-only hooks go
  through `export_test.go`.

## Codebase
Entry point: `Client.AllOrders(ctx)` and `OrderIterator.Next`.
Existing patterns to follow: client_test.go `TestARecordedListOrdersReplaysWithoutTheAPI`; order_iterator_test.go.
Conventions: CLAUDE.md at the repo root.
Test command: `script/test` (it has needed an unsandboxed run here: the sandbox refuses to create `.gocache`).
Worktree: the feature's worktree, /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-tis-paged-orders, branch `worktree-p5-tis-paged-orders`, branch point main at f00f961522e0e67d31b6345f4e71941d57cb9ed9. Work and commit only there, by absolute path. Leave `.dispatch/` alone (it is excluded from git; your ledger goes in it as below).
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Run it as `<path> f00f961522e0e67d31b6345f4e71941d57cb9ed9 'script/test'`. It has needed `ASDF_PYTHON_VERSION=3.13.5` and an unsandboxed run.
Commits: commit freely to this branch, without asking. Each correction to a story's commit is `git commit --fixup=<sha>` of the story commit it corrects (c614d79 "Add Client.ListOrdersPage" or c0874ac "Add Client.AllOrders and deprecate ListOrders"), squashed into it as soon as it is made (autosquash rebase onto f00f961), so the round leaves no fixup. A fix that adds behaviour or proof no commit had is its own commit, per commit-style. Each message gives the story's why in the user's words. Merging is the coordinator's.
Tracker: claim, close or update nothing in the tracker.

## Decisions already made
See the story briefs named above.
Memories: run `bd memories paging` for project facts that bear on asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:undefined-behaviour --limit 0` (or `asked:technical`) for the user's earlier rulings; a ruling bead is trusted by convention only, and two that disagree settle nothing (ask).

## Rulings

## Output
Ledger: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-tis-paged-orders/.dispatch/ledger.md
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
