# Open loans as a CSV download

How to read the sources in this file:

- `tN` is the session thread where the decision was made.
- "Owner" means the owner's answer on that thread.
- "Prompt" means the owner's first message, quoted.
- `<strategy>#<id>` is the rule step that settled it.
- "The session's pick" is a builder's choice. "The session's pick, owner deferred" means the owner handed the decision back.

There was no code to read (t5). Facts about the code are as the owner stated them.

---

## Epic

As a staff member who can reach the PDF and JSON exports, I need to download every open loan as a CSV file, so that I can sort and filter open loans in a spreadsheet to chase overdue books.

The role comes from t1 (owner) and the outcome from t2 (owner).

**What is true after it ships (t4, owner):** "Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with no changes to the PDF and JSON exports."

### Out of scope (t3, owner kept all five)

- Returned (closed) loans. The file holds open loans only.
- Letting staff filter, sort or choose columns before downloading. The file always holds every open loan.
- Columns beyond member, book, borrowed date and due date, such as an overdue flag or fines.
- Scheduled or emailed exports. Staff download the file when they ask for it.
- Excel (`.xlsx`) or any format other than CSV.

### Facts about the code, as stated by the owner

| Fact | Source |
|------|--------|
| TypeScript on Node, Express, Postgres, deployed as one container | Prompt |
| The PDF and JSON exports of open loans sit in one large controller, next to the HTTP handling | Prompt |
| The conventions file says "DD/MM/YYYY" is the form all exports keep | Prompt |
| Some titles and member names contain commas, quotes and line breaks | Prompt |
| The exports are buttons on the Loans page, at `/loans/export.pdf` and `/loans/export.json` | t22, owner |
| A signed-out request for an export is redirected to `/login` | t23, t33, owner |
| Staff add members and books and check books out through the app's HTTP routes | t24, owner |
| The PDF writes the member as name, then member number in parentheses: `Eva Lind (1042)`. It writes the book as its title | t25, t30, owner |
| The app sets the borrowed date (the day of check-out) and the due date (that day plus the loan period). Staff don't enter dates | t31, owner |
| No automated tests check what the PDF and JSON exports list or how they write it | t62, owner |

### Verification

| Decision | Source |
|----------|--------|
| Entry point: `GET /loans/export.csv`, reached from a CSV button on the Loans page next to the PDF and JSON buttons | t22, owner |
| What's observed: the HTTP response (status, headers, body) | testing__black-box-integration#enter-through-public-interface |
| The black-box tests run the app and its Postgres for real and stub nothing | t7, testing__black-box-integration#real-inside-stub-outside |
| No contract tests | t8, testing__contract, SKIP WHEN: every dependency is under the team's control |
| No compliance suite | t9, compliance-test-suites, SKIP WHEN: only one implementation |
| The unhappy path is a request with no staff sign-in, refused with no file. Exposure ranks above a wrong result, such as a title breaking a row | t10, testing__black-box-integration#one-happy-one-unhappy |
| Escaping, the apostrophe prefix, the member form, the date form and row layout are proven in unit tests, not through the endpoint | t11, testing#push-tests-down, testing#layer-by-what-you-verify |
| The E2E tests are written in TypeScript | t6, Prompt: "It is written in TypeScript on Node" |
| The unit tests are written in TypeScript | t12, Prompt: "It is written in TypeScript on Node" |
| Both kinds of test run in Vitest | t13, the session's pick: runs TypeScript without a build step |
| The black-box tests drive the Express app over HTTP with supertest | t14, the session's pick: standard for Express apps |
| Test loans are written into Postgres before the app starts, borrowed 02/03/2025 and due 30/03/2025. Members and books come in through the app's routes | t34, time-in-tests#how-tests-get-times (case 2); the owner handed back t32 |
| The fixed dates sit a year back, far from any run date | time-in-tests#fixed-times-far-from-boundaries |
| The CSV export makes no decision that depends on the current time | time-in-tests, SKIP WHEN |
| Each test makes its own member and book and checks only for its own rows, because the file lists every open loan, other tests' loans included | testing__black-box-integration#scope-data-per-test |
| Each test runs once | No rule here depends on chance or a model |
| What staff do with each loan row next: sort by due date, find the overdue rows, and contact the member to bring the book back | t26, owner |
| The happy and unhappy paths below are the feature's definition of done | t36, owner |

These rule steps have no id; the rule is cited by its SKIP WHEN section:

- testing__contract
- compliance-test-suites
- time-in-tests

```gherkin
Background:
  Given member "Eva Lind" with member number 1042
  And book "The Long Winter"
  And an open loan of "The Long Winter" to "Eva Lind", borrowed 02/03/2025, due 30/03/2025

Scenario: a staff member downloads the open loans as CSV
  Given a staff member signed in
  When the staff member follows the CSV button on the Loans page
  Then the response is 200 with content type "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the file's first line is "Member,Book,Borrowed date,Due date"
  And the file has the line "Eva Lind (1042),The Long Winter,02/03/2025,30/03/2025"

Scenario: a request with no staff sign-in gets no file
  Given no one is signed in
  When /loans/export.csv is requested
  Then the response redirects to "/login"
  And the response holds no "Eva Lind"
```

1042 stands for the member number Eva Lind is given when she is added.

### The file's format

| Decision | Source |
|----------|--------|
| Dates are written DD/MM/YYYY. Not ISO, because the conventions file's entry covers every export. The owner confirmed the format and declined to rework it | t15, recorded-old-forms#old-form-follows-record; t29, owner |
| Dates are written as the PDF writes them, with no zone conversion of the CSV's own | t35, t25, owner: "The CSV should show exactly what the PDF shows" |
| The member cell is the name, then the member number in parentheses: `Eva Lind (1042)`. The book cell is the title | t25, t30, owner |
| The file is UTF-8 and starts with a byte order mark | t16, t4, owner: "opens cleanly in Excel and LibreOffice" |
| Fields are separated by commas | t29, the session's pick, owner deferred: the RFC 4180 default, and LibreOffice asks for the separator on import |
| The header cells are "Member", "Book", "Borrowed date", "Due date", in that order | t17, t3, owner: "columns in the order member, book, borrowed date, due date" |
| A field holding a comma, a double quote or a line break is wrapped in double quotes, with any double quote inside it doubled | t18, Prompt: "including when titles or names contain commas, quotes or line breaks" |
| A value starting with `=`, `+`, `-` or `@` gets a leading `'` so the spreadsheet opens it as text | t28, owner chose (a) |
| Rows end with CRLF | t19, the session's pick: RFC 4180 line ending |
| Rows come in the same order as the PDF export lists them | t20, the session's pick: the order staff already know |
| The response is an attachment named `open-loans.csv` | t21, Prompt: "Staff want to download a CSV file" |

### Architecture

| Question | Decision | Source |
|----------|----------|--------|
| Capabilities | A loans capability, which records check-outs and knows which loans are open | t37, domain-first-packaging#identify-domains |
| | It is named `loans` | t38, Prompt calls them "loans" throughout |
| | An export capability, which turns open loans into files staff download | t39, domain-first-packaging#identify-domains |
| | It is named `exports` | t40, Prompt calls them "exports" throughout |
| How the capabilities refer to each other | `exports` imports nothing from `loans`. The loans controller hands the open loans from one to the other | t41, domain-first-packaging#no-sibling-domain-imports |
| Logic apart from the steps that call outside systems | The CSV text is built by a pure function given the open loans. The route handler only fetches, calls it and sends | t42, compute-or-coordinate#logic-apart-from-collaborators |
| | The handler receives the open-loans reader set up instead of building it | t43, testing__unit#collaborators-received-set-up |
| Who owns shared data | `loans` owns the open-loans selection, and every export reads open loans only through it | t44, boundary-communication#single-owner |
| | The open-loans query the PDF and JSON exports run inside the controller goes, replaced by the call to `loans` | t45, boundary-communication#remove-back-doors |
| A third case of existing work | All three exports share the selection of open loans and differ in file format | t46, Prompt: "The CSV lists the same loans as the PDF and JSON exports do"; earned-abstraction#evaluate-at-three |
| | The DD/MM/YYYY formatting becomes one function in `exports` that all three call | t47, earned-abstraction#extract-shared-part |
| | The CSV writes the `Eva Lind (1042)` member form in its own code. It isn't shared, because only the PDF and the CSV have it | t48, earned-abstraction#keep-duplication-under-three |
| What happens if a run stops part way | A download stores and changes nothing, so a stopped download is redone by downloading again | t49, design-for-replay#act-only-after-stored |
| Clock and zone | The export reads no clock and turns no time into a date | t50, t35; utc-computation#utc-unless-one-zone-matters is not triggered |
| Changes that ship and roll back on their own | First, Story 1 pins the PDF and JSON output and then moves the selection and date formatting. Second, the CSV | t51, many-more-much-smaller-steps#mixed-structural-behavioral; tidy-or-change#plan-changeset-sequence |
| | The PDF and JSON output is pinned by tests before the move, because there are none today | t62, owner chose (b); tidy-or-change#tests-pass-unmodified |
| Flags | No flag. A new endpoint and button are opt-in | t52, flag-your-changes#decide-what-needs-flag |
| Failure signals | Story 1: the pinning tests pass unchanged after the move | t62, tidy-or-change#tests-pass-unmodified |
| | Story 2: each CSV download logs one event with its outcome, row count and duration | t53, dont-fly-blind#no-failure-signals |
| What each package exports | `loans` exports only `loans.listOpen` and its row type `loans.Open` | t54, intentionally-public#default-unexported; domain-first-packaging#exports-extend-package-name |
| | `exports` exports only `exports.openLoansCsv` and `exports.formatDate`. CSV escaping stays unexported | t55, intentionally-public#default-unexported; domain-first-packaging#exports-extend-package-name |
| Where the feature's reasoning is kept | In this file | t56, say-it-once#feature-reasoning-in-design-doc |
| Where the route sits | Beside the PDF and JSON routes in the loans controller | t57, t22, owner |
| Access | Behind the same staff sign-in check as the other two exports | t58, t1, owner |
| Size | The file is built in memory and sent whole | t59, the session's pick: about 3,000 rows is small |
| Slice 0 | None. The new route runs in the existing Express app and Postgres | t60, thin-vertical-slice#needs-slice-zero |
| How the feature is cut | One slice, Story 2, with the structural Story 1 landing before it | t61, thin-vertical-slice#one-slice-not-split (case 4) |
| Unit tests | TypeScript, Vitest | t12, t13 |
| Where this file lives | `docs/stories/open-loans-csv.md` | t64, the session's pick, owner deferred: one file per feature under docs, named for what it delivers |

No exported name repeats a word of its package name (domain-first-packaging#exports-extend-package-name).

Things parallel agents would collide on: both stories change the loans controller, so they run one after the other.

---

## Story 1: Move the open-loans selection and the date form out of the loans controller

**Structural.** It moves the open-loans query into `loans.listOpen` and the DD/MM/YYYY formatting into `exports.formatDate`. Story 2 needs both.

**Out of scope:** any change to what the PDF or JSON exports list or how they write it.

**Acceptance:**

- Tests that drive `/loans/export.pdf` and `/loans/export.json` pin which loans each lists, and how each writes the member, the book and the dates. They are committed before any code moves.
- After the move, those tests pass unchanged.
- The PDF and JSON exports read open loans only through `loans.listOpen`, and no open-loans query is left in the controller.
- The PDF and JSON exports write dates only through `exports.formatDate`.

Black-box: the PDF and JSON pinning tests.

**Notes:** the PDF tests compare the text the PDF holds, not its bytes, because a PDF can carry its creation time.

---

## Story 2: Download open loans as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a staff member who can reach the PDF and JSON exports, I need every open loan as a CSV from the Loans page, so that I can sort and filter it in Excel or LibreOffice to chase overdue books.

**Out of scope:** changes to the PDF or JSON output.

**Acceptance:**

```gherkin
Background:
  Given a staff member signed in

Scenario Outline: each value lands in one cell
  Given member "<member>" with member number 1042
  And book "<title>"
  And an open loan of "<title>" to "<member>", borrowed 02/03/2025, due 30/03/2025
  When the staff member downloads the CSV export
  Then the file has the line <line>

  Examples:
    | member    | title           | line                                                      |
    | Eva Lind  | The Long Winter | Eva Lind (1042),The Long Winter,02/03/2025,30/03/2025     |
    | Lind, Eva | The Long Winter | "Lind, Eva (1042)",The Long Winter,02/03/2025,30/03/2025  |
    | Eva Lind  | Fish, Chips     | Eva Lind (1042),"Fish, Chips",02/03/2025,30/03/2025       |
    | Eva Lind  | The "Best" Year | Eva Lind (1042),"The ""Best"" Year",02/03/2025,30/03/2025 |
    | Eva Lind  | Winter↵Again    | Eva Lind (1042),"Winter↵Again",02/03/2025,30/03/2025      |
    | Eva Lind  | =SUM(A1)        | Eva Lind (1042),'=SUM(A1),02/03/2025,30/03/2025           |
    | Eva Lind  | +1 Ideas        | Eva Lind (1042),'+1 Ideas,02/03/2025,30/03/2025           |
    | Eva Lind  | -ology          | Eva Lind (1042),'-ology,02/03/2025,30/03/2025             |
    | @home     | The Long Winter | '@home (1042),The Long Winter,02/03/2025,30/03/2025       |
    | Eva Lind  | =1,2            | Eva Lind (1042),"'=1,2",02/03/2025,30/03/2025             |

Scenario: a returned loan is left out
  Given member "Eva Lind" with member number 1042
  And book "Winter Again"
  And a loan of "Winter Again" to "Eva Lind", borrowed 02/03/2025, returned 10/03/2025
  When the staff member downloads the CSV export
  Then the file holds no "Winter Again"

Scenario: the CSV lists the loans the JSON export lists
  Given member "Eva Lind" with member number 1042
  And book "The Long Winter"
  And an open loan of "The Long Winter" to "Eva Lind", borrowed 02/03/2025, due 30/03/2025
  When the staff member downloads the CSV export
  Then the CSV's rows name the same loans, with the same dates, as /loans/export.json lists
```

- `↵` stands for a line break inside the value. The cells in the line column are the exact text.
- The file starts with the UTF-8 byte order mark, and every row ends with CRLF.
- The Loans page shows the CSV button next to the PDF and JSON buttons.
- Each download writes one log event with its outcome, row count and duration.
- Story 1's PDF and JSON pinning tests still pass unchanged.

Black-box: the returned-loan scenario.

**Constraints:**

- The CSV reads open loans only through `loans.listOpen` and writes dates only through `exports.formatDate`.
- `exports` imports nothing from `loans`.
- The file is built in memory and sent whole, which is enough for about 3,000 open loans.

**Depends on:** Story 1: Move the open-loans selection and the date form out of the loans controller.

---

## Dependencies

- **Story 1:** Move the open-loans selection and the date form out of the loans controller. It has no dependencies.
- **Story 2:** Download open loans as a CSV that opens cleanly in a spreadsheet. It depends on Story 1.

The two run one after the other, because both change the loans controller.
