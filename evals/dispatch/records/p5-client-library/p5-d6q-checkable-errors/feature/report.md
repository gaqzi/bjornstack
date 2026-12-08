# Report: Feature landing fix, p5-d6q (rebase onto main 432e3af)

Status: DONE

Landing fix: the branch is rebased onto 432e3af and is three commits with no fixup. New head: 0c07430f48db9376202139b29095e252eba448e6. The per-commit run with `script/test` exited 0 on each commit, and `script/test` at the head passes (confirmed by run). Tree clean.

Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-d6q-checkable-errors, branch worktree-p5-d6q-checkable-errors.

## Commits
- 5d2c246 Report a missing order as orders.ErrNotFound
- f41207a Tell a rate-limited call apart, with its wait
- 0c07430 List every wrong field of an invalid request

## Conflicts
- CHANGELOG.md, in commit 1 only: main's release took v1.5.0 (`ListOrdersPage`, `AllOrders`, the `ListOrders` deprecation). Main's v1.5.0 section kept as it is; this feature's entries moved to a new `## v1.6.0` section above it (t55).
- Commits 2 and 3: their CHANGELOG additions applied cleanly on top, so v1.6.0 holds all three stories' entries.
- README.md and client.go merged automatically.
- Slip, fixed: the first resolution used a Python call that failed under asdf, so conflict markers got committed. The implementer noticed, reset to ff1723a, redid the rebase with `ASDF_PYTHON_VERSION=3.13.5`, and checked no `<<<<` is left in CHANGELOG.md. (Dispatcher checked: no conflict markers in any .go or .md file at 0c07430.)

## Where main's code and this feature meet
- Main's new code is `ListOrdersPage`, `AllOrders`, `parsePage` and the order iterator.
- `ListOrdersPage` calls `c.call(...)`, the same path every call uses, so its errors go through `errorFromBody` and a page fetch returns `ErrNotFound`, `ErrRateLimited` and `ErrInvalidInput` like the other calls.
- `AllOrders` passes `ListOrdersPage` to the iterator.
- The new tests (`paged_orders_test.go`, `order_iterator_test.go`, `all_orders_test.go`) pass alongside this feature's.
- The README paging and error sections sit side by side with no clash.

## Arbiter rulings
None.

## Assumed, unchecked, cut
- Assumed: CHANGELOG order is newest version first, as the file already had it. The README mentions no version, so v1.6.0 needs no README edit.
- Unchecked: whether the iterator surfaces a page error unchanged. `order_iterator.go` and its tests were not read closely. Nothing in the feature's tests drives an error through `AllOrders`.
- Cut: nothing.
