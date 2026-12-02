Provisional: agent-drafted, not owner-approved

---

We run a library app for our staff. It is written in TypeScript on Node, with Express and Postgres, and it is deployed as one container. Staff want to download a CSV file of all open loans. Each row shows the member, the book, the borrowed date and the due date.

What exists today:

- The app already has two exports of open loans, one as PDF and one as JSON.
- The code for both sits in one large controller, next to the code that handles HTTP requests.
- The repository has a written conventions file. It says the old date format "DD/MM/YYYY" is the form all exports keep.
- Newer code elsewhere in the app uses ISO dates.
- Some book titles and member names contain commas, quotes and line breaks.

What I want:

1. Staff can download a CSV of all open loans.
2. The file has a header row, then one row per loan with member, book, borrowed date and due date.
3. The file opens correctly in a spreadsheet program, including when titles or names contain commas, quotes or line breaks.
4. The CSV lists the same loans as the PDF and JSON exports do.
5. Dates in the file are clear to staff reading it.
6. The existing PDF and JSON exports keep behaving exactly as they do now.
7. Staff reach the new export in the same way they reach the other two.
