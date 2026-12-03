# Session P02

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory for the app's code first. It has no `package.json` and no source I can reach, so for now I'm working only from what you wrote. Before anything else, I need to pin down the goal.

**Goal (phase 1)**

Draft story sentence, waiting on t1:

> As a member of library staff, I need a CSV file of all open loans, so that **‹outcome, t1›**.

- **t1:** Why do staff want the loans as a CSV? What do they do with it that the PDF and JSON exports don't let them do? The options I see:
  - (a) Work with the list in a spreadsheet: sort, filter, and chase overdue loans.
  - (b) Hand it to someone outside the app, such as a manager or another system.
  - (c) Something else.

  I'd pick (a), which gives "so that they can sort and filter open loans in a spreadsheet". If two reasons are both true, tell me which one matters most. The other one becomes a second feature.
- t2 (call): The actor is library staff, because "Staff want to download a CSV file of all open loans".
- **t3:** These are the out-of-scope lines I'd propose. Strike, keep or add any of them:
  - No choosing a subset of loans (by member, branch or due date). The file always holds all open loans.
  - No returned or closed loans.
  - No scheduled or emailed exports. Staff download the file when they want it.
  - No importing a CSV back into the app.
- **t4 (exit test):** In one sentence, what will be true after this ships that isn't true today?
- **t5:** Where can I read the code? Later phases need the large controller with the PDF and JSON exports, the router, and the conventions file that sets "DD/MM/YYYY". The options I see:
  - (a) Give me the repo path.
  - (b) Carry on from your description only.

  I'd pick (a). Many design choices here, including how the CSV shares the open-loans query and where the export code lives, should come from the code rather than from guesses.

Once I have your answers, I'll move on to verification, then the design questions (date format, how the three exports share code, naming). I'll ask for the output file's name before I write it.

## Turn 1 (owner)

t1: (a). Staff want to sort, filter and chase overdue loans in a spreadsheet (they use Excel and LibreOffice); that's the one that matters.
t2: Agreed, library staff.
t3: Keep all four lines. No filters on the export, it's all open loans every time.
t4: Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with columns member, book, borrowed date, due date.
t5: (b). There's no repo for you to read here, so carry on from my description.

## Turn 2 (session)

Goal is settled:

> As a member of library staff, I need a CSV file of all open loans, so that I can work through overdue loans in a spreadsheet.

- **Out of scope:** the four lines from t3.
- **Exit test (t4, your words):** "Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with columns member, book, borrowed date, due date."

This work builds code, so the design step (architecture) will run after verification.

**Verification (phase 2)**

These are decisions the prompt or the project's rules already settle. Reply "t‹n›: …" to change any of them:

- t6 (call): The black-box tests drive the app over HTTP with Postgres running for real and nothing stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t7 (call): No contract tests, because guidance/index.md, testing__contract.
- t8 (call): No compliance suite, because guidance/index.md, compliance-test-suites.
- t9 (call): The black-box tests are written in TypeScript, because "It is written in TypeScript on Node".
- t10 (call): The unit tests are written in TypeScript, because "It is written in TypeScript on Node".
- t11 (call): The unit tests run in the test runner the repo already uses, because the session's pick: no second runner to maintain.
- t12 (call): CSV quoting, date formatting and building the rows are proven in unit tests rather than through the endpoint, because testing#push-tests-down.
- t13 (call): Each black-box test creates its own loans and checks that their rows are in the file, without assuming the file holds only its rows, because testing__black-box-integration#scope-data-per-test.
- t14 (call): No rule here depends on the current time, because t4: "every open loan".
- t15 (call): Dates are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: conventions entry decides.
- t16 (call): The file is UTF-8 with a byte-order mark, because t4: "opens cleanly in Excel and LibreOffice"; not without BOM: Excel garbles non-ASCII names.

Questions:

- **t17:** How do staff reach the PDF and JSON exports today? I need the URL pattern and where the links sit. My guess is something like `GET /loans/open.pdf` and `/loans/open.json`, linked from one page. If that's right, the CSV would be `/loans/open.csv` with a link beside the other two.
- **t18:** Do those exports require a signed-in staff account?
  - (a) Yes, behind the app's existing login.
  - (b) No, they're protected only by being on the internal network.

  I'd pick (a).
- **t19:** Which failure should the one "unhappy path" test cover? This assumes t18 is (a). I'd rank them like this:
  - First: a request without a staff login gets no file. The cost would be member names exposed to someone who isn't staff.
  - Second: a title with a comma, quote or line break splits its row in the spreadsheet. The cost would be a wrong result.

  I'd pick the first. The second is still covered: the happy-path test's data will include such a title, and the unit tests cover every case.
- **t20:** What do library staff do next with each loan row? My guess: they filter by due date to find overdue loans, then look the member up in the app to contact them, so the file needs no contact columns. The alternative is adding the member's email or phone to each row.
- **t21:** Which list separator does Excel use on staff machines? When you double-click a CSV, Excel splits columns by the computer's region setting, and in many regions that's a semicolon. A comma-separated file then lands in a single column. The same region setting decides whether Excel reads 05/03/2026 as 5 March. The options:
  - (a) Comma. This is the CSV standard, and LibreOffice asks which separator to use when it opens a file.
  - (b) Semicolon.

  I'd pick whichever matches staff's Excel. If you don't know, check what one staff PC shows under its region's list separator.

Once you've answered, I'll show you the happy-path test for approval, then move to the design questions: how the three exports share code, naming, and splitting the large controller.

## Turn 2 (owner)

t17: Yes, your guess is right: `/loans/open.pdf` and `/loans/open.json`, linked side by side on one loans page. Put the CSV link next to them.
t18: (a), behind the existing staff login.
t19: The first one: a request without a staff login gets no file.
t20: Your guess is right. They filter by due date, then look the member up in the app, so no contact columns.
t21: Staff region settings aren't decided yet, so leave the separator to the session's rules or a later decision.

## Turn 3 (session)

Your answers are recorded. For t21 you handed the separator back, so I'm making the pick and recording it as deferred to me.

**Decisions taken from your answers and the rules.** Reply "t‹n›: …" to change any of them:

- t22 (call): Fields are separated by commas, because the session's pick, owner deferred: the CSV standard, and LibreOffice asks on open.
- t23 (call): The CSV export is served at `GET /loans/open.csv`, because t17.
- t24 (call): Its link sits beside the PDF and JSON links on the loans page, because t17.
- t25 (call): `/loans/open.csv` is behind the existing staff login, because t18.
- t26 (call): The header row is `member,book,borrowed date,due date`, because t4.
- t27 (call): The member column holds the member's name, because "Some book titles and member names contain commas".
- t28 (call): The book column holds the book's title, because "Some book titles and member names contain commas".
- t29 (call): A field is quoted only when it holds a comma, quote or line break, and any quote inside it is doubled, because the session's pick: standard RFC 4180 quoting.
- t30 (call): Each record ends in CRLF, because the session's pick: RFC 4180 line ending.
- t31 (call): The response's Content-Type is `text/csv; charset=utf-8`, because the session's pick: the standard CSV media type.
- t32 (call): The response is an attachment named `open-loans.csv`, because the session's pick: the browser downloads it rather than opening it.
- t33 (call): Rows are ordered by due date, earliest first, because the session's pick: staff re-sort in the spreadsheet anyway.

**Feature-level tests: one happy path, one unhappy path**

```gherkin
Scenario: staff download the open loans as CSV
  Given staff member S signed in
  And member M "Ada Lind, Jr."
  And book B titled
    """
    Salt, "Fire"
    and Ash
    """
  And an open loan of B to M, borrowed 5 March 2026, due 19 March 2026
  When S requests GET /loans/open.csv
  Then the response status is 200
  And the Content-Type is "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body starts with a byte-order mark followed by the line "member,book,borrowed date,due date"
  And the body holds the record
    """
    "Ada Lind, Jr.","Salt, ""Fire""
    and Ash",05/03/2026,19/03/2026
    """

Scenario: a request without a staff login gets no loans
  Given member M "Ada Lind, Jr."
  And M has an open loan
  When a request without a staff login asks for GET /loans/open.csv
  Then the response is the one GET /loans/open.pdf gets without a staff login
  And the body does not contain "Ada Lind, Jr."
```

Verification notes so far:
- Per t20, staff filter rows by due date and then look the member up in the app, so the file has no contact columns.
- The test data is dated far from midnight.

Questions:

- **t34:** Do you approve these two scenarios as the feature's definition of done? Change any line you want.
- **t35:** The black-box tests must set up their members, books and loans through the app's own HTTP routes, not by writing to the database (testing__black-box-integration#enter-through-public-interface). Does the app have HTTP routes for staff to add a member, add a book and lend it? I'd guess yes. If it doesn't, the tests need another way in, and I'll ask about that next.

After that I'll move to the design questions: how the third export shares the open-loans query with the other two, splitting the large controller, naming, and how dates are stored.

## Turn 3 (owner)

t34: Approved as written; those two scenarios are the definition of done.
t35: Yes, staff can add a member, add a book and lend a book through the app's own routes today.

## Turn 4 (session)

Verification is settled: the two scenarios are approved (t34), and the tests set up their data through the app's own routes (t35).

**Design (phase 3).** These decisions are settled by the rules or by your earlier answers. Reply "t‹n›: …" to change any of them:

- t36 (call): Two capabilities take part: the one that lends and returns books, and the export of open loans to staff, because domain-first-packaging#identify-domains.
- t37 (call): The route handler fetches open loans from the lending side and passes them to the export's renderer, so the export code never imports lending, because domain-first-packaging#no-sibling-domain-imports.
- t38 (call): Lending owns the loans data, because boundary-communication#single-owner.
- t39 (call): The PDF, JSON and CSV exports all read open loans through one function that lending exports, never by querying the loans table themselves, because boundary-communication#remove-back-doors.
- t40 (call): That one open-loans function is what the three exports share, and each format renders its result, because earned-abstraction#evaluate-at-three.
- t41 (call): Each format has its own renderer, chosen by its own route, with no switch on format, because earned-abstraction#extract-shared-part.
- t42 (call): The CSV renderer is a pure function from open loans to the file's text, and the route handler only fetches, calls the renderer and sends the result, because compute-or-coordinate#logic-apart-from-collaborators.
- t43 (call): The route handler receives the open-loans function ready to use rather than constructing it, because testing__unit#collaborators-received-set-up.
- t44 (call): Before the CSV story, only the open-loans query moves out of the large controller, and the PDF and JSON rendering stay where they are, because tidy-or-change#find-structural-obstacles.
- t45 (call): Moving that query ships as its own structural change, before the CSV export, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t46 (call): The CSV export ships and rolls back on its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t47 (call): The export stores and changes nothing, so a download that is cut off is simply downloaded again, because design-for-replay, Relying on another system.
- t48 (call): Any time turned into a date for the CSV is turned into a date in UTC, because utc-computation#utc-unless-one-zone-matters.
- t49 (call): No feature flag, because flag-your-changes#decide-what-needs-flag: a new route is opt-in.
- t50 (call): Each CSV request logs one structured event, because dont-fly-blind#no-failure-signals.
- t51 (call): That event records the request's outcome, its row count and its duration, not only that a request arrived, because dont-fly-blind#vanity-metrics.
- t52 (call): The export package exports only the CSV renderer the route calls, because intentionally-public#default-unexported.
- t53 (call): The feature's reasoning is kept once, in the design section of the stories file, because say-it-once#feature-reasoning-in-design-doc.
- t54 (call): The whole file is built in memory before it is sent, because t4: "about 3,000 at any time"; not streaming: too few rows to need.
- t55 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t56 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.

Questions:

- **t57:** What should the export capability's package be called (domain-first-packaging#name-for-domain)?
  - `loanExports`: stresses the files staff download. It misleads by hinting at every loan, not only open ones.
  - `openLoans`: stresses the list itself. It misleads by sounding like lending's own data, which could pull lending logic into it.
  - `loanReports`: stresses staff reading the output. It misleads by suggesting totals and summaries.
  - `circulation`: the library term for lending activity. It misleads by being as broad as lending itself.

  I'd recommend `loanExports`. It names what the package does, turning open loans into files staff download, and the formats sit under it.
- **t58:** Where does the code that lends and returns books live today?
  - (a) In its own module, such as `lending/`. If so, what is the module called?
  - (b) As SQL inside controllers, the way the export controller works.

  My guess is (b). In that case the structural story would create the lending module with just the open-loans function the exports need. I'd then ask you to choose that module's name.
- **t59:** Do the PDF and JSON exports have automated tests today? A structural move counts as safe only when existing tests pass unchanged. If there are none, I'd have the structural story first add black-box tests that pin the current PDF and JSON output, and then move the query. That's my pick for the no-tests case.

## Turn 4 (owner)

t57: Your call; tell me what you pick and why.

t58: (b). Lending lives as SQL inside the controllers, the same way the export controller works. The new module's name is your call; tell me what you pick and why.

t59: No, the PDF and JSON exports have no automated tests today.

## Turn 5 (session)

Thanks. The two names you handed back are below as my picks, followed by what t59's answer means for the plan.

- t60 (call): The export capability is named `loanExports`, because the session's pick, owner deferred: it names what the package does, turning open loans into files, and leaves room for all three formats; not `openLoans`: reads as lending's data.
- t61 (call): The new module that owns loans is named `lending`, because the session's pick, owner deferred: it is the activity that opens and closes loans; not `loans`: it would echo its exports.
- t62 (call): `lending` exports `lending.openLoans`, which returns what the export controller's open-loans query returns today, because domain-first-packaging#exports-extend-package-name.
- t63 (call): `loanExports` exports `loanExports.renderCsv`, because domain-first-packaging#exports-extend-package-name.
- t64 (call): The PDF and JSON exports have no tests, so a first story pins their current output before the query moves, because tidy-or-change#tests-pass-unmodified.
- t65 (call): Those pinning tests go through the PDF and JSON routes over HTTP, because testing#push-tests-down: today no unit test can reach logic inside the controller.
- t66 (call): The PDF is pinned by the text extracted from it, not its bytes, because the session's pick: PDF bytes may embed creation times.
- t67 (call): The CSV link is labelled like the PDF and JSON links, with CSV in place of their format, because t17.
- t68 (call): With no open loans, the file is just the header row, because "The file has a header row, then one row per loan".

That gives three stories, in this order:
1. Pin today's PDF and JSON output (adds tests only).
2. Move the open-loans query into `lending` (structural; story 1's tests pass unchanged).
3. Slice 1, the walking skeleton: the CSV export.

Two questions before I draft:

- **t69:** A member name or book title that starts with `=`, `+`, `-` or `@` gets read by Excel and LibreOffice as a formula. It can show the wrong value or, at worst, run something. The options:
  - (a) Write such text exactly as entered and accept that risk.
  - (b) Put an apostrophe in front of such text, the usual guard. The cell then shows the apostrophe, for example `'-ism`.

  I'd pick (b). Whether member names or titles can come from people outside staff decides how much this matters, and you know that, not me.
- **t70:** What should the markdown file for the design and stories be called? I'd suggest `open-loans-csv-export.md` in the working directory.

## Turn 5 (owner)

t69: (b), put an apostrophe in front. Members can sign up and edit their own names, and titles come in from publisher catalogue imports, so not everything is typed by staff.

t70: One markdown file with the design and all the stories; `open-loans-csv-export.md` in the working directory is fine.

## Turn 6 (session)

I've written the design and the three stories to `open-loans-csv-export.md`. In the design section, every choice carries its thread number and who decided it: your answer, a cited strategy step, or my pick where you handed it back or it was a builder's choice.

One decision came up while I was drafting:

- t71 (call): Loans due on the same day are listed by borrowed date, then by book title, because the session's pick: a stable order that's easy to read.

The three stories run strictly in order:

1. **Pin what staff get from the PDF and JSON exports today.** This adds tests only. Those exports have no tests (t59), so these record their current output through HTTP, including what a request without a staff login gets.
2. **Read open loans from one place for every export.** This is structural. The open-loans SQL moves into a new `lending.openLoans` function, and story 1's tests must pass unchanged.
3. **Download every open loan as a CSV that opens cleanly in a spreadsheet.** This is the new export. Its acceptance covers:
   - the two approved scenarios
   - a table of quoting and formula-guard cases, with the apostrophe from t69
   - order by due date, and ties
   - the header-only file when nothing is open
   - the link beside the PDF and JSON links
   - UTC dates when a value is stored as a time
   - the PDF and JSON still answering as story 1 recorded

   It also guarantees the CSV lists the same loans as the PDF and JSON, because all three read from `lending.openLoans`. A reviewer checks that, so it's listed under Constraints.

Two things to know:

- **Excel region is still unconfirmed.** The commas (t22, which you handed back) and the DD/MM/YYYY dates (t15, from your conventions file) both assume staff's Excel splits on commas and reads the day first. Excel follows each computer's region setting. Until you know staff's settings, check that once on a staff PC when the CSV first ships.
- **Feedback step skipped.** The skill asks me to run `workflow:feedback` before showing the stories, but I had no way to load it in this session, so that step and its counts line are missing.

**t72:** Please read through the file. Do you approve the three stories as written, or what should change?

## Turn 6 (owner)

t72: Yes, I approve the three stories as written. I'll have someone check the Excel region on a staff PC when the CSV first ships.

DONE

## Turn 7 (session)

You approved the three stories, so `open-loans-csv-export.md` is the final version. Nothing else needs writing.

The stories run in this order:
1. Pin the PDF and JSON exports' current output with tests.
2. Move the open-loans SQL into `lending.openLoans`.
3. Build the CSV export.

When the CSV first ships, the check on a staff PC should confirm two things in Excel: the columns split on commas, and a date like 05/03/2026 reads as 5 March.

## Turn 7 (owner)

DONE

