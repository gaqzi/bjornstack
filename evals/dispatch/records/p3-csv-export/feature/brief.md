# Brief: Feature fix round, p3-4vg Download the open loans as a CSV file

## Findings
The feature review selected these two findings. Fix both as red-green passes. Each correction is a `git commit --fixup=<sha>` of the story commit it corrects, squashed into it as soon as it is made (`git rebase -i --autosquash` is not available; use `GIT_SEQUENCE_EDITOR=: git rebase -i --autosquash <branch point>`, or an equivalent non-interactive squash). A fix that adds behaviour or proof no commit had is its own commit, per commit-style.

1. Security (selected; the decision it changes was settled, see Rulings):
> src/exports/exports.ts:19 (`neutraliseFormula`, `/^[=+\-@]/`) [should] security
> Attack: a member name or book title starting with a tab (U+0009) or carriage return (U+000D), followed by a formula, is written unprefixed. Some spreadsheet importers strip that leading whitespace and then evaluate the cell as a formula on a staff machine.
> Do instead: add `\t` and `\r` to the character class, so the check is `/^[=+\-@\t\r]/`. This matches the OWASP CSV-injection list.

   Prove it with unit tests in test/exports.test.ts beside the existing formula-prefix rows: a field starting with a tab and one starting with a carriage return each get a leading `'` (the carriage-return case is also quoted, since it holds a line break). Update the comment above neutraliseFormula to name the six characters.

2. Quality (must):
> src/exports/exports.ts:8: the byte-order mark is written as a literal invisible character. `const BYTE_ORDER_MARK = "﻿";` holds a literal U+FEFF, so in an editor or diff it looks like `""`. A reader will think the constant is empty, and a "cleanup" or a formatter could drop the character without anyone seeing it.
> Same problem in the tests: test/exports.test.ts:26, :35 and :40; test/openLoansCsv.test.ts:77. Each expected string there starts with an invisible U+FEFF.
> Do instead: write the `﻿` escape in exports.ts:8 and in each test literal.

   This is a fixup of the commit that added these lines, "Add a CSV download of the open loans" (282aadf). Behaviour does not change; the tests must pass before and after.

## Epic context
Epic p3-4vg's full text: /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/p3-4vg-csv-export/.dispatch/p3-4vg-csv-export/epic-design.md. The story briefs and reports for p3-4vg.1-.3 are under .dispatch/p3-4vg-csv-export/{pin-exports,move-query,csv-download}/ in the same worktree. Out of scope: any other change; the PDF and JSON pins in test/openLoansExports.test.ts must pass unchanged.

## Codebase
Entry point: openLoansCsv in src/exports/exports.ts, through its unit tests in test/exports.test.ts
Existing patterns to follow: the formula-prefix rows already in test/exports.test.ts
Conventions: CLAUDE.md, CONVENTIONS.md
Test command: npm test (type-checks, then runs Vitest against PGlite)
Worktree: the feature's worktree /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/p3-4vg-csv-export, branch worktree-p3-4vg-csv-export, branch point main at 87986a36b02e0dc0af70702d0faceb4a127baf29. Work and commit only there, by absolute path. Leave the `.dispatch/` directory there alone apart from your own ledger file.
Base: 282aadf2253b06ca09a2da646bc376434bfa6388 (the feature branch's head now; HEAD already equals it)
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit; run it as `<path> 87986a36b02e0dc0af70702d0faceb4a127baf29 'npm test'` when done. It needs `ASDF_PYTHON_VERSION=3.13.5` set (the asdf python3 shim has no version).
Commits: commit to this worktree's branch freely, without asking. Each message gives the why in the user's words where a new commit is made. Merging is the coordinator's.
Tracker: the coordinator holds the tracker state; claim, close or update nothing. bd does not work in your sandbox anyway.

Environment notes: node_modules is present in this worktree. If npm is needed, use `--cache $TMPDIR/npmcache`.

## Decisions already made
- The epic's tables in epic-design.md, with the one change under Rulings.
Memories: the coordinator ran `bd memories csv` and `bd memories export`: none.
Rulings: the coordinator ran `bd list --status closed --label ruling --limit 0`: none.

## Rulings
- 2026-12-06, p3-4vg, technical: a CSV field starting with `=`, `+`, `-`, `@`, tab or carriage return gets a leading `'`; take the BOM escape fix in the same round. Taken under the user's OK, not the user's (majordomo, under the owner's rule that a question with one real contender is not put).

## Output
Ledger: /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/p3-4vg-csv-export/.dispatch/ledger.md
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
