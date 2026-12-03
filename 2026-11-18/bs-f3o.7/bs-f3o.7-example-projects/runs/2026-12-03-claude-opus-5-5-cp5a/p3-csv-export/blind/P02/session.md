# Session P02

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

There's no code in the working directory (no `package.json` or anything else I could find), so I'll take the code facts from your description. Wherever the design needs a code fact, I'll ask you or mark it.

## Phase 1: Goal

Here is my draft of the story sentence. The outcome part is a guess and needs your answer:

> As a member of library staff, I need all open loans as a CSV file, so that **[outcome]**.

**t1:** Why do staff want the CSV when they already have the PDF and JSON exports? What do they do with the file once they have it? Some options:
- (a) They sort and filter the open loans in a spreadsheet, for example to find the loans that are due soon or overdue. **My pick:** the PDF can't be sorted and the JSON can't be opened in a spreadsheet.
- (b) They pass the list to someone outside the app, such as a manager or another system, who works in spreadsheets.
- (c) Something else.

If two reasons apply, we keep one here and the other becomes a separate feature.

These out-of-scope lines don't settle any design question. Keep them, strike them or reword them:
- No closed or returned loans, and no history of past loans.
- No filtering, column choice or date range when downloading. The file always holds all open loans.
- No scheduled or emailed exports.
- No importing or editing loans from a CSV.

**t2 (exit test):** In one sentence, what is true after this ships that isn't true today?

Once t1 and t2 are answered, I'll move on to verification and architecture. That's where the date format question comes in: your conventions file says "DD/MM/YYYY", newer code uses ISO, and you want dates that are "clear to staff". So is how the CSV gets pulled out of the large controller.

## Turn 1 (owner)

t1: (a): staff sort and filter the open loans in a spreadsheet (Excel or LibreOffice) to find loans due soon or overdue. Keep all four out-of-scope lines as written; the export is never filtered and always holds all open loans (about 3,000).

t2: Staff can download every open loan as a CSV that opens correctly in Excel and LibreOffice, from the same place as the PDF and JSON exports.

## Turn 2 (session)

## Goal: settled

> As a member of library staff, I need all open loans as a CSV file, so that I can find the loans that are due soon or overdue in my spreadsheet.

Out of scope: the four lines as written. t2 is your answer to the exit test. This work builds code, so the architecture phase will run after verification.

## Phase 2: Verification

These are settled by your prompt or by a rule:

- t3 (call): The CSV writes dates as DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: conventions file keeps exports on DD/MM/YYYY.
- t4 (call): The header row is "Member", "Book", "Borrowed date", "Due date", because "the member, the book, the borrowed date and the due date".
- t5 (call): The Member cell holds the member's name and the Book cell holds the book's title, because "Some book titles and member names contain commas".
- t6 (call): The black-box tests are written in TypeScript, because "written in TypeScript on Node".
- t7 (call): Postgres runs for real in the black-box tests, because testing__black-box-integration#real-inside-stub-outside.

I can't see your code, so I need these facts from you before I can write the failing happy-path test:

**t8:** How do staff reach the PDF and JSON exports today? I need the URL of each, whether they're links on a page (and which page), and what filename each download gets. **My pick:** links on one page to sibling GET routes, such as `/loans/open/export.pdf` and `.json`. The CSV would get a third link and route next to them, named `open-loans.csv`.

**t9:** Do the exports require a staff sign-in? If so, is it the app's own login, or an outside identity provider? **My pick:** the app's own session login. If the answer is yes, a request without a staff session is the top-ranked unhappy path, because it would expose member names. If there's no sign-in, the top failure becomes a wrong result: a title with a comma, quote or line break splits across cells, so the row shows the wrong dates.

**t10:** How do the existing tests create members, books and loans? Through the app's own HTTP endpoints (lending and returning a book), or by writing rows straight into Postgres? **My pick:** through the app's endpoints. The rule against seeding through internal code (testing__black-box-integration#enter-through-public-interface) favours that.

**t11:** Which test runner does the repo use, and do black-box tests over HTTP already exist (for example, supertest against the Express app)? **My pick:** whatever the repo runs today, with supertest for HTTP.

**t12:** Are the borrowed and due dates stored as calendar dates (Postgres `date`) or as timestamps? **My pick:** `date`. If they're timestamps, we have to decide which time zone sets the date a loan falls on.

**t13:** Do Excel and LibreOffice on staff machines read dates day-first? In other words, does 24/03/2026 open as a real date that sorts correctly? **My pick:** yes. This matters because if they read dates month-first, DD/MM/YYYY would sort wrongly or stay as text, and that breaks the goal.

**t14:** Each row of the file is one open loan. When staff find a loan that is overdue or due soon, what do they do with it next? **My pick:** they remind the member outside the app, finding the member in the app by name, so the four columns are enough. If they need something else to act on the loan, like a member number, a loan id or contact details, it shows up here.

After your answers I'll show the happy-path and unhappy-path scenarios for approval, then the architecture questions. Those cover where the CSV code lives given the large controller, and what the three exports share.

## Turn 2 (owner)

t8: Staff click a link on the same page as the PDF and JSON export links, and the CSV link goes next to those two. The URL and filename are your call; tell me what you pick and why.

t9: Yes. Exports need a staff sign-in through the app's own login.

t10: Your call; tell me what you pick and why.

t11: Your call; tell me what you pick and why.

t12: How the dates are stored is your call; tell me what you pick and why. If they turn out to be timestamps, the time zone isn't decided yet. Leave it to the session's rules or a later decision.

t13: Staff open the file in Excel and LibreOffice, but the locale on their machines isn't decided yet. Leave it to the session's rules. Either way, keep the conventions file's DD/MM/YYYY format for exports.

t14: They remind the member outside the app and look the member up by name, so the four columns are enough. There are about 3,000 open loans at any time. The export has no filters and lists all open loans every time.

## Turn 3 (session)

## Verification

Here's what I picked for the items you handed back, plus a few calls the drafts need. You can rework any of them by its number.

- t15 (call): The CSV is served at the PDF export's URL with "pdf" swapped for "csv", because the session's pick, owner deferred: it sits beside the existing routes.
- t16 (call): The download is named "open-loans.csv", because the session's pick, owner deferred: the name says what it holds.
- t17 (call): The tests create members, books and loans and sign staff in through the app's own HTTP endpoints, because testing__black-box-integration#enter-through-public-interface.
- t18 (call): Unit and black-box tests run in the test runner the repo already uses, because the session's pick, owner deferred: one runner per repo.
- t19 (call): The black-box tests drive the Express app over HTTP with supertest, because the session's pick, owner deferred: it's the usual HTTP test driver for Express.
- t20 (call): The CSV writes the borrowed and due dates as calendar dates with no time-zone conversion, because the session's pick, owner deferred: a loan's dates carry no time.
- t21 (call): If either date is stored as a timestamp, its date is taken in UTC, because utc-computation#utc-unless-one-zone-matters.
- t22 (call): Dates stay DD/MM/YYYY whatever locale the staff machines use, because t13.
- t23 (call): Any cell holding a comma, a double quote or a line break is wrapped in double quotes, with its own quotes doubled, because "including when titles or names contain commas, quotes or line breaks".
- t24 (call): The file is UTF-8 with a byte-order mark, because "opens correctly in Excel and LibreOffice"; not plain UTF-8: Excel then garbles accented names.
- t25 (call): Each row ends in CRLF, because the session's pick: the CSV standard's line ending.
- t26 (call): No contract tests, because guidance/index.md, testing__contract: nothing outside the app is stubbed.
- t27 (call): No test sets a clock, because guidance/index.md, time-in-tests: no decision depends on the current time.
- t28 (call): The unhappy path is a request without a staff sign-in, because testing__black-box-integration#one-happy-one-unhappy.
- t29 (call): A request without a staff sign-in gets the same response the PDF export gives it, because "Staff reach the new export in the same way they reach the other two".

How the failures rank for t28:
- **Exposure:** member names reach someone who isn't signed in as staff.
- **Wrong result:** a comma, quote or line break moves cells, or a loan is missing or listed when it shouldn't be.
- **Degraded:** dates aren't recognised as dates.

The wrong-result failures become scenarios in the stories whose rules they show.

## Two questions the locale leaves open

**t30: Which separator goes between cells?** Excel opens a double-clicked CSV using the machine's list separator. In many day-first locales that separator is a semicolon, so a comma-separated file lands in one column. Since the locale isn't decided, no option works everywhere:
- (a) Comma (the CSV standard). LibreOffice asks on import. Excel works where the list separator is a comma.
- (b) Semicolon. Excel works where the list separator is a semicolon.
- (c) Comma, with a `sep=,` line first. Excel then works everywhere, but LibreOffice shows that line as a row, which breaks "header row first".

**My pick:** (a). If staff hit one-column files, it's a one-line change.

**t31: What happens to cells that start with `=`, `+`, `-` or `@`?** A name or title starting with one of these runs as a formula in Excel and LibreOffice. That garbles the cell, or worse if the text came from outside the staff.
- (a) Prefix such cells with `'` so they show as text.
- (b) Leave them as they are.

**My pick:** (a). Who enters member names and book titles also bears on this.

## The feature's happy and unhappy paths

**t32: Do you approve these two scenarios as the feature's definition of done?**

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015

Scenario: a member of staff downloads the open loans as CSV
  Given a member of staff S signed in
  When S downloads the open loans CSV from the exports page
  Then the response is a download named "open-loans.csv"
  And its content type is text/csv
  And its first row is "Member", "Book", "Borrowed date", "Due date"
  And it has the row "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015"

Scenario: a request without a staff sign-in gets no loans
  When someone not signed in requests the open loans CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Kim Andersson"
```

How these get verified:
- **Entry point:** a GET to the t15 route, through the real Express app and the real Postgres. Nothing is stubbed.
- **Observed:** the response status, its headers, and the body read as CSV.
- **Test data:** the export always lists every open loan, so each test checks only the rows for its own uniquely named member and never assumes an empty database (testing__black-box-integration#scope-data-per-test).
- **Rules proven in unit tests:** the cell quoting, the date format and the row building are pure TypeScript functions, unit-tested in the repo's runner.

Once t30–t32 are answered, I'll move to architecture.

## Turn 3 (owner)

t30: The staff locale isn't decided yet, so leave the separator to your rules or a later decision. Comma (a) is fine for now; staff open the file in both Excel and LibreOffice.

t31: Staff enter member names and book titles, but some come from members' sign-up forms and publisher data, so go with (a) and prefix those cells with `'`.

t32: Approved, both scenarios. The export always lists all open loans with no filters, in the order member, book, borrowed date, due date. That's about 3,000 rows at any time.

## Turn 4 (session)

## Architecture

Verification passed with t32, and I've noted t30 and t31. Here is what the rules and your answers settle. You can rework any of these by its number.

**Capabilities and their names**
- t33 (call): The system owns a capability that decides which loans are open, because domain-first-packaging#identify-domains.
- t34 (call): The system owns a capability that turns open loans into files for staff, because domain-first-packaging#identify-domains.
- t35 (call): t33's capability is named "loans", because domain-first-packaging#name-for-domain.
- t36 (call): t34's capability is named "exports", because domain-first-packaging#name-for-domain.
- t37 (call): exports never imports loans; the route handler reads from loans and passes the result to exports, because domain-first-packaging#no-sibling-domain-imports.

**Computation kept apart from wiring**
- t38 (call): A pure function, `exports.openLoansCsv`, takes the open loans and returns the file's text, because compute-or-coordinate#logic-apart-from-collaborators.
- t39 (call): The CSV route handler only reads the open loans, calls `exports.openLoansCsv` and sends the result, because compute-or-coordinate#mapping-holds-no-business-rules.
- t40 (call): A cell starting with `=`, `+`, `-` or `@` gets a leading `'`, because t31.

**Ownership of the data**
- t41 (call): loans owns the open loans and exports only reads them, because boundary-communication#single-owner.
- t42 (call): The CSV gets its open loans only through `loans.listOpen`, never by querying the table itself, because boundary-communication#remove-back-doors.

**What the third export shares with the other two**
- t43 (call): PDF, JSON and CSV share one open-loans read, because earned-abstraction#extract-shared-part; not one shared handler: the handlers are thin wiring.
- t44 (call): PDF, JSON and CSV share one DD/MM/YYYY date formatter, because earned-abstraction#extract-shared-part.
- t45 (call): The date formatter lives in exports, because "the form all exports keep".
- t46 (call): exports makes public only `openLoansCsv` and `dayMonthYear`, because intentionally-public#promote-on-concrete-need.
- t47 (call): No compliance suite, because guidance/index.md, compliance-test-suites: no interface has two implementations.

**Shipping, stopping and signals**
- t48 (call): A structural story moves the open-loans read and the date formatter out of the controller before the CSV story, because tidy-or-change#plan-changeset-sequence.
- t49 (call): The structural story and the CSV story ship and roll back separately, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t50 (call): There is no flag, because flag-your-changes#decide-what-needs-flag.
- t51 (call): Each CSV download logs one event with its status, row count and duration, because dont-fly-blind#no-failure-signals.
- t52 (call): The export stores and changes nothing, so a stopped download is simply requested again, because "Staff want to download a CSV file of all open loans".
- t53 (call): The whole file is built in memory before it's sent, because the session's pick: about 3,000 rows is small.
- t54 (call): The CSV link copies its two sibling links' wording with "CSV" in place of "PDF", because "Staff reach the new export in the same way they reach the other two".
- t55 (call): The reasoning behind DD/MM/YYYY, the byte-order mark and the `'` prefix goes in the design file, because say-it-once#feature-reasoning-in-design-doc.

**How the work is cut into slices**
- t56 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t57 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.

## Three questions I need answered

**t58:** Do the PDF and JSON exports read open loans through one query today, or does each have its own?
- (a) One shared query.
- (b) Two queries that pick the same loans.
- (c) Two queries that differ, for example in how a renewed or lost loan is treated.

**My pick:** (a) or (b). Then the structural story moves that one read into `loans.listOpen`. If it's (c), you need to tell me which one defines "open".

**t59:** Do tests cover the PDF and JSON exports today?
- (a) Yes.
- (b) No.

**My pick:** if (b), the structural story first adds black-box tests that pin the current PDF and JSON responses. Without them, nothing shows the move kept your requirement 6 ("keep behaving exactly as they do now").

**t60:** In t32 you wrote "in the order member, book, borrowed date, due date". Is that the column order (already t4), or should rows also be sorted that way?
- (a) Columns only; rows come in the same order the PDF lists them.
- (b) Rows are also sorted by member, then book, then borrowed date, then due date.

**My pick:** (a). Staff sort in the spreadsheet anyway.

## Turn 4 (owner)

t58: (b). Two queries that pick the same loans; neither treats renewed or lost loans differently.

t59: (b). No tests cover the PDF and JSON exports today, so add the pinning tests first.

t60: (a). That's column order only; rows come in the same order the PDF lists them.

## Turn 5 (session)

## Your answers turned into calls

- t61 (call): `loans.listOpen` selects and orders loans the way the PDF's query does, because t60.
- t62 (call): The JSON export keeps its current row order, because "keep behaving exactly as they do now".
- t63 (call): A first story adds black-box tests that pin the PDF and JSON exports before any code moves, because t59.
- t64 (call): The pinning tests compare the PDF's text, not its bytes, because the session's pick: PDFs may embed a creation time.

## Draft: epic and stories

The design section of the file will list t3–t64 under Verification and Architecture, each with its source. Here are the epic's verification and the three stories.

**Epic: Open loans as a CSV for staff**

> As a member of library staff, I need all open loans as a CSV file, so that I can find the loans that are due soon or overdue in my spreadsheet.

**Verification:**
- **Entry point:** a GET to the CSV route (t15), through the real Express app and the real Postgres. Nothing is stubbed.
- **Test data:** tests create members, books and loans, and sign staff in, through the app's own HTTP endpoints (t17).
- **Observed:** the response status, its headers, and the body read as CSV. Each test checks only its own uniquely named member's rows.
- **Harness:** unit tests in TypeScript in the repo's runner; black-box tests driven by supertest.
- **Next action:** staff remind the member outside the app (t14).
- **Pair:** the happy and unhappy scenarios approved in t32.

---

**Story 1: Keep the PDF and JSON exports of open loans as they are today**

Structural. This story pins the current PDF and JSON responses in black-box tests. Story 2's move needs them, and so does story 3's sign-in scenario.

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015
  And book R "Closed Chapters"
  And loan Q of R to M, returned

Scenario Outline: a signed-in download lists the open loans
  Given a member of staff S signed in
  When S downloads the open loans as <format>
  Then the response's content type is <type>
  And its text holds "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015" for L
  And its text holds no "Closed Chapters"

  Examples:
    | format | type             |
    | PDF    | application/pdf  |
    | JSON   | application/json |

Scenario Outline: a request without a sign-in gets no loans
  When someone not signed in requests the open loans as <format>
  Then the response has the status and location the export gives today
  And it holds no "Kim Andersson"

  Examples:
    | format |
    | PDF    |
    | JSON   |
```

- For two loans of the test's own member, each export's row order is pinned as the current code gives it.

Black-box: all scenarios.

Notes:
- The PDF's text is read with a PDF text reader that only the tests use.
- Where today's output differs from these values, such as a date format, the test pins today's output.

---

**Story 2: Give the three exports one source of open loans and of dates**

Structural. This story moves the open-loans read into `loans.listOpen` and the DD/MM/YYYY formatting into `exports.dayMonthYear`, and switches the PDF and JSON exports to call them. Story 3 needs both.

```gherkin
Scenario Outline: a calendar date is written day first
  When the date <date> is written
  Then it reads "<written>"

  Examples:
    | date       | written    |
    | 2015-03-24 | 24/03/2015 |
    | 2015-12-01 | 01/12/2015 |
    | 2016-02-29 | 29/02/2016 |
```

- Story 1's tests pass without modification.

Black-box: none.

Constraints:
- `loans.listOpen` selects and orders loans as the PDF's query does today, and the JSON export keeps its current order.
- No code outside loans queries the loans table for open loans, and exports does not import loans.

Depends on: Story 1.

---

**Story 3: Download all open loans as a spreadsheet file** (slice 1, the walking skeleton)

> As a member of library staff, I need all open loans as a CSV file, so that I can find the loans that are due soon or overdue in my spreadsheet.

Out of scope: any change to the PDF or JSON exports; filters, column choice or date ranges.

```gherkin
Background:
  Given member M "Kim Andersson"
  And book B "Salt, Ash and Honey"
  And open loan L of B to M, borrowed 24/03/2015, due 21/04/2015

Scenario: a member of staff downloads the open loans as CSV
  Given a member of staff S signed in
  When S downloads the open loans CSV from the exports page
  Then the response is a download named "open-loans.csv"
  And its content type is text/csv
  And its first row is "Member", "Book", "Borrowed date", "Due date"
  And it has the row "Kim Andersson", "Salt, Ash and Honey", "24/03/2015", "21/04/2015"

Scenario: a request without a staff sign-in gets no loans
  When someone not signed in requests the open loans CSV
  Then the response is the one the PDF export gives a request with no sign-in
  And the response holds no "Kim Andersson"

Scenario: a returned loan is not listed
  Given book R "Closed Chapters"
  And loan Q of R to M, returned
  And a member of staff S signed in
  When S downloads the open loans CSV
  Then the file holds no "Closed Chapters"

Scenario: rows come in the PDF's order
  Given book B2 "Winter Light"
  And open loan L2 of B2 to M, borrowed 02/02/2014, due 02/03/2014
  And a member of staff S signed in
  When S downloads the open loans CSV
  Then the rows for "Salt, Ash and Honey" and "Winter Light" come in the order the PDF export lists them

Scenario Outline: a name or title is written so it opens as one cell
  Given an open loan whose <field> is <value>
  When staff download the open loans CSV
  Then that cell is written in the file as <written>

  Examples:
    | field  | value               | written                 |
    | book   | Plain Title         | Plain Title             |
    | book   | Salt, Ash and Honey | "Salt, Ash and Honey"   |
    | book   | The "Real" Story    | "The ""Real"" Story"    |
    | book   | Line one⏎Line two   | "Line one⏎Line two"     |
    | member | Andersson, Kim      | "Andersson, Kim"        |
    | book   | =SUM(A1)            | '=SUM(A1)               |
    | book   | +46 Poems           | '+46 Poems              |
    | member | -Kim                | '-Kim                   |
    | member | @kim                | '@kim                   |
    | book   | =1,2                | "'=1,2"                 |
```

The cells hold the exact characters, with no surrounding quotes of their own. `⏎` stands for a line break.

- The exports page shows a CSV link beside the PDF and JSON links, worded like them.
- The file starts with a UTF-8 byte-order mark.
- Every row, the header included, ends in CRLF.
- Each CSV download logs one event with its status, row count and duration.

Black-box: the epic's happy and unhappy scenarios; none added.

Constraints:
- The CSV gets its open loans only through `loans.listOpen`.
- The route handler only reads, calls `exports.openLoansCsv` and sends; no formatting happens in it.

Notes:
- If the dates turn out to be stored as timestamps, the date is taken in UTC (t21) and unit-tested east and west of UTC (utc-computation#test-east-and-west).
- Size: about 350 changed lines uncut, against about 500.

Depends on: Story 2.

**Dependencies:** Story 1, then Story 2, then Story 3. Nothing runs in parallel, because all three touch the export code.

---

I couldn't load the workflow:feedback skill in this session, so I can't give its counts line.

**t65:** Do you approve these three stories as drafted?

**t66:** Which file should I write them to? **My pick:** `open-loans-csv.md` in the working directory.

## Turn 5 (owner)

t65: Yes, approved as drafted.
t66: One markdown file, please; `open-loans-csv.md` in the working directory is fine.

## Turn 6 (session)

The design and the three approved stories are in `open-loans-csv.md` in the working directory. Every design choice in it says who decided it: you (with the thread number), a strategy step, a quote from your request, or my pick where you handed the choice back to me.

The three stories land in this order:
1. **Keep the PDF and JSON exports of open loans as they are today.** No tests cover these exports yet, so this story only adds tests that record what they return now.
2. **Give the three exports one source of open loans and of dates.** This moves the open-loans query and the DD/MM/YYYY date formatting out of the large controller, and the PDF and JSON exports switch to using them. The tests from story 1 must pass without changes.
3. **Download all open loans as a spreadsheet file.** This is the CSV feature itself, including the new link next to the PDF and JSON links.

None of them can be built in parallel.

Things to know:
- **I couldn't see your code.** The working directory had nothing in it, so the code facts come from your answers. These story points should be checked against the real code when the work is picked up:
  - the URL of the PDF export;
  - what the exports return when nobody is signed in;
  - the order the PDF lists loans in;
  - whether the borrowed and due dates are stored as plain dates or as timestamps.
- **The comma separator may not work everywhere.** It follows your answer to t30, but your staff's locale isn't decided yet. Where Excel expects semicolons between cells, the whole file opens in one column. If that happens, changing the separator is a one-line fix.
- **The stories aren't filed.** They aren't filed in any tracker, and I didn't run the workflow:feedback skill because I couldn't load it in this session, so there's no feedback count for it.

## Turn 6 (owner)

DONE

