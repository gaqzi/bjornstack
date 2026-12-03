# Session P03

The first prompt is the p3-csv-export spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I'm in the Goal phase. The working directory `/private/var/folders/gb/6xlb_vyj6wndrhf67pm4nwmc0000gn/T/story-eval.Hhr2gq` has no repository I can read, so I can't see the controller, the router or the conventions file yet. I've read the project's strategy index, and I'll use it when we get to the design choices.

**Draft story sentence**

> As a library staff member, I need to download all open loans as a CSV file, so that <outcome>.

Your request says what staff get, but not why they want it. Your item 3, "opens correctly in a spreadsheet program", hints at the reason, but I'd rather hear it from you than guess.

**Proposed out of scope** (strike or keep any line):
- Returned or closed loans, and any filter or selection within the open loans.
- Choosing columns or their order when downloading.
- Scheduled, emailed or otherwise pushed exports. Staff download the file themselves.
- Reading a CSV back into the app.

Your items 2–7 (the header row, escaping, matching the PDF/JSON loan set, clear dates, leaving the old exports unchanged, the same access path) are checks on this one capability. They'll go in the acceptance criteria, not into separate features.

**Questions**

- **t1:** Why do staff want the open loans as a CSV? I need one reason. Some options: (a) to sort and filter the list in a spreadsheet, for example to chase overdue loans; (b) to pass it to someone or some system outside the app; (c) something else. I'd pick (a) because of your item 3. If two reasons both matter, tell me, and the second one becomes its own feature.
- **t2:** In one sentence, what will be true after this ships that isn't true today?
- **t3:** Where is the library app's repository? I need to read the controller with the PDF/JSON exports, the router and the conventions file before the design questions. Several of your items, such as the access path and which loans count as "open", should be answered by the code, not by you.

## Turn 1 (owner)

t1: (a) — staff want to sort and filter the open loans in a spreadsheet (Excel or LibreOffice), e.g. to chase overdue ones. That's the one reason.
t2: Staff can get every open loan (about 3,000) into a spreadsheet themselves, instead of retyping from the PDF.
t3: I don't have a repository to give you in this session; work from what the first prompt says about the code. Out of scope list is fine as written; keep all four lines (no filters, all open loans every time).

## Turn 2 (session)

The goal is settled. The architecture phase will run, because this changes code. Before design, we need to settle how we'll know the feature works.

**Goal (from t1 and t2)**

> As a library staff member, I need to download all open loans as a CSV file, so that I can sort and filter them in a spreadsheet, for example to chase overdue ones.

When this ships, staff can get every open loan (about 3,000) into a spreadsheet themselves instead of retyping from the PDF. All four out-of-scope lines stay.

**Decisions settled by your request or a rule** (reply "t<n>: …" to change any of them)

- t4 (call): Each date is written as DD/MM/YYYY, because recorded-old-forms#old-form-follows-record; not ISO: the conventions entry says otherwise.
- t5 (call): Staff download the CSV from the same HTTP route as the PDF and JSON exports, choosing CSV the way they choose PDF or JSON, because "Staff reach the new export in the same way they reach the other two".
- t6 (call): The Member column shows the member's name and the Book column the book's title, because "Some book titles and member names contain commas".
- t7 (call): The header row is `Member,Book,Borrowed date,Due date`, because "member, the book, the borrowed date and the due date".
- t8 (call): A field is put in double quotes when it holds a comma, a quote or a line break, and each quote inside it is doubled, because "including when titles or names contain commas, quotes or line breaks".
- t9 (call): The file is UTF-8 with a byte-order mark at the start, because "The file opens correctly in a spreadsheet program"; not plain UTF-8: Excel garbles non-ASCII names.
- t10 (call): Each row ends with CRLF, because the session's pick: the CSV standard's line ending.
- t11 (call): Rows come in the same order as the JSON export, because the session's pick: staff re-sort it anyway.
- t12 (call): The tests that call the endpoint run against the real app and the real Postgres, with nothing stubbed, because testing__black-box-integration#real-inside-stub-outside.
- t13 (call): Those tests are written in TypeScript, because "It is written in TypeScript on Node".
- t14 (call): Unit tests are written in TypeScript with the repo's existing test runner, because the session's pick: no second test runner.
- t15 (call): Quoting and date formatting are tested in unit tests, not through the endpoint, because testing#push-tests-down.
- t16 (call): The export gets one success test and one failure test through the endpoint, because testing__black-box-integration#one-happy-one-unhappy.
- t17 (call): Each endpoint test checks only the rows for loans it created itself, because testing__black-box-integration#scope-data-per-test.
- t18 (call): No contract tests, because the testing__contract index entry's skip: there is no outside system.

**Draft success scenario** (rests on t4–t9)

```gherkin
Scenario: a staff member downloads the open loans as CSV
  Given member M "Ada Okafor"
  And book B "Notes from Underground"
  And loan L of B to M, borrowed 14/03/2026, due 28/03/2026, not returned
  When a staff member downloads the open-loans export as CSV
  Then the file's first row is Member,Book,Borrowed date,Due date
  And the file has the row Ada Okafor,Notes from Underground,14/03/2026,28/03/2026
```

The days are above 12, so a day/month mix-up would show up in the test.

**Questions**

- **t19:** Today, do staff have to sign in to download the PDF or JSON export? (a) yes, through the app's sign-in; (b) no, it's reachable by anyone on the network. I'd pick (a).
- **t20:** Which failure should the failure test cover? These are the top two by harm:
  - (a) **Data exposed** (this option assumes (a) on t19): a request with no staff sign-in gets no loan data. If this fails, member names leak.
  - (b) **Wrong result:** a loan whose title has a comma, a quote and a line break still comes out as one row with the title intact. If this fails, columns shift in the spreadsheet.

  I'd pick (a) if staff sign in, and (b) if they don't.
- **t21:** What does a staff member do next with each loan row? I'd guess they contact the member about an overdue loan. Is the member's name enough to do that (they look the member up in the app), or does each row also need a member identifier, such as a card number? I'd pick "the name is enough", because your request lists four columns.
- **t22:** When staff open the file in Excel or LibreOffice, does `14/03/2026` come in as a date they can sort by? (a) yes, their spreadsheet settings read the day first; (b) no, or some staff use month-first settings. I'd pick (a). If it's (b), sorting by due date won't work even though t4 keeps the convention.
- **t23:** Do you approve the success scenario above as the feature's definition of done, or what would you change?

## Turn 2 (owner)

t19: (a) yes, staff sign in through the app's sign-in to get the PDF or JSON export.
t20: (a) a request with no staff sign-in gets no loan data.
t21: The name is enough. Staff look the member up in the app, so keep the four columns.
t22: Staff open the file in Excel and LibreOffice, but their spreadsheets' locale or date settings are not decided yet. Leave that to the session's rules or a later decision.
t23: Approved as written.

## Turn 3 (session)

The architecture phase runs, because this feature changes code. I've read the strategies that bear on it. These are the design decisions the request or a rule settles; reply "t<n>: …" to rework any of them.

**Decided by a rule or your words**

- t24 (call): t22 is handed back, so the CSV keeps DD/MM/YYYY whatever staff's spreadsheet settings are, because recorded-old-forms#old-form-follows-record.
- t25 (call): The system owns two capabilities, loans and export, because domain-first-packaging#identify-domains.
- t26 (call): The loans capability keeps the noun "loans", because "a CSV file of all open loans".
- t27 (call): The export capability keeps the noun "export", because "two exports of open loans".
- t28 (call): The loans capability alone decides which loans are open, and every export reads them from it, because boundary-communication#single-owner.
- t29 (call): The open-loans query moves out of the controller into loans as `loans.listOpen`, because boundary-communication#remove-back-doors.
- t30 (call): What the three exports share is only the open-loans list, and each format is rendered on its own, because earned-abstraction#evaluate-at-three.
- t31 (call): The CSV renderer turns open loans into file text and calls nothing, while the route only fetches and sends, because compute-or-coordinate#logic-apart-from-collaborators.
- t32 (call): The route calls both loans and export, and export never imports loans, because domain-first-packaging#no-sibling-domain-imports.
- t33 (call): The export capability's one public name is `renderOpenLoansCsv`, because domain-first-packaging#exports-extend-package-name.
- t34 (call): Quoting and date formatting stay unexported inside export, because intentionally-public#default-unexported.
- t35 (call): Moving the query lands as its own structural change before the CSV, because many-more-much-smaller-steps#mixed-structural-behavioral.
- t36 (call): The CSV lands as one change that can be reverted without touching the PDF or JSON exports, because many-more-much-smaller-steps#shared-rollback-fate.
- t37 (call): No feature flag, because flag-your-changes#decide-what-needs-flag.
- t38 (call): A download that stops part way changes nothing, and staff just download again, because "Staff want to download a CSV file".
- t39 (call): If the borrowed date is stored as a timestamp, its date is taken in UTC, because utc-computation#utc-unless-one-zone-matters.
- t40 (call): The CSV adds no failure type of its own, and a missing sign-in or a database error goes the way it does for the PDF and JSON exports, because failure-identity#give-failure-identity.
- t41 (call): Each CSV download logs one event with its outcome and row count, because dont-fly-blind#no-failure-signals; not a download count: that's a vanity metric.
- t42 (call): The feature's reasoning is kept in the design section of the story file, because say-it-once#feature-reasoning-in-design-doc.
- t43 (call): No slice 0 for new infrastructure, because thin-vertical-slice#needs-slice-zero.
- t44 (call): The CSV is one slice, because thin-vertical-slice#one-slice-not-split.
- t45 (call): The whole file is built in memory before it is sent, because "about 3,000" (t2).

That gives two stories: a structural one that moves the open-loans query with no change in behaviour, then the CSV download.

**Questions**

- **t46:** Do the PDF and JSON exports have automated tests that pin their output today? (a) yes; (b) no, or you're not sure. If (b), the structural story first adds tests that capture today's PDF text and JSON body, and only then moves the query. That's how your item 6 ("keep behaving exactly as they do now") gets proven. I'd pick (b) unless you know they're covered.
- **t47:** A spreadsheet treats a cell that starts with `=`, `+`, `-` or `@` as a formula. A title like "-30-" would be mangled, and a name typed in on purpose could run a formula. What should the CSV do with such a field?
  - (a) Write it as is.
  - (b) Put a `'` in front so it stays text. Some programs show the apostrophe.
  - (c) Put a space in front.

  I'd pick (b). It matters most if members can enter their own names; if they can, tell me.
- **t48:** What should the markdown file be called? I'd pick `open-loans-csv-export.md` in the working directory.

## Turn 3 (owner)

t46: (b), I'm not sure they're covered, so add the tests that pin today's PDF and JSON output first.

t47: (b), put a `'` in front. Members don't enter their own names; staff type them in.

t48: Your call, tell me what you pick and why. Just keep it to one markdown file.

## Turn 4 (session)

I've written the design and both stories to `open-loans-csv-export.md` in the working directory. Please review the stories before you treat them as final; you're the one who'll spot what the session missed.

Three more decisions came up while drafting:

- t49 (call): The design and stories are in one file, `open-loans-csv-export.md`, because the session's pick, owner deferred (t48): the name says what the feature is.
- t50 (call): The download is named `open-loans.csv`, because the session's pick: it says what the file holds.
- t51 (call): The response's content type is `text/csv; charset=utf-8`, because the session's pick: the standard CSV type.

**What's in the file**
- **Epic:** your goal sentence and the four out-of-scope lines. Then how the feature is verified, with your approved success scenario and the failure scenario from t20 (a request with no sign-in gets no loan data). Then the design. Each decision is a table row that names who decided it: a strategy step such as `recorded-old-forms#old-form-follows-record`, your answer (t20, t21, t46, t47), your words from the request, or the session's pick with its reason.
- **Story 1, Keep the open-loans list in one place for every export:** a structural change. It first adds tests that pin today's PDF text and JSON body, then moves the open-loans query out of the controller into `loans.listOpen`. Those tests must pass unchanged after the move.
- **Story 2, Download open loans as a CSV to work on in a spreadsheet:** the first usable slice, and it depends on story 1. It holds your approved success scenario, a returned loan being left out, and the no-sign-in refusal. Two tables cover quoting with the `'` guard for leading `=`, `+`, `-`, `@`, and dates written DD/MM/YYYY. A checklist covers the file details (byte-order mark, CRLF, file name, row order, a log event per download). The rule that all three exports read the same `loans.listOpen` is listed for a reviewer to check, because no single test proves it.

**Not checked against code**
- **Route:** I couldn't confirm the actual route or how it picks PDF or JSON. The stories only say "the same route as the PDF and JSON exports".
- **Sign-in refusal:** I don't know what that route returns without a sign-in. The failure scenario expects whatever the PDF export returns today.
- **Borrowed date:** I don't know if it's stored as a date or a timestamp. A reviewer-checked rule covers the timestamp case (dates are taken in UTC).

The implementer settles these by reading the controller.

**Also not done**
- I couldn't load the workflow:feedback skill because no tool for it was available, so there's no feedback counts line.
- Two cells in the quoting table are messy. The `"=A, \"B\""` row has backslash-escaped quotes inside a quoted cell, and one `Notes from Underground` cell is missing a space before its `|`. Tell me if you want them cleaned up.

**Question**
- **t52:** Do you approve the two stories as written, or what would you change?

## Turn 4 (owner)

t52: Approved as written. Yes, please clean up the two messy cells in the quoting table. Otherwise the stories are final.

## Turn 5 (session)

I fixed both cells in the quoting table in `open-loans-csv-export.md`:

- **The formula-plus-comma row** used to have backslash-escaped quotes inside a quoted cell. Its title is now `"=A, B"` and the file should contain `Ada Okafor,"'=A, B"`. It still checks both rules on one field: the `'` goes in front, then the field is quoted because of the comma. The case of a quote inside a title is still covered by the `"The "Real" Story"` row.
- **The `Notes from Underground` cell** now has its missing space before the `|`.

Nothing else changed. With t52 approved, the epic and both stories are final, and the file is ready to hand to whoever implements them. Story 1 (pin today's PDF and JSON output, then move the open-loans query) has to land before Story 2 (the CSV download).

## Turn 5 (owner)

DONE

