# Staff download open loans as CSV

## Epic

As a staff member, I need a CSV file of all open loans, so that I can
chase overdue books from a spreadsheet.

What is true after it ships (owner, t3): staff can download every open
loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and
LibreOffice, which they cannot do today.

### Out of scope (owner, t2)

- Only open loans: no CSV of returned loans, loan history or other
  records.
- No choice of columns, filters or sort order: the file always holds
  every open loan.
- No scheduled, emailed or automatic exports: staff download it
  themselves.
- No other spreadsheet formats, such as .xlsx.

### Code facts

There was no code to read in this session. The owner chose (t4) to
proceed from their message alone, so each code fact below comes from
the owner's words:

- TypeScript on Node, Express and Postgres, deployed as one container.
- The PDF and JSON exports of open loans sit in one large controller,
  next to the code that handles HTTP requests.
- The repository's conventions file says "DD/MM/YYYY" is the form all
  exports keep. Newer code elsewhere uses ISO dates.
- Some book titles and member names contain commas, quotes and line
  breaks.
- Only signed-in staff can download the PDF and JSON exports (t14).
- Staff reach the PDF and JSON exports through links on a page in the
  app (t54).
- Staff lend and return books through the app's HTTP actions (t13).
  There is no seed or fixture path for black-box tests.
- The lend action uses today's date as the borrowed date and works out
  the due date from the library's standard loan period (t67).
- Borrowed and due dates are stored as calendar dates (t53).
- No tests pin the PDF or JSON output today (t52).

### Verification

| Decision | Decided by |
|---|---|
| The tests drive the CSV export's HTTP download, reached the same way as the PDF and JSON exports | the prompt: "Staff reach the new export in the same way they reach the other two" (t5) |
| What the tests check is the rows of the downloaded file | owner, t3: "download every open loan … as a CSV" (t6) |
| Nothing is stubbed; Postgres runs for real | testing__black-box-integration#real-inside-stub-outside (t7) |
| No contract tests: no system is stubbed and no caller outside the team uses the export | guidance/index.md, testing__contract (t8) |
| No compliance suite: only one implementation exists | guidance/index.md, compliance-test-suites (t8) |
| Black-box tests are written in TypeScript | the prompt: "It is written in TypeScript on Node" (t9) |
| Unit tests are written in TypeScript with the repo's existing test runner; escaping and date formatting are logic, not glue | the session's pick (t10) |
| Escaping, date formatting and row order are pinned in unit tests of `exports.openLoansCsv`, not black-box tests | testing#push-tests-down (t11) |
| Each black-box test checks only rows for its own member and books, because other tests' loans share the database | testing__black-box-integration#scope-data-per-test (t12) |
| Tests create open and returned loans through the app's lend and return HTTP actions | owner, t13 |
| One happy and one unhappy black-box scenario for the one boundary | testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy |
| The unhappy scenario is exposure: a request without a staff sign-in gets no file. It ranks above the wrong-result failure of a returned loan being listed | owner, t15 |
| Test dates: the CSV makes no decision that depends on the current time, so no clock is controlled and no time setting is added. The black-box happy path compares the dates the lend action recorded, as the JSON export shows them. The fixed-date example is pinned in unit tests | owner, t67; time-in-tests, SKIP WHEN |
| What staff do with each loan row next: sort by due date, then look up the member of each overdue row in the app to contact them. The four columns are enough, because staff tell same-name members apart in the app | owner, t16 |
| The happy-path draft | owner approved, t17, with its Given changed by t67 |

Feature-level scenarios (the definition of done):

```gherkin
Scenario: a signed-in staff member downloads the open loans as CSV
  Given an open loan L1 of book "Moby-Dick" to member "Robin Reader", lent today
  And a returned loan L2 of book "The Odyssey" to member "Robin Reader"
  When a signed-in staff member downloads the open loans CSV
  Then the file's first row is "member,book,borrowed date,due date"
  And the file has a row with "Robin Reader", "Moby-Dick" and L1's borrowed and due dates as the JSON export shows them
  And the file has no row for "The Odyssey"

Scenario: a request without a staff sign-in gets no file
  Given an open loan L1 of book "Moby-Dick" to member "Robin Reader"
  When someone who is not signed in requests the open loans CSV
  Then the response is the refusal the JSON export gives a request that is not signed in
  And the response holds no "Robin Reader"
```

Black-box: both scenarios above.

### Architecture

Each decision, what was decided, and who decided it.

**Capabilities and names**

| Decision | Decided by |
|---|---|
| Loans is a capability: it owns which loans are open | domain-first-packaging#identify-domains (t18) |
| It is named `loans` | the prompt: "Staff want to download a CSV file of all open loans" (t19) |
| Exporting open loans is a capability | domain-first-packaging#identify-domains (t20) |
| It is named `exports` | the prompt: "The app already has two exports of open loans" (t21) |
| The HTTP handler asks `loans` for the open loans and hands them to `exports`; neither package imports the other | domain-first-packaging#no-sibling-domain-imports (t22) |
| `loans` exports `listOpen` | domain-first-packaging#exports-extend-package-name (t23) |
| `exports` exports `openLoansCsv` | domain-first-packaging#exports-extend-package-name (t24) |
| Everything else in both packages is unexported, escaping and date formatting included | intentionally-public#default-unexported (t25) |

**Logic apart from collaborators**

| Decision | Decided by |
|---|---|
| `exports.openLoansCsv` is a pure function from loan rows to CSV text: header, order, escaping, apostrophes, dates | compute-or-coordinate#logic-apart-from-collaborators (t26) |
| The CSV handler only coordinates (sign-in check, `loans.listOpen`, `exports.openLoansCsv`, send) and is given its `loans` source ready-made rather than building it | testing__unit#collaborators-received-set-up (t27) |

**Data ownership**

| Decision | Decided by |
|---|---|
| `loans` owns the loan records: lending and returning write them, the exports only read them | boundary-communication#single-owner (t28) |
| All three exports read open loans only through `loans.listOpen`, never by their own query | boundary-communication#remove-back-doors (t29) |

**A third export**

| Decision | Decided by |
|---|---|
| The CSV is the third case of exporting open loans, after PDF and JSON | earned-abstraction#evaluate-at-three (t30) |
| Selecting the open loans is the part all three share | the prompt: "The CSV lists the same loans as the PDF and JSON exports do" (t31) |
| PDF and JSON rendering stays in the controller: only the selection stands in the CSV's way | tidy-or-change#find-structural-obstacles (t32) |
| No test pins the PDF and JSON output today, so a story before the move adds black-box tests that pin it | owner, t52 (t64) |
| Those tests check the JSON field by field, only for the test's own loans | t12 (t65) |
| Those tests check the PDF by the text it shows for the test's own loans | the session's pick: staff read the text (t66) |

**Replay**

| Decision | Decided by |
|---|---|
| A download stores nothing and changes nothing; a download that stops part way is simply requested again. Nothing is recorded and nothing outside the app is touched | tenets/design-for-replay.md, opening statement (t34) |

This rule has no id there.

**Clock and dates**

| Decision | Decided by |
|---|---|
| Borrowed and due dates are calendar dates and are written as stored, with no zone conversion. utc-computation does not apply | owner, t53 (t60); utc-computation, SKIP WHEN |
| Dates are written DD/MM/YYYY, such as 05/01/2026 for 5 January 2026 | owner, t4 (t35); also recorded-old-forms#old-form-follows-record, as the conventions file has the entry |
| Dates stay DD/MM/YYYY whatever the staff locale | owner, t56 (t59) |

Trade-off accepted with t56: a spreadsheet set to read dates
month-first reads 05/01/2026 as 1 May, or as text, so on such a
machine the due dates do not sort as dates. The staff locale is not
yet decided.

**The file**

| Decision | Decided by |
|---|---|
| Header row: `member,book,borrowed date,due date`, in that column order | owner, t4 and t17 |
| Fields are separated by commas | the session's pick, owner deferred (t55): the CSV standard's separator (t58) |
| The file is UTF-8 with a byte-order mark; without one, Excel garbles non-ASCII letters | owner, t3: "opens cleanly in Excel and LibreOffice" (t43) |
| A field holding a comma, quote or line break is wrapped in double quotes, with any quote inside it doubled | the prompt: "including when titles or names contain commas, quotes or line breaks" (t44) |
| All other fields are written without quotes | owner, t17 (t45) |
| A line break inside a name or title stays inside its quoted cell | the prompt: "including when titles or names contain commas, quotes or line breaks" (t46) |
| A cell starting with `=`, `+`, `-` or `@` gets a leading apostrophe, so it opens as text | owner, t57 (t62) |
| When such a cell also needs quotes, the apostrophe goes inside them | the session's pick: spreadsheets read it there (t63) |
| Rows end in CRLF | the session's pick: both spreadsheets read it (t47) |
| With no open loans, the file is the header row alone | the prompt: "The file has a header row, then one row per loan" (t48) |
| Rows are ordered by due date, oldest first, then by member name | the session's pick: chasing starts at the top (t49) |
| The download is named `open-loans.csv` | the session's pick: needs no clock (t50) |
| The file is built whole in memory | the session's pick: about 3,000 rows, owner t3 (t51) |

**Access**

| Decision | Decided by |
|---|---|
| The CSV route sits beside the PDF and JSON routes, behind their sign-in check | the prompt: "Staff reach the new export in the same way they reach the other two" (t41) |
| A request without a staff sign-in gets the same refusal the PDF and JSON exports give | owner, t14 (t42) |
| The CSV link sits on the exports page next to the PDF and JSON links, labelled the way they are, with "CSV" in place of "PDF" or "JSON" | owner, t54 (t61) |

**Shipping**

| Decision | Decided by |
|---|---|
| Moving the selection of open loans is its own structural story and commit, separate from the CSV | many-more-much-smaller-steps#mixed-structural-behavioral (t33) |
| Each story ships and rolls back on its own: tests, then the move, then the CSV | many-more-much-smaller-steps#shared-rollback-fate |
| No feature flag: the CSV is a new route and link, and the PDF and JSON paths gain no branch | flag-your-changes#decide-what-needs-flag (t36) |
| Each CSV download logs one structured event with its outcome, row count and duration, so failures show and not just traffic | dont-fly-blind#no-failure-signals, dont-fly-blind#vanity-metrics (t37) |
| The feature's reasoning is kept in this file | say-it-once#feature-reasoning-in-design-doc (t38) |

**Slicing**

| Decision | Decided by |
|---|---|
| No slice 0: Express, Postgres and the container are already wired | thin-vertical-slice#needs-slice-zero (t39) |
| The CSV export is one slice, slice 1, the walking skeleton: one part, small enough to review | thin-vertical-slice#one-slice-not-split (t40) |
| Two stories come before slice 1: one pins the PDF and JSON output, one moves the selection of open loans | owner, t52; t33 |

**This file**

| Decision | Decided by |
|---|---|
| Everything goes in `open-loans-csv.md` in the session's working directory. No repository was there to place it in, so move it into the repo's docs as you see fit | the session's pick, owner deferred (t68) |

---

## Stories

### Pin the PDF and JSON exports' current output

Adds black-box tests and changes no behaviour. "Give the three exports
one source of open loans" needs them to show that its move changes
nothing.

Acceptance:

- The black-box suite downloads the JSON export as signed-in staff. It
  checks the entries for a loan it lent field by field, and checks that
  a loan it returned has no entry.
- The black-box suite downloads the PDF export as signed-in staff. It
  checks the text shown for a loan it lent, and checks that a loan it
  returned is not shown.
- The expected values are the ones the exports give today, written out
  in the tests.
- Both tests pass against today's code with no production code changed.

Black-box: both checks above.

Notes:
- The PDF is checked by the text read out of it with a PDF
  text-extraction library added as a dev dependency.

### Give the three exports one source of open loans

Moves the selection of open loans out of the controller into
`loans.listOpen`, which the PDF and JSON exports then use. No behaviour
change. "Download every open loan as a spreadsheet-ready CSV" needs it.

Acceptance:

- The tests from "Pin the PDF and JSON exports' current output" pass
  without being edited.

Black-box: none added.

Constraints:
- The controller holds no query for loans: the PDF and JSON exports
  take their loans only from `loans.listOpen`.
- `listOpen` is the only export of `loans` that this story adds.

Depends on: Pin the PDF and JSON exports' current output.

### Download every open loan as a spreadsheet-ready CSV

Slice 1, the walking skeleton.

As a staff member, I need a CSV file of all open loans, so that I can
chase overdue books from a spreadsheet.

Acceptance:

The epic's two scenarios, "a signed-in staff member downloads the open
loans as CSV" and "a request without a staff sign-in gets no file", are
this story's. It also has these:

```gherkin
Scenario: borrowed and due dates are written day first
  Given an open loan of book "Moby-Dick" to member "Robin Reader", borrowed on 5 January 2026, due on 2 February 2026
  When a signed-in staff member downloads the open loans CSV
  Then the file has the row "Robin Reader,Moby-Dick,05/01/2026,02/02/2026"

Scenario Outline: a name or title opens in the spreadsheet as given
  Given an open loan whose <field> is <value>
  When a signed-in staff member downloads the open loans CSV
  Then that loan's <field> cell is written as <written>

  Examples:
    | field  | value               | written               |
    | book   | "Moby-Dick"         | Moby-Dick             |
    | book   | "War, and Peace"    | "War, and Peace"      |
    | book   | "The "Best" Book"   | "The ""Best"" Book"   |
    | book   | "Line one⏎Line two" | "Line one⏎Line two"   |
    | member | "Archer, Sam"       | "Archer, Sam"         |
    | book   | "=SUM(A1)"          | '=SUM(A1)             |
    | book   | "+Positive Tales"   | '+Positive Tales      |
    | book   | "-Minus Stories"    | '-Minus Stories       |
    | member | "@robin"            | '@robin               |
    | book   | "=A,B"              | "'=A,B"               |

Scenario: rows run from the oldest due date
  Given an open loan of book "Emma" to member "Robin Reader", due on 10 February 2026
  And an open loan of book "Dracula" to member "Alex Page", due on 10 February 2026
  And an open loan of book "Ulysses" to member "Sam Archer", due on 3 February 2026
  When a signed-in staff member downloads the open loans CSV
  Then the rows after the header are for "Ulysses", "Dracula", "Emma", in that order

Scenario: with no open loans the file is the header alone
  Given no open loans
  When a signed-in staff member downloads the open loans CSV
  Then the file is the row "member,book,borrowed date,due date" alone
```

- The download is named `open-loans.csv` and served as
  `text/csv; charset=utf-8`, as an attachment.
- The file starts with a UTF-8 byte-order mark, and every row ends in
  CRLF.
- The exports page shows a CSV link next to the PDF and JSON links,
  labelled the way they are, and following it downloads the file.
- Each download logs one structured event with its outcome, row count
  and duration.

Black-box: the epic's two scenarios; nothing more.

Constraints:
- The CSV handler takes its loans only from `loans.listOpen`, the
  selection the PDF and JSON exports use.
- `exports.openLoansCsv` is a pure function from loan rows to CSV text
  and the only export of `exports`.

Depends on: Give the three exports one source of open loans.

Notes:
- In the outline, ⏎ stands for a line break inside the text. A value
  cell holds the text between its outer quotes. A written cell holds
  the file's characters exactly, quotes and apostrophe included.
- About 400 changed lines with tests, under the 500 limit for one slice.

---

## Dependencies

1. Pin the PDF and JSON exports' current output
2. Give the three exports one source of open loans: after 1
3. Download every open loan as a spreadsheet-ready CSV: after 2

They run one after another. Story 2 rewrites the code that story 1's
tests cover, and story 3 builds on story 2's `loans.listOpen`, so
nothing can run in parallel.
