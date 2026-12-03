# Epic: Open loans as a CSV download

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in Excel or LibreOffice to chase
overdue books.

What changes when this ships, in the owner's words (t2): "Staff can
download every open loan as a CSV that opens cleanly in Excel or
LibreOffice, which they can't do today."

## Out of scope

The owner kept all four lines (t3).

- Returned loans. Only open loans are exported.
- Filtering or choosing columns. The file always holds every open loan,
  with four columns in this order: member, book, borrowed date, due date.
- Scheduled or emailed exports. Staff download the file when they want it.
- Export formats other than CSV.

## Assumptions to check against the code

The repository was not available in this session. The owner asked for
code facts to be written down as assumptions and checked against the code
later (t4).

- A1: The PDF and JSON exports are Express GET routes in the large
  controller, behind the app's existing staff sign-in.
- A2: The repo has a unit test runner and a way to run HTTP tests against
  a real Postgres.
- A3: The PDF and JSON exports both pick open loans by the same rule,
  using a query inside the large controller, and both have tests.
- A4: Borrowed and due values are stored as calendar dates with no time.
  If they are timestamps, the decision for t49 applies.
- A5: Staff reach the PDF and JSON exports through links on one page of
  the app.
- A6: The app already logs server errors somewhere the team looks.
- A7: A member has one name as the app shows it, and that name is what
  goes in the Member column.

## Verification

| # | Decided | Who decided |
|---|---------|-------------|
| t5 | The tests send an HTTP GET to the CSV export route, which sits next to the PDF and JSON export routes. | The first prompt: "Staff reach the new export in the same way they reach the other two" |
| t6 | The tests check the HTTP response: its status, content type, download header and body. | testing__black-box-integration#enter-through-public-interface |
| t7 | Postgres runs for real and nothing is stubbed. | testing__black-box-integration#real-inside-stub-outside |
| t8 | No contract tests. | guidance/index.md, testing__contract (skip: nothing outside the app is stubbed) |
| t9 | No shared compliance suite. | guidance/index.md, compliance-test-suites (skip: there is only one implementation) |
| t10 | The HTTP tests are written in TypeScript. | The first prompt: "written in TypeScript on Node" |
| t11 | The unit tests are written in TypeScript and run on the repo's existing unit test runner. | The first prompt: "written in TypeScript on Node" |
| t12 | If the repo has no unit test runner, the unit tests run on Vitest. | The session's pick: it runs TypeScript directly and is fast |
| t13 | Unit tests of `exports.openLoansCsv` prove the escaping, date formatting, row building and sort order. They are not tested through HTTP. | testing#push-tests-down |
| t14 | The happy path is one download that holds every open loan and no returned loan. | testing__black-box-integration#one-happy-one-unhappy |
| t15 | The unhappy path is a request without a staff sign-in. It gets no loan data. A refused request exposes members' names if it fails, and that ranks above a wrong result such as split columns. | testing__black-box-integration#one-happy-one-unhappy |
| t27 | What staff do next with each row: they filter to the overdue rows, then look the member up in the app by name to get contact details. The file keeps the four columns. | The owner (t27) |
| t57 | Each HTTP test creates its own members and loans and checks only their rows, not the whole file. | testing__black-box-integration#scope-data-per-test |
| t59 | The pair below is the feature's definition of done. | The owner (t59) |

No rule depends on the current time, so the tests need no clock
mechanism. The test data uses fixed calendar dates.

### Feature-level acceptance: the happy and unhappy pair

```gherkin
Scenario: a staff member downloads every open loan as a CSV
  Given a staff member signed in
  And member M1 "Eva Lund"
  And member M2 "Berg, Anna"
  And book B1 "The Hobbit"
  And book B2 with the title
    """
    Salt, "Sugar"
    and Spice
    """
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  And open loan L2 of B2 to M2, borrowed 2026-02-14, due 2026-03-14
  And loan L3 of B1 to M2, borrowed 2026-01-05, returned 2026-01-20
  When the staff member downloads the open-loans CSV
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body starts with the UTF-8 byte-order mark
  And the first row is "Member,Book,Borrowed date,Due date"
  And the rows for M1 and M2 are these, in this order, each ending in CRLF:
    """
    "Berg, Anna","Salt, ""Sugar""
    and Spice",14/02/2026,14/03/2026
    Eva Lund,The Hobbit,02/03/2026,30/03/2026
    """
  And the file has no row for L3

Scenario: a request without a staff sign-in gets no loans
  Given member M1 "Eva Lund"
  And book B1 "The Hobbit"
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  When someone who is not signed in requests the open-loans CSV
  Then the response is the refusal the PDF export gives to a request that is not signed in
  And the body does not hold "Eva Lund"
```

Black-box: both scenarios above.

## Design

### The file format

| # | Decided | Who decided |
|---|---------|-------------|
| t16 | The response is a download, with content type `text/csv` and `Content-Disposition: attachment`. | The first prompt: "download a CSV file" |
| t17 | Dates are written DD/MM/YYYY, not ISO. The conventions file has an entry saying all exports keep this form, so the CSV follows it and suggests no migration. | recorded-old-forms#old-form-follows-record |
| t18 | The Member column holds the member's name. | The first prompt: "member names contain commas" |
| t19 | The Book column holds the book's title. | The first prompt: "book titles ... contain commas" |
| t20 | The header row is `Member,Book,Borrowed date,Due date`. The column order is member, book, borrowed date, due date. | The first prompt: "the member, the book, the borrowed date and the due date"; the column order is the owner's (t3) |
| t21 | A field holding a comma, a double quote or a line break is wrapped in double quotes, and each double quote inside it is doubled. | The first prompt: "opens correctly in a spreadsheet program" |
| t22 | The file is UTF-8 with a byte-order mark. Without it, Excel shows accented names wrongly. | The owner's goal sentence (t2): "opens cleanly in Excel" |
| t23 | Each row ends in CRLF. | The session's pick: it is the CSV standard's line ending |
| t24 | Rows are sorted by due date, earliest first, then by the order the loans were made. | The session's pick: overdue loans show first |
| t25 | The file is named `open-loans.csv`. | The session's pick: no clock read is needed |
| t28 | Fields are separated by commas. | The session's pick, owner deferred (t26): it is the CSV standard's separator |
| t58 | The CSV reuses the existing DD/MM/YYYY formatter if the search finds one. | earned-abstraction#search-before-implementing |

Risk on t28: the region setting of the staff's machines is not decided yet.
If their Excel expects `;`, opening the file with a double-click puts each
row in one column. Revisit t28 once that setting is known.

## Architecture

### Capabilities and names

| # | Decided | Who decided |
|---|---------|-------------|
| t31 | The system owns a capability that decides which loans are open. | domain-first-packaging#identify-domains |
| t32 | That capability is named `loans`. | The first prompt's noun: "all open loans" |
| t33 | The system owns a capability that turns open loans into the files staff download. | domain-first-packaging#identify-domains |
| t34 | That capability is named `exports`. | The first prompt's noun: "two exports of open loans" |
| t35 | `exports` exports one name, `exports.openLoansCsv`. | domain-first-packaging#exports-extend-package-name |
| t36 | `loans` exports `loans.findOpen`. | domain-first-packaging#exports-extend-package-name |
| t37 | Escaping, date formatting and sorting inside `exports` stay unexported. | intentionally-public#default-unexported |
| t38 | `exports.openLoansCsv` takes its own row type and does not import `loans`. | domain-first-packaging#no-sibling-domain-imports |

### Computation and coordination

| # | Decided | Who decided |
|---|---------|-------------|
| t39 | The CSV route handler only coordinates: it gets the open loans, calls `exports.openLoansCsv` and sends the result. | compute-or-coordinate#logic-apart-from-collaborators |
| t40 | The handler receives `loans.findOpen` already set up. | testing__unit#collaborators-received-set-up |
| t41 | `exports.openLoansCsv` is a pure function from rows to the file's content. | compute-or-coordinate#logic-apart-from-collaborators |

Unit tests run in TypeScript, on the runner named in t11 and t12.

### Shared data

| # | Decided | Who decided |
|---|---------|-------------|
| t42 | `loans` owns the loan data. The exports only read it, through `loans.findOpen`. | boundary-communication#single-owner |
| t43 | The controller's own open-loans query is removed. The PDF and JSON exports call `loans.findOpen` instead. | boundary-communication#remove-back-doors |

### A third export

| # | Decided | Who decided |
|---|---------|-------------|
| t29 | The PDF, JSON and CSV exports all use one shared function to pick the open loans, so their lists cannot drift apart. | earned-abstraction#extract-shared-part |
| t30 | Each format is rendered by its own code. | earned-abstraction#evaluate-at-three |
| t44 | The PDF and JSON rendering stays in the controller. Moving it is not in the way of this goal. | tidy-or-change#find-structural-obstacles |

### Replay

| # | Decided | Who decided |
|---|---------|-------------|
| t47 | A download stores and changes nothing. A download that stops part way is redone by downloading again. | tenets/design-for-replay.md, Relying on another system |

That rule has no id at this point.

The feature reads no input from a system it does not own and changes
nothing in such a system.

### Clock and zone

| # | Decided | Who decided |
|---|---------|-------------|
| t48 | A borrowed or due value stored as a calendar date is written as stored, with no conversion between time zones. | guidance/index.md, utc-computation (skip: calendar dates with no time) |
| t49 | A borrowed or due value stored as a timestamp gets its date in UTC. | utc-computation#utc-unless-one-zone-matters |

### Shipping, flags and signals

| # | Decided | Who decided |
|---|---------|-------------|
| t45 | Moving the open-loans query into `loans` is its own structural story, and it lands before the CSV story. | tidy-or-change#plan-changeset-sequence |
| t46 | The two stories ship and roll back separately. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t50 | No feature flag is used. | flag-your-changes#decide-what-needs-flag |
| t51 | The signal for the structural story is the existing PDF and JSON tests, which must pass unchanged. | tidy-or-change#tests-pass-unmodified |
| t52 | The CSV route logs each failed download as an error that names the route. It keeps no download count, because a count measures activity, not health. | dont-fly-blind#no-failure-signals |
| t53 | The feature's reasoning is kept in this file's design section. | say-it-once#feature-reasoning-in-design-doc |
| t56 | The CSV link sits next to the PDF and JSON links. | The first prompt: "Staff reach the new export in the same way they reach the other two" |

### First-slice decisions

| # | Decided | Who decided |
|---|---------|-------------|
| t54 | No slice 0. The path uses Express, Postgres and the one container the app already runs. | thin-vertical-slice#needs-slice-zero |
| t55 | The CSV export is one slice, slice 1. A structural story lands before it. | thin-vertical-slice#one-slice-not-split |

### What parallel agents would collide on

Both stories change the code that serves the exports, so they run one after
the other. Nothing runs in parallel.

---

# Stories

## Pick open loans for every export in one place

Structural. This story moves the controller's open-loans query into
`loans.findOpen`, and the PDF and JSON exports then call it. "Download every
open loan as a CSV that opens cleanly in a spreadsheet" needs it so that
the CSV lists the same loans.

Acceptance:
- `loans.findOpen` returns the loans the controller's query returned.
- The PDF and JSON exports get their loans from `loans.findOpen`.
- The controller holds no query of the loans for the exports.
- The existing PDF and JSON export tests pass with no change to their
  assertions or setup.

Black-box: none.

Notes:
- If the PDF and JSON exports have no tests today (A3), tests that pin
  their current output land first, in this story.

## Download every open loan as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in Excel or LibreOffice to chase
overdue books.

Out of scope: any change to what the PDF or JSON exports produce.

Acceptance:

```gherkin
Scenario: every open loan is a row and a returned loan is not
  Given a staff member signed in
  And member M1 "Eva Lund"
  And member M2 "Berg, Anna"
  And book B1 "The Hobbit"
  And book B2 with the title
    """
    Salt, "Sugar"
    and Spice
    """
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  And open loan L2 of B2 to M2, borrowed 2026-02-14, due 2026-03-14
  And loan L3 of B1 to M2, borrowed 2026-01-05, returned 2026-01-20
  When the staff member downloads the open-loans CSV
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body starts with the UTF-8 byte-order mark
  And the first row is "Member,Book,Borrowed date,Due date"
  And the rows for M1 and M2 are these, in this order, each ending in CRLF:
    """
    "Berg, Anna","Salt, ""Sugar""
    and Spice",14/02/2026,14/03/2026
    Eva Lund,The Hobbit,02/03/2026,30/03/2026
    """
  And the file has no row for L3

Scenario Outline: each value is written so it sits in its own cell
  Given a staff member signed in
  And an open loan L1 whose <field> is <stored value>
  When the staff member downloads the open-loans CSV
  Then the row for L1 has <cell> in its <field> column

  # Each cell is the exact text; ⏎ marks a line break.
  Examples:
    | field         | stored value            | cell                        |
    | member name   | Eva Lund                | Eva Lund                    |
    | member name   | Berg, Anna              | "Berg, Anna"                |
    | book title    | Say "Hi"                | "Say ""Hi"""                |
    | book title    | Salt⏎Spice              | "Salt⏎Spice"                |
    | book title    | Salt, "Sugar"⏎and Spice | "Salt, ""Sugar""⏎and Spice" |
    | borrowed date | 2026-01-05              | 05/01/2026                  |
    | due date      | 2026-12-31              | 31/12/2026                  |

Scenario: loans due the same day are listed in the order they were made
  Given a staff member signed in
  And member M1 "Eva Lund"
  And book B1 "The Hobbit"
  And book B2 "Dune"
  And open loan L4 of B1 to M1, borrowed 2026-03-01, due 2026-04-01
  And open loan L5 of B2 to M1, borrowed 2026-03-01, due 2026-04-01, made after L4
  When the staff member downloads the open-loans CSV
  Then the row for L4 comes before the row for L5

Scenario: with no open loans the file holds only the header row
  Given a staff member signed in
  And no open loans
  When the staff member downloads the open-loans CSV
  Then the body is the byte-order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario: a request without a staff sign-in gets no loans
  Given member M1 "Eva Lund"
  And book B1 "The Hobbit"
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  When someone who is not signed in requests the open-loans CSV
  Then the response is the refusal the PDF export gives to a request that is not signed in
  And the body does not hold "Eva Lund"
```

- The page that links the PDF and JSON exports links "open-loans.csv"
  right beside them.
- The existing PDF and JSON export tests pass with no change to their
  assertions or setup.

Black-box: none beyond the epic's pair.

Constraints:
- The CSV takes its loans from `loans.findOpen`, the function the PDF and
  JSON exports use.
- The file for about 3,000 open loans is built and sent in one response,
  with no paging and no background job.

Notes:
- The CSV route sits beside the PDF and JSON routes in the large
  controller (A1, A5).

Depends on: Pick open loans for every export in one place.

---

# Dependency summary

1. Pick open loans for every export in one place (structural)
2. Download every open loan as a CSV that opens cleanly in a spreadsheet
   (slice 1), which depends on story 1

The stories run one after the other. Nothing runs in parallel, because
both change the code that serves the exports.
