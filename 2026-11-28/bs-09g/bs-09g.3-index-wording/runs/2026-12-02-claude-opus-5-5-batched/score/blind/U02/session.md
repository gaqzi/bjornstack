# Session U02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

Before asking anything: I checked the working directory for existing code, and it's empty. This is a greenfield Go service, so the code can't answer any questions yet. We start with the Goal.

Here's my reading of your prompt as a story sentence:

> As a **Fastmail user who reads in a feed reader**, I need **the unread mail of mailboxes I pick published as an Atom feed with an archive chain**, so that **\<outcome\>**.

**t1:** Who is the actor, and why do they want this? Keep asking yourself why until one reason is left; that reason becomes the outcome. Some options I can see:
- (a) "so that I read newsletters in my feed reader instead of my inbox"
- (b) "so that mail I file away isn't lost unread"
- (c) "so that a feed reader can page back through everything I selected"

**My pick is (a)**, with the actor being you, the owner of one Fastmail account. If you have two reasons, keep one here. The other becomes a separate feature.

**t2:** Exit test. In one sentence, what will be true after this ships that isn't true today?

**t3:** Here are out-of-scope lines I'd propose. For each one, say strike or keep:
- Mail providers other than Fastmail, and more than one Fastmail account
- Sending, replying to, or deleting mail
- Attachments in feed entries
- Logins or users for the mailbox-selection page

Some questions deliberately aren't here: whether the service changes anything in Fastmail (such as marking mail read), what marks an email as handled, and how refresh and prune get triggered. Those belong to the architecture phase, after the verification phase. I'll ask them then.

## Turn 1 (owner)

t1: (a), and the actor is me, the owner of one Fastmail account: so that I read newsletters in my feed reader instead of my inbox.
t2: After this ships, the unread mail from the mailboxes I tick shows up in my feed reader, with older items still reachable through the archive chain.
t3: Keep all four.

## Turn 2 (session)

The Goal is settled. Here it is with your answers in place:

> As the owner of one Fastmail account, I need the unread mail of mailboxes I tick published as Atom feeds, so that I read newsletters in my feed reader instead of my inbox.

**Exit test (t2):** after this ships, the unread mail from the mailboxes you tick shows up in your feed reader, and older items are still reachable through the archive chain.

**Out of scope (t3):** other mail providers and more than one account; sending, replying or deleting; attachments in entries; logins or users on the selection page.

This work builds code, so the architecture phase runs after this one. This message covers verification: how we'll know it works. First, the calls I'm making, with their sources. Correct any of them by number:

- **t4 (call):** The service and its unit tests are written in Go, because the prompt says "Build a Go service".
- **t5 (call):** Unit tests are plain Go tests run by `go test`, because the session's pick: Go's standard runner, no extra dependency.
- **t6 (call):** E2E tests run the real service and stub only Fastmail at its JMAP HTTP boundary, because the prompt says "E2E tests MUST NOT hit Fastmail — use captured/mocked JMAP responses".
- **t7 (call):** The stub is a fake JMAP HTTP server started by the E2E suite. It serves captured Fastmail responses, and the service reaches it through its JMAP session URL setting, because the session's pick: no extra tool, works for either language.
- **t8 (call):** E2E tests judge results by the page and by the files written to the output directory, because the prompt says "Creates folder structure in output dir".
- **t9 (call):** The code that decides what to prune takes the current time as an argument, and each command reads the clock once per run, because time-in-tests#clock-in-coordination-only.

Now the questions. Each needs its own answer.

**t10:** How do refresh and prune get started? This decides the E2E entry points.
- (a) Buttons on the mailbox page.
- (b) Subcommands of the same binary (`refresh`, `prune`). You schedule them with cron or launchd, and the tests run them as processes.
- (c) The service runs them itself on a timer.

**I pick (b).** The prompt names them like commands, and (c) adds a scheduler the service has never had.

**t11:** Which language should the E2E tests be written in?
- (a) Go with playwright-go, a community port. Everything stays in one language.
- (b) TypeScript with `@playwright/test`, Playwright's own runner. It has fixtures, parallel workers, traces and auto-waiting assertions, and that suite stays easier to work in as it grows.

**I pick (b).**

**t12:** What does the owner do with each feed entry next?
- (a) Reads the whole newsletter in the feed reader. The entry carries the full HTML body.
- (b) Reads a preview, then clicks through to the mail in Fastmail's web app. The entry carries a preview and a link.

**I pick (a).**

**t13:** What does the owner do with each mailbox's `feed.xml` next? Specifically, how does the feed reader reach it?
- (a) This service also serves the output directory over HTTP.
- (b) Something else serves or syncs the output directory, and this service only writes files.

**I pick (b).** The prompt is about writing files to an output directory.

**t14:** What does the owner do with a ticked mailbox next? Specifically, what does unticking it later do?
- (a) Refresh stops updating that mailbox, and its files stay as they are. Ticking it again resumes from its last check, with no new initial archive.
- (b) Unticking deletes that mailbox's folder.

**I pick (a).**

**t15:** For prune, what decides an item's age?
- (a) The mail's received time in Fastmail.
- (b) The time refresh added it to the feed.

**I pick (a).** It's a fact about the mail and doesn't depend on when the commands happened to run.

**t16:** Where does prune cut?
- (a) Items received more than 7 days before the prune runs.
- (b) Items received before the start of the current ISO week.

**I pick (b).** You wrote that "feed.xml always points to the current week", and with (b) each archive holds exactly one week.

**t17:** Which week names an archive, and what happens when one prune covers several weeks (say, after a month without pruning)?
- (a) One archive per ISO week of the items' received times, chained oldest to newest. `feed.xml`'s prev-archive points to the newest.
- (b) One archive per prune run, named for the week before the run, holding everything moved.

**I pick (a).**

**t18:** Every mail arrives with a sent time in the sender's own UTC offset. A reader may care what time it was on the sender's clock (utc-computation#keep-offset-people-read). Should entries keep that offset?
- (a) Yes: the entry's `<published>` is the sent time in its original offset, beside `<updated>` as the received time in UTC.
- (b) No: entries carry only the received time, in UTC.

**I pick (b).** For newsletters, the sender's clock rarely matters to you.

Once these are answered, I'll show the happy and unhappy path drafts for your approval. Then come the architecture questions: what marks a mail as handled in Fastmail, whether the service changes anything there, the losses you'd accept, and the capability names.

## Turn 2 (owner)

t4–t9: All calls stand, no corrections.
t10: (b), subcommands run by cron/launchd.
t11: (b), TypeScript with `@playwright/test`.
t12: (a), full HTML body in the entry.
t13: (b), the service only writes files; I sync/serve the directory separately.
t14: (a), unticking stops updates and leaves files; re-ticking resumes from the last check.
t15: (a), Fastmail received time.
t16: (b), cut at the start of the current ISO week.
t17: (a), one archive per ISO week, chained oldest to newest.
t18: (b), received time in UTC only.

## Turn 3 (session)

Your picks are recorded. Next, the verification drafts. With t10, the feature has three boundaries, each with one happy and one unhappy black-box scenario:
- the mailbox page, served by the binary
- the `refresh` command
- the `prune` command

First, the calls these drafts rest on. Correct any of them by number:

- **t19 (call):** Archive week numbers are two digits, as in `archive-2021w09.xml`, because the session's pick: file names sort by week.
- **t20 (call):** The mailbox page is served by a `serve` subcommand of the same binary, because the session's pick: one binary, matching t10.
- **t21 (call):** The Playwright suite runs `refresh` and `prune` as processes of the built binary, because t10.
- **t22 (call):** Each test can switch the fake JMAP server to a different set of captured responses, because the session's pick: shows mail arriving between runs.
- **t23 (call):** Each E2E test gets its own output directory and its own fake JMAP server, because testing__black-box-integration#scope-data-per-test.
- **t24 (call):** E2E tests use captured mail received in 2020–2021 and run with the real clock, because time-in-tests#fixed-times-far-from-boundaries.
- **t25 (call):** The current-week cut and the grouping of items by week are unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times.
- **t26 (call):** A failed refresh or prune doesn't retry within the run and exits non-zero, because t10: cron's next run is the retry.

**How I picked each unhappy path:** I ranked the failures you could hit at each boundary and took the top one.
- **Page:** the top failure is data lost. Fastmail fails during the first save, and that mailbox's existing unread mail never gets published. Next is wrong result: an unticked mailbox gets published. Last is cosmetic: wrong nesting. The behaviour for the top failure is t27.
- **Refresh:** the top failure is data lost. A failed run still counts as a check, so mail that arrived in between is skipped forever. Next is degraded: an entry appended twice.
- **Prune:** the top failure is data lost from your reader's view. A second run in the same week duplicates items or breaks the chain, so older items become unreachable. Next is wrong result: an item filed under the wrong week.

**Drafts:**

```gherkin
Scenario: ticking a mailbox publishes its unread mail
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And unread mail "Weekly digest #12" received 2020-06-10T08:00:00Z in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "initial-archive.xml"
  And the mailbox page shows "Newsletters" ticked, nested under "Inbox"

Scenario: refresh appends mail that arrived since the last check
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" with body "<h1>Issue 13</h1>" received 2021-03-03T08:00:00Z arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13", with content "<h1>Issue 13</h1>"

Scenario: mail a failed refresh missed is appended by the next one
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And a refresh that failed because Fastmail answered with an error
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"

Scenario: prune files last weeks' items in a weekly archive
  Given "Newsletters" saved ticked
  And "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario: a second prune in the same week changes nothing
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  When the owner runs prune
  Then every file under "Inbox/Newsletters" is byte-identical to before the run
```

Questions:

**t27:** What should the page do when Fastmail fails during the first save of a mailbox?
- (a) Refuse the save. The page shows an error, the mailbox stays unticked, and no files are written. You save again.
- (b) Keep the tick and write no files. The next refresh fetches the initial unread mail.

**I pick (a).** You see the failure right away, and nothing is left half done. Once you answer, I'll draft the page's unhappy scenario.

**t28:** Which new mail should refresh append?
- (a) Only new mail that's still unread when refresh runs.
- (b) Every new mail, read or not.

**I pick (a).** It matches the first save, which takes "all unread".

**t29:** Do you approve the five drafts above as the feature's black-box happy and unhappy paths?

## Turn 3 (owner)

t19–t26: all correct as stated, no changes.
t27: (a). Refuse the save, show the error, leave it unticked, write nothing.
t28: (a). Only mail that's still unread when refresh runs.
t29: Approved, all five drafts as written.

## Turn 4 (session)

## Page unhappy path (from t27)

I ranked the failures at the mailbox page, and the top one is data lost. Here is that scenario:

```gherkin
Scenario: a first save that Fastmail fails is refused
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And Fastmail answering the unread-mail fetch for "Newsletters" with an error
  When the owner saves the mailbox page with "Newsletters" ticked
  Then the page shows "Could not fetch mail from Fastmail; nothing was saved."
  And the mailbox page shows "Newsletters" unticked
  And the output directory holds no folder "Inbox/Newsletters"
```

- **t30 (call):** The error text is "Could not fetch mail from Fastmail; nothing was saved.", because the session's pick: it says both facts plainly.

## Architecture: calls (correct any by number)

**Capabilities**

These come from the jobs your prompt names.
- **t31 (call):** One capability is the mail source, which reads mailboxes and mail from Fastmail, because domain-first-packaging#identify-domains.
- **t32 (call):** One capability is the owner's choice of ticked mailboxes, because domain-first-packaging#identify-domains.
- **t33 (call):** One capability is the feeds: their entries, their files and the archive chain, because domain-first-packaging#identify-domains.
- **t34 (call):** The `serve`, `refresh` and `prune` commands are a coordinating layer that imports the three; no capability imports another, because domain-first-packaging#no-sibling-domain-imports.
- **t35 (call):** JMAP types stay inside the mail source, because domain-first-packaging#wrap-external-at-boundary.

**Logic kept apart from the code that calls Fastmail or the disk**
- **t36 (call):** Nesting the flat mailbox list into a tree is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- **t37 (call):** Choosing which fetched mail is new is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- **t38 (call):** Splitting a feed's items by ISO week, given "now", and linking the prev-archive chain is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- **t39 (call):** Rendering an Atom document from its entries and links is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- **t40 (call):** Each command receives its JMAP client, event log, file writer and clock already set up, because testing__unit#collaborators-received-set-up.

**Who owns which data**
- **t41 (call):** The ticked mailboxes are owned by the selection capability (t32), and only the page's save changes them, because boundary-communication#single-owner.
- **t42 (call):** Which mail has been published, per mailbox, is owned by the feeds capability (t33), because boundary-communication#single-owner.
- **t43 (call):** Only the feeds capability writes files in the output directory, because boundary-communication#single-owner.

**After a stop**
- **t44 (call):** Every change is stored as an event in an append-only JSON Lines log before anything acts on it, because design-for-replay#act-only-after-stored.
- **t45 (call):** The log lives in a state directory, set by its own setting and separate from the output directory, because the session's pick: t13 publishes the output directory.
- **t46 (call):** A first save stores its events before writing any file, because design-for-replay#act-only-after-stored.
- **t47 (call):** After that store, a first save writes `initial-archive.xml`, because design-for-replay#act-only-after-stored.
- **t48 (call):** It then writes `feed.xml`, because the session's pick: a reader never finds a dangling link.
- **t49 (call):** Refresh stores its events, then rewrites `feed.xml`, because design-for-replay#act-only-after-stored.
- **t50 (call):** Prune stores its events, then writes each new archive file, because design-for-replay#act-only-after-stored.
- **t51 (call):** Prune rewrites `feed.xml` only after the new archive files are written, because the session's pick: items stay reachable after a stop.
- **t52 (call):** A run that finds stored events its files don't yet reflect writes those files from the events and decides nothing again, because design-for-replay#outside-effect-once-per-event.

**Clock and output details**
- **t53 (call):** ISO weeks are computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- **t54 (call):** A folder's path is the mailbox names from the top down, with any "/" inside a name replaced by "-", because the session's pick: one name, one path segment.
- **t55 (call):** An entry's Atom id is built from its Fastmail email id, because the session's pick: stable across rewrites.
- **t56 (call):** Archive files carry `fh:archive` and a `current` link to `feed.xml`, because the session's pick: RFC 5005 archived-feed form.
- **t57 (call):** Mail with no HTML body is published as its text body with `type="text"`, because the session's pick: no entry left empty.

**Slicing**
- **t58 (call):** There is a slice 0: the binary builds, `serve` answers, and both test harnesses run, with no business work, because thin-vertical-slice#needs-slice-zero.
- **t59 (call):** The feature is cut into the three parts the prompt names, in order: the mailbox page, then refresh, then prune, because thin-vertical-slice#one-slice-not-split.
- **t60 (call):** The mailbox-page part is cut by what you do: first seeing the nested list, then saving ticks, because thin-vertical-slice#one-slice-not-split.

  For t60, my size estimate is about 900 changed lines uncut, against about 500.

## Architecture: questions

**t61:** Does the service change anything in Fastmail, and what marks a mail as handled?
- (a) Nothing changes in Fastmail. A mail counts as handled once its id is in a stored event. Refresh appends unread mail in a ticked mailbox whose id is in no stored event.
- (b) After its feed file is written, the mail is marked read in Fastmail. Your inbox's unread count drops.
- (c) The mail gets a custom keyword such as `$published`, and its read state is left alone.

**I pick (a).** It needs read-only access, and it can't touch your mail.

**t62:** Should the events keep a copy of each mail? This assumes (a) at t61. Fastmail keeps each mail unchanged and findable by its id.
- (a) **Recommended, no copy.** Events keep the email id, its mailbox and its received time, but not the subject or body. A run resumed after a stop, or a rebuild of the files, fetches the mail again by id.
- (b) Events also keep the subject, sender and body. This is only worth it for mail Fastmail can't give back, such as mail you delete after reading it in the feed.

**I pick (a).**

**t63:** Loss (a): you delete a mail in Fastmail, or move it out of a ticked mailbox, after it has been published. It stays in the files already written, but a rebuild can't include it. Do you accept that? Please say so in your own words.

**t64:** Loss (b): does Fastmail remove or change mail on its own in any mailbox you'd tick, such as through an auto-purge setting or a rule?

**t65:** Loss (c): mail that's gone from Fastmail by the time a stopped run resumes, or the files are rebuilt, is missing from the files that get written. Do you accept that? Please say so in your own words.

**t66:** A ticked mailbox gets renamed or moved in Fastmail. What should happen?
- (a) Its folder keeps the path from its first save, so feed URLs in your reader keep working.
- (b) The folder follows the new name, and older feeds are left behind.

**I pick (a).**

**t67:** Refresh can add an item received in a week that already has an archive, for example mail moved into the mailbox late. What should the next prune do with it?
- (a) Add it to that week's existing archive.
- (b) Write a further archive for that week, chained in.

**I pick (a).** It keeps one file per week.

**t68:** Do you approve the page's unhappy draft above?

**Capability names:**

**t69:** What should the mail-source capability (t31) be called?
- `mailbox`: stresses Fastmail's own term, which you use too. It's misleading because it also suggests the selection.
- `mail`: stresses the messages. It's misleading because it hides that this is the Fastmail side.
- `fastmail`: stresses the outside system it wraps. It's misleading because it's a vendor, not a duty.
- `inbox`: short, but misleading, since it's one mailbox among many.

**I recommend `fastmail`.** Per domain-first-packaging#name-for-domain, this capability's duty is exactly "Fastmail's view of the mail", and it frees `mailbox` for the next name.

**t70:** What should the selection capability (t32) be called? Your prompt calls a ticked mailbox both "folder" and "mailbox".
- `selection`: stresses the act of ticking. It's misleading because it sounds like UI state.
- `subscription`: stresses the ongoing follow. It's misleading because readers "subscribe" too.
- `watchlist`: stresses "keep checking". It's misleading because it sounds like a list widget.
- `tracking`: stresses following over time. It's vague.

**I recommend `subscription`.** Per domain-first-packaging#name-for-domain, a ticked mailbox is one you follow until you untick it (t14).

**t71:** What should the feeds capability (t33) be called? Your prompt uses "feed" for both `feed.xml` and `initial-archive.xml` (an "Atom feed"), so the noun is ambiguous.
- `feed`: stresses the whole RFC 5005 feed. It's misleading because it's also the name of one file.
- `archive`: stresses the chain. It's misleading because it skips the current document.
- `publication`: stresses publishing mail as documents. It's long, and abstract.
- `journal`: stresses dated entries. It's misleading because it suggests the event log.

**I recommend `feed`.** Per domain-first-packaging#name-for-domain, it's the domain's own term for the whole chain, with exports like `feed.Archive` and `feed.Entry`.

## Turn 4 (owner)

t30–t60: all calls accepted as stated.
t61: (a), nothing changes in Fastmail; read-only is what I want.
t62: (a), no copy; just id, mailbox and received time.
t63: Yes, I accept that. If I delete or move a mail after it's been published, it can drop out of a rebuild, and that's fine with me.
t64: No, I have no auto-purge or rules acting on the mailboxes I'd tick; mail stays until I delete it myself.
t65: Yes, I accept that too. If a mail is gone from Fastmail by the time a run resumes or the files are rebuilt, it can simply be missing from those files.
t66: (a), keep the original path so feed URLs keep working.
t67: (a), add it to that week's existing archive.
t68: Yes, approved.
t69: `fastmail`.
t70: `subscription`.
t71: `feed`.

## Turn 5 (session)

All architecture items are answered, so there are no open decisions left.

## Last calls before the draft (correct any by number)

- **t72 (call):** The mail source exports `fastmail.Mailbox`, because domain-first-packaging#exports-extend-package-name.
- **t73 (call):** A mail is `fastmail.Message`, because domain-first-packaging#exports-extend-package-name; not `fastmail.Email`: avoids clashing with JMAP's own `Email` type.
- **t74 (call):** The ticked mailboxes are `subscription.List`, because domain-first-packaging#exports-extend-package-name.
- **t75 (call):** A feed item is `feed.Entry`, because domain-first-packaging#exports-extend-package-name.
- **t76 (call):** One feed file, current or archive, is `feed.Document`, because domain-first-packaging#exports-extend-package-name.
- **t77 (call):** Settings are flags (`-output`, `-state`, `-session-url`, `-listen`), and the token comes from `FASTMAIL_TOKEN`, because the session's pick: token stays out of `ps`.
- **t78 (call):** Sibling mailboxes appear in Fastmail's `sortOrder`, then by name, because the session's pick: matches Fastmail's own sidebar.
- **t79 (call):** When the mailbox list can't be fetched, the page shows "Could not fetch mailboxes from Fastmail.", because the session's pick: says plainly what failed.
- **t80 (call):** A feed's title is its mailbox's name, because the session's pick: readers show it as the feed name.
- **t81 (call):** The page's heading is "Fastmail feeds", because the session's pick: slice 0 needs something visible.
- **t82 (call):** Every command holds an exclusive lock on the state directory, and a second run waits for it, because the session's pick: overlapping cron runs stay safe.
- **t83 (call):** Every output file is written to a temporary file and then renamed into place, because the session's pick: a sync never copies half a file.

I couldn't load `workflow:feedback` because this session has no tool for it. So there's no counts line for this session.

## Draft for review

---

# Fastmail newsletters as Atom feeds

## Epic

As the owner of one Fastmail account, I need the unread mail of mailboxes I tick published as Atom feeds, so that I read newsletters in my feed reader instead of my inbox.

**Done when:** the unread mail from the mailboxes I tick shows up in my feed reader, and older items are still reachable through the archive chain. *(Owner, t2.)*

**Out of scope** *(owner, t3)*:
- Mail providers other than Fastmail, and more than one Fastmail account
- Sending, replying to, or deleting mail
- Attachments in feed entries
- Logins or users for the mailbox-selection page

**Assumptions made in the user's absence:** none. The owner was present throughout.
**Open decisions for the user:** none.

### Verification

| Decision | Who decided |
|---|---|
| Entry points: the mailbox page served by `serve`, driven in a browser; the `refresh` and `prune` subcommands, run as processes | t10 owner, t20, t21 session's pick |
| The result is judged by the page and the files in the output directory | t8, prompt: "Creates folder structure in output dir" |
| Fastmail is stubbed at its JMAP HTTP boundary; the service runs for real | t6, prompt: "MUST NOT hit Fastmail" |
| The stub is a fake JMAP HTTP server started by the suite, serving captured Fastmail responses, reached through `-session-url`; each test can switch which captured set it serves | t7, t22 session's pick |
| Each test gets its own output directory, state directory and fake server | t23, testing__black-box-integration#scope-data-per-test |
| E2E tests are TypeScript with `@playwright/test`; one run must pass | t11 owner |
| Unit tests are Go, run by `go test` | t4 prompt "Build a Go service"; t5 session's pick |
| E2E data is mail received in 2020–2021, with the real clock | t24, time-in-tests#fixed-times-far-from-boundaries |
| The current-week cut and the grouping by week are unit-tested with "now" passed in | t25, time-in-tests#how-tests-get-times; t9, time-in-tests#clock-in-coordination-only |
| A failed refresh or prune doesn't retry within the run; it exits non-zero, and cron's next run is the retry | t26 session's pick |

**What the owner does with each output next:**
- **A feed entry:** reads the whole newsletter in the reader, so the entry carries the full HTML body. *(t12 owner)*
- **A mailbox's `feed.xml`:** subscribes to it through a sync or server the owner runs; the service only writes files. *(t13 owner)*
- **A ticked mailbox:** may untick it. That stops updates and leaves its files in place. Re-ticking resumes from the last check. *(t14 owner)*
- **An archive file:** the reader pages back to it through prev-archive. *(t2 owner)*

**Feature-level scenarios.** Each boundary has one happy and one unhappy path. *(Approved by the owner, t29 and t68.)*

```gherkin
Scenario: ticking a mailbox publishes its unread mail
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And unread mail "Weekly digest #12" received 2020-06-10T08:00:00Z in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "initial-archive.xml"
  And the mailbox page shows "Newsletters" ticked, nested under "Inbox"

Scenario: a first save that Fastmail fails is refused
  Given Fastmail mailbox "Newsletters" inside mailbox "Inbox"
  And Fastmail answering the unread-mail fetch for "Newsletters" with an error
  When the owner saves the mailbox page with "Newsletters" ticked
  Then the page shows "Could not fetch mail from Fastmail; nothing was saved."
  And the mailbox page shows "Newsletters" unticked
  And the output directory holds no folder "Inbox/Newsletters"

Scenario: refresh appends mail that arrived since the last check
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" with body "<h1>Issue 13</h1>" received 2021-03-03T08:00:00Z arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13", with content "<h1>Issue 13</h1>"

Scenario: mail a failed refresh missed is appended by the next one
  Given "Newsletters" saved ticked while it had no unread mail
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And a refresh that failed because Fastmail answered with an error
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"

Scenario: prune files last weeks' items in a weekly archive
  Given "Newsletters" saved ticked
  And "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/feed.xml" holds no entries
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario: a second prune in the same week changes nothing
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  When the owner runs prune
  Then every file under "Inbox/Newsletters" is byte-identical to before the run
```

### Design: Architecture

Each line gives the decision and who made it.

**Capabilities and packages**
- Three capabilities. *(t31–t33: domain-first-packaging#identify-domains; names from the owner, t69–t71.)*
  - `fastmail` reads mailboxes and mail.
  - `subscription` holds the ticked mailboxes.
  - `feed` holds the entries, the files and the archive chain.
- The `serve`, `refresh` and `prune` commands coordinate the three. No capability imports another. *(t34: domain-first-packaging#no-sibling-domain-imports.)*
- JMAP types never leave `fastmail`. *(t35: domain-first-packaging#wrap-external-at-boundary.)*
- Exports: `fastmail.Mailbox`, `fastmail.Message`, `subscription.List`, `feed.Entry`, `feed.Document`. *(t72–t76: domain-first-packaging#exports-extend-package-name.)*

**Logic apart from collaborators**
- These are pure functions *(t36–t39: compute-or-coordinate#logic-apart-from-collaborators)*:
  - nesting the mailbox list into a tree
  - choosing which fetched mail is new
  - splitting a feed's items by ISO week, given "now", and linking the chain
  - rendering Atom
- Each command receives its JMAP client, event log, file writer and clock already set up. *(t40: testing__unit#collaborators-received-set-up.)*
- Each command reads the clock once per run and passes "now" in. *(t9: time-in-tests#clock-in-coordination-only.)*

**Data owners**
- Ticked mailboxes: `subscription`, changed only by the page's save. *(t41: boundary-communication#single-owner.)*
- Which mail has been published, per mailbox: `feed`. *(t42: boundary-communication#single-owner.)*
- Output files: written only by `feed`. *(t43: boundary-communication#single-owner.)*

**Fastmail**
- Nothing in Fastmail is changed; only read calls are made. *(t61, owner.)*
- A mail counts as handled once its id is in a stored event. Refresh appends unread mail in a ticked mailbox whose id is in no stored event. *(t61, owner.)*
- No copy of mail is kept. Events hold the email id, its mailbox and its received time. A stop after the store is redone by fetching the mail again by id, deciding nothing again. *(t62, owner; design-for-replay#act-only-after-stored.)*
- Accepted losses:
  - Mail deleted or moved out of a ticked mailbox after publishing can drop out of a rebuild. *(t63, owner: "that's fine with me".)*
  - Fastmail removes nothing on its own: "no auto-purge or rules acting on the mailboxes I'd tick". *(t64, owner.)*
  - Mail gone from Fastmail when a run resumes or the files are rebuilt "can simply be missing from those files". *(t65, owner.)*

**Replay and order**
- Every change is stored as an event in an append-only JSON Lines log before anything acts on it. *(t44: design-for-replay#act-only-after-stored.)*
  - The log's form follows design-for-replay, "Small systems too". That section has no id.
- The log lives in the state directory (`-state`), separate from the output directory. *(t45, the session's pick.)*
- A first save runs in this order:
  1. Store its events. *(t46: design-for-replay#act-only-after-stored.)*
  2. Write `initial-archive.xml`. *(t47: design-for-replay#act-only-after-stored.)*
  3. Write `feed.xml`. *(t48, the session's pick.)*
- Refresh stores its events, then rewrites `feed.xml`. *(t49: design-for-replay#act-only-after-stored.)*
- Prune runs in this order:
  1. Store its events.
  2. Write each new or extended archive. *(t50: design-for-replay#act-only-after-stored.)*
  3. Rewrite `feed.xml`. *(t51, the session's pick.)*
- No acknowledgement step exists, because nothing in Fastmail is marked. *(t61.)*
- A run that finds stored events its files don't yet reflect writes those files from the events. *(t52: design-for-replay#outside-effect-once-per-event.)*
- Every command holds an exclusive lock on the state directory; a second run waits. *(t82, the session's pick.)*
- Every output file is written to a temporary file and then renamed into place. *(t83, the session's pick.)*

**Clock and zone**
- ISO weeks are computed in UTC. *(t53: utc-computation#utc-unless-one-zone-matters.)*
- Entries carry only the received time, in UTC; the sender's offset is not kept. *(t18, owner: utc-computation#keep-offset-people-read.)*

**Feeds**
- Every file is under `<output>/<mailbox path>/`, mirroring the selected mailboxes. *(Prompt: "mirroring selected mailboxes".)*
- The path is the mailbox names from the top down, with a "/" inside a name replaced by "-". *(t54, the session's pick.)*
- A mailbox's path is fixed at its first save and doesn't follow later renames. *(t66, owner.)*
- First save writes `initial-archive.xml` with all unread mail, and an empty `feed.xml` whose prev-archive is `initial-archive.xml`. *(Prompt.)*
- Prune *(prompt)*:
  - Items received before the start of the current ISO week move to `archive-<ISO year>w<ISO week>.xml`, one archive per week. *(t16, t17, owner.)*
  - New archives are chained oldest to newest. The oldest new archive takes `feed.xml`'s previous prev-archive, and `feed.xml` points to the newest. *(t17, owner.)*
  - An item whose week already has an archive is added to that archive. *(t67, owner.)*
  - Week numbers are two digits. *(t19, the session's pick.)*
- prev-archive hrefs are file names relative to the document. *(Prompt: "prev-archive pointing to initial-archive.xml".)*
- Archives carry `fh:archive` and a `current` link to `feed.xml`. *(t56, the session's pick.)*
- Entries *(t12, t15, t18, owner)*:
  - The title is the subject.
  - The content is the HTML body.
  - `updated` is the received time in UTC.
- An entry's id is built from the email id. *(t55, the session's pick.)*
- Mail with no HTML body is published as its text body with `type="text"`. *(t57, the session's pick.)*
- A feed's title is its mailbox's name. *(t80, the session's pick.)*
- Refresh appends only mail still unread when it runs. *(t28, owner.)*
- Unticking stops updates and keeps files; re-ticking resumes from the last check. *(t14, owner.)*

**Page**
- The page lists mailboxes nested in `<ol>` elements, each with a checkbox. *(Prompt.)*
- Siblings appear in Fastmail's `sortOrder`, then by name. *(t78, the session's pick.)*
- A failed first save is refused with "Could not fetch mail from Fastmail; nothing was saved." *(t27 owner, t30 session's pick.)*
- A failed mailbox list shows "Could not fetch mailboxes from Fastmail." *(t79, the session's pick.)*
- The heading is "Fastmail feeds". *(t81, the session's pick.)*

**Settings**
- `-output`, `-state`, `-session-url` and `-listen` are flags; the token comes from `FASTMAIL_TOKEN`. *(t77, the session's pick.)*

**Slices**
- There is a slice 0, because this is a new service. *(t58: thin-vertical-slice#needs-slice-zero.)*
- The feature is cut by the parts the prompt names: the page, then refresh, then prune. *(t59: thin-vertical-slice#one-slice-not-split, case 1.)*
- The page is cut by what the owner does: first seeing the list, then saving ticks. *(t60: thin-vertical-slice#one-slice-not-split, case 2.)*
  - The page was about 900 changed lines uncut, against about 500.
- Marks:
  - Slice 0
  - Slice 1: vertical, the walking skeleton
  - Slices 2–4: vertical

**Parallel work**
- None; the order is 0 → 1 → 2 → 3 → 4.
  - Slices 2–4 all write the event log and `feed.xml`.
  - Slice 4's scenarios need items that refresh puts in the feed.

## Stories

### Slice 0: Prove the new service builds, serves and is tested end to end

This is a technical outcome, for whoever runs the service: the new binary and its browser test path work end to end.

Acceptance:
- `go build` produces one binary whose `serve` subcommand answers GET `/` with a page headed "Fastmail feeds".
- The Playwright suite builds the binary, starts `serve` on a free port, and finds the heading "Fastmail feeds".

Black-box: the heading check.

Notes: No business work and no fake JMAP server go in this slice; slice 1 builds the fake server.

### Slice 1, the walking skeleton: See my Fastmail mailboxes nested as Fastmail nests them

As the owner of one Fastmail account, I need to see my mailboxes nested with a checkbox each, so that I can find the ones that hold newsletters.

Out of scope: Saving ticks (slice 2).

```gherkin
Scenario: mailboxes are listed nested, each with a checkbox
  Given Fastmail mailbox "Inbox"
  And Fastmail mailbox "Newsletters" inside "Inbox"
  When the owner opens the mailbox page
  Then the page's top-level ordered list holds "Inbox"
  And an ordered list nested under "Inbox" holds "Newsletters"
  And "Inbox" and "Newsletters" each have an unticked checkbox

Scenario: a mailbox list Fastmail fails is reported
  Given Fastmail answering the mailbox list with an error
  When the owner opens the mailbox page
  Then the page shows "Could not fetch mailboxes from Fastmail."
```

Black-box: the nested listing.

Depends on: Slice 0.

Notes: The fake JMAP server and the first unit tests (for nesting) are built here. Mailboxes nest through JMAP's `parentId`.

### Slice 2: Publish a mailbox's unread mail the first time I tick it

As the owner of one Fastmail account, I need a mailbox's unread mail published when I first tick it, so that its newsletters are in my feed reader from the start.

Out of scope: Mail that arrives later (slice 3).

```gherkin
Scenario: ticking a mailbox publishes its unread mail
  (as in the epic)

Scenario: a first save that Fastmail fails is refused
  (as in the epic)

Scenario: unticking keeps the files
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12"
  When the owner saves the mailbox page with "Newsletters" unticked
  Then the mailbox page shows "Newsletters" unticked
  And every file under "Inbox/Newsletters" is byte-identical to before the save

Scenario: ticking a mailbox again publishes nothing new
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12", then saved unticked
  And unread mail "Weekly digest #14" arrives in "Newsletters"
  When the owner saves the mailbox page with "Newsletters" ticked
  Then "Inbox/Newsletters/initial-archive.xml" holds one entry, "Weekly digest #12"
  And "Inbox/Newsletters/feed.xml" holds no entries
```

Checklist:
- Each entry's title is the mail's subject, its content the HTML body, and its `updated` the received time in UTC.
- Mail with no HTML body is published as its text body with `type="text"`.
- A mailbox with no unread mail at its first save gets an `initial-archive.xml` with no entries.

Black-box: the epic's page pair.

Constraints:
- Events are stored before any file is written, and `initial-archive.xml` is written before `feed.xml`.
- Every command holds the state-directory lock, and output files are written by temporary file and rename.

Depends on: Slice 1.

### Slice 3: Keep my feed current with mail that arrives later

As the owner of one Fastmail account, I need newly arrived unread mail appended when refresh runs, so that new newsletters reach my feed reader.

Out of scope: Moving older items out of `feed.xml` (slice 4).

```gherkin
Scenario: refresh appends mail that arrived since the last check
  (as in the epic)

Scenario: mail a failed refresh missed is appended by the next one
  (as in the epic)

Scenario: mail already published is not appended again
  Given "Newsletters" saved ticked with unread mail "Weekly digest #12"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: mail read before refresh is not appended
  Given "Newsletters" saved ticked while it had no unread mail
  And read mail "Weekly digest #13" arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: an unticked mailbox is not refreshed
  Given "Newsletters" saved ticked while it had no unread mail, then saved unticked
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds no entries

Scenario: a re-ticked mailbox resumes from its last check
  Given "Newsletters" saved ticked while it had no unread mail, then saved unticked
  And unread mail "Weekly digest #13" arrives in "Newsletters"
  And "Newsletters" saved ticked again
  When the owner runs refresh
  Then "Inbox/Newsletters/feed.xml" holds one entry, "Weekly digest #13"
```

Checklist:
- A refresh that fails because Fastmail answered with an error exits non-zero and leaves every file unchanged.

Black-box: the epic's refresh pair.

Constraints:
- Refresh stores its events before it rewrites `feed.xml`.

Depends on: Slice 2.

### Slice 4: Page back through earlier weeks' mail in weekly archives

As the owner of one Fastmail account, I need items from before this week moved into weekly archives, so that my feed stays to the current week while older newsletters stay reachable.

```gherkin
Scenario: prune files last weeks' items in a weekly archive
  (as in the epic)

Scenario: a second prune in the same week changes nothing
  (as in the epic)

Scenario: items from several weeks get one archive each, chained in order
  Given "Weekly digest #13" received 2021-03-03T08:00:00Z in the feed of "Newsletters"
  And "Weekly digest #14" received 2021-03-10T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds one entry, "Weekly digest #13"
  And "Inbox/Newsletters/archive-2021w10.xml" holds one entry, "Weekly digest #14"
  And "Inbox/Newsletters/archive-2021w09.xml" has prev-archive "initial-archive.xml"
  And "Inbox/Newsletters/archive-2021w10.xml" has prev-archive "archive-2021w09.xml"
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w10.xml"

Scenario: a late item joins its week's existing archive
  Given "Newsletters" pruned once, with "Weekly digest #13" in archive-2021w09.xml
  And "Late notice" received 2021-03-04T08:00:00Z in the feed of "Newsletters"
  When the owner runs prune
  Then "Inbox/Newsletters/archive-2021w09.xml" holds "Weekly digest #13" and "Late notice"
  And "Inbox/Newsletters/feed.xml" has prev-archive "archive-2021w09.xml"

Scenario Outline: an item stays or moves by the ISO week it was received in
  Given "Weekly digest #13" received <received> in the feed of "Newsletters"
  And it is <now>
  When the owner runs prune
  Then "Weekly digest #13" is in "<file>"

  Examples:
    | now                       | received                  | file                |
    | 2026-12-07T00:00:00Z      | 2026-12-07T00:00:00Z      | feed.xml            |
    | 2026-12-07T00:00:00Z      | 2026-12-06T23:59:59Z      | archive-2026w49.xml |
    | 2026-12-07T00:30:00+02:00 | 2026-12-06T23:00:00Z      | feed.xml            |
    | 2026-12-06T21:00:00-05:00 | 2026-12-06T23:00:00Z      | archive-2026w49.xml |
    | 2026-12-07T10:00:00Z      | 2026-12-06T21:00:00-05:00 | feed.xml            |
    | 2026-12-07T10:00:00Z      | 2026-12-07T00:30:00+02:00 | archive-2026w49.xml |
    | 2027-01-05T12:00:00Z      | 2026-12-31T12:00:00Z      | archive-2026w53.xml |
    | 2026-12-07T10:00:00Z      | 2021-01-02T12:00:00Z      | archive-2020w53.xml |
```

Black-box: the epic's prune pair.

Constraints:
- Prune stores its events, then writes its archives, then rewrites `feed.xml`.

Depends on: Slice 3.

## Dependency summary

Slice 0 → Slice 1 → Slice 2 → Slice 3 → Slice 4, all serial. Slices 2–4 share the event log and `feed.xml`, and slice 4 needs refresh's items.

---

## Questions

**t84:** Do you approve the epic and the five stories as drafted? Name any line to change by its story and scenario.

**t85:** What file name should I write this to? I'd pick `fastmail-feeds-stories.md` in the working directory.

## Turn 5 (owner)

t84: Approved as drafted, and the calls t72–t83 stand. t85: Write it all to one markdown file, `fastmail-feeds-stories.md` in the working directory.

## Turn 6 (session)

The design and stories are written to `fastmail-feeds-stories.md` in the working directory.

The file has the epic, the verification, the architecture design and five stories, written in order:
- **Slice 0:** the binary builds, serves its page, and the Playwright suite can load it.
- **Slice 1, the walking skeleton:** your Fastmail mailboxes listed on the page, nested, each with a checkbox.
- **Slice 2:** ticking a mailbox publishes its unread mail.
- **Slice 3:** refresh appends mail that arrives later.
- **Slice 4:** prune moves earlier weeks into weekly archives.

The order is strictly serial, because slices 2–4 all write the event log and `feed.xml`.

Every design line says who made the decision: your answer by thread number, your prompt's words, the strategy step it rests on, or "the session's pick" for builder's choices. Nothing is left open, so the "Assumptions made in the user's absence" and "Open decisions for the user" sections both say none.

There are two differences from the draft you approved:
- Where the draft said "(as in the epic)", the epic's scenarios are now copied out in full inside slices 2–4. The wording is unchanged; it just means each story can be read on its own.
- Stories refer to each other by title instead of by slice number, as the filing rules ask.

I couldn't run the `workflow:feedback` pass before showing you the stories, because this session has no tool for it. So there's no feedback counts line.

## Turn 6 (owner)

DONE

