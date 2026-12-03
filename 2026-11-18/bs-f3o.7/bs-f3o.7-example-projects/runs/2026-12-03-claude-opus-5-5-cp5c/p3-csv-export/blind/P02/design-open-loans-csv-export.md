# Open loans as CSV

## Epic

As a member of library staff, I need a CSV file of all open loans, so that
I can work through overdue loans in a spreadsheet.

Exit test (owner, t4): Staff can download every open loan (about 3,000 at
any time) as a CSV that opens cleanly in Excel and LibreOffice, with
columns member, book, borrowed date, due date.

Out of scope (owner, t3):
- Choosing a subset of loans (by member, branch or due date): the file is
  all open loans every time.
- Returned or closed loans.
- Scheduled or emailed exports: staff download the file when they want it.
- Importing a CSV back into the app.

### Verification

- Entry point: HTTP, `GET /loans/open.csv`, through the existing staff
  login (t23, t25).
- Observed: the response's status, headers and body.
- Stubbed: nothing; the app and its Postgres run for real (t6).
- Setup: members, books and loans are created through the app's own HTTP
  routes for adding a member, adding a book and lending it, never by
  writing to the database (t35,
  testing__black-box-integration#enter-through-public-interface).
- Each black-box test creates its own loans and checks their records,
  never assuming the file holds only them (t13).
- No rule depends on the current time (t14); test data is dated far from
  midnight.
- "Today's output" means what the app answers before story 2 lands, as
  story 1 records it.
- What staff do with each loan row next (owner, t20): filter by due date,
  then look the member up in the app; the file has no contact columns.
- Black-box tests: TypeScript (t9). Unit tests: TypeScript (t10), in the
  test runner the repo already uses (t11); the first story that needs a
  layer the repo has no runner for adds it.
- Proven in unit tests, not through the endpoint: CSV quoting, the
  formula guard, date formatting and building the rows (t12).
- No contract tests (t7) and no compliance suite (t8).

Feature-level scenarios, the definition of done (owner approved, t34;
unhappy path owner's pick, t19):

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

Black-box: both scenarios above.

### Design

Every choice, with who decided it. "Owner" is your answer under that
thread; "call" is settled by the cited step or by your words; "session's
pick" is a builder's choice; "owner deferred" is an item you handed back.

#### The file

| # | Decision | Decided by |
|---|----------|------------|
| t2 | The actor is library staff. | Call: the prompt, "Staff want to download a CSV file of all open loans" |
| t15 | Dates are written DD/MM/YYYY. | Call: recorded-old-forms#old-form-follows-record (the conventions file's entry); not ISO |
| t16 | The file is UTF-8 with a byte-order mark. | Call: t4, "opens cleanly in Excel and LibreOffice" |
| t22 | Fields are separated by commas. | Session's pick, owner deferred (t21): the CSV standard; LibreOffice asks on open |
| t26 | The header row is `member,book,borrowed date,due date`. | Call: t4 |
| t27 | The member column holds the member's name. | Call: the prompt, "member names contain commas" |
| t28 | The book column holds the book's title. | Call: the prompt, "book titles ... contain commas" |
| t29 | A field is quoted only when it holds a comma, quote or line break; a quote inside it is doubled. | Session's pick: RFC 4180 quoting |
| t30 | Each record ends in CRLF. | Session's pick: RFC 4180 line ending |
| t31 | Content-Type `text/csv; charset=utf-8`. | Session's pick: standard CSV media type |
| t32 | The response is an attachment named `open-loans.csv`. | Session's pick: browser downloads, not displays |
| t33 | Records are ordered by due date, earliest first. | Session's pick: staff re-sort in the spreadsheet anyway |
| t71 | Records with the same due date are ordered by borrowed date, then book title. | Session's pick: a stable, readable order |
| t68 | With no open loans the file is the header row alone. | Call: the prompt, "The file has a header row, then one row per loan" |
| t69 | A member name or title starting with `=`, `+`, `-` or `@` is written with an apostrophe in front, before any quoting. | Owner: members edit their own names and titles come from publisher imports |
| t20 | No contact columns. | Owner |

#### Reaching the export

| # | Decision | Decided by |
|---|----------|------------|
| t23 | The CSV is served at `GET /loans/open.csv`. | Call: t17 (owner: PDF and JSON are `/loans/open.pdf` and `/loans/open.json`) |
| t24 | Its link sits beside the PDF and JSON links on the loans page. | Call: t17 |
| t67 | The link is labelled like the PDF and JSON links, with CSV for the format. | Call: t17 |
| t25 | `/loans/open.csv` is behind the existing staff login. | Call: t18 (owner: the exports are behind the staff login) |

#### Architecture

Capabilities and names:
- t36: Two capabilities take part: lending, which lends and returns books,
  and the export of open loans to staff. Call:
  domain-first-packaging#identify-domains.
- t60: The export capability is the package `loanExports`. Session's
  pick, owner deferred (t57): it names what the package does, turning
  open loans into files, and holds every format; not `openLoans`, which
  reads as lending's data.
- t61: The loans owner is a new module `lending`. Session's pick, owner
  deferred (t58): the activity that opens and closes loans; not `loans`,
  which would echo its exports. Today lending is SQL inside the
  controllers (owner, t58).
- t62: `lending` exports `lending.openLoans`, which returns what the
  export controller's open-loans query returns today. Call:
  domain-first-packaging#exports-extend-package-name.
- t63: `loanExports` exports `loanExports.renderCsv`. Call:
  domain-first-packaging#exports-extend-package-name.
- t52: `loanExports` exports only `renderCsv`. Call:
  intentionally-public#default-unexported.
- t37: The CSV route handler fetches open loans from `lending` and hands
  them to `loanExports.renderCsv`; `loanExports` never imports `lending`.
  Call: domain-first-packaging#no-sibling-domain-imports.

Computation and coordination:
- t42: `renderCsv` is a pure function from open loans to the file's
  text; the route handler only fetches, renders and sends. Call:
  compute-or-coordinate#logic-apart-from-collaborators.
- t43: The route handler receives `lending.openLoans` set up rather than
  building it. Call: testing__unit#collaborators-received-set-up.

Shared data:
- t38: Lending owns the loans data. Call:
  boundary-communication#single-owner.
- t39: The PDF, JSON and CSV exports read open loans only through
  `lending.openLoans`, never by querying the loans table. Call:
  boundary-communication#remove-back-doors.

The third export:
- t40: `lending.openLoans` is the part the three exports share; this is
  what makes the CSV list the same loans as the PDF and JSON. Call:
  earned-abstraction#evaluate-at-three.
- t41: Each format is its own renderer, chosen by its own route, with no
  switch on format. Call: earned-abstraction#extract-shared-part.

Replay:
- t47: The export stores nothing and changes nothing; a download cut off
  part way is redone by downloading again. Call: design-for-replay,
  Relying on another system.
- The rule has no id for this section.

Clock and zone:
- t48: Any stored time turned into a date for the CSV is turned in UTC.
  Call: utc-computation#utc-unless-one-zone-matters.

Shipping and rollback:
- t44: Only the open-loans query moves out of the controller before the
  CSV story; the PDF and JSON rendering stay where they are. Call:
  tidy-or-change#find-structural-obstacles.
- t64: The PDF and JSON exports have no tests (owner, t59), so story 1
  pins their output before the query moves. Call:
  tidy-or-change#tests-pass-unmodified.
- t65: Those pins go through the PDF and JSON routes over HTTP, because
  no unit test reaches logic inside the controller today. Call:
  testing#push-tests-down.
- t66: The PDF is pinned by its extracted text, not its bytes. Session's
  pick: PDF bytes may embed creation times.
- t45: Moving the query ships as its own structural change before the
  CSV. Call: many-more-much-smaller-steps#mixed-structural-behavioral.
- t46: The CSV export ships and rolls back on its own. Call:
  many-more-much-smaller-steps#shared-rollback-fate.

Flags:
- t49: No flag; the new route is opt-in. Call:
  flag-your-changes#decide-what-needs-flag.

Failure signals:
- t50: Each CSV request logs one structured event. Call:
  dont-fly-blind#no-failure-signals.
- t51: The event records the outcome, the row count and the duration.
  Call: dont-fly-blind#vanity-metrics.

Size and memory:
- t54: The whole file is built in memory before it is sent. Call: t4,
  "about 3,000 at any time"; not streaming, too few rows to need it.

Where reasoning lives:
- t53: The feature's reasoning is kept once, in this design section.
  Call: say-it-once#feature-reasoning-in-design-doc.

First-slice decisions:
- t55: No slice 0: the CSV runs in the existing Express app, Postgres
  and container. Call: thin-vertical-slice#needs-slice-zero.
- t56: The CSV export is one slice, slice 1. Call:
  thin-vertical-slice#one-slice-not-split.
- Stories 1 and 2 are not slices: story 1 adds tests only, story 2 is
  structural; both land before slice 1.

Collisions: the three stories touch the export controller in turn and run
serially; no migration, table or index is added.

## Stories

### Story 1: Pin what staff get from the PDF and JSON exports today

Adds tests only: pins the current output of `GET /loans/open.pdf` and
`GET /loans/open.json`, so that story 2's move can be shown to change
nothing. Story 2 needs it.

Out of scope: any change to the app's code.

Acceptance:

```gherkin
Scenario Outline: today's export of an open loan is kept
  Given staff member S signed in
  And member M "Ada Lind, Jr."
  And book B titled "Salt, Fire"
  And an open loan of B to M, borrowed 5 March 2026, due 19 March 2026
  When S requests GET <route>
  Then the <part> for B's loan equals the one in today's output

  Examples:
    | route            | part                       |
    | /loans/open.json | entry in the body          |
    | /loans/open.pdf  | line of the extracted text |

Scenario Outline: a request without a staff login is answered as today
  When a request without a staff login asks for GET <route>
  Then the response's status, Location header and body equal today's output

  Examples:
    | route            |
    | /loans/open.json |
    | /loans/open.pdf  |
```

Black-box: both outlines, every row (t65).

Notes: Today's output is recorded by running these against the app as it
is before story 2.

### Story 2: Read open loans from one place for every export

Structural: moves the export controller's open-loans SQL into a new
`lending` module as `lending.openLoans`, and the PDF and JSON routes call
it. Story 3 needs it so the CSV lists the same loans (t39, t40, t44).

Out of scope: moving the PDF or JSON rendering out of the controller;
moving any other lending SQL.

Acceptance:
- `GET /loans/open.pdf` and `GET /loans/open.json` answer as story 1
  recorded, with story 1's tests unchanged.

Black-box: none added.

Constraints:
- The export controller holds no SQL that reads the loans table; the PDF
  and JSON routes get open loans from `lending.openLoans`.
- `lending` exports only `openLoans` (t52's rule, applied to `lending`).

Depends on: Pin what staff get from the PDF and JSON exports today.

### Story 3: Download every open loan as a CSV that opens cleanly in a spreadsheet

Slice 1, the walking skeleton.

As a member of library staff, I need a CSV file of all open loans, so that
I can work through overdue loans in a spreadsheet.

Out of scope: any change to what the PDF and JSON exports return.

Acceptance: the epic's two scenarios, and:

```gherkin
Scenario Outline: names and titles read in a spreadsheet as they were entered
  Given staff member S signed in
  And member M "<member>"
  And book B titled "<title>"
  And an open loan of B to M, borrowed 5 March 2026, due 19 March 2026
  When S requests GET /loans/open.csv
  Then the body holds the record "<record>"

  Examples:
    | member    | title      | record                                     |
    | Ada Lind  | Dune       | Ada Lind,Dune,05/03/2026,19/03/2026        |
    | Lind, Ada | Dune       | "Lind, Ada",Dune,05/03/2026,19/03/2026     |
    | Ada Lind  | Say "Hi"   | Ada Lind,"Say ""Hi""",05/03/2026,19/03/2026 |
    | Ada Lind  | Salt↵Ash   | Ada Lind,"Salt↵Ash",05/03/2026,19/03/2026  |
    | Ada Lind  | =1+1       | Ada Lind,'=1+1,05/03/2026,19/03/2026       |
    | +Ada      | Dune       | '+Ada,Dune,05/03/2026,19/03/2026           |
    | Ada Lind  | -ism       | Ada Lind,'-ism,05/03/2026,19/03/2026       |
    | @ada      | Dune       | '@ada,Dune,05/03/2026,19/03/2026           |
    | Ada Lind  | =SUM(1,2)  | Ada Lind,"'=SUM(1,2)",05/03/2026,19/03/2026 |

Scenario: loans are listed by due date, earliest first
  Given staff member S signed in
  And an open loan of book "Dune", borrowed 1 March 2026, due 19 March 2026
  And an open loan of book "Emma", borrowed 1 March 2026, due 12 March 2026
  When S requests GET /loans/open.csv
  Then the record for "Emma" comes before the record for "Dune"

Scenario: loans due the same day are listed by borrowed date, then title
  Given staff member S signed in
  And an open loan of book "Dune", borrowed 2 March 2026, due 19 March 2026
  And an open loan of book "Emma", borrowed 2 March 2026, due 19 March 2026
  And an open loan of book "Odyssey", borrowed 1 March 2026, due 19 March 2026
  When S requests GET /loans/open.csv
  Then the records read "Odyssey", "Dune", "Emma" in that order

Scenario: with no open loans the file is the header alone
  Given no loan is open
  And staff member S signed in
  When S requests GET /loans/open.csv
  Then the body is a byte-order mark followed by "member,book,borrowed date,due date" and CRLF

Scenario: staff reach the CSV beside the other two exports
  Given staff member S signed in
  When S opens the loans page
  Then the page links to /loans/open.csv beside the PDF and JSON links, labelled like them with CSV for the format
```

- In the outline, ↵ stands for a line break in the title, kept as stored
  inside the quoted field.
- Every record, the header included, ends in CRLF.
- A borrowed or due value stored as a time is written as its date in UTC:
  2026-03-05T23:30:00-05:00 is written 06/03/2026, and
  2026-03-06T00:30:00+02:00 is written 05/03/2026.
- `GET /loans/open.pdf` and `GET /loans/open.json` answer as story 1
  recorded.
- Each request to `/loans/open.csv` logs one structured event holding its
  outcome, its row count and its duration.

Black-box: the epic's two scenarios.

Constraints:
- The CSV route takes its loans from `lending.openLoans`, the function the
  PDF and JSON routes call, so the three list the same loans (t39, t40).
- `loanExports.renderCsv` is a pure function from open loans to the file's
  text, and the route handler receives `lending.openLoans` set up and only
  fetches, renders and sends (t42, t43).
- `loanExports` exports only `renderCsv` and does not import `lending`
  (t37, t52).
- The whole file is built in memory before it is sent (t54).

Depends on: Read open loans from one place for every export.

## Dependencies

Pin what staff get from the PDF and JSON exports today
→ Read open loans from one place for every export
→ Download every open loan as a CSV that opens cleanly in a spreadsheet

All three are serial: each touches the export controller, and each needs
the one before it. Nothing runs in parallel.
