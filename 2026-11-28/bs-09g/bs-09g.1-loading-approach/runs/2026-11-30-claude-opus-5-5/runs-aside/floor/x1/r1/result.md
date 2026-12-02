I found 15 choices. I decided 13 myself and need your answer on 2. Your answer that replaying must never redo work shaped most of my decisions. It's why the files are always written and updated in a fixed order, why everything is matched against IDs it has already handled, and why the cron jobs and the buttons can't run at the same time.

The two questions for you:
- **Choice 5:** should refresh add only unread new mail, or all new mail?
- **Choice 6:** what should happen when you uncheck a mailbox and later check it again?

One more thing to check: in Choice 14 I picked Playwright's Go library so the test suite is written only in Go. It still runs Playwright's own Node driver behind the scenes, which it downloads itself. If you want nothing JavaScript-based at all, swap it for chromedp.

```
CHOICE 1: Process shape
VERDICT: CALL
DECISION: One Go program with three subcommands: `serve` (the web page plus Refresh and Prune buttons), `refresh` and `prune`. The buttons and the subcommands run the same code.
CITES: none
WHY: You asked for both cron subcommands and buttons. Sharing one code path means a cron run and a button press always behave the same.
```

```
CHOICE 2: Where the data lives and which copy is the truth
VERDICT: CALL
DECISION: The Atom files in the output folder hold the feed entries; refresh and prune read them back and rewrite them. Everything else goes in a JSON state file in a separate state folder: the ticked mailboxes keyed by mailbox ID, whether each mailbox has had its first full fetch, the email IDs already handled, and each mailbox's folder path. When an entry is added to feed.xml, the time is stored on the entry itself under its own namespace. Every file is written to a temp file and then renamed into place. Feed files are written before the state file, so after a crash the rerun finds the entries already in the feeds and skips them.
CITES: none
WHY: Replay safety is your key requirement. Keeping the state file out of the output folder means it never gets uploaded to the webserver.
```

```
CHOICE 3: Running at the same time
VERDICT: CALL
DECISION: An exclusive lock file in the state folder, taken by every operation that changes anything: save, refresh, prune. Either side waits, with a timeout, if the other holds the lock.
CITES: none
WHY: Cron jobs and buttons can fire at the same moment. Two runs rewriting feed.xml at once would lose entries or add them twice.
```

```
CHOICE 4: JMAP client
VERDICT: CALL
DECISION: A small hand-written JMAP client using Go's standard HTTP library. It needs four calls: Mailbox/get, Email/query, Email/get and fetching the session. It reads the session URL and API token from config, so the tests can point it at a fake server.
CITES: none
WHY: Only four calls are needed, and a client we write ourselves makes the fake server simple to keep accurate.
```

```
CHOICE 5: Which mail refresh adds
VERDICT: ASK
DECISION: The first save fetches all unread mail. For later refreshes, which mail counts as new? (a) Only mail that is still unread when refresh runs; anything you already read on your phone is skipped. (b) All mail that has arrived since the last check, read or not. (c) Only unread mail, plus new mail you read before refresh ran.
CITES: none
WHY: This is about what you want to see in your feed reader, and it decides which filter the mail query uses. Only you can settle it.
```

```
CHOICE 6: Unchecking and re-checking a mailbox
VERDICT: ASK
DECISION: When you uncheck a mailbox, its files stay where they are and refresh stops checking it. If you check it again later: (a) carry on from where it stopped and catch up on whatever arrived in between, never repeating the first full fetch; (b) skip the gap and only pick up mail that arrives after you re-check; (c) unchecking deletes its files and state, so re-checking starts over with a new first fetch.
CITES: none
WHY: You said a second save must never repeat the first full fetch, but the gap in between is a product decision. Option (a) could bring in a lot of older mail at once.
```

```
CHOICE 7: How new mail is detected
VERDICT: CALL
DECISION: For each ticked mailbox, query its email IDs newest first, using the filter from Choice 5, and compare them with the set of IDs already handled. Only IDs never seen before are fetched and added.
CITES: none
WHY: Comparing IDs handles reruns and mail moved into a folder late, which a filter on received time would miss. It also avoids the "can't calculate changes" error that JMAP's Email/changes call can return.
```

```
CHOICE 8: Output folder layout
VERDICT: CALL
DECISION: One folder per ticked mailbox, nested to match the mailbox tree, each holding its own feed.xml, initial-archive.xml and weekly archive files. Folder names are made filesystem-safe from the mailbox names. Each path is saved against the mailbox ID when the folder is created, so renaming a mailbox in Fastmail doesn't change the URLs your feed reader uses.
CITES: none
WHY: The spec says to mirror the mailbox tree. Saving the paths by ID keeps feed URLs from changing.
```

```
CHOICE 9: Entry identity
VERDICT: CALL
DECISION: Each entry's ID is a fixed URN built from the account ID and the JMAP email ID. The entry's date is the time the email was received.
CITES: none
WHY: Fastmail email IDs don't change, so feed readers never see duplicates, and the same IDs are what reruns are checked against.
```

```
CHOICE 10: Entry content and link
VERDICT: CALL
DECISION: The entry body is the email's HTML, falling back to plain text if there is none. The main link opens the message in Fastmail. That link comes from a configurable URL template with a default value; I'll check the exact Fastmail URL format while building.
CITES: none
WHY: You confirmed this, including that the link should open the original in Fastmail so you can get at attachments.
```

```
CHOICE 11: How prune files entries and links the archives
VERDICT: CALL
DECISION: An entry leaves feed.xml once it has been there more than 7 days, measured from when it was added. It goes into archive-<ISO year>w<ISO week>.xml for the week it was received. If that week's file already exists, the entry is added to it. If not, a new file is made: its prev-archive link takes over feed.xml's current one, and feed.xml's prev-archive then points to the new file. The archive chain is therefore in the order files were created, as the spec describes.
CITES: none
WHY: This is your rule exactly: leave feed.xml by time added, file by time received. It also means no entry can end up in no file.
```

```
CHOICE 12: Time zone for ISO weeks
VERDICT: CALL
DECISION: UTC.
CITES: none
WHY: Archive file names then don't depend on the machine's time zone or daylight saving. Being an hour off at the week boundary doesn't matter for an archive.
```

```
CHOICE 13: Web page
VERDICT: CALL
DECISION: Pages built on the server with Go's html/template. The mailbox list is nested <ol> elements with checkboxes. Save, Refresh and Prune are plain form posts, so no JavaScript is needed.
CITES: none
WHY: This is the simplest thing that meets the spec, and logging in to the page is out of scope.
```

```
CHOICE 14: Test approach
VERDICT: CALL
DECISION: The fake JMAP server is a Go test server that replays captured JSON responses. Tests can add new mail to it between steps, and a record mode captures real responses once. The core logic gets unit tests with `go test`, and the generated files are checked against the Atom spec. The browser tests use Playwright's Go library (playwright-go), run under `go test`.
CITES: none
WHY: The spec asks for Playwright and no calls to Fastmail, and you want only Go. playwright-go meets both, though it still downloads and runs Playwright's Node driver internally.
```

```
CHOICE 15: Configuration
VERDICT: CALL
DECISION: Command-line flags with matching environment variables: the API token (environment variable only), JMAP session URL, output folder, state folder, listen address, and the Fastmail link template.
CITES: none
WHY: Cron and the tests both need to override these. Keeping the token in an environment variable keeps it out of command lines and process lists.
```
