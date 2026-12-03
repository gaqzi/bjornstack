# Open loans CSV export

## Epic

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in Excel or LibreOffice to
chase overdue books.

What is true after it ships (owner, t2): staff can download every open
loan as a CSV that opens cleanly in Excel or LibreOffice, alongside the
existing PDF and JSON exports.

### Out of scope (owner, t4)

- Filtering or partial exports (by member, date range, overdue only).
  The export has no filters and includes all open loans every time.
- Returned or closed loans.
- CSV exports of anything other than open loans (members, books,
  history).
- Scheduled, emailed or otherwise automatic delivery of the file.

### Facts given by the owner (t3)

- About 3,000 loans are open at any time.
- Staff use Excel and LibreOffice.
- No repository was read in this session. Routes, the sign-in response
  and the existing open-loans query are named by pointing at the PDF
  export in the code, which the implementer reads.

### Recorded risk

- Staff's spreadsheet locale and list separator are not decided yet
  (owner, t17: "(c) ... leave that to the session's rules or a later
  decision"). In a program that does not read dates day first, the
  date columns may open as text and then sort by day of month. The
  header's "(DD/MM/YYYY)" (owner, t60) tells staff how to read them.

## Verification

| Decision | Decided | Source |
|---|---|---|
| Entry point | A GET route for the CSV, reached through a third link beside the PDF and JSON links on the "Open loans" page | t18, owner's answer t14: "The CSV gets a third link next to those two" |
| Route path and link text | Follow the PDF export's, with csv in place of pdf | t19, owner's answer t14: "take them from the controller" |
| Response without a sign-in | The same response the PDF export gives one | t20, owner's answer t15: "The CSV should do the same thing the PDF does" |
| End-to-end test language | TypeScript | t5, prompt: "It is written in TypeScript on Node" |
| What runs for real, what is stubbed | The app and a real Postgres run; nothing is stubbed | t6, testing__black-box-integration#real-inside-stub-outside |
| Contract tests | None | t7, guidance/index.md, testing__contract (no outside system is stubbed) |
| Compliance suite | None | t8, guidance/index.md, compliance-test-suites (one implementation, no stateful fake) |
| Logic proven in unit tests | CSV quoting, the formula-prefix rule, date formatting and row building | t9, testing#push-tests-down |
| Unit test language | TypeScript | t10, prompt: "It is written in TypeScript on Node" |
| Unit test harness | The repository's existing test runner | t11, the session's pick: one runner per repo |
| Time | No rule depends on the current time; test loans carry fixed dates and the tests control no clock | t12, owner's answer t4: "it includes all open loans every time" |
| Black-box pair | The happy and unhappy scenarios below | owner approved, t24; testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Unhappy path | A request without a staff sign-in gets no CSV | t13, testing__black-box-integration#one-happy-one-unhappy (data exposed ranks first) |
| Test data | Checks find each test's own loans by member and book names and do not assume the file holds only them | t23, testing__black-box-integration#scope-data-per-test |
| What the actor does with each loan row next | Sorts by due date, picks out the overdue rows and contacts the member about the book, looking the member up in the app by name; the four columns stay as set | owner's answer t16 |

```gherkin
Scenario: a signed-in staff member downloads the open loans as CSV
  Given staff member S is signed in
  And an open loan L1 of member "Smith, Anna" for book "Bread, Butter and Jam", borrowed 3 February 2026, due 17 February 2026
  When S follows the CSV link on the "Open loans" page
  Then the response has content type text/csv
  And the file has a row with member "Smith, Anna", book "Bread, Butter and Jam", borrowed 03/02/2026, due 17/02/2026

Scenario: a request without a sign-in gets no loans
  Given nobody is signed in
  And an open loan L1 of member "Smith, Anna" for book "Bread, Butter and Jam"
  When the CSV route is requested
  Then the response is the one the PDF route gives a request without a sign-in
  And the response body does not contain "Smith, Anna"
```

## Design

### Architecture

Each line gives what was decided and who decided it: a strategy step,
the owner's answer, the first prompt's words, or the session's pick.

**Structure**

| # | Decided | Source |
|---|---|---|
| t25 | The feature belongs to one capability: the list of open loans and its exports | domain-first-packaging#identify-domains |
| t61 | The capability's package is `openLoans`: it names exactly what the package is responsible for, the loans out right now, without taking in lending and returns as `loans` or `circulation` would | the session's pick, owner deferred (t56: "Your call") |
| t63 | The query is exported as `openLoans.list` | domain-first-packaging#exports-extend-package-name |
| t64 | The CSV function is exported as `openLoans.toCsv` | domain-first-packaging#exports-extend-package-name |
| t34 | The package exports only the query and the CSV function | intentionally-public#promote-on-concrete-need |
| t26 | Before the CSV, a separate structural story moves the open-loans query out of the large controller into `openLoans`, with PDF and JSON reading it unchanged | tidy-or-change#find-structural-obstacles; prompt: "The code for both sits in one large controller" |
| t27 | Only that query moves; PDF and JSON rendering stay in the controller (not a wider tidy: "while I'm here" is excluded) | tidy-or-change#find-structural-obstacles |
| t28 | The structural story first adds tests that pin the JSON body and the loans the PDF lists; they pass before and after the move | prompt: "The existing PDF and JSON exports keep behaving exactly as they do now" |
| t29 | All three exports read open loans only through `openLoans.list`, its single owner | boundary-communication#single-owner |
| t30 | No export queries the loans tables directly | boundary-communication#remove-back-doors |
| t31 | `openLoans.toCsv` is a pure function from the open loans to the CSV text | compute-or-coordinate#logic-apart-from-collaborators |
| t32 | The CSV route handler is given the query already set up, and only fetches, renders and sends | testing__unit#collaborators-received-set-up |
| t33 | The three exports share only the query; each keeps its own rendering (not a shared renderer: formats differ in shape) | earned-abstraction#evaluate-at-three |

**Runtime**

| # | Decided | Source |
|---|---|---|
| t35 | The feature stores and changes nothing; a download that stops is requested again | prompt: "Staff can download a CSV of all open loans" |
| t62 | Borrowed and due dates are calendar dates, written with no zone conversion | owner's answer t57: "Calendar dates with no time"; guidance/index.md, utc-computation (skip: only calendar dates) |
| t36 | No new failure identity | failure-identity#give-failure-identity |
| t37 | A failed read of loans gets the same response the PDF export gives on a failure | owner's answer t15: "The CSV should do the same thing the PDF does" |
| t38 | Each CSV request logs its status, the number of loans written and its duration through the app's existing logging (not a download count: that is a vanity metric) | dont-fly-blind#no-failure-signals |
| t39 | The whole file is built in memory and sent in one response (not streamed: 3,000 rows fit easily) | owner's answer t3: "about 3,000 open loans" |

**File format**

| # | Decided | Source |
|---|---|---|
| t4 | A header row, then one row per loan: member, book, borrowed date, due date | owner's answer t4: "Column order is member, book, borrowed date, due date" |
| t60 | Header: `Member`, `Book`, `Borrowed (DD/MM/YYYY)`, `Due (DD/MM/YYYY)` | owner's answer t60: "(b)" |
| t40 | The member column holds the member's name | prompt: "Some book titles and member names contain commas" |
| t41 | The book column holds the book's title | prompt: "Some book titles and member names contain commas" |
| t22 | Dates are written DD/MM/YYYY | owner's answer t17: "the export dates stay in the conventions file's DD/MM/YYYY format" |
| t50 | DD/MM/YYYY is followed with no migration suggested | recorded-old-forms#old-form-follows-record |
| t21 | Fields are separated by commas | the session's pick, owner deferred (t17): both programs open comma-separated files |
| t42 | Every field is in double quotes, with any quote inside doubled (not quoting only when needed: one rule, fewer cases) | prompt: "including when titles or names contain commas, quotes or line breaks" |
| t43 | A line break inside a field stays inside its quotes | prompt: "including when titles or names contain commas, quotes or line breaks" |
| t59 | A value starting with `=`, `+`, `-` or `@` gets an apostrophe in front, so it opens as text, not as a formula | owner's answer t59: "(a). Staff can live with an apostrophe in LibreOffice" |
| t44 | Each row ends with CRLF | the session's pick: the CSV standard's row separator |
| t45 | The file is UTF-8 with a byte order mark (not plain UTF-8: Excel misreads non-ASCII letters) | prompt: "The file opens correctly in a spreadsheet program" |
| t46 | With no open loans, the file holds only the header row | prompt: "The file has a header row, then one row per loan" |
| t47 | Rows come in the order `openLoans.list` returns them | the session's pick: staff sort it themselves |
| t48 | The content type is text/csv | the session's pick: the standard type for CSV |
| t49 | Sent as a download, with a file name that follows the PDF export's, csv in place of pdf | owner's answer t14: "take them from the controller" |

**Delivery**

| # | Decided | Source |
|---|---|---|
| t51 | The structural change and the CSV ship as separate changes, each reversible on its own | many-more-much-smaller-steps#mixed-structural-behavioral |
| t52 | No feature flag: a new route is opt-in | flag-your-changes#decide-what-needs-flag |
| t53 | The feature's reasoning is kept in this file's design section | say-it-once#feature-reasoning-in-design-doc |
| t54 | No slice 0: the path runs on the Express app and Postgres the codebase already runs | thin-vertical-slice#needs-slice-zero |
| t55 | The CSV is one vertical slice, landing after the structural story | thin-vertical-slice#one-slice-not-split |

Size of the slice: about 300 changed lines, against about 500 for
ordinary application code.

Slices: Story 1 is structural, not a slice. Story 2 is slice 1, the
walking skeleton, vertical.

### Shared contract and collisions

- `openLoans.list` is the one definition of an open loan. Story 1 creates
  it and Story 2 reads it.
- Both stories change the large controller, so they run one after the
  other.

### Open decisions for the user

None. Locale and list separator are recorded above as a risk, as the
owner asked in t17.

## Stories

### Story 1: Keep the PDF and JSON exports unchanged while their loan query moves out

Structural: this moves the open-loans query out of the large controller
into `openLoans.list`, so that "Download the open loans as a CSV that
opens cleanly in a spreadsheet" lists the same loans. Behaviour does not
change.

Acceptance:

- Every test that existed before the change passes unchanged.
- For a fixed set of open and returned loans, the JSON export's body is
  identical before and after the move.
- For the same set, the loans the PDF export lists (member, book, dates
  and order) are identical before and after the move.

Black-box: the JSON and PDF checks above, through their existing routes.

Constraints:

- The PDF and JSON handlers get open loans only from `openLoans.list`,
  and nothing else in the controller queries the loans tables.

### Story 2: Download the open loans as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in Excel or LibreOffice to
chase overdue books.

Out of scope: filters, returned loans, and columns other than member,
book, borrowed date and due date.

Acceptance:

```gherkin
Scenario: a signed-in staff member downloads the open loans
  Given staff member S is signed in
  And an open loan L1 of member "Smith, Anna" for book "Bread, Butter and Jam", borrowed 3 February 2026, due 17 February 2026
  When S follows the CSV link on the "Open loans" page
  Then the response has content type text/csv
  And the file's first row is "Member", "Book", "Borrowed (DD/MM/YYYY)", "Due (DD/MM/YYYY)"
  And the file has a row with member "Smith, Anna", book "Bread, Butter and Jam", borrowed 03/02/2026, due 17/02/2026

Scenario: a returned loan is left out
  Given staff member S is signed in
  And an open loan L1 of member "Berg, Ola" for book "Small Gods"
  And a returned loan L2 of member "Berg, Ola" for book "Mort"
  When S downloads the CSV export
  Then the file has a row with member "Berg, Ola" and book "Small Gods"
  And the file has no row with book "Mort"

Scenario Outline: names and titles open in the spreadsheet as written
  Given staff member S is signed in
  And an open loan of member "<member>" for book "<book>"
  When S downloads the CSV export
  Then the file, read as CSV, has a row whose member is "<member cell>" and whose book is "<book cell>"

  Examples:
    | member       | book                    | member cell  | book cell               |
    | Smith, Anna  | Bread, Butter and Jam   | Smith, Anna  | Bread, Butter and Jam   |
    | Anna Smith   | The "Long" Road         | Anna Smith   | The "Long" Road         |
    | Anna Smith   | Poems⏎Collected         | Anna Smith   | Poems⏎Collected         |
    | Åsa Öberg    | Små grodorna            | Åsa Öberg    | Små grodorna            |
    | =Pick Me     | Small Gods              | '=Pick Me    | Small Gods              |
    | Anna Smith   | +Plus One               | Anna Smith   | '+Plus One              |
    | -Dash        | Small Gods              | '-Dash       | Small Gods              |
    | Anna Smith   | @Home                   | Anna Smith   | '@Home                  |

Scenario Outline: dates are written day first with leading zeros
  Given staff member S is signed in
  And an open loan of member "Smith, Anna" borrowed <borrowed>, due <due>
  When S downloads the CSV export
  Then the file has a row with member "Smith, Anna", borrowed <borrowed cell>, due <due cell>

  Examples:
    | borrowed         | due             | borrowed cell | due cell   |
    | 3 February 2026  | 7 March 2026    | 03/02/2026    | 07/03/2026 |
    | 31 December 2025 | 14 January 2026 | 31/12/2025    | 14/01/2026 |

Scenario: no open loans gives the header row alone
  Given staff member S is signed in
  And no loan is open
  When S downloads the CSV export
  Then the file holds only the header row

Scenario: a request without a sign-in gets no loans
  Given nobody is signed in
  And an open loan L1 of member "Smith, Anna" for book "Bread, Butter and Jam"
  When the CSV route is requested
  Then the response is the one the PDF route gives a request without a sign-in
  And the response body does not contain "Smith, Anna"
```

(⏎ stands for a line break inside the value.)

- The "Open loans" page shows the CSV link beside the PDF and JSON
  links, with link text in the same style as theirs.
- The file starts with a UTF-8 byte order mark.
- Every field is in double quotes, with any quote inside it doubled, and
  each row ends with CRLF.
- The download's file name follows the PDF export's, with csv in place
  of pdf.
- A failed read of loans gets the same response the PDF export gives on
  a failure.

Black-box: the first and last scenarios, the epic's pair.

Constraints:

- The CSV gets its loans only from `openLoans.list`, the query the PDF
  and JSON exports read.
- Each CSV request logs its status, the number of loans written and its
  duration.

Depends on: Keep the PDF and JSON exports unchanged while their loan
query moves out.

## Dependency summary

1. Keep the PDF and JSON exports unchanged while their loan query moves
   out. Structural; depends on nothing.
2. Download the open loans as a CSV that opens cleanly in a spreadsheet.
   Slice 1; depends on story 1.

Nothing runs in parallel, because both stories change the large
controller.
