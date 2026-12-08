# Report: Pin what the PDF and JSON exports show today

Status: DONE

Worktree: /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/agent-aecba91313f1e47d7, branch worktree-agent-aecba91313f1e47d7, Base 87986a36b02e0dc0af70702d0faceb4a127baf29. Head de4cca636764edbed463e13293464c0778adc581. Ledger: <worktree>/.dispatch/ledger.md (git-ignored).

## Built
One commit, "Pin the PDF and JSON open-loans exports" (behavioural, tests only). npm test passed (type-check plus 5 tests); the Per-commit test line reported the commit passed.
- test/openLoansExports.test.ts has four black-box tests:
  - JSON: full body (three open loans by due date, DD/MM/YYYY dates, quote and line break kept), plus status and content type.
  - PDF: the extracted text lines, plus status, content type and content-disposition header.
  - Each route answers 302 to /login without a staff login.
- package.json and package-lock.json add pdfjs-dist ^4.10.38 as a devDependency. No app code changed.
- Pinned PDF text as it shows today:
  - "Open Loans"
  - `Per Berg | The "Best" Cat | borrowed 01/02/2026 | due 01/03/2026`
  - "Eva Holm | Small" and "Island | borrowed 07/02/2026 | due 07/03/2026" (the line break splits the entry over two lines)
  - "Lind, Anna | Cats, Dogs and Other Friends | borrowed 14/02/2026 | due 14/03/2026"

## Commits
Pin the PDF and JSON open-loans exports

## Tried and dropped
pdf-parse@1.1.1 threw `bad XRef entry` on pdfkit output. The owner allowed the swap to pdfjs-dist@4.

## Concerns
- The Per-commit script needed ASDF_PYTHON_VERSION=3.13.5 in this environment, because the python3 shim has no version set. The run passed.
- Read the script's exit 0 from its output ("passed ...", "Successfully rebased"), because the shell's $? was tail's.

## Assumed, unchecked, cut
- Assumed: dates for the "Small↵Island" loan (borrowed 2026-02-07, due 2026-03-07), since the brief gives none.
- Assumed: the text items in drawing order, with empty items dropped, is an acceptable reading of "the text the PDF shows".
- Unchecked: that the suite fails on each kind of change. Did not mutate the app to check.
- Cut: none
