# Mail feeds: design and stories

A Go service, run by one person on localhost, that turns selected Fastmail
folders into Atom feeds with an archive chain a feed reader can follow
(RFC 5005 `prev-archive`). The service writes files into an output
directory, and something else serves that directory as static files.

Each design choice below records **what was decided** and **who decided it**:
either the owner's answer (quoted or summarised as *Owner, Qn*) or the
strategy step that settles it (`<strategy>#<step id>`). The owner may
correct any call.

---

## 0. Owner's answers to the follow-up asks

| # | Question | Answer | Used in |
|---|----------|--------|---------|
| A | An entry arrives for a week that already has an archive file. | **(c)** Archive files never change. The late entries go into a new file with a suffix, `archive-<week>-2.xml` (then `-3`, …), which goes at the head of the chain. | §12, slice 5 |
| B | One email fails validation during a first save or a refresh. | **Save the valid ones and report the bad one.** It is tried again on each refresh. | §9, §14, slices 3, 4, 6 |
| C | The Fastmail web link. | `https://app.fastmail.com/mail/Inbox/Txxxxxxxxxxxxxxxx.Myyyyyyyyyyyyyyyyyyyyyyyy?u=zzzzzzzz`: the thread id, then the message id, then the account id in `u`. | §13, slice 3 |
| D | Go module path. | `mailfeeds` | §2, slice 0 |
| — | Week zone. | Not decided yet. UTC under the rules until the owner decides otherwise. | §11 |

No asks are open.

---

## 1. Purpose, users, scope

| Choice | Decision | Decided by |
|---|---|---|
| Who reads the output | The owner, in a feed reader that follows `prev-archive`. | Owner, Q1 |
| How the output is served | Something else serves the output directory as static files. All links between documents are **relative**. | Owner, Q1 |
| Who uses the page | Only the owner, on localhost, with one Fastmail account. The token comes from an env var. No login on the page. The server binds `127.0.0.1` only. | Owner, Q2 |
| Out of scope | Unchecking a folder stops future refreshes but leaves its directory and files alone. A folder renamed in Fastmail keeps the directory name it got at first save. One account only. The service never changes Fastmail: it doesn't mark emails as read and doesn't move them. | Owner, Q9 |

## 2. How work starts

| Choice | Decision | Decided by |
|---|---|---|
| Triggers | `mirror refresh` and `mirror prune` CLI subcommands for cron or launchd. **Refresh** and **Prune** buttons on the page run the same code. `mirror serve` serves the page. | Owner, Q3 |
| Module path | `mailfeeds` | Owner, ask D |
| Binary name | `mirror`, at `cmd/mirror`, named after the coordinating package. | Follows Owner, Q11 (call; the owner accepted it after the follow-up) |
| Configuration | `FASTMAIL_API_TOKEN` (env, required). `--out-dir` is the static output that gets served. `--data-dir` holds the event log and checkpoint and is never served, because it records which folders are selected. `--jmap-session-url` defaults to `https://api.fastmail.com/jmap/session`. Tests point it at the fake JMAP server; that is configuration of *which server*, not a test-only switch. `--listen` defaults to `127.0.0.1:8080`. | Owner, Q2; time-in-tests#controlled-clock-as-collaborator (no test setting in shipped code) |

## 3. Slice 0

| Choice | Decision | Decided by |
|---|---|---|
| Is there a slice 0? | **Yes.** This is a new project, a deploy path the codebase has never run. Slice 0 only proves the binary builds, serves a page, and that a playwright-go test can open it. | thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only |

## 4. Packages and names

| Package | Owns | Exports (indicative) | Decided by |
|---|---|---|---|
| `mailstore` | Talking to Fastmail over JMAP. Turns JMAP data into our own types and checks it on entry. No JMAP type leaves it. | `mailstore.Client`, `mailstore.Mailbox{ID, ParentID, Name, SortOrder}`, `mailstore.Email{ID, MailboxID, ThreadID, ReceivedAt, Subject, From, HTMLBody, TextBody, WebURL}` | Name: Owner, Q11. Wrapping: domain-first-packaging#wrap-external-at-boundary. Checks: scrub-on-entry#step-6 |
| `feed` | Atom documents and the archive chain for one folder: entries, ISO weeks, which entries prune moves, `prev-archive`/`current` links, rendering XML. Pure computation, with no I/O and no clock. | `feed.Entry`, `feed.Week`, `feed.WeekOf(time.Time)`, `feed.Chain`, events `feed.EntriesAdded`, `feed.WeekArchived`, `feed.Prune(chain, now)`, `feed.Render…` | Name: Owner, Q11 (a single package). Type placement: domain-first-packaging#type-where-invariants-enforced |
| `subscription` | Which mailboxes are followed, the output directory each one got at first save, and whether a save is that folder's first. | `subscription.Set`, `subscription.Started`, `subscription.Stopped`, `subscription.Dir(path []string)` | Name: Owner, Q11. Type placement: domain-first-packaging#type-where-invariants-enforced |
| `mirror` | Coordination: reads the clock, takes the lock, reads and appends the event log, calls `mailstore`, decides events with `subscription` and `feed`, and renders files. Serves the page and the CLI. | `mirror.Service` with `Save`, `Refresh`, `Prune`, `Mailboxes`; HTTP handler | Name: Owner, Q11 |

- `feed`, `subscription` and `mailstore` never import each other. `mirror` translates `mailstore.Email` into `feed.Entry`, and a subscription's directory into the folder key `feed` uses. *Decided by:* domain-first-packaging#no-sibling-domain-imports.
- Exports extend the package name: `feed.Entry`, not `feed.FeedEntry`. *Decided by:* domain-first-packaging#exports-extend-package-name.

## 5. Who owns the data

| Shared data | Owner | Contract | Decided by |
|---|---|---|---|
| The event log file | `mirror`, the only package that reads or writes it. Domain packages define their event types and pure `Apply` functions. `mirror` serialises them. | `subscription` and `feed` export event structs and `Apply`. The file format is private to `mirror`. | boundary-communication#single-owner, boundary-communication#explicit-contract |
| Followed folders and their directories | `subscription` (rules: one directory per mailbox, fixed at first save, no collisions) | `subscription.Set` built by applying events | boundary-communication#single-owner |
| Each folder's chain: entries in `feed.xml`, archive files and their order | `feed` | `feed.Chain` built by applying events | boundary-communication#single-owner |
| Files in `--out-dir` | `mirror`'s render reaction, the only writer. Files are always rendered from `feed.Chain`. | — | boundary-communication#single-owner |

## 6. Records between runs

| Choice | Decision | Decided by |
|---|---|---|
| Store | An append-only **JSON Lines event log**, `<data-dir>/events.jsonl`. Current state (`subscription.Set` and one `feed.Chain` per folder) is rebuilt in memory by applying the log at the start of each run or request. | Owner, Q10; design-for-replay (tenet, "Small systems too") |
| Line format | One line per write: `{"seq": n, "at": "<UTC RFC 3339>", "events": [{"type": "...", ...}]}`. Each line is fsynced before anything acts on it. A cut-off last line is ignored on reading. The file is only ever appended to. | design-for-replay (tenet, "Small systems too"); design-for-replay#act-only-after-stored |
| Events | `subscription.started{mailboxId, dir, path}`, `subscription.stopped{mailboxId}`, `feed.entriesAdded{dir, document: "initial-archive" \| "feed", entries:[…]}`, `feed.weekArchived{dir, week: "2026w48", file, emailIds}`. Names are past-tense facts, not requests. | design-for-replay (tenet, Terms: "Event") |
| What an entry event holds | The full entry as it goes into the feed: email id, received time, subject, sender, web link and (from slice 6) body. Fastmail does not keep emails findable by id: the owner deletes and moves them. So the log is the only source the files can be rebuilt from. | design-for-replay (tenet, "Relying on another system") |
| Event shape changes | New fields are optional. Old lines stay readable. An entry with no body renders with no `<content>`. | grow-dont-break (events are a stored schema) |

## 7. When a run stops halfway, and when two runs overlap

| Choice | Decision | Decided by |
|---|---|---|
| Order of work | Every operation (save, refresh, prune) runs in this order: read clock → lock → read log → fetch from Fastmail → decide events → **append them in one line** → render files. Nothing is written to `--out-dir` before the events are stored. | design-for-replay#act-only-after-stored; design-for-replay (tenet, "Many records at once": one write) |
| Crash before append | Nothing is stored and no files change. Running again starts over. | design-for-replay#act-only-after-stored |
| Crash after append, before or during rendering | Rendering is a reaction with a checkpoint (`<data-dir>/render.checkpoint`, holding the last `seq` rendered). At the start of every run, `mirror` renders every folder touched by events after the checkpoint, then moves the checkpoint forward. Rendering is deterministic, and each file is written to a temp file in the same directory and then renamed, so re-rendering is harmless. | design-for-replay#outside-effect-once-per-event |
| Overlapping runs (cron and a button press) | Each operation holds an exclusive `flock` on `<data-dir>/events.lock` from reading the log to finishing rendering. A second run waits for the first. | Facts: two triggers (Owner, Q3) on one log; boundary-communication#single-owner |
| Server state | The server keeps no state in memory between requests. Each request rebuilds it from the log under the lock, so a CLI run between requests is always seen. | boundary-communication#remove-back-doors |

## 8. From mailboxes to directories

| Choice | Decision | Decided by |
|---|---|---|
| Path | The mailbox's name path from the root, one directory per level: `Lists/golang-nuts` → `<out-dir>/Lists/golang-nuts/`. Fixed at first save and kept even if the folder is later renamed in Fastmail. | Owner, prompt item 4; Owner, Q9 |
| Unsafe names | In each segment, `/`, `\` and NUL become `_`. A segment that is `.` or `..` becomes `_`. If two followed mailboxes would get the same directory, the save is refused, the message names both mailboxes, and nothing is stored. `subscription.Dir` owns this rule. | domain-first-packaging#type-where-invariants-enforced; scrub-on-entry#step-3 |
| First save versus check again | A folder's *first* save (no earlier `subscription.started` for its id) writes `initial-archive.xml` with all its unread emails, plus an empty `feed.xml`. Checking a folder again after unchecking it stores `subscription.started` again but writes no initial archive. Refresh then picks up its unread emails that aren't in a feed. | Owner, prompt item 3; follows from Owner, Q5 |
| Nested followed folders | A child's directory sits inside its parent's. If the parent is followed, its files sit next to the child's subdirectory. | Owner, prompt item 4 |

## 9. Data that enters from Fastmail

| Choice | Decision | Decided by |
|---|---|---|
| Where it is checked | In `mailstore`, which turns JMAP responses into `mailstore.Mailbox` and `mailstore.Email`. Nothing past it checks again. | scrub-on-entry#step-1, scrub-on-entry#step-6 |
| Fields the code acts on and their rules | **Mailbox:** `id` is not empty; `name` is not empty; `parentId` is empty or names a mailbox in the same response; `sortOrder` is an integer. **Email:** `id` and `threadId` are not empty; `receivedAt` parses as RFC 3339; `subject` may be empty; `from` may be empty; the body is the HTML part if present, otherwise the text part, otherwise empty. Every other JMAP field is not requested or is dropped. | scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-5 |
| How violations are reported | Each bad record is reported in full, with every violation, its field and its id. At most 20 records are shown, followed by "N errors in M emails; first 20 shown". A refused connection or an HTTP error is a failure of the system, reported alone, and stops the run. | scrub-on-entry#step-4 |
| Valid records when some fail | **Valid emails are saved, and bad ones are reported and left out.** A rejected email is not in the folder's chain, so the next refresh tries it again (§10) until it passes or is read. This applies to first saves and to refreshes. A bad *mailbox* in `Mailbox/get` still fails the whole page or save, because a tree with gaps would be misleading. The answer was about emails only. | Owner, ask B; scrub-on-entry#step-4 |
| JMAP calls | Session → `Mailbox/get` (all). Refresh and first save use `Email/query` with `{inMailbox: id, notKeyword: "$seen"}`, then `Email/get` for ids not yet in the folder's chain, with `fetchHTMLBodyValues`/`fetchTextBodyValues` from slice 6. Only the calls listed here are used. | Owner, Q5; testing__contract#step-2 (cover what we use) |

## 10. Which emails refresh adds

| Choice | Decision | Decided by |
|---|---|---|
| Rule | For each followed folder, refresh adds every email that is **unread now** and **not already in any document of that folder's chain**. This includes emails moved into the folder. Read state is checked only when refresh runs; an entry already added is never removed because it was read later. | Owner, Q5 |
| What "since last check" means | Membership in the folder's chain, not a JMAP state string or a time. `feed.Chain` knows every email id it holds. | Follows from Owner, Q5 |
| Same email in two followed folders | It appears in both, because each folder has its own feed. | Follows from Owner, prompt item 4 |
| Where entries go | Refresh appends to `feed.xml` (`document: "feed"`). Weeks are not sorted out until prune. | Owner, prompt "refresh" |

## 11. Clocks and times

| Choice | Decision | Decided by |
|---|---|---|
| Zone for ISO weeks | **UTC, until the owner decides otherwise.** The owner left the zone to the rules (Owner, Q7) and accepted UTC for now. No person's or place's clock has been named as the point of the week boundary. If the owner later picks their own zone, it becomes a configured input to `feed.WeekOf`. Archives already written keep their names, because they never change (§12). | utc-computation#utc-unless-one-zone-matters; Owner, follow-up |
| Which time decides an entry's week and age | The email's `receivedAt`, as JMAP reports it. | Owner, Q8; utc-computation#convert-to-utc-on-entry (says which of the two instants is kept) |
| Times entering the code | `receivedAt` is turned into UTC when `mailstore` parses it. `mirror` reads the clock **once per operation**, turns it into UTC, and passes that `now` to every computation that needs it. `feed` never reads the clock. | utc-computation#convert-to-utc-on-entry; time-in-tests#clock-in-coordination-only |
| Converting inside the computation | `feed.WeekOf` converts its argument to UTC itself before calling `ISOWeek`. It does not trust callers to have done so. | utc-computation#compute-in-its-zone |
| Offsets | None are kept. The output is read by programs, and no rule judges a source's local time. | utc-computation#keep-offset-people-read |
| Times written to files | Atom times are written as UTC RFC 3339 with `Z`. Event `at` and entry times in the log are also UTC. | utc-computation#local-time-only-for-people |

## 12. Weeks and prune

| Choice | Decision | Decided by |
|---|---|---|
| What `feed.xml` holds | The entries whose received time falls in the **current ISO week (UTC)**. Entries received later than now also stay. | Owner, Q6 (a); §11 |
| What prune does | `feed.Prune(chain, now)` groups the feed's entries from weeks before `WeekOf(now)` by ISO week, oldest first, and returns one `feed.weekArchived` per week. Each new archive's `prev-archive` is the chain head before it, so the first one points to the head `feed.xml` had. Then the head becomes that archive. After the last one, `feed.xml`'s `prev-archive` points to the newest archive. | Owner, prompt "prune"; Owner, Q6 |
| Missed weeks | Three past weeks with entries give three archive files, chained oldest → newest. | Owner, Q6 |
| Weeks with no entries | No file. An archive is "named for the week its entries are in", so a week with no entries has no archive. | Follows from Owner, Q6 (call, open to correction) |
| Entry for a week that already has an archive | Archive files are **never rewritten**. Prune puts a past week's entries into `archive-<week>.xml` if no file for that week exists yet. Otherwise it uses `archive-<week>-<n>.xml`, with `n` the lowest free number starting at 2. Each such file is a new archive at the head of the chain, like any other new archive. | Owner, ask A |
| Order within one prune run | All groups, plain and suffixed, are archived in ascending week order, each becoming the new head in turn. A suffixed file for 2026w45 written in the same run as `archive-2026w47.xml` comes before it in the chain. | Follows from Owner, ask A and Q6 (call) |
| File name | `archive-<ISO year>w<ISO week, 2 digits>.xml`, for example `archive-2026w05.xml`, with the optional `-<n>` suffix above. Two digits make name order the same as week order. ISO year is used, not calendar year: 2026-12-31 is `2026w53`. | Owner, prompt "prune"; zero padding is a call based on that fact |
| Prune when nothing is old | No events and no file changes. The page and the CLI say "nothing to prune". | Facts |

## 13. Document format

| Choice | Decision | Decided by |
|---|---|---|
| Format | Atom 1.0 with RFC 5005 archived-feed links. | Owner, prompt |
| `feed.xml` | A subscription document: `<link rel="prev-archive" href="<head file>"/>`. | Owner, prompt; RFC 5005 |
| `initial-archive.xml` and `archive-*.xml` | Archive documents: `<fh:archive/>` (namespace `http://purl.org/syndication/history/1.0`), `<link rel="current" href="feed.xml"/>`, and `<link rel="prev-archive">` on every archive except `initial-archive.xml`. All hrefs are relative file names in the same directory. | Owner, Q1 (relative); RFC 5005 |
| Ids | Each document in a folder's chain carries the folder's feed id: `urn:uuid:` v5 of `(accountId, mailboxId)`. Each entry's id is `urn:uuid:` v5 of `(accountId, emailId)`. Both stay the same when files are rebuilt. | Facts: Atom needs permanent ids; the log is replayed (§6) |
| Entry fields | `title` is the subject, or `(no subject)` if empty. `author` is the first `from` name and email, left out if there is no sender. `published` and `updated` are the received time. `link rel="alternate"` is the Fastmail web link `https://app.fastmail.com/mail/<mailbox segment>/<threadId>.<emailId>?u=<accountId>`, built by `mailstore` (Owner, ask C). The mailbox segment is the URL-escaped name of the mailbox the email was fetched from. The owner's example only shows `Inbox`, so how Fastmail writes the segment for a nested folder isn't known yet. If that turns out different, only this one function changes. `content type="html"` is the HTML body, falling back to `content type="text"` with the text body (slice 6). | Owner, Q4 |
| Feed fields | `title` is the mailbox path (for example `Lists/golang-nuts`). Feed-level `author` is the same path, so entries without a sender are still valid Atom. `updated` is the newest entry's received time, or the `at` of the folder's latest event if the document has no entries, so rendering stays deterministic. | Facts: Atom needs these; §7 deterministic rendering |
| Entry order in a document | Newest received first; equal times ordered by email id. | Call: deterministic output for whole-object assertions (whole-object-assertion) |

## 14. Failures

| Choice | Decision | Decided by |
|---|---|---|
| Identities | None. Every caller handles every failure the same way: the CLI prints it and exits 1, and the page shows it in an error banner with HTTP 500. No caller acts differently on one kind. | failure-identity#step-1 |
| Rejected emails (ask B) | These are not a failed run. The valid emails are stored and rendered. Then the CLI prints what it saved, prints each rejected email to stderr in the §9 format, and **exits 1** so cron reports it. The page answers 200 with the summary and a warning banner listing the rejected emails. The rejected list is one value per run, carrying every bad email, because the caller acts on the whole list. | Owner, ask B; failure-identity#step-4; scrub-on-entry#step-4 |
| Where outside failures become ours | `mailstore` turns HTTP and JMAP errors (`unknownMethod`, `invalidArguments`, 401, and so on) into its own messages. It keeps the outside text but no outside error identities. `mirror` adds what it was doing, for example `refresh "Lists/golang-nuts": …`. | failure-identity#step-3 |
| Messages | Each one names the operation, the mailbox path or id, the email id, and what was expected. Example: `refresh "Lists/golang-nuts": email "M123": receivedAt "": want RFC 3339 time`. | failure-identity#step-5 |
| Tests on failures | Tests check the facts in the message (mailbox, email id, field), not its wording. | failure-identity#step-6 |

## 15. The page

| Choice | Decision | Decided by |
|---|---|---|
| Tree | `GET /` fetches mailboxes live from Fastmail and renders them as nested `<ol>`. Each `<li>` holds `<label><input type="checkbox" name="mailbox" value="<id>"> <name></label>` and, if the mailbox has children, a nested `<ol>`. Siblings are sorted by `sortOrder`, then name. Followed mailboxes are checked. | Owner, prompt item 2 |
| Save | One form with a **Save** button: `POST /subscriptions` with the full set of checked ids. Newly checked folders are started and newly unchecked ones stopped. Then it redirects to `/` with a summary, for example "Following 3 folders; 1 new: Lists/golang-nuts (12 unread archived)". | Owner, prompt item 3 |
| Buttons | `POST /refresh` and `POST /prune` redirect to `/` with a summary of what changed, for example "Added 4 entries to 2 folders" or "Archived 2026w47 in Lists/golang-nuts". | Owner, Q3 |

## 16. Testing

| Choice | Decision | Decided by |
|---|---|---|
| Layers adopted | Unit, black-box integration, and consumer-side contract tests. **True end-to-end tests against Fastmail are not adopted.** Slice 0 records this in `.bjornstack/conventions.md`. | testing#layer-by-what-you-verify; Owner, prompt ("MUST NOT hit Fastmail") |
| What the prompt calls "E2E with Playwright" | Black-box integration tests: the real binary, its real log and files, and a browser driving the page, with Fastmail stubbed. | testing#layer-by-what-you-verify; testing__black-box-integration#real-inside-stub-outside |
| Browser driver | `playwright-go`, so the repo is Go-only. | Owner, Q12 |
| Standing in for Fastmail | A **fake JMAP server** started in the test process (`net/http/httptest`). It answers the session, `Mailbox/get`, `Email/query` and `Email/get` from **captured, anonymised Fastmail responses** in `testdata/jmap/`, and checks the bearer token. Each test sets up its own fake with the mailboxes and emails it needs, and can change them between steps, for example adding unread emails before a refresh. | testing__black-box-integration#real-inside-stub-outside; Owner, prompt (agent picks the tool) |
| How the binary is run | Each test builds `cmd/mirror` once per package run and starts it as a subprocess with `--jmap-session-url` pointing at its fake, its own temp `--out-dir` and `--data-dir`, and a free port. It runs `mirror refresh` and `mirror prune` as subprocesses too. | testing__black-box-integration#enter-through-public-interface; isolated-test-execution#step-1 |
| Test data scope | Each test has its own fake account, temp directories and port, so tests run with `t.Parallel()`. Builders give realistic emails (real-looking subjects, senders, ids that include the test's name). | isolated-test-execution#step-1, isolated-test-execution#step-3 |
| Budget | One happy path and one unhappy path per feature boundary, as listed in each story. Variations go to unit tests. | testing__black-box-integration#one-happy-one-unhappy; testing#push-tests-down |
| Times in black-box tests | Fixture emails carry fixed received times far from any boundary, for example 2019-06-12 and 2019-06-19. The binary reads the real clock, so those emails are always "old". Black-box tests never check that an entry is in the current week; unit tests cover that, with `now` passed in. | time-in-tests#how-tests-get-times (case 2); time-in-tests#fixed-times-far-from-boundaries |
| Unit tests: computation | `feed` (prune planning, chain links, rendering, `WeekOf`), `subscription` (applying events, `Dir`, first-save rule) and `mailstore`'s checks are tested with real values and no doubles. Table-driven where three or more cases share an operation. Results are compared as whole values or whole XML documents. | testing__unit#step-2; parameterized-test-structure; whole-object-assertion |
| Unit tests: coordination | `mirror.Service` receives its collaborators already set up: a mailstore client, the event log, a renderer/writer and a clock. Tests replace all four with doubles and follow N+1: one happy path plus one error path for each collaborator that can fail. | testing__unit#collaborators-received-set-up; testing__unit#step-3 |
| East and west | `WeekOf` and `Prune` are tested with times that fall on different dates in UTC and in a zone east and west of it: `2026-11-30T00:30:00+02:00` (still Sunday 29 Nov, 2026w48, in UTC) and `2026-11-29T21:00:00-05:00` (already Monday 30 Nov, 2026w49, in UTC). ISO year edges: `2026-12-31` → `2026w53`, `2027-01-04` → `2027w01`. | utc-computation#test-east-and-west |
| Machine zone | The black-box suite, whose paths read the clock, runs twice in CI and in `make test`: `TZ=Asia/Tokyo` and `TZ=America/Los_Angeles`. | utc-computation#run-tests-in-other-zones |
| Contract | `mailstore` tests parse the captured responses in `testdata/jmap/` and check the fields and calls listed in §9. Those files are the living spec. A manual `go run ./tools/capture` (never run by tests) fetches fresh responses from the owner's account and replaces personal data before the owner commits them. | testing__contract#step-2 |

---

## 17. How the work is cut

*Decided by:* thin-vertical-slice#needs-slice-zero (slice 0, §3) and
thin-vertical-slice#one-slice-not-split.

- The feature has parts someone can use apart: follow folders, refresh and prune (case 1). So each is its own vertical slice, in the order a user needs them.
- "Follow folders" is too large to review as one story. The page, the JMAP client, the event log, subscriptions, Atom rendering and the chain come to well over 500 lines. It is cut along what the user does (case 2): see the tree (slice 1), save the selection (slice 2), get the feeds for a first save (slice 3).
- Bodies are cut by how much each entry covers (case 2): entries without bodies first (slices 3–5), full bodies last (slice 6). Fetching bodies, choosing HTML or text, and escaping them would push slice 3 over the size limit.
- Refresh and prune each come with both triggers (CLI and button) in one slice. The button adds a few lines, so splitting the trigger would leave stories too small to use.
- Slice 1 is the first thing the owner does: open the page and see their folders (thin-vertical-slice#slice-one-useful-sooner).

| Slice | Kind | Story |
|---|---|---|
| 0 | slice 0 | Skeleton: binary builds, serves a page, browser test sees it |
| 1 | vertical | See my Fastmail folders as a nested checklist |
| 2 | vertical | Save which folders I follow |
| 3 | vertical | A first save writes the folder's initial archive and empty feed |
| 4 | vertical | Refresh adds new unread emails to `feed.xml` |
| 5 | vertical | Prune moves past weeks into chained weekly archives |
| 6 | vertical | Entries carry the full email body |

Building each slice: write the black-box test first, then the unit tests underneath (testing#start-from-walking-skeleton; testing__outside-in-loop).

---

## 18. Stories

### Slice 0: Skeleton

**As** the owner, **I can** build and start `mirror serve` and see that it answers, **so that** every later story has a running path and a working browser test to build on.

Acceptance criteria:
1. `go.mod` declares `module mailfeeds`. The repo contains `cmd/mirror` and no other packages with code.
2. `go build ./cmd/mirror` succeeds. `mirror serve --listen 127.0.0.1:<port>` starts and answers `GET /` with HTTP 200 and an HTML page titled `mirror`. `mirror` with no subcommand or an unknown one prints usage and exits 2.
3. The server binds only to the address given and defaults to `127.0.0.1:8080`.
4. One black-box test in `e2e/`, using `playwright-go`, builds the binary, starts it on a free port, opens `/` in Chromium and checks the title. It installs browsers with `playwright.Install` if needed.
5. `make test` runs `go test ./...` and runs the `e2e` package twice, with `TZ=Asia/Tokyo` and `TZ=America/Los_Angeles`.
6. `.bjornstack/conventions.md` records the adopted layers: unit, black-box integration (playwright-go, fake JMAP), consumer contract; true end-to-end not adopted, because tests must never reach Fastmail.
7. There is no JMAP client, event log or feed code yet (thin-vertical-slice#slice-zero-wires-only).

### Slice 1: See my folders

**As** the owner, **I open** `http://127.0.0.1:8080/` **and see** every Fastmail folder, nested as in Fastmail, each with an unchecked box.

Acceptance criteria:
1. `mailstore.Client` reads `FASTMAIL_API_TOKEN` (passed in by `cmd/mirror`, not read inside the package) and the session URL. It fetches the JMAP session, finds the primary mail account, and calls `Mailbox/get` with `ids: null`.
2. `mailstore` turns each mailbox into `mailstore.Mailbox` and checks it under the §9 rules. Bad mailboxes are reported as §9 describes, and the page then shows the error and no tree.
3. `GET /` renders the §15 tree: nested `<ol>`, one `<li>` per mailbox containing a labelled checkbox with `value` set to the mailbox id, children in a nested `<ol>`, siblings ordered by `sortOrder` then name. In this slice all boxes are unchecked, and there is a Save button that does nothing yet (`disabled`).
4. If `FASTMAIL_API_TOKEN` is missing, `mirror serve` exits 1 with a message naming the variable.
5. If the session or `Mailbox/get` fails (for example HTTP 401), the page answers 500 with a banner naming the step that failed and the HTTP status.
6. The fake JMAP server exists in `e2e/` (§16), loaded from `testdata/jmap/` captures. `tools/capture` exists and is documented in `testdata/jmap/README.md`.
7. Black-box tests: **happy:** a fake account with `Inbox`, `Lists` → `golang-nuts`, `Lists` → `fastmail`, and `Archive` shows that structure as nested `<ol>`/`<li>` with four checkboxes. **Unhappy:** the fake rejects the token with 401, and the page shows the banner with status 401 and no checkboxes.
8. Unit tests: the `mailstore` checks (parent missing, empty name, empty id) and building the tree (ordering, depth ≥ 3), as tables, comparing whole values.

### Slice 2: Save which folders I follow

**As** the owner, **I check** folders, **press Save**, **and** the page remembers my choice, the output directory has a directory for each folder I chose, and both survive a restart.

Acceptance criteria:
1. `<data-dir>/events.jsonl` is written as §6 describes: one fsynced line per write, a cut-off last line ignored, `flock` on `events.lock` for the whole operation, as §7 describes.
2. `subscription` defines `Started{MailboxID, Dir, Path}` and `Stopped{MailboxID}`, `Apply`, `Set`, and `Dir(path []string)` with the §8 rules (unsafe characters, `.`/`..`, collisions).
3. `POST /subscriptions` with the checked ids: under the lock, it rebuilds the `subscription.Set`, fetches mailboxes, and stores one line with `subscription.started` for each newly checked id and `subscription.stopped` for each newly unchecked id. The render reaction then creates `<out-dir>/<dir>/` for each started folder, and the response redirects to `/` with the summary.
4. Checked boxes on `GET /` reflect the `Set` rebuilt from the log. They survive restarting `mirror serve`.
5. Unchecking a folder leaves its directory and contents untouched (Owner, Q9). Checking it again does not create a second directory.
6. A collision refuses the save. Nothing is stored, and the banner names both mailbox paths.
7. A save with no changes stores nothing.
8. `render.checkpoint` behaves as §7 describes. A unit test of the render reaction shows that a stored line whose rendering never ran is rendered on the next run.
9. Black-box tests: **happy:** check `Lists/golang-nuts` and `Archive`, save, and see both boxes checked after reloading the page and after restarting the process; `<out-dir>/Lists/golang-nuts/` and `<out-dir>/Archive/` exist. **Unhappy:** the fake returns 500 on `Mailbox/get` during save; the banner shows it, `events.jsonl` has no new line, and no directory is created.
10. Unit tests: `subscription.Apply` and `Dir` as tables. `mirror.Service.Save` with doubles for mailstore, log, renderer and clock: one happy path plus one error path for each double.

### Slice 3: First save writes initial archive and feed

**As** the owner, **when I first save** a folder, **I find** `initial-archive.xml` holding all its unread emails and an empty `feed.xml` whose `prev-archive` points to `initial-archive.xml`, and my feed reader can subscribe to `feed.xml` and walk back to the archive.

Acceptance criteria:
1. `mailstore` gets `Email/query {inMailbox, notKeyword: "$seen"}` (following pagination until all ids are fetched) and `Email/get` for `id, threadId, mailboxIds, receivedAt, subject, from`. It checks them under §9 and builds `mailstore.Email`, including `WebURL` in the §13 format. For example, email `M1` in thread `T1` in mailbox `Inbox` for account `u123` gives `https://app.fastmail.com/mail/Inbox/T1.M1?u=u123`.
2. `feed` defines `Entry`, `Chain`, `EntriesAdded`, `Apply`, and rendering for the two document kinds in §13: ids, entry fields (no `<content>` yet), feed fields, relative links, `fh:archive`, `rel="current"`, and entry order.
3. On a folder's **first** save (§8), the same log line that holds its `subscription.started` also holds a `feed.entriesAdded{document: "initial-archive"}` with every unread email. It holds this even when there are none, so the event that creates the empty initial archive exists. The render reaction writes `initial-archive.xml` and `feed.xml` (no entries, `prev-archive` → `initial-archive.xml`) atomically, as §7 describes.
4. Checking a folder again after unchecking it writes no initial archive and leaves both files byte-for-byte unchanged.
5. A bad email is left out of `initial-archive.xml` and reported as §14 describes. The valid ones are saved. The bad one is not in the chain, so the next refresh tries it again and adds it to `feed.xml` if it passes then.
6. Rendering is deterministic: deleting `<out-dir>` and running any operation (for example a save with no changes) after resetting `render.checkpoint` to 0 rebuilds identical files.
7. Black-box tests: **happy:** a fake folder with three unread emails (received 2019-06-12, 2019-06-13, 2019-06-19) and one read email. After saving, `initial-archive.xml` parses as Atom, has exactly the three unread entries newest first, their titles, authors, `published` times in UTC `Z`, `alternate` links, `fh:archive` and `current` → `feed.xml`, and no `prev-archive`. `feed.xml` has no entries and `prev-archive` → `initial-archive.xml`. **Unhappy:** the fake fails `Email/get` with 500; no line is stored, no files exist in the folder's directory, and the box is unchecked after reloading the page.
8. Unit tests: rendering each document kind compared as whole documents (golden files in `feed/testdata`); `Apply` for `EntriesAdded`; `mailstore` email checks as a table (empty id, bad `receivedAt`, empty subject accepted, missing `from` accepted, several bad emails reported together with every violation each); `WebURL` construction.

### Slice 4: Refresh

**As** the owner, **I run** `mirror refresh` from cron, **or press Refresh** on the page, **and** every followed folder's `feed.xml` gains the emails that are unread now and not yet in that folder's feed or archives.

Acceptance criteria:
1. `mirror refresh` (with `--out-dir`, `--data-dir`, `--jmap-session-url`, and `FASTMAIL_API_TOKEN`) and `POST /refresh` both call `mirror.Service.Refresh`.
2. Under the lock: for each followed folder, query unread ids, drop ids already in that folder's `feed.Chain`, and `Email/get` the rest. Store **one** line holding one `feed.entriesAdded{document: "feed"}` for each folder that gained entries. Then render.
3. An email moved into a followed folder is added if it is unread and not already in that folder's chain (Owner, Q5). An email already in the chain is never added twice, even if it was marked unread again.
4. Unfollowed folders are not queried.
5. When nothing is new, no line is stored. The CLI prints `no new entries` and exits 0, and the page shows the same.
6. On success the CLI prints one line per folder that gained entries, for example `Lists/golang-nuts: 4 new`, and exits 0. On failure it prints the §14 message and exits 1.
7. A failure of the system partway, for example when the second folder's query fails, stores nothing for any folder and leaves every file unchanged (§7).
8. A bad *email* is not a system failure. The valid emails in every folder are stored and rendered, and the bad one is reported as §14 describes (CLI exit 1, page warning). The next refresh tries it again.
9. Black-box tests: **happy:** after the slice 3 setup, the fake adds two new unread emails (2019-06-20, 2019-06-21) and marks one of the initial three read. `mirror refresh` exits 0. `feed.xml` holds exactly the two new entries, and `initial-archive.xml` is byte-for-byte unchanged. Pressing **Refresh** right after adds nothing and shows `no new entries`. **Unhappy:** the fake returns 500 for the second followed folder's `Email/query`. The CLI exits 1 with a message naming that folder, `events.jsonl` is unchanged, and both folders' files are unchanged.
10. Unit tests: choosing which ids are new given a chain and query results (a table); `mirror.Service.Refresh` N+1 with doubles, plus one test where the mailstore double returns valid emails and a rejected one, checking the valid ones are stored and the rejection is returned.

### Slice 5: Prune

**As** the owner, **I run** `mirror prune` from cron, **or press Prune**, **and** each followed folder's `feed.xml` keeps only this ISO week's entries. Each earlier week with entries gets its own `archive-<year>w<week>.xml`, chained so my reader can walk back from `feed.xml` through every week to `initial-archive.xml`.

Acceptance criteria:
1. `mirror prune` and `POST /prune` both call `mirror.Service.Prune`. It reads the clock once, as UTC `now`, and passes it to `feed.Prune` for each followed folder.
2. `feed.WeekOf(t)` returns ISO year and week of `t` in UTC. `feed.Week` renders as `2026w05` (§12).
3. `feed.Prune(chain, now)` returns the `feed.weekArchived` events in §12. The weeks are oldest first, each with the email ids of that week's feed entries, its file name and its `prev-archive`: the chain head before it.
4. Applying the events: the entries leave the feed and form the archive, the archive's `prev-archive` is set, and the chain head becomes the newest archive. Rendering writes each new archive file (`fh:archive`, `current` → `feed.xml`, `prev-archive` → previous head) and rewrites `feed.xml` with the remaining entries and `prev-archive` → the newest archive.
5. All of a run's events across all folders are stored in one line, before any file is written.
6. A week with no entries gets no file. If nothing is old, no line is stored and the output is `nothing to prune`.
7. Entries whose week already has an archive go into `archive-<week>-<n>.xml`, with `n` the lowest free number from 2. That file becomes the new head, and the earlier files for that week are never rewritten (§12).
8. Unfollowed folders are not pruned.
9. Black-box tests: **happy:** after slices 3 and 4 the feed holds 2019-06-20 (2019w25) and 2019-06-21 (2019w25). A second refresh adds a new unread email received 2019-06-11 (2019w24). It is a different email from the 2019-06-12 one, which is already in `initial-archive.xml`. `mirror prune` exits 0. `archive-2019w24.xml` and `archive-2019w25.xml` exist, each with exactly its week's entries. The links run: `feed.xml` `prev-archive` → `archive-2019w25.xml` → `archive-2019w24.xml` → `initial-archive.xml`, which has none. `feed.xml` has no entries. Running `mirror prune` again changes nothing. **Unhappy:** `--data-dir` is not writable (the log can't be appended). The CLI exits 1 with a message naming the path, and every file in `<out-dir>` is unchanged. Retention of current-week entries is shown by unit tests, not here (§16).
10. Unit tests, as tables with `now` passed in and whole `Chain` and event values compared:
    - entries all in the current week → no events;
    - one past week → one archive pointing to `initial-archive.xml`;
    - three past weeks, one of them empty → two archives in order;
    - a second prune chaining onto a weekly archive;
    - an entry received after `now` stays;
    - east: `now = 2026-11-30T00:30:00+02:00` (UTC Sunday 2026w48) with an entry at `2026-11-29T12:00:00Z` → the entry stays;
    - west: `now = 2026-11-29T21:00:00-05:00` (UTC Monday 2026w49) with the same entry → archived as `2026w48`;
    - ISO-year edges `2026-12-31` → `archive-2026w53.xml`, `2027-01-01` with `now` in 2027w01 → `archive-2026w53.xml`;
    - a late entry for a week with `archive-2019w25.xml` → `archive-2019w25-2.xml`, whose `prev-archive` is the head before it; a second late entry in a later run → `archive-2019w25-3.xml`;
    - one run with a late 2019w24 entry and new 2019w26 entries → `archive-2019w24-2.xml` then `archive-2019w26.xml`, chained in that order.
11. `mirror.Service.Prune` N+1 with doubles (clock, log, renderer; no mailstore call).

### Slice 6: Full email bodies

**As** the owner, **I read** whole emails in my feed reader: HTML when the email has it, plain text otherwise.

Acceptance criteria:
1. `mailstore`'s `Email/get` also requests `htmlBody`, `textBody`, `bodyValues` with `fetchHTMLBodyValues: true` and `fetchTextBodyValues: true`. `mailstore.Email` gains `HTMLBody` and `TextBody`, built from the joined values of the listed parts.
2. `feed.Entry` gains optional `Body` and `BodyType` (`html` or `text`). The entry events carry them. Events stored before this slice, without them, still load and render without `<content>` (grow-dont-break).
3. Rendering: an HTML body becomes `<content type="html">` with the HTML escaped as Atom text. A text-only body becomes `<content type="text">`. An email with neither has no `<content>`.
4. Applies to new entries from first saves and refreshes. Existing entries are not fetched again.
5. Black-box tests: **happy:** a refresh adds one HTML email and one text-only email, and `feed.xml` shows each with its `<content>` type and body. **Unhappy:** the fake answers `Email/get` with `bodyValues` missing for one email's listed part. That email is rejected and reported as §14 describes, with a message naming its id and `bodyValues`. The other email is still added.
6. Unit tests: choosing and joining body parts (a table: HTML only, text only, both, neither, several parts); rendering escaped HTML compared as a whole document; loading an event line from before this slice.
