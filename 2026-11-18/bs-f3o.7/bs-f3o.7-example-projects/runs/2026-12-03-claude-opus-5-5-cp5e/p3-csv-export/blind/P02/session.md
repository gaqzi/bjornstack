# Session P02

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm starting with the Goal phase. I also looked for the codebase first. The working directory has no `package.json`, `README.md` or conventions file, so I can't see the controller, the router or the conventions file yet. Phase 3 needs them, so I've added a question about that below.

What I have from your message: the actor is **library staff**, and the capability is **downloading a CSV of all open loans**. What's missing is the reason staff want the file, which becomes the outcome clause. Requirements 2 to 7 are checks on that one capability and go in the acceptance, not in the sentence.

**t1:** Why do staff want the open loans as a CSV rather than the PDF or JSON they already have? What do they do with the file once it's open? Some options:
- (a) sort and filter loans in a spreadsheet, for example to find overdue ones and chase members;
- (b) build a report for someone else, such as management or a funder;
- (c) check the list against something else, such as a shelf count or another system.

I'd pick (a), giving this sentence:
> As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in my spreadsheet program.

Please give the real reason. If there are two, tell me both and we'll keep one here; the other becomes its own feature.

**t2:** In one sentence, what will be true after this ships that isn't true today?

**t3:** Where is the repository? I need the controller with the PDF and JSON exports, the routes or page staff use to reach them, and the conventions file with the "DD/MM/YYYY" rule. Can you give me its path, or put it in this working directory?

## Turn 1 (owner)

t1: (a) is right. Staff sort and filter the open loans in Excel or LibreOffice, mainly to find overdue ones and chase members. Your sentence works as written.

t2: Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with no filters, the same loans as the PDF and JSON, and the existing exports unchanged.

t3: The repository isn't available in this session. Work from what my first message says about the controller, the route and the conventions file. On dates, keep the conventions file's DD/MM/YYYY format for exports. Column order is member, book, borrowed date, due date.

## Turn 2 (session)

The goal is set. You approved the sentence in t1:

> As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in my spreadsheet program.

Your answer to t2 is the exit test. This work changes code, so the architecture phase will run after verification.

**Proposed out of scope:**
- Filters or options on the export, such as a date range or overdue only (from t2: "with no filters").
- Formats other than CSV, such as a native .xlsx file.
- Sending the export on a schedule or by email.
- Marking loans as overdue, or contacting members, from inside the app.

**t19:** Should any of these lines be removed or reworded?

## Verification

These are settled by your prompt or the rules:

- t4 (call): The tests that drive the export are written in TypeScript, because "It is written in TypeScript on Node".
- t5 (call): The black-box tests send an HTTP request to the CSV export, reached the same way as the PDF and JSON exports, because "Staff reach the new export in the same way they reach the other two."
- t6 (call): The tests judge the result by the HTTP response: its status, headers and body, because "Staff can download a CSV of all open loans."
- t7 (call): Postgres runs for real and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): No contract tests, because guidance/index.md, testing__contract; not needed: no external dependency.
- t9 (call): No compliance suite, because guidance/index.md, compliance-test-suites; not needed: only one implementation.
- t10 (call): The tests do not control the clock, because guidance/whole/time-in-tests.md, SKIP WHEN; not needed: "open" does not depend on the current time.
- t11 (call): CSV quoting, date formatting and row building are proven in unit tests, not through the HTTP route, because testing#push-tests-down.
- t12 (call): Unit tests are written in TypeScript, because "It is written in TypeScript on Node".
- t13 (call): The test runner is the one the repository already uses, because the session's pick: one runner per repo.
- t20 (call): The black-box tests cover one happy and one unhappy scenario for this one entry point, because testing#budget-each-layer.

I need your answers to these:

**t14:** What does a staff member do next with each loan row in the file? My guess: they see from the due date that it is overdue, then contact that member to ask for that book back.

**t15:** How should the member column show the member?
- (a) The same way the PDF export shows the member.
- (b) Name plus member number.
- (c) Name plus email.

I'd pick (a), so the CSV and the PDF agree.

**t16:** How should the book column show the book?
- (a) The same way the PDF export shows the book.
- (b) Title only.
- (c) Title plus a copy identifier such as a barcode.

I'd pick (a).

**t17:** How are staff's Excel and LibreOffice set up for their region? This matters for "opens cleanly" with DD/MM/YYYY:
- **Dates:** a program that reads dates month first will turn 03/12/2026 into 12 March, and will treat 25/12/2026 as plain text. That breaks sorting by due date.
- **Separator:** where the decimal separator is a comma, Excel expects semicolons between fields, and a comma-separated file opens with everything in one column.

The options:
- (a) Every machine reads dates day first and uses comma separators. A plain comma-separated file works.
- (b) Day first, but semicolon separators. The file would use semicolons.
- (c) A mix, or you don't know.

I'd design for (a), but this is a fact about your setup, not something I can choose.

**t18:** Which unhappy scenario should the black-box tests cover? Do staff have to log in before they can download the PDF or JSON export?
- If they do, I'd pick: **a request with no staff login gets no CSV**, refused the same way as the PDF. Ranking failures by how hard they are to undo, exposing member names to someone who isn't staff comes first.
- If they don't, the top failure is a wrong result: **a title with a comma, quote or line break splits its row**, so the member and dates land in the wrong columns.

Once you've answered these, I'll draft the happy-path scenario for your approval. Then I'll move on to the architecture questions.

## Turn 2 (owner)

t14: Yes, that's right. They spot overdue loans by due date and contact the member to get the book back.
t15: (a), the same as the PDF.
t16: (a), the same as the PDF.
t17: Staff open the file in both Excel and LibreOffice. Their regional setup isn't decided yet, so leave it to the session's rules or a later decision. Keep DD/MM/YYYY, the conventions file's format for exports.
t18: Yes, staff must log in to get the PDF and JSON exports. Use "a request with no staff login gets no CSV", refused the same way as the PDF.
t19: The out-of-scope list is fine as written. There are no filters; it's all open loans, every time.

## Turn 3 (session)

I've recorded your answers to t14 to t19. t17 handed the separator and region setup back to me, so I've picked them myself. Because the CSV lists every open loan in the database, each test checks only the rows for the loans it created. That keeps tests from tripping over each other's data.

## New calls
- t21 (call): Fields are separated by commas and quoted when needed, as in RFC 4180, because the session's pick, owner deferred: comma is the CSV default.
- t22 (call): The file is UTF-8 with a byte-order mark, because "The file opens correctly in a spreadsheet program"; not without the mark: Excel misreads non-ASCII names.
- t23 (call): The header row is `Member,Book,Borrowed date,Due date`, in that order, because "member, the book, the borrowed date and the due date" and t3.
- t24 (call): Dates are written DD/MM/YYYY, because t17.
- t25 (call): The download is named `open-loans.csv`, because the session's pick: a plain name for staff.
- t26 (call): Each black-box test checks only the rows for the loans it created, because testing__black-box-integration#scope-data-per-test.

The design will also record one known risk under t17. A spreadsheet set to read dates month first will misread these dates, and that risk stays until the region setup is decided.

## Happy and unhappy path (draft)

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

The tests read the body with a standard CSV parser. This checks that the commas in "Lund, Eva" and in the title stay inside their cells. Quotes and line breaks are covered by the unit tests (t11).

**t27:** Do you approve this happy path and this unhappy path as the feature's definition of done? Tell me anything you'd change.

After your answer I'll move on to the architecture questions. Those include where the export code lives, given the large controller, and whether the PDF and JSON exports share code with the CSV.

## Turn 3 (owner)

t27: Approved as the definition of done. One addition: staff open the file in both Excel and LibreOffice, so "opens correctly" should hold in both.

## Turn 4 (session)

I've added your requirement about both programs as a call, and verification is now settled. Next is the architecture phase. Most of it follows from your prompt and the rules, so it's mostly calls, plus one question at the end.

## Verification addition
- t28 (call): "Opens correctly" is checked by opening a downloaded file in Excel and in LibreOffice and seeing each value in its own cell, because t27.

## Architecture calls
- t29 (call): The system owns two capabilities, loans and export, because domain-first-packaging#identify-domains.
- t30 (call): The capability that holds loans is named `loans`, because "two exports of open loans".
- t31 (call): The capability that turns open loans into downloadable files is named `export`, because "the new export".
- t32 (call): `loans` owns the loan data, and `export` only reads open loans through it, because boundary-communication#single-owner.
- t33 (call): The PDF and JSON code in the controller stops querying open loans directly and calls the loans read instead, because boundary-communication#remove-back-doors.
- t34 (call): With CSV as the third export, reading the open loans becomes one shared read in `loans`, because earned-abstraction#evaluate-at-three.
- t35 (call): The DD/MM/YYYY date formatting becomes one shared function in `export`, because earned-abstraction#evaluate-at-three.
- t36 (call): Each format stays its own function, with no format switch, because earned-abstraction#extract-shared-part.
- t37 (call): Building the CSV text is a pure function of the open loans, and the route handler only reads the loans, calls that function and sends the result, because compute-or-coordinate#logic-apart-from-collaborators.
- t38 (call): The route handler receives the open-loans read already set up and does not build it, because testing__unit#collaborators-received-set-up.
- t39 (call): `export` takes its own row type, filled in by the route handler, and never imports `loans`, because domain-first-packaging#no-sibling-domain-imports.
- t40 (call): Each package makes public only what the route handlers call, because intentionally-public#promote-on-concrete-need.
- t41 (call): The export stores nothing and changes no state, so if a download stops, staff simply download again, because "Staff can download a CSV of all open loans".
- t42 (call): The CSV adds no new kinds of failure, and a database failure is answered the way the PDF export answers it, because failure-identity#give-failure-identity.
- t43 (call): Lifting the shared parts out of the controller ships as its own structural change, before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t44 (call): No feature flag, because flag-your-changes#decide-what-needs-flag; a new download is opt-in.
- t45 (call): Each CSV download logs one structured event with its outcome, row count and duration, because dont-fly-blind#no-failure-signals.
- t46 (call): The design reasoning is kept in this markdown file, because say-it-once#feature-reasoning-in-design-doc.
- t47 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero; same container, Express and Postgres.
- t48 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.
- t49 (call): The CSV route sits beside the PDF and JSON routes, behind the same login, because "Staff reach the new export in the same way they reach the other two."

## One question

**t50:** Are a loan's borrowed and due values stored in Postgres as calendar dates (`date`) or as times (`timestamp`/`timestamptz`)?
- (a) Calendar dates. Nothing has to turn a time into a date, so no clock or time zone question comes up.
- (b) Times. The rules then turn each time into a date in UTC, and I'll check that the shared function the PDF already uses does the same.
- (c) You don't know.

I'd guess (a), since a due date is usually a plain date. This is a fact about your schema, though, so I need your answer.

Once you've answered, I'll draft the two stories and write the file. The first story is the structural move that leaves PDF and JSON unchanged; the second is the CSV download itself.

**t51:** What should the markdown file be called, and where should it go? I'd suggest `open-loans-csv.md` in the working directory.

## Turn 4 (owner)

t50: (a) Calendar dates. Both borrowed and due are stored as Postgres `date` columns.

t51: Yes, one markdown file, `open-loans-csv.md` in the working directory, holding both the design and the stories.

## Turn 5 (session)

I've written the design and the stories to `open-loans-csv.md` in the working directory. Each design line says what was decided and who decided it: your answer by thread number, the strategy step cited, or my own pick where you handed a choice back.

One new call from your t50 answer:
- t52 (call): No date is worked out from a time, because t50; borrowed and due are Postgres `date` columns.

**The stories**, which must land in this order because all three edit the large controller:
1. **Read open loans for every export from one place.** A structural move: the open-loans query leaves the controller for `loans.listOpen`, and PDF and JSON call it.
2. **Format every export's dates with one DD/MM/YYYY function.** Also structural: the date formatting moves to `export.formatDate`.
3. **Download all open loans as a CSV that opens in a spreadsheet.** This is the feature itself:
   - It covers commas, quotes, line breaks and non-ASCII names as one table of cases.
   - It also covers the empty file, the byte-order mark and CRLF line endings.
   - It includes the same entry point as the PDF and JSON exports, the hands-on check in Excel and LibreOffice, and the log event for each download.

**Things to know:**
- **No code was read.** Nothing from the repository was available in this session, so the stories rest on your description. If the PDF and JSON exports already share one query or one date function, story 1 or 2 may have little or nothing left to do.
- **Two known risks** are listed in the design:
  - Your undecided regional setup (t17): a spreadsheet that reads dates month first will misread DD/MM/YYYY, and one that expects semicolons will open the comma-separated file in one column.
  - By default, node-postgres turns a `date` column into a time at local midnight. The CSV uses the same date function as the PDF, so its dates match the PDF's either way.
- **The feedback review didn't run.** The skill asks me to run workflow:feedback before showing the stories, but I couldn't load that skill here, so there's no counts line for it.
- **The file name is my pick.** The `open-loans.csv` download name (t25) can be changed by replying under t25.

**t53:** Please review the stories in `open-loans-csv.md`. Is anything missing, or anything you would change before they're handed to an implementer?

## Turn 5 (owner)

t53: Looks good, nothing to change. Just make sure story 3 states the column order (member, book, borrowed date, due date), no filters (all open loans every time), and that it should handle about 3,000 open loans. Keep `open-loans.csv`. DONE

## Turn 6 (session)

Story 3 in `open-loans-csv.md` now covers all three points you asked for:

- **Column order:** a new acceptance item says the header row is `Member,Book,Borrowed date,Due date`, and every row's cells follow that order: member, book, borrowed date, due date.
- **No filters:** a new acceptance item says every download lists all open loans with no filter applied. The out-of-scope line now also says it lists all open loans every time.
- **About 3,000 loans:** this was already in story 3's constraints. The file is built and sent in one response, and at about 3,000 open loans it needs no paging or streaming.

The download name stays `open-loans.csv`. The file holds the full design and all three stories, ready to hand to an implementer.

## Turn 6 (owner)

DONE

