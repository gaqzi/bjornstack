# Session S02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before I write the design, I need answers on the points below. Your prompt and the project guidance settle the rest, and I'll record those as calls in the design file.

**What it's for and how it runs**

1. **Who reads the feeds, and how do they get them?** For example, a feed reader pulling the output folder from a static web server, or a reader on the same machine opening the files directly. This decides how the `prev-archive` links are written. They can be relative (`initial-archive.xml`) or absolute (`https://host/path/...`). If absolute, I need to know where the base URL comes from.
2. **What starts refresh and prune?**
   - (a) CLI subcommands (`refresh`, `prune`) that you or cron run
   - (b) buttons on the web page
   - (c) a timer inside the service
   - some mix of these
3. **Where does the service run, and who can reach the page?** I'm assuming localhost only, with no login, and the Fastmail API token read from an environment variable. Tell me if any of that is wrong.

**What goes in the feeds**

4. **What should each Atom entry contain?**
   - (a) subject, sender, the short preview Fastmail provides and a link to the message in Fastmail's web app
   - (b) the full body (HTML or text)

   (b) means cleaning up the HTML and makes the files much bigger.
5. **What counts as a "new email" for refresh?**
   - (a) any email that arrived in the folder since the last check, read or unread
   - (b) only new emails that are still unread

   Also, should an older email that gets moved into a selected folder count as new?
6. **What happens when you uncheck a folder?**
   - (a) refresh stops and the existing files are kept
   - (b) the folder's output directory is deleted

   If you check it again later, should it start fresh with a new `initial-archive.xml` of all unread, or carry on from where it stopped?
7. **What should a folder's output directory be named after?**
   - (a) the mailbox name path, such as `Lists/golang`. It's readable, but renaming the mailbox in Fastmail starts a new directory.
   - (b) the mailbox's stable ID. It survives renames but is unreadable.
   - (c) the name, with the ID stored so that a rename moves the directory.

**Prune and weeks.** "Older than 1 week" and "feed.xml always points to the current week" can mean different things.

8. **Which prune rule do you mean?**
   - (A) **Calendar weeks:** `feed.xml` holds only entries from the current ISO week. Prune moves each earlier week's entries into a file named for *that* week, such as `archive-2026w47.xml`, one file per week, chained oldest to newest.
   - (B) **Rolling 7 days:** prune moves entries older than 7 days into one file named for the week in which prune *ran*.

   I'd recommend (A). Under (B), running prune twice in the same week either overwrites the first archive or needs a different name for the second.

   Separately, what should decide an entry's age: the time the email was received, or the time it was added to the feed?
9. **Which clock should decide when a week starts?** The Monday 00:00 that starts a week can be in UTC, or in your own time zone. If it's yours, which zone? You read these feeds, so your zone may be the one that matters. UTC is the default otherwise.

**Names.** A package's name says which area of the system it is responsible for.

10. **Which names should the packages have?** I'm proposing these:
    - `fastmail`: wraps JMAP and turns Fastmail's data into our own mailbox and message types.
    - `feed`: Atom documents, the archive chain and week bucketing.
    - The package that records which mailboxes are checked and where each one's refresh left off. Options are:
      - `subscription`: "you subscribe to a mailbox"
      - `selection`: just the checkbox state
      - `watch`: the folders being watched
    - The append-only log of what happened (folder selected, email captured, entries archived), which the feed files are rebuilt from. Options are:
      - `journal`
      - `ledger`

    Should `feed` stay as one package, or should the archive chain be split out into its own `archive` package?
11. **Which Playwright should the tests use?**
    - (a) TypeScript `@playwright/test`. It's the main version, but it needs Node in the repository.
    - (b) `playwright-go`. It keeps the whole repository in Go.

## Answer 1 (owner)

t1: A feed reader pulls the output folder from a static web server. Use relative `prev-archive` links so no base URL is needed.
t2: (a) CLI subcommands `refresh` and `prune`, run by me or cron. Also add a "Refresh now" button on the page that calls the same code.
t3: That's correct: localhost only, no login, token in an env var (`FASTMAIL_API_TOKEN`).
t4: (a) Subject, sender, preview and a link to the message in Fastmail's web app. No full body.
t5: (b) Only new emails that are still unread. Yes, an older unread email moved into a selected folder counts as new.
t6: (a) Stop refreshing and keep the files. If I check it again, carry on from where it stopped. Don't take a new initial archive.
t7: (c) Use the name path, store the ID, and move the directory on rename.
t8: (A) Calendar weeks. An entry's age is the time the email was received.
t9: Not decided yet. Leave the zone to the session's rules or a later decision.
t10: Use `fastmail`, `feed`, `subscription` and `journal`. Split the archive chain into its own `archive` package.
t11: (b) `playwright-go`, so the repository stays all Go.

Put the design and stories in one markdown file, please.

## Turn 2 (session)

One more question before I write the file. Two of your answers lead to a case neither of them covers.

Under t5, an older unread email that's moved into a folder counts as new. Under t6, re-checking a folder picks up the unread emails that arrived while it was unchecked. In both cases, refresh can find an email whose received date falls in a week that prune has already archived. RFC 5005 says archive documents should not change, and feed readers don't re-fetch them. If prune adds the email to that old archive file, your reader will never see it.

**Q12. Where should a late email go?**

- **(a) Recommended:** keep it in `feed.xml` until the next prune. Then file it under the week it reached the feed instead of an already-closed week. The entry still shows its real received time. Age is still decided by received time in every other case.
- **(b)** Add it to the old archive file anyway, accepting that readers that already fetched that file will miss it.

## Answer 2 (owner)

Q12: (a). Keep it in `feed.xml` until the next prune, then file it under the week it reached the feed, with its real received time on the entry. Never change a closed archive.

## Turn 3 (session)

I've written the design and the stories to one file: `fastmail-atom-feeds.md`. Each design choice (D1–D14) says what was decided and whether you decided it (t1–t11, Q12) or a strategy step did, cited as `<strategy>#<step id>`. Nothing has been built yet.

These calls change how the system behaves, so you may want to check them:

- **Weeks use UTC** (D9). You left the time zone open, and the guidance says to use UTC unless one person's clock decides the week. To switch to your zone later, the week function takes the zone as an input.
- **Feeds are rebuilt from a journal** (D3). Every save, refresh and prune adds one line to an append-only file in a state directory kept apart from the published output folder. The feed files are rebuilt from that file. If a run stops halfway, the next command finishes the job, and each email is only ever added once. I followed the project's default for small tools here.
- **How refresh finds new emails** (D4). Refresh looks for unread emails that haven't been added before, rather than asking JMAP what changed since last time. Asking JMAP would miss older emails moved into a folder, which you said should count.
- **How your Q12 rule decides an entry's week** (D10). Each folder has a newest archived week. An email received in that week or earlier is filed under the week it reached the feed. When a folder is first selected, that limit is the week before the selection. So no closed archive is ever changed.
- **Your "E2E" tests are black-box integration tests** (D12). In the guidance's terms, end-to-end means nothing is stubbed. Since your tests stub Fastmail, the guidance calls them black-box integration tests. I also added contract tests that check the saved Fastmail responses still contain the fields the code relies on, so a change on Fastmail's side shows up in one place.
- **The stories:** a slice 0 for the new service and browser test setup, then slices 1–8. I split selection into three stories (see the mailbox tree, save a choice, get the initial feeds) because as one story it would be about 900 changed lines, too big to review.

Three things are still open:

1. **The `mirror` package name.** It holds the code that runs save, refresh and prune. I named it without asking you; rename it if you'd like.
2. **Fastmail responses with some bad records.** If Fastmail returns some invalid records, the whole response is rejected and nothing is saved. That's the guidance's default, but it says I should have asked whether you'd rather keep the valid records. If you would, only D5 and the checking part of slice 1 change.
3. **The Fastmail web link** (`https://app.fastmail.com/mail/<mailboxId>/<emailId>`) is my guess. Slice 3 includes checking it once by hand against the Fastmail web app.

## Answer 3 (owner)

1: `mirror` is fine, keep it.
2: Keep the valid records and drop the invalid ones. Log each dropped record with its ID and the reason.
3: Fine as a guess. Check it by hand in slice 3 as planned.

On D9, the time zone isn't decided yet, so UTC per the guidance is fine for now.

DONE

## Turn 4 (session)

I've updated `fastmail-atom-feeds.md`, and every design choice in it is now settled:

- **The `mirror` package name:** D1 now records that you accepted it.
- **Bad records from Fastmail** (D5): the valid records are kept and the invalid ones are dropped. Each dropped record is logged to stderr with its ID and every field it breaks, for example `fastmail: dropped email "M123": receivedAt "yesterday", want RFC 3339`. If a record has no ID, the log gives its position in the response instead.
- **Effects of dropping a record** (D5):
  - A mailbox whose parent was dropped is dropped too.
  - A loop of mailboxes that are each other's parents drops every mailbox in the loop.
  - A dropped email is never stored, so each refresh sees it again and logs it again.
  - The run carries on with the kept records.
- **Story criteria:**
  - Slice 1 now has unit tests for dropped mailboxes: an empty name, a missing parent, a child of a dropped mailbox, and a parent loop.
  - Slice 3 has a test where one bad email among three leaves two in `initial-archive.xml` and logs the third.
- **The Fastmail web link:** this is still the guess, checked by hand in slice 3.
- **Time zone** (D9): it records that you confirmed UTC for now.

The stories are ready to build in order, starting with slice 0.

## Answer 4 (owner)

DONE
