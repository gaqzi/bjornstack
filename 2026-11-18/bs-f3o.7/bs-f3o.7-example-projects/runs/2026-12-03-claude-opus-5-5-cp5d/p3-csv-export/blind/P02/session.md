# Session P02

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I tried to read the repository first, so that I'd only ask you about intent and not about things the code can tell me. The working directory has no `package.json` and no conventions file, so the library app's code isn't here. I'll need its path before the design phase (t4).

**Phase 1: Goal**

Here's a draft of the story sentence. The reason ("why") is still missing:

> As a library staff member, I need a CSV of all open loans, so that ___.

**t1:** Why do staff want the open loans as a CSV when the PDF and JSON exports already exist? I can see three likely reasons:
- (a) to sort and filter the loans in a spreadsheet, for example to find overdue ones;
- (b) to load them into another tool;
- (c) to share them with someone outside the app.

I'd pick (a), because your item 3 is about the file opening in a spreadsheet program. Please give one reason. If there are two, the second becomes its own feature.

**t2:** In one sentence, what will be true once this feature ships that isn't true today?

**t3:** I suggest these as out of scope. Please say for each one whether to keep it or strike it:
- No filtering, sorting or column choice in the export: it is always all open loans, in four columns.
- No returned or past loans in the CSV.
- No scheduled, emailed or automatic exports. Staff download the file when they want it.
- No importing a CSV back into the app.

**t4:** Where is the repository? I need to read the controller for the existing exports, the router, and the conventions file before the design phase.

## Turn 1 (owner)

t1: (a). Staff want to sort and filter the open loans in a spreadsheet, for example to find overdue ones. They open the file in Excel and LibreOffice.

t2: Staff can download every open loan as a CSV file that opens cleanly in Excel or LibreOffice, with the same loans the PDF and JSON exports show.

t3: Keep all four out of scope. The export has no filters and always includes all open loans, about 3,000 at any time. The columns are member, book, borrowed date and due date, in that order.

t4: The repository isn't available in this session. Work from what I described in the first prompt. On dates, keep the conventions file's DD/MM/YYYY format for exports.

## Turn 2 (session)

I've read the session guide and the strategies, and settled every design choice I could from your answers, the prompt and the rules. Below are those decisions, then the questions only you can answer. I'll draft the happy-path test and the stories once you've answered t45–t52.

You can overrule any decision below by replying with its number.

**Verification**
- t5 (call): The black-box tests send HTTP requests to the CSV export's route, because testing__black-box-integration#enter-through-public-interface.
- t6 (call): Postgres runs for real in those tests and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): No contract tests, because guidance/index.md, testing__contract.
- t8 (call): No compliance suite, because guidance/index.md, compliance-test-suites.
- t9 (call): The black-box tests are written in TypeScript, because the prompt's "written in TypeScript on Node".
- t10 (call): Quoting, the header row and date formatting are proven in unit tests, not through the route, because testing#push-tests-down.
- t11 (call): Unit tests run in TypeScript in the repo's existing test runner, because the session's pick: no second toolchain.
- t12 (call): The black-box budget is one happy and one unhappy scenario for the CSV route, because testing#budget-each-layer.

**Architecture**
- t13 (call): The feature touches two capabilities: which loans are open, and turning them into files staff download, because domain-first-packaging#identify-domains.
- t14 (call): The first capability is named `loans`, because the prompt's "all open loans".
- t15 (call): The second capability is named `export`, because the prompt's "two exports of open loans".
- t16 (call): `loans.allOpen()` returns the open loans, because domain-first-packaging#exports-extend-package-name; not `loans.openLoans`: repeats "loans".
- t17 (call): `export.openLoansCsv(loans)` turns open loans into the CSV text, because domain-first-packaging#exports-extend-package-name.
- t18 (call): `export` does not import `loans`, and the route handler passes one's result to the other, because domain-first-packaging#no-sibling-domain-imports.
- t19 (call): `openLoansCsv` is a pure function with no collaborators, because compute-or-coordinate#logic-apart-from-collaborators.
- t20 (call): The CSV route handler only calls `loans.allOpen()`, `export.openLoansCsv` and the response, because compute-or-coordinate#logic-apart-from-collaborators.
- t21 (call): `loans` owns the open-loans data and all three exports read it only through `loans.allOpen()`, because boundary-communication#single-owner.
- t22 (call): The PDF and JSON handlers' direct queries of loans are replaced by `loans.allOpen()`, because boundary-communication#remove-back-doors.
- t23 (call): The CSV is the third export, and what the three share is reading which loans are open, because earned-abstraction#evaluate-at-three.
- t24 (call): Each format keeps its own rendering, with no shared renderer, because earned-abstraction#evaluate-at-three.
- t25 (call): A download stores no event, and a stopped download is redone by downloading again, because tenets/design-for-replay.md, Relying on another system.
- t26 (call): Any time turned into a date is turned in UTC, because utc-computation#utc-unless-one-zone-matters.
- t27 (call): The CSV adds no failure identity, and a database failure answers as it does for the other exports, because failure-identity#give-failure-identity.
- t28 (call): Extracting `loans.allOpen()` ships as its own structural change before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t29 (call): No feature flag, because flag-your-changes#decide-what-needs-flag.
- t30 (call): Each CSV download logs one structured event with its outcome, row count and duration, because dont-fly-blind#no-failure-signals.
- t31 (call): The health signal is the failure rate of CSV downloads, not a count of downloads, because dont-fly-blind#vanity-metrics.
- t32 (call): `loans` exports only `allOpen`, `export` exports only `openLoansCsv`, and the helpers stay unexported, because intentionally-public#default-unexported.
- t33 (call): The feature's reasoning lives in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t34 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t35 (call): The CSV is one vertical slice, landing after the structural story, because thin-vertical-slice#one-slice-not-split.

**File format**
- t36 (call): Dates are written DD/MM/YYYY, because t4.
- t37 (call): The file is UTF-8 with a byte order mark, because t2's "opens cleanly in Excel or LibreOffice"; not without one: Excel garbles accented names.
- t38 (call): A cell holding a comma, a double quote or a line break is wrapped in double quotes, with each quote inside it doubled, because the prompt's "including when titles or names contain commas, quotes or line breaks".
- t39 (call): Rows end in CRLF, because the session's pick: the standard CSV line ending.
- t40 (call): The header row reads Member, Book, Borrowed date, Due date, because t3.
- t41 (call): With no open loans, the file is the header row alone, because the prompt's "a header row, then one row per loan".
- t42 (call): The file is built whole in memory, because t3's "about 3,000"; not streamed: the file is small.
- t43 (call): The response is `text/csv; charset=utf-8`, downloaded as `open-loans.csv`, because the session's pick: plain, dateless file name.
- t44 (call): Rows come in the order `loans.allOpen()` returns them, because the session's pick: staff sort in the spreadsheet.
- t45 (call): The CSV route sits beside the PDF and JSON routes and uses their access check, because the prompt's "in the same way they reach the other two".

**Questions**

**t46:** What goes in the member cell?
- (a) whatever the PDF export shows for a member;
- (b) the name only;
- (c) the name and the member number.

I'd pick (a), so the CSV and the PDF agree.

**t47:** What goes in the book cell?
- (a) whatever the PDF export shows for a book;
- (b) the title only;
- (c) the title and the author.

I'd pick (a).

**t48:** When you double-click a CSV, Excel splits it on the list separator set in the computer's regional settings. That is a comma in some regions and a semicolon in others. LibreOffice shows an import dialog either way. Which separator do the staff computers use?
- (a) comma;
- (b) semicolon.

I'd pick (a). The same regional setting decides whether Excel treats DD/MM/YYYY cells as dates it can sort, or as plain text.

**t49:** Excel can run a cell that starts with `=`, `+`, `-` or `@` as a formula. A member name or book title could start with one of those.
- (a) Put a single quote in front of such cells so they stay text. Some programs will show the quote.
- (b) Write the cells unchanged.

I'd pick (a).

**t50:** What are the URL paths of the PDF and JSON exports, and how do staff reach them: a link or button on a page, or a typed URL?

**t51:** How do the existing exports check who may download them: a staff login, the network only, or something else? This decides the unhappy-path test. The worst failure I can see is that someone without access gets member names.

**t52:** Do the PDF and JSON exports have tests today?
- (a) yes;
- (b) no.

The structural story has to show that their output doesn't change.

**t53:** What does a staff member do next with each loan row, once they've found it in the spreadsheet? My guess is that they contact the member about an overdue loan.

## Turn 2 (owner)

t46: (a), whatever the PDF shows for a member.

t47: (a), whatever the PDF shows for a book.

t48: The staff computers' region and locale aren't decided yet. Leave the separator to the session's rules or a later decision.

t49: (a), prefix those cells with a single quote so they stay text.

t50: The paths are `/exports/open-loans.pdf` and `/exports/open-loans.json`. Staff click buttons on the Loans page; nobody types the URLs.

t51: Staff log in, and both exports sit behind that login. Anyone not logged in gets redirected to the login page and gets no data.

t52: (b), they have no tests today.

t53: Yes. They chase overdue loans by contacting the member, and they also use the file for the monthly stock check.

## Turn 3 (session)

The separator came back to me, so I've settled it below, along with the other decisions your answers made possible. I've also drafted the two end-to-end tests that define "done" for the feature (verification). The stories come next. Before I draft them, I need your approval of the tests (t60) and a name for the output file (t61).

**Decisions**
- t54 (call): The separator is a comma, because the session's pick, owner deferred: standard CSV, and LibreOffice asks anyway.
- t55 (call): The CSV route is `GET /exports/open-loans.csv`, because t50.
- t56 (call): Staff reach it through a button on the Loans page, beside the PDF and JSON buttons, because t50.
- t57 (call): The unhappy test is a visitor who isn't logged in being redirected to the login page and getting no data, because testing__black-box-integration#one-happy-one-unhappy.
- t58 (call): Each black-box test file runs against its own fresh database, so it can compare the whole file, because testing__black-box-integration#scope-data-per-test.
- t59 (call): The structural story first adds tests that pin the PDF and JSON exports' current output, then extracts `loans.allOpen()` without changing those tests, because tidy-or-change#tests-pass-unmodified.

What staff do next with each loan row (t53) goes into the verification section: they contact the member about an overdue loan, or use the row in the monthly stock check. Both rely on the member and book cells showing what the PDF shows (t46, t47). Neither adds a column, since t3 fixed the four columns.

**Draft end-to-end tests**

```gherkin
Scenario: a logged-in staff member downloads every open loan as CSV
  Given staff member S is logged in
  And member M, whom the PDF export shows as "Lund, Anna"
  And book B, which the PDF export shows as "Dune"
  And open loan L1 of B to M, borrowed 3 November 2026, due 1 December 2026
  And loan L2 of B to M, borrowed 1 October 2026, returned 10 October 2026
  When S requests /exports/open-loans.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the file is offered for download as "open-loans.csv"
  And the body is a UTF-8 byte order mark followed by these two lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    "Lund, Anna",Dune,03/11/2026,01/12/2026
    """

Scenario: a visitor who is not logged in gets no loans
  Given member M, whom the PDF export shows as "Lund, Anna"
  And open loan L1 of a book to M
  When a visitor who is not logged in requests /exports/open-loans.csv
  Then the response redirects to the login page
  And the body does not contain "Lund, Anna"
```

The happy path checks only the comma case. Quotes, line breaks and cells that start like a formula (t49) are checked in unit tests of `export.openLoansCsv`, and each gets a row in the story's table.

**t60:** Do you approve these two scenarios as the feature's definition of done? If not, tell me what to change.

**t61:** What file should the design and the stories go in? I'd pick `docs/stories/open-loans-csv.md`.

## Turn 3 (owner)

t60: Approved, both scenarios as written.

t61: Put the design and stories in one markdown file. The path is your call; tell me what you pick and why.

## Turn 4 (session)

I've written the design and the two stories to `docs/stories/open-loans-csv.md`. The skill asks me to run `workflow:feedback` over the session before showing you the stories, but this session has no way to load it, so there is no feedback counts line.

- t62 (call): The output file is `docs/stories/open-loans-csv.md`, because the session's pick, owner deferred: one file per feature under docs.

**What's in the file**
- **Epic:** the story sentence, what's true once it ships (your t2), the out-of-scope lines (t3) and the two end-to-end tests you approved (t60). It has no open decisions.
- **Design:** every choice is listed with its thread number and who decided it: you, a strategy step such as `boundary-communication#single-owner`, or the session's pick where you handed a choice back (t48, t61).
- **Story 1 (structural): Read open loans for every export from one place.**
  - Since the PDF and JSON exports have no tests today (t52), this story starts by adding tests that pin their current output.
  - It then moves the open-loans query out of the controller into `loans.allOpen()` without changing those tests. That's how the design meets "PDF and JSON keep behaving exactly as now".
- **Story 2: Download every open loan as a spreadsheet file.** This is the first usable slice and depends on story 1. Its checks are:
  - the two approved scenarios;
  - an empty file holds only the header row;
  - one table with a row for each cell case: plain text, comma, quote, line break, the four characters that get a leading quote (t49), and a comma combined with that prefix;
  - the CSV button on the Loans page.

The two stories must land in that order, because both change the open-loans code in the same controller.

**Things to check when you review:**
- **Separator (t54).** It's a comma because that's standard CSV. If staff computers turn out to use a semicolon regional setting, Excel will open the file in one column when they double-click it. Under a month-first setting, Excel may also treat the DD/MM/YYYY dates as text, so they won't sort as dates. Changing the separator is one line in `export.openLoansCsv` and one character per line in the tests.
- **Member and book cells (t46, t47).** They show whatever the PDF shows, so the scenarios describe the member and book by how the PDF prints them, not by stored fields. If the PDF prints only a name, chasing overdue loans and the stock check get only that name in the CSV.

## Turn 4 (owner)

DONE

