# Session P01

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory for the code first. It has no repository: there is no `package.json` and no source. So I can't yet look up the routes, the controller or the conventions file myself. Before I start on the design I need the Goal pinned down, and a few answers from you.

**t1** Who is the actor? "Staff" could mean everyone who logs in, or one group, such as the circulation desk. My pick is "a library staff member", meaning anyone who can already reach the PDF and JSON exports. Which is it?

**t2** Why do staff want the CSV when the PDF and JSON already exist? I need a single reason, because it becomes the "so that" in the story sentence. Some options:
- (a) to sort and filter open loans in a spreadsheet, for example to find the ones that are overdue
- (b) to give figures to someone outside the app, such as management or the council
- (c) to feed a mail merge of reminders to members

My pick is (a). What is the real reason? If there are two, tell me both, and we'll decide which one this feature serves.

**t3** These are the out-of-scope lines I'd propose. Please keep or strike each one:
- (a) Choosing a subset of open loans, by filters or columns. The export is always all open loans.
- (b) Returned loans and loan history.
- (c) Emailing the file or creating it on a schedule.
- (d) Importing a CSV back into the app.

**t4** Where is the repository? I'll read the existing export routes, the controller and the conventions file before I ask you anything they can answer. Could you give me a path I can open, or point me to the files?

**t5** Exit test: in one sentence, what will be true after this ships that isn't true today?

I'll write the story sentence once t1 and t2 are answered. The design decisions (date format, where the CSV code lives, how the three exports stay in step) come after this phase. Each one will be cited to a strategy step or to your answer.

## Turn 1 (owner)

t1: Yes, any library staff member who can already reach the PDF and JSON exports.

t2: (a). Staff want to sort and filter the open loans in a spreadsheet (Excel or LibreOffice), for example to find overdue ones.

t3: Keep all four. The export is always all open loans with no filters, and there are about 3,000 at any time.

t4: There's no repository for you to open in this session. Work from what I described in the first prompt, and note in the file any assumptions about the routes, the controller and the conventions file.

t5: Staff can download a CSV of all open loans the same way they get the PDF and JSON exports, and it opens correctly in Excel and LibreOffice.

## Turn 2 (session)

The Goal is settled. Here is the sentence, built from your answers to t1 and t2:

> As a library staff member, I need a CSV of all open loans, so that I can sort and filter them in a spreadsheet.

The exit test passed with your answer to t5, and all four out-of-scope lines stay (t3). This work builds code, so the architecture phase will run after the verification phase. Since there's no repository, I'm recording the route, the controller and the conventions file as assumptions in the file, as you asked in t4.

**Verification calls.** These follow from your prompt or a strategy step. Correct any of them by its number.

- t6 (call): The black-box tests drive the CSV export's HTTP route, which sits beside the PDF and JSON routes, as a signed-in staff member, because "Staff reach the new export in the same way they reach the other two".
- t7 (call): The tests check the HTTP response's status, Content-Type, Content-Disposition and body, because testing__black-box-integration#enter-through-public-interface.
- t8 (call): Postgres runs for real and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): There are no contract tests, because testing__contract, SKIP WHEN.
- t10 (call): There is no shared compliance suite, because compliance-test-suites, SKIP WHEN.
- t11 (call): The black-box tests are written in TypeScript, because "It is written in TypeScript on Node".
- t12 (call): The unit tests are written in TypeScript, because "It is written in TypeScript on Node".
- t13 (call): Both kinds of test run in the repository's existing test runner, because the session's pick: one runner per repository.
- t14 (call): There is one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t15 (call): The unhappy path is a request without staff access, which gets no loan data, because testing__black-box-integration#one-happy-one-unhappy; not a comma in a title: wrong result ranks below exposure.
- t16 (call): Escaping and the date format are proven in unit tests of the function that writes the rows, because testing#push-tests-down.
- t17 (call): No rule reads the clock, so no time approach is needed, because "all open loans" names no rule about time.
- t18 (call): Dates are written as DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: the recorded entry wins.
- t19 (call): A field that contains a comma, a quote or a line break is wrapped in double quotes, with each quote inside it doubled, because "including when titles or names contain commas, quotes or line breaks".
- t20 (call): The file is UTF-8 with a byte-order mark, because t5 "it opens correctly in Excel and LibreOffice"; not plain UTF-8: Excel can misread it.
- t21 (call): Lines end in CRLF, because the session's pick: the standard CSV line ending.
- t22 (call): When there are no open loans, the file holds only the header row, because "The file has a header row, then one row per loan".
- t23 (call): Rows are in the same order the PDF export uses, because the session's pick: one order across exports.
- t24 (call): The downloaded file is named `open-loans.csv`, because the session's pick: says what it holds.

**Questions:**

**t25** What does a library staff member do next with each loan row, once it's sorted and filtered? My guess is that they find an overdue loan and contact that member. In that case they'd need a way to reach the member (email or phone), and the four columns don't include one. What do they do with it?

**t26** Which values show the member and the book in each row? Names and titles both repeat, so here are the options:
- (a) member name only, and book title only
- (b) member name plus member number, and book title plus a copy identifier such as a barcode
- (c) the same values the PDF export shows for each loan

My pick is (b). Which one?

**t27** Do the spreadsheets your staff use read day-first dates such as 02/03/2026 as dates? This matters for sorting by due date. If they read them month-first, or as plain text, a sort won't order the loans by when they're due. The options are (a) yes, (b) no or mixed, (c) don't know. If the answer is (b), the recorded format in t18 and your goal pull in different directions, and I'd put that conflict to you.

**t28** A title or name that starts with `=`, `+`, `-` or `@` may be run as a formula when the file is opened. The options:
- (a) Put an apostrophe in front of such a value, so the spreadsheet shows it as text. The apostrophe will be visible in the cell.
- (b) Write the value unchanged.

My pick is (a). Which one?

**t29** What should the markdown file be called? My pick is `docs/stories/open-loans-csv-export.md` in the working directory.

Once t25 to t27 are answered, I'll show you the happy and unhappy scenarios to approve. After that comes the architecture phase: where the shared selection of open loans lives, and whether the controller gets tidied first.

## Turn 2 (owner)

t25: They chase overdue loans: find who is late, then look the member up in the app to contact them. Keep the four columns; no contact details in the file.

t26: (c), the same values the PDF export shows for each loan, so the exports match.

t27: (c), don't know. Staff use both Excel and LibreOffice, and the locale isn't decided yet, so leave that to your rules or a later decision. Either way, keep the conventions file's DD/MM/YYYY format for exports.

t28: (a), prefix with an apostrophe.

t29: Your call, tell me what you pick and why. Just keep the design and the stories in one markdown file.

## Turn 3 (session)

That settles the rest of the verification inputs.

**Calls from your answers:**

- t30 (call): Each row shows the member and the book with the values the PDF export shows for each loan, because t26 "the same values the PDF export shows for each loan".
- t31 (call): The file has no contact details and keeps exactly the four columns, because t25 "Keep the four columns; no contact details in the file".
- t32 (call): Dates are written as plain DD/MM/YYYY text, and nothing in the file depends on the reader's locale, because recorded-old-forms#old-form-follows-record.
- t33 (call): The output file is `docs/stories/open-loans-csv-export.md`, because the session's pick, owner deferred: it names the feature it holds.
- t34 (call): A value that starts with `=`, `+`, `-` or `@` gets an apostrophe in front of it, because t28 "(a), prefix with an apostrophe".
- t35 (call): The header cells are "Member", "Book", "Borrowed date" and "Due date", because "the member, the book, the borrowed date and the due date".
- t36 (call): The response carries Content-Type "text/csv; charset=utf-8", because the session's pick: the standard CSV media type.
- t37 (call): The response is sent as an attachment, because "Staff can download a CSV".

The scenarios below assume the PDF export shows the member's name and the book's title. I'll record that in the file as an assumption, because there's no code for me to check it against.

**Draft feature pair:**

```gherkin
Background:
  Given member "Ada Lund"
  And book "Dune"
  And an open loan of "Dune" to "Ada Lund", borrowed 02/03/2026, due 30/03/2026

Scenario: a staff member downloads the open loans as CSV
  Given staff member S, signed in
  And book "Emma"
  And a returned loan of "Emma" to "Ada Lund"
  When S downloads the open-loans CSV export
  Then the response has status 200
  And its Content-Type is "text/csv; charset=utf-8"
  And it is an attachment named "open-loans.csv"
  And the body's first line, after the byte-order mark, is "Member,Book,Borrowed date,Due date"
  And the body has the line "Ada Lund,Dune,02/03/2026,30/03/2026"
  And no line of the body holds "Emma"

Scenario: a visitor without staff access gets no loans
  When a visitor who is not signed in requests the open-loans CSV export
  Then the response is the refusal the PDF export gives a visitor who is not signed in
  And the body does not hold "Ada Lund"
```

The test database is shared, so the scenarios check only for their own rows and don't count lines (testing__black-box-integration#scope-data-per-test).

**t38** Do you approve this pair as the feature's definition of done? If not, what would you change?

Once you approve it, the architecture questions come next. They cover where the shared selection of open loans lives, whether the controller is tidied first, and how the work is sliced.

## Turn 3 (owner)

t38: Approved, with one addition: include a loan whose title or member name has a comma, a quote and a line break, and check it comes through as one intact row. That's the case staff actually hit in Excel and LibreOffice.

## Turn 4 (session)

I've added the case you asked for (t38) and written the design and both stories to `docs/stories/open-loans-csv-export.md`. That one file holds the epic, the design and the stories.

**Your t38 addition.** The happy-path scenario now includes an open loan whose title is `Tales, "Short"` followed by a line break and `and Tall`. The test checks that it comes through as one four-field record: `Ada Lund,"Tales, ""Short""⏎and Tall",05/03/2026,02/04/2026`.

**Architecture calls.** These are in the file as t39 to t66, each with its source. They took no new questions from you, because a rule or your prompt settled each one:
- **Shared loan list (t49–t51):** the PDF, JSON and CSV exports all get their open loans from one function, `loans.listOpen`, and nothing else queries for open loans. That is what makes the CSV list the same loans as the other two.
- **Pure CSV function (t45–t46):** the CSV text comes from `exports.openLoansCsv`, which takes the loans and returns the file. It holds the quoting, the apostrophe rule and the date format. The route handler only fetches the loans, calls it and sends the result.
- **Whole file first (t59):** the file is built completely before anything is sent. With about 3,000 rows this is cheap, and it means a failed download can't look like a complete file.
- **Order of work (t52–t54):** pulling the open-loans selection out of the controller is its own structural change, and it lands first. Before any code moves, tests capture what the PDF and JSON exports return today, and those tests must pass unchanged afterwards. That covers your requirement that the existing exports keep behaving exactly as now.
- **Plan size (t57, t64–t65):** no feature flag and no setup story. The CSV export is one slice of about 300 changed lines.

**Stories:**
1. **Read open loans from one place for every export.** This is the structural change above.
2. **Sort and filter open loans in a spreadsheet.** This is the CSV itself, and it depends on story 1. It has one table-driven scenario for commas, quotes, line breaks, the four formula characters and date padding, plus one for an empty file. Its checklist adds the CSV link beside the PDF and JSON links. It adds no black-box tests beyond the approved pair.

**Assumptions to check against the code.** There was no code to read, so the stories rest on five assumptions, A1 to A5 in the file:
- The conventions file is the codebase's record of old formats (A1).
- The PDF and JSON routes sit together behind one staff check, and one staff page links to both (A2).
- The PDF shows each member's name and each book's title (A3).
- Borrowed and due dates are stored as plain dates with no time (A4).
- The repository has a TypeScript test runner that can run tests against a real Postgres (A5).

The spreadsheet locale is recorded as a decision for later, as you chose in t27. Until it's decided, a spreadsheet that reads the dates month-first or as text won't sort the "Due date" column by date.

I couldn't run the `workflow:feedback` step because that skill isn't available in this session, so there is no feedback count line.

**t67** Do you approve the two stories as written? To change a call, reply with its number.

## Turn 4 (owner)

t67: Yes, I approve both stories as written.

DONE

## Turn 5 (session)

Both stories are approved, so `docs/stories/open-loans-csv-export.md` stands as written. You can hand it to whoever builds this.

Before starting story 1, they should check the five assumptions (A1 to A5) against the real code. If any doesn't hold, the story that depends on it needs revising before work begins.

## Turn 5 (owner)

DONE

