# Epic: Open loans as a CSV for staff spreadsheets

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in a spreadsheet, for example
to chase overdue ones.

What is true after this ships (owner, t2): staff can get every open
loan (about 3,000) into a spreadsheet themselves, instead of retyping
from the PDF.

Out of scope (owner kept all four, t3):

- Returned or closed loans, and any filter or selection within the
  open loans.
- Choosing columns or their order when downloading.
- Scheduled, emailed or otherwise pushed exports; staff download it
  themselves.
- Reading a CSV back into the app.

No codebase was available in this session; the owner asked (t3) that
the design work from the first prompt's description of the code.

## Verification

- Entry point: the HTTP route the PDF and JSON exports of open loans
  are downloaded from today, with CSV chosen the way PDF or JSON is
  chosen (t5, the prompt: "Staff reach the new export in the same way
  they reach the other two").
- Observed: the HTTP response, its headers and the file's bytes.
- Runs for real: the app and its Postgres; nothing is stubbed, since
  the feature reaches no outside system
  (testing__black-box-integration#real-inside-stub-outside, t12).
- Contract tests: none, by the testing__contract index entry's skip:
  there is no outside system (t18).
- Compliance suites: none, by the compliance-test-suites index entry's
  skip: one implementation, no stateful fake.
- Data: each black-box test creates its own members, books and loans
  and checks only their rows, never the whole file, since the export
  lists every open loan in the database
  (testing__black-box-integration#scope-data-per-test, t17).
- Time: no rule depends on the current time; test loans carry fixed
  dates, and no clock is controlled (time-in-tests does not apply by
  its index entry).
- E2E language: TypeScript, because "It is written in TypeScript on
  Node" (t13).
- Unit tests: TypeScript, with the repo's existing test runner (t14,
  the session's pick: no second runner).
- What is proven in unit tests, not through the entry point: CSV
  quoting, the formula guard and date formatting, as table tests of
  the CSV renderer (testing#push-tests-down,
  testing#layer-by-what-you-verify, t15).
- What staff do next with each loan row (owner, t21): look the member
  up in the app by name and chase the loan; the name is enough, so the
  file keeps four columns.
- Black-box budget: one happy and one unhappy scenario for the export
  boundary (testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy, t16). Unhappy
  pick (owner, t20): a request with no staff sign-in gets no loan data,
  ranked first as data exposed, above a broken row (wrong result).

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Ada Okafor"
  And book B "Notes from Underground"
  And loan L of B to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When a staff member downloads the open-loans export as CSV
  Then the file's first row is Member,Book,Borrowed date,Due date
  And the file has the row Ada Okafor,Notes from Underground,14/03/2026,28/03/2026

Scenario: a request with no staff sign-in gets no loan data
  Given member M "Ada Okafor"
  And loan L to M, not returned
  When someone who is not signed in requests the open-loans export as CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Ada Okafor"
```

The happy scenario was approved as written by the owner (t23).

## Architecture

Each line: what was decided, then who decided it.

### The file

| Decision | Decided by |
|----------|------------|
| Dates are written DD/MM/YYYY, not ISO (t4) | recorded-old-forms#old-form-follows-record, following the conventions file's entry that DD/MM/YYYY is the form all exports keep |
| DD/MM/YYYY is kept whatever the staff's spreadsheet locale or date settings turn out to be (t24) | recorded-old-forms#old-form-follows-record; the owner handed the settings question back (t22) |
| Member column holds the member's name, Book column the book's title (t6) | the prompt: "Some book titles and member names contain commas" |
| The file keeps exactly four columns (t21) | owner |
| Header row is `Member,Book,Borrowed date,Due date` (t7) | the prompt: "member, the book, the borrowed date and the due date" |
| A field holding a comma, a double quote or a line break is wrapped in double quotes, and each double quote inside it is doubled; other fields are written bare (t8) | the prompt: "including when titles or names contain commas, quotes or line breaks" |
| A field starting with `=`, `+`, `-` or `@` gets a `'` in front, so spreadsheets keep it as text (t47) | owner; names are typed by staff, not members |
| UTF-8 with a byte-order mark; not plain UTF-8 (t9) | the prompt: "The file opens correctly in a spreadsheet program" |
| Rows end with CRLF (t10) | the session's pick: the CSV standard's line ending |
| Rows come in the order the JSON export lists the loans (t11) | the session's pick: staff re-sort anyway |
| The download is named `open-loans.csv` (t50) | the session's pick: says what the file holds |
| The response's content type is `text/csv; charset=utf-8` (t51) | the session's pick: the registered CSV type |
| The whole file is built in memory before it is sent (t45) | the prompt's size, "about 3,000" (t2) |

### Structure

| Decision | Decided by |
|----------|------------|
| The system owns two capabilities here, loans and export (t25) | domain-first-packaging#identify-domains |
| The loans capability is named "loans" (t26) | the prompt's noun: "a CSV file of all open loans" |
| The export capability is named "export" (t27) | the prompt's noun: "two exports of open loans" |
| The loans capability alone decides which loans are open; every export reads them from it (t28) | boundary-communication#single-owner |
| The open-loans query moves out of the controller into loans, as `loans.listOpen` (t29) | boundary-communication#remove-back-doors |
| The three exports share only the open-loans list; each format is rendered on its own, and PDF and JSON rendering stay where they are (t30) | earned-abstraction#evaluate-at-three |
| The CSV renderer is computation: open loans in, file text out, no collaborators; the route only fetches, renders and sends (t31) | compute-or-coordinate#logic-apart-from-collaborators |
| The route calls loans and export; export never imports loans (t32) | domain-first-packaging#no-sibling-domain-imports |
| Export's one public name is `renderOpenLoansCsv`, `export.renderOpenLoansCsv` repeating no word (t33) | domain-first-packaging#exports-extend-package-name |
| Quoting, the formula guard and date formatting stay unexported in export (t34) | intentionally-public#default-unexported |

### Behaviour around the change

| Decision | Decided by |
|----------|------------|
| A download that stops part way changes nothing; staff download again. Nothing is stored (t38) | the prompt: "Staff want to download a CSV file", a read that changes no loan |
| A borrowed time stored as an instant takes its date in UTC; a date stored without a time stays that date (t39) | utc-computation#utc-unless-one-zone-matters |
| The CSV adds no failure type of its own; a missing sign-in and a database error take the paths PDF and JSON take (t40) | failure-identity#give-failure-identity |
| Each CSV download logs one event with its outcome and row count; not a download count (t41) | dont-fly-blind#no-failure-signals, dont-fly-blind#vanity-metrics |
| No feature flag: CSV is a new format staff opt into (t37) | flag-your-changes#decide-what-needs-flag |
| Moving the query lands as its own structural change, before the CSV (t35) | many-more-much-smaller-steps#mixed-structural-behavioral |
| The structural change first adds tests pinning today's PDF and JSON output, then moves the query (t46) | owner |
| The CSV lands as one change that reverts without touching PDF or JSON (t36) | many-more-much-smaller-steps#shared-rollback-fate |
| The feature's reasoning is kept in this file's design sections (t42) | say-it-once#feature-reasoning-in-design-doc |
| The design and stories go in this one file, `open-loans-csv-export.md` (t49) | the session's pick, owner deferred (t48): names the feature |

### First-slice decisions

| Decision | Decided by |
|----------|------------|
| No slice 0: Express, Postgres and the container already run (t43) | thin-vertical-slice#needs-slice-zero |
| The CSV is one slice, not split (t44) | thin-vertical-slice#one-slice-not-split |

The structural story lands before slice 1, as tidy-or-change#plan-changeset-sequence
places a tidy changeset before the behavioural one.

### Shared contracts and collisions

- `loans.listOpen` is the one source of open loans; the PDF, JSON and
  CSV exports all read it.
- The two stories are serial: both change the open-loans export route.

---

# Stories

## Story 1: Keep the open-loans list in one place for every export

Structural. Moves the open-loans query out of the export controller
into `loans.listOpen`, with no change in behaviour, so the CSV story
reads the same loans as the PDF and JSON exports.

Out of scope: any change to what the PDF or JSON export returns; moving
PDF or JSON rendering out of the controller.

Acceptance:

- Tests, added before the move, pin the PDF export of open loans: its
  text for a set of loans holding one open loan and one returned loan.
- Tests, added before the move, pin the JSON export's body for the
  same loans.
- Those tests pass unchanged after the move.
- The controller's PDF and JSON code reads open loans only through
  `loans.listOpen`, and no code outside loans queries the loan tables
  for open loans.

Black-box: the PDF and JSON pinning tests, which the owner asked for
(t46).

Constraints:

- The move changes no test's assertion or setup
  (tidy-or-change#tests-pass-unmodified).

Notes:

- A PDF may carry a creation time; pin its extracted text, not its
  bytes.

## Story 2: Download open loans as a CSV to work on in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in a spreadsheet.

Out of scope: returned loans; filters; choosing columns; any change to
the PDF or JSON exports.

Acceptance:

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Ada Okafor"
  And book B "Notes from Underground"
  And loan L of B to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When a staff member downloads the open-loans export as CSV
  Then the file's first row is Member,Book,Borrowed date,Due date
  And the file has the row Ada Okafor,Notes from Underground,14/03/2026,28/03/2026

Scenario: a returned loan is not listed
  Given member M "Ada Okafor"
  And book B "Notes from Underground"
  And loan L of B to M, returned
  When a staff member downloads the open-loans export as CSV
  Then the file has no row holding "Notes from Underground"

Scenario: a request with no staff sign-in gets no loan data
  Given member M "Ada Okafor"
  And loan L to M, not returned
  When someone who is not signed in requests the open-loans export as CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Ada Okafor"

Scenario Outline: a name or title is written so the spreadsheet shows it whole
  Given member M <name>
  And book B <title>
  And loan L of B to M, not returned
  When a staff member downloads the open-loans export as CSV
  Then L's row starts with the cells <written>

  # <written> is the exact text in the file; \n stands for a line break
  Examples:
    | name               | title                   | written                                           |
    | "Ada Okafor"       | "Fika, Coffee and Cake" | Ada Okafor,"Fika, Coffee and Cake"                |
    | "Lindqvist, Anna"  | "Moomin Summer"         | "Lindqvist, Anna",Moomin Summer                   |
    | "Ada Okafor"       | "The "Real" Story"      | Ada Okafor,"The ""Real"" Story"                   |
    | "Ada Okafor"       | "Poems\nVolume 2"       | Ada Okafor,"Poems\nVolume 2"                      |
    | "Ada Okafor"       | "-30-"                  | Ada Okafor,'-30-                                  |
    | "=Ada"             | "Notes from Underground" | '=Ada,Notes from Underground                     |
    | "Ada Okafor"       | "+1 Ways to Win"        | Ada Okafor,'+1 Ways to Win                        |
    | "Ada Okafor"       | "@home"                 | Ada Okafor,'@home                                 |
    | "Ada Okafor"       | "=A, B"                 | Ada Okafor,"'=A, B"                               |

Scenario Outline: dates are written day first
  Given member M "Ada Okafor"
  And book B "Notes from Underground"
  And loan L of B to M, borrowed <borrowed>, due <due>, not returned
  When a staff member downloads the open-loans export as CSV
  Then L's row ends with <written>

  Examples:
    | borrowed         | due              | written               |
    | 5 January 2026   | 19 January 2026  | 05/01/2026,19/01/2026 |
    | 31 December 2026 | 14 January 2027  | 31/12/2026,14/01/2027 |
```

- The file starts with the UTF-8 byte-order mark.
- Every row, the header included, ends with CRLF.
- The response's content type is `text/csv; charset=utf-8`, and it is
  downloaded as `open-loans.csv`.
- The rows list the open loans in the order the JSON export lists them.
- Each CSV download writes one log event with its outcome and its row
  count.

Black-box: the download of the open loans as CSV, and the request with
no staff sign-in.

Constraints:

- The rows come from `loans.listOpen`, the source the PDF and JSON
  exports read, so the three list the same loans.
- If a loan's borrowed time is stored as an instant, its date is taken
  in UTC, never in the server's zone (utc-computation#utc-unless-one-zone-matters).
- Staff reach the CSV through the same route and the same sign-in check
  as the PDF and JSON exports.

Depends on: Keep the open-loans list in one place for every export.

---

# Dependencies

1. Keep the open-loans list in one place for every export (structural)
2. Download open loans as a CSV to work on in a spreadsheet (slice 1),
   after story 1.

The two run serially; they both change the open-loans export route.
