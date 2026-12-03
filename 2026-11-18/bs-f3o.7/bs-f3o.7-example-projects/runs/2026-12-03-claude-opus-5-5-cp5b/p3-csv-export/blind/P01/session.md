# Session P01

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory is empty: I can't find the library app's code here. Before I can look up the facts (routes, controller, conventions file), I need the code.

We're in phase 1, Goal. Please answer each thread as "t<n>: …".

**t1.** Who uses the CSV? "Staff" covers a lot of people. Options: circulation-desk librarians, a branch manager, or anyone with a staff login. I'd pick **library staff who chase overdue and due-soon loans**. Who is it really?

**t2.** Why do they want a CSV when they already have PDF and JSON? Keep asking yourself why until one reason is left. My guess is that they want to sort, filter or annotate the list in a spreadsheet, which a PDF doesn't allow and JSON makes hard. With that reason, the sentence would read:

> As a library staff member, I need the open loans as a CSV file, so that I can work through them in a spreadsheet.

What is the real reason? If there are two, say so. I'll keep one, and the other becomes a separate feature.

**t3.** Here are the proposed out-of-scope lines. Strike or keep each:
- a. No filtering or selection: the export is always all open loans, and the export screen gets no date-range or member filter.
- b. No closed or returned loans.
- c. No other new formats, such as XLSX or ODS.
- d. No importing or uploading of CSV.

(The date format and where the CSV code lives are not on this list on purpose. Both are design choices for a later phase, so the scope lines don't settle them.)

**t4.** Exit test: in one sentence, what is true after this ships that isn't true today?

**t5.** Where is the repository? Please give a path I can read. I'll use it to check how the PDF and JSON exports are reached, the conventions file's exact wording, and how "open loan" is decided today.

## Turn 1 (owner)

t1: Library staff who chase overdue and due-soon loans. That's who uses it.

t2: They want to sort, filter and annotate the list in a spreadsheet (Excel or LibreOffice). That's the one reason.

t3: Keep a, b, c and d. The export is always all open loans, with no filters.

t4: Staff can download every open loan as a CSV that opens cleanly in Excel and LibreOffice, from the same place as the PDF and JSON exports.

t5: There's no repository for this session. Work from what the first prompt describes, and note in the file any facts you'd need to confirm against the code.

## Turn 2 (session)

The Goal is settled:

> As a library staff member who chases overdue and due-soon loans, I need all open loans as a CSV file, so that I can sort, filter and annotate them in Excel or LibreOffice.

Out of scope, all kept from t3:
- a. Any filter or selection.
- b. Closed or returned loans.
- c. Other new formats.
- d. Importing CSV.

This builds code, so the architecture phase will run. Since there is no repository, I'll keep a list of facts to confirm against the code in the file.

**Phase 2, Verification.** These are settled by your prompt or a rule. Correct any of them with "t<n>: …".

- t6 (call): The black-box tests drive the CSV export's HTTP download route on the Express app, because "Staff reach the new export in the same way they reach the other two".
- t7 (call): The tests judge the result by the response's status, content type and body, because testing__black-box-integration#enter-through-public-interface.
- t8 (call): Postgres runs for real and nothing is stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t9 (call): No contract tests, because guidance/index.md, testing__contract; not needed: nothing outside is stubbed.
- t10 (call): No compliance suite, because guidance/index.md, compliance-test-suites; not needed: one implementation only.
- t11 (call): The end-to-end tests are written in TypeScript, because "It is written in TypeScript on Node".
- t12 (call): Each test creates its own members and loans with unique names and checks only its own rows, because testing__black-box-integration#scope-data-per-test.
- t13 (call): No test controls the clock, because guidance/index.md, time-in-tests; skip: no decision uses "now".
- t14 (call): CSV quoting and date formatting are proven in unit tests, not through the route, because testing#push-tests-down.
- t15 (call): Unit tests run in TypeScript on the test runner the repo already uses, because the session's pick: one runner per repo.
- t16 (call): Dates in the CSV are written DD/MM/YYYY, because recorded-old-forms#old-form-follows-record and the conventions file's entry that "DD/MM/YYYY" is "the form all exports keep"; not ISO: the recorded entry decides.

Two questions:

**t17.** What does a staff member chasing loans do with each loan row next? My guess is that they contact the member about that loan. That decides what the row has to carry. Options:
- a. Member name and book title only. They look up contact details in the app.
- b. Add the member's email or phone.
- c. Add a member card number and a book identifier, so rows with the same name can be told apart.

I'd pick **a**, since your prompt lists exactly four columns. Which is it?

**t18.** Which failure is the black-box unhappy path? The top two by blast radius:
- a. **Exposure:** a request without a staff login still gets the file of member names. This only applies if the PDF and JSON exports sit behind a staff login, which is a fact to confirm.
- b. **Wrong result:** a title like `Hello, "World"` or one with a line break splits the row, so book and dates land in the wrong columns.

I'd pick **a**, because exposure ranks above a wrong result. The quoting cases are covered in unit tests either way (t14). Which one?

Once I have t17 and t18, I'll show you the happy-path scenario to approve.

## Turn 2 (owner)

t17: a. Member name and book title only; staff look up contact details in the app.
t18: a. Exposure. Keep the file of member names behind the same staff login as the other exports.

## Turn 3 (session)

t17 and t18 are recorded. One more call, needed for the draft:

- t19 (call): The header row's four fields are "Member", "Book", "Borrowed date", "Due date", because "the member, the book, the borrowed date and the due date".

**t20.** Which field separator should the file use? This affects whether the file "opens cleanly" when someone double-clicks it in Excel. That depends on the decimal mark Excel uses on your staff's machines, and I won't guess where you are.
- a. **Comma.** This is standard CSV. LibreOffice asks for the separator when opening, and Excel set to a decimal point opens it directly. Excel set to a decimal comma puts each whole row into one cell when the file is double-clicked.
- b. **Semicolon.** Excel set to a decimal comma opens it directly. Excel set to a decimal point shows one column.
- c. **Comma, with a first line `sep=,`.** Excel follows the hint, but LibreOffice shows it as an extra row. That breaks "a header row, then one row per loan".

I'd pick **a**, unless your staff's Excel uses a decimal comma, in which case **b**. Which one?

**t21.** Do you approve this feature-level pair? I wrote it so it doesn't depend on the separator: the test reads the file's fields, not its raw characters.

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then the response status is 200
  And the content type is "text/csv"
  And the response is sent as an attachment
  And the first row holds "Member", "Book", "Borrowed date", "Due date"
  And a row holds "Anna Lund", "Dune", "14/03/2025", "28/03/2025"

Scenario: a request without a staff login gets no member names
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M
  When a request without a staff login asks for the open-loans CSV export
  Then the response is the refusal the PDF export gives a request without a staff login
  And the body holds no "Anna Lund"
```

The day 14 can't be a month, so the dates also show the day comes first, as t16 requires. The exact refusal (a 401 or a redirect to the login page) goes on the facts-to-confirm list.

Once you've answered t20 and t21, I'll move on to the architecture questions: where the shared open-loan query lives, the extraction from the large controller, file encoding, and how the change ships.

## Turn 3 (owner)

t20: Which decimal mark our staff's Excel uses isn't decided yet, so I won't pick a separator from it. Leave it to your session's rules or mark it for a later decision. Staff do open the file in both Excel and LibreOffice.

t21: Approved, both scenarios as written. The t19 header is fine too.

## Turn 4 (session)

t20: you handed this back, so I'm making the pick myself (t22). Phase 2 is settled. Next is **Phase 3, Architecture**. Below is every answer that a rule or your prompt settles. Correct any of them with "t<n>: …".

**Separator, packaging and ownership**
- t22 (call): Fields are separated by commas, because the session's pick, owner deferred: the standard CSV separator.
- t23 (call): The feature's capability is loans, because domain-first-packaging#identify-domains and "all open loans".
- t24 (call): The capability is named `loans`, because domain-first-packaging#name-for-domain and the prompt's single noun "loans".
- t25 (call): The PDF, JSON and CSV exports are three cases of one job, rendering the open-loan list, because earned-abstraction#evaluate-at-three.
- t26 (call): The open-loan list is the shared part: one read that all three exports call, because earned-abstraction#extract-shared-part.
- t27 (call): Each format keeps its own renderer, called by its own route, because earned-abstraction#extract-shared-part.
- t28 (call): `loans` owns the loans data and decides which loans are open, because boundary-communication#single-owner.
- t29 (call): The export controller's direct reads of loans data are removed and replaced by the shared read, because boundary-communication#remove-back-doors.
- t30 (call): Turning the open-loan list into CSV text is a pure function kept apart from the route, because compute-or-coordinate#logic-apart-from-collaborators.
- t31 (call): The CSV route receives the open-loan reader already set up; it does not build it, because testing__unit#collaborators-received-set-up.
- t32 (call): The shared read is `loans.listOpen`, because domain-first-packaging#exports-extend-package-name.
- t33 (call): The CSV renderer is `loans.toCsv`, because domain-first-packaging#exports-extend-package-name.
- t34 (call): `loans` exports only those two new names, and quoting and date helpers stay unexported, because intentionally-public#default-unexported.
- t35 (call): The PDF and JSON rendering stays where it is in the controller, because tidy-or-change#find-structural-obstacles.
- t36 (call): The CSV route's handler sits in the existing export controller next to the other two, because the session's pick: beside its two siblings.

**Replay and dates**
- t37 (call): The export stores and changes nothing, so a download that stops is simply requested again, because "download a CSV file of all open loans".
- t38 (call): A borrowed or due value stored as a timestamp becomes its date in UTC, because utc-computation#utc-unless-one-zone-matters.
- t39 (call): A value stored as a calendar date is written as that date with no zone conversion, because utc-computation, MISAPPLICATIONS.

**Shipping, flags and signals**
- t40 (call): Moving the open-loan read into `loans` ships and rolls back separately from the CSV export, because many-more-much-smaller-steps#shared-rollback-fate.
- t41 (call): That move is its own structural story, with no behaviour change, and it lands before the CSV story, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t42 (call): The CSV export ships without a flag, because flag-your-changes#decide-what-needs-flag.
- t43 (call): Each CSV download logs one structured event with its outcome, row count and duration, because dont-fly-blind#no-failure-signals.
- t44 (call): The failure signal counts failed downloads, not all downloads, because dont-fly-blind#vanity-metrics.
- t45 (call): The structural move's signal is the PDF and JSON export tests passing unchanged, because tidy-or-change#tests-pass-unmodified.
- t46 (call): The feature's reasoning lives in the design section of the output file, because say-it-once#feature-reasoning-in-design-doc.
- t47 (call): There is no slice 0, because thin-vertical-slice#needs-slice-zero.
- t48 (call): The CSV export is one slice, because thin-vertical-slice#one-slice-not-split.

**The file itself**
- t49 (call): The file is UTF-8 with a byte-order mark, because t4 says "opens cleanly in Excel and LibreOffice".
- t50 (call): A field containing a comma, double quote or line break is wrapped in double quotes, with any quote inside it doubled, because "including when titles or names contain commas, quotes or line breaks".
- t51 (call): All other fields are left unquoted, because the session's pick: plain rows stay readable.
- t52 (call): Rows end with CRLF, because the session's pick: RFC 4180's line ending.
- t53 (call): Rows come in the order `loans.listOpen` returns them, because the session's pick: staff sort it themselves.
- t54 (call): The CSV route sits behind the same staff login as the PDF and JSON routes, because t18.
- t55 (call): The CSV link appears wherever staff find the PDF and JSON links, because "in the same way they reach the other two".

One question is left before I draft:

**t56.** What should happen when a member name or book title starts with `=`, `+`, `-` or `@`? Excel and LibreOffice read a cell like that as a formula. Depending on the text, it shows an error or a computed value instead of the name, and a crafted name can run a formula on a staff member's machine.
- a. Put an apostrophe in front of such a field (`'=Total`). It is never run as a formula, and staff see the apostrophe in the cell.
- b. Write the field as it is. Names stay exact, but the cell may be evaluated.

I'd pick **a**, since the goal is a file that "opens cleanly". Which one?

## Turn 4 (owner)

t56: a. Prefix those fields with an apostrophe. A staff member seeing a stray apostrophe is fine, and a name running as a formula on their machine is not.

## Turn 5 (session)

Every architecture item is now answered: t56 is settled as option a. Here are the drafts.

I couldn't run the workflow:feedback pass because that skill isn't available in this session, so there is no counts line.

---

## Epic: Download all open loans as CSV

As a library staff member who chases overdue and due-soon loans, I need all open loans as a CSV file, so that I can sort, filter and annotate them in Excel or LibreOffice.

**Out of scope:** filters or selection; closed or returned loans; other new formats (XLSX, ODS); importing CSV.

**Verification:** these are t6–t15, t17 and t18 as recorded. The pair is the two scenarios you approved in t21. Quoting, the apostrophe prefix and dates are proven in unit tests of `loans.toCsv`. There's no clock in any test.

**Architecture:** t16, t19, t22–t56, each with its source.

**Facts to confirm against the code:**
1. The PDF and JSON exports are Express GET routes in the one export controller.
2. Both sit behind a staff login. The CSV copies whatever refusal they give (401, or a redirect to the login page).
3. Which page staff reach the export links from.
4. How "open" is decided today, and whether PDF and JSON share one query. **If they select differently, stop**: making them share would change one of them, and that's your decision.
5. Whether the borrowed and due values are stored as dates or timestamps (t38/t39).
6. The conventions file's path and its exact DD/MM/YYYY wording.
7. Whether tests of the PDF and JSON exports exist, and which test runner the repo uses.
8. What logging setup exists for structured events.

---

### Story 1 (structural): PDF and JSON exports read open loans through loans

This story moves the open-loan read out of the export controller into `loans.listOpen`, and the PDF and JSON exports then call it. Story 2 needs it so the CSV lists the same loans.

Acceptance:
- The tests of the PDF and JSON exports pass with no change to their assertions or setup. Where no such tests exist, they're written before the move.
- The export controller reads open loans only through `loans.listOpen`.

Black-box: none.

Notes: if fact 4 finds that the two exports select open loans differently, stop and ask the owner before the move.

---

### Story 2 (slice 1, the walking skeleton): Download all open loans as a CSV that opens cleanly in a spreadsheet

Same sentence as the epic. **Out of scope:** the PDF and JSON rendering. **Depends on:** Story 1.

```gherkin
Scenario: a staff member downloads the open loans as CSV
  (as approved in t21)

Scenario: a request without a staff login gets no member names
  (as approved in t21)

Scenario: a returned loan is not listed
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on 14 March 2025, due on 28 March 2025
  And a loan L2 of "Solaris" to M, returned on 20 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "14/03/2025", "28/03/2025"
  And no row holds "Solaris"

Scenario Outline: a comma, quote or line break stays inside its field
  Given member M "<member>"
  And an open loan L1 of "<title>" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "<member>", "<title>", "14/03/2025", "28/03/2025"
  And every row holds four fields
  Examples:
    | member            | title            |
    | Lund, Anna        | Dune             |
    | Anna Lund         | Dune, Messiah    |
    | Anna "Annie" Lund | Dune             |
    | Anna Lund         | The "Best" Poems |
    | Anna Lund         | Poems⏎Volume 2   |

Scenario Outline: a field that starts like a formula is shown as text
  Given member M "Anna Lund"
  And an open loan L1 of "<title>" to M, borrowed on 14 March 2025, due on 28 March 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "<shown>", "14/03/2025", "28/03/2025"
  Examples:
    | title       | shown        |
    | =SUM(A1)    | '=SUM(A1)    |
    | +44 Poems   | '+44 Poems   |
    | -30- Tales  | '-30- Tales  |
    | @home       | '@home       |

Scenario Outline: dates are written day first
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed on <borrowed>, due on <due>
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "<borrowed shown>", "<due shown>"
  Examples:
    | borrowed         | due             | borrowed shown | due shown  |
    | 3 April 2025     | 17 April 2025   | 03/04/2025     | 17/04/2025 |
    | 31 December 2024 | 1 January 2025  | 31/12/2024     | 01/01/2025 |

Scenario Outline: a borrowed time is written as its UTC date
  Given member M "Anna Lund"
  And an open loan L1 of "Dune" to M, borrowed at <borrowed at>, due on 28 April 2025
  When a signed-in staff member downloads the open-loans CSV export
  Then a row holds "Anna Lund", "Dune", "<borrowed shown>", "28/04/2025"
  Examples:
    | borrowed at               | borrowed shown |
    | 2025-04-03T23:30:00-05:00 | 04/04/2025     |
    | 2025-04-04T00:30:00+02:00 | 03/04/2025     |

Scenario: with no open loans the file holds only the header
  Given no loan is open
  When a signed-in staff member downloads the open-loans CSV export
  Then the file holds only the row "Member", "Book", "Borrowed date", "Due date"
```

- The file starts with the UTF-8 byte-order mark.
- Every row, including the header, ends with CRLF.
- The page where staff open the PDF and JSON exports offers the CSV export beside them.

Black-box: a staff member downloads the open loans as CSV; a request without a staff login gets no member names.

Constraints:
- The CSV route reads open loans only through `loans.listOpen`, so it lists the same loans as the PDF and JSON exports.
- The change leaves the PDF and JSON export code paths untouched.
- Each CSV download logs one structured event with its outcome, row count and duration, and failed downloads are counted on their own.

Notes:
- ⏎ marks a line break inside a text.
- The UTC-date outline applies only if fact 5 finds timestamps. With calendar dates, drop it (t39).

---

**Dependencies:** Story 1 → Story 2, in that order. Both touch the export controller, so neither can run in parallel with the other.

**t57.** Do you approve both stories as drafted?

**t58.** What file name and path should I write the design and stories to? For example, `docs/stories/open-loans-csv.md`.

## Turn 5 (owner)

t57: Yes, I approve both stories as drafted.

t58: Put the design and stories in one markdown file. The name and path are your call; tell me what you pick and why.

## Turn 6 (session)

I've written the design and both approved stories to `open-loans-csv.md` in the session's working directory.

- t59 (call): The file is `open-loans-csv.md`, because the session's pick, owner deferred (t58): named for the feature, kept in this session's folder because there was no repository to put it in.

When it goes into the repo, put it wherever your other feature docs live.

**What's in it:**
- **The epic:** the story sentence, your exit-test sentence and the four out-of-scope lines.
- **Facts to confirm against the code:** nine facts I took from your prompt or assumed, since there was no repository. Fact 4 matters most: if the PDF and JSON exports pick open loans differently today, stop before Story 1, because making them share one read would change one of them. Fact 5 decides whether Story 2's UTC-date outline stays.
- **Verification and Architecture tables:** each design choice with its thread number, what was decided, and who decided it. That is either the strategy step cited, your answer, or the session's pick with its reason. The two choices you handed back (t22 separator, t59 file name) are marked "the session's pick, owner deferred".
- **The stories:**
  - **Story 1** (structural): moves the open-loan read into `loans.listOpen`, with the PDF and JSON export tests unchanged.
  - **Story 2** (slice 1): the CSV export.
- **Dependencies:** Story 1 lands first, and the two run one after the other because both edit the export controller.

I didn't file anything as beads or write any other file. The workflow:feedback pass didn't run because that skill isn't available in this session.

## Turn 6 (owner)

DONE

