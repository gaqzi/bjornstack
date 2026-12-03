# Session P01

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory for the codebase. It has no code (there's no `package.json`), so facts about the code will come from your description or from you. I've read the session guide and the strategy index. Before verification and design, I need to pin down the Goal.

**Draft goal sentence**

> As a library staff member, I need the open loans as a CSV file, so that I can work through them in a spreadsheet.

The "so that" part is my guess. Your request says what staff want but not why. Everything else you listed (the header row, escaping, matching the other exports, clear dates, leaving PDF and JSON unchanged, the same way in) is a check on this capability. It goes in the acceptance, so this stays one feature.

**t1:** Why do staff want the CSV? What do they do with it once it's open in a spreadsheet? Options I see:
- (a) Sort and filter it to chase overdue or soon-due loans.
- (b) Pass it on to someone else, such as management or another system.
- (c) Check it against something, such as stock counts or shelves.

I'd pick (a), but I need your answer, because the outcome decides what "dates are clear" has to mean. A date you sort on has different needs from a date someone only reads.

**t2:** Here is my proposed out-of-scope list. Please strike or keep each line:
1. No filtering or choosing which loans to export. It's always all open loans.
2. No returned or closed loans in the file.
3. No scheduled, emailed or automatic exports. Staff download it when they want it.
4. No columns beyond member, book, borrowed date and due date.
5. No importing or editing loans from a CSV.

**t3 (exit test):** In one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: (a). Staff sort and filter it in Excel or LibreOffice to chase overdue and soon-due loans.

t2: Keep all five. No filters, always all open loans, every time; only those four columns, in the order member, book, borrowed date, due date.

t3: Staff can download a CSV of all ~3,000 open loans, reached the same way as the PDF and JSON exports, that opens correctly in Excel and LibreOffice.

## Turn 2 (session)

The Goal is settled (t1–t3), and the architecture phase will run because this builds code. This turn covers verification and the technical choices the first draft would depend on. I can't see your codebase, so I'm asking you for some facts I'd normally read from the code.

**Calls** (reply "t<n>: …" to change any of them):

- t4 (call): The black-box tests drive the export over HTTP against the running Express app with a real Postgres and nothing stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t5 (call): The black-box tests are written in TypeScript, because the prompt says "It is written in TypeScript on Node".
- t6 (call): Unit tests run in TypeScript on the repository's existing test runner, because the session's pick: one language, one runner.
- t7 (call): Quoting and date formatting are proven in unit tests of the function that writes the CSV, not through the endpoint, because testing#push-tests-down.
- t8 (call): The black-box budget for the export is one happy and one unhappy scenario, because testing#budget-each-layer.
- t9 (call): No contract tests, because guidance/index.md, testing__contract: nothing outside the app is stubbed.
- t10 (call): No compliance suite, because guidance/index.md, compliance-test-suites: only one implementation exists.
- t11 (call): Test data uses fixed dates and no clock, because guidance/index.md, time-in-tests: no rule here reads the current time.
- t12 (call): Dates in the CSV are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record.
- t13 (call): The header row is `Member,Book,Borrowed date,Due date`, because the prompt says "member, book, borrowed date and due date".
- t14 (call): The member column holds the member's name and the book column the book's title, because the prompt says "book titles and member names contain commas".
- t15 (call): A field holding a comma, a double quote or a line break is wrapped in double quotes, with its own quotes doubled, because t3 says "opens correctly in Excel and LibreOffice".
- t16 (call): The file is UTF-8 with a byte-order mark, because t3 says "opens correctly in Excel"; not without it, because Excel then garbles accented letters.
- t17 (call): Lines end with CRLF, because the session's pick: both programs read it.
- t18 (call): Rows are sorted by due date, earliest first, with ties broken by loan id, because the session's pick: staff re-sort anyway.

**Questions:**

**t19 (entry point):** How do staff reach the PDF and JSON exports today?
- What are their exact routes, for example `GET /loans/open.pdf`?
- Is there a page with links to them?
- What sign-in or role do they require?

My pick is a sibling route ending in `.csv`, behind the same sign-in, with a link next to the existing ones.

**t20 (unhappy path):** Which failure should the one unhappy black-box scenario cover? I ranked the failures by harm:
- (a) Exposure: a request without staff sign-in gets a file of member names.
- (b) Wrong result: a title containing a comma, quote or line break breaks its row.

I'd pick (a), assuming t19 shows the exports sit behind sign-in. (b) is still covered in the unit tests.

**t21 (same loans):** Do the PDF and JSON exports select open loans with the same query today, and does "open" mean "not yet returned"? If the two differ, which one should the CSV match?

**t22 (existing behaviour):** Do automated tests cover the PDF and JSON exports today?
- (a) Yes, through HTTP.
- (b) Unit tests only.
- (c) None.

Your answer decides how we prove requirement 6, that those two exports don't change.

**t23 (separator):** When staff double-click a `.csv`, does their Excel split columns on a comma or a semicolon? This follows the computer's regional settings.
- (a) Comma on every staff computer.
- (b) Semicolon on every staff computer.
- (c) Mixed or unknown.

I'd pick (a) if it holds. If you're not sure, please try it on one staff computer.

**t24 (date settings):** Are staff spreadsheets set to read dates day first? With DD/MM/YYYY, a day-first setting reads "03/04/2026" as a sortable date. A month-first setting reads it as the 4th of March, or as plain text.
- (a) All day-first.
- (b) Some month-first.
- (c) Unknown.

**t25 (date storage):** Are borrowed and due stored as Postgres `date` columns or as timestamps? If they're timestamps, which time zone do the PDF and JSON exports use to turn them into dates?

**t26 (formula cells):** Excel runs a cell that starts with `=`, `+`, `-` or `@` as a formula, so a title like "=SUM…" or a typed-in name could execute.
- (a) Prefix such cells with an apostrophe so they show as text. LibreOffice may show the apostrophe.
- (b) Write them unchanged.

I'd pick (a).

**t27:** Staff get one row per open loan. What does a staff member do with each loan row next? My guess is that they find the member in the library app by name and remind them.

## Turn 2 (owner)

t4–t18: All fine as proposed.

t19: Today the exports are `GET /loans/open.pdf` and `GET /loans/open.json`. Both need staff sign-in, and any signed-in staff member can use them; there is no separate role. Both are linked from the Open Loans page. The route name is your call, so tell me what you pick and why.

t20: Your call. Tell me what you pick and why.

t21: Yes, both exports use the same query, and "open" means not yet returned. There are about 3,000 open loans at any time. Export all of them every time, with no filters.

t22: (c) No automated tests cover the PDF or JSON exports today.

t23: The locale isn't decided yet, so I can't say which separator Excel uses. Leave it to the session's rules or a later decision. Staff open the file in both Excel and LibreOffice.

t24: (c) Unknown. That depends on locale, which isn't decided yet. Keep the conventions file's DD/MM/YYYY format for exports.

t25: They're stored as Postgres `date` columns, so no time zone conversion is involved.

t26: (a) Prefix them with an apostrophe.

t27: Yes. They find the member in the library app by name and remind them about the loan.

## Turn 3 (session)

Thanks. These answers settle most of verification. Below are the calls they lead to, the draft black-box pair for you to approve, and the remaining design questions. Where you handed an item back (t19, t20, t23), I settled it from a rule where one applies, and otherwise made the pick myself and marked it "owner deferred".

**Calls** (reply "t<n>: …" to change any of them):

- t28 (call): The route is `GET /loans/open.csv`, because the session's pick, owner deferred: it sits beside `open.pdf` and `open.json`.
- t29 (call): The Open Loans page links to the CSV next to the PDF and JSON links, because t19 says "Both are linked from the Open Loans page".
- t30 (call): The CSV route uses the same staff sign-in check as the other two, with no separate role, because t19 says "any signed-in staff member can use them".
- t31 (call): The unhappy scenario is a request without staff sign-in getting no file, because testing__black-box-integration#one-happy-one-unhappy ranks exposure of member names above a wrong row.
- t32 (call): The separator is a comma, because the session's pick, owner deferred: it's the standard CSV separator (RFC 4180), and LibreOffice asks for the separator on open.
- t33 (call): There is no `sep=,` line, because the prompt says "a header row, then one row per loan".
- t34 (call): The response's content type is `text/csv; charset=utf-8`, because the session's pick: it's the standard CSV type.
- t35 (call): The download is named `open-loans.csv`, because the session's pick: it says what the file holds.
- t36 (call): Dates need no time-zone conversion, because guidance/index.md, utc-computation: t25 says the dates are `date` columns.
- t37 (call): Writing the CSV is a pure function from the open loans to the file's text, and the handler only fetches, calls it and sends, because compute-or-coordinate#logic-apart-from-collaborators.
- t38 (call): The CSV handler sits beside the PDF and JSON handlers, because the session's pick: it keeps the three routes together.
- t39 (call): The CSV gets its open loans from the same query as the PDF and JSON exports, because t21 says "both exports use the same query".
- t40 (call): The three formats stay as three separate renderers with no shared rendering code, because earned-abstraction#evaluate-at-three: they differ in exactly the rendering step.
- t41 (call): Loan rows have one owner, the code that records borrowing and returns, and the exports only read them, because boundary-communication#single-owner.
- t42 (call): The export stores no event, and a download that stops part way is simply requested again, because the prompt only asks to "download a CSV file".
- t43 (call): No failure gets an identity of its own, because failure-identity#give-failure-identity: no caller handles one differently.
- t44 (call): No feature flag, because flag-your-changes#decide-what-needs-flag: a new endpoint is opt-in.
- t45 (call): Each CSV download logs one structured event with the staff member, the row count and the outcome, because dont-fly-blind#no-failure-signals.
- t46 (call): The CSV ships in a change of its own, because many-more-much-smaller-steps#shared-rollback-fate.
- t47 (call): The design's reasoning is kept once, in the markdown file this session writes, because say-it-once#feature-reasoning-in-design-doc.
- t48 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero: Express, Postgres and the container already run.
- t49 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split: it's one part and small enough to review.
- t50 (call): All open loans are built into one response in memory, because the session's pick: t21's 3,000 rows are small.

**t51: Do you approve this black-box pair?** It is the definition of done for the feature.

```gherkin
Scenario: staff download the open loans as CSV
  Given staff member S is signed in
  And an open loan of "Pride and Prejudice" to "Ada Lovelace", borrowed on 2 March 2025, due on 30 March 2025
  And an open loan of a book titled "Notes, "Sketches"" + line break + "and Tables" to "O'Hara, Grace", borrowed on 5 March 2025, due on 2 April 2025
  And a returned loan of "Emma" to "Ada Lovelace"
  When S requests GET /loans/open.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the Content-Disposition is "attachment; filename="open-loans.csv""
  And the body is a UTF-8 byte-order mark followed by these lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    Ada Lovelace,Pride and Prejudice,02/03/2025,30/03/2025
    "O'Hara, Grace","Notes, ""Sketches""
    and Tables",05/03/2025,02/04/2025
    """

Scenario: a request without staff sign-in gets no file
  Given an open loan of "Pride and Prejudice" to "Ada Lovelace"
  When a request without staff sign-in asks for GET /loans/open.csv
  Then the response has the status and body that GET /loans/open.json gives a request without sign-in
  And the body does not contain "Ada Lovelace"
```

**t52 (the shared query):** Is the open-loans query one function that both handlers call, or is it written out in each handler?
- (a) One function. The CSV handler calls it, the story touches no PDF or JSON code, and a reviewer checks that the diff leaves those untouched.
- (b) Written twice. A structural story first moves it into one function that all three call. With no tests today (t22), that story starts by pinning the JSON body and the PDF's loan rows in tests that pass unchanged after the move.

I can't pick here: this is a fact about your code.

**t53 (where the CSV writer lives):** Which capability does the CSV writer belong to?
- (a) **`loans`**, your own noun. This stresses what the file is about. The risk is that it puts staff file formats next to the lending rules.
- (b) A capability of its own, under one of these names:
  - **`exports`** stresses the downloadable files, but reads like a technical role.
  - **`reports`** stresses reading for staff, but suggests totals and summaries.
  - **`circulation`** is the library term for lending, but it's wider than these files and overlaps loans.
  - **`reminders`** stresses why staff use the file, but the file lists every open loan, not only the ones to chase.

I recommend (a) `loans`, under domain-first-packaging#name-for-domain: one small function doesn't earn its own package. With (a), the one exported name is `loans.csvFile`. That follows domain-first-packaging#exports-extend-package-name, since it doesn't repeat "loans". Everything else stays unexported (intentionally-public#default-unexported).

## Turn 3 (owner)

t51: Approved, that pair is the definition of done.
t52: (a). It's one function in the controller that both the PDF and JSON handlers call.
t53: Your call, tell me what you pick and why.

All other calls (t28–t50) stand as written.

## Turn 4 (session)

t53 came back to me, so here is that pick, then the drafted epic and story for your review.

- t54 (call): The CSV writer lives in `loans`, exported as `loans.csvFile`, because the session's pick, owner deferred: one small function doesn't earn its own package.

There is one story. t49 made the export one slice, and t52 (a) means no structural story is needed first.

---

## Epic: Staff download open loans as CSV

As a library staff member, I need the open loans as a CSV file, so that I can sort and filter them in a spreadsheet to chase overdue and soon-due loans.

**Out of scope** (t2):
- Filtering or choosing loans. Every download holds all open loans.
- Returned or closed loans.
- Scheduled, emailed or automatic exports.
- Any column beyond member, book, borrowed date and due date, in that order.
- Importing or editing loans from a CSV.

**Verification**
- Entry point: `GET /loans/open.csv` (t28), reached from a link on the Open Loans page (t29).
- What is observed: the HTTP response's status, headers and body.
- Stubbed: nothing. Express and Postgres run for real (t4).
- Black-box tests in TypeScript (t5). Unit tests in TypeScript on the repository's existing runner (t6).
- Proven in unit tests, not through the endpoint: quoting, formula-cell prefixes, date formatting and row order (t7).
- Time: test data uses fixed dates and no clock (t11).
- What staff do with each row next: find the member in the library app by name and remind them about the loan (t27).
- Black-box budget: one happy and one unhappy scenario (t8). They are the definition of done (t51), shown in the story.

**Architecture** (each choice with its source, as you asked):

| # | Decision | Source |
|---|---|---|
| t12 | Dates are written DD/MM/YYYY | recorded-old-forms#old-form-follows-record; owner kept it (t24) |
| t13 | Header is `Member,Book,Borrowed date,Due date` | prompt |
| t14 | Member column = member's name; book column = book's title | prompt |
| t15 | A field with a comma, quote or line break is quoted, with its quotes doubled | t3 |
| t16 | UTF-8 with a byte-order mark | t3 |
| t17 | CRLF line ends | session's pick |
| t18 | Rows sorted by due date ascending, then by loan id | session's pick |
| t26 | A cell starting with `=` `+` `-` `@` gets a leading apostrophe | owner |
| t32 | Comma separator | session's pick, owner deferred |
| t33 | No `sep=` line | prompt |
| t34, t35 | `text/csv; charset=utf-8`, downloaded as `open-loans.csv` | session's pick |
| t30 | Same staff sign-in check as the other exports; no separate role | owner (t19) |
| t36 | No time-zone conversion: the dates are `date` columns | utc-computation skip, owner (t25) |
| t37 | `loans.csvFile` is pure; the handler only fetches, calls it and sends | compute-or-coordinate#logic-apart-from-collaborators |
| t38 | The handler sits beside the PDF and JSON handlers | session's pick |
| t39 | Same open-loans query as the PDF and JSON exports | owner (t21, t52) |
| t40 | Three separate renderers, no shared rendering code | earned-abstraction#evaluate-at-three |
| t41 | Loan rows are owned by the code that records borrowing and returns; exports only read | boundary-communication#single-owner |
| t42 | No stored event; a stopped download is simply requested again | prompt |
| t43 | No failure identity of its own | failure-identity#give-failure-identity |
| t44 | No feature flag | flag-your-changes#decide-what-needs-flag |
| t45 | One structured log event per download | dont-fly-blind#no-failure-signals |
| t46 | Ships as its own change | many-more-much-smaller-steps#shared-rollback-fate |
| t47 | Reasoning kept in this design file | say-it-once#feature-reasoning-in-design-doc |
| t48 | No slice 0 | thin-vertical-slice#needs-slice-zero |
| t49 | One slice | thin-vertical-slice#one-slice-not-split |
| t50 | Whole file built in memory | session's pick |
| t53/t54 | Lives in `loans`; only `csvFile` is exported | session's pick, owner deferred; domain-first-packaging#exports-extend-package-name; intentionally-public#default-unexported |

Two things to be aware of, both following from your own answers:
- If the locale chosen later expects semicolons, Excel puts each row in a single column when someone double-clicks the file (t32).
- DD/MM/YYYY sorts as a date only where the spreadsheet reads dates day first (t24).

---

## Story: Download all open loans as a CSV that spreadsheets open cleanly

Slice 1, the walking skeleton.

As a library staff member, I need the open loans as a CSV file, so that I can sort and filter them in a spreadsheet to chase overdue and soon-due loans.

**Acceptance**

```gherkin
Background:
  Given staff member S is signed in

Scenario: staff download the open loans as CSV
  Given an open loan of "Pride and Prejudice" to "Ada Lovelace", borrowed on 2 March 2025, due on 30 March 2025
  And an open loan of a book titled "Notes, "Sketches"" + line break + "and Tables" to "O'Hara, Grace", borrowed on 5 March 2025, due on 2 April 2025
  And a returned loan of "Emma" to "Ada Lovelace"
  When S requests GET /loans/open.csv
  Then the response status is 200
  And the content type is "text/csv; charset=utf-8"
  And the Content-Disposition is "attachment; filename="open-loans.csv""
  And the body is a UTF-8 byte-order mark followed by these lines, each ending in CRLF:
    """
    Member,Book,Borrowed date,Due date
    Ada Lovelace,Pride and Prejudice,02/03/2025,30/03/2025
    "O'Hara, Grace","Notes, ""Sketches""
    and Tables",05/03/2025,02/04/2025
    """

Scenario Outline: a name or title is written so the spreadsheet shows it as text
  Given an open loan of <title> to <member>, borrowed on 2 March 2025, due on 30 March 2025
  When S requests GET /loans/open.csv
  Then the line after the header is, character for character: <line>

  Examples:
    | member          | title              | line                                                  |
    | "Ada Lovelace"  | "Emma"             | Ada Lovelace,Emma,02/03/2025,30/03/2025               |
    | "O'Hara, Grace" | "Emma"             | "O'Hara, Grace",Emma,02/03/2025,30/03/2025            |
    | "Ada Lovelace"  | "The "Real" Thing" | Ada Lovelace,"The ""Real"" Thing",02/03/2025,30/03/2025 |
    | "Ada Lovelace"  | "=SUM(A1)"         | Ada Lovelace,'=SUM(A1),02/03/2025,30/03/2025          |
    | "Ada Lovelace"  | "+44 Stories"      | Ada Lovelace,'+44 Stories,02/03/2025,30/03/2025       |
    | "-Ann"          | "Emma"             | '-Ann,Emma,02/03/2025,30/03/2025                      |
    | "Ada Lovelace"  | "@home"            | Ada Lovelace,'@home,02/03/2025,30/03/2025             |
    | "Ada Lovelace"  | "=1,2"             | Ada Lovelace,"'=1,2",02/03/2025,30/03/2025            |

Scenario: loans due the same day keep the order they were lent in
  Given loan L7 of "Emma" to "Ada Lovelace", borrowed on 2 March 2025, due on 30 March 2025
  And loan L3 of "Persuasion" to "Ada Lovelace", borrowed on 4 March 2025, due on 30 March 2025
  When S requests GET /loans/open.csv
  Then the line for L3 comes before the line for L7

Scenario: with no open loans the file holds only the header
  Given a returned loan of "Emma" to "Ada Lovelace"
  When S requests GET /loans/open.csv
  Then the body is a UTF-8 byte-order mark followed by "Member,Book,Borrowed date,Due date" and CRLF

Scenario: a request without staff sign-in gets no file
  Given no staff member is signed in
  And an open loan of "Pride and Prejudice" to "Ada Lovelace"
  When a request asks for GET /loans/open.csv
  Then the response has the status and body that GET /loans/open.json gives a request without sign-in
  And the body does not contain "Ada Lovelace"
```

- The Open Loans page links to `/loans/open.csv` next to its PDF and JSON links.
- Each download logs one structured event holding the staff member, the row count and the outcome.

Black-box: the download by signed-in staff, and the request without sign-in.

**Constraints**
- This story's diff leaves the PDF handler, the JSON handler and the open-loans function unchanged.
- The CSV handler gets its loans by calling the same open-loans function the PDF and JSON handlers call.
- `loans.csvFile` takes the open loans and returns the file's text, with no I/O.

**Notes**
- The open-loans function lives in the controller, beside the PDF and JSON handlers (t52).

---

## Questions and notes

- One issue in the draft above: the last scenario contradicts its Background. The Background signs S in for every scenario, but "a request without staff sign-in" needs no one signed in. In the file I'll fix this by taking "S is signed in" out of the Background and putting it back into each of the first four scenarios.
- I couldn't run the workflow:feedback check that's meant to happen before showing stories, because no tool to load it is available here. So there's no counts line for story-definition.

**t55:** Do you approve this epic and story, with the Background fix, as they will be written to the file?

**t56:** What should the markdown file be called, and where should it go? My pick is `docs/stories/open-loans-csv.md`.

## Turn 4 (owner)

t55: Approved, with the Background fix. One small thing: the same-due-date scenario's title says "the order they were lent in," but it sorts by loan id (L3 before L7, though L7 was lent first). Retitle it to match.

t56: Put it all in one markdown file with the design and the stories. The name and location are your call; tell me what you pick and why.

## Turn 5 (session)

I've written the design and the stories to `docs/stories/open-loans-csv.md`.

- t57 (call): The file is `docs/stories/open-loans-csv.md`, because the session's pick, owner deferred (t56): it's named for the feature and kept under `docs/` next to the code.

Both fixes from your approval are in:
- **Same-due-date scenario:** it's now titled "loans due the same day are listed by loan id", which matches L3 coming before L7 (t18).
- **Background:** it's gone. "Staff member S is signed in" is now a Given in each of the first four scenarios, and the unhappy scenario opens with "no staff member is signed in".

**What's in the file**

- **Epic:**
  - Your goal sentence, the exit test (t3) and your five out-of-scope lines.
  - The verification, including the approved black-box pair (t51).
  - The design, where each choice has its thread number and who made it: the strategy step cited, your answer, the prompt's words, or my pick. The ones you handed back to me (t19, t20, t23, t53, t56) are marked "owner deferred".
- **One story, slice 1:** five scenarios, two checklist items, the black-box line, three constraints for a reviewer, and one note.
- **Dependencies:** none. The story can start at once.

The file records two risks, both following from your answers:
- If the locale chosen later expects semicolons, Excel will put each row in a single column when someone double-clicks the file.
- DD/MM/YYYY only sorts as a date in spreadsheets set to read dates day first.

I couldn't run the workflow:feedback check that's meant to happen before showing stories, because no tool to load it was available here.

## Turn 5 (owner)

DONE

