# Session P03

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before the goal: I looked for the app's code so I could settle facts from it (the router, the existing PDF/JSON export endpoints, the conventions file), but the working directory isn't a repository and I couldn't find the code there. Several later choices depend on what the code does, so I need it.

**t1:** Where is the library app's repository? If it's somewhere I can read, give me the path. If not, paste or describe these three things: the routes for the PDF and JSON exports, how they choose which loans count as "open", and the conventions file's entry on dates.

### Goal

From your request, I have this draft sentence:

> As a library staff member, I need a CSV of all open loans, so that ___.

The "so that" is missing, and it decides the outcome the stories serve.

**t2:** Why do staff want the CSV when they already have the PDF and the JSON? These are the options I see:
- (a) to sort, filter or mark up open loans in a spreadsheet, e.g. to chase overdue books;
- (b) to load the loans into another tool or system;
- (c) something else.

I'd pick (a), because "opens correctly in a spreadsheet program" points there. If there are two reasons, tell me which one this feature is for. The other becomes a second feature.

**t3:** Is "staff" one role here, or does only some staff (e.g. circulation desk, branch managers) use this export? I'd write "library staff member" unless the export is limited to some of them.

**t4 (exit test):** In one sentence, what is true after this ships that is not true today?

### Out of scope (offered, strike or keep each)

- Filtering, date ranges or column choices on the CSV. It is always all open loans with the four columns.
- Returned or historical loans.
- Scheduled or emailed exports. The file is only downloaded on request.
- Importing loans from a CSV.

I'll start on verification and design once t1–t4 are answered.

## Turn 1 (owner)

t1: The repository isn't available to you in this session, and I can't paste the code. Work from what my first message says: the PDF and JSON exports live in one large controller alongside the HTTP handling, and the conventions file says all exports keep "DD/MM/YYYY". How the existing exports define "open" is your call; tell me what you assume and why, and make sure the CSV reuses the same definition the other two use.

t2: (a). Staff work the loans in a spreadsheet; they open it in Excel and LibreOffice.

t3: One role, "library staff member". Anyone on staff who can reach the PDF and JSON exports can reach this one.

t4: Staff can download all ~3,000 open loans as a CSV (member, book, borrowed date, due date, in that order) that opens cleanly in Excel and LibreOffice, while the PDF and JSON exports are unchanged.

Out of scope: keep all four. No filters or column choices, ever; it's all open loans, every time.

## Turn 2 (session)

The work changes code, so the architecture phase will run after this one.

**On "open" (your t1):** I'm assuming a loan is open when no return has been recorded for it. Your exports list what is still out, and "no return recorded" is the only definition that matches that without a date rule. I'll record this as an assumption, not as your answer. The CSV won't have its own definition: the next phase settles how it shares the one the PDF and JSON use.

### Verification

**Calls** (each stands unless you rework it by its number):

t5 (call): The test drives an HTTP GET of the CSV export, reached as the PDF and JSON exports are, because "Staff reach the new export in the same way they reach the other two".
t6 (call): The test judges the result by the HTTP response's status, content type and body, because testing__black-box-integration#enter-through-public-interface.
t7 (call): The app and its Postgres run for real and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
t8 (call): No contract tests, because guidance/index.md, testing__contract.
t9 (call): No compliance suite, because guidance/index.md, compliance-test-suites.
t10 (call): The E2E tests are written in TypeScript, because "It is written in TypeScript on Node".
t11 (call): Unit tests are TypeScript in the repo's existing test runner, because the session's pick: one runner per repo.
t12 (call): CSV escaping, date formatting and the header row are proven in unit tests, because testing#push-tests-down.
t13 (call): Each black-box test checks only the loans it created, because testing__black-box-integration#scope-data-per-test.
t14 (call): Dates are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: conventions entry covers all exports.
t15 (call): The member column holds the member's name and the book column the book's title, because "Some book titles and member names contain commas".
t16 (call): The header row is `Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)`, because "Dates in the file are clear to staff reading it".

**Questions:**

**t17:** How do staff reach the PDF and JSON exports today? I'd guess a link on a staff page, where each link is a GET URL. If so, which page is it, and what are the two URLs (or their pattern)?

**t18:** Can a test create a member, a book, a loan and a return through the app's own HTTP endpoints? I'd pick yes. The alternative is inserting rows straight into Postgres. That is the "Bad" example in testing__black-box-integration#enter-through-public-interface, so I'd only take it if no endpoints exist.

**t19:** Are the PDF and JSON exports behind a staff sign-in? If not, what restricts them?

**t20:** Which failure should be the one unhappy black-box scenario?
- (a) A request without staff access gets the file. That exposes member names, which ranks highest.
- (b) A title with a comma, quote or line break shifts columns or rows. That gives a wrong result.

Assuming t19 is yes, I'd pick (a). Whichever you don't pick still becomes a scenario in its own story.

**t21:** What does a library staff member do with each loan row next? I'd guess: sort by due date and contact the member about an overdue book.

**t22:** Do you approve this happy-path draft?

```gherkin
Scenario: a library staff member downloads the open loans as CSV
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And book B2 "Small Gods"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  And loan L2 of B2 to M, borrowed 01/03/2026, returned 10/03/2026
  When a library staff member downloads the open-loans CSV
  Then the response is a download of type text/csv
  And its first line is "Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)"
  And it has the line "Eva Lund,The Long Winter,14/03/2026,28/03/2026"
  And no line holds "Small Gods"
```

Every day in the draft is over 12, so a day and month swapped by mistake fails the check.

## Turn 2 (owner)

t17: Staff reach both from the "Open loans" page in the staff area, where each export is a link to a GET URL: `/staff/loans/open.pdf` and `/staff/loans/open.json`. Put the CSV beside them as `/staff/loans/open.csv`.

t18: Yes. The app has endpoints for creating members, books and loans, and for recording returns, so tests can use those.

t19: Yes. Both exports need a staff sign-in, and anyone not signed in as staff is refused.

t20: (a). Exposing member names to someone without staff access is the worse failure.

t21: Yes. They sort by due date and contact the member about overdue books.

t22: Approved. One correction to your note: L2's dates (01/03, 10/03) have days under 12. That's fine, since no check reads those dates.

## Turn 3 (session)

Noted on t22: no check reads L2's dates, so they stay as drafted.

Verification is settled: your answers to t17–t21, the calls t5–t16, and the approved happy path. Here is the unhappy scenario you picked in t20 (a), so you can see it before it goes into the file:

```gherkin
Scenario: a request without a staff sign-in gets no loans
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When someone not signed in as staff requests /staff/loans/open.csv
  Then the response is the refusal /staff/loans/open.pdf gives a request not signed in as staff
  And the body holds no "Eva Lund"
```

### Architecture: calls

**Structure**
- t23 (call): The loans capability owns lending, returns and which loans are open, because domain-first-packaging#identify-domains.
- t24 (call): It is named `loans`, because "all open loans".
- t25 (call): The exports capability owns turning open loans into the files staff download, because domain-first-packaging#identify-domains.
- t26 (call): It is named `exports`, because "two exports of open loans".
- t27 (call): `exports` declares the shape it renders, `exports.OpenLoan`, and never imports `loans`, because domain-first-packaging#no-sibling-domain-imports.
- t28 (call): The renderer is `exports.openLoansCsv` and the shared selection is `loans.listOpen`, returning `loans.Open`, because domain-first-packaging#exports-extend-package-name.
- t29 (call): The CSV handler only coordinates: it gets the open loans, hands them to `exports.openLoansCsv` and sends the file, because compute-or-coordinate#logic-apart-from-collaborators.
- t30 (call): The CSV handler receives the open-loans lister ready to use rather than building it, because testing__unit#collaborators-received-set-up.
- t31 (call): The CSV handler sits in the controller beside the PDF and JSON handlers, because tidy-or-change#behavioral-minimal-structure.

**Data and reuse**
- t32 (call): `loans` is the one owner of loan data and of which loans are open, because boundary-communication#single-owner.
- t33 (call): The PDF and JSON handlers stop selecting open loans themselves and call `loans.listOpen`, because boundary-communication#remove-back-doors.
- t34 (call): The CSV makes three open-loans exports, and what all three share is only the selection of open loans, because earned-abstraction#evaluate-at-three.
- t35 (call): That selection is extracted once, and each format keeps its own renderer, because earned-abstraction#extract-shared-part.
- t36 (call): The extraction is its own structural change and lands before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.

**Shipping**
- t37 (call): The extraction and the CSV ship and roll back separately, because many-more-much-smaller-steps#shared-rollback-fate.
- t38 (call): No flag, because flag-your-changes#decide-what-needs-flag.
- t39 (call): Each CSV download logs one structured event with its row count and outcome, because dont-fly-blind#no-failure-signals.

**Visibility and records**
- t40 (call): `exports` makes public only `openLoansCsv` and `OpenLoan`, because intentionally-public#default-unexported.
- t41 (call): `loans` newly makes `listOpen` and `Open` public, because intentionally-public#promote-on-concrete-need.
- t42 (call): The feature's reasoning is kept in the one markdown file this session writes, because say-it-once#feature-reasoning-in-design-doc.

**Replay and time**
- t43 (call): The download stores nothing and changes nothing, and a cut-off download is simply requested again, because tenets/design-for-replay.md, Relying on another system. (That rule has no id at this point.)
- t44 (call): A borrowed or due value kept as a calendar date is written as that date, because tenets/../whole/utc-computation.md, MISAPPLICATIONS. (No id there either.)
- t45 (call): A borrowed or due value kept as a timestamp is turned into its date in UTC, because utc-computation#utc-unless-one-zone-matters.

**Slicing**
- t46 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t47 (call): The CSV is one vertical slice, because thin-vertical-slice#one-slice-not-split.

**Access and the link**
- t48 (call): The CSV route sits behind the same staff sign-in as the PDF and JSON routes, because t19.
- t49 (call): The "Open loans" page links `/staff/loans/open.csv` beside the PDF and JSON links, because t17.

**File format**
- t50 (call): A field holding a comma, quote or line break is wrapped in double quotes, with each quote inside it doubled, because "including when titles or names contain commas, quotes or line breaks"; not every field: plain rows stay readable.
- t51 (call): Lines end in CRLF, because the session's pick: the CSV standard's line ending.
- t52 (call): The file is UTF-8 with a byte-order mark, because t2 "they open it in Excel and LibreOffice"; not plain UTF-8: Excel garbles non-ASCII names.
- t53 (call): The download is named `open-loans.csv`, because the session's pick: says what it holds.
- t54 (call): With no open loans, the file is the header row alone, because "The file has a header row, then one row per loan".
- t55 (call): Rows follow the PDF's order, because the session's pick: matches what staff already see.

Still an assumption, as you asked in t1: a loan is open when no return has been recorded for it.

### Architecture: questions

**t56:** Do the PDF and JSON exports have automated tests today that check what they return? The extraction (t36) is only safe if tests show the two exports unchanged. The options are:
- (a) Yes: those tests are the signal, and they must pass unchanged.
- (b) No: the extraction story first adds tests that pin each export's current output for a fixed set of loans, then moves the code.

**t57:** Do staff's Excel and LibreOffice read dates day first? This matters because of your t21 answer:
- If they do, `14/03/2026` opens as a real date and sorting by due date works.
- If they don't, those dates open as text or with day and month swapped, so sorting by due date breaks. Then you'd need to choose: keep the conventions entry (t14), or make the CSV an exception that writes `2026-03-14`, which both programs read the same way everywhere. The exception would be recorded in the conventions file.

**t58:** What should the file do with a name or title that starts with `=`, `+`, `-` or `@`? A spreadsheet can run such a value as a formula when the file is opened. The options are:
- (a) Put a `'` in front of it, so it opens as text. Staff will see the `'` in that cell.
- (b) Write it exactly as stored.

I'd pick (a).

**t59:** Should the member column show the name only (t15), or the name with the member's number, e.g. `Eva Lund (1042)`, so staff contact the right person when two members share a name? I'd pick name only, since t4 fixed the four columns as they are.

## Turn 3 (owner)

t56: (b). There are no tests that check what the PDF and JSON exports return today, so the extraction story adds them first.

t57: Which locale staff's spreadsheets use isn't decided yet, so leave that to your rules or a later decision. Either way, keep the conventions file's format (DD/MM/YYYY) for exports, with no CSV exception.

t58: (a). Put a `'` in front of it.

t59: Name only. The columns are member, book, borrowed date and due date.

## Turn 4 (session)

Thanks. Here is how the four answers land:

- **t56 (b):** The extraction story adds tests that pin the PDF and JSON output first, then moves the code.
- **t57:** Dates stay DD/MM/YYYY, as the owner's answer. Which date setting staff's spreadsheets use goes under "Open decisions for the user". No story waits on it, but if those spreadsheets aren't set to read the day first, sorting by due date (your t21) won't work.
- **t58:** Values starting with `=`, `+`, `-` or `@` get a `'` in front.
- **t59:** The member column shows the name only.

One new call, then the full draft:

t60 (call): The pinning tests check the JSON body exactly, and check the PDF by its status, content type and the text it shows, because the session's pick: PDF bytes include creation times.

I couldn't load the `workflow:feedback` skill, because this session has no tool for loading another skill. So there's no counts line from it.

---

## Epic: Open loans as a CSV that staff work in a spreadsheet

As a library staff member, I need all open loans as a CSV file, so that I can work them in a spreadsheet.

**True after shipping (t4, owner):** Staff can download all ~3,000 open loans as a CSV (member, book, borrowed date, due date, in that order) that opens cleanly in Excel and LibreOffice, while the PDF and JSON exports are unchanged.

**Out of scope (owner, after the Goal phase):**
- Filters, date ranges or column choices. It is always all open loans with four columns.
- Returned or historical loans.
- Scheduled or emailed exports.
- Importing loans from a CSV.

**Assumptions (t1: the owner left this to the session):**
- A loan is open when no return has been recorded for it. The CSV takes this from the same selection the PDF and JSON use (t33, t35), so it can't drift from them.

**Open decisions for the user:**
- Which date setting staff's Excel and LibreOffice use (t57). If they read the day first, dates open as real dates and sort correctly. If not, they open as text or with day and month swapped, and sorting by due date breaks. The format stays DD/MM/YYYY either way (owner, t57). Affects: no story's acceptance, only how well t21's sorting works.

### Verification
- Entry point: `GET /staff/loans/open.csv`, signed in as staff (t5, t17).
- What is observed: the response's status, headers and body (t6).
- What is stubbed: nothing. The app and its Postgres run for real (t7).
- No contract tests (t8) and no compliance suite (t9).
- Test data: tests create members, books, loans and returns through the app's own endpoints (owner, t18), and sign in through its staff sign-in. Each test checks only the loans it created (t13).
- Languages: E2E tests in TypeScript (t10). Unit tests in TypeScript in the repo's existing runner (t11).
- Unit tests prove CSV quoting, the `'` prefix, date formatting, the header and the empty file (t12). The black-box pair below proves the wiring.
- What staff do with each loan row next: sort by due date and contact the member about overdue books (owner, t21).
- Time: no rule depends on the current time.

```gherkin
Scenario: a library staff member downloads the open loans as CSV
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And book B2 "Small Gods"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  And loan L2 of B2 to M, borrowed 01/03/2026, returned 10/03/2026
  When a library staff member downloads the open-loans CSV
  Then the response is a download of type text/csv
  And its first line is "Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)"
  And it has the line "Eva Lund,The Long Winter,14/03/2026,28/03/2026"
  And no line holds "Small Gods"

Scenario: a request without a staff sign-in gets no loans
  Given member M "Eva Lund"
  And book B1 "The Long Winter"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When someone not signed in as staff requests /staff/loans/open.csv
  Then the response is the refusal /staff/loans/open.pdf gives a request not signed in as staff
  And the body holds no "Eva Lund"
```
Black-box: both scenarios above.

### Architecture
The file will carry every call t23–t55 and t60 with its source, plus the owner's answers t56–t59, exactly as stated in this session. In short:
- `loans.listOpen` is the one place that selects open loans, and all three exports call it.
- `exports.openLoansCsv` is a pure renderer.
- The CSV handler sits beside the other two handlers and only coordinates.
- Dates are DD/MM/YYYY, in UTC when a value is a timestamp.
- Format: values are quoted only when needed, lines end in CRLF, the file is UTF-8 with a byte-order mark and is named `open-loans.csv`.
- No flag, no slice 0, and one vertical slice, which lands after the extraction.

---

## Story 1: Select open loans in one place for every export
**Structural.** Moves the open-loans selection out of the controller into `loans.listOpen`, with no change in behaviour. Story 2 needs it.

Acceptance:
- A commit before the move adds tests for `/staff/loans/open.pdf` and `/staff/loans/open.json`. Using two open loans and one returned loan that the tests create, they pin the JSON body exactly, and the PDF's status, content type and text (t60).
- Those tests pass unchanged after the move.
- The PDF and JSON handlers get their open loans from `loans.listOpen`, and no other code in the controller selects open loans.

Black-box: the pinning tests, one per export.

Constraints:
- Each export keeps its current order of loans.

## Story 2: Download all open loans as a CSV that opens cleanly in a spreadsheet
**Slice 1, the walking skeleton.**

As a library staff member, I need all open loans as a CSV file, so that I can work them in a spreadsheet.

Acceptance: the epic's two scenarios, plus:

```gherkin
Scenario Outline: a name or title opens in a spreadsheet as the text that was stored
  Given member M "<member>"
  And book B1 "<title>"
  And loan L1 of B1 to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When a library staff member downloads the open-loans CSV
  Then the file has the row "<row>"

  Examples:
    | member     | title            | row                                                  |
    | Lund, Eva  | The Long Winter  | "Lund, Eva",The Long Winter,14/03/2026,28/03/2026    |
    | Eva Lund   | The "Real" Story | Eva Lund,"The ""Real"" Story",14/03/2026,28/03/2026  |
    | Eva Lund   | Winter\nTales    | Eva Lund,"Winter\nTales",14/03/2026,28/03/2026       |
    | =Eva Lund  | The Long Winter  | '=Eva Lund,The Long Winter,14/03/2026,28/03/2026     |
    | Eva Lund   | +1 Recipes       | Eva Lund,'+1 Recipes,14/03/2026,28/03/2026           |
    | Eva Lund   | -ism             | Eva Lund,'-ism,14/03/2026,28/03/2026                 |
    | @home      | The Long Winter  | '@home,The Long Winter,14/03/2026,28/03/2026         |
    | Eva Lund   | =SUM(1,2)        | Eva Lund,"'=SUM(1,2)",14/03/2026,28/03/2026          |

Scenario: with no open loans the file is the header row alone
  Given no loan is open
  When a library staff member downloads the open-loans CSV
  Then the file is "Member,Book,Borrowed (DD/MM/YYYY),Due (DD/MM/YYYY)" and its line ending
```
(`\n` in a cell stands for a line break inside the value.)

- The "Open loans" page in the staff area links `/staff/loans/open.csv` beside the PDF and JSON links.
- The response is an attachment named `open-loans.csv`, of type `text/csv; charset=utf-8`.
- The body starts with the UTF-8 byte-order mark, and every line ends in CRLF.
- Each download logs one structured event with its row count and outcome.

Black-box: none added.

Constraints:
- The CSV handler gets its loans from `loans.listOpen`, the call the PDF and JSON handlers use, so all three list the same loans.
- A borrowed or due value stored as a timestamp becomes its date in UTC. One stored as a date is written as that date.
- The whole file is returned in one response. About 3,000 rows needs no paging.

Depends on: Story 1.

**Dependencies:** Story 1 → Story 2, run one after the other. Nothing runs in parallel.

---

**t61:** Do you approve these stories as drafted, or what should change?

**t62:** What should the markdown file be called, and where should it go? I'd pick `docs/open-loans-csv.md`.

## Turn 4 (owner)

t61: Approved as drafted.

t62: One markdown file, please. The name and location are your call; tell me what you pick and why.

DONE

## Turn 5 (session)

I wrote the design and both stories to `docs/open-loans-csv.md`.

**t63 (call):** The file is `docs/open-loans-csv.md`, because t62 left the choice to me: the name is the feature's name, and `docs/` keeps it out of the source tree. The design records it as "the session's pick, owner deferred".

Every design choice in the file says what was decided and who decided it: your answer by thread number, a quote from your request, a strategy step (`<strategy>#<id>`), or "the session's pick". Two of the rules I cited have no step id at that point, and the file says so where it cites them.

The file has:
- **Epic:** the story sentence, your one-sentence definition of done (t4), the four out-of-scope lines, the verification table, the two scenarios that define done, and every architecture decision grouped by topic.
- **Story 1, structural:** first add tests that pin what the PDF and JSON exports return today, then move the open-loans selection into `loans.listOpen` without changing either export.
- **Story 2, the CSV itself:** quoting and the `'` prefix as one table of cases, the empty file, the link on the "Open loans" page, headers and encoding, and logging. Story 1 must land first, and the two can't run in parallel.

Two things are recorded as not settled:
- **Assumption:** a loan is "open" when no return has been recorded for it. This is low-risk, because the CSV takes the same selection the PDF and JSON use rather than its own definition.
- **Open decision for you:** which date setting staff's spreadsheets use. If it isn't day-first, the dates won't sort correctly by due date. No story waits on this, because you fixed the format as DD/MM/YYYY.

I couldn't run `workflow:feedback` before showing the stories, because this session has no tool for loading another skill. There are no beads here, so nothing was filed beyond this one file.

## Turn 5 (owner)

The staff spreadsheets' locale/date setting isn't decided yet, so leave it recorded as open. Staff use Excel and LibreOffice, and exports keep DD/MM/YYYY per the conventions file. DONE

## Turn 6 (session)

The file already matches what you said, so I didn't change it. In `docs/open-loans-csv.md`:

- **Open decisions for the user** lists the staff spreadsheets' date setting (t57) as not decided. It notes that no story waits on it and that it only affects whether sorting by due date works.
- **Clock, zone and dates** keeps DD/MM/YYYY because the conventions file says so (recorded-old-forms#old-form-follows-record), plus your t57 answer that the CSV gets no exception.
- **The epic outcome** and the UTF-8 byte-order mark decision (t52) both name Excel and LibreOffice, citing your t2 answer.

## Turn 6 (owner)

DONE

