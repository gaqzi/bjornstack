# Session P03

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory has no code in it. I can't see the router, the controller, the export queries or the conventions file, so anything the code would settle stays open until I can read it.

Before any design, I need to pin down the goal.

**t1.** Why do staff want the open loans as a CSV, as opposed to the PDF or JSON they already have? I need one reason. Some options:
- (a) They want to sort, filter or annotate the loans in a spreadsheet, for example to chase overdue books.
- (b) They import the list into another tool, such as a mail merge for reminders.
- (c) Something else.

I'd guess (a). Under that guess the sentence would read:
> As a library staff member, I need the open loans as a spreadsheet file, so that I can work through them in my spreadsheet program.

Which reason is right? If it's not (a), what is it in your words?

**t2.** In one sentence, what will be true after this ships that isn't true today?

**t3.** Where is the repository? The working directory (`/private/var/folders/.../story-eval.kggXHO`) contains no code. I need to read these before the design phase:
- the router
- the controller that has the PDF and JSON exports
- the query those exports run
- the conventions file
- one place that uses ISO dates

Please give me a path I can read. If the code can't be provided, tell me that instead, and I'll treat what it would answer as assumptions.

## Turn 1 (owner)

t1: (a). Staff want to sort, filter and annotate the open loans in Excel or LibreOffice, for example to chase overdue books. Your sentence is right.

t2: Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with the same loans the PDF and JSON exports list.

t3: The code can't be provided. Treat what it would answer as assumptions and note them as such.

## Turn 2 (session)

The goal is pinned:

> As a library staff member, I need the open loans as a spreadsheet file, so that I can sort, filter and annotate them in Excel or LibreOffice.

The exit test (t2) is your answer. Because this work builds code, the architecture phase will run after verification.

Without the code, I'm treating these as assumptions until you correct them:
- **A1:** the PDF and JSON exports are HTTP GET routes behind the staff sign-in, linked from one staff page.
- **A2:** an open loan is one that hasn't been returned, whatever its due date.
- **A3:** existing tests, if there are any, use the repository's own runner.

## Verification: decisions that follow from a rule or your prompt

t4 (call): The black-box tests drive the CSV export over HTTP, as a staff member's browser does, because testing__black-box-integration#enter-through-public-interface.
t5 (call): Postgres runs for real in the black-box tests and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
t6 (call): There are no contract tests, because guidance/index.md, testing__contract; not needed: no external dependency.
t7 (call): There is no compliance suite, because guidance/index.md, compliance-test-suites; not needed: one implementation only.
t8 (call): The black-box tests are written in TypeScript, because "It is written in TypeScript on Node".
t9 (call): The unit tests are written in TypeScript, because "It is written in TypeScript on Node".
t10 (call): Tests run on Vitest with supertest against the Express app, because the session's pick: no test runner readable from code.
t11 (call): The black-box budget is one happy and one unhappy scenario, because testing#budget-each-layer.
t12 (call): CSV quoting, the date format and the row content are proven in unit tests of pure functions, because testing#push-tests-down.
t13 (call): No test controls the clock and the test data uses fixed dates, because guidance/index.md, time-in-tests; no rule depends on today.
t14 (call): Dates are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record.
t15 (call): A field that holds a comma, a double quote or a line break is wrapped in double quotes, with each quote inside doubled, because "including when titles or names contain commas, quotes or line breaks".
t16 (call): The file is UTF-8 with a byte-order mark, because "opens correctly in a spreadsheet program"; not plain UTF-8: Excel garbles accented names.
t17 (call): Each row ends with CRLF, because the session's pick: the standard CSV line ending.
t18 (call): The header row is `Member,Book,Borrowed date,Due date`, because "the member, the book, the borrowed date and the due date".
t19 (call): The Member column holds the member's name and the Book column holds the book's title, because "book titles and member names".
t20 (call): Rows are in the same order the JSON export lists its loans, because the session's pick: staff sort it themselves.
t21 (call): The file downloads as an attachment named `open-loans.csv`, because the session's pick: matches what it holds.

## Questions

**t22.** Which failure should be the one black-box unhappy test? I ranked the failures by how hard they are to undo, and the top two are both exposure:
- (a) Someone who isn't signed in as staff downloads every member's name and their loans. The whole member list goes to an outsider.
- (b) A title or name that begins with `=`, `+`, `-` or `@` runs as a formula when staff open the file. A crafted title can make Excel fetch a URL or run a command on a staff machine.

A title that breaks the columns or rows, and a list of loans that differs from the PDF, both come below these as wrong results. They are covered by the happy path and by unit tests. I'd pick (a).

**t23.** How should a field that begins with `=`, `+`, `-` or `@` be handled?
- (a) Prefix it with an apostrophe so the spreadsheet shows it as text. A title such as "-ism" then shows as text and doesn't run.
- (b) Write it as it is, because only trusted staff ever enter titles and names.

I'd pick (a). Who enters book titles and member names: only staff, or members too (for example, through self-registration)?

**t24.** When a staff member has the file open, what do they do next with each loan row? My guess: they filter for rows whose due date has passed, then find the member in the app by name and contact them. If so, is the name enough to find the right member, or can two members share a name? If they can, the row needs something more, such as a member number.

**t25.** Do your staff's copies of Excel and LibreOffice read dates day first? t14 puts dates in DD/MM/YYYY. A spreadsheet that reads dates month first would show 04/03/2026 as 3 April, and sorting by due date would be wrong. ISO dates (YYYY-MM-DD) sort correctly in both programs whatever the setting, but the conventions file says otherwise.

**t26.** Do you approve this happy path draft?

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
```

L2 is the returned loan. The exact body proves it isn't listed.

## Turn 2 (owner)

t22: (a). An outsider downloading the whole member list is the worst case.

t23: (a), prefix with an apostrophe. Staff enter book titles, but members can register themselves, so their names are not only typed by staff.

t24: Yes, that's the workflow: filter overdue rows, find the member, contact them. Two members can share a name, but keep the four columns in this order: member, book, borrowed date, due date. Staff tell members with the same name apart by the book in the row.

t25: Keep the conventions file's DD/MM/YYYY for exports. Which date setting the staff's Excel and LibreOffice use (their locale) isn't decided yet. Leave that to the session's rules or to a later decision.

t26: Approved.

## Turn 3 (session)

Your answers are recorded:
- **t22:** the black-box unhappy test is a request with no staff sign-in.
- **t23:** a field that begins with `=`, `+`, `-` or `@` gets an apostrophe in front. Members name themselves when they register, so member names are untrusted text.
- **t24:** the four columns stay in that order with no member number. Staff tell members with the same name apart by the book in the row.
- **t25:** stays an open decision for later, as you said. No story depends on it, because t14 already fixes DD/MM/YYYY.
- **t26:** the happy path is approved.

## Architecture: decisions that follow from a rule or your prompt

You can correct any of these by its number.

t27 (call): One capability holds loans and knows which are open, because domain-first-packaging#identify-domains.
t28 (call): That capability is named `loans`, because "all open loans".
t29 (call): A second capability turns open loans into files staff download, because domain-first-packaging#identify-domains.
t30 (call): That capability is named `export`, because "Staff reach the new export in the same way they reach the other two".
t31 (call): `loans` owns the loan data and everything else only reads it, because boundary-communication#single-owner.
t32 (call): The PDF and JSON exports read open loans through `loans` instead of through their own query in the controller, because boundary-communication#remove-back-doors.
t33 (call): The route handler gets open loans from `loans` and passes them to `export`, which imports nothing from `loans`, because domain-first-packaging#no-sibling-domain-imports.
t34 (call): The `loans` export that lists open loans is `loans.listOpen`, because domain-first-packaging#exports-extend-package-name.
t35 (call): The `export` function that renders the CSV is `export.openLoansCsv`, because domain-first-packaging#exports-extend-package-name.
t36 (call): Building the CSV text is a pure function in `export`, kept apart from the route handler that reads loans and sends the response, because compute-or-coordinate#logic-apart-from-collaborators.
t37 (call): The route handler is given its open-loans reader ready to use and doesn't build it, because testing__unit#collaborators-received-set-up.
t38 (call): The three exports share only the reading of open loans and each keeps its own rendering, because "The CSV lists the same loans as the PDF and JSON exports do"; not a shared renderer: formats share nothing else.
t39 (call): `export` makes only `openLoansCsv` public, and the quoting, the formula guard and the date formatting stay private, because intentionally-public#default-unexported.
t40 (call): Moving the open-loans query out of the controller is a structural story of its own that lands before the CSV, because tidy-or-change#plan-changeset-sequence.
t41 (call): The structural move and the CSV export ship and roll back separately, because many-more-much-smaller-steps#mixed-structural-behavioral.
t42 (call): No feature flag, because flag-your-changes#decide-what-needs-flag.
t43 (call): Borrowed and due dates are turned into calendar dates in UTC, because utc-computation#utc-unless-one-zone-matters.
t44 (call): The export stores nothing and changes no state, because "Staff want to download a CSV file of all open loans".
t45 (call): Each CSV download logs one structured event saying whether it succeeded or failed, because dont-fly-blind#no-failure-signals.
t46 (call): The alert watches the share of CSV downloads that fail, not how many there are, because dont-fly-blind#vanity-metrics.
t47 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
t48 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
t49 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.
t50 (call): A request with no staff sign-in gets the same response the JSON export gives it, because "Staff reach the new export in the same way they reach the other two".
t51 (call): The staff page that links the PDF and JSON exports also links the CSV export beside them, because "Staff reach the new export in the same way they reach the other two".
t52 (call): The CSV is served at the JSON export's path with `csv` in place of `json`, because the session's pick: matches the two siblings.
t53 (call): The formula guard applies to Member and Book fields that begin with `=`, `+`, `-` or `@`, because t23.
t54 (call): The file holds every open loan, with no row limit, because "Staff can download a CSV of all open loans".

Size estimate for t49: the slice is about 300 changed lines including tests, against the limit of about 500 for ordinary application code.

That leaves two stories:
1. A structural story that moves the open-loans query into `loans`, with the PDF and JSON exports unchanged.
2. Slice 1, the walking skeleton: the CSV download.

## Question

**t55.** Which file should I write the design and stories to? I'd pick `open-loans-csv.md` in the working directory.

## Turn 3 (owner)

t55: Yes, one markdown file: `open-loans-csv.md` in the working directory is fine.

## Turn 4 (session)

Here are the two stories. The epic in the file will hold the goal, the verification and every decision t4–t56 with its source, along with assumptions A1–A3 and t25 as an open decision. I can't run the workflow:feedback step: that skill isn't available here, so there's no feedback-count line.

One more decision came up while drafting:

t56 (call): Each black-box test runs against its own fresh database, because testing__black-box-integration#scope-data-per-test.

The export lists every open loan in the library, so there's no member or tenant that a test could keep its own data under.

---

### Story 1: Keep the PDF and JSON exports listing open loans from one shared read

**Structural.** This moves the open-loans query out of the export controller into `loans.listOpen` (t32, t34). The PDF and JSON exports then read through it. Story 2 needs it so the CSV lists the same loans.

**Acceptance:**
- Every existing test passes without changes.
- With the same loans in the database, the JSON export's response body is byte-identical before and after the change.
- With the same loans in the database, the PDF export's text on every page is identical before and after the change.

Black-box: none.

**Constraints:**
- The query moves exactly as it is, with the same filter, order and fields.
- After the move, `loans.listOpen` is the only code that selects open loans.

**Notes:** the query sits in the large controller that serves both exports.

---

### Story 2: Let staff take the open loans into their spreadsheet

Slice 1, the walking skeleton.

> As a library staff member, I need the open loans as a spreadsheet file, so that I can sort, filter and annotate them in Excel or LibreOffice.

**Out of scope:**
- member numbers or contact details in the file (t24)
- choosing columns or filtering loans before download
- any change to how the PDF or JSON exports look
- moving any export to ISO dates

**Acceptance:**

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
    | name     | title            | row                                          |
    | "=1+2"   | "Harbour Lights" | '=1+2,Harbour Lights,04/03/2026,01/04/2026   |
    | "+Ann"   | "Harbour Lights" | '+Ann,Harbour Lights,04/03/2026,01/04/2026   |
    | "-Ann"   | "Harbour Lights" | '-Ann,Harbour Lights,04/03/2026,01/04/2026   |
    | "@Ann"   | "Harbour Lights" | '@Ann,Harbour Lights,04/03/2026,01/04/2026   |
    | "Nilsson" | "=SUM(1,2)"     | Nilsson,"'=SUM(1,2)",04/03/2026,01/04/2026   |
    | "Ann=Bo" | "Harbour Lights" | Ann=Bo,Harbour Lights,04/03/2026,01/04/2026  |

Scenario Outline: dates are written day first, padded to two digits
  Given member M1 "Ann"
  And book B1 "Harbour Lights"
  And loan L1 of B1 to M1, borrowed on <borrowed>, due on <due>, not returned
  When a signed-in staff member downloads the open loans as CSV
  Then the row after the header is <row>

  Examples:
    | borrowed         | due            | row                                       |
    | 4 March 2026     | 1 April 2026   | Ann,Harbour Lights,04/03/2026,01/04/2026  |
    | 1 December 2026  | 31 December 2026 | Ann,Harbour Lights,01/12/2026,31/12/2026 |
    | 31 December 2026 | 1 January 2027 | Ann,Harbour Lights,31/12/2026,01/01/2027  |
```

In the `row` columns, each cell is the exact line written to the file, without surrounding quotes.

- For the same loans, the CSV lists the same loans as the JSON export, in the same order.
- The staff page that links the PDF and JSON exports links the CSV export beside them, labelled the same way with CSV in place of the format.
- Each CSV download writes one structured log event with its outcome (success or failure) and its row count.

Black-box: the first two scenarios, which are the epic's pair. Everything else runs in unit tests of `export.openLoansCsv`.

**Constraints:**
- The file holds every open loan with no row limit; that's about 3,000 today (t54).
- If the borrowed or due dates are stored as timestamps, they become dates in UTC (t43).
- The route handler only reads `loans.listOpen`, calls `export.openLoansCsv` and sends the result. The quoting, the formula guard and the date formatting all live in that pure function (t36).

**Depends on:** Keep the PDF and JSON exports listing open loans from one shared read.

**Notes:** the CSV is served at the JSON export's path with `csv` in place of `json` (t52).

---

The two stories run in order: story 1, then story 2. Nothing can run in parallel.

**t57.** Do you approve these stories for writing to `open-loans-csv.md`? If not, what should change?

## Turn 4 (owner)

t57: Yes, approved. Write them to `open-loans-csv.md` as drafted. DONE

## Turn 5 (session)

I've written the design and both stories to `open-loans-csv.md`, exactly as you approved them. Each design decision names who made it: your answer by thread number, the strategy step it cites, your prompt's own words, or the session's pick for a choice that changes nothing staff can do.

The file has three parts:
- **Epic:** the goal sentence, what's out of scope, the verification (entry point, real Postgres, the black-box happy and unhappy scenarios, which rules are tested in unit tests) and the design decisions grouped as file format, architecture and slicing.
- **Two stories:**
  1. *Keep the PDF and JSON exports listing open loans from one shared read.* This is a structural change only: the open-loans query moves into `loans.listOpen`, and the PDF and JSON outputs must come out the same before and after.
  2. *Let staff take the open loans into their spreadsheet.* This is slice 1, the CSV download itself. It depends on story 1.
- **Dependencies:** the stories run one after the other, because both change how open loans are read.

Three things to keep in mind when someone picks these up:
- **The design rests on three assumptions about code nobody has read yet** (assumptions A1 to A3, listed in the file). They are that both exports are routes behind the staff sign-in, that an "open" loan is one that hasn't been returned, and that the repository has its own test runner. Whoever implements the stories should check those first.
- **The spreadsheet date setting (t25) is still undecided, as you asked.** It's listed under "Open decisions for the user". Staff whose Excel or LibreOffice reads dates month first will see dates misread and due dates sorted wrongly. No story waits on it.
- **The workflow:feedback step was skipped** because that skill wasn't available here, so there's no feedback-count line.

## Turn 5 (owner)

DONE

