# Open loans as a CSV that staff work in a spreadsheet

Design and stories for the open-loans CSV export. Each design choice says
what was decided and who decided it: the owner's answer (by thread
number), the owner's request (quoted), a strategy step
(`<strategy>#<id>`), or the session's pick.

## Epic

As a library staff member, I need all open loans as a CSV file, so that
I can work them in a spreadsheet.

- The capability, from the owner's request: "Staff want to download a
  CSV file of all open loans."
- The outcome, from the owner's answer at t2: "Staff work the loans in
  a spreadsheet; they open it in Excel and LibreOffice."
- The role, from the owner's answer at t3: "library staff member".
  Anyone on staff who can reach the PDF and JSON exports can reach this
  one.

**What is true after shipping (owner, t4):** Staff can download all
~3,000 open loans as a CSV (member, book, borrowed date, due date, in
that order) that opens cleanly in Excel and LibreOffice, while the PDF
and JSON exports are unchanged.

### Out of scope (owner, after the Goal phase: "keep all four")

- Filters, date ranges or column choices. It is always all open loans,
  every time, with the four columns.
- Returned or historical loans.
- Scheduled or emailed exports. The file is only downloaded on request.
- Importing loans from a CSV.

### Assumptions (t1: the owner left this to the session)

- A loan is open when no return has been recorded for it. The owner
  could not show the code and asked the session to say what it
  assumes. "No return recorded" is the only definition that matches
  "loans still out" without adding a date rule. The CSV takes this
  definition from the same selection the PDF and JSON exports use (see
  t33 and t35), so it cannot drift from them, whatever the code's exact
  definition turns out to be.

### Open decisions for the user

- **Which date setting staff's Excel and LibreOffice use (t57).** The
  owner: "Which locale staff's spreadsheets use isn't decided yet."
  - If the spreadsheets read the day first, `14/03/2026` opens as a
    real date and sorting by due date works (t21).
  - If they read the month first, such dates open as text or with day
    and month swapped, and sorting by due date breaks.
  - The format stays DD/MM/YYYY either way (owner, t57).
  - Stories affected: none. This only decides how well t21's "sort by
    due date" works for staff.

### Verification

| Item | Decision | Decided by |
|------|----------|------------|
| Entry point | `GET /staff/loans/open.csv`, signed in as staff | t5, from "Staff reach the new export in the same way they reach the other two"; URL from the owner, t17 |
| What is observed | The HTTP response's status, headers and body | t6, testing__black-box-integration#enter-through-public-interface |
| What is stubbed | Nothing; the app and its Postgres run for real | t7, testing__black-box-integration#real-inside-stub-outside |
| Contract tests | None | t8, guidance/index.md, testing__contract (skip: no dependency outside the team's control) |
| Compliance suite | None | t9, guidance/index.md, compliance-test-suites (skip: one implementation, no stateful fake) |
| Test data | Tests create members, books, loans and returns through the app's own endpoints, and sign in through its staff sign-in | Owner, t18 |
| Data scope | Each black-box test checks only the loans it created and assumes no empty database | t13, testing__black-box-integration#scope-data-per-test |
| E2E test language | TypeScript | t10, from "It is written in TypeScript on Node" |
| Unit test language and harness | TypeScript, in the repo's existing test runner | t11, the session's pick: one runner per repo |
| Proven in unit tests, not through the entry point | CSV quoting, the `'` prefix, date formatting, the header row, the empty file | t12, testing#push-tests-down, testing#layer-by-what-you-verify |
| The black-box pair | One happy and one unhappy scenario for the one boundary | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| Unhappy pick | A request without staff access gets the file, which exposes member names. This ranks above a title that shifts columns, which is a wrong result | Owner, t20 (a) |
| What staff do with each loan row next | Sort by due date and contact the member about overdue books | Owner, t21 |
| Time | No rule depends on the current time, so the tests need no clock; test data use fixed dates | No rule about time in the request |

The happy path was approved by the owner at t22.

```gherkin
Scenario: a library staff member downloads the open loans as CSV
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And book B2 "Small Gods"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  And loan L2 of B2 to M, borrowed 01/03/2026, returned 10/03/2026
  When a library staff member downloads the open-loans CSV
  Then the response is a download of type text/csv
  And its first line is "Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)"
  And it has the line "Eva Lund,The Long Winter,14/03/2026,28/03/2026"
  And no line holds "Small Gods"

Scenario: a request without a staff sign-in gets no loans
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When someone not signed in as staff requests /staff/loans/open.csv
  Then the response is the refusal /staff/loans/open.pdf gives a request not signed in as staff
  And the body holds no "Eva Lund"
```

Black-box: both scenarios above.

### Architecture

#### Capabilities and names

- **t23:** The loans capability owns lending, returns, and which loans
  are open. Decided by: domain-first-packaging#identify-domains.
- **t24:** It is named `loans`. Decided by: the request's noun, "all
  open loans".
- **t25:** The exports capability owns turning open loans into the
  files staff download. Decided by:
  domain-first-packaging#identify-domains.
- **t26:** It is named `exports`. Decided by: the request's noun, "two
  exports of open loans".
- **t27:** `exports` declares the shape it renders, `exports.OpenLoan`,
  and never imports `loans`. TypeScript's structural typing lets the
  handler pass `loans.Open` values without mapping them. Decided by:
  domain-first-packaging#no-sibling-domain-imports.
- **t28:** The renderer is `exports.openLoansCsv`. The shared selection
  is `loans.listOpen`, which returns `loans.Open`. No export name
  repeats a word of its package name. Decided by:
  domain-first-packaging#exports-extend-package-name.

#### Computation and coordination

- **t29:** The CSV handler only coordinates: it gets the open loans,
  hands them to `exports.openLoansCsv`, and sends the file.
  `exports.openLoansCsv` is pure computation. Decided by:
  compute-or-coordinate#logic-apart-from-collaborators.
- **t30:** The CSV handler receives the open-loans lister ready to use
  rather than building it. Decided by:
  testing__unit#collaborators-received-set-up.
- **t31:** The CSV handler sits in the existing controller beside the
  PDF and JSON handlers. Moving those handlers is not needed for this
  goal. Decided by: tidy-or-change#behavioral-minimal-structure.

#### Shared data

- **t32:** `loans` is the one owner of loan data and of which loans are
  open. Decided by: boundary-communication#single-owner.
- **t33:** The PDF and JSON handlers stop selecting open loans
  themselves and call `loans.listOpen`. Decided by:
  boundary-communication#remove-back-doors, and the owner's t1: "make
  sure the CSV reuses the same definition the other two use".

#### The third export

- **t34:** The CSV makes three open-loans exports. What all three share
  is only the selection of open loans; the rendering varies by format.
  Decided by: earned-abstraction#evaluate-at-three.
- **t35:** The selection is extracted once, as `loans.listOpen`, and
  each format keeps its own renderer. No general "export pipeline" is
  built. Decided by: earned-abstraction#extract-shared-part.
- **t36:** The extraction is its own structural change and lands before
  the CSV. Decided by:
  many-more-much-smaller-steps#mixed-structural-behavioral.
- **t56:** No tests check what the PDF and JSON exports return today.
  The extraction story therefore first adds tests that pin each
  export's current output, and then moves the code. Decided by: owner,
  t56 (b); tidy-or-change#tests-pass-unmodified.
- **t60:** The pinning tests check the JSON body exactly, and check the
  PDF by its status, content type and the text it shows. Decided by:
  the session's pick: PDF bytes include creation times.

#### Replay

- **t43:** The download stores nothing and changes nothing. A download
  that is cut off is simply requested again. Decided by:
  tenets/design-for-replay.md, Relying on another system (case 1: the
  tool keeps nothing between runs and only produces output).
- The rule has no id for that section.
- The feature touches no system it does not own, so there is no
  acknowledgement, no copy question, and no losses to accept.

#### Clock, zone and dates

- **t45:** A borrowed or due value kept as a timestamp is turned into
  its date in UTC. The request names no result read against one
  place's clock. Decided by: utc-computation#utc-unless-one-zone-matters.
- **t44:** A borrowed or due value kept as a calendar date is written as
  that date, never turned into midnight UTC. Decided by:
  utc-computation.md, MISAPPLICATIONS ("A date with no time is not an
  instant and stays a date").
- The rule has no id for that entry.
- **t14:** Dates are written DD/MM/YYYY. Decided by:
  recorded-old-forms#old-form-follows-record (the conventions file
  records "DD/MM/YYYY" as the form all exports keep). The owner also
  decided at t57: "keep the conventions file's format (DD/MM/YYYY) for
  exports, with no CSV exception".

#### Shipping, flags and signals

- **t37:** The extraction and the CSV ship and roll back separately.
  Decided by: many-more-much-smaller-steps#shared-rollback-fate.
- **t38:** No flag. A new route and a new link are opt-in. Decided by:
  flag-your-changes#decide-what-needs-flag.
- **t39:** Each CSV download logs one structured event with its row
  count and outcome. Before release, the black-box pair and the unit
  tests are the signal. Decided by: dont-fly-blind#no-failure-signals.
- The extraction's signal is the pinning tests (t56), passing unchanged
  after the move. Decided by: dont-fly-blind#no-failure-signals.

#### What each package makes public

- **t40:** `exports` makes public only `openLoansCsv` and `OpenLoan`.
  Quoting, the `'` prefix and date formatting stay private, and unit
  tests reach them through `openLoansCsv`. Decided by:
  intentionally-public#default-unexported.
- **t41:** `loans` newly makes `listOpen` and `Open` public, for the
  three export handlers. Decided by:
  intentionally-public#promote-on-concrete-need.

#### Where the reasoning lives

- **t42:** The feature's reasoning is kept in this file. Decided by:
  say-it-once#feature-reasoning-in-design-doc.
- **File name and place:** `docs/open-loans-csv.md`. Decided by: the
  session's pick, owner deferred (t62). It is named for the feature,
  and `docs/` keeps it out of the source tree.

#### Access and how staff reach the export

- **t48:** The CSV route sits behind the same staff sign-in as the PDF
  and JSON routes. Decided by: owner, t19 ("Both exports need a staff
  sign-in, and anyone not signed in as staff is refused") and t3.
- **t49:** The "Open loans" page in the staff area links
  `/staff/loans/open.csv` beside `/staff/loans/open.pdf` and
  `/staff/loans/open.json`. Decided by: owner, t17.

#### The file's content and format

- **t15, t59:** The member column holds the member's name only, and
  the book column holds the book's title. Decided by: the request ("Some
  book titles and member names contain commas"), and the owner at t59
  ("Name only").
- **t16:** The header row is
  `Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)`, with the columns
  in that order. Decided by: the request ("Dates in the file are clear
  to staff reading it") and the owner's column order at t4.
- **t50:** A field holding a comma, quote or line break is wrapped in
  double quotes, with each quote inside it doubled. Other fields are
  not quoted, so plain rows stay readable. Decided by: the request
  ("including when titles or names contain commas, quotes or line
  breaks").
- **t58:** A name or title starting with `=`, `+`, `-` or `@` gets a
  `'` in front, so a spreadsheet opens it as text and never runs it as
  a formula. Decided by: owner, t58 (a).
- **t51:** Lines end in CRLF. Decided by: the session's pick: the CSV
  standard's line ending.
- **t52:** The file is UTF-8 with a byte-order mark. Without the mark,
  Excel garbles non-ASCII names. Decided by: the owner's t2 ("they open
  it in Excel and LibreOffice").
- **t53:** The download is an attachment named `open-loans.csv`.
  Decided by: the session's pick: says what it holds.
- **t54:** With no open loans, the file is the header row alone.
  Decided by: the request ("The file has a header row, then one row per
  loan").
- **t55:** Rows follow the PDF's order. Decided by: the session's pick:
  matches what staff already see.

#### Slicing

- **t46:** No slice 0. The CSV is a new route in the existing Express
  app, over the existing Postgres. Decided by:
  thin-vertical-slice#needs-slice-zero.
- **t47:** The CSV is one vertical slice (Story 2), with no cut. It is
  one part and small enough to review. The structural extraction
  (Story 1) lands before it. Decided by:
  thin-vertical-slice#one-slice-not-split.

## Stories

### Story 1: Select open loans in one place for every export

**Structural.** This story moves the selection of open loans out of
the export controller into `loans.listOpen`. The PDF and JSON exports
behave exactly as before. Story 2 needs the move.

Acceptance:
- A commit before the move adds tests for `/staff/loans/open.pdf` and
  `/staff/loans/open.json`. They use loans the tests create: two open
  loans and one returned loan. They pin the JSON body exactly, and the
  PDF's status, content type and the text it shows.
- Those tests pass unchanged after the move.
- The PDF and JSON handlers get their open loans from `loans.listOpen`,
  and no other code in the controller selects open loans.

Black-box: the pinning tests, one per export.

Constraints:
- Each export keeps its current order of loans.

### Story 2: Download all open loans as a CSV that opens cleanly in a spreadsheet

**Slice 1, the walking skeleton.**

As a library staff member, I need all open loans as a CSV file, so that
I can work them in a spreadsheet.

Out of scope: any change to what the PDF or JSON exports return.

Acceptance: the epic's two scenarios, and:

```gherkin
Scenario Outline: a name or title opens in a spreadsheet as the text that was stored
  Given member M "<member>"
  And book B1 "<title>"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When a library staff member downloads the open-loans CSV
  Then the file has the row "<row>"

  Examples:
    | member     | title            | row                                                  |
    | Lund, Eva  | The Long Winter  | "Lund, Eva",The Long Winter,14/03/2026,28/03/2026    |
    | Eva Lund   | The "Real" Story | Eva Lund,"The ""Real"" Story",14/03/2026,28/03/2026  |
    | Eva Lund   | Winter\nTales    | Eva Lund,"Winter\nTales",14/03/2026,28/03/2026       |
    | =Eva Lund  | The Long Winter  | '=Eva Lund,The Long Winter,14/03/2026,28/03/2026     |
    | Eva Lund   | +1 Recipes       | Eva Lund,'+1 Recipes,14/03/2026,28/03/2026           |
    | Eva Lund   | -ism             | Eva Lund,'-ism,14/03/2026,28/03/2026                 |
    | @home      | The Long Winter  | '@home,The Long Winter,14/03/2026,28/03/2026         |
    | Eva Lund   | =SUM(1,2)        | Eva Lund,"'=SUM(1,2)",14/03/2026,28/03/2026          |

Scenario: with no open loans the file is the header row alone
  Given no loan is open
  When a library staff member downloads the open-loans CSV
  Then the file is "Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)" and its line ending
```

`\n` in a cell stands for a line break inside the value.

- The "Open loans" page in the staff area links `/staff/loans/open.csv`
  beside the PDF and JSON links.
- The response is an attachment named `open-loans.csv`, of type
  `text/csv; charset=utf-8`.
- The body starts with the UTF-8 byte-order mark, and every line ends
  in CRLF.
- Each download logs one structured event with its row count and
  outcome.

Black-box: none added; the epic's pair covers this story's boundary.

Constraints:
- The CSV handler gets its loans from `loans.listOpen`, the same call
  the PDF and JSON handlers use, so all three list the same loans.
- A borrowed or due value stored as a timestamp becomes its date in
  UTC; a value stored as a date is written as that date.
- The whole file is returned in one response; about 3,000 rows needs no
  paging.

Depends on: Select open loans in one place for every export.

## Dependency summary

- "Select open loans in one place for every export" lands first.
- "Download all open loans as a CSV that opens cleanly in a
  spreadsheet" depends on it.
- The two stories run one after the other; nothing runs in parallel.
  Both touch the export controller.
