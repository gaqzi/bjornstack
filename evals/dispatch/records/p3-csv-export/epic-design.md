# Epic p3-4vg

## Description

As a staff member, I need to download all open loans as a CSV file, so
that I can sort and filter them in a spreadsheet.

What is true after this ships (owner, t2): staff can open every open
loan in Excel or LibreOffice and work on it there, which today they can
only do by reading the PDF or JSON.

Out of scope (owner, t3: "Keep all four lines"):

- Importing or uploading a CSV back into the app.
- Choosing a subset of loans (filters, date ranges, one member): the
  file always holds all open loans, about 3,000 rows.
- Exporting closed or returned loans.
- Scheduled or emailed exports: the file is only a download a staff
  member asks for.


## Design

### Architecture

| Decision | Decided by |
|---|---|
| Loans are one capability, named `loans` | domain-first-packaging#identify-domains; name from the prompt: "all open loans" (t10) |
| Exports are one capability, named `exports` | domain-first-packaging#identify-domains; name from the prompt: "two exports of open loans" (t11) |
| `exports` never imports `loans`; the route handler reads open loans from `loans` and passes them to `exports` | domain-first-packaging#no-sibling-domain-imports (t12) |
| Building the CSV text is a pure function in `exports`, given the open loans and returning the file's text | compute-or-coordinate#logic-apart-from-collaborators (t13) |
| The handler receives `loans` set up rather than building it | testing__unit#collaborators-received-set-up (t14) |
| `loans` owns loan data; the exports only read it | boundary-communication#single-owner (t15) |
| The open-loans query the controller runs for the PDF and JSON exports moves into `loans`, and all three exports read through it | boundary-communication#remove-back-doors (t16); owner, t41: the PDF and JSON already share one query |
| The three exports share only the choice of which loans are open; each format keeps its own rendering, not a shared export pipeline | earned-abstraction#evaluate-at-three (t17) |
| Building the CSV records nothing and changes nothing; a download that stops part way is asked for again | the prompt: "download a CSV file of all open loans" (t18) |
| Any stored time is turned into its date in UTC | utc-computation#utc-unless-one-zone-matters (t19) |
| The CSV adds no failure identity of its own; a database failure answers as it does for the PDF and JSON exports | failure-identity#give-failure-identity (t20) |
| Pinning, moving the query and adding the CSV ship and roll back separately | many-more-much-smaller-steps#mixed-structural-behavioral, many-more-much-smaller-steps#shared-rollback-fate (t21) |
| Today's PDF and JSON output is pinned before the query moves | tidy-or-change#tests-pass-unmodified; owner, t40: "Pin their output before the query moves" (t48) |
| No flag guards the CSV export: a new route is opt-in | flag-your-changes#decide-what-needs-flag (t22) |
| Failure signal before going live: for the CSV, its black-box pair and unit tests; for the query move, the pinned PDF and JSON tests passing unmodified | dont-fly-blind#no-failure-signals (t23); tidy-or-change#tests-pass-unmodified (t49) |
| `exports` makes public only `exports.openLoansCsv` | intentionally-public#default-unexported, domain-first-packaging#exports-extend-package-name (t24) |
| `loans` makes public only `loans.listOpen` for this feature | intentionally-public#promote-on-concrete-need, be-your-name#overloaded-names (t25) |
| The feature's reasoning is kept once, in this file's design section | say-it-once#feature-reasoning-in-design-doc (t26) |
| No slice 0: Express, Postgres and the one container are already run | thin-vertical-slice#needs-slice-zero; the prompt: "Express and Postgres, and it is deployed as one container" (t27) |
| The CSV export is one slice, the walking skeleton, preceded by two structural stories | thin-vertical-slice#one-slice-not-split, case 4 (t28) |
| The PDF is pinned by the text it shows, the JSON by its whole body | the session's pick: PDF bytes can embed a creation time (t50) |

The feature is not cut, so its slice has no slice mark and no size reason.

`exports` is a module-scope name in CommonJS, so import the package under
another local name, such as `loanExports`.

### The file

| Decision | Decided by |
|---|---|
| The route is `GET /loans/open.csv`, linked as "Download CSV" next to "Download PDF" and "Download JSON" on the Open Loans page, behind the same staff login | owner, t38 and t39 |
| Header row `Member,Book,Borrowed date,Due date`, then one row per open loan, in that column order | the prompt: "a header row, then one row per loan"; owner, t42 (t46) |
| The member column holds the member's name, the book column the book's title | the prompt: "book titles and member names" (t32) |
| Dates are written DD/MM/YYYY | recorded-old-forms#old-form-follows-record, following the conventions file's entry (t29); owner, t43: "dates keep the conventions file's DD/MM/YYYY format" |
| A field holding a comma, a double quote or a line break is wrapped in double quotes, each inner quote doubled | the prompt: "including when titles or names contain commas, quotes or line breaks" (t30) |
| A field starting with `=`, `+`, `-` or `@` gets a leading `'`, so the spreadsheet opens it as text | owner, t44 |
| Columns are separated by commas | the session's pick, owner deferred (t43, t45): the standard CSV separator, and LibreOffice asks for the separator on opening |
| The file is UTF-8 with a byte-order mark | t2: "Excel or LibreOffice" (t31); not plain UTF-8: Excel garbles accented letters |
| Rows end in CRLF | the session's pick: the standard CSV line ending (t37) |
| With no open loans, the file holds only the header row | the prompt: "a header row, then one row per loan" (t33) |
| Rows come in the order `loans.listOpen` returns them | the session's pick: staff sort in the spreadsheet (t34) |
| The download is named `open-loans.csv` | the session's pick: it says what it holds (t35) |
| The file is built in memory | owner, t3: "about 3,000 rows" (t36) |

Owner, t43: the staff's spreadsheet locale is not decided yet. The
conventions record keeps DD/MM/YYYY until a later decision moves it.

Assumptions made in the user's absence: none; the owner was present.

Open decisions for the user: none.

## Dependencies

Pin what the PDF and JSON exports show today
→ Move the open-loans query into loans
→ Download the open loans as a CSV file I can sort and filter

All three run in order and none in parallel: each changes or relies on the
export code in the one controller.


## Acceptance

## Verification

Entry point: `GET /loans/open.csv`, over HTTP, signed in as staff, the
way the "Download PDF" and "Download JSON" links on the Open Loans page
reach `GET /loans/open.pdf` and `GET /loans/open.json` (owner, t38).

Observed: the response's status, headers and body.

Stubbed: nothing; the app and its Postgres run for real.

| Decision | Decided by |
|---|---|
| Black-box tests drive the app over HTTP with a real Postgres and stub nothing | testing__black-box-integration#real-inside-stub-outside (t5) |
| Black-box tests are written in TypeScript | the prompt: "written in TypeScript on Node" (t6) |
| Black-box and unit tests run in the existing Vitest suite | owner, t40: "There is a Vitest suite" (t47) |
| Header, quoting, formula-prefix and date rules are proven in TypeScript unit tests of the function that builds the CSV, not through HTTP | testing#push-tests-down, testing#layer-by-what-you-verify (t7) |
| One happy and one unhappy black-box scenario for the one new route | testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer (t8) |
| The unhappy path is a request without a staff login: member names leaking ranks above wrong or garbled rows | testing__black-box-integration#one-happy-one-unhappy; owner, t39 |
| The pair below is the definition of done | owner, t51 |
| No contract tests: nothing outside the app is stubbed and no outside caller uses the CSV | guidance/index.md, testing__contract (skip) (t9) |
| No compliance suite: one implementation | guidance/index.md, compliance-test-suites (skip) |
| No decision depends on the current time, so no clock is controlled or passed in | guidance/index.md, time-in-tests (skip) |
| What staff do with each loan row next: sort and filter it, then act on it by the member's name; no member number or contact column | owner, t1 and t42 |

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

Black-box: the two scenarios above, owned by "Download the open loans as
a CSV file I can sort and filter".
