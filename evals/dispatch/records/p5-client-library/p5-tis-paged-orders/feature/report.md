# Report: feature fix round 2 for p5-tis

Status: DONE

## Built
Round 2 is fixed. The repeated-cursor error no longer carries the server's cursor. The per-commit run onto f00f961 passed on both commits (`script/test`, unsandboxed). The tree is clean and no fixup is left.
Worktree: /Users/ba/workspace/bjornstack-evals/builds/p5-client-library/.claude/worktrees/p5-tis-paged-orders, branch worktree-p5-tis-paged-orders.

Change:
- Production: `Next` in order_iterator.go now ends with `errors.New("the next cursor did not advance")` instead of formatting the cursor in. This is the "drop the cursor" option, not `%q`: quoting would stop forged lines but not log bloat from a long cursor.
- Test: `TestOrderIterator_APageRepeatingTheCursorJustSentEndsTheIterationWithAnError` in order_iterator_test.go now uses a cursor `"cur-b7\nforged log line"` and expects the literal message. It failed first, then passed after the fix.
- Red-green: test-writer wrote the red test, green made it pass; green changed no test file.

## Commits
- b30381b Add Client.ListOrdersPage
- 432e3af Add Client.AllOrders and deprecate ListOrders (carries the round-2 fixup)

## Arbiter rulings
none

## Assumed, unchecked, cut
- Unchecked: the round-2 test shows only that the message has no cursor in it; no real caller's logging was checked.
- Cut: none.
