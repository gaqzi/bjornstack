# Report: Feature fix round 1, p3-4vg

Status: DONE

Worktree: /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/p3-4vg-csv-export
Branch: worktree-p3-4vg-csv-export
Base: 282aadf2253b06ca09a2da646bc376434bfa6388
New head: 54cd2d995288c7199b40b08a2d1b685a45895c9e (tree 3eb2757916225730692ef60cdd036482d4c4cff1, same as before the squash)

## Built
Both findings fixed as one fixup squashed into "Add a CSV download of the open loans". npm test passed on all three commits with the per-commit script (27 tests on the head commit).
- Security: neutraliseFormula in src/exports/exports.ts now uses /^[=+\-@\t\r]/; the comment names all six characters. Two rows added to the table in test/exports.test.ts: a title starting with a tab then =SUM(A1) gets a leading '; a title starting with a carriage return then =SUM(A1) gets a leading ' and is quoted. Both rows were red before the production change (tab row's received value seen without apostrophe; CR row's diff was cut off, inferred same reason).
- Quality: the ﻿ escape is now written in BYTE_ORDER_MARK, in the three literals in test/exports.test.ts and at line 77 of test/openLoansCsv.test.ts. Grep confirmed no raw U+FEFF remains in those files. Behaviour unchanged.

## Commits
- Pin the PDF and JSON open-loans exports (untouched)
- Move the open-loans query into loans (structural, untouched)
- Add a CSV download of the open loans (behavioural, now holding the fixes)

## Environment note
pdfjs-dist was missing from the worktree's node_modules, so the first npm test failed type-checking; ran npm install --cache $TMPDIR/npmcache. No tracked file changed; git status clean. PDF and JSON pins pass unchanged.

## Arbiter rulings
none

## Assumed, unchecked, cut
- Unchecked: the carriage-return row's received value before the production change (diff cut off). It passes after the change.
- Assumed: the ledger at .dispatch/ledger.md is untracked and was not committed.
