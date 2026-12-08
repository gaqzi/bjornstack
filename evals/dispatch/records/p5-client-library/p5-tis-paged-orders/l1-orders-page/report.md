# Report: Fetch my orders one page at a time (p5-tis.1), fix round 1

Status: DONE

## Built
All four findings were test-only. The story is still one behavioural commit with no fixups left: c614d79 "Add Client.ListOrdersPage". The tree is clean, and the branch is worktree-agent-ac9238ef6563e6543. `script/test` passes, and so does the per-commit run onto f00f961 (exit 0, run with ASDF_PYTHON_VERSION=3.13.5 and unsandboxed, as before). The pre-squash tree matched the post-squash tree.

Changes (all in paged_orders_test.go; client.go is unchanged):
1. First-page request. The stub records each request's raw query. A new test, `TestListOrdersPage_TheFirstRequestCarriesNoCursorParameterAtAll`, expects exactly `[""]`. The test-writer's reason for reading the log back sits beside the type: a stray `cursor=` only shows in the raw query.
2. Opaque cursor. A new test, `TestListOrdersPage_ACursorWithQueryCharactersReachesTheAPIUnchanged`, uses the cursor `a+b/c=d&e`. The stub serves the last page only when the decoded value matches exactly.
3. Stored cursor. The test now compares the whole `orders.Page` to `accountA()[200:250]` with an empty `NextCursor`. The first-page summary test is unchanged.
4. Spec checks.
   - `cursor in query` must now be among GET /orders' parameters, not the only one.
   - A new test, `TestSpec_OrderPageRequiresANextCursor`, requires `next_cursor` in OrderPage `required`.
   - The type check is kept.
   - The stub and the spec checks share the consts `cursorParam` and `nextCursorField`.

Mutation checks, run by the test-writer (not re-run by the implementer):
- Dropping `url.QueryEscape` fails the opaque-cursor test.
- Sending `?cursor=` for an empty cursor fails the first-request test.
- Both guards pass against the current client.go, and `git diff client.go` was empty after the mutations.

## Commits
- c614d79 Add Client.ListOrdersPage

## Concerns
- The `required` check reads only the flow-style form `required: [orders, next_cursor]`, which is what the spec uses today. A block-list `required:` would not be read. The checks are still line scans, not a YAML parse; no dependency added.
- The deferred page_test.go:45 finding was left as is.

## Assumed, unchecked, cut
- Assumed: the mutation results are as the test-writer reported; I did not re-run them.
- Unchecked: a block-style `required:` list in the spec (the check reads flow style only).
- Cut: none
