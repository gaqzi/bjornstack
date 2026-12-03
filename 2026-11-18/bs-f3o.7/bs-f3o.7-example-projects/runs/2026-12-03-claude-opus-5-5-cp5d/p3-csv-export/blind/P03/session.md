# Session P03

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I couldn't find the app's code: the working directory is empty. Before I write any design, I need the code and the Goal from you.

**Draft Goal sentence**

> As a library staff member, I need to download all open loans as a CSV file, so that ___.

**Proposed out of scope**
- Filtering or partial exports (by member, date range, overdue only).
- Returned or closed loans.
- CSV exports of anything other than open loans (members, books, history).
- Scheduled, emailed or otherwise automatic delivery of the file.

These don't decide anything about the date format or where the export code lives. I'll take those up in the architecture phase, once I've read the code and the conventions file. Change any line by replying "t4: ...".

**Questions**

- **t1:** Why do staff want the CSV? Your request says what's in the file but not what they'll do with it. My guess is "so that they can sort and filter open loans in a spreadsheet, which the PDF and JSON don't let them do," for example to chase overdue books. Please give the one reason that matters most. That reason will decide which of your seven points describe the feature itself and which are checks on it.
- **t2:** In one sentence, what will be true once this ships that isn't true today?
- **t3:** Where is the repository? I need to read the router, the controller with the PDF and JSON exports, the loan query and the conventions file before the architecture questions. That's how I'll find how staff reach the exports, which query the "same loans" rule depends on, and the conventions file's exact wording on dates.
- **t4:** Do the out-of-scope lines above stand as written?

## Turn 1 (owner)

t1: So staff can open the open loans in Excel or LibreOffice and sort and filter them themselves, mainly to chase overdue books. The PDF and JSON don't let them do that.

t2: Staff can download every open loan as a CSV that opens cleanly in Excel or LibreOffice, alongside the existing PDF and JSON exports.

t3: You won't get the repository in this session. Work from what's in my request and these answers. Facts you can rely on: there are about 3,000 open loans at any time, and staff use Excel and LibreOffice. For dates, keep the conventions file's format (DD/MM/YYYY) for exports.

t4: Yes, they stand as written. To be explicit: there are no filters on the export, and it includes all open loans every time. Column order is member, book, borrowed date, due date.

## Turn 2 (session)

Before I draft the happy path, the verification needs some facts I can't read from code. Here is what's already settled, then the questions.

**Settled (each with its source)**

- t5 (call): The end-to-end tests are written in TypeScript, because "It is written in TypeScript on Node".
- t6 (call): The end-to-end tests run the app and a real Postgres and stub nothing, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): There are no contract tests, because guidance/index.md, testing__contract (the feature stubs no outside system).
- t8 (call): There is no shared compliance suite, because guidance/index.md, compliance-test-suites (one implementation, no stateful fake).
- t9 (call): CSV quoting, date formatting and row building are proven in unit tests, not through the endpoint, because testing#push-tests-down.
- t10 (call): Unit tests are written in TypeScript, because "It is written in TypeScript on Node".
- t11 (call): Unit tests run in the repository's existing test runner, because the session's pick: one runner per repo.
- t12 (call): No rule depends on the current time, so test loans carry fixed dates and the tests control no clock, because t4 "it includes all open loans every time".
- t13 (call): The end-to-end unhappy path is a request without a staff sign-in that gets no CSV, because testing__black-box-integration#one-happy-one-unhappy ranks data exposed first.

**Questions**

- **t14:** How do staff reach the PDF and JSON exports today? I need each one's URL and where staff click to get it. My guess is a GET route for each, such as `/loans/open.pdf` and `/loans/open.json`, linked from an "Open loans" page. If so, the CSV gets a third route next to them and a third link next to the other two. Please give the real routes and the page.
- **t15:** How are staff signed in, and what does a request without a sign-in get from the PDF export today: a redirect to a login page, a 401, or something else? The unhappy path in t13 needs the exact response.
- **t16:** What does a staff member do next with each loan row? My guess: sort by due date, pick out the overdue rows, and contact that member about that book, looking the member up in the app by name. If they need more in the row to find the right member, such as a member number or an email because two members can share a name, that changes the columns you set in t4.
- **t17:** In staff's Excel and LibreOffice, are dates read day-first, and is the list separator a comma? This matters for chasing overdue books. If the program doesn't recognise DD/MM/YYYY as a date, it keeps it as text, and sorting by due date then sorts by day of the month. If the list separator is a semicolon, Excel puts each whole row into one column when the file is double-clicked. Please answer: (a) day-first and comma, (b) something else, which, or (c) unknown or mixed across staff.

## Turn 2 (owner)

t14: Yes, both are linked from the "Open loans" page, side by side; I don't remember the exact paths, so take them from the controller. The CSV gets a third link next to those two.

t15: Staff sign in to the app with their own account. I don't know offhand what the PDF export returns without a sign-in, so read it from the code. The CSV should do the same thing the PDF does.

t16: Your guess is right: they sort by due date, pick out the overdue rows, and contact the member about the book, looking the member up in the app by name. Keep the four columns as set: member, book, borrowed date, due date.

t17: (c). Staff's spreadsheet locale and list separator are not decided yet, so leave that to the session's rules or a later decision. Whatever the locale, the export dates stay in the conventions file's DD/MM/YYYY format.

## Turn 3 (session)

I don't have the controller: no repository was shared in this session (t3). So I've stated the routes and the signed-out response as calls that point the implementer at the PDF export in the code, rather than as paths I made up.

**Settled from your answers**

- t18 (call): Staff reach the CSV with a GET request, through a third link beside the PDF and JSON links on the "Open loans" page, because t14 "The CSV gets a third link next to those two".
- t19 (call): The CSV route's path and its link text follow the PDF export's, with csv in place of pdf, because t14 "take them from the controller".
- t20 (call): A request without a sign-in gets the same response the PDF export gives one, because t15 "The CSV should do the same thing the PDF does".
- t21 (call): Fields are separated by commas, because the session's pick, owner deferred: both programs open comma-separated files.
- t22 (call): Dates are written as DD/MM/YYYY, because t17 "the export dates stay in the conventions file's DD/MM/YYYY format".
- t23 (call): End-to-end checks find each test's own loans by their member and book names and don't assume the file holds nothing else, because testing__black-box-integration#scope-data-per-test.

The design will also record one risk, because t17 leaves the locale undecided: in a spreadsheet that doesn't read dates day-first, the date columns may open as text and then sort by day of the month.

**Draft happy and unhappy paths** (the feature's definition of done; the header row is left to the stories):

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

- **t24:** Do you approve these two scenarios as the feature's happy and unhappy paths? Once you do, I'll put the architecture questions to you (where the export code lives, how the CSV shares the loan query with the other two exports, and similar).

## Turn 3 (owner)

t24: Yes, I approve both scenarios as the happy and unhappy paths. Go ahead with the architecture questions.

## Turn 4 (session)

Here is the architecture. The calls are already settled by a source, and you can rework any of them with "t<n>: ...". The questions come after them.

**Calls**

*Structure*
- t25 (call): The feature belongs to one capability, the list of open loans and its exports, because domain-first-packaging#identify-domains.
- t26 (call): Before the CSV, a separate structural story moves the open-loans query out of the large controller into the t25 capability, with PDF and JSON reading it unchanged, because tidy-or-change#find-structural-obstacles.
- t27 (call): Only that query moves; PDF and JSON rendering stay in the controller, because tidy-or-change#find-structural-obstacles; not a wider tidy: "while I'm here" is excluded.
- t28 (call): The structural story first adds tests that pin the JSON body and the loans the PDF lists, and those tests pass before and after the move, because "The existing PDF and JSON exports keep behaving exactly as they do now".
- t29 (call): All three exports read open loans only through the moved query, because boundary-communication#single-owner.
- t30 (call): No export queries the loans tables directly, because boundary-communication#remove-back-doors.
- t31 (call): A pure function takes the open loans and returns the CSV text, because compute-or-coordinate#logic-apart-from-collaborators.
- t32 (call): The CSV route handler is given the open-loans query already set up, and it only fetches, renders and sends, because testing__unit#collaborators-received-set-up.
- t33 (call): The three exports share only the query; each keeps its own rendering, because earned-abstraction#evaluate-at-three; not a shared renderer: formats differ in shape.
- t34 (call): The capability exports only the query and the CSV function, because intentionally-public#promote-on-concrete-need.

*Runtime*
- t35 (call): The feature stores and changes nothing, so a download that stops is simply requested again, because "Staff can download a CSV of all open loans".
- t36 (call): No new failure identity is added, because failure-identity#give-failure-identity.
- t37 (call): A failed read of loans gets the same response the PDF export gives on a failure, because t15 "The CSV should do the same thing the PDF does".
- t38 (call): Each CSV request logs its status, the number of loans written and its duration through the app's existing logging, because dont-fly-blind#no-failure-signals; not a download count: that's a vanity metric.
- t39 (call): The whole file is built in memory and sent in one response, because t3 "about 3,000 open loans"; not streamed: 3,000 rows fit easily.

*File format*
- t40 (call): The member column holds the member's name, because "Some book titles and member names contain commas".
- t41 (call): The book column holds the book's title, because "Some book titles and member names contain commas".
- t42 (call): Every field is wrapped in double quotes, with any quote inside doubled, because "including when titles or names contain commas, quotes or line breaks"; not quoting only when needed: one rule, fewer cases.
- t43 (call): A line break inside a field stays inside its quotes, because "including when titles or names contain commas, quotes or line breaks".
- t44 (call): Each row ends with CRLF, because the session's pick: the CSV standard's row separator.
- t45 (call): The file is UTF-8 with a byte order mark, because "The file opens correctly in a spreadsheet program"; not plain UTF-8: Excel misreads non-ASCII letters.
- t46 (call): With no open loans, the file holds only the header row, because "The file has a header row, then one row per loan".
- t47 (call): Rows come in the order the shared query returns them, because the session's pick: staff sort it themselves.
- t48 (call): The response's content type is text/csv, because the session's pick: the standard type for CSV.
- t49 (call): The file comes as a download, with a file name that follows the PDF export's, with csv in place of pdf, because t14 "take them from the controller".
- t50 (call): DD/MM/YYYY is followed with no migration suggested, because recorded-old-forms#old-form-follows-record.

*Delivery and slicing*
- t51 (call): The structural change and the CSV ship as separate changes, each reversible on its own, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t52 (call): No feature flag is used, because flag-your-changes#decide-what-needs-flag (a new route is opt-in).
- t53 (call): The design's reasoning is kept in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t54 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t55 (call): The CSV is one vertical slice, landing after the structural story, because thin-vertical-slice#one-slice-not-split.

Size estimate for t55: about 300 changed lines, against about 500.

**Questions**

- **t56:** What should the t25 capability's package be called?
  - `openLoans`: says exactly what the three exports cover, but makes the CSV function inside look narrower than it is.
  - `loans`: the word staff use, but it's wider than this feature and may collide with existing lending code.
  - `circulation`: the library's own term for lending and returns, but staff may not say it, and it's wider still.
  - `loanReports`: says the output is for staff to read, but "report" suggests totals and summaries.
  - `loanExports`: says what staff download, but it names the act rather than what the package is responsible for.

  I'd pick `openLoans`, per domain-first-packaging#name-for-domain: it names exactly what the package is responsible for.
- **t57:** Are borrowed and due stored as calendar dates with no time, or as timestamps?
- **t58:** This assumes "timestamps" in t57. Which zone decides the date staff read for a loan? My pick is whichever zone the PDF export uses today, so the CSV and the PDF show the same date for the same loan.
- **t59:** A name or title that starts with `=`, `+`, `-` or `@` can run as a formula when the file is opened in a spreadsheet. The options:
  - (a) Put an apostrophe in front of such a value so it opens as text. Staff may see the apostrophe in LibreOffice.
  - (b) Write values exactly as stored.

  I'd pick (a).
- **t60:** What should the header row say?
  - (a) `Member`, `Book`, `Borrowed date`, `Due date`.
  - (b) `Member`, `Book`, `Borrowed (DD/MM/YYYY)`, `Due (DD/MM/YYYY)`.

  I'd pick (b). With the locale unknown (t17), it tells staff how to read 03/04/2026.

## Turn 4 (owner)

t56: Your call, tell me what you pick and why.

t57: Calendar dates with no time.

t58: Doesn't apply, since they're plain dates. The zone isn't decided yet, so leave it to your rules or a later decision.

t59: (a). Staff can live with an apostrophe in LibreOffice.

t60: (b).

## Turn 5 (session)

I've taken the remaining calls from your answers, and the two stories are drafted below for your review.

- t61 (call): The capability's package is `openLoans`, because the session's pick, owner deferred: it names exactly what the package is responsible for, the loans that are out right now, without taking in lending and returns the way `loans` or `circulation` would.
- t62 (call): Borrowed and due dates are written as calendar dates with no zone conversion, because t57 "Calendar dates with no time".
- t63 (call): The query is exported as `openLoans.list`, because domain-first-packaging#exports-extend-package-name.
- t64 (call): The CSV function is exported as `openLoans.toCsv`, because domain-first-packaging#exports-extend-package-name.

Two gaps:
- **No code was read.** No repository was available, so routes, the sign-in response and the existing query are pointed at ("as the PDF export does") rather than named.
- **The feedback check wasn't run.** The workflow:feedback skill isn't available in this session, so its counts line is missing.

---

### Story 1: Keep the PDF and JSON exports unchanged while their loan query moves out

Structural: this moves the open-loans query out of the large controller into `openLoans.list`, so that Story 2 can list the same loans. Behaviour does not change.

Acceptance:
- Every test that existed before the change passes unchanged.
- For a fixed set of open and returned loans, the JSON export's body is identical before and after the move.
- For the same set, the loans the PDF export lists (member, book, dates and order) are identical before and after the move.

Black-box: the JSON and PDF checks above, through their existing routes.

Constraints: The PDF and JSON handlers get open loans only from `openLoans.list`, and nothing else in the controller queries the loans tables.

### Story 2: Download the open loans as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in Excel or LibreOffice to chase overdue books.

Out of scope: filters, returned loans, and columns other than member, book, borrowed date and due date.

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

- The "Open loans" page shows the CSV link beside the PDF and JSON links, with link text in the same style as theirs.
- The file starts with a UTF-8 byte order mark.
- Every field is in double quotes, with any quote inside it doubled, and each row ends with CRLF.
- The download's file name follows the PDF export's, with csv in place of pdf.
- A failed read of loans gets the same response the PDF export gives on a failure.

Black-box: the first and last scenarios, the epic's pair.

Constraints:
- The CSV gets its loans only from `openLoans.list`, the query the PDF and JSON exports read.
- Each CSV request logs its status, the number of loans written and its duration.

Depends on: Story 1.

**Dependencies:** Story 1, then Story 2. Nothing runs in parallel, because both change the controller.

**Recorded risk (t17):** with the spreadsheet locale undecided, a program that doesn't read dates day-first may open the date columns as text. The header's "(DD/MM/YYYY)" tells staff how to read them.

---

- **t65:** What should the markdown file be called? I'd pick `open-loans-csv-export.md` in the working directory.
- **t66:** Do you approve these two stories as drafted, or do you want changes before I write the file?

## Turn 5 (owner)

t65: Your call on the name, tell me what you pick and why; I just want one markdown file.
t66: Approved as drafted, go ahead and write the file.

## Turn 6 (session)

I've written the design and the two approved stories to one file, `open-loans-csv-export.md`. I picked that name because it names the feature the file covers.

**What's in it:**
- **Epic:** the Goal sentence, your answer to what's true once it ships, the out-of-scope lines, and the facts you gave me (about 3,000 open loans; staff use Excel and LibreOffice).
- **Verification:** a table with what was decided and its source for each point, then the happy and unhappy scenarios you approved.
- **Design:** every choice as a row with its thread number, what was decided and who decided it. That is a strategy step such as `boundary-communication#single-owner`, your answer quoted (t14, t15, t17, t57, t59, t60), the prompt's words, or "the session's pick". The two choices you handed back are marked "owner deferred": the `openLoans` package name (t56) and comma separators (t17).
- **Story 1 (structural):** moves the open-loans query out of the large controller, with the PDF and JSON output pinned so it stays the same before and after the move.
- **Story 2 (the CSV itself):** depends on Story 1. The two run one after the other because both change the controller.

**Gaps to know about:**
- **No code was read.** The routes, the response without a sign-in, the file name and how a loan counts as open all point at "what the PDF export does" rather than naming it. The implementer has to read those from the controller.
- **Spreadsheet locale is still open.** The file records a risk from t17: on a computer whose spreadsheet doesn't read dates day-first, the date columns may open as text and sort wrongly. The "(DD/MM/YYYY)" in the header tells staff how to read the dates, but it doesn't fix sorting.
- **The workflow:feedback check wasn't run.** That skill isn't available in this session, so its summary line is missing.

## Turn 6 (owner)

DONE

