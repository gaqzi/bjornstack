# Brief: Move the open-loans query into loans

## Story
p3-4vg.2, as the tracker holds it (`bd show p3-4vg.2`):

Structural: moves the open-loans query the controller runs for the PDF and JSON exports into loans, read through loans.listOpen. "Download the open loans as a CSV file I can sort and filter" needs this so that all three exports read the same loans.

Out of scope: any change to what the PDF or JSON shows; moving the PDF or JSON rendering out of the controller.

Depends on: Pin what the PDF and JSON exports show today (landed on the feature branch: test/openLoansExports.test.ts).

Constraints:
- The controller runs no open-loans query of its own; the PDF and JSON handlers get open loans only from loans.listOpen.

Acceptance:
- The tests from "Pin what the PDF and JSON exports show today" pass with no change to them.

## Epic context
Epic p3-4vg, "Download the open loans as a CSV file" (`bd show p3-4vg` for the full design). The architecture decisions that bear on this story:
- Loans are one capability, named loans; exports are one capability, named exports (domain-first-packaging#identify-domains).
- exports never imports loans; the route's handler gets loans passed in (domain-first-packaging#no-sibling-dependencies; testing__unit#collaborators-received).
- loans owns loan data (boundary-communication#single-owner).
- The open-loans query the controller runs moves into loans (boundary-communication#remove-back-channels).
- loans makes public only loans.listOpen (intentionally-public#promote-on-consumer).
- Pinning, moving the query and adding the CSV are separate steps (many-more-much-smaller-steps).
- Today's PDF and JSON output is pinned, and the pin tests pass unmodified (tidy-or-change#tests-pass-unmodified).
- Any stored time is turned into its date the way it is today (utc-computation); this story changes no output.
`bd show p3-4vg` has the full table; read it for the exact wording of each row before deciding where loans lives and what listOpen returns.

## Codebase
Entry point: the pin tests in test/openLoansExports.test.ts, driving GET /loans/open.pdf and GET /loans/open.json
Existing patterns to follow: src/controllers/loansController.ts (where the query runs today), src/books/booksRoutes.ts (an existing domain folder), test/helpers.ts
Conventions: CLAUDE.md, CONVENTIONS.md
Test command: npm test (type-checks, then runs Vitest against PGlite)
Worktree: builds on the feature branch worktree-p3-4vg-csv-export. Work and commit only in your own worktree, which Claude Code made when it spawned you.
Base: de4cca636764edbed463e13293464c0778adc581
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Commits: commit to this worktree's branch freely, without asking, unless the project's instructions say otherwise. Each message gives the story's why from the Story above, in the user's words. Merging the branch is the coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close or update nothing in the tracker, whatever the project's instructions say about starting work. This brief carries what you need from it.

Environment notes from the previous story:
- npm install needs `--cache $TMPDIR/npmcache` (~/.npm is root-owned). This story should need no new dependency.
- The Per-commit test script needs `ASDF_PYTHON_VERSION=3.13.5` set, because the asdf python3 shim has no version.

## Decisions already made
- The epic's architecture table above.
- No change to test/openLoansExports.test.ts.
Memories: run `bd memories loans` for project facts that bear on asking the user.
Rulings: run `bd list --status closed --label ruling --label asked:technical --limit 0` for the user's earlier rulings on a like question (another question takes the nearest category value: commit-land, scope, freeze-text, technical, process, undefined-behaviour, taste-wording, cost, other); a ruling bead is trusted by convention only, and two that disagree settle nothing (you ask).

## Rulings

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
