# Open loans as CSV

Each decision below names who made it: the owner's answer by its thread
number (t1, t2, …), the first prompt's words in quotes, or the strategy
step it cites as `<strategy>#<id>`. "The session's pick" marks a
builder's choice that leaves staff able to do the same things.

## Epic

### Description

As a library staff member, I need a CSV of all open loans, so that I can
sort and filter them in a spreadsheet.

(Actor: owner, t1. Reason: owner, t2 "(a)". Exit test, owner, t5: "Staff
can download a CSV of all open loans the same way they get the PDF and
JSON exports, and it opens correctly in Excel and LibreOffice.")

Out of scope (owner, t3, all four kept):

- Choosing a subset of open loans, by filters or columns. The export is
  always all open loans, about 3,000 at any time.
- Returned loans and loan history.
- Emailing the file or creating it on a schedule.
- Importing a CSV back into the app.

What staff do next with each row (owner, t25): they find who is late,
then look the member up in the app to contact them. The file keeps the
four columns and holds no contact details.

#### Assumptions made in the user's absence

There was no repository to read (owner, t4: "note in the file any
assumptions about the routes, the controller and the conventions
file"). Each assumption below is one the stories are written on. The
implementer checks it against the code first.

- A1. The repository's conventions file is its record of old forms
  (recorded-old-forms#keep-conventions-record). Its entry saying
  exports keep "DD/MM/YYYY" covers this export. Affects: Story 2.
- A2. The PDF and JSON exports are HTTP GET routes in one controller,
  behind one staff-access check, and one staff page links to both.
  The CSV route's path follows its siblings' pattern. Affects: Story 1,
  Story 2.
- A3. The PDF export shows each loan's member by name and its book by
  title, so the scenarios use those values. If the PDF shows something
  else, the CSV shows what the PDF shows (t30). Affects: Story 2.
- A4. Borrowed and due dates are stored as calendar dates with no time.
  Affects: Story 2.
- A5. The repository has a TypeScript test runner and can run
  black-box tests against a real Postgres. Affects: Story 1, Story 2.

#### Open decisions for the user

None. One question is left for later, as the owner chose in t27: which
locale the staff's spreadsheets use. The format stays DD/MM/YYYY
whatever the answer (t27, t32). If a spreadsheet reads these dates
month-first, or as text, sorting by the "Due date" column will not
order the rows by date.

### Verification (acceptance)

- Entry point: the CSV export's HTTP route, beside the PDF and JSON
  routes, requested as a signed-in staff member (t6, from "Staff reach
  the new export in the same way they reach the other two").
- Observed: the HTTP response's status, Content-Type,
  Content-Disposition and body (t7,
  testing__black-box-integration#enter-through-public-interface).
- Stubbed: nothing. Postgres runs for real
  (t8, testing__black-box-integration#real-inside-stub-outside).
- Contract tests: none (t9, testing__contract, SKIP WHEN). Shared
  compliance suite: none (t10, compliance-test-suites, SKIP WHEN).
- Black-box budget: one happy and one unhappy scenario
  (t14, testing__black-box-integration#one-happy-one-unhappy). The
  unhappy one is the top-ranked failure, exposure of loan data to
  someone without staff access (t15, same step). A comma breaking a
  row is a wrong result, which ranks lower.
- Escaping, the apostrophe prefix and the date format are proven in
  unit tests of the function that writes the rows (t16,
  testing#push-tests-down).
- Time: no rule reads the clock (t17, from "all open loans"). Test data
  uses fixed dates. No clock mechanism is needed, and every test runs
  once.
- Each test creates its own member, books and loans, and checks only
  those rows. It never assumes an empty database
  (testing__black-box-integration#scope-data-per-test).
- Language: the black-box tests and the unit tests are written in
  TypeScript (t11, t12, from "It is written in TypeScript on Node").
  Both run in the repository's existing test runner (t13, the
  session's pick).
- The pair was approved by the owner (t38), with the multi-line title
  record that the owner added.

```gherkin
Background:
  Given member "Ada Lund"
  And book "Dune"
  And an open loan of "Dune" to "Ada Lund", borrowed 2026-03-02, due 2026-03-30

Scenario: a staff member downloads the open loans as CSV
  Given staff member S, signed in
  And book T, titled:
    """
    Tales, "Short"
    and Tall
    """
  And an open loan of T to "Ada Lund", borrowed 2026-03-05, due 2026-04-02
  And book "Emma"
  And a returned loan of "Emma" to "Ada Lund"
  When S downloads the open-loans CSV export
  Then the response has status 200
  And its Content-Type is "text/csv; charset=utf-8"
  And it is an attachment named "open-loans.csv"
  And the body starts with the UTF-8 byte-order mark
  And the body's first line, after the byte-order mark, is "Member,Book,Borrowed date,Due date"
  And the body has the line "Ada Lund,Dune,02/03/2026,30/03/2026"
  And the body has this record, read as one row of four fields:
    """
    Ada Lund,"Tales, ""Short""
    and Tall",05/03/2026,02/04/2026
    """
  And no line of the body holds "Emma"

Scenario: a visitor without staff access gets no loans
  When a visitor who is not signed in requests the open-loans CSV export
  Then the response is the refusal the PDF export gives a visitor who is not signed in
  And the body does not hold "Ada Lund"
```

### Design

#### Decisions on the file

| # | Decided | Who decided |
|---|---------|-------------|
| t18, t32 | Dates are written as plain DD/MM/YYYY text, and nothing in the file depends on the reader's locale. | recorded-old-forms#old-form-follows-record; confirmed by the owner, t27 "keep the conventions file's DD/MM/YYYY format" |
| t19 | A field that contains a comma, a quote or a line break is wrapped in double quotes, with each quote inside it doubled. | First prompt: "including when titles or names contain commas, quotes or line breaks" |
| t34 | A value that starts with `=`, `+`, `-` or `@` gets an apostrophe in front of it, so it is shown as text and never run as a formula. The apostrophe is visible in the cell. | Owner, t28 "(a)" |
| t20 | The file is UTF-8 with a byte-order mark. | Owner's exit test, t5 "it opens correctly in Excel and LibreOffice"; not plain UTF-8, which Excel can misread |
| t21 | Lines end in CRLF. A line break inside a quoted value is kept as it is stored. | The session's pick: the standard CSV line ending |
| t35 | The header cells are "Member", "Book", "Borrowed date" and "Due date". | First prompt: "the member, the book, the borrowed date and the due date" |
| t30 | Each row shows the member and the book with the values the PDF export shows for each loan. | Owner, t26 "(c)" |
| t31 | Exactly four columns, with no contact details. | Owner, t25 |
| t22 | When there are no open loans, the file holds only the header row. | First prompt: "a header row, then one row per loan" |
| t23 | Rows are in the order the PDF export uses. | The session's pick: one order across exports |
| t36 | Content-Type "text/csv; charset=utf-8". | The session's pick: the standard CSV media type |
| t37, t24 | The response is sent as an attachment named "open-loans.csv". | First prompt: "Staff can download a CSV"; the file name is the session's pick |
| t33 | This document is `docs/stories/open-loans-csv-export.md`. | The session's pick, owner deferred (t29) |

Why these choices (say-it-once#feature-reasoning-in-design-doc, t61).
The code states each reason in one sentence where it applies, and points
here only when a reader needs more:

- DD/MM/YYYY: the conventions file records it as the form every export
  keeps. New code follows the record and suggests no migration, even
  though newer code elsewhere uses ISO dates.
- Byte-order mark: without it, Excel opens a UTF-8 file as another
  encoding, and names with letters outside ASCII come out garbled.
- Apostrophe prefix: a member name or title that starts with `=`, `+`,
  `-` or `@` must never run as a formula in a staff member's
  spreadsheet.

#### Architecture

Capabilities and names:

- t39 (call): The feature touches two capabilities, loans and exports, because domain-first-packaging#identify-domains.
- t40 (call): The loans capability is named `loans`, because the prompt uses "loans" for one thing throughout ("open loans", "one row per loan").
- t41 (call): The exports capability is named `exports`, because the prompt uses "export" for one thing throughout ("the PDF and JSON exports", "the new export").
- t42 (call): The loans capability exports `loans.listOpen`, because domain-first-packaging#exports-extend-package-name; not `loans.openLoans`, which repeats "loans".
- t43 (call): The exports capability exports `exports.openLoansCsv`, because domain-first-packaging#exports-extend-package-name.
- t44 (call): `exports` never imports `loans`, and the CSV route handler passes the rows from `loans.listOpen` to `exports.openLoansCsv`, because domain-first-packaging#no-sibling-domain-imports.
- t60 (call): Nothing else is exported from either module, because intentionally-public#default-unexported.

Computation and coordination:

- t45 (call): `exports.openLoansCsv` is a pure function from open-loan rows to the file's text, and it holds the escaping, the apostrophe prefix and the date format, because compute-or-coordinate#logic-apart-from-collaborators.
- t46 (call): The CSV route handler only coordinates: it calls `loans.listOpen`, passes the rows on and sends the result, because compute-or-coordinate#logic-apart-from-collaborators.
- t47 (call): The handler receives `loans.listOpen` already set up, rather than building its own database access, because testing__unit#collaborators-received-set-up.

Shared data:

- t48 (call): The loans capability owns the loans data, and the three exports only read it, because boundary-communication#single-owner.
- t49 (call): The PDF, JSON and CSV exports all read open loans through `loans.listOpen`, and nothing else queries for open loans, because boundary-communication#remove-back-doors.

A third case of the same work:

- t50 (call): The three exports share the selection of open loans, and the file format is the part that varies, because earned-abstraction#evaluate-at-three.
- t51 (call): The selection is extracted as `loans.listOpen`, and each format stays a separate writer that no setting selects, because earned-abstraction#extract-shared-part.
- t52 (call): The extraction lands as its own structural story before the CSV story, because tidy-or-change#plan-changeset-sequence.
- t54 (call): The structural story pins today's PDF and JSON output with tests before it moves any code, and those tests pass unchanged after the move, because tidy-or-change#tests-pass-unmodified.

A run that stops part way:

- t55 (call): No events are stored, and a download that stops is simply requested again, because "Staff can download a CSV" changes nothing in the system.
- t59 (call): The whole file is built before any byte is sent, because t3 "about 3,000 at any time"; not streaming, because a cut-off stream looks complete.

Clock and zone:

- t56 (call): Any stored time that is turned into a date for the file uses UTC, because utc-computation#utc-unless-one-zone-matters.
- Under A4, both dates are calendar dates, so no conversion happens. A
  date with no time stays a date.
- No input arrives with its own offset, so there is no kept-offset
  question.

Shipping, flags and signals:

- t53 (call): The structural story and the CSV story each ship and roll back on their own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t57 (call): No flag guards the CSV route, because flag-your-changes#decide-what-needs-flag.
- t58 (call): Each CSV request logs one structured event that holds its outcome, because dont-fly-blind#no-failure-signals.
- The event also carries the row count and the duration.
- A failed export answers 500 and sends no partial file.

Where the route lives:

- t62 (call): The CSV route sits behind the same staff-access check as the PDF and JSON routes, because "Staff reach the new export in the same way they reach the other two".
- t63 (call): The CSV route handler sits in the same controller as the PDF and JSON handlers, because the session's pick: the three routes stay together.
- t66 (call): The staff page's link to the CSV export is part of the CSV story, because "Staff reach the new export in the same way they reach the other two".

First-slice decisions:

- t64 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero: the path uses only Express, Postgres and the one container that already run.
- t65 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.
- Estimated size: about 300 changed lines with tests, against about
  500. Nothing is cut.
- Story 1 is a structural story, not a slice. It lands before slice 1
  because existing code has to be extracted before the new path can
  reach it.

Unit tests: TypeScript, in the repository's existing runner (t12, t13).
The CSV writer's rules are table tests of `exports.openLoansCsv`.

Parallel work: none. Story 2 depends on Story 1, and both change the
exports controller.

---

## Story 1: Read open loans from one place for every export

Structural. This story moves the selection of open loans out of the
exports controller into `loans.listOpen`, and points the PDF and JSON
exports at it. Story 2 needs this so that the CSV lists the same loans
the other two do.

Out of scope: changing what the PDF or JSON export shows, or how either
formats it; tidying any other part of the controller.

Acceptance:

- Before any code moves, there are tests that drive the PDF and JSON
  routes for one member with one open loan and one returned loan. They
  pin the loans the PDF lists, and the JSON export's response body.
- After the move, those tests pass unchanged.

Black-box: both pinning checks.

Constraints:

- The PDF and JSON route handlers get open loans only from
  `loans.listOpen`, and no other code in the app queries for open
  loans (t49).

Notes:

- If the repository already has tests that pin both exports' output,
  they are the pin, and this story adds only what they miss.

---

## Story 2: Sort and filter open loans in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need a CSV of all open loans, so that I can
sort and filter them in a spreadsheet.

Out of scope: any change to what the PDF or JSON export shows.

Acceptance:

```gherkin
Background:
  Given staff member S, signed in

Scenario Outline: every value reaches the spreadsheet as its own text
  Given member "<member>"
  And book "<title>"
  And an open loan of "<title>" to "<member>", borrowed <borrowed>, due <due>
  When S downloads the open-loans CSV export
  Then the body has the record "<record>"

  # ⏎ stands for a line break inside the text.
  Examples:
    | member    | title            | borrowed   | due        | record                                                |
    | Ada Lund  | Dune             | 2026-03-02 | 2026-03-30 | Ada Lund,Dune,02/03/2026,30/03/2026                   |
    | Ada Lund  | Dune             | 2025-12-31 | 2026-01-09 | Ada Lund,Dune,31/12/2025,09/01/2026                   |
    | Lund, Ada | Dune             | 2026-03-02 | 2026-03-30 | "Lund, Ada",Dune,02/03/2026,30/03/2026                |
    | Ada Lund  | The "Long" Night | 2026-03-02 | 2026-03-30 | Ada Lund,"The ""Long"" Night",02/03/2026,30/03/2026   |
    | Ada Lund  | Tales⏎and Tall   | 2026-03-02 | 2026-03-30 | Ada Lund,"Tales⏎and Tall",02/03/2026,30/03/2026       |
    | Ada Lund  | =SUM(A1)         | 2026-03-02 | 2026-03-30 | Ada Lund,'=SUM(A1),02/03/2026,30/03/2026              |
    | +46 Club  | Dune             | 2026-03-02 | 2026-03-30 | '+46 Club,Dune,02/03/2026,30/03/2026                  |
    | Ada Lund  | -ish             | 2026-03-02 | 2026-03-30 | Ada Lund,'-ish,02/03/2026,30/03/2026                  |
    | @home     | Dune             | 2026-03-02 | 2026-03-30 | '@home,Dune,02/03/2026,30/03/2026                     |
    | Ada Lund  | =A1,B1           | 2026-03-02 | 2026-03-30 | Ada Lund,"'=A1,B1",02/03/2026,30/03/2026              |

Scenario: with no open loans the file is the header alone
  Given no open loans
  When S downloads the open-loans CSV export
  Then the body, after the byte-order mark, is "Member,Book,Borrowed date,Due date" and one line end
```

- The staff page that links the PDF and JSON exports links the CSV
  export beside them, labelled like them, with "CSV" where they name
  their format.

Black-box: none. The epic's pair already drives the route with a
multi-line, quoted title.

Constraints:

- The CSV route handler gets loans only from `loans.listOpen` (t49).
- The whole file is built before any byte is sent (t59).

Depends on: Story 1.

Notes:

- The member and book values to match are whatever the PDF export
  shows for each loan (t30, A3).
- If the exports already format dates as DD/MM/YYYY in one place, reuse
  that.

---

## Dependencies

- Story 1: Read open loans from one place for every export (structural).
- Story 2: Sort and filter open loans in a spreadsheet. Blocked by
  Story 1.

The two run in series: both change the exports controller.
