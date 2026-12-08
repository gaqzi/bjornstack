# Brief: Download the open loans as a CSV file I can sort and filter

## Story
p3-4vg.3, verbatim as the tracker holds it (bd cannot open its database inside your sandbox, so it is copied here):

Slice 1, the walking skeleton.

As a staff member, I need to download all open loans as a CSV file, so
that I can sort and filter them in a spreadsheet.

Out of scope: the epic's out-of-scope lines; any change to the PDF or
JSON exports.

Depends on: Move the open-loans query into loans (landed on the feature branch).

### Acceptance

```gherkin
Background:
  Given a staff member signed in

Scenario Outline: every name and title opens as one cell holding its text
  Given an open loan of "<title>" to member "<member>", borrowed on 14 February 2026, due on 14 March 2026
  When the staff member requests GET /loans/open.csv
  Then the loan's row reads <row>

  Examples:
    | member     | title       | row                                              |
    | Anna Lind  | Cats, Dogs  | Anna Lind,"Cats, Dogs",14/02/2026,14/03/2026     |
    | Lind, Anna | Cats        | "Lind, Anna",Cats,14/02/2026,14/03/2026          |
    | Anna Lind  | The "Best" Cat | Anna Lind,"The ""Best"" Cat",14/02/2026,14/03/2026 |
    | Anna Lind  | Cats↵Dogs   | Anna Lind,"Cats↵Dogs",14/02/2026,14/03/2026      |
    | Anna Lind  | =SUM(A1)    | Anna Lind,'=SUM(A1),14/02/2026,14/03/2026        |
    | Anna Lind  | +Cats       | Anna Lind,'+Cats,14/02/2026,14/03/2026           |
    | Anna Lind  | -Cats       | Anna Lind,'-Cats,14/02/2026,14/03/2026           |
    | @Anna      | Cats        | '@Anna,Cats,14/02/2026,14/03/2026                |
    | Anna Lind  | =1+1, more  | Anna Lind,"'=1+1, more",14/02/2026,14/03/2026    |

Scenario Outline: dates are written day first, two digits for day and month
  Given an open loan of "Cats" to member "Anna Lind", borrowed on <borrowed>, due on <due>
  When the staff member requests GET /loans/open.csv
  Then the loan's row reads <row>

  Examples:
    | borrowed         | due             | row                                  |
    | 1 February 2026  | 1 March 2026    | Anna Lind,Cats,01/02/2026,01/03/2026 |
    | 31 December 2026 | 14 January 2027 | Anna Lind,Cats,31/12/2026,14/01/2027 |

Scenario: the file lists the same loans as the JSON export
  Given an open loan L1 of "Cats, Dogs and Other Friends" to member "Anna Lind"
  And an open loan L2 of "Small Island" to member "Per Berg"
  And a returned loan of "The Returned Book" to member "Per Berg"
  When the staff member requests GET /loans/open.csv
  Then the file has one row for each loan GET /loans/open.json lists, in the same order

Scenario: with no open loans the file holds only its header
  Given no open loans
  When the staff member requests GET /loans/open.csv
  Then the response body, after its byte-order mark, is "Member,Book,Borrowed date,Due date" followed by CRLF
```

In the tables, ↵ is a line break inside the field, and each row column
is the loan's line in the file exactly as written.

- The Open Loans page shows a "Download CSV" link next to "Download PDF"
  and "Download JSON", pointing at `GET /loans/open.csv`.
- `GET /loans/open.csv` answers with content type `text/csv; charset=utf-8`.

Black-box: the epic's pair, the signed-in download and the request
without a staff login.

## Epic context
The epic's full text, exported from beads, is at /Users/ba/workspace/bjornstack-evals/builds/p3-csv-export/.claude/worktrees/p3-4vg-csv-export/.dispatch/p3-4vg-csv-export/epic-design.md. Read its Architecture table, "The file" table and the Verification section (with the two black-box scenarios this story owns) before writing anything; they hold every decision on the file's format, module layout and test layers. The points most often needed:
- Module layout: a new `exports` capability makes public only `exports.openLoansCsv`, a pure function given the open loans and returning the file's text. `exports` never imports `loans`. The route handler reads open loans from `loans.listOpen` (src/loans/loans.ts, landed by the previous story) and passes them in. `exports` is a module-scope name in CommonJS, so import the package under another local name, such as `loanExports`.
- The three exports share only the choice of which loans are open; each format keeps its own rendering.
- File: header `Member,Book,Borrowed date,Due date`; DD/MM/YYYY dates; fields holding a comma, double quote or line break are wrapped in double quotes with inner quotes doubled; fields starting with `=`, `+`, `-` or `@` get a leading `'`; comma separator; UTF-8 with a byte-order mark; CRLF row ends; header only when no open loans; rows in listOpen order; download named `open-loans.csv`; built in memory; content type `text/csv; charset=utf-8`.
- Any stored time is turned into its date in UTC.
- The CSV adds no failure identity of its own; a database failure answers as it does for the PDF and JSON exports.
- No flag guards the route.
- Test layers: header, quoting, formula-prefix and date rules are proven in TypeScript unit tests of the function that builds the CSV, not through HTTP. One happy and one unhappy black-box scenario (the epic's pair) drive GET /loans/open.csv over HTTP with a real Postgres (PGlite), stubbing nothing. Both run in the existing Vitest suite.

## Codebase
Entry point: GET /loans/open.csv, signed in as staff, the way the "Download PDF" and "Download JSON" links on the Open Loans page reach GET /loans/open.pdf and GET /loans/open.json
Existing patterns to follow: src/controllers/loansController.ts (PDF and JSON handlers, Open Loans page), src/loans/loans.ts, src/app.ts (wiring), test/openLoansExports.test.ts (black-box pins and seeding), test/openLoansPage.test.ts, test/helpers.ts
Conventions: CLAUDE.md, CONVENTIONS.md
Test command: npm test (type-checks, then runs Vitest against PGlite)
Worktree: builds on the feature branch worktree-p3-4vg-csv-export. Work and commit only in your own worktree, which Claude Code made when it spawned you.
Base: f1fe960a5798693d37229834ec5c18f18ef890ba
Per-commit test: /Users/ba/.claude/plugins/cache/gaqzi--private/workflow/1.37.0/skills/dispatch/script/rebase-and-exec-per-commit
Commits: commit to this worktree's branch freely, without asking, unless the project's instructions say otherwise. Each message gives the story's why from the Story above, in the user's words. Merging the branch is the coordinator's.
Tracker: the coordinator holds the story's tracker state; claim, close or update nothing in the tracker, whatever the project's instructions say about starting work. This brief carries what you need from it.

Environment notes from earlier stories:
- A fresh worktree has no node_modules: run `npm install --cache $TMPDIR/npmcache` first (~/.npm is root-owned). No new dependency should be needed.
- The Per-commit test script needs `ASDF_PYTHON_VERSION=3.13.5` set, because the asdf python3 shim has no version.
- bd does not work inside the sandbox; this brief carries what you need from beads.

## Decisions already made
- Everything in the epic's Architecture, "The file" and Verification tables (epic-design.md above).
- Earlier stories landed: test/openLoansExports.test.ts pins the PDF and JSON exports and must pass unchanged; src/loans/loans.ts exposes loans.listOpen.
Memories: the coordinator ran `bd memories csv` and `bd memories export`: none.
Rulings: the coordinator ran `bd list --status closed --label ruling --limit 0`: none.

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
