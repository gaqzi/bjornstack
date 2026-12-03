# Open loans as a CSV for staff

## Epic

As a member of library staff, I need all open loans as a CSV file, so that
I can find the loans that are due soon or overdue in my spreadsheet.

After this ships (owner, t2): staff can download every open loan as a CSV
that opens correctly in Excel and LibreOffice, from the same place as the
PDF and JSON exports.

Out of scope (owner, t1):

- No closed or returned loans, and no history of past loans.
- No filtering, column choice or date range when downloading. The file
  always holds all open loans (about 3,000).
- No scheduled or emailed exports.
- No importing or editing loans from a CSV.

## Verification

| Decision | Decided | Source |
|---|---|---|
| Why staff want it: sort and filter open loans in Excel or LibreOffice to find loans due soon or overdue | t1 | Owner |
| What staff do with each loan row next: remind the member outside the app, looking the member up by name; the four columns are enough | t14 | Owner |
| Entry point: a GET to the CSV route, through the real Express app; staff reach it by a link on the same page as the PDF and JSON links | t8, t15 | Owner (the link); session's pick, owner deferred (the URL) |
| The CSV is served at the PDF export's URL with "pdf" swapped for "csv" | t15 | Session's pick, owner deferred: sits beside the existing routes |
| The download is named "open-loans.csv" | t16 | Session's pick, owner deferred: the name says what it holds |
| Exports need a staff sign-in through the app's own login | t9 | Owner |
| Postgres runs for real in the black-box tests; nothing is stubbed | t7 | testing__black-box-integration#real-inside-stub-outside |
| Tests create members, books and loans, and sign staff in, through the app's own HTTP endpoints | t17 | testing__black-box-integration#enter-through-public-interface |
| Black-box tests are written in TypeScript | t6 | Prompt: "written in TypeScript on Node" |
| Unit and black-box tests run in the test runner the repo already uses | t18 | Session's pick, owner deferred: one runner per repo |
| Black-box tests drive the Express app over HTTP with supertest | t19 | Session's pick, owner deferred: the usual HTTP test driver for Express |
| No contract tests | t26 | guidance/index.md, testing__contract: nothing outside the app is stubbed |
| No compliance suite | t47 | guidance/index.md, compliance-test-suites: no interface has two implementations |
| No test sets a clock | t27 | guidance/index.md, time-in-tests: no decision depends on the current time |
| Unhappy path: a request without a staff sign-in | t28 | testing__black-box-integration#one-happy-one-unhappy |
| A request without a sign-in gets the same response the PDF export gives it | t29 | Prompt: "Staff reach the new export in the same way they reach the other two" |
| Happy and unhappy scenarios below are the feature's definition of done | t32 | Owner |

How the failures rank for t28:
- **Exposure:** member names reach someone not signed in as staff.
- **Wrong result:** a comma, quote or line break moves cells, or a loan is missing or listed wrongly.
- **Degraded:** dates aren't recognised as dates.

Each wrong-result failure is a scenario in the CSV story.

Observed:
- The response status, its headers, and the body read as CSV.
- The export always lists every open loan, so each test checks only the rows of its own uniquely named member and never assumes an empty database (testing__black-box-integration#scope-data-per-test).

Unit layer:
- Cell quoting, the `'` prefix, date formatting and row building are pure TypeScript functions.
- They are unit-tested in the repo's runner (testing#push-tests-down, testing#layer-by-what-you-verify).

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015

Scenario: a member of staff downloads the open loans as CSV
  Given a member of staff S signed in
  When S downloads the open loans CSV from the exports page
  Then the response is a download named "open-loans.csv"
  And its content type is text/csv
  And its first row is "Member", "Book", "Borrowed date", "Due date"
  And it has the row "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015"

Scenario: a request without a staff sign-in gets no loans
  When someone not signed in requests the open loans CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Kim Andersson"
```

## Design

### The file's contents

| Decision | Decided | Source |
|---|---|---|
| Dates are written DD/MM/YYYY; not ISO, because the conventions file keeps exports on DD/MM/YYYY | t3 | recorded-old-forms#old-form-follows-record |
| Dates stay DD/MM/YYYY whatever locale the staff machines use | t13, t22 | Owner |
| Header row "Member", "Book", "Borrowed date", "Due date", in that column order | t4, t60 | Prompt: "the member, the book, the borrowed date and the due date"; owner |
| The Member cell holds the member's name; the Book cell holds the book's title | t5 | Prompt: "Some book titles and member names contain commas" |
| Rows come in the order the PDF lists them | t60 | Owner |
| A cell holding a comma, a double quote or a line break is wrapped in double quotes, with its own quotes doubled | t23 | Prompt: "including when titles or names contain commas, quotes or line breaks" |
| Cells are separated by commas | t30 | Owner |
| A cell starting with `=`, `+`, `-` or `@` gets a leading `'`, because some names and titles come from members' sign-up forms and publisher data | t31, t40 | Owner |
| The file is UTF-8 with a byte-order mark; not plain UTF-8, because Excel then garbles accented names | t24 | Prompt: "opens correctly in Excel and LibreOffice" |
| Each row ends in CRLF | t25 | Session's pick: the CSV standard's line ending |
| The CSV link copies its sibling links' wording, with "CSV" in place of "PDF" | t54 | Prompt: "Staff reach the new export in the same way they reach the other two" |

Separator risk (t30):
- The staff locale isn't decided yet.
- Excel opens a double-clicked CSV with the machine's list separator. Where that separator is a semicolon, a comma-separated file lands in one column.
- If staff hit this, switching the separator is a one-line change.

### Architecture

| Question | Decision | Decided | Source |
|---|---|---|---|
| Capabilities | The system owns a capability that decides which loans are open | t33 | domain-first-packaging#identify-domains |
| | The system owns a capability that turns open loans into files for staff | t34 | domain-first-packaging#identify-domains |
| | t33's capability is named `loans` | t35 | domain-first-packaging#name-for-domain |
| | t34's capability is named `exports` | t36 | domain-first-packaging#name-for-domain |
| | `exports` never imports `loans`; the route handler reads from `loans` and passes the result to `exports` | t37 | domain-first-packaging#no-sibling-domain-imports |
| Computation apart from collaborators | A pure function, `exports.openLoansCsv`, takes the open loans and returns the file's text | t38 | compute-or-coordinate#logic-apart-from-collaborators |
| | The CSV route handler only reads the open loans, calls `exports.openLoansCsv` and sends the result | t39 | compute-or-coordinate#mapping-holds-no-business-rules |
| Owner of shared data | `loans` owns the open loans; `exports` only reads them | t41 | boundary-communication#single-owner |
| | The CSV gets its open loans only through `loans.listOpen`, never by querying the table itself | t42 | boundary-communication#remove-back-doors |
| | `loans.listOpen` selects and orders loans as the PDF's query does | t61 | t60 |
| A third export | PDF, JSON and CSV share one open-loans read; not one shared handler, because the handlers are thin wiring | t43 | earned-abstraction#extract-shared-part |
| | PDF, JSON and CSV share one DD/MM/YYYY date formatter | t44 | earned-abstraction#extract-shared-part |
| | The date formatter lives in `exports` | t45 | Prompt: "the form all exports keep" |
| | Today the PDF and JSON exports each have their own query; the two pick the same loans, and neither treats renewed or lost loans differently | t58 | Owner |
| | The JSON export keeps its current row order | t62 | Prompt: "keep behaving exactly as they do now" |
| A run that stops part way | The export stores and changes nothing, so a stopped download is simply requested again | t52 | Prompt: "Staff want to download a CSV file of all open loans" |
| Clock and zone | Borrowed and due dates are written as calendar dates, with no time-zone conversion | t12, t20 | Session's pick, owner deferred: a loan's dates carry no time |
| | If either date is stored as a timestamp, its date is taken in UTC | t21 | utc-computation#utc-unless-one-zone-matters |
| Changes that ship and roll back on their own | A structural story moves the open-loans read and the date formatter out of the controller before the CSV story | t48 | tidy-or-change#plan-changeset-sequence |
| | A first story pins the PDF and JSON exports in black-box tests before any code moves | t59, t63 | Owner |
| | The pinning tests compare the PDF's text, not its bytes | t64 | Session's pick: PDFs may embed a creation time |
| | Each story ships and rolls back separately | t49 | many-more-much-smaller-steps#mixed-structural-behavioral |
| Flag | No flag: the new route and link are opt-in | t50 | flag-your-changes#decide-what-needs-flag |
| Failure signal | Each CSV download logs one event with its status, row count and duration | t51 | dont-fly-blind#no-failure-signals |
| What is public | `exports` makes public only `openLoansCsv` and `dayMonthYear` | t46 | intentionally-public#promote-on-concrete-need |
| Where reasoning is kept | The reasoning behind DD/MM/YYYY, the byte-order mark and the `'` prefix is kept in this file | t55 | say-it-once#feature-reasoning-in-design-doc |
| Memory | The whole file is built in memory before it's sent | t53 | Session's pick: about 3,000 rows is small |
| Slice 0 | None: Express, Postgres and the container are already wired | t56 | thin-vertical-slice#needs-slice-zero |
| Cut | The CSV export is one slice, landing after two structural stories | t57 | thin-vertical-slice#one-slice-not-split |

Unit tests: TypeScript, in the repo's existing test runner (t18).

Parallel work: none. All three stories touch the export code and run in order.

---

## Story: Keep the PDF and JSON exports of open loans as they are today

Structural. This story pins the current PDF and JSON responses in black-box
tests. "Give the three exports one source of open loans and of dates" needs
them to show its move changes nothing. "Download all open loans as a
spreadsheet file" needs them for its sign-in scenario.

Acceptance:

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015
  And book R "Closed Chapters"
  And loan Q of R to M, returned

Scenario Outline: a signed-in download lists the open loans
  Given a member of staff S signed in
  When S downloads the open loans as <format>
  Then the response's content type is <type>
  And its text holds "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015" for L
  And its text holds no "Closed Chapters"

  Examples:
    | format | type             |
    | PDF    | application/pdf  |
    | JSON   | application/json |

Scenario Outline: a request without a sign-in gets no loans
  When someone not signed in requests the open loans as <format>
  Then the response has the status and location the export gives today
  And it holds no "Kim Andersson"

  Examples:
    | format |
    | PDF    |
    | JSON   |
```

- For two loans of the test's own member, each export's row order is pinned as the current code gives it.

Black-box: all scenarios.

Notes:
- The PDF's text is read with a PDF text reader that only the tests use.
- Where today's output differs from these values, such as a date format, the test pins today's output.

## Story: Give the three exports one source of open loans and of dates

Structural. This story moves the open-loans read into `loans.listOpen` and
the DD/MM/YYYY formatting into `exports.dayMonthYear`, and switches the PDF
and JSON exports to call them. "Download all open loans as a spreadsheet
file" needs both.

Acceptance:

```gherkin
Scenario Outline: a calendar date is written day first
  When the date <date> is written
  Then it reads "<written>"

  Examples:
    | date       | written    |
    | 2015-03-24 | 24/03/2015 |
    | 2015-12-01 | 01/12/2015 |
    | 2016-02-29 | 29/02/2016 |
```

- The tests from "Keep the PDF and JSON exports of open loans as they are today" pass without modification.

Black-box: none.

Constraints:
- `loans.listOpen` selects and orders loans as the PDF's query does today, and the JSON export keeps its current order.
- No code outside `loans` queries the loans table for open loans, and `exports` does not import `loans`.

Depends on: Keep the PDF and JSON exports of open loans as they are today.

## Story: Download all open loans as a spreadsheet file

Slice 1, the walking skeleton.

As a member of library staff, I need all open loans as a CSV file, so that
I can find the loans that are due soon or overdue in my spreadsheet.

Out of scope: any change to the PDF or JSON exports; filters, column
choice or date ranges.

Acceptance:

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015

Scenario: a member of staff downloads the open loans as CSV
  Given a member of staff S signed in
  When S downloads the open loans CSV from the exports page
  Then the response is a download named "open-loans.csv"
  And its content type is text/csv
  And its first row is "Member", "Book", "Borrowed date", "Due date"
  And it has the row "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015"

Scenario: a request without a staff sign-in gets no loans
  When someone not signed in requests the open loans CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Kim Andersson"

Scenario: a returned loan is not listed
  Given book R "Closed Chapters"
  And loan Q of R to M, returned
  And a member of staff S signed in
  When S downloads the open loans CSV
  Then the file holds no "Closed Chapters"

Scenario: rows come in the PDF's order
  Given book B2 "Winter Light"
  And open loan L2 of B2 to M, borrowed 02/02/2014, due 02/03/2014
  And a member of staff S signed in
  When S downloads the open loans CSV
  Then the rows for "Salt, Ash and Honey" and "Winter Light" come in the order the PDF export lists them

Scenario Outline: a name or title is written so it opens as one cell
  Given an open loan whose <field> is <value>
  When staff download the open loans CSV
  Then that cell is written in the file as <written>

  Examples:
    | field  | value               | written                 |
    | book   | Plain Title         | Plain Title             |
    | book   | Salt, Ash and Honey | "Salt, Ash and Honey"   |
    | book   | The "Real" Story    | "The ""Real"" Story"    |
    | book   | Line one⏎Line two   | "Line one⏎Line two"     |
    | member | Andersson, Kim      | "Andersson, Kim"        |
    | book   | =SUM(A1)            | '=SUM(A1)               |
    | book   | +46 Poems           | '+46 Poems              |
    | member | -Kim                | '-Kim                   |
    | member | @kim                | '@kim                   |
    | book   | =1,2                | "'=1,2"                 |
```

The table's cells hold the exact characters, with no surrounding quotes of
their own. `⏎` stands for a line break.

- The exports page shows a CSV link beside the PDF and JSON links, worded like them.
- The file starts with a UTF-8 byte-order mark.
- Every row, the header included, ends in CRLF.
- Each CSV download logs one event with its status, row count and duration.

Black-box: the epic's happy and unhappy scenarios; none added.

Constraints:
- The CSV gets its open loans only through `loans.listOpen`.
- The route handler only reads, calls `exports.openLoansCsv` and sends; no formatting happens in it.

Depends on: Give the three exports one source of open loans and of dates.

Notes:
- If the dates turn out to be stored as timestamps, the date is taken in UTC and unit-tested east and west of UTC (utc-computation#test-east-and-west).
- Size: about 350 changed lines uncut, against about 500.

---

## Dependencies

1. Keep the PDF and JSON exports of open loans as they are today
2. Give the three exports one source of open loans and of dates (depends on 1)
3. Download all open loans as a spreadsheet file (depends on 2)

The stories run in order; none can run in parallel.
