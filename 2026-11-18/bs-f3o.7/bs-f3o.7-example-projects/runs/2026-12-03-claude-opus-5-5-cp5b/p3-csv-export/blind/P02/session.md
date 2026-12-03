# Session P02

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm in phase 1 (Goal), and you're here, so I'll ask before drafting anything. I couldn't read any code: the working directory has no `package.json` or conventions file. Until I have the repository I'm working only from your description.

**Draft story sentence** (the outcome is missing until you answer t2):

> As a library staff member, I need to download all open loans as a CSV file, so that I can _<outcome, see t2>_.

**t1:** Who downloads this file? Is it any staff member who can reach the PDF and JSON exports today, or one group, such as circulation desk staff? I'd pick any staff member who can reach the other two exports.

**t2:** Why do staff want a CSV when the PDF and JSON already exist? What will they do with the file that they can't do now? Some options:
- (a) Sort and filter open loans in a spreadsheet to chase overdue books.
- (b) Pass the list to someone or something that only takes spreadsheets.
- (c) Combine it with other data, such as member contact lists.

I'd pick (a). If more than one reason applies, tell me which one matters most. The others would become separate features.

**t3:** Here are the lines I propose for what's out of scope. For each one, tell me whether to keep it or strike it:
- Returned (closed) loans. The file holds open loans only.
- Letting staff filter, sort or choose columns before downloading. The file always holds every open loan.
- Columns beyond member, book, borrowed date and due date, such as an overdue flag or fines.
- Scheduled or emailed exports. Staff download the file when they ask for it.
- Excel (`.xlsx`) or any format other than CSV.

**t4:** In one sentence: once this ships, what is true that isn't true today?

**t5:** Where is the repository? To name the entry point I need to read:
- the large controller
- the routes the PDF and JSON exports use
- how staff reach those exports
- the conventions file

The options are a path I can read, or no code, in which case I work only from your description and record the code facts as stated by you. I'd pick a path.

Once these are answered I'll move on to verification and then architecture. That's where the date format gets settled: the conventions file says "DD/MM/YYYY", newer code uses ISO, and you asked for dates that are clear to staff. Whether the three exports share code gets settled there too. I'll record each decision with its source in the one markdown file.

## Turn 1 (owner)

t1: Any staff member who can reach the PDF and JSON exports today.

t2: (a) matters most: staff sort and filter open loans in a spreadsheet (Excel or LibreOffice) to chase overdue books. The others aren't needed now.

t3: Keep all five out-of-scope lines. No filters: the file holds all open loans every time, columns in the order member, book, borrowed date, due date.

t4: Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with no changes to the PDF and JSON exports.

t5: No code. Work from my description and record the code facts as stated by me.

## Turn 2 (session)

The goal is settled:

> As a staff member who can reach the PDF and JSON exports, I need to download every open loan as a CSV file, so that I can sort and filter open loans in a spreadsheet to chase overdue books.

**After this ships (t4, your words):** "Staff can download every open loan (about 3,000 at any time) as a CSV that opens cleanly in Excel and LibreOffice, with no changes to the PDF and JSON exports."

**Out of scope (t3):** returned loans; filters, sorting or column choice before download; columns beyond the four; scheduled or emailed exports; any format but CSV.

This changes code, so the architecture phase runs after this one. We're now in phase 2, verification. I can't show you the happy-path draft yet because it depends on t6, t9 and t11 below.

**Calls** (each stands on its source; reply "t<n>: …" to change one):

- t6 (call): The tests that drive the export are written in TypeScript, because "It is written in TypeScript on Node".
- t7 (call): The black-box tests run the app and its Postgres for real and stub nothing, because testing__black-box-integration#real-inside-stub-outside.
- t8 (call): No contract tests, because testing__contract, SKIP WHEN: every dependency is under your control.
- t9 (call): No compliance suite, because compliance-test-suites, SKIP WHEN: there is only one implementation.
- t10 (call): The unhappy path is a request with no staff sign-in being refused with no file, because testing__black-box-integration#one-happy-one-unhappy; not a title breaking a row: exposure ranks above wrong result.
- t11 (call): CSV escaping, date formatting and row layout are proven in unit tests, not through the endpoint, because testing#push-tests-down.
- t12 (call): Unit tests are written in TypeScript, because "It is written in TypeScript on Node".
- t13 (call): Both kinds of test run in Vitest, because the session's pick: runs TypeScript without a build step.
- t14 (call): The black-box tests drive the Express app over HTTP with supertest, because the session's pick: standard for Express apps.
- t15 (call): Dates in the CSV are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: the conventions file covers every export.
- t16 (call): The file is UTF-8 and starts with a byte order mark, because t4 "opens cleanly in Excel and LibreOffice".
- t17 (call): The header cells are "Member", "Book", "Borrowed date", "Due date" in that order, because t3 "columns in the order member, book, borrowed date, due date".
- t18 (call): A field holding the separator, a double quote or a line break is wrapped in double quotes, with any double quote inside it doubled, because "including when titles or names contain commas, quotes or line breaks".
- t19 (call): Rows end with CRLF, because the session's pick: RFC 4180 line ending.
- t20 (call): Rows come in the same order as the PDF export lists them, because the session's pick: the order staff already know.
- t21 (call): The response is sent as an attachment named `open-loans.csv`, because "Staff want to download a CSV file".

**Questions:**

**t22:** What URLs do the PDF and JSON exports answer at today, and how do staff get to them: a link or button on a page (which one), or a URL they type? The new export's route and link follow the same pattern. I'd pick a sibling URL with a link next to the other two.

**t23:** What does the app answer today when the PDF or JSON export is requested without a signed-in staff member? Options: 401, 403, or a redirect to the login page. I'd guess a redirect to the login page, but this is a fact only you know.

**t24:** How do loans get into the app: through HTTP routes, for example staff adding members and books and checking a book out, or another way? The black-box tests should create their data the way a user does (testing__black-box-integration#enter-through-public-interface). If there is an HTTP way, I'd use it.

**t25:** What do the PDF and JSON exports show for the member and the book? For example, the member's name, member number or both, and the book's title or title plus copy number. I'd pick: the CSV shows exactly what the PDF shows.

**t26:** What does a staff member do with each loan row next? My guess: they sort by due date, find the rows that are past due, and contact that member to return the book. If that's right, the member column has to identify the member without doubt, which ties into t25.

**t27:** Which list separator do your staff's spreadsheets expect when they open a CSV? Excel follows the computer's regional setting, and in some regions it expects a semicolon, so a comma-separated file lands in one column. Options:
- (a) comma
- (b) semicolon
- (c) comma, plus a `sep=,` first line for Excel. LibreOffice shows that line as a row.

I'd pick whichever separator your staff's Excel expects; with no other information, (a).

**t28:** A title or name starting with `=`, `+`, `-` or `@` is read by Excel and LibreOffice as a formula. It can then show an error or the wrong value, and a crafted name can run a formula. Options:
- (a) put a `'` before such a value so it opens as text. The apostrophe is then visible in the cell.
- (b) write the value unchanged.

I'd pick (a).

## Turn 2 (owner)

t22: Both exports are buttons on the Loans page, at `/loans/export.pdf` and `/loans/export.json`, and staff click them rather than typing URLs. A sibling URL with a CSV button next to the other two is fine.

t23: It redirects to the login page.

t24: Yes, loans come in over HTTP. Staff add members and books and check books out through the app's routes, so use those.

t25: The PDF shows the member's name with their member number, and the book's title. The CSV should show exactly what the PDF shows.

t26: That's right. Staff sort by due date, find the overdue rows and contact the member to bring the book back.

t27: Our staff's region and locale aren't decided yet, so I can't tell you which separator their Excel expects. Leave it to the session's rules or a later decision.

t28: Go with (a), the leading apostrophe.

## Turn 3 (session)

I've recorded t22 to t26 and t28 as your answers. Two things are left before I can show you the happy-path draft.

**t29 (call):** Fields are separated by commas, because the session's pick, owner deferred: it's the RFC 4180 default, and LibreOffice asks which separator to use when it opens a file.

On t15, a fact about how spreadsheets open the file, not a proposal: whether Excel reads "DD/MM/YYYY" as a date depends on the same regional setting as t29. That decides whether sorting by due date sorts by date or as text. t15 stands on the conventions file unless you rework it.

**t30:** The PDF shows the member's name with their member number in one cell. How exactly is that written? For example, `Eva Lind (1042)`, `1042 Eva Lind`, or something else, including how the name is ordered. The CSV's member cell will be written the same way, and the scenarios need the exact form.

## Turn 3 (owner)

t29: Fine, comma it is. On t15, keep the conventions file's DD/MM/YYYY format for exports; I'm not reworking it.

t30: The PDF writes the name first, then the member number in parentheses, like `Eva Lind (1042)`. Use the same form in the CSV.

## Turn 4 (session)

I've recorded t29 and t30.

I can't show the happy-path draft yet. Its row needs exact borrowed and due dates, and in the tests those come from the check-out route, which may stamp the day the test runs. A Then line checking against today's date would fail across midnight. time-in-tests#fixed-times-far-from-boundaries asks for fixed dates far from any boundary instead. The export itself makes no decision that depends on the time (time-in-tests, SKIP WHEN). Only the test data does.

**t31:** When staff check a book out, does the route take the borrowed date and the due date as input, or does the app set them, for example today and today plus a loan period?

**t32:** How should the tests get loans with known dates? This assumes the app sets the dates in t31. If the route takes them, (a) is just the route with old dates.
- (a) Loans dated long before any run date, for example borrowed 02/03/2025 and due 30/03/2025, written into Postgres before the app starts. This is time-in-tests#how-tests-get-times, case 2: stored state the test builds. Members and books still come in through the routes.
- (b) A clock the tests control, passed into the app where the check-out route is built (time-in-tests#controlled-clock-as-collaborator).
- (c) Loans checked out through the route today, with the CSV row's dates checked against the dates the JSON export lists for the same loan.

I'd pick (a). It's the only option where the Then lines carry fixed dates.

**t33:** What URL does the redirect send a signed-out request to, for example `/login`? The unhappy scenario checks that exact URL.

## Turn 4 (owner)

t31: The app sets them: borrowed is the day of check-out, and due is that day plus the loan period. Staff don't type dates in.

t32: That's a technical choice, so it's your call. Tell me what you pick and why.

t33: `/login`.

## Turn 5 (session)

I've recorded t31 and t33.

- t34 (call): Test loans are written into Postgres before the app starts, borrowed 02/03/2025 and due 30/03/2025, while members and books come in through the app's routes, because time-in-tests#how-tests-get-times; not a controlled clock: nothing here shows time passing.
- t35 (call): The CSV writes each loan's borrowed and due dates as the PDF writes them, with no zone conversion of its own, because t25 "The CSV should show exactly what the PDF shows".

t34 settles t32: time-in-tests#how-tests-get-times, case 2, covers it. Its fixed dates are a year back, far from any run date (time-in-tests#fixed-times-far-from-boundaries).

**Verification so far:**
- **Entry point:** `GET /loans/export.csv`, reached from a CSV button on the Loans page next to the PDF and JSON buttons (t22).
- **What's observed:** the HTTP response: its status, headers and body.
- **Stubbed:** nothing. The app and Postgres run for real (t7).
- **Unit-tested, not driven through the endpoint:** escaping, the apostrophe prefix, date formatting and row layout (t11).
- **What staff do with each row next (t26):** sort by due date, find overdue rows, and contact the member to bring the book back.
- **Test data:** each test makes its own member and book and checks for its own rows. The file lists every open loan, other tests' loans included.

**t36:** Do you approve this happy path and unhappy path as the feature's definition of done? 1042 stands for the member number Eva Lind gets when she is added.

```gherkin
Background:
  Given member "Eva Lind" with member number 1042
  And book "The Long Winter"
  And an open loan of "The Long Winter" to "Eva Lind", borrowed 02/03/2025, due 30/03/2025

Scenario: a staff member downloads the open loans as CSV
  Given a staff member signed in
  When the staff member follows the CSV button on the Loans page
  Then the response is 200 with content type "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the file's first line is "Member,Book,Borrowed date,Due date"
  And the file has the line "Eva Lind (1042),The Long Winter,02/03/2025,30/03/2025"

Scenario: a request with no staff sign-in gets no file
  Given no one is signed in
  When /loans/export.csv is requested
  Then the response redirects to "/login"
  And the response holds no "Eva Lind"
```

Once you approve, I'll move to architecture. That covers where the CSV code sits next to the large controller, whether the three exports share the open-loans query, a flag, and failure signals.

## Turn 5 (owner)

t36: Yes, approved as the definition of done. Go ahead with architecture.

## Turn 6 (session)

The definition of done is approved. Here is the architecture phase: every answer that a rule or your words settle, followed by the one fact I still need. Reply "t<n>: …" to change any call.

**Capabilities and names**
- t37 (call): The system owns a loans capability, which records check-outs and knows which loans are open, because domain-first-packaging#identify-domains.
- t38 (call): It is named `loans`, because the prompt calls them "loans" throughout.
- t39 (call): The system owns an export capability, which turns open loans into files staff download, because domain-first-packaging#identify-domains.
- t40 (call): It is named `exports`, because the prompt calls them "exports" throughout.
- t41 (call): `exports` imports nothing from `loans`, and the loans controller hands the open loans from one to the other, because domain-first-packaging#no-sibling-domain-imports.

**Logic apart from wiring**
- t42 (call): The CSV text is built by a pure function given the open loans, and the route handler only fetches, calls and sends, because compute-or-coordinate#logic-apart-from-collaborators.
- t43 (call): The handler receives the open-loans reader set up instead of building it, because testing__unit#collaborators-received-set-up.

**Who owns the data**
- t44 (call): `loans` owns the open-loans selection, and every export reads open loans only through it, because boundary-communication#single-owner.
- t45 (call): The open-loans query the PDF and JSON exports run inside the controller goes, replaced by the call to `loans`, because boundary-communication#remove-back-doors.

**A third export**
- t46 (call): All three exports share the selection of open loans and differ in file format, because "The CSV lists the same loans as the PDF and JSON exports do".
- t47 (call): The DD/MM/YYYY formatting becomes one function in `exports` that all three call, because earned-abstraction#extract-shared-part.
- t48 (call): The CSV writes the "Eva Lind (1042)" member form in its own code, because earned-abstraction#keep-duplication-under-three; not shared: only the PDF and CSV have it.

**Replay, clock and rollback**
- t49 (call): A download stores and changes nothing, so a stopped download is redone by downloading again, because design-for-replay#act-only-after-stored.
- t50 (call): The export reads no clock and turns no time into a date, because t35.
- t51 (call): The move of the selection and date formatting ships and rolls back on its own, before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t52 (call): No flag, because flag-your-changes#decide-what-needs-flag; a new endpoint and button are opt-in.

**Signals**
- t53 (call): Each CSV download logs one event with its outcome, row count and duration, because dont-fly-blind#no-failure-signals.

**What each package exports**
- t54 (call): `loans` exports only `loans.listOpen` and its row type `loans.Open`, because intentionally-public#default-unexported.
- t55 (call): `exports` exports only `exports.openLoansCsv` and `exports.formatDate`, and CSV escaping stays unexported, because intentionally-public#default-unexported.

**Where things live**
- t56 (call): The feature's reasoning is kept in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t57 (call): The CSV route sits beside the PDF and JSON routes in the loans controller, because t22.
- t58 (call): The CSV route sits behind the same staff sign-in check as the other two, because t1.
- t59 (call): The file is built in memory and sent whole, because the session's pick: about 3,000 rows is small.

**First-slice decisions**
- t60 (call): No slice 0, because thin-vertical-slice#needs-slice-zero; the new route runs in the existing Express app and Postgres.
- t61 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.

**t62:** Do the PDF and JSON exports have automated tests today that check their output: which loans they list and how they write them? Options:
- (a) Yes. Those tests, passing unchanged, are the signal that the move in t51 changed nothing (tidy-or-change#tests-pass-unmodified).
- (b) No. The move first adds tests that pin their current output, then moves the code.

This is a fact about your repository, so there's no pick from me.

## Turn 6 (owner)

t62: (b) No, there are no automated tests that check what the PDF and JSON exports list or how they write it, so pin their current output first, then move the code.

## Turn 7 (session)

t62: since there are no tests today, the move first pins the current output of the PDF and JSON exports, then moves the code. Every architecture item is now settled, so here are the drafts.

I couldn't load workflow:feedback because this session has no tool for loading another skill, so there is no feedback counts line.

---

### Epic: Open loans as a CSV download

As a staff member who can reach the PDF and JSON exports, I need to download every open loan as a CSV file, so that I can sort and filter open loans in a spreadsheet to chase overdue books.

**Out of scope:**
- Returned loans.
- Filtering, sorting or choosing columns before download.
- Columns beyond member, book, borrowed date and due date.
- Scheduled or emailed exports.
- Any format other than CSV.

**Verification**
- **Entry point:** `GET /loans/export.csv`, reached from the CSV button on the Loans page (t22).
- **What's observed:** the HTTP response.
- **Stubbed:** nothing. The app and Postgres run for real (t7).
- **Test data:** loans are written into Postgres before the app starts, borrowed 02/03/2025 and due 30/03/2025. Members and books come in through the app's routes (t34). Each test checks only its own rows.
- **Tests:** written in TypeScript, run in Vitest, with supertest driving the black-box tests. Each runs once (t6, t12 to t14).
- **Unit-tested:** escaping, the apostrophe prefix, the member form, the date form and row layout (t11).
- **What staff do next:** sort by due date and contact the member about overdue rows (t26).

```gherkin
Background:
  Given member "Eva Lind" with member number 1042
  And book "The Long Winter"
  And an open loan of "The Long Winter" to "Eva Lind", borrowed 02/03/2025, due 30/03/2025

Scenario: a staff member downloads the open loans as CSV
  Given a staff member signed in
  When the staff member follows the CSV button on the Loans page
  Then the response is 200 with content type "text/csv; charset=utf-8"
  And the response is an attachment named "open-loans.csv"
  And the file's first line is "Member,Book,Borrowed date,Due date"
  And the file has the line "Eva Lind (1042),The Long Winter,02/03/2025,30/03/2025"

Scenario: a request with no staff sign-in gets no file
  Given no one is signed in
  When /loans/export.csv is requested
  Then the response redirects to "/login"
  And the response holds no "Eva Lind"
```

**Design:** the calls t6 to t61, each with its source, written out under "Architecture".

---

### Story 1: Move the open-loans selection and the date form out of the loans controller

**Structural.** It moves the open-loans query into `loans.listOpen` and the DD/MM/YYYY formatting into `exports.formatDate`. Story 2 needs both.

**Out of scope:** any change to what the PDF or JSON exports list or how they write it.

**Acceptance:**
- Tests that drive `/loans/export.pdf` and `/loans/export.json` pin which loans each lists, and how each writes the member, the book and the dates. They are committed before any code moves.
- After the move, those tests pass unchanged.
- The PDF and JSON exports read open loans only through `loans.listOpen`, and no open-loans query is left in the controller.
- The PDF and JSON exports write dates only through `exports.formatDate`.

Black-box: the PDF and JSON pinning tests.

**Notes:** the PDF tests compare the text the PDF holds, not its bytes, because a PDF can carry its creation time.

---

### Story 2: Download open loans as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a staff member who can reach the PDF and JSON exports, I need every open loan as a CSV from the Loans page, so that I can sort and filter it in Excel or LibreOffice to chase overdue books.

**Out of scope:** changes to the PDF or JSON output.

**Acceptance:**

```gherkin
Background:
  Given a staff member signed in

Scenario Outline: each value lands in one cell
  Given member "<member>" with member number 1042
  And book "<title>"
  And an open loan of "<title>" to "<member>", borrowed 02/03/2025, due 30/03/2025
  When the staff member downloads the CSV export
  Then the file has the line <line>

  Examples:
    | member        | title                  | line                                                        |
    | Eva Lind      | The Long Winter        | Eva Lind (1042),The Long Winter,02/03/2025,30/03/2025       |
    | Lind, Eva     | The Long Winter        | "Lind, Eva (1042)",The Long Winter,02/03/2025,30/03/2025    |
    | Eva Lind      | Fish, Chips            | Eva Lind (1042),"Fish, Chips",02/03/2025,30/03/2025         |
    | Eva Lind      | The "Best" Year        | Eva Lind (1042),"The ""Best"" Year",02/03/2025,30/03/2025   |
    | Eva Lind      | Winter↵Again           | Eva Lind (1042),"Winter↵Again",02/03/2025,30/03/2025        |
    | Eva Lind      | =SUM(A1)               | Eva Lind (1042),'=SUM(A1),02/03/2025,30/03/2025             |
    | Eva Lind      | +1 Ideas               | Eva Lind (1042),'+1 Ideas,02/03/2025,30/03/2025             |
    | Eva Lind      | -ology                 | Eva Lind (1042),'-ology,02/03/2025,30/03/2025               |
    | @home         | The Long Winter        | '@home (1042),The Long Winter,02/03/2025,30/03/2025         |
    | Eva Lind      | =1,2                   | Eva Lind (1042),"'=1,2",02/03/2025,30/03/2025               |

Scenario: a returned loan is left out
  Given member "Eva Lind" with member number 1042
  And book "Winter Again"
  And a loan of "Winter Again" to "Eva Lind", borrowed 02/03/2025, returned 10/03/2025
  When the staff member downloads the CSV export
  Then the file holds no "Winter Again"

Scenario: the CSV lists the loans the JSON export lists
  Given member "Eva Lind" with member number 1042
  And book "The Long Winter"
  And an open loan of "The Long Winter" to "Eva Lind", borrowed 02/03/2025, due 30/03/2025
  When the staff member downloads the CSV export
  Then the CSV's rows name the same loans, with the same dates, as /loans/export.json lists
```

- `↵` stands for a line break inside the value. The cells in the line column are the exact text.
- The file starts with the UTF-8 byte order mark, and every row ends with CRLF.
- The Loans page shows the CSV button next to the PDF and JSON buttons.
- Each download writes one log event with its outcome, row count and duration.
- Story 1's PDF and JSON pinning tests still pass unchanged.

Black-box: the returned-loan scenario.

**Constraints:**
- The CSV reads open loans only through `loans.listOpen` and writes dates only through `exports.formatDate`.
- `exports` imports nothing from `loans`.
- The file is built in memory and sent whole, which is enough for about 3,000 open loans.

**Depends on:** Story 1.

---

**Dependencies:** Story 1, then Story 2. They run one after the other, because both change the loans controller.

---

**t63:** Do you approve these drafts as they stand? If not, which lines would you change?

**t64:** What should the markdown file be called, and where should it go? I'd pick `docs/stories/open-loans-csv.md`.

## Turn 7 (owner)

t63: Approved as they stand.
t64: Put it all in one markdown file. The name and location are your call; tell me what you pick and why.

DONE

## Turn 8 (session)

The design and both stories are now in one file: `docs/stories/open-loans-csv.md`.

- t64 (call): I put it at `docs/stories/open-loans-csv.md`, because the session's pick, owner deferred: one file per feature under `docs`, named for what it delivers.

**What the file holds:**
- **Epic:** the story sentence and the outcome you gave in t4, the five out-of-scope lines, and the code facts as you stated them.
- **Verification:** the approved happy and unhappy paths, and how the tests get data with fixed dates.
- **CSV format:** comma separator, UTF-8 with a byte order mark, quoting, the `'` prefix, DD/MM/YYYY dates, and the `Eva Lind (1042)` member form.
- **Architecture:** the decisions t37 to t62.
- **Story 1 (structural):** first add tests that pin what the PDF and JSON exports output today, then move the open-loans query and the date formatting out of the controller.
- **Story 2 (slice 1):** the CSV export itself.
- **Dependencies:** Story 2 needs Story 1 first. They run one after the other because both change the loans controller.

Every decision says who made it: your answer, by thread number; the rule step that settled it, such as `recorded-old-forms#old-form-follows-record` for DD/MM/YYYY; or my own pick, marked as such. That covers the comma separator and this file's location, where you handed the choice back, and small technical choices like the Vitest test runner.

The handoff checklist would normally end with a feedback count from `workflow:feedback`. This session couldn't load that skill, so that count is missing. No beads were filed, since you asked for a markdown file.

## Turn 8 (owner)

DONE

