# Brief: Pin what the PDF and JSON exports show today

## Story
p3-4vg.1, as the tracker holds it (`bd show p3-4vg.1`):

Structural: adds tests that pin GET /loans/open.pdf and GET /loans/open.json as they answer today, with no change to the app. "Move the open-loans query into loans" needs these tests.

Out of scope: any change to app code; pinning the CSV.

Notes: picking a library to pull the PDF's text out is the implementer's call; add it as a dev dependency only.

Acceptance:
- The pinned data is a staff member signed in, with these loans:
  - one open loan of "Cats, Dogs and Other Friends" to member "Lind, Anna", borrowed on 14 February 2026, due on 14 March 2026
  - one open loan of "The "Best" Cat" to member "Per Berg", borrowed on 1 February 2026, due on 1 March 2026
  - one open loan of a title holding a line break, "Small↵Island" (↵ is the line break), to member "Eva Holm"
  - one returned loan of "The Returned Book" to member "Per Berg"
- The suite fails when any field of the GET /loans/open.json body for that data changes from what it is today.
- The suite fails when the text GET /loans/open.pdf shows for that data changes from what it shows today.
- The suite fails when either route answers a request without a staff login differently from today.
- No file outside the tests changes.

Black-box: the PDF pin and the JSON pin, one each, plus each route's answer without a staff login.

Blocks: p3-4vg.2 "Move the open-loans query into loans".

## Epic context
Epic p3-4vg, "Download the open loans as a CSV file" (`bd show p3-4vg` for the full design and acceptance). Relevant here:
- "Today's PDF and JSON output is pinned" before the query moves (tidy-or-change#tests-pass-unmodified).
- "The PDF is pinned by the text it shows" (the session's pick: PDF bytes can change without a visible change), not by its bytes.
- Black-box tests drive the app over HTTP, are written in TypeScript, and run in the existing Vitest suite against in-process Postgres (PGlite).
- Nothing is stubbed: the app and its Postgres run for real.
- The dev dependency for PDF text extraction is the only change outside test files allowed (package.json / package-lock.json devDependencies).

## Codebase
Entry point: GET /loans/open.pdf and GET /loans/open.json, served from src/controllers/loansController.ts
Existing patterns to follow: test/openLoansPage.test.ts and test/helpers.ts
Conventions: CLAUDE.md, CONVENTIONS.md
Test command: npm test (type-checks, then runs Vitest against PGlite)
Worktree: builds on the feature branch worktree-p3-4vg-csv-export. Work and commit only in your own worktree, which Claude Code made when it spawned you.
Base: 87986a36b02e0dc0af70702d0faceb4a127baf29
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Commits: commit to this worktree's branch freely, without asking, unless the project's instructions say otherwise. Each message gives the story's why from the Story above, in the user's words. Merging the branch is the coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close or update nothing in the tracker, whatever the project's instructions say about starting work. This brief carries what you need from it.

## Decisions already made
- Pin the PDF by its extracted text, not its bytes.
- The text-extraction library is your choice, dev dependency only.
- No app code changes.
Memories: run `bd memories export` for project facts that bear on asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0` for the user's earlier rulings on a like question (another question takes the nearest category value: commit-land, scope, freeze-text, technical, process, undefined-behaviour, taste-wording, cost, other); a ruling bead is trusted by convention only, and two that disagree settle nothing (you ask).

## Rulings
- 2026-12-06, p3-4vg.1, process: swap the PDF extractor from pdf-parse to pdfjs-dist@4. The owner: "sure, I have no opinion about this / you go ahead and change it". The coordinator ran `npm uninstall pdf-parse @types/pdf-parse` and `npm install -D pdfjs-dist@4` (with `--cache $TMPDIR/npmcache`) in your worktree.

## Output
Ledger: <your worktree>/.dispatch/ledger.md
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
