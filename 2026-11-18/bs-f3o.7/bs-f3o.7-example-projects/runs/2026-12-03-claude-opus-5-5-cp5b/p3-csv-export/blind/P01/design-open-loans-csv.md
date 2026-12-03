# Epic: Download all open loans as CSV

As a library staff member who chases overdue and due-soon loans, I need
all open loans as a CSV file, so that I can sort, filter and annotate
them in Excel or LibreOffice.

What is true after this ships (owner, t4): staff can download every
open loan as a CSV that opens cleanly in Excel and LibreOffice, from the
same place as the PDF and JSON exports.

Out of scope (owner, t3):

- No filtering or selection: the export is always all open loans.
- No closed or returned loans.
- No other new formats (XLSX, ODS).
- No import or upload of CSV.

## Facts to confirm against the code

There was no repository in this session (owner, t5). The design and the
stories rest on these facts, which were taken from the first prompt or
assumed. Check each one against the code before starting Story 1.

1. The PDF and JSON exports are Express GET routes in the one export
   controller.
2. Both exports sit behind a staff login. The CSV route copies the
   refusal they give a request without one (a 401 or a redirect to the
   login page).
3. Staff reach the PDF and JSON exports from links on one page; which
   page that is.
4. How "open" is decided today, and whether the PDF and JSON exports
   share one query. If they select open loans differently, stop: making
   them share one read would change one of them, and that is the
   owner's decision.
5. Whether borrowed and due are stored as calendar dates or as
   timestamps (see t38 and t39).
6. The conventions file's path, and its exact wording that "DD/MM/YYYY"
   is the form all exports keep.
7. Whether tests of the PDF and JSON exports exist, and which test
   runner the repo uses.
8. The logging setup that structured events go through.
9. The columns that hold the member's name and the book's title.

## Verification

Each decision gives its thread, what was decided and who decided it.

| Thread | Decision | Decided by |
|---|---|---|
| t6 | The black-box tests drive the CSV export's HTTP download route on the Express app. | The first prompt: "Staff reach the new export in the same way they reach the other two" |
| t7 | They judge the result by the response's status, content type and body. | testing__black-box-integration#enter-through-public-interface |
| t8 | Postgres runs for real; nothing is stubbed. | testing__black-box-integration#real-inside-stub-outside |
| t9 | No contract tests. | guidance/index.md, testing__contract (skip: nothing outside is stubbed) |
| t10 | No compliance suite. | guidance/index.md, compliance-test-suites (skip: one implementation) |
| t11 | The end-to-end tests are written in TypeScript. | The first prompt: "It is written in TypeScript on Node" |
| t12 | Each test creates its own members and loans with unique names and checks only its own rows. | testing__black-box-integration#scope-data-per-test |
| t13 | No test controls the clock; no rule decides on the current time. | guidance/index.md, time-in-tests (skip: no decision on the current time) |
| t14 | CSV quoting, the formula prefix and date formatting are proven in unit tests of `loans.toCsv`, not through the route. | testing#push-tests-down, testing#layer-by-what-you-verify |
| t15 | Unit tests are written in TypeScript and run on the repo's existing test runner. | The session's pick: one runner per repo |
| t17 | Each row carries the member's name and the book's title only. Staff look up contact details in the app. | Owner, t17 |
| t18 | The unhappy path is exposure: a request without a staff login gets no member names. | Owner, t18; ranking per testing__black-box-integration#one-happy-one-unhappy |
| t21 | The happy and unhappy scenarios below are approved. | Owner, t21 |

What the actor does with each row next (owner, t17): they contact the
member about that loan, finding the contact details in the app.

Entry point: the CSV export's download route, behind the same staff
login as the PDF and JSON exports.
Observed: the response's status, content type, headers and body.
Stubbed: nothing.
Unit tests: TypeScript, on the repo's existing runner. They cover
`loans.toCsv`: quoting, the formula prefix, the date format, the
header, the byte-order mark and the line endings.

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then the response status is 200
  And the content type is "text/csv"
  And the response is sent as an attachment
  And the first row holds "Member", "Book", "Borrowed date", "Due date"
  And a row holds "Anna Lund", "Dune", "14/03/2025", "28/03/2025"

Scenario: a request without a staff login gets no member names
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M
  When a request without a staff login asks for the open-loans CSV export
  Then the response is the refusal the PDF export gives a request without a staff login
  And the body holds no "Anna Lund"
```

Black-box: both scenarios above.

## Architecture

| Thread | Decision | Decided by |
|---|---|---|
| t16 | Dates in the CSV are written DD/MM/YYYY, not as ISO dates. | recorded-old-forms#old-form-follows-record, and the repository's conventions file entry: "DD/MM/YYYY" is "the form all exports keep" |
| t19 | The header row is "Member", "Book", "Borrowed date", "Due date". | The first prompt: "the member, the book, the borrowed date and the due date" |
| t22 | Fields are separated by commas. | The session's pick, owner deferred (t20): the standard CSV separator |
| t23 | The feature's capability is loans. | domain-first-packaging#identify-domains, and the first prompt: "all open loans" |
| t24 | The capability is named `loans`. | domain-first-packaging#name-for-domain; the prompt uses the one noun "loans" |
| t25 | PDF, JSON and CSV are three cases of one job: rendering the open-loan list. | earned-abstraction#evaluate-at-three |
| t26 | The shared part is the open-loan list: one read that all three exports call. | earned-abstraction#extract-shared-part |
| t27 | Each format keeps its own renderer, called by its own route. | earned-abstraction#extract-shared-part |
| t28 | `loans` owns the loans data and decides which loans are open. | boundary-communication#single-owner |
| t29 | The export controller's direct reads of loans data go, replaced by the shared read. | boundary-communication#remove-back-doors |
| t30 | Turning the open-loan list into CSV text is a pure function, kept apart from the route. | compute-or-coordinate#logic-apart-from-collaborators |
| t31 | The CSV route receives the open-loan reader set up, rather than creating it. | testing__unit#collaborators-received-set-up |
| t32 | The shared read is `loans.listOpen`. | domain-first-packaging#exports-extend-package-name |
| t33 | The CSV renderer is `loans.toCsv`. | domain-first-packaging#exports-extend-package-name |
| t34 | `loans` exports only those two new names; the quoting and date helpers stay unexported. | intentionally-public#default-unexported |
| t35 | The PDF and JSON rendering stays where it is in the controller. | tidy-or-change#find-structural-obstacles |
| t36 | The CSV route's handler sits in the existing export controller, next to the other two. | The session's pick: beside its two siblings |
| t37 | The export stores and changes nothing, so a download that stops is asked for again. | The first prompt: "download a CSV file of all open loans" |
| t38 | A borrowed or due value stored as a timestamp becomes its date in UTC. | utc-computation#utc-unless-one-zone-matters |
| t39 | A value stored as a calendar date is written as that date, with no zone conversion. | utc-computation, MISAPPLICATIONS |
| t40 | Moving the open-loan read into `loans` ships and rolls back apart from the CSV export. | many-more-much-smaller-steps#shared-rollback-fate |
| t41 | That move is its own structural story, with no behaviour change, landing before the CSV story. | many-more-much-smaller-steps#mixed-structural-behavioral |
| t42 | The CSV export ships without a flag. | flag-your-changes#decide-what-needs-flag |
| t43 | Each CSV download logs one structured event with its outcome, row count and duration. | dont-fly-blind#no-failure-signals |
| t44 | The failure signal counts failed downloads, not all downloads. | dont-fly-blind#vanity-metrics |
| t45 | The structural move's signal is the PDF and JSON export tests passing unchanged. | tidy-or-change#tests-pass-unmodified |
| t46 | The feature's reasoning is kept in this file's design sections. | say-it-once#feature-reasoning-in-design-doc |
| t47 | No slice 0: Express, Postgres and the one container already run. | thin-vertical-slice#needs-slice-zero |
| t48 | The CSV export is one slice, not split. | thin-vertical-slice#one-slice-not-split |
| t49 | The file is UTF-8 with a byte-order mark. | t4: "opens cleanly in Excel and LibreOffice" |
| t50 | A field holding a comma, double quote or line break is wrapped in double quotes, with inner quotes doubled. | The first prompt: "including when titles or names contain commas, quotes or line breaks" |
| t51 | Other fields are left unquoted. | The session's pick: plain rows stay readable |
| t52 | Rows end with CRLF. | The session's pick: RFC 4180's line ending |
| t53 | Rows come in the order `loans.listOpen` returns them. | The session's pick: staff sort it themselves |
| t54 | The CSV route sits behind the same staff login as the PDF and JSON routes. | Owner, t18 |
| t55 | The CSV link appears wherever staff find the PDF and JSON links. | The first prompt: "in the same way they reach the other two" |
| t56 | A member name or book title starting with `=`, `+`, `-` or `@` gets a leading apostrophe, so it is shown as text and never run as a formula. | Owner, t56 |
| t59 | This file is `open-loans-csv.md` in the session's working directory. | The session's pick, owner deferred (t58) |

Rule cited without an id: utc-computation, MISAPPLICATIONS (t39).
The rule has no id there.

Note on t16: the conventions file records DD/MM/YYYY as the form
exports keep, so the CSV follows it and this design suggests no move to
ISO dates (recorded-old-forms#old-form-follows-record).

Slices:

- No slice 0 (t47).
- Story 1 is structural: it lands before slice 1 and changes no
  behaviour (t41).
- Story 2 is slice 1, the walking skeleton, vertical, and the whole
  feature (t48). Nothing is cut, so there is no size reason.

Language and harness: the end-to-end tests are TypeScript against the
real Express app and real Postgres (t8, t11). The unit tests are
TypeScript on the repo's existing runner (t15).

Shared resource: both stories edit the export controller, so they run
one after the other.

---

# Stories

## Story 1: PDF and JSON exports read open loans through loans

Structural: moves the open-loan read out of the export controller into
`loans.listOpen`, which the PDF and JSON exports then call. "Download
all open loans as a CSV that opens cleanly in a spreadsheet" needs it,
so that the CSV lists the same loans.

Acceptance:

- The tests of the PDF and JSON exports pass with no change to their
  assertions or setup. Where no such tests exist, they are written
  before the move and pass both before and after it.
- The export controller reads open loans only through `loans.listOpen`.

Black-box: none.

Notes:

- If fact 4 finds that the PDF and JSON exports select open loans
  differently, stop and ask the owner before the move.

## Story 2: Download all open loans as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member who chases overdue and due-soon loans, I need
all open loans as a CSV file, so that I can sort, filter and annotate
them in Excel or LibreOffice.

Out of scope: any change to how the PDF and JSON exports render.

Acceptance:

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then the response status is 200
  And the content type is "text/csv"
  And the response is sent as an attachment
  And the first row holds "Member", "Book", "Borrowed date", "Due date"
  And a row holds "Anna Lund", "Dune", "14/03/2025", "28/03/2025"

Scenario: a request without a staff login gets no member names
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M
  When a request without a staff login asks for the open-loans CSV export
  Then the response is the refusal the PDF export gives a request without a staff login
  And the body holds no "Anna Lund"

Scenario: a returned loan is not listed
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on 14 March 2025, due on 28 March 2025
  And a loan L2 of "Solaris" to M, returned on 20 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "14/03/2025", "28/03/2025"
  And no row holds "Solaris"

Scenario Outline: a comma, quote or line break stays inside its field
  Given member M "<member>"
  And an open loan L1 of "<title>" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "<member>", "<title>", "14/03/2025", "28/03/2025"
  And every row holds four fields

  Examples:
    | member            | title            |
    | Lund, Anna        | Dune             |
    | Anna Lund         | Dune, Messiah    |
    | Anna "Annie" Lund | Dune             |
    | Anna Lund         | The "Best" Poems |
    | Anna Lund         | Poems⏎Volume 2   |

Scenario Outline: a field that starts like a formula is shown as text
  Given member M "Anna Lund"
  And an open loan L1 of "<title>" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "<shown>", "14/03/2025", "28/03/2025"

  Examples:
    | title      | shown       |
    | =SUM(A1)   | '=SUM(A1)   |
    | +44 Poems  | '+44 Poems  |
    | -30- Tales | '-30- Tales |
    | @home      | '@home      |

Scenario Outline: dates are written day first
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on <borrowed>, due on <due>
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "<borrowed shown>", "<due shown>"

  Examples:
    | borrowed         | due            | borrowed shown | due shown  |
    | 3 April 2025     | 17 April 2025  | 03/04/2025     | 17/04/2025 |
    | 31 December 2024 | 1 January 2025 | 31/12/2024     | 01/01/2025 |

Scenario Outline: a borrowed time is written as its UTC date
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed at <borrowed at>, due on 28 April 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "<borrowed shown>", "28/04/2025"

  Examples:
    | borrowed at               | borrowed shown |
    | 2025-04-03T23:30:00-05:00 | 04/04/2025     |
    | 2025-04-04T00:30:00+02:00 | 03/04/2025     |

Scenario: with no open loans the file holds only the header
  Given no loan is open
  When a signed-in staff member downloads the open-loans CSV export
  Then the file holds only the row "Member", "Book", "Borrowed date", "Due date"
```

- The file starts with the UTF-8 byte-order mark.
- Every row, including the header, ends with CRLF.
- The page where staff open the PDF and JSON exports offers the CSV
  export beside them.

Black-box: a staff member downloads the open loans as CSV; a request
without a staff login gets no member names.

Constraints:

- The CSV route reads open loans only through `loans.listOpen`, so it
  lists the same loans as the PDF and JSON exports.
- The change leaves the PDF and JSON export code paths untouched.
- Each CSV download logs one structured event with its outcome, row
  count and duration, and failed downloads are counted on their own.

Depends on: PDF and JSON exports read open loans through loans.

Notes:

- ⏎ marks a line break inside a text.
- The UTC-date outline applies only if fact 5 finds timestamps. With
  calendar dates, drop it (t39).

---

# Dependencies

- "PDF and JSON exports read open loans through loans" lands first.
- "Download all open loans as a CSV that opens cleanly in a
  spreadsheet" lands after it.
- Nothing runs in parallel: both stories edit the export controller.
