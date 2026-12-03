# Session P01

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm starting with phase 1, the Goal. I tried to open the working directory to read the app's code (router, the export controller, the conventions file), but I can't list it from here, and I don't see the library app in it. Facts like where staff reach the PDF and JSON exports should come from the code, not from you, so I need the repo first.

**Draft sentence:**
> As a library staff member, I need to download all open loans as a CSV file, so that **‹outcome›**.

Your items 2–4, 6 and 7 are checks on that capability, so they go in the acceptance. Item 5, the date format, is a design choice for phase 3 because your conventions file and the newer code disagree. I'm leaving it alone until then.

**t1:** Why do staff want the CSV? Please give one reason, which becomes the outcome. Options I can see:
- (a) so that they can sort and filter the loans in a spreadsheet, for example to chase overdue books
- (b) so that they can load the loans into another tool or system
- (c) something else

I'd pick (a), because your item 3 is about opening the file in a spreadsheet program. Which is it?

**t2:** In one sentence and in your own words, what will be true after this ships that isn't true today?

**t3:** These are the out-of-scope lines I'd propose. Please keep, strike or change each one:
- Not loans that have been returned. Only open loans are exported.
- No filtering or choosing columns before download. The file always holds every open loan with the four columns.
- No scheduled or emailed export. Staff download the file when they want it.
- No new export formats besides CSV.

**t4:** Where is the library app's repository on disk? Once I have the path, I'll read the router, the export controller and the conventions file before asking anything else.

## Turn 1 (owner)

t1: (a). Staff sort and filter the loans in Excel or LibreOffice, mostly to chase overdue books.

t2: Staff can download every open loan as a CSV that opens cleanly in Excel or LibreOffice, which they can't do today.

t3: Keep all four. On the second one: no filters at all, so it's all open loans every time, in the order member, book, borrowed date, due date. There are about 3,000 open loans at any time.

t4: The repo isn't available in this session. Work from the first prompt and my answers. Where something would normally come from the code, write it down as an assumption to check against the code later.

## Turn 2 (session)

Goal settled:

> As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in Excel or LibreOffice to chase overdue books.

Exit test (t2, your words): *Staff can download every open loan as a CSV that opens cleanly in Excel or LibreOffice, which they can't do today.*

This builds code, so the architecture phase will run after this one. Now phase 2, Verification. As you asked in t4, I'm writing down code facts as assumptions to check later:

- **A1:** The PDF and JSON exports are Express GET routes in the large controller, behind the app's existing staff sign-in.
- **A2:** The repo already has a unit test runner and a way to run HTTP tests against a real Postgres.

**Calls** (correct any of them by its number):

- t5 (call): The test drives an HTTP GET on a CSV export route next to the PDF and JSON export routes, because "Staff reach the new export in the same way they reach the other two".
- t6 (call): The test checks the HTTP response: its status, content type, download header and body, because testing__black-box-integration#enter-through-public-interface.
- t7 (call): Postgres runs for real and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): No contract tests, because guidance/index.md, testing__contract (nothing outside the app is stubbed).
- t9 (call): No shared compliance suite, because guidance/index.md, compliance-test-suites (there is only one implementation).
- t10 (call): The HTTP tests are written in TypeScript, because "written in TypeScript on Node".
- t11 (call): The unit tests are written in TypeScript with the repo's existing runner, because "written in TypeScript on Node".
- t12 (call): Vitest is used if the repo has no unit runner, because the session's pick: runs TypeScript directly, fast.
- t13 (call): CSV escaping, date formatting and building each row are proven in unit tests, not over HTTP, because testing#push-tests-down; not over HTTP: slow, failures don't localise.
- t14 (call): The happy path is one download that holds every open loan and no returned loan, because testing__black-box-integration#one-happy-one-unhappy.
- t15 (call): The unhappy path is a request without a staff sign-in, which gets no loan data, because testing__black-box-integration#one-happy-one-unhappy; not split columns: wrong result ranks below exposure.
- t16 (call): The response is sent as a download (`text/csv`, `Content-Disposition: attachment`), because "download a CSV file".
- t17 (call): Dates are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: the conventions file has an entry.
- t18 (call): The member column holds the member's name, because "member names contain commas".
- t19 (call): The book column holds the book's title, because "book titles … contain commas".
- t20 (call): The header row is `Member,Book,Borrowed date,Due date`, because "the member, the book, the borrowed date and the due date".
- t21 (call): A field that holds a comma, a quote or a line break is wrapped in double quotes, with each quote inside it doubled, because "opens correctly in a spreadsheet program".
- t22 (call): The file is UTF-8 with a byte-order mark, because t2 "opens cleanly in Excel"; not plain UTF-8: Excel mangles accented names.
- t23 (call): Lines end in CRLF, because the session's pick: the CSV standard's line ending.
- t24 (call): Rows are sorted by due date, earliest first, then by loan id, because the session's pick: overdue loans show first.
- t25 (call): The file is named `open-loans.csv`, because the session's pick: no clock read needed.

**Questions:**

**t26:** Which separator should the file use? Excel uses the separator from the computer's regional settings when you double-click a CSV. In regions that write decimals with a comma, it expects `;` and puts a comma-separated file all in one column. LibreOffice asks on open either way.
- (a) Comma, the CSV standard. This works on double-click where Excel's list separator is a comma.
- (b) Semicolon. This works on double-click where Excel's list separator is a semicolon.
- (c) Comma, with a `sep=,` first line. Excel honours it, but LibreOffice shows it as an extra row above the header.

I'd pick (a) unless your staff's Excel uses `;`. Which separator do their machines expect?

**t27:** What does a staff member do next with each open-loan row? My guess: they filter to rows whose due date has passed and contact that member to ask for the book back. If that's right, how do they reach the member? The four columns give only a name, so would they need something more, such as a member number or email? You fixed four columns in t3, so I'm asking rather than adding one.

Once these are answered, I'll show you the happy-path scenario to approve and then go on to the architecture questions.

## Turn 2 (owner)

t26: Which region or locale our staff's machines use isn't decided yet, so I can't tell you which separator their Excel expects. Leave it to your rules or a later decision.

t27: Yes, they filter to overdue rows and chase the member. They look the member up in the app by name to get contact details. Keep it to the four columns: member, book, borrowed date, due date.

## Turn 3 (session)

I'm taking t26 as handed back to me, and t27 is settled: four columns, and staff look members up in the app by name.

Below are the rest of phase 2 (the happy and unhappy paths for you to approve) and all of phase 3 (architecture). You can correct any call by its number. There's one question at the end.

**More assumptions to check against the code later:**
- **A3:** Today the PDF and JSON exports both pick open loans by the same rule, in a query inside the large controller.
- **A4:** The borrowed and due values are stored as dates without a time.
- **A5:** Staff reach the PDF and JSON exports through links on one page of the app.
- **A6:** The app already logs server errors somewhere the team looks.
- **A7:** A member has one name as the app shows it, and that name goes in the Member column.

**Calls:**

- t28 (call): Fields are separated by commas, because the session's pick, owner deferred: it is the CSV standard's separator.

  Risk: if your staff's Excel expects `;`, double-clicking the file will show everything in one column. This is worth revisiting once their locale is decided.
- t29 (call): The PDF, JSON and CSV exports all use one shared function to pick the open loans, because earned-abstraction#extract-shared-part; not a copied query: the lists could drift apart.
- t30 (call): Each of the three formats is rendered by its own code, because earned-abstraction#evaluate-at-three.
- t31 (call): The system has a capability that decides which loans are open, because domain-first-packaging#identify-domains.
- t32 (call): That capability is named `loans`, because "all open loans".
- t33 (call): The system has a capability that turns open loans into the files staff download, because domain-first-packaging#identify-domains.
- t34 (call): That capability is named `exports`, because "two exports of open loans".
- t35 (call): `exports` makes one function public, `exports.openLoansCsv`, because domain-first-packaging#exports-extend-package-name.
- t36 (call): `loans` makes `loans.findOpen` public, because domain-first-packaging#exports-extend-package-name.
- t37 (call): The escaping, date formatting and sorting inside `exports` stay private, because intentionally-public#default-unexported.
- t38 (call): `exports.openLoansCsv` takes its own row type and does not import `loans`, because domain-first-packaging#no-sibling-domain-imports.
- t39 (call): The CSV route handler only coordinates: it fetches the open loans, passes them to `exports.openLoansCsv` and sends back the result, because compute-or-coordinate#logic-apart-from-collaborators.
- t40 (call): The handler is given `loans.findOpen` ready to use, because testing__unit#collaborators-received-set-up.
- t41 (call): `exports.openLoansCsv` is a pure function that turns rows into the file's content, because compute-or-coordinate#logic-apart-from-collaborators.
- t42 (call): `loans` owns the loan data, and the exports only read it through `loans.findOpen`, because boundary-communication#single-owner.
- t43 (call): The controller's own open-loans query is removed, and the PDF and JSON exports call `loans.findOpen` instead, because boundary-communication#remove-back-doors.
- t44 (call): The PDF and JSON rendering stays in the controller, because tidy-or-change#find-structural-obstacles; not moved too: it doesn't block this goal.
- t45 (call): Moving the open-loans query out of the controller is its own structural story, which lands before the CSV story, because tidy-or-change#plan-changeset-sequence.
- t46 (call): The two stories ship and roll back separately, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t47 (call): A download stores and changes nothing, so a download that stops part way is redone by downloading again, because tenets/design-for-replay.md, Relying on another system.
- t48 (call): A borrowed or due value stored as a date is written as stored, with no time zone conversion, because guidance/index.md, utc-computation.
- t49 (call): A borrowed or due value stored as a timestamp gets its date in UTC, because utc-computation#utc-unless-one-zone-matters.
- t50 (call): No feature flag, because flag-your-changes#decide-what-needs-flag.
- t51 (call): The signal that the structural story broke something is the existing PDF and JSON tests failing, since they must pass unchanged, because tidy-or-change#tests-pass-unmodified.
- t52 (call): The CSV route logs each failed download as an error that names the route, because dont-fly-blind#no-failure-signals; not a download count: that measures activity, not health.
- t53 (call): The feature's reasoning is kept in this file's design section, because say-it-once#feature-reasoning-in-design-doc.
- t54 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t55 (call): The CSV export is one slice, slice 1, because thin-vertical-slice#one-slice-not-split.
- t56 (call): The CSV link sits next to the PDF and JSON links, because "Staff reach the new export in the same way they reach the other two".
- t57 (call): The HTTP tests check only the rows for the loans they created, not the whole file, because testing__black-box-integration#scope-data-per-test.
- t58 (call): The CSV reuses the existing DD/MM/YYYY formatter if one is found, because earned-abstraction#search-before-implementing.

**t59:** Do you approve this happy and unhappy pair as the feature's definition of done? Both scenarios run as HTTP tests against a real Postgres.

```gherkin
Scenario: a staff member downloads every open loan as a CSV
  Given a staff member signed in
  And member M1 "Eva Lund"
  And member M2 "Berg, Anna"
  And book B1 "The Hobbit"
  And book B2 with the title
    """
    Salt, "Sugar"
    and Spice
    """
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  And open loan L2 of B2 to M2, borrowed 2026-02-14, due 2026-03-14
  And loan L3 of B1 to M2, borrowed 2026-01-05, returned 2026-01-20
  When the staff member downloads the open-loans CSV
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the body starts with the UTF-8 byte-order mark
  And the first row is "Member,Book,Borrowed date,Due date"
  And the rows for M1 and M2 are these, in this order, each ending in CRLF:
    """
    "Berg, Anna","Salt, ""Sugar""
    and Spice",14/02/2026,14/03/2026
    Eva Lund,The Hobbit,02/03/2026,30/03/2026
    """
  And the file has no row for L3

Scenario: a request without a staff sign-in gets no loans
  Given member M1 "Eva Lund"
  And book B1 "The Hobbit"
  And open loan L1 of B1 to M1, borrowed 2026-03-02, due 2026-03-30
  When someone who is not signed in requests the open-loans CSV
  Then the response is the refusal the PDF export gives to a request that is not signed in
  And the body does not hold "Eva Lund"
```

Once you've answered t59, I'll draft the two stories and write the file.

## Turn 3 (owner)

t59: Yes, approved. That pair is the definition of done: the four columns in that order, DD/MM/YYYY dates as the conventions file says, all open loans, and no loans for a request that isn't signed in.

## Turn 4 (session)

The happy and unhappy pair is approved (t59). Below are the two stories for review before I write the file. The workflow:feedback skill isn't available in this session, so I can't include its counts line.

---

## Epic: Open loans as a CSV download

> As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in Excel or LibreOffice to chase overdue books.

**What changes when this ships (t2):** "Staff can download every open loan as a CSV that opens cleanly in Excel or LibreOffice, which they can't do today."

**Out of scope (t3):**
- Returned loans.
- Filters or a choice of columns.
- Scheduled or emailed exports.
- Formats other than CSV.

**Verification:**
- The tests drive an HTTP GET on the CSV route and check the response (t5, t6).
- Postgres runs for real and nothing is stubbed (t7). There are no contract tests (t8) and no shared compliance suite (t9).
- The HTTP tests are in TypeScript (t10). Unit tests use the repo's existing runner, or Vitest if there is none (t11, t12).
- Escaping, date formatting, row building and sort order are proven in unit tests of `exports.openLoansCsv` (t13).
- What staff do next with each row (t27): filter to overdue loans and look the member up in the app by name.
- The HTTP tests check only the rows for the loans they created (t57).
- The approved happy and unhappy pair is the definition of done (t59).

**Architecture:** the calls t28 to t58 above, each with its source, and assumptions A1 to A7.

---

### Story 1: Pick open loans for every export in one place

*Structural.* This moves the controller's open-loans query into `loans.findOpen`, and the PDF and JSON exports call it from then on. Story 2 needs this so that the CSV lists the same loans.

**Acceptance:**
- `loans.findOpen` returns the loans the controller's query returned.
- The PDF and JSON exports get their loans from `loans.findOpen`.
- The controller no longer queries loans for the exports.
- The existing PDF and JSON export tests pass with no change to their assertions or setup.

**Black-box:** none.

**Notes:** If the PDF and JSON exports have no tests today (A3), tests that pin down their current output land first, in this story.

---

### Story 2: Download every open loan as a CSV that opens cleanly in a spreadsheet

*Slice 1, the walking skeleton.*

As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in Excel or LibreOffice to chase overdue books.

**Out of scope:** any change to what the PDF or JSON exports produce.

**Acceptance:**

```gherkin
Scenario: every open loan is a row and a returned loan is not
  (the epic's happy scenario, unchanged)

Scenario Outline: each value is written so it sits in its own cell
  Given a staff member signed in
  And an open loan L1 whose <field> is <stored value>
  When the staff member downloads the open-loans CSV
  Then the row for L1 has <cell> in its <field> column

  Examples: (each cell is the exact text; ⏎ marks a line break)
    | field         | stored value            | cell                          |
    | member name   | Eva Lund                | Eva Lund                      |
    | member name   | Berg, Anna              | "Berg, Anna"                  |
    | book title    | Say "Hi"                | "Say ""Hi"""                  |
    | book title    | Salt⏎Spice              | "Salt⏎Spice"                  |
    | book title    | Salt, "Sugar"⏎and Spice | "Salt, ""Sugar""⏎and Spice"   |
    | borrowed date | 2026-01-05              | 05/01/2026                    |
    | due date      | 2026-12-31              | 31/12/2026                    |

Scenario: loans due the same day are listed in the order they were made
  Given a staff member signed in
  And member M1 "Eva Lund"
  And book B1 "The Hobbit"
  And book B2 "Dune"
  And open loan L4 of B1 to M1, borrowed 2026-03-01, due 2026-04-01
  And open loan L5 of B2 to M1, borrowed 2026-03-01, due 2026-04-01, made after L4
  When the staff member downloads the open-loans CSV
  Then the row for L4 comes before the row for L5

Scenario: with no open loans the file holds only the header row
  Given a staff member signed in
  And no open loans
  When the staff member downloads the open-loans CSV
  Then the body is the byte-order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario: a request without a staff sign-in gets no loans
  (the epic's unhappy scenario, unchanged)
```

- The page that links the PDF and JSON exports also links "open-loans.csv" right next to them.
- The existing PDF and JSON export tests pass with no change to their assertions or setup.

**Black-box:** none beyond the epic's pair.

**Constraints:**
- The CSV takes its loans from `loans.findOpen`, the same function the PDF and JSON exports use.
- The file for about 3,000 open loans is built and sent in one response, with no paging or background job.

**Notes:** The CSV route goes next to the PDF and JSON routes in the large controller (A1, A5).

**Depends on:** Story 1.

---

**Dependencies:** Story 1 comes first, then Story 2. Nothing can run in parallel, because both stories change the code that serves the exports.

**t60:** What should the markdown file be called? I'd suggest `docs/stories/open-loans-csv.md`. What name do you want?

**t61:** Do you approve these two stories as drafted, or should I change any of them before I write the file?

## Turn 4 (owner)

t60: Your call on the name; tell me what you pick and why. Keep it to one markdown file holding both the design and the stories.

t61: Approved as drafted. Go ahead and write the file.

## Turn 5 (session)

I've written the design and both stories to `docs/stories/open-loans-csv.md`.

- t62 (call): The file is named `docs/stories/open-loans-csv.md`, because the session's pick, owner deferred: it says the feature and keeps story files in a `docs/stories` folder.

**What's in the file:**
- **Epic:** the goal sentence, your answer to t2, and the four out-of-scope lines.
- **Assumptions A1–A7:** code facts I couldn't check without the repo, to compare against the code later.
- **Verification:** the approved happy and unhappy scenarios.
- **Design and architecture:** tables listing each decision with its thread number and who decided it. A decision rests on one of four sources: a strategy step, your words in the prompt, your answer to a thread, or my own pick on a small technical choice.
- **Stories:** the two stories, word for word as you approved them, then the dependency summary.

**What to watch:**
- **The comma separator (t28) is a risk.** You handed it back to me, so I picked comma. If your staff's Excel turns out to expect `;`, double-clicking the file will put each row in one column. Revisit this once you know their region settings.
- **The DD/MM/YYYY dates (t17)** follow your conventions file. Item 5 ("clear to staff") didn't override it.
- **Check the assumptions first when the repo is available.** Three of them change what gets built:
  - A1: the PDF and JSON exports sit behind a staff sign-in. The unhappy-path scenario depends on this.
  - A3: both exports pick open loans the same way and have tests. The structural story depends on this.
  - A4: borrowed and due values are stored as dates without a time. If they're timestamps, t49 applies: their dates are taken in UTC.

## Turn 5 (owner)

DONE

