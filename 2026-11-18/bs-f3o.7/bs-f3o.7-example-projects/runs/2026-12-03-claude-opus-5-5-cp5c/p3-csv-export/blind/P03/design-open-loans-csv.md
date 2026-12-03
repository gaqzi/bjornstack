# Epic: Open loans as CSV

As a library staff member, I need the open loans as a spreadsheet file, so
that I can sort, filter and annotate them in Excel or LibreOffice.

What is true after this ships (owner, t2): staff can download every open
loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and
LibreOffice, with the same loans the PDF and JSON exports list.

## Out of scope

- Member numbers or contact details in the file (owner, t24: staff tell
  members with the same name apart by the book in the row).
- Choosing columns or filtering loans before download.
- Any change to how the PDF or JSON exports look.
- Moving any export to ISO dates.

## Assumptions made in the user's absence

The code could not be provided (owner, t3). These facts the code would
settle are assumed, and the stories are written as if they hold:

- A1: the PDF and JSON exports are HTTP GET routes behind the staff
  sign-in, linked from one staff page. Affects both stories.
- A2: an open loan is a loan not yet returned, whatever its due date.
  Affects both stories.
- A3: any existing tests run in the repository's own runner. Affects
  "Keep the PDF and JSON exports listing open loans from one shared read".

## Open decisions for the user

- Which date setting (locale) the staff's Excel and LibreOffice use
  (owner, t25: left for a later decision). The format stays DD/MM/YYYY
  (t14). A spreadsheet that reads dates month first would show 04/03/2026
  as 3 April and sort due dates wrongly. No story rests on the answer; it
  decides whether a later change is needed for staff with such a setting.

## Verification

- Entry point: the CSV export's HTTP route, driven as a staff member's
  browser drives it (t4, testing__black-box-integration#enter-through-public-interface).
- Observed: the HTTP response, its status, headers and body.
- Stubbed: nothing; Postgres runs for real (t5,
  testing__black-box-integration#real-inside-stub-outside).
- Contract tests: none (t6, guidance/index.md, testing__contract: no
  external dependency).
- Compliance suite: none (t7, guidance/index.md, compliance-test-suites:
  one implementation).
- Black-box budget: one happy and one unhappy scenario (t11,
  testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy).
- Unhappy pick (owner, t22): a request with no staff sign-in, ranked as
  exposure of the whole member list, above a formula in a field running
  on a staff machine.
- Proven in unit tests, not through the entry point: CSV quoting, the
  formula guard, the date format and the row content (t12,
  testing#push-tests-down, testing#layer-by-what-you-verify).
- Language: black-box and unit tests are TypeScript (t8, t9, "It is
  written in TypeScript on Node"), run with Vitest and supertest against
  the Express app (t10, the session's pick: no runner readable from code).
- Time: no rule depends on today's date; test data uses fixed dates and
  no test controls the clock (t13, guidance/index.md, time-in-tests).
- Data isolation: each black-box test runs against its own fresh
  database, because the export lists every open loan and nothing narrower
  scopes a test's data (t56, testing__black-box-integration#scope-data-per-test).
- What staff do next with each loan row (owner, t24): filter for overdue
  rows, find the member by name, and contact them; the book in the row
  tells members with the same name apart.

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M1 "Nilsson, Karin"
  And book B1 titled
    """
    The "Ice" Road
    Second edition
    """
  And loan L1 of B1 to M1, borrowed on 4 March 2026, due on 1 April 2026, not returned
  And book B2 "Harbour Lights"
  And loan L2 of B2 to M1, borrowed on 2 February 2026, returned on 20 February 2026
  When a signed-in staff member downloads the open loans as CSV
  Then the response has content type "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body is a byte-order mark followed by these two rows, each ending in CRLF, with the line break inside the title kept as stored:
    """
    Member,Book,Borrowed date,Due date
    "Nilsson, Karin","The ""Ice"" Road
    Second edition",04/03/2026,01/04/2026
    """

Scenario: a request with no staff sign-in gets no loans
  Given member M1 "Nilsson, Karin"
  And book B2 "Harbour Lights"
  And loan L1 of B2 to M1, borrowed on 4 March 2026, due on 1 April 2026, not returned
  When someone with no staff sign-in requests the open loans as CSV
  Then the response has the status and body the JSON export gives a request with no staff sign-in
  And the body does not contain "Nilsson, Karin"
```

Happy path approved by the owner (t26).

## Design

Each decision names who made it: the owner's answer by thread, the rule
step cited, the prompt's words, or the session's pick for a builder's
choice.

### File format

- t14: Dates are written DD/MM/YYYY. Source: recorded-old-forms#old-form-follows-record,
  applied to the conventions file's entry that "DD/MM/YYYY" is the form
  all exports keep. Kept by the owner (t25).
- t15: A field holding a comma, a double quote or a line break is wrapped
  in double quotes, each quote inside doubled. Source: the prompt,
  "including when titles or names contain commas, quotes or line breaks".
- t16: The file is UTF-8 with a byte-order mark. Source: the prompt,
  "opens correctly in a spreadsheet program"; runner-up plain UTF-8,
  which Excel garbles for accented names.
- t17: Each row ends with CRLF. Source: the session's pick, the standard
  CSV line ending.
- t18: The header row is `Member,Book,Borrowed date,Due date`. Source: the
  prompt, "the member, the book, the borrowed date and the due date".
- t19: Member holds the member's name; Book holds the book's title.
  Source: the prompt, "book titles and member names".
- t20: Rows are in the order the JSON export lists its loans. Source: the
  session's pick, staff sort it themselves.
- t21: The file is an attachment named `open-loans.csv`. Source: the
  session's pick, matches what it holds.
- t23: A field beginning with `=`, `+`, `-` or `@` gets a leading
  apostrophe so the spreadsheet shows it as text. Source: the owner;
  members register themselves, so names are untrusted.
- t53: The formula guard applies to the Member and Book fields. Source: t23.
- t54: The file holds every open loan, with no row limit. Source: the
  prompt, "Staff can download a CSV of all open loans".

### Architecture

- t27: One capability holds loans and knows which are open. Source:
  domain-first-packaging#identify-domains.
- t28: It is named `loans`. Source: the prompt, "all open loans".
- t29: A second capability turns open loans into files staff download.
  Source: domain-first-packaging#identify-domains.
- t30: It is named `export`. Source: the prompt, "Staff reach the new
  export in the same way they reach the other two".
- t31: `loans` owns the loan data; everything else only reads it.
  Source: boundary-communication#single-owner.
- t32: The PDF and JSON exports read open loans through `loans` instead
  of through their own query in the controller. Source:
  boundary-communication#remove-back-doors.
- t33: The route handler gets open loans from `loans` and passes them to
  `export`, which imports nothing from `loans`. Source:
  domain-first-packaging#no-sibling-domain-imports.
- t34: The `loans` export that lists open loans is `loans.listOpen`.
  Source: domain-first-packaging#exports-extend-package-name.
- t35: The `export` function that renders the CSV is
  `export.openLoansCsv`. Source:
  domain-first-packaging#exports-extend-package-name.
- t36: Building the CSV text is a pure function in `export`, kept apart
  from the route handler that reads loans and sends the response. Source:
  compute-or-coordinate#logic-apart-from-collaborators.
- t37: The route handler is given its open-loans reader ready to use and
  does not build it. Source: testing__unit#collaborators-received-set-up.
- t38: The three exports share only the reading of open loans and each
  keeps its own rendering. Source: the prompt, "The CSV lists the same
  loans as the PDF and JSON exports do" (earned-abstraction#evaluate-at-three:
  the CSV is the third case); runner-up a shared renderer, rejected
  because the formats share nothing else.
- t39: `export` makes only `openLoansCsv` public; the quoting, the formula
  guard and the date formatting stay private. Source:
  intentionally-public#default-unexported.
- t40: Moving the open-loans query out of the controller is a structural
  story that lands before the CSV. Source:
  tidy-or-change#plan-changeset-sequence.
- t41: The structural move and the CSV export ship and roll back
  separately. Source: many-more-much-smaller-steps#mixed-structural-behavioral.
- t42: No feature flag; a new route is opt-in. Source:
  flag-your-changes#decide-what-needs-flag.
- t43: Borrowed and due dates are turned into calendar dates in UTC.
  Source: utc-computation#utc-unless-one-zone-matters.
- t44: The export stores nothing and changes no state, so a stop part way
  leaves nothing to redo. Source: the prompt, "Staff want to download a
  CSV file of all open loans".
- t45: Each CSV download logs one structured event with its outcome and
  row count. Source: dont-fly-blind#no-failure-signals.
- t46: The alert watches the share of CSV downloads that fail, not their
  count. Source: dont-fly-blind#vanity-metrics.
- t47: The feature's reasoning is kept once, in this file's design
  section. Source: say-it-once#feature-reasoning-in-design-doc.
- t50: A request with no staff sign-in gets the response the JSON export
  gives it. Source: the prompt, "Staff reach the new export in the same
  way they reach the other two".
- t51: The staff page that links the PDF and JSON exports links the CSV
  export beside them. Source: the same words of the prompt.
- t52: The CSV is served at the JSON export's path with `csv` in place of
  `json`. Source: the session's pick, matches the two siblings.
- Unit tests: TypeScript with Vitest (t9, t10). The feature is not all
  glue: `export.openLoansCsv` holds the quoting, guard and date rules.
- Shared contract: `loans.listOpen` is the one read of open loans; story
  2 builds on the shape story 1 gives it.

### Slicing

- t48: No slice 0; Express and Postgres are already wired. Source:
  thin-vertical-slice#needs-slice-zero.
- t49: The CSV export is one slice. Source:
  thin-vertical-slice#one-slice-not-split.
- Size: about 300 changed lines with tests, against about 500 for
  ordinary application code.
- The structural story is not a slice; it lands before slice 1 (t40).

---

# Stories

## Keep the PDF and JSON exports listing open loans from one shared read

Structural: moves the open-loans query out of the export controller into
`loans.listOpen`, which the PDF and JSON exports then read through; "Let
staff take the open loans into their spreadsheet" needs it so the CSV
lists the same loans.

Acceptance:

- Every existing test passes without changes.
- With the same loans in the database, the JSON export's response body is
  byte-identical before and after the change.
- With the same loans in the database, the PDF export's text on every
  page is identical before and after the change.

Black-box: none.

Constraints:

- The query moves exactly as it is, with the same filter, order and fields.
- After the move, `loans.listOpen` is the only code that selects open loans.

Notes:

- The query sits in the large controller that serves both exports.

## Let staff take the open loans into their spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need the open loans as a spreadsheet file, so
that I can sort, filter and annotate them in Excel or LibreOffice.

Out of scope: member numbers or contact details in the file; choosing
columns or filtering loans before download; any change to how the PDF or
JSON exports look; moving any export to ISO dates.

Acceptance:

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M1 "Nilsson, Karin"
  And book B1 titled
    """
    The "Ice" Road
    Second edition
    """
  And loan L1 of B1 to M1, borrowed on 4 March 2026, due on 1 April 2026, not returned
  And book B2 "Harbour Lights"
  And loan L2 of B2 to M1, borrowed on 2 February 2026, returned on 20 February 2026
  When a signed-in staff member downloads the open loans as CSV
  Then the response has content type "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body is a byte-order mark followed by these two rows, each ending in CRLF, with the line break inside the title kept as stored:
    """
    Member,Book,Borrowed date,Due date
    "Nilsson, Karin","The ""Ice"" Road
    Second edition",04/03/2026,01/04/2026
    """

Scenario: a request with no staff sign-in gets no loans
  Given member M1 "Nilsson, Karin"
  And book B2 "Harbour Lights"
  And loan L1 of B2 to M1, borrowed on 4 March 2026, due on 1 April 2026, not returned
  When someone with no staff sign-in requests the open loans as CSV
  Then the response has the status and body the JSON export gives a request with no staff sign-in
  And the body does not contain "Nilsson, Karin"

Scenario: with no open loans the file holds only the header
  Given no loan is open
  When a signed-in staff member downloads the open loans as CSV
  Then the body is a byte-order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario Outline: text that would run as a formula is written as text
  Given member M1 <name>
  And book B1 <title>
  And loan L1 of B1 to M1, borrowed on 4 March 2026, due on 1 April 2026, not returned
  When a signed-in staff member downloads the open loans as CSV
  Then the row after the header is <row>

  Examples:
    | name      | title            | row                                         |
    | "=1+2"    | "Harbour Lights" | '=1+2,Harbour Lights,04/03/2026,01/04/2026  |
    | "+Ann"    | "Harbour Lights" | '+Ann,Harbour Lights,04/03/2026,01/04/2026  |
    | "-Ann"    | "Harbour Lights" | '-Ann,Harbour Lights,04/03/2026,01/04/2026  |
    | "@Ann"    | "Harbour Lights" | '@Ann,Harbour Lights,04/03/2026,01/04/2026  |
    | "Nilsson" | "=SUM(1,2)"      | Nilsson,"'=SUM(1,2)",04/03/2026,01/04/2026  |
    | "Ann=Bo"  | "Harbour Lights" | Ann=Bo,Harbour Lights,04/03/2026,01/04/2026 |

Scenario Outline: dates are written day first, padded to two digits
  Given member M1 "Ann"
  And book B1 "Harbour Lights"
  And loan L1 of B1 to M1, borrowed on <borrowed>, due on <due>, not returned
  When a signed-in staff member downloads the open loans as CSV
  Then the row after the header is <row>

  Examples:
    | borrowed         | due              | row                                      |
    | 4 March 2026     | 1 April 2026     | Ann,Harbour Lights,04/03/2026,01/04/2026 |
    | 1 December 2026  | 31 December 2026 | Ann,Harbour Lights,01/12/2026,31/12/2026 |
    | 31 December 2026 | 1 January 2027   | Ann,Harbour Lights,31/12/2026,01/01/2027 |
```

In the `row` columns, each cell is the exact line written to the file,
without surrounding quotes.

- For the same loans, the CSV lists the same loans as the JSON export, in
  the same order.
- The staff page that links the PDF and JSON exports links the CSV export
  beside them, labelled the same way with CSV in place of the format.
- Each CSV download writes one structured log event with its outcome
  (success or failure) and its row count.

Black-box: the first two scenarios, the epic's pair; the rest run in unit
tests of `export.openLoansCsv`.

Constraints:

- The file holds every open loan with no row limit, about 3,000 today.
- If the borrowed or due dates are stored as timestamps, they become dates
  in UTC.
- The route handler only reads `loans.listOpen`, calls
  `export.openLoansCsv` and sends the result; the quoting, the formula
  guard and the date formatting all live in that pure function.

Depends on: Keep the PDF and JSON exports listing open loans from one
shared read.

Notes:

- The CSV is served at the JSON export's path with `csv` in place of `json`.

---

# Dependencies

1. Keep the PDF and JSON exports listing open loans from one shared read
   (structural).
2. Let staff take the open loans into their spreadsheet (slice 1), blocked
   by 1.

The two stories run in order; neither can run alongside the other, since
both touch the open-loans read.
