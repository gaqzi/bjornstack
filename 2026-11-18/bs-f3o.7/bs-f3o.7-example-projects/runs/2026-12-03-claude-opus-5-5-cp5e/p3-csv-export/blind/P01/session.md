# Session P01

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before asking anything I looked for the app's code. The working directory has no `package.json` or any other source I can reach, so for now the facts come only from your message. I've read the skill's session guide and the strategy index, and I'm starting with phase 1, the goal.

**Draft story sentence**

> As a staff member, I need to download all open loans as a CSV file, so that I can _<outcome>_.

Your message says what staff want but not why they want it. The outcome has to be the reason they want it, not what the system does.

**Questions**

- **t1:** Why do staff want the open loans as a CSV? Some options:
  - (a) To sort, filter and work on the loans in a spreadsheet, for example to decide whom to chase about overdue books.
  - (b) To pass the list to another tool or person.
  - (c) Something else.

  I would pick (a), which gives: "…so that I can sort and filter them in a spreadsheet." If two reasons remain, the second one becomes its own feature.

- **t2:** In one sentence, what will be true after this ships that is not true today?

- **t3:** Here is a draft of what's out of scope. Please strike, keep or change each line:
  - Importing or uploading a CSV back into the app.
  - Choosing a subset of loans, such as filters, date ranges or one member. The file always holds all open loans.
  - Exporting closed or returned loans.
  - Scheduled or emailed exports. The file is only a download a staff member asks for.

- **t4:** Is the repository somewhere I can read it, such as another path? With the code I can cite the controller, the routes, the conventions file and how staff reach the PDF and JSON exports. Without it, those design choices rest only on your message and on your answers.

Your answers to t1 and t2 settle the goal. After that I'll move on to how we'll verify the feature and then to the design questions, including the date format and the large controller.

## Turn 1 (owner)

t1: (a). Staff sort and filter the loans in a spreadsheet, for example to decide whom to chase about overdue books.
t2: Staff can open every open loan in Excel or LibreOffice and work on it there, which today they can only do by reading the PDF or JSON.
t3: Keep all four lines. No filters, all open loans every time. That's about 3,000 rows.
t4: No, there's no other path you can reach. Work from my message and my answers.

## Turn 2 (session)

The goal is settled:

> As a staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in a spreadsheet.

Your t2 answer passes the goal's exit test. Because the feature builds code, the architecture phase runs. I've read the strategies it needs (testing, black-box testing, unit testing, recorded old forms, earned abstraction, packaging, boundaries, failures, flags, replay, UTC, slicing). Below are the decisions the prompt or a strategy step settles, and after them the questions only you can answer.

**Calls (reply "t<n>: …" to rework any of them)**

Verification
- t5 (call): Black-box tests drive the app over HTTP against a real Postgres and stub nothing, because testing__black-box-integration#real-inside-stub-outside.
- t6 (call): Black-box tests are written in TypeScript, because the prompt: "written in TypeScript on Node".
- t7 (call): The header, quoting and date rules are proven in TypeScript unit tests of the function that builds the CSV, because testing#push-tests-down.
- t8 (call): The new download gets one happy and one unhappy black-box scenario, because testing__black-box-integration#one-happy-one-unhappy.
- t9 (call): No contract tests, because guidance/index.md, testing__contract (skip when nothing outside the app is stubbed).

Architecture
- t10 (call): Loans are one capability, named `loans`, because the prompt: "all open loans".
- t11 (call): Exports are one capability, named `exports`, because the prompt: "two exports of open loans".
- t12 (call): `exports` never imports `loans`; the route handler reads open loans from `loans` and passes them to `exports`, because domain-first-packaging#no-sibling-domain-imports.
- t13 (call): Building the CSV text is a pure function in `exports` that is given the open loans and returns the file's text, because compute-or-coordinate#logic-apart-from-collaborators.
- t14 (call): The handler receives `loans` already set up rather than building it, because testing__unit#collaborators-received-set-up.
- t15 (call): `loans` owns loan data and the exports only read it, because boundary-communication#single-owner.
- t16 (call): The open-loans query that runs inside the controller moves into `loans`, and all three exports read through it, because boundary-communication#remove-back-doors.
- t17 (call): The three exports share only the choice of which loans are open, and each format keeps its own rendering, because earned-abstraction#evaluate-at-three; not a shared export pipeline: formats change for different reasons.
- t18 (call): Building the CSV records nothing and changes nothing, so a download that fails part way is simply asked for again, because the prompt: "download a CSV file of all open loans".
- t19 (call): Any stored time is turned into its date in UTC, because utc-computation#utc-unless-one-zone-matters.
- t20 (call): The CSV adds no failure type of its own, and a database failure answers the way the PDF and JSON exports answer one, because failure-identity#give-failure-identity.
- t21 (call): Moving the query and adding the CSV are two changes that ship and roll back separately, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t22 (call): No feature flag guards the CSV export, because flag-your-changes#decide-what-needs-flag.
- t23 (call): Before going live, the CSV's failure signal is its black-box pair and its unit tests, because dont-fly-blind#no-failure-signals.
- t24 (call): `exports` makes public only `exports.openLoansCsv`, because intentionally-public#default-unexported.
- t25 (call): `loans` makes public only `loans.listOpen` for this feature, because intentionally-public#promote-on-concrete-need.
- t26 (call): The design's reasoning is kept once, in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t27 (call): No slice 0, because thin-vertical-slice#needs-slice-zero.
- t28 (call): The CSV export is one slice, preceded by the move in t16, because thin-vertical-slice#one-slice-not-split.

File format
- t29 (call): Dates are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record.
- t30 (call): A field that holds a comma, a double quote or a line break is wrapped in double quotes, and each quote inside it is doubled, because the prompt: "including when titles or names contain commas, quotes or line breaks".
- t31 (call): The file is UTF-8 with a byte-order mark, because t2: "Excel or LibreOffice"; not plain UTF-8: Excel garbles accented letters.
- t32 (call): The member column holds the member's name and the book column holds the book's title, because the prompt: "book titles and member names".
- t33 (call): With no open loans, the file holds only the header row, because the prompt: "a header row, then one row per loan".
- t34 (call): Rows come in the order `loans.listOpen` returns them, because the session's pick: staff sort in the spreadsheet.
- t35 (call): The download is named `open-loans.csv`, because the session's pick: it says what it holds.
- t36 (call): The file is built in memory, because t3: "about 3,000 rows".
- t37 (call): Rows end in CRLF, because the session's pick: the standard CSV line ending.

**Questions**

- **t38:** How do staff reach the PDF and JSON exports today? I need the routes, for example `GET /loans/open.pdf` or `/exports/open-loans?format=pdf`, and where the links sit. The CSV will follow the same pattern.
- **t39:** What protects those routes: a staff login, the internal network only, or nothing? This decides the unhappy path. If a login protects them, my pick is "a request without a staff login gets no file and no member names", because leaking data ranks above every other failure.
- **t40:** Is there a test suite today? If so, which runner (Jest, Vitest, Mocha…), and does it cover the PDF and JSON exports? If they have no tests, a story that pins their current output has to land before the query moves. That's the only way requirement 6 can be checked.
- **t41:** Do the PDF and JSON exports run one shared open-loans query today, or does each run its own? If each runs its own, could they disagree, for example about loans returned today?
- **t42:** What does a staff member do with each loan row next? My pick: they contact the member about an overdue book. That needs something that tells two members with the same name apart, so I'd add a member-number column. Some options:
  - (a) Add the member number.
  - (b) Add contact details (email or phone).
  - (c) Neither: the name is enough.
- **t43:** How are your staff's spreadsheets set up? When someone double-clicks a CSV in Excel, does it split columns on commas or on semicolons? And does it read 03/04/2026 as 3 April or as 4 March? The answer decides whether a comma-separated file with DD/MM/YYYY dates opens as columns and sortable dates.
- **t44:** Spreadsheets run a cell that starts with `=`, `+`, `-` or `@` as a formula. A member name or title starting that way could run something on a staff computer. Some options:
  - (a) Put a `'` in front of such cells, so they open as text and show the apostrophe in some programs.
  - (b) Leave them unchanged, because only staff enter names and titles.
  - (c) Something else.

  I would pick (a).

Once you've answered, I'll draft the happy and unhappy black-box scenarios for your approval, and then the stories.

## Turn 2 (owner)

t38: Staff click "Download PDF" and "Download JSON" links on the Open Loans page; the routes are `GET /loans/open.pdf` and `GET /loans/open.json`. Put a "Download CSV" link next to them at `GET /loans/open.csv`.
t39: A staff login protects them. Your pick stands: a request without a staff login gets no file and no member names.
t40: There is a Vitest suite, but it does not cover the PDF or JSON exports. Pin their output before the query moves.
t41: They run one shared open-loans query inside the controller, so they can't disagree today.
t42: (c) The name is enough. Columns stay member, book, borrowed date, due date, in that order.
t43: We haven't decided the staff's spreadsheet locale yet. Leave it to the session's rules or a later decision. Staff open the file in both Excel and LibreOffice, and dates keep the conventions file's DD/MM/YYYY format.
t44: (a) Prefix those cells with `'`.

## Turn 3 (session)

Thanks. Your answers settle the routes, the login, the tests, the shared query, the columns, the date format and formula escaping. The only part you handed back is the column separator in t43, and I've picked it below in t45.

**Calls**

- t45 (call): Columns are separated by commas, because the session's pick, owner deferred: it is the standard CSV separator and LibreOffice asks for the separator when it opens a file.
- t46 (call): The header row is `Member,Book,Borrowed date,Due date`, in that order, because t42.
- t47 (call): The black-box tests and the unit tests run in the existing Vitest suite, because t40.
- t48 (call): A structural story pins today's PDF and JSON output before the query moves, because t40.
- t49 (call): The signal for the query move is the pinned PDF and JSON tests passing unmodified, because tidy-or-change#tests-pass-unmodified.
- t50 (call): The PDF is pinned by the text it shows rather than by its bytes, because the session's pick: PDF bytes can embed a creation time.

No decision in this feature depends on the current time, so time-in-tests does not apply (guidance/index.md, time-in-tests).

**Draft black-box pair** for the one new route, `GET /loans/open.csv`:

```gherkin
Scenario: a signed-in staff member downloads the open loans as CSV
  Given a staff member signed in
  And an open loan of "Cats, Dogs and Other Friends" to member "Anna Lind", borrowed on 14 February 2026, due on 14 March 2026
  And a returned loan of "The Returned Book" to member "Per Berg"
  When the staff member requests GET /loans/open.csv
  Then the response is offered as the file "open-loans.csv"
  And the response body, after its byte-order mark and with CRLF line ends, is:
    """
    Member,Book,Borrowed date,Due date
    Anna Lind,"Cats, Dogs and Other Friends",14/02/2026,14/03/2026
    """

Scenario: a request without a staff login gets no loans
  Given an open loan of "Cats, Dogs and Other Friends" to member "Anna Lind"
  When a request without a staff login asks for GET /loans/open.csv
  Then the response is the one GET /loans/open.json gives without a staff login
  And the response body does not hold "Anna Lind"
```

The unhappy path is the leak of member names, as you confirmed in t39. Other failures each go to the story whose rule they break and are proven in unit tests:
- a name or title that breaks the columns
- a cell that runs as a formula
- a returned loan listed in the file

**Questions**

- **t51:** Do you approve this happy and unhappy pair as the feature's definition of done?
- **t52:** What should the markdown file be called? My pick is `open-loans-csv.md`, in the working directory.

Once you've answered both, I'll write the design and the stories to that file. Three stories are planned:
1. Pin the PDF and JSON exports' output (structural).
2. Move the open-loans query into `loans` (structural).
3. Download the open loans as CSV (slice 1, the walking skeleton).

## Turn 3 (owner)

t51: Yes, I approve that pair as the definition of done.
t52: One markdown file, please; `open-loans-csv.md` in the working directory is fine.

## Turn 4 (session)

I've written the design and the three stories to `open-loans-csv.md`. Every design choice there has its own row saying what was decided and who decided it: a strategy step, your answer by thread number, or the prompt's own words.

The file has an epic section first, then the stories in order:

1. **Pin what the PDF and JSON exports show today** (structural). This adds tests that pin the JSON export's whole body and the text the PDF shows today, plus how both routes answer without a staff login. The test data includes names and titles with commas, quotes and line breaks, and a returned loan. You asked for this in t40, because nothing tests those two exports yet.
2. **Move the open-loans query into `loans`** (structural). The tests from story 1 must pass unchanged. A reviewer checks that the controller no longer runs its own open-loans query.
3. **Download the open loans as a CSV file I can sort and filter** (slice 1, the walking skeleton). It covers:
   - one table of commas, quotes, line breaks and the formula prefix in both names and titles
   - one table of date edge cases: two-digit day and month, and a due date in the next year
   - a scenario that the file lists the same loans as the JSON export
   - a scenario that with no open loans the file holds only the header row
   - the "Download CSV" link and the response's content type
   - the two black-box scenarios you approved in t51

The stories run one after another, with none in parallel, because each changes or relies on the same controller.

**Picks you can still overrule by thread number:**
- **t45:** Columns are separated by commas. You handed this back, and it is the main risk left. If staff Excel turns out to expect semicolons, the file opens in one column, and this is the line to change.
- **t50:** The PDF is pinned by the text it shows, not its bytes.
- **t34, t35, t37:** Row order, the file name `open-loans.csv`, and CRLF line endings.

The skill asks me to run its `workflow:feedback` check before showing the stories. I had no way to load it in this session, so it was skipped and there is no counts line from it.

## Turn 4 (owner)

DONE

