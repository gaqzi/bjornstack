# Session P03

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the skill's session guide and the strategy index. I couldn't find the app's code: the working directory has no `package.json` or anything else I can open. So far I only have the facts in your message.

We're in phase 1, Goal. Here's my draft story sentence. The outcome part is still missing:

> As a staff member, I need a CSV file of all open loans, so that **‹why?›**.

Your seven points are mostly checks on that capability: the columns, the escaping, matching the PDF/JSON loan set, clear dates, the existing exports unchanged, and the same way to reach it. They'll go in the acceptance, not in the sentence.

**t1:** Why do staff want the CSV? What do they do with the file once they have it? Some possibilities:
- (a) Open it in a spreadsheet to sort and filter loans, for example to chase overdue books.
- (b) Pass it on to another person or system.
- (c) Keep it as a record or report.

My pick is (a), but it's your answer that goes into the sentence. If there are two reasons, tell me both and we'll keep one here. The other becomes a separate feature.

**t2:** I propose these out-of-scope lines. Please keep or strike each one:
1. Only open loans. No CSV of returned loans, history or other records.
2. Staff can't pick columns, filters or sort order. The file always holds every open loan.
3. No scheduled, emailed or automatic exports. Staff download the file themselves.
4. No other spreadsheet formats such as .xlsx.

**t3:** In one sentence, what will be true once this ships that isn't true today?

**t4:** Where is the code? Later phases need the router, the controller that holds the PDF/JSON exports, the conventions file and the query for open loans. Options:
- (a) Give me the repository path so I can read it.
- (b) Carry on from your message alone. I'd then record each code fact I depend on as coming from your words.

My pick is (a). Without the code, things like the export URLs and how open loans are selected would rest on guesses.

Once t1 to t3 are answered, I'll move on to verification (phase 2) and then architecture. Architecture is where the date format, the shared loan query and the big controller get settled.

## Turn 1 (owner)

t1: (a). Staff open it in Excel or LibreOffice to sort and filter open loans, mainly to chase overdue books. That's the only reason.

t2: Keep all four. There are no filters on the export: all open loans, every time.

t3: Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, which they can't do today.

t4: (b). Carry on from my message alone and record each code fact as coming from my words. Columns are in this order: member, book, borrowed date, due date. If the dates conflict with the newer ISO code, keep the conventions file's DD/MM/YYYY format for exports.

## Turn 2 (session)

Phase 1 is done. Here is the Goal:

> As a staff member, I need a CSV file of all open loans, so that I can chase overdue books from a spreadsheet.

**Out of scope** (t2, all kept):
- Only open loans. No CSV of returned loans, history or other records.
- Staff can't pick columns, filters or sort order. The file always holds every open loan.
- No scheduled, emailed or automatic exports.
- No other spreadsheet formats such as .xlsx.

**Exit test** (t3, your words): "Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, which they can't do today."

This builds code, so the architecture phase will run after this one. Next is phase 2, Verification. I've read the two test strategies, testing and testing__black-box-integration.

**Calls**
- t5 (call): The test drives the new export's HTTP download, reached the same way as the PDF and JSON exports, because "Staff reach the new export in the same way they reach the other two".
- t6 (call): The test checks the rows of the downloaded file, because t3 "download every open loan … as a CSV".
- t7 (call): Nothing is stubbed and Postgres runs for real, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): No contract tests, because guidance/index.md, testing__contract; not compliance suites: only one implementation.
- t9 (call): The black-box tests are written in TypeScript, because "It is written in TypeScript on Node".
- t10 (call): The unit tests are written in TypeScript with the repo's existing test runner, because the session's pick: escaping and date formatting aren't glue.
- t11 (call): Escaping and date formatting are pinned in unit tests, not black-box tests, because testing#push-tests-down.
- t12 (call): Each black-box test checks only rows for its own member and books, because testing__black-box-integration#scope-data-per-test; not the whole file: other tests' loans share the database.

**Questions**

**t13:** How does a test create an open loan and a returned loan? testing__black-box-integration#enter-through-public-interface rules out inserting rows directly. Options:
- (a) Through the app's existing HTTP actions for lending and returning a book.
- (b) Through a seed or fixture path the repo already uses for its black-box tests.

My pick is (a). Which one does the app actually have?

**t14:** Who can download the PDF and JSON exports today? For example: only signed-in staff, staff with a certain role, or anyone who can reach the app.

**t15:** I need the one failure the black-box test should prove (the "unhappy path"). I ranked failures by harm (testing__black-box-integration#one-happy-one-unhappy). These are the top two:
- (a) **Exposure:** someone without staff access downloads the file and sees every member's name and loans. This only applies if t14 says the exports are restricted.
- (b) **Wrong result:** a returned loan shows up in the CSV, so staff chase a member who already returned the book.

My pick is (a) if t14 says access is restricted, otherwise (b). Which is it?

**t16:** What does a staff member do next with each loan row? My guess: they sort by due date, then look up the member of each overdue row in the app to contact them. If that's right, a name alone may not identify the member when two members share a name. Do they need something else in the row, such as a member or card number? Your column list in t4 has only the four columns, so I'm asking rather than adding one.

**t17:** Do you approve this happy-path draft? Its header text uses your t4 words, and its dates use DD/MM/YYYY as you decided in t4.

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given an open loan L1 of book "Moby-Dick" to member "Robin Reader", borrowed on 5 January 2026, due on 19 January 2026
  And a returned loan L2 of book "The Odyssey" to member "Robin Reader"
  When a staff member downloads the open loans CSV
  Then the file's first row is "member,book,borrowed date,due date"
  And the file has the row "Robin Reader,Moby-Dick,05/01/2026,19/01/2026"
  And the file has no row for "The Odyssey"
```

After these answers comes architecture. That's where I'll settle how the CSV shares the open-loans query with the PDF and JSON exports, whether the big controller gets split first, the file encoding Excel needs, and how DD/MM/YYYY behaves when sorting in a spreadsheet.

## Turn 2 (owner)

t13: (a). Staff already lend and return books through the app's HTTP actions; I don't know of any seed or fixture path for black-box tests.

t14: Only signed-in staff can download the PDF and JSON exports today.

t15: (a), because the exports are restricted to signed-in staff.

t16: Your guess is right. Keep the four columns in the order member, book, borrowed date, due date. Staff can tell same-name members apart in the app.

t17: Approved.

## Turn 3 (session)

I've read the rules behind each architecture question. Below are the calls that a rule, your message or an earlier answer already settles. Then come the questions that are still open. I won't draft any story until those are answered.

**Calls.** To change one, reply with its number.

- t18 (call): Loans is a capability that owns which loans are open, because domain-first-packaging#identify-domains.
- t19 (call): It is named `loans`, because "Staff want to download a CSV file of all open loans".
- t20 (call): Exporting open loans is a capability, because domain-first-packaging#identify-domains.
- t21 (call): It is named `exports`, because "The app already has two exports of open loans".
- t22 (call): The HTTP handler asks `loans` for the open loans and hands them to `exports`, because domain-first-packaging#no-sibling-domain-imports.
- t23 (call): `loans` exports `listOpen`, because domain-first-packaging#exports-extend-package-name.
- t24 (call): `exports` exports `openLoansCsv`, because domain-first-packaging#exports-extend-package-name.
- t25 (call): Everything else in both packages stays unexported, escaping and date formatting included, because intentionally-public#default-unexported.
- t26 (call): `exports.openLoansCsv` is a pure function from loan rows to CSV text, because compute-or-coordinate#logic-apart-from-collaborators.
- t27 (call): The CSV handler is given a ready-made `loans` source instead of building one, because testing__unit#collaborators-received-set-up.
- t28 (call): `loans` owns the loan records, because boundary-communication#single-owner.
- t29 (call): All three exports read open loans only through `loans.listOpen`, because boundary-communication#remove-back-doors.
- t30 (call): The CSV is the third case of exporting open loans, because earned-abstraction#evaluate-at-three.
- t31 (call): Selecting the open loans is the part all three exports share, because "The CSV lists the same loans as the PDF and JSON exports do".
- t32 (call): The PDF and JSON rendering stays in the controller, because tidy-or-change#find-structural-obstacles.
- t33 (call): Moving the open-loans selection out of the controller is its own structural story, landing before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t34 (call): A download stores nothing and changes nothing, so a stopped download is simply requested again, because tenets/design-for-replay.md, opening statement.
- t35 (call): Dates are written DD/MM/YYYY, because t4.
- t36 (call): No feature flag, because flag-your-changes#decide-what-needs-flag.
- t37 (call): Each CSV download logs one event with its outcome, row count and duration, because dont-fly-blind#no-failure-signals.
- t38 (call): The feature's reasoning is kept in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t39 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t40 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.
- t41 (call): The CSV route sits beside the PDF and JSON routes, behind their sign-in check, because "Staff reach the new export in the same way they reach the other two".
- t42 (call): A request without a staff sign-in gets the same refusal the PDF and JSON exports give, because t14.
- t43 (call): The file is UTF-8 with a byte-order mark, because t3 "opens cleanly in Excel and LibreOffice"; not without: Excel garbles non-ASCII letters.
- t44 (call): A field holding a comma, quote or line break is wrapped in double quotes, with any quote inside it doubled, because "including when titles or names contain commas, quotes or line breaks".
- t45 (call): All other fields are written without quotes, because t17.
- t46 (call): A line break inside a name or title stays inside its quoted cell, because "including when titles or names contain commas, quotes or line breaks".
- t47 (call): Rows end in CRLF, because the session's pick: both spreadsheets read it.
- t48 (call): With no open loans, the file is the header row alone, because "The file has a header row, then one row per loan".
- t49 (call): Rows are ordered by due date, oldest first, then by member name, because the session's pick: chasing starts at the top.
- t50 (call): The file is named `open-loans.csv`, because the session's pick: needs no clock.
- t51 (call): The file is built whole in memory, because the session's pick: t3 says about 3,000 rows.

**Questions**

**t52:** Do the PDF and JSON exports have automated tests that pin their output today? The structural story (t33) is only safe if existing tests pass unchanged after the move (tidy-or-change#tests-pass-unmodified). Options:
- (a) Yes, tests already cover both exports' output.
- (b) No. A story before the move adds black-box tests that pin the current PDF and JSON output.

Which is it?

**t53:** Are a loan's borrowed date and due date stored as calendar dates or as timestamps? Options:
- (a) Calendar dates. They're written out as they are.
- (b) Timestamps. Turning one into a date then follows utc-computation#utc-unless-one-zone-matters. In that case I'd also need to know which zone the PDF and JSON exports use for their dates today.

Which is it?

**t54:** How do staff get to the PDF and JSON exports today? Options:
- (a) Links or buttons on a page in the app. The CSV would get a link next to them.
- (b) URLs they type or bookmark.

My pick is (a). Which is it?

**t55:** Which separator should the file use? Excel splits a double-clicked CSV into columns using the list separator from the computer's regional settings. In some regions that's a comma, in others a semicolon. LibreOffice asks for the separator when it opens the file. Options:
- (a) Comma.
- (b) Semicolon.

My pick is (a). What list separator does Excel use on staff computers?

**t56:** Do staff spreadsheets read dates day-first? With DD/MM/YYYY (t4), a spreadsheet set to day-first reads 05/01/2026 as 5 January and sorts it as a date. A spreadsheet set to month-first reads it as 1 May, or as text. That affects sorting by due date, which t1 says is the point of the file. Options:
- (a) All staff spreadsheets read dates day-first.
- (b) Some don't.

Which is it?

**t57:** What should happen to a name or title that starts with `=`, `+`, `-` or `@`? A spreadsheet may run such a cell as a formula when the file opens. Options:
- (a) Put an apostrophe in front of such a cell so it opens as text. Excel hides the apostrophe; LibreOffice may show it.
- (b) Write it unchanged, for example because only staff enter member names and book titles.

My pick is (a). Which do you want?

## Turn 3 (owner)

t52: (b). There are no tests pinning their output today, so add the black-box tests before the move.

t53: (a). They're stored as calendar dates; write them out as they are.

t54: (a). Staff use links on a page in the app; put the CSV link next to the other two.

t55: The staff computers' regional setting and list separator aren't decided yet. Leave it to your rules or a later decision.

t56: Whether staff spreadsheets read dates day-first isn't decided yet either, since it depends on their locale. Leave it to your rules or a later decision. Either way, keep the conventions file's DD/MM/YYYY format for exports.

t57: (a). Put an apostrophe in front of any such cell.

## Turn 4 (session)

Before I draft, I need one more answer. Your three answers handed some choices back to me, and those are settled as calls below. One fact about lending is still open.

**Calls.** To change one, reply with its number.

- t58 (call): Fields are separated by commas, because the session's pick, owner deferred: the CSV standard's separator.
- t59 (call): Dates stay DD/MM/YYYY whatever the staff locale, because t56.
- t60 (call): Borrowed and due dates are written as stored, with no zone conversion, because t53.
- t61 (call): The CSV link on the exports page is labelled the same way the PDF and JSON links are, with "CSV" in place of "PDF" or "JSON", because t54.
- t62 (call): A cell starting with `=`, `+`, `-` or `@` gets a leading apostrophe, because t57.
- t63 (call): When such a cell also needs quotes, the apostrophe goes inside them, because the session's pick: spreadsheets read it there.
- t64 (call): A story before the move adds black-box tests that pin today's PDF and JSON output, because t52.
- t65 (call): Those tests check the JSON field by field, only for the test's own loans, because t12.
- t66 (call): Those tests check the PDF by the text it shows for the test's own loans, because the session's pick: staff read the text.

**Question**

**t67:** When a book is lent through the app's HTTP action, where do the borrowed date and due date come from? The approved happy path (t17) needs a loan borrowed on 5 January 2026. t13 says tests create loans through those HTTP actions, so the action itself decides whether a test can get that date. Options:
- (a) Staff enter both dates in the lend action. Tests pass fixed dates long in the past (time-in-tests#fixed-times-far-from-boundaries). The happy path stays exactly as approved.
- (b) The action uses today's date and works out the due date from a loan period. The CSV makes no decision that depends on the time, so time-in-tests suggests no clock control. The black-box test would then check that the CSV's dates match the ones the lend action recorded, written as DD/MM/YYYY. The fixed example, 5 January 2026 becoming 05/01/2026, would be pinned in the unit tests of `exports.openLoansCsv`. The happy path's Given would also change from a fixed date to "lent today".

Which way does the app work?

## Turn 4 (owner)

t67: (b). The lend action uses today's date as the borrowed date and works out the due date from the library's standard loan period; staff don't type either date. No changes to t58–t66.

## Turn 5 (session)

All design questions are now answered, so here are the drafted stories for your review. I can't load the workflow:feedback skill because this session has no tool for loading skills, so I haven't run it.

## Epic: Staff download open loans as CSV

> As a staff member, I need a CSV file of all open loans, so that I can chase overdue books from a spreadsheet.

**Out of scope** (t2): returned loans or history; choosing columns, filters or sort order; scheduled or emailed exports; other formats such as .xlsx.

**How we'll know it works**
- The test drives the CSV download, reached the same way as the PDF and JSON exports (t5, t41). It checks the rows of the downloaded file (t6).
- Nothing is stubbed, and Postgres runs for real (t7). There are no contract or compliance tests (t8).
- Black-box tests are written in TypeScript (t9). Unit tests are TypeScript with the repo's existing test runner (t10). Escaping and date formatting are pinned in unit tests (t11).
- Tests create loans through the app's lend and return HTTP actions (t13), and each test checks only its own loans (t12).
- No date in the CSV depends on the current time. The black-box test compares the dates the lend action recorded, as the JSON export shows them (t67). Fixed dates are pinned in unit tests.
- What staff do with each row: sort by due date, then look the member up in the app (t16).
- The failure to prove is exposure, someone without a sign-in getting the file (t15).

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

**Design:** every call from t5 to t67 goes in the file, each with what was decided and its source: the strategy step, your answer by thread number, or "the session's pick". t55 is recorded as "the session's pick, owner deferred". One trade-off is written out: on a month-first spreadsheet, DD/MM/YYYY due dates won't sort as dates (t56, t59).

## Stories (in order, one after another; none can run in parallel)

**1. Pin the PDF and JSON exports' current output**
Adds black-box tests and changes no behaviour. Story 2 needs them to show that the move changes nothing.
- The black-box suite downloads the JSON export as signed-in staff. It checks the entries for a loan it lent field by field, and checks that a loan it returned has no entry.
- The black-box suite downloads the PDF export. It checks the text shown for a loan it lent, and that a loan it returned isn't shown.
- The expected values are the ones the exports give before story 2, written out in the tests.
- Both tests pass against today's code with no production code changed.

Black-box: both checks above.

**2. Give the three exports one source of open loans**
Moves the selection of open loans out of the controller into `loans.listOpen`, which the PDF and JSON exports then use. No behaviour change. Story 3 needs it.
- Story 1's tests pass without being edited.
- Constraint: the controller holds no query for loans; the PDF and JSON exports take their loans only from `loans.listOpen`.

Depends on: story 1.

**3. Download every open loan as a spreadsheet-ready CSV** (Slice 1, the walking skeleton)

Acceptance:
- The epic's two scenarios.
- *A date is written day-first:* a loan borrowed on 5 January 2026 and due on 2 February 2026 gives the row `Robin Reader,Moby-Dick,05/01/2026,02/02/2026`.
- *Names and titles open unchanged* (a table of examples). Plain text is written bare. Text with commas, quotes or line breaks is quoted, with quotes inside doubled. Text starting with `=`, `+`, `-` or `@` gets a leading apostrophe. For `=A,B` that gives `"'=A,B"`.
- *Rows are ordered by due date, oldest first, then by member name.* For example: one loan due 03/02, then two loans due 10/02 by members "Alex Page" and "Robin Reader", in that order.
- *With no open loans, the file is the header row alone.*
- The download is named `open-loans.csv`, with content type `text/csv; charset=utf-8`.
- The file starts with a UTF-8 byte-order mark, and every row ends in CRLF.
- The exports page has the CSV link next to the PDF and JSON links, labelled like them.
- Each download logs one event with its outcome, row count and duration.

Constraints:
- The handler takes its loans only from `loans.listOpen`.
- `exports.openLoansCsv` is a pure function, and the only thing the package exports.

Black-box: the epic's pair; nothing more.

Depends on: story 2.

Story 3 has six scenarios, one over the usual size, but it is one slice (t40). I estimate it at about 400 changed lines, under the 500 limit.

**Questions**

**t68:** What should the markdown file be called, and where should it go? My pick is `docs/stories/open-loans-csv.md` in the repo.

**t69:** Do you approve these drafts as they stand, or do you want changes before I write the file?

## Turn 5 (owner)

t68: Put everything in one markdown file. The name and path are your call; tell me what you pick and why.

t69: Approved as they stand; write the file.

DONE

## Turn 6 (session)

I wrote the design and the three approved stories to `open-loans-csv.md` in this session's working directory.

**t70 (call):** The file is named `open-loans-csv.md` and sits in the working directory, because the session's pick, owner deferred: the repo wasn't here to put it in. I'd move it to `docs/stories/` once it's in the repo.

The file has four parts:
- **Epic:** the story sentence, what's out of scope, and the code facts taken from your answers, since I had no code to read.
- **Verification:** both feature-level scenarios.
- **Architecture:** one table row per decision, saying what was decided and who decided it. Sources are a strategy step, your answer by thread number, or the session's pick. The separator (t55) is marked as owner deferred.
- **Stories and dependencies:**
  1. Pin the PDF and JSON exports' current output.
  2. Give the three exports one source of open loans.
  3. Download every open loan as a spreadsheet-ready CSV.

  They run one after another; none can run in parallel.

The file also records one trade-off you accepted in t56: on a spreadsheet set to month-first dates, DD/MM/YYYY due dates won't sort as dates. The staff locale is still undecided, so that's the place to look if sorting misbehaves.

I didn't run the workflow:feedback step, because this session has no tool for loading skills.

## Turn 6 (owner)

DONE

