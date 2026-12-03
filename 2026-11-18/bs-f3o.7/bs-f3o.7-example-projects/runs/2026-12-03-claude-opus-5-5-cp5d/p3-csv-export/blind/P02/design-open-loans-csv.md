# Epic: Download open loans as CSV

As a library staff member, I need every open loan as a CSV file, so that
I can sort and filter the open loans in a spreadsheet.

What is true once it ships (owner, t2): staff can download every open loan
as a CSV file that opens cleanly in Excel or LibreOffice, with the same
loans the PDF and JSON exports show.

Out of scope (owner, t3):

- Filtering, sorting or choosing columns in the export: it is always all
  open loans, about 3,000 at any time, in the four columns member, book,
  borrowed date and due date, in that order.
- Returned or past loans.
- Scheduled, emailed or automatic exports: staff download the file when
  they want it.
- Importing a CSV back into the app.

Open decisions for the user: none. Every item was answered or settled
during the session.

## Verification

- Entry point: `GET /exports/open-loans.csv`, reached through a button on
  the Loans page (t55, t56; owner, t50).
- Observed: the HTTP response: status, content type, download file name
  and body bytes. For a visitor who is not logged in: the redirect and the
  body.
- Stubbed: nothing. Postgres runs for real (t6,
  testing__black-box-integration#real-inside-stub-outside).
- Each black-box test file runs against its own fresh database, so the
  whole file can be compared (t58,
  testing__black-box-integration#scope-data-per-test).
- No contract tests (t7, guidance/index.md, testing__contract: nothing is
  stubbed). No compliance suite (t8, guidance/index.md,
  compliance-test-suites: one implementation).
- Black-box tests are in TypeScript (t9, the prompt's "written in
  TypeScript on Node").
- Unit tests are in TypeScript, in the repo's existing test runner (t11,
  the session's pick: no second toolchain).
- Quoting, the formula prefix, the header row and the date format are
  proven in unit tests of `export.openLoansCsv`, not through the route
  (t10, testing#push-tests-down, testing#layer-by-what-you-verify).
- Black-box budget: the happy and unhappy scenarios below and nothing more
  (t12, testing#budget-each-layer). The unhappy one is the top failure by
  blast radius: member names exposed to someone not logged in (t57,
  testing__black-box-integration#one-happy-one-unhappy).
- What staff do next with each loan row (owner, t53): they contact the
  member about an overdue loan, or use the row in the monthly stock check.
  Both rely on the member and book cells showing what the PDF shows (t46,
  t47).
- Approved by the owner (t60):

```gherkin
Scenario: a logged-in staff member downloads every open loan as CSV
  Given staff member S is logged in
  And member M, whom the PDF export shows as "Lund, Anna"
  And book B, which the PDF export shows as "Dune"
  And open loan L1 of B to M, borrowed 3 November 2026, due 1 December 2026
  And loan L2 of B to M, borrowed 1 October 2026, returned 10 October 2026
  When S requests /exports/open-loans.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the file is offered for download as "open-loans.csv"
  And the body is a UTF-8 byte order mark followed by these two lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    "Lund, Anna",Dune,03/11/2026,01/12/2026
    """

Scenario: a visitor who is not logged in gets no loans
  Given member M, whom the PDF export shows as "Lund, Anna"
  And open loan L1 of a book to M
  When a visitor who is not logged in requests /exports/open-loans.csv
  Then the response redirects to the login page
  And the body does not contain "Lund, Anna"
```

## Architecture

Each line gives the decision, its thread and who decided it.

Capabilities and names
- The feature touches two capabilities: which loans are open, and turning them into files staff download. (t13, domain-first-packaging#identify-domains)
- The first capability is named `loans`. (t14, the prompt's "all open loans")
- The second capability is named `export`. (t15, the prompt's "two exports of open loans")
- `loans.allOpen()` returns the open loans; not `loans.openLoans`, which repeats "loans". (t16, domain-first-packaging#exports-extend-package-name)
- `export.openLoansCsv(loans)` turns open loans into the CSV text. (t17, domain-first-packaging#exports-extend-package-name)
- `export` does not import `loans`; the route handler passes one's result to the other. (t18, domain-first-packaging#no-sibling-domain-imports)
- `loans` exports only `allOpen`, `export` exports only `openLoansCsv`, and the quoting and date helpers stay unexported. (t32, intentionally-public#default-unexported)

Compute and coordinate
- `openLoansCsv` is a pure function with no collaborators. (t19, compute-or-coordinate#logic-apart-from-collaborators)
- The CSV route handler only calls `loans.allOpen()`, `export.openLoansCsv` and the response. (t20, compute-or-coordinate#logic-apart-from-collaborators)

Data ownership
- `loans` owns the open-loans data, and all three exports read it only through `loans.allOpen()`. (t21, boundary-communication#single-owner)
- The PDF and JSON handlers' direct queries of loans are replaced by `loans.allOpen()`. (t22, boundary-communication#remove-back-doors)

The third export
- The CSV is the third export of open loans, and what the three share is reading which loans are open. (t23, earned-abstraction#evaluate-at-three)
- That shared part is what makes the CSV list "the same loans as the PDF and JSON exports do" (the prompt, item 4).
- Each format keeps its own rendering, with no shared renderer. (t24, earned-abstraction#evaluate-at-three)

Replay
- A download changes nothing, so it stores no event, and a stopped download is redone by downloading again. (t25, tenets/design-for-replay.md, Relying on another system)
- That rule has no id for this case; the source is the section's first loss case, a tool that keeps nothing and only produces output.

Clock and zone
- Any time turned into a date is turned in UTC. (t26, utc-computation#utc-unless-one-zone-matters)
- No input arrives with an offset of its own, so the question of keeping an offset does not arise.

Failures
- The CSV adds no failure identity, and a database failure answers as it does for the other exports. (t27, failure-identity#give-failure-identity)

Shipping and rollback
- Extracting `loans.allOpen()` ships as its own structural change before the CSV. (t28, many-more-much-smaller-steps#mixed-structural-behavioral)
- The structural story first adds tests that pin the PDF and JSON exports' current output, then extracts `loans.allOpen()` without changing those tests. (t59, tidy-or-change#tests-pass-unmodified)
- That step proves "the existing PDF and JSON exports keep behaving exactly as they do now" (the prompt, item 6). Neither export has tests today (owner, t52).
- No feature flag: the new route is opt-in. (t29, flag-your-changes#decide-what-needs-flag)

Signals
- Each CSV download logs one structured event with its outcome, row count and duration. (t30, dont-fly-blind#no-failure-signals)
- The health signal is the failure rate of CSV downloads, not a count of downloads. (t31, dont-fly-blind#vanity-metrics)

Reasoning
- The feature's reasoning lives in this design section. (t33, say-it-once#feature-reasoning-in-design-doc)

Slices
- No slice 0: Express and Postgres already run. (t34, thin-vertical-slice#needs-slice-zero)
- The CSV is one vertical slice, landing after the structural story. (t35, thin-vertical-slice#one-slice-not-split)
- The feature has one part and is small enough to review, so nothing is cut and the slice has no size reason.

File format
- Member cell: whatever the PDF export shows for the member. (owner, t46)
- Book cell: whatever the PDF export shows for the book. (owner, t47)
- Dates are written DD/MM/YYYY. (t36, from owner t4; recorded-old-forms#old-form-follows-record: the conventions file has the entry)
- Separator: comma. (t54, the session's pick, owner deferred: standard CSV, and LibreOffice asks anyway)
- When you double-click a CSV, Excel splits it on the regional list separator. Under a semicolon setting a comma file opens in one column, and under a month-first setting DD/MM/YYYY cells may not sort as dates. The staff computers' region is not decided yet (owner, t48).
- Encoding: UTF-8 with a byte order mark; not without one, because Excel garbles accented names. (t37, t2's "opens cleanly in Excel or LibreOffice")
- A cell holding a comma, a double quote or a line break is wrapped in double quotes, with each quote inside it doubled. (t38, the prompt's item 3)
- A cell starting with `=`, `+`, `-` or `@` gets a single quote in front, so it stays text. (owner, t49)
- Rows end in CRLF. (t39, the session's pick: the standard CSV line ending)
- Header row: `Member,Book,Borrowed date,Due date`. (t40, t3)
- With no open loans, the file is the header row alone. (t41, the prompt's "a header row, then one row per loan")
- The file is built whole in memory; not streamed, because the file is small. (t42, t3's "about 3,000")
- The response is `text/csv; charset=utf-8`, downloaded as `open-loans.csv`. (t43, the session's pick: plain, dateless file name)
- Rows come in the order `loans.allOpen()` returns them. (t44, the session's pick: staff sort in the spreadsheet)

Access and route
- The route is `GET /exports/open-loans.csv`, beside `/exports/open-loans.pdf` and `/exports/open-loans.json`. (t55, owner t50)
- Staff reach it through a button on the Loans page, beside the PDF and JSON buttons. (t56, owner t50)
- The route sits behind the same staff login as the other two exports. Anyone not logged in is redirected to the login page. (t45, the prompt's "in the same way they reach the other two"; owner t51)

Output file
- This file is `docs/stories/open-loans-csv.md`. (t62, the session's pick, owner deferred: one file per feature under docs)

---

# Stories

## Read open loans for every export from one place

Structural. This moves reading which loans are open out of the large
controller into `loans.allOpen()`, and the PDF and JSON exports read
through it. "Download every open loan as a spreadsheet file" needs this
so that the CSV lists the same loans.

Out of scope: any change to what the PDF or JSON export returns; moving the
PDF or JSON rendering out of the controller.

Acceptance:
- Tests send requests to `/exports/open-loans.pdf` and
  `/exports/open-loans.json` as a logged-in staff member, with open and
  returned loans in the database. They pin the current status, content
  type, the whole JSON body and the PDF's text content.
- Those tests pass before the extraction and after it, with no line of
  them changed.
- The PDF and JSON handlers read open loans only through
  `loans.allOpen()`. No query of the loans table remains in the
  controller.

Black-box: none of the epic's pair. The pinning tests above go through the
two existing routes because no lower layer can see their output today.

Constraints:
- The tests that pin the output land in a commit before the extraction,
  so the extraction's diff touches no test.

Notes:
- The query to move is in the large controller that holds both exports'
  handlers.

## Download every open loan as a spreadsheet file

Slice 1, the walking skeleton.

As a library staff member, I need to download every open loan as a CSV
file, so that I can sort and filter the open loans in a spreadsheet.

Out of scope: any change to the PDF or JSON export; columns beyond member,
book, borrowed date and due date.

Acceptance:

```gherkin
Scenario: a logged-in staff member downloads every open loan as CSV
  Given staff member S is logged in
  And member M, whom the PDF export shows as "Lund, Anna"
  And book B, which the PDF export shows as "Dune"
  And open loan L1 of B to M, borrowed 3 November 2026, due 1 December 2026
  And loan L2 of B to M, borrowed 1 October 2026, returned 10 October 2026
  When S requests /exports/open-loans.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the file is offered for download as "open-loans.csv"
  And the body is a UTF-8 byte order mark followed by these two lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    "Lund, Anna",Dune,03/11/2026,01/12/2026
    """

Scenario: a visitor who is not logged in gets no loans
  Given member M, whom the PDF export shows as "Lund, Anna"
  And open loan L1 of a book to M
  When a visitor who is not logged in requests /exports/open-loans.csv
  Then the response redirects to the login page
  And the body does not contain "Lund, Anna"

Scenario: with no open loans the file is the header row alone
  Given staff member S is logged in
  And loan L2, borrowed 1 October 2026, returned 10 October 2026
  When S requests /exports/open-loans.csv
  Then the body is a UTF-8 byte order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario Outline: a cell reads back in a spreadsheet as the text it holds
  Given staff member S is logged in
  And member M, whom the PDF export shows as "<member>"
  And book B, which the PDF export shows as "<book>"
  And open loan L1 of B to M, borrowed 3 November 2026, due 1 December 2026
  When S requests /exports/open-loans.csv
  Then the file's line for L1 is, character for character, <line>

  Examples: \n stands for a line feed inside the text
    | member               | book              | line                                                    |
    | Anna Lund            | Dune              | Anna Lund,Dune,03/11/2026,01/12/2026                    |
    | Lund, Anna           | Dune              | "Lund, Anna",Dune,03/11/2026,01/12/2026                 |
    | Anna "Annie" Lund    | Dune              | "Anna ""Annie"" Lund",Dune,03/11/2026,01/12/2026        |
    | Anna Lund            | Say "hi"\nagain   | Anna Lund,"Say ""hi""\nagain",03/11/2026,01/12/2026     |
    | =Lund                | Dune              | '=Lund,Dune,03/11/2026,01/12/2026                       |
    | +Lund                | Dune              | '+Lund,Dune,03/11/2026,01/12/2026                       |
    | -Lund                | Dune              | '-Lund,Dune,03/11/2026,01/12/2026                       |
    | @Lund                | Dune              | '@Lund,Dune,03/11/2026,01/12/2026                       |
    | Anna Lund            | =SUM(A1:A2)       | Anna Lund,'=SUM(A1:A2),03/11/2026,01/12/2026            |
    | =Lund, Anna          | Dune              | "'=Lund, Anna",Dune,03/11/2026,01/12/2026               |
```

- The Loans page has a CSV button beside the PDF and JSON buttons, and it
  links to `/exports/open-loans.csv`.

Black-box: the logged-in download and the visitor who is not logged in
(the epic's pair).

Constraints:
- The CSV route reads open loans only through `loans.allOpen()`, so it
  lists the same loans as the PDF and JSON exports.
- Each CSV download logs one structured event with its outcome, row count
  and duration.

Depends on: Read open loans for every export from one place.

Notes:
- The member and book cells hold the same text the PDF export prints for
  them, so the CSV takes it from the same fields the PDF does.
- The login check that redirects to the login page is the one already
  guarding `/exports/open-loans.pdf`.

---

# Dependencies

1. Read open loans for every export from one place (structural).
2. Download every open loan as a spreadsheet file (slice 1). Depends on 1.

The two stories run one after the other, because both change the
open-loans path in the same controller. Nothing runs in parallel.
