# Open loans as CSV

## Epic: Staff download open loans as CSV

As a library staff member, I need the open loans as a CSV file, so that I
can sort and filter them in a spreadsheet to chase overdue and soon-due
loans.

What is true after it ships (owner, t3): staff can download a CSV of all
~3,000 open loans, reached the same way as the PDF and JSON exports, that
opens correctly in Excel and LibreOffice.

### Out of scope (owner, t2)

- Filtering or choosing loans. Every download holds all open loans.
- Returned or closed loans.
- Scheduled, emailed or automatic exports. Staff download the file when they want it.
- Any column beyond member, book, borrowed date and due date, in that order.
- Importing or editing loans from a CSV.

### Assumptions made in the user's absence

None. The owner was present throughout.

### Open decisions for the user

None.

### Verification

- Entry point: `GET /loans/open.csv`, reached from a link on the Open Loans
  page (t28, t29).
- Observed: the HTTP response's status, headers and body.
- Stubbed: nothing. The Express app and its Postgres run for real
  (t4, testing__black-box-integration#real-inside-stub-outside).
- No contract tests (t9, guidance/index.md, testing__contract: nothing
  outside the app is stubbed). No compliance suite (t10, guidance/index.md,
  compliance-test-suites: one implementation).
- Black-box tests are written in TypeScript (t5, prompt: "It is written in
  TypeScript on Node").
- Unit tests are written in TypeScript and run on the repository's existing
  test runner (t6, the session's pick).
- Proven in unit tests of `loans.csvFile`, not through the endpoint:
  quoting, formula-cell prefixes, date formatting and row order
  (t7, testing#push-tests-down, testing#layer-by-what-you-verify).
- Time: no rule here reads the current time, so test data uses fixed dates
  and no clock (t11, guidance/index.md, time-in-tests).
- What staff do with each loan row next: find the member in the library app
  by name and remind them about the loan (owner, t27).
- Black-box budget: one happy and one unhappy scenario for the export
  (t8, testing#budget-each-layer). The owner approved them as the
  definition of done (t51). They are the first and last scenarios of the
  story below.
- Unhappy pick: a request without staff sign-in gets no file. Exposure of
  member names ranks above a broken row (t31,
  testing__black-box-integration#one-happy-one-unhappy; owner handed it back
  in t20).

### Architecture

Each decision gives the thread where it was settled and who decided it.

**Format of the file**

| Thread | Decision | Decided by |
|---|---|---|
| t12, t24 | Dates are written DD/MM/YYYY. | recorded-old-forms#old-form-follows-record (the conventions file says DD/MM/YYYY "is the form all exports keep"); owner confirmed in t24 |
| t13 | The header row is `Member,Book,Borrowed date,Due date`. | prompt: "member, book, borrowed date and due date" |
| t14 | The member column holds the member's name; the book column holds the book's title. | prompt: "book titles and member names contain commas" |
| t15 | A field holding a comma, a double quote or a line break is wrapped in double quotes, with its own quotes doubled. | owner, t3: "opens correctly in Excel and LibreOffice" |
| t26 | A cell starting with `=`, `+`, `-` or `@` gets a leading apostrophe, then is quoted as t15 says if needed. | owner, t26 |
| t16 | The file is UTF-8 with a byte-order mark. | owner, t3; not without one, because Excel then garbles accented letters |
| t17 | Lines end in CRLF. | the session's pick: both programs read it |
| t32 | The separator is a comma. | the session's pick, owner deferred (t23): it is the standard CSV separator, and LibreOffice asks for the separator on open |
| t33 | There is no `sep=` line. | prompt: "a header row, then one row per loan" |
| t18 | Rows are sorted by due date, earliest first, with ties broken by loan id. | the session's pick: staff re-sort anyway |
| t34 | The content type is `text/csv; charset=utf-8`. | the session's pick: standard CSV type |
| t35 | The download is named `open-loans.csv`. | the session's pick: says what it holds |

If the locale chosen later expects semicolons, Excel puts each row in a
single column when someone double-clicks the file (t32).

DD/MM/YYYY sorts as a date only where the spreadsheet reads dates day
first. The owner kept the format with the locale undecided (t24).

**Entry point and access**

| Thread | Decision | Decided by |
|---|---|---|
| t28 | The route is `GET /loans/open.csv`. | the session's pick, owner deferred (t19): it sits beside `open.pdf` and `open.json` |
| t29 | The Open Loans page links to the CSV next to the PDF and JSON links. | owner, t19: "Both are linked from the Open Loans page"; prompt item 7 |
| t30 | The CSV route uses the same staff sign-in check as the other two exports, with no separate role. | owner, t19: "any signed-in staff member can use them" |

**Structure**

| Thread | Decision | Decided by |
|---|---|---|
| t53, t54 | The CSV writer lives in the `loans` capability and is exported as `loans.csvFile`. | the session's pick, owner deferred: one small function doesn't earn its own package; export name per domain-first-packaging#exports-extend-package-name |
| t54 | Only `csvFile` is exported from what this feature adds to `loans`. | intentionally-public#default-unexported, intentionally-public#promote-on-concrete-need (the handler outside the package needs it) |
| t37 | `loans.csvFile` is a pure function from the open loans to the file's text. The handler only fetches the loans, calls it and sends the result. | compute-or-coordinate#logic-apart-from-collaborators |
| t38 | The CSV handler sits beside the PDF and JSON handlers. | the session's pick: keeps the three routes together |
| t39 | The CSV gets its open loans from the same open-loans function the PDF and JSON handlers call. "Open" means not yet returned. | owner, t21 and t52 |
| t40 | The three formats stay as three separate renderers with no shared rendering code. | earned-abstraction#evaluate-at-three: the shared part, the open-loans function, already exists (t52); they differ in exactly the rendering step |
| t41 | Loan rows have one owner, the code that records borrowing and returns. The exports only read them. | boundary-communication#single-owner |
| t50 | The whole file, ~3,000 rows (t21), is built in memory in one response. | the session's pick: small enough |

**Time, replay, failures**

| Thread | Decision | Decided by |
|---|---|---|
| t36 | No time-zone conversion: borrowed and due are Postgres `date` columns. | guidance/index.md, utc-computation skip; owner, t25 |
| t42 | The export stores no event and changes nothing. A download that stops part way is simply requested again. | prompt: "download a CSV file of all open loans" |
| t43 | No failure gets an identity of its own. A database failure takes the app's existing error path. | failure-identity#give-failure-identity: no caller handles one differently |

**Delivery**

| Thread | Decision | Decided by |
|---|---|---|
| t44 | No feature flag: the new endpoint is opt-in. | flag-your-changes#decide-what-needs-flag |
| t45 | Each CSV download logs one structured event holding the staff member, the row count and the outcome. | dont-fly-blind#no-failure-signals |
| t46 | The CSV ships in a change of its own, touching no PDF or JSON code. | many-more-much-smaller-steps#shared-rollback-fate |
| t47 | The feature's reasoning is kept once, in this file. | say-it-once#feature-reasoning-in-design-doc |
| t48 | No slice 0: Express, Postgres and the container already run. | thin-vertical-slice#needs-slice-zero |
| t49 | The feature is one slice, slice 1. Nothing is cut, so there are no slice marks and no size reason. | thin-vertical-slice#one-slice-not-split |
| t52 | No structural story first: the open-loans query is already one function both handlers call. | owner, t52 |

**Parallel work.** There is one story, so nothing runs in parallel and
nothing is shared between lanes.

---

## Story: Download all open loans as a CSV that spreadsheets open cleanly

Slice 1, the walking skeleton.

As a library staff member, I need the open loans as a CSV file, so that I
can sort and filter them in a spreadsheet to chase overdue and soon-due
loans.

Out of scope: see the epic.

### Acceptance

```gherkin
Scenario: staff download the open loans as CSV
  Given staff member S is signed in
  And an open loan of "Pride and Prejudice" to "Ada Lovelace", borrowed on 2 March 2025, due on 30 March 2025
  And an open loan of a book titled "Notes, "Sketches"" + line break + "and Tables" to "O'Hara, Grace", borrowed on 5 March 2025, due on 2 April 2025
  And a returned loan of "Emma" to "Ada Lovelace"
  When S requests GET /loans/open.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the Content-Disposition is "attachment; filename="open-loans.csv""
  And the body is a UTF-8 byte-order mark followed by these lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    Ada Lovelace,Pride and Prejudice,02/03/2025,30/03/2025
    "O'Hara, Grace","Notes, ""Sketches""
    and Tables",05/03/2025,02/04/2025
    """

Scenario Outline: a name or title is written so the spreadsheet shows it as text
  Given staff member S is signed in
  And an open loan of <title> to <member>, borrowed on 2 March 2025, due on 30 March 2025
  When S requests GET /loans/open.csv
  Then the line after the header is, character for character: <line>

  Examples:
    | member          | title              | line                                                    |
    | "Ada Lovelace"  | "Emma"             | Ada Lovelace,Emma,02/03/2025,30/03/2025                 |
    | "O'Hara, Grace" | "Emma"             | "O'Hara, Grace",Emma,02/03/2025,30/03/2025              |
    | "Ada Lovelace"  | "The "Real" Thing" | Ada Lovelace,"The ""Real"" Thing",02/03/2025,30/03/2025 |
    | "Ada Lovelace"  | "=SUM(A1)"         | Ada Lovelace,'=SUM(A1),02/03/2025,30/03/2025            |
    | "Ada Lovelace"  | "+44 Stories"      | Ada Lovelace,'+44 Stories,02/03/2025,30/03/2025         |
    | "-Ann"          | "Emma"             | '-Ann,Emma,02/03/2025,30/03/2025                        |
    | "Ada Lovelace"  | "@home"            | Ada Lovelace,'@home,02/03/2025,30/03/2025               |
    | "Ada Lovelace"  | "=1,2"             | Ada Lovelace,"'=1,2",02/03/2025,30/03/2025              |

Scenario: loans due the same day are listed by loan id
  Given staff member S is signed in
  And loan L7 of "Emma" to "Ada Lovelace", borrowed on 2 March 2025, due on 30 March 2025
  And loan L3 of "Persuasion" to "Ada Lovelace", borrowed on 4 March 2025, due on 30 March 2025
  When S requests GET /loans/open.csv
  Then the line for L3 comes before the line for L7

Scenario: with no open loans the file holds only the header
  Given staff member S is signed in
  And a returned loan of "Emma" to "Ada Lovelace"
  When S requests GET /loans/open.csv
  Then the body is a UTF-8 byte-order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario: a request without staff sign-in gets no file
  Given no staff member is signed in
  And an open loan of "Pride and Prejudice" to "Ada Lovelace"
  When a request asks for GET /loans/open.csv
  Then the response has the status and body that GET /loans/open.json gives a request without sign-in
  And the body does not contain "Ada Lovelace"
```

- The Open Loans page links to `/loans/open.csv` next to its PDF and JSON links.
- Each download logs one structured event holding the staff member, the row count and the outcome.

Black-box: the download by signed-in staff, and the request without sign-in.

### Constraints

- This story's diff leaves the PDF handler, the JSON handler and the open-loans function unchanged.
- The CSV handler gets its loans by calling the same open-loans function the PDF and JSON handlers call.
- `loans.csvFile` takes the open loans and returns the file's text, with no I/O.

### Notes

- The open-loans function lives in the controller, beside the PDF and JSON handlers (t52).

---

## Dependencies

One story, with no dependencies. It can start at once.
