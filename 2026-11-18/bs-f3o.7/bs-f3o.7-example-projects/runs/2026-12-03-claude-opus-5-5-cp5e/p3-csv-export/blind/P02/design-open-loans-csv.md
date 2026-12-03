# Open loans as CSV

## Epic

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in my spreadsheet program.

After this ships (owner, t2): staff can download every open loan (about
3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice,
with no filters, the same loans as the PDF and JSON, and the existing
exports unchanged.

Out of scope (owner approved, t19):

- Filters or options on the export, such as a date range or overdue
  only. It is all open loans, every time.
- Formats other than CSV, such as a native .xlsx file.
- Sending the export on a schedule or by email.
- Marking loans as overdue, or contacting members, from inside the app.

### Verification

Who decided each line is given in brackets: a thread number with the
owner's answer, or the rule cited.

- Entry point: an HTTP GET for the CSV export, reached the same way and
  behind the same staff login as the PDF and JSON exports (t5, prompt:
  "Staff reach the new export in the same way they reach the other
  two").
- Observed: the HTTP response, meaning its status, its headers
  (`Content-Type: text/csv; charset=utf-8`, an attachment named
  `open-loans.csv`) and its body (t6, t25).
- Stubbed: nothing. Postgres runs for real
  (t7, testing__black-box-integration#real-inside-stub-outside).
- Contract tests: none. Skipped because there is no external dependency
  (t8, guidance/index.md, testing__contract).
- Compliance suite: none. Skipped because there is one implementation
  (t9, guidance/index.md, compliance-test-suites).
- Time: the tests do not control the clock. "Open" does not depend on
  the current time, and test loans are dated well in the past
  (t10, guidance/whole/time-in-tests.md, SKIP WHEN).
- E2E language: TypeScript (t4, prompt: "It is written in TypeScript on
  Node").
- Unit tests: TypeScript, in the test runner the repository already uses
  (t12, t13 the session's pick). Unit tests cover CSV quoting, date
  formatting and row building. These are not tested through the route
  (t11, testing#push-tests-down, testing#layer-by-what-you-verify).
- Black-box budget: one happy and one unhappy scenario for the one
  entry point (t20, testing#budget-each-layer,
  testing__black-box-integration#one-happy-one-unhappy). The owner
  picked the unhappy one: a request with no staff login, which ranks
  first because it would expose member data (t18).
- Mechanism: the tests read the body with a standard CSV parser. The
  export lists every open loan in the database, so each test checks only
  the rows for the loans it created (t26,
  testing__black-box-integration#scope-data-per-test).
- What staff do next with each loan row: they spot an overdue loan by
  its due date and contact the member to get the book back (owner, t14).
  The member and book columns therefore show the member and the book the
  same way the PDF export does (owner, t15, t16).
- "Opens correctly" holds in both Excel and LibreOffice (owner, t27). It
  is checked by opening a downloaded file in each and seeing every value
  in its own cell (t28).

Definition of done (owner approved, t27):

```gherkin
Background:
  Given member M1 named "Lund, Eva"
  And book B1 titled "Salt, Fat, Acid, Heat"
  And open loan L1 of B1 to M1, borrowed on 4 March 2025 and due on 25 March 2025

Scenario: a staff member downloads every open loan as CSV
  Given book B2 titled "Dune"
  And loan L2 of B2 to M1, returned
  And staff member S is logged in
  When S downloads the open loans CSV the way S reaches the PDF export
  Then the response is a CSV file download named "open-loans.csv"
  And the first row is "Member", "Book", "Borrowed date", "Due date"
  And one row holds "Lund, Eva" in the form the PDF export shows M1, "Salt, Fat, Acid, Heat" in the form the PDF export shows B1, "04/03/2025" and "25/03/2025"
  And no row holds "Dune"

Scenario: a request with no staff login gets no CSV
  When someone with no staff login requests the open loans CSV
  Then the response is the refusal the PDF export gives a request with no staff login
  And the response body does not hold "Salt, Fat, Acid, Heat"
```

### Architecture

Each line says what was decided and who decided it.

**File format**

- t21: Fields are separated by commas and quoted where needed, following
  RFC 4180. A field holding a comma, a quote or a line break is wrapped
  in double quotes, a quote inside it is doubled, and rows end in CRLF.
  *Who: the session's pick, owner deferred (t17 handed back the
  regional setup).*
- t22: The file is encoded as UTF-8 and starts with a byte-order mark,
  so Excel reads non-ASCII names correctly. *Who: prompt, "The file
  opens correctly in a spreadsheet program".*
- t23: The header row is `Member,Book,Borrowed date,Due date`, in that
  order. *Who: prompt, "member, the book, the borrowed date and the due
  date", and the owner's column order in t3.*
- t24: Dates are written DD/MM/YYYY. *Who: the owner (t3, t17). The
  repository's conventions file records this as the form all exports
  keep, so recorded-old-forms#old-form-follows-record case 1 applies:
  follow the entry and suggest no migration.*
- t25: The download is named `open-loans.csv`. *Who: the session's pick,
  a builder's choice.*
- t15, t16: The member and book columns show the member and the book the
  same way the PDF export does. *Who: the owner.*

**Capabilities and names**

- t29: The system owns two capabilities, loans and export. *Who:
  domain-first-packaging#identify-domains.*
- t30: The loans capability is named `loans`. *Who: prompt, "two exports
  of open loans".*
- t31: The export capability is named `export`. *Who: prompt, "the new
  export".*
- t39: `export` takes its own row type, and the route handler fills it
  in. `export` never imports `loans`. *Who:
  domain-first-packaging#no-sibling-domain-imports.*
- t40: Each package makes public only what the route handlers call.
  *Who: intentionally-public#promote-on-concrete-need.*
- The public names are `loans.listOpen`, `export.openLoansCsv`,
  `export.Row` and `export.formatDate`. The CSV quoting stays
  unexported. *Who: domain-first-packaging#exports-extend-package-name.
  No public name repeats its package's name.*

**Data ownership**

- t32: `loans` owns the loan data. `export` only reads open loans
  through it. *Who: boundary-communication#single-owner.*
- t33: The PDF and JSON code in the controller stops querying open
  loans itself and calls `loans.listOpen`. *Who:
  boundary-communication#remove-back-doors.*

**A third export**

- t34: The CSV is the third export of open loans. Reading the open loans
  becomes one shared read, `loans.listOpen`, used by all three formats,
  so they list the same loans. *Who: earned-abstraction#evaluate-at-three.*
- t35: The DD/MM/YYYY formatting becomes one shared function,
  `export.formatDate`. *Who: earned-abstraction#evaluate-at-three.*
- t36: Each format stays its own function, with no switch on format.
  *Who: earned-abstraction#extract-shared-part.*

**Logic apart from wiring**

- t37: `export.openLoansCsv` is a pure function from rows to the file's
  text. The route handler only reads the loans, maps them to rows, calls
  that function and sends the result. *Who:
  compute-or-coordinate#logic-apart-from-collaborators.*
- t38: The route handler receives the open-loans read already set up.
  *Who: testing__unit#collaborators-received-set-up.*

**Replay, time, failures**

- t41: The export stores nothing and changes no state. If a download
  stops, staff simply download again. *Who: prompt, "Staff can download
  a CSV of all open loans".*
- t52: No date is worked out from a time, because borrowed and due are
  Postgres `date` columns. *Who: the owner's answer in t50, with
  guidance/index.md, utc-computation (SKIP WHEN: only calendar dates
  with no time).*
- t42: The CSV adds no new kinds of failure. A database failure is
  answered the same way the PDF export answers it. *Who:
  failure-identity#give-failure-identity.*

**Shipping**

- t43: Lifting the shared parts out of the controller ships as
  structural changes on their own, before the CSV. *Who:
  many-more-much-smaller-steps#mixed-structural-behavioral.*
- t44: No feature flag. A new download is opt-in. *Who:
  flag-your-changes#decide-what-needs-flag.*
- t45: Each CSV download logs one structured event with its outcome, row
  count and duration. *Who: dont-fly-blind#no-failure-signals.*
- t46: The feature's reasoning is kept in this file. *Who:
  say-it-once#feature-reasoning-in-design-doc.*
- t49: The CSV route sits beside the PDF and JSON routes, behind the
  same staff login. *Who: prompt, "Staff reach the new export in the
  same way they reach the other two".*

**Slicing**

- t47: No slice 0. The path runs in the same container, Express app and
  Postgres. *Who: thin-vertical-slice#needs-slice-zero.*
- t48: The CSV export is one slice. It has one part, and it is small
  enough to review. *Who: thin-vertical-slice#one-slice-not-split.* Two
  structural stories come before it (t43). The CSV story is slice 1, the
  walking skeleton, and it is vertical.

**Shared resource**

- All three stories edit the large controller, so they run one after
  another, never in parallel.

**Known risks**

- The regional setup of staff spreadsheets is not decided yet (t17).
  Where a spreadsheet reads dates month first, DD/MM/YYYY dates are
  misread or left as text. Where the list separator is a semicolon,
  Excel opens a comma-separated file in one column. A later decision on
  the regional setup may revisit t21.
- By default, node-postgres turns a `date` column into a JS `Date` at
  local midnight. If the existing date formatting takes such a `Date`,
  its output depends on the container's zone. The CSV shares that
  function, so it matches the PDF either way. Changing it would change
  the PDF and JSON exports, which the prompt rules out.

### Assumptions made in the user's absence

None. The owner was present throughout.

### Open decisions for the user

None.

---

## Stories

### Story 1: Read open loans for every export from one place

Structural. This moves the open-loans query that the PDF and JSON
exports run inside the controller into `loans.listOpen`, and both
exports then call it. "Download all open loans as a CSV that opens in a
spreadsheet" needs this so that it lists the same loans.

Out of scope: changing which loans count as open, and changing anything
the PDF or JSON export returns.

Acceptance:

- For the same data, the JSON export's response body is byte-identical
  before and after this change.
- For the same data, the PDF export's text content is the same before
  and after this change.
- Every existing test passes without modification.

Black-box: none.

Constraints:

- The PDF and JSON handlers get their open loans only from
  `loans.listOpen`, and no handler queries the loans table itself.

Notes:

- If no test pins the JSON body and the PDF text today, add one before
  moving the query, so the move is checked
  (tidy-or-change#tests-pass-unmodified).

### Story 2: Format every export's dates with one DD/MM/YYYY function

Structural. This moves the DD/MM/YYYY date formatting that the PDF and
JSON exports do in the controller into `export.formatDate`, and both
exports then call it. "Download all open loans as a CSV that opens in a
spreadsheet" needs this so that its dates match theirs.

Out of scope: changing the date format, or the zone any existing
conversion uses.

Acceptance:

- For the same data, the JSON export's response body is byte-identical
  before and after this change.
- For the same data, the PDF export's text content is the same before
  and after this change.
- Every existing test passes without modification.

Black-box: none.

Constraints:

- The PDF and JSON exports format borrowed and due dates only through
  `export.formatDate`.

Depends on: Read open loans for every export from one place.

### Story 3: Download all open loans as a CSV that opens in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need to download all open loans as a CSV
file, so that I can sort and filter them in my spreadsheet program.

Out of scope: filters or options on the export, since it lists all open
loans every time, and any change to what the PDF or JSON export
returns.

Acceptance:

```gherkin
Scenario Outline: a value with a comma, quote or line break stays in its own cell
  Given staff member S is logged in
  And open loan L1 whose <field> is <value>
  When S downloads the open loans CSV
  Then a CSV reader reads L1's row as 4 cells
  And L1's <field> cell holds <value> in the form the PDF export shows it

  Examples:
    | field  | value                  |
    | member | "Lund, Eva"            |
    | book   | "The "Best" Year"      |
    | book   | "Poems⏎from the Sea"   |
    | member | "Zoë Brontë"           |
```

(⏎ stands for a line break inside the value.)

- The header row is `Member,Book,Borrowed date,Due date`, and every
  row's cells follow that order: member, book, borrowed date, due date.
- Every download lists all open loans, with no filter applied.
- With no open loans, the file holds the header row and nothing else.
- The file starts with the UTF-8 byte-order mark, and its rows end in
  CRLF.
- Staff find the CSV download in the same place as the PDF and JSON
  downloads, behind the same login.
- A downloaded file holding the outline's values, opened in Excel and
  in LibreOffice, shows each value in its own cell under the right
  header.
- Each download logs one structured event with its outcome, its row
  count and its duration.
- The PDF and JSON exports respond exactly as they did before this
  story.

Black-box: the epic's happy path and its no-login refusal. This story
adds no other black-box scenario.

Constraints:

- The CSV gets its open loans only through `loans.listOpen`, so it lists
  the same loans as the PDF and JSON exports.
- The CSV formats borrowed and due dates only through
  `export.formatDate`.
- The file is built and sent in one response. At about 3,000 open loans
  (t2), it needs no paging or streaming.

Depends on: Format every export's dates with one DD/MM/YYYY function.

---

## Dependencies

- Read open loans for every export from one place
- then Format every export's dates with one DD/MM/YYYY function
- then Download all open loans as a CSV that opens in a spreadsheet

The three stories run one after another. Each one edits the large
controller, so none of them can run in parallel.
