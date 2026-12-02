# Session V01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the session phases and the strategy index. The working directory has no code, so the facts come from your prompt. Before the design, I need the **Goal**.

**t1: Who is the actor, and why do they want this?** This is my guess at the story sentence:

> As a **Fastmail user who reads through a feed reader**, I need **the unread mail in the folders I pick published as an Atom feed**, so that **I can read that mail in my feed reader instead of my mail client**.

Please correct the role and the "so that". I need one reason for the outcome. If there are two (for example, "read it in the feed reader" and "keep a permanent weekly archive of it"), tell me which one this feature serves. The other becomes a second feature.

**t2: Exit test.** In one sentence, what is true once this ships that isn't true today?

**t3: Out of scope.** These are the lines I'd propose. Tell me which to keep, strike or change:
- Serving the output directory over HTTP. The service writes files, and something else publishes them.
- More than one Fastmail account per service instance.
- Sending, replying to or otherwise composing mail.
- Attachments in feed entries. An entry carries the message text and none of its attachments.
- Restricting who can open the checkbox page. It's assumed to run on a trusted host or network.

I've deliberately left some questions out of this list: whether the service changes anything in Fastmail (marking mail read, for example), and what marks an email as already handled. Those are part of the architecture phase, and I'll ask them there.

## Turn 1 (owner)

t1: The role is right. The reason is to read that mail in my feed reader instead of my mail client. The weekly archive is only there to keep feed.xml small, so it serves the same reason and isn't a second feature.

t2: Unread mail from the folders I pick shows up in my feed reader, and new mail keeps arriving there after each refresh.

t3: Keep all five lines as written.

## Turn 2 (session)

Now **Verification**. First, the calls the prompt and the strategies settle. Each one stands on its source, and you can redirect any of them by its number:

- t4 (call): Every E2E test stubs Fastmail's JMAP API at the network boundary, and the implementer picks how, because the prompt says "E2E tests MUST NOT hit Fastmail — use captured/mocked JMAP responses (do not prescribe a specific mocking tool; let the agent choose its approach)".
- t5 (call): The E2E tests judge the result by the files written to the output directory, because the prompt says "Creates initial-archive.xml (Atom feed with all unread) and feed.xml (empty, with prev-archive pointing to initial-archive.xml)".
- t6 (call): Unit tests are written in Go and run with `go test`, because the prompt says "Build a Go service" and "Unit tests for the core logic".
- t7 (call): The prune's one-week decision is unit-tested by passing "now" and the entries' times in as data, because of time-in-tests#how-tests-get-times.
- t8 (call): Each refresh and each prune reads the clock once and passes that instant to every decision it makes, because of time-in-tests#clock-in-coordination-only.

Next, the questions. I need an answer to each.

**t9: Which language for the E2E tests?** The main language is **Go**, using the community `playwright-go` bindings. The alternative is **TypeScript with `@playwright/test`**, the official runner. It comes with fixtures, per-test isolation, parallel workers, traces and codegen, which keeps a browser suite easier to work in as it grows. The cost is a Node toolchain next to Go. My pick is TypeScript, because you asked for Playwright and that's where its tooling lives.

**t10: How are refresh and prune started?**
- (a) Buttons on the same web page, which POST to the service. A scheduler can POST to them as well.
- (b) CLI subcommands (`refresh`, `prune`), run by cron.
- (c) Both.

My pick is (a). It keeps one kind of entry point, and Playwright can drive the whole flow.

**t11: What does the feed-reader user do with an entry next?** My guess is that they read the message in the reader, and the entry's link opens that message in Fastmail's web app. That would make the entry carry the subject as its title, the sender as its author, the received time and the message body (HTML if there is one, otherwise text), plus a link to the message in Fastmail. Is that what you do with an entry?

**t12: What does the user do next with a folder they've ticked, and what happens when they untick it?**
- (a) Refresh stops reading it, and its files stay where they are.
- (b) Its output directory is deleted.

Also: if they tick it again later, is that a new "first save" that fetches all unread mail again, or does it carry on from where it stopped? My pick is (a), and re-ticking carries on from its last check.

**t13: "Older than 1 week" is measured from what?**
- (a) The email's received time in Fastmail.
- (b) The time refresh added it to feed.xml.

My pick is (a). It's a fact about the mail, and it doesn't depend on when refresh happened to run.

**t14: Which ISO week names the archive, and what does a second prune in the same week do?** I read "feed.xml always points to the current week" as: the archive is named for the week the prune runs in. A second prune in the same week then adds its entries to that week's archive. That archive keeps its prev-archive, and feed.xml's prev-archive stays as it is. The alternative is to name each archive for the week of the entries it holds, which could produce several archives in one prune. My pick is the first.

**t15: What does a prune with nothing older than a week do?**
- (a) It writes nothing.
- (b) It creates an empty archive for the week and links it into the chain anyway, so that feed.xml always points to this week's archive.

My pick is (a).

**t16: Does a folder's feed include mail from its child folders?** My pick is no: each selected folder has its own feeds with only its own mail. A parent directory is created only to hold a selected child.

**t17: Which unhappy path goes in the E2E pair?** These are the top two, both "data lost" from your point of view, because the mail never reaches your reader:
- (a) **Refresh misses mail.** An email that arrives just around a refresh is never added to feed.xml. Nobody notices, and nothing later puts it back.
- (b) **Prune breaks the chain.** Entries are removed from feed.xml, but the archive or the prev-archive link isn't written correctly, so the reader can no longer reach them.

My pick is (a). It is silent and permanent, while (b) can be checked from the files.

Once t9 to t17 are answered, I'll draft the happy path for your approval and move on to the architecture questions.

## Turn 2 (owner)

t4–t8: Agreed, keep them as stated.
t9: TypeScript with `@playwright/test` is fine.
t10: (c) Both. Buttons for manual use, and CLI subcommands for cron.
t11: Yes. Title is the subject, author is the sender, plus the received time, the body (HTML, falling back to text) and a link to open it in Fastmail.
t12: (a). Files stay, and re-ticking carries on from its last check.
t13: (a) The received time.
t14: Your pick. The archive is named for the week the prune runs, and a second prune that week appends to it.
t15: (a) Write nothing.
t16: No. Each folder holds only its own mail.
t17: (a) Refresh misses mail.

## Turn 3 (session)

All answered. Refresh and prune can now be reached two ways, so the feature has **two boundaries**: the web page and the CLI. Mailbox selection is only on the page.

- t18 (call): The web page and the CLI each get one happy and one unhappy E2E scenario, because of t10 and testing__black-box-integration#one-happy-one-unhappy.
- t19 (call): The CLI's E2E tests live in the same `@playwright/test` suite and run the service binary as a child process, because the session's pick: one E2E suite, one harness.
- t20 (call): E2E tests that touch the one-week rule use emails received years before any run date, with the real clock, because of time-in-tests#how-tests-get-times.
- t21 (call): The unhappy path at both boundaries is a refresh that would miss mail, because of t17.

**t22: Do you approve this E2E pair?** Fastmail is stubbed (t4), and the result is judged from the output directory (t5).

```gherkin
# Web page boundary
Scenario: a folder ticked for the first time is published with its unread mail
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" holds unread email E1 "Weekly digest" from "news@example.com" received 2020-03-04T10:00:00Z
  When the reader ticks "Newsletters" on the mailbox page and saves
  Then Inbox/Newsletters/initial-archive.xml holds one entry titled "Weekly digest" by "news@example.com"
  And Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/feed.xml has a prev-archive link to initial-archive.xml

Scenario: Refresh publishes mail that reached the folder after its last check, whatever its received time
  Given "Newsletters" was saved with E1 published
  And email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

# CLI boundary
Scenario: refresh from the command line publishes new mail
  Given "Newsletters" was saved with E1 published
  And email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When cron runs the refresh command
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"

Scenario: refresh from the command line publishes mail that reached the folder after its last check, whatever its received time
  (as the second scenario, with the refresh command as the When)
```

The unhappy scenario gives E2 a received time *earlier* than the last check. That way, an implementation that only asks for "received after the last check" fails, which is exactly the miss you ranked top. Once you approve, I'll move on to the architecture questions.

## Turn 3 (owner)

t22: Yes, approved. Go ahead with the architecture questions.

## Turn 4 (session)

I've read the rules this phase draws on. Here are the **Architecture** calls (any of them can be redirected by number), followed by the questions I need answered before drafting.

**Capabilities and packages**
- t23 (call): Following the folders the reader picked is a capability, because domain-first-packaging#identify-domains.
- t24 (call): Publishing Atom feeds and their archive chain is a capability, because domain-first-packaging#identify-domains.
- t25 (call): Reading mail from Fastmail is a capability, because domain-first-packaging#identify-domains.
- t26 (call): The mail capability wraps JMAP, so no JMAP type appears outside it, because domain-first-packaging#wrap-external-at-boundary.
- t27 (call): Save, refresh and prune are coordinated in the binary's command package, which imports the capabilities while none of them imports another, because domain-first-packaging#no-sibling-domain-imports.

**Logic apart from collaborators**
- t28 (call): Every decision on data is a pure function in a capability package, with no Fastmail, file or clock access, because compute-or-coordinate#logic-apart-from-collaborators.
- t29 (call): Coordinators receive every collaborator already set up, the clock included, because testing__unit#collaborators-received-set-up.

**Ownership**
- t30 (call): The following capability owns which folders are selected, and refresh and prune only read it, because boundary-communication#single-owner.
- t31 (call): The feeds capability owns the content of every feed and archive file, and coordinators write files only from what it returns, because boundary-communication#single-owner.
- t32 (call): A lock file in the state directory lets only one save, refresh or prune write at a time, because the session's pick: page and CLI share files.

**Replay**
- t33 (call): Events are stored in one append-only JSON Lines file, because tenets/design-for-replay.md, Small systems too.
- t34 (call): The event file lives in a state directory apart from the output directory, because the session's pick: output may be published.
- t35 (call): Every run stores its event before writing any file, because design-for-replay#act-only-after-stored.
- t36 (call): After a first save's event is stored, the run writes initial-archive.xml, because design-for-replay#act-only-after-stored.
- t37 (call): A first save writes feed.xml after initial-archive.xml, because the session's pick: link target exists first.
- t38 (call): After a refresh's event is stored, the run rewrites feed.xml, because design-for-replay#act-only-after-stored.
- t39 (call): After a prune's event is stored, the run writes the week's archive file, because design-for-replay#act-only-after-stored.
- t40 (call): A prune rewrites feed.xml after the archive file, because the session's pick: link target exists first.
- t41 (call): The file writer records the last event it finished, and a second run writes only from later events, because design-for-replay#outside-effect-once-per-event.
- t42 (call): Each file is written under a temporary name and renamed into place, because the session's pick: readers never see half files.

**Clock**
- t43 (call): The one-week age and the archive's ISO week are computed in UTC, because utc-computation#utc-unless-one-zone-matters.

**Technical choices**
- t44 (call): Feed and archive documents follow RFC 5005 archived feeds, because the prompt says "prev-archive".
- t45 (call): prev-archive links are relative file names, because the prompt says "prev-archive pointing to initial-archive.xml".
- t46 (call): Fastmail's JMAP session URL is a setting that defaults to Fastmail's own, because of t4.
- t47 (call): Settings are flags with environment-variable fallbacks, because the session's pick: usual for cron and services.
- t48 (call): The binary is `mailfeed`, with subcommands `serve`, `refresh` and `prune`, because the session's pick: short, says what it does.
- t49 (call): The week in an archive name is two digits, as in archive-2026w05.xml, because the session's pick: names sort in order.
- t50 (call): Entries are ordered newest received first, because the session's pick: readers sort anyway.
- t51 (call): Each entry's Atom id is a tag URI built from the JMAP email id, because the session's pick: stable across rewrites.
- t52 (call): A selected child whose parent isn't selected gets the parent's directory with no feed files in it, because of t16.

**First slices**
- t53 (call): There is a slice 0 that builds the new Go binary and the Playwright suite and shows the served page answering, because thin-vertical-slice#needs-slice-zero.
- t54 (call): The feature is cut by part, with each trigger of each job as its own vertical slice, because thin-vertical-slice#one-slice-not-split.
- t55 (call): Publishing on first save is cut again by what the reader does: first seeing and keeping the folder ticks, then publishing on first save, because thin-vertical-slice#one-slice-not-split.

The cut, all vertical apart from slice 0: 0 the binary answers · 1 see and keep ticks (the walking skeleton) · 2 publish on first save · 3 refresh from the page · 4 refresh from the CLI · 5 prune from the page · 6 prune from the CLI. Size reason for t55: about 1,400 changed lines uncut, against about 500.

**Questions. I need an answer to each.**

**t56: The package name for "which folders are followed".** Candidates:
- `selection`: it matches your word "selected". It misleads by sounding like UI state.
- `subscription`: it stresses ongoing following. It misleads because JMAP mailboxes have their own `isSubscribed` flag.
- `following`: it stresses intent. It's awkward as a package name.
- `watchlist`: it stresses the list. It misleads by implying alerts.

I'd pick `selection`, with exports `selection.Folder` and `selection.Save` (domain-first-packaging#name-for-domain).

**t57: The package name for "the published feeds and their archive chain".** Your prompt uses "feed" for both feed.xml and any Atom document, so I'm listing candidates:
- `feed`: it's what the reader subscribes to. It misleads slightly because archives are feeds too.
- `archive`: it stresses the chain. It hides the live document.
- `syndication`: it stresses publishing. It's long and technical.
- `publication`: it means output for readers. It's vague.

I'd pick `feed`, with exports `feed.Document`, `feed.Entry` and `feed.Prune`.

**t58: The package name for "mail read from Fastmail".** Candidates:
- `mail`: it stresses messages.
- `mailbox`: it stresses folders. It undersells the messages.
- `fastmail` or `jmap`: these name the supplier, not the responsibility.

I'd pick `mail`, with exports `mail.Message` and `mail.Box` (not `mail.Mailbox`, per domain-first-packaging#exports-extend-package-name).

**t59: Acknowledgement. Does the feature change anything in Fastmail, and what marks an email as handled?**
- (a) Nothing in Fastmail changes. An email is handled once a stored event names its id for that folder, and refresh publishes any id in the folder that no event names yet.
- (b) Mark it read in Fastmail after feed.xml is written.
- (c) Add a custom keyword such as `$published` in Fastmail.

My pick is (a). It's read-only, and it catches mail moved in with an old received time (your t17).

**t60: No copy.** Assuming (a) in t59, events keep only each email's id and what was decided, never its content. The entry's subject, sender and body are fetched from Fastmail by id when a file is written. A second run after a crash fetches again by id and decides nothing anew. There's nothing Fastmail can't give back while the email exists, so I'm not offering a copying option. Do you accept no copy?

**t61: Losses. Please accept each of these in your own words, or reject it.**
- (a) If you delete an email, or move it out of the folder, before its file is written, it never appears in the feed.
- (b) Does Fastmail remove or change mail on its own in the folders you'll follow (Trash or Spam auto-purge, retention, rules)? If so, those emails can go missing the same way.
- (c) If the output files are lost and rebuilt from events, emails no longer in Fastmail can't be rebuilt.

**t62: Kept offset.** Each email's Date header carries the sender's own offset, which is a time a reader may care about (utc-computation#keep-offset-people-read). Do entries keep it, for example as "sent 09:14 +02:00", or do they carry only the received time in UTC as t11 has it? My pick is received time only.

**t63: Does refresh publish an email that is new to the folder but already read?** For example, you read it on your phone before the refresh ran.
- (a) Yes. After the first save, everything new to the folder is published.
- (b) No. Only unread mail is published, as on first save.

My pick is (a). Otherwise mail you open in Fastmail first vanishes from the feed.

**t64: What happens when Fastmail fails during a save or a refresh** (network error, 5xx, rejected token)?
- (a) No retry within the run. Nothing is stored and no file changes. The page shows the error, and the CLI exits non-zero with it. Cron's next run tries again.
- (b) Retry network errors and 5xx a few times before failing.

My pick is (a).

**t65: What happens when a followed mailbox is renamed or deleted in Fastmail?**
- (a) Its output path stays as it was at first save. A deleted mailbox is skipped by refresh and reported.
- (b) The output path follows renames.

My pick is (a). Renaming would break your reader's subscription URL.

**t66: Do you know the URL form Fastmail's web app uses to open a message?** My guess is `https://app.fastmail.com/mail/<mailbox>/<emailId>`. If you don't know, the implementer will look it up.

## Turn 4 (owner)

t56: `selection` is fine.
t57: `feed` is fine.
t58: `mail` is fine.
t59: (a), read-only; nothing changes in Fastmail.
t60: Yes, I accept no copy.
t61: (a) Accepted: if I delete or move it before the file is written, I don't want it in the feed anyway. (b) Yes, Trash and Spam auto-purge after 30 days, but I won't follow those folders, so I accept that loss. (c) Accepted: if it's gone from Fastmail, I don't need it rebuilt.
t62: Received time only.
t63: (a), publish everything new to the folder after the first save.
t64: (a), no retry; cron tries again.
t65: (a), keep the path from first save; skip and report deleted mailboxes.
t66: Your guess looks right, but have the implementer confirm it.

## Turn 5 (session)

Everything in phase 3 is answered. Six more calls fall out of your answers:

- t67 (call): The first save's event records every id in the folder, read or unread, so only mail that arrives later counts as new, because of t63.
- t68 (call): Each run fetches from Fastmail everything it will write before it stores its event, because of t64.
- t69 (call): A published email's event keeps its id and its received time, because of t13.
- t70 (call): An entry exactly one week old stays in feed.xml, because the prompt says "older than 1 week".
- t71 (call): Prune skips unticked folders, because of t12: "Files stay".
- t72 (call): A CLI refresh that skips a deleted mailbox reports it on stderr and exits 0, because the session's pick: a skip isn't a failure.
- t73 (call): Each feed's title is its mailbox path, as in "Inbox/Newsletters", because the session's pick: it matches the directory.

Dependencies: 0 → 1 → 2 → 3, then 3 → 4 and 3 → 5, then 4 + 5 → 6. Stories 4 and 5 can run in parallel: 4 owns the CLI dispatch and 5 owns the page's handlers.

I couldn't load `workflow:feedback` in this environment, so there's no counts line for it.

Here are the draft stories. The epic will hold the design and calls t4–t73 with their sources.

---

**0. Serve the mailfeed page from a built binary**
Slice 0. For whoever runs the service: proves that the new Go binary builds, starts with `serve` and answers a browser driven by the Playwright suite. No business work.
Acceptance:
- `mailfeed serve`, started by the Playwright suite, answers GET / with 200 and a page titled "mailfeed"
- `go test ./...` passes in the repository

Black-box: the page answers.

**1. See my Fastmail folders nested and keep the ones I tick**
Slice 1, the walking skeleton. As a Fastmail user who reads through a feed reader, I need to pick folders from my Fastmail mailbox tree, so that I can read that mail in my feed reader instead of my mail client.
Out of scope: publishing anything (story 2).
```gherkin
Background:
  Given Fastmail has mailbox "Inbox"
  And mailbox "Newsletters" under "Inbox"

Scenario: the mailbox tree is shown nested
  When the reader opens the mailbox page
  Then "Newsletters" has a checkbox in an <ol> inside the list item of "Inbox"
  And "Inbox" has a checkbox in the top-level <ol>
  And every checkbox is unticked

Scenario: a saved tick is kept
  When the reader saves the page with "Newsletters" ticked
  Then the mailbox page, opened again, shows "Newsletters" ticked

Scenario: a saved untick is kept
  Given "Newsletters" was saved ticked
  When the reader saves the page with "Newsletters" unticked
  Then the mailbox page, opened again, shows "Newsletters" unticked
```
- When Fastmail refuses the API token, the mailbox page shows an error naming Fastmail and no checkboxes

Black-box: a saved tick is kept.

**2. Publish a folder's unread mail the first time I tick it**
Same sentence as the epic. Depends on 1.
```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" holds unread email E1 "Weekly digest" from "news@example.com" received 2020-03-04T10:00:00Z
  And "Newsletters" holds read email E0 "Already read" received 2020-03-02T10:00:00Z

Scenario: the first save publishes the unread mail into the initial archive
  When the reader saves the page with "Newsletters" ticked
  Then Inbox/Newsletters/initial-archive.xml holds one entry titled "Weekly digest" by "news@example.com"
  And Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/feed.xml has a prev-archive link to initial-archive.xml

Scenario: ticking a folder again does not publish it again
  Given "Newsletters" was published and later saved unticked
  And unread email E5 "While away" received 2020-04-01T10:00:00Z arrived in "Newsletters" after that
  When the reader saves the page with "Newsletters" ticked
  Then Inbox/Newsletters/initial-archive.xml holds no entry titled "While away"
  And Inbox/Newsletters/feed.xml holds no entries

Scenario: a Fastmail failure during the first save changes nothing
  Given Fastmail is failing
  When the reader saves the page with "Newsletters" ticked
  Then the page shows an error naming Fastmail
  And no directory Inbox/Newsletters exists
  And the mailbox page, opened again, shows "Newsletters" unticked

Scenario Outline: an entry carries the HTML body, falling back to text
  Given "Newsletters" holds unread email E7 with <body>
  When the reader saves the page with "Newsletters" ticked
  Then the entry of E7 has content of type <type> holding "<content>"

  Examples:
    | body                                     | type | content   |
    | HTML "<p>Hi</p>" and text "Hi"           | html | <p>Hi</p> |
    | text "Hi only" and no HTML               | text | Hi only   |
```
- Each entry's link is `https://app.fastmail.com/mail/<mailbox>/<emailId>` for its message
- Each entry's updated time is the email's received time in UTC
- initial-archive.xml is marked as an RFC 5005 archive and links to feed.xml as current

Black-box: the first save (the epic's web-page happy path).
Notes: Confirm Fastmail's message URL form against the web app before relying on it (t66).

**3. Get mail that reached a followed folder since its last check**
Same sentence. Depends on 2.
```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario Outline: mail new to the folder is published, read or not
  Given <state> email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"
  And Inbox/Newsletters/initial-archive.xml holds only the entry titled "Weekly digest"

  Examples:
    | state  |
    | unread |
    | read   |

Scenario: mail moved in with an earlier received time is published
  Given email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

Scenario: a published email is not published twice
  Given a refresh published E3 "Next issue"
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds exactly one entry titled "Next issue"

Scenario: mail already read at the first save is never published
  Given read email E0 "Already read" was in "Newsletters" at the first save
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entry titled "Already read"

Scenario: an unticked folder is not refreshed and its files stay
  Given "Newsletters" was saved unticked
  And email E3 "Next issue" arrived in "Newsletters" after that
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entries
  And Inbox/Newsletters/initial-archive.xml holds the entry titled "Weekly digest"

Scenario: a re-ticked folder carries on from its last check
  Given "Newsletters" was saved unticked
  And email E5 "While away" arrived in "Newsletters" after that
  And "Newsletters" was saved ticked again
  When the reader presses Refresh on the mailbox page
  Then Inbox/Newsletters/feed.xml holds an entry titled "While away"

Scenario: a deleted mailbox is skipped and reported
  Given "Newsletters" was deleted in Fastmail
  When the reader presses Refresh on the mailbox page
  Then the page reports "Newsletters" as skipped because it is no longer in Fastmail
  And Inbox/Newsletters/feed.xml is unchanged

Scenario: a Fastmail failure during refresh changes nothing
  Given email E3 "Next issue" arrived in "Newsletters" after that save
  And Fastmail is failing
  When the reader presses Refresh on the mailbox page
  Then the page shows an error naming Fastmail
  And Inbox/Newsletters/feed.xml holds no entries
```
Black-box: the mail moved in with an earlier received time (the epic's web-page unhappy path).

**4. Let cron refresh my feeds**
Same sentence. Depends on 3.
```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario: refresh from the command line publishes new mail
  Given email E3 "Next issue" received 2020-03-11T10:00:00Z arrived in "Newsletters" after that save
  When cron runs `mailfeed refresh`
  Then Inbox/Newsletters/feed.xml holds an entry titled "Next issue"

Scenario: refresh from the command line publishes mail moved in with an earlier received time
  Given email E2 "Late arrival" received 2020-03-01T09:00:00Z was moved into "Newsletters" after that save
  When cron runs `mailfeed refresh`
  Then Inbox/Newsletters/feed.xml holds an entry titled "Late arrival"

Scenario: a Fastmail failure fails the command
  Given Fastmail is failing
  When cron runs `mailfeed refresh`
  Then the command exits non-zero
  And stderr names Fastmail
  And Inbox/Newsletters/feed.xml holds no entries

Scenario: a deleted mailbox is reported without failing
  Given "Newsletters" was deleted in Fastmail
  When cron runs `mailfeed refresh`
  Then the command exits 0
  And stderr reports "Newsletters" as skipped because it is no longer in Fastmail
```
Black-box: the first two scenarios (the epic's CLI pair).

**5. Keep feed.xml to this week by moving older entries into a weekly archive**
Same sentence. Depends on 3.
```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published

Scenario: the first prune starts the weekly chain
  Given Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z
  When the reader presses Prune on the mailbox page
  Then Inbox/Newsletters/feed.xml holds no entries
  And feed.xml's prev-archive names archive-<ISO year>w<ISO week>.xml for the week the prune ran
  And that archive holds the entry titled "Next issue"
  And that archive's prev-archive is initial-archive.xml

Scenario Outline: only entries older than one week move
  Given it is 2026-12-02T12:00:00Z
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received <received>
  When the reader presses Prune on the mailbox page
  Then the entry titled "Next issue" is in <file>

  Examples:
    | received             | file                |
    | 2026-11-25T12:00:00Z | feed.xml            |
    | 2026-11-25T11:59:59Z | archive-2026w49.xml |
    | 2026-12-01T09:00:00Z | feed.xml            |

Scenario Outline: the archive is named for the UTC ISO week the prune runs in
  Given it is <now>
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z
  When the reader presses Prune on the mailbox page
  Then feed.xml's prev-archive is "<file>"

  Examples:
    | now                       | file                |
    | 2026-12-07T01:30:00+02:00 | archive-2026w49.xml |
    | 2026-12-06T21:00:00-05:00 | archive-2026w50.xml |
    | 2027-01-01T12:00:00Z      | archive-2026w53.xml |
    | 2026-01-05T12:00:00Z      | archive-2026w02.xml |

Scenario: a second prune in the same week adds to that week's archive
  Given a prune at 2026-12-01T12:00:00Z moved E3 "Next issue" into archive-2026w49.xml
  And Inbox/Newsletters/feed.xml holds E6 "Older still" received 2020-04-01T10:00:00Z
  And it is 2026-12-04T12:00:00Z
  When the reader presses Prune on the mailbox page
  Then archive-2026w49.xml holds the entry titled "Next issue"
  And archive-2026w49.xml holds the entry titled "Older still"
  And archive-2026w49.xml's prev-archive is initial-archive.xml
  And feed.xml's prev-archive is archive-2026w49.xml

Scenario: a prune in a later week links the new archive to the previous one
  Given a prune at 2026-12-01T12:00:00Z created archive-2026w49.xml
  And Inbox/Newsletters/feed.xml holds E6 "Older still" received 2020-04-01T10:00:00Z
  And it is 2026-12-09T12:00:00Z
  When the reader presses Prune on the mailbox page
  Then archive-2026w50.xml holds the entry titled "Older still"
  And archive-2026w50.xml's prev-archive is archive-2026w49.xml
  And feed.xml's prev-archive is archive-2026w50.xml

Scenario: a prune with nothing older than a week writes nothing
  Given it is 2026-12-02T12:00:00Z
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2026-12-01T09:00:00Z
  When the reader presses Prune on the mailbox page
  Then no archive-*.xml file exists in Inbox/Newsletters
  And feed.xml's prev-archive is initial-archive.xml
```
- Each weekly archive is marked as an RFC 5005 archive and links to feed.xml as current
- A Fastmail failure during a prune shows an error naming Fastmail and leaves every file in Inbox/Newsletters unchanged
- An unticked folder's files are unchanged by a prune

Black-box: the first prune starts the weekly chain.

**6. Let cron prune my feeds**
Same sentence. Depends on 4 and 5.
```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And "Newsletters" was saved ticked with E1 "Weekly digest" published
  And Inbox/Newsletters/feed.xml holds E3 "Next issue" received 2020-03-11T10:00:00Z

Scenario: prune from the command line moves older entries
  When cron runs `mailfeed prune`
  Then Inbox/Newsletters/feed.xml holds no entries
  And feed.xml's prev-archive names an archive holding the entry titled "Next issue"

Scenario: a Fastmail failure fails the command
  Given Fastmail is failing
  When cron runs `mailfeed prune`
  Then the command exits non-zero
  And Inbox/Newsletters/feed.xml holds the entry titled "Next issue"
```
Black-box: prune from the command line moves older entries.

---

The epic's verification notes:
- Fastmail is stubbed at the network boundary, and the implementer picks the mechanism (t4).
- The Playwright suite builds and starts `mailfeed`, pointing its JMAP session URL setting at the stub (t46).
- Black-box data is dated 2020 with the real clock (t20). Scenarios with "it is …" are proven in Go unit tests that pass "now" in.

**t74: Do you approve these stories, or what should change?**

**t75: What should the markdown file be called?** I'd suggest `mailfeed-stories.md` in the working directory.

## Turn 5 (owner)

t74: Approved as written.
t75: `mailfeed-stories.md` in the working directory is fine. Put the design, the calls with their sources, and all the stories in that one markdown file.

## Turn 6 (session)

I've written `mailfeed-stories.md` in the working directory. It holds the epic, the design and all seven stories you approved. Every decision is listed with who made it: the strategy step, your thread answer, or "the session's pick" for small builder choices you can still override.

- **Epic:** your story sentence, the exit test, and the five out-of-scope lines you kept. Both "Assumptions made in the user's absence" and "Open decisions for the user" are empty, because you answered every question.
- **Verification:** the two boundaries (the web page and the CLI) and the E2E pair you approved. E2E tests use TypeScript with `@playwright/test`, unit tests use Go with `go test`, and Fastmail is always stubbed. Test data is dated 2020 against the real clock, and the one-week and ISO-week rules are tested in Go unit tests that pass "now" in.
- **Architecture:**
  - The packages are `selection`, `feed` and `mail`, coordinated by the `mailfeed` command.
  - Events go in a JSON Lines file, and each run stores its event before writing any file.
  - Nothing changes in Fastmail. Events keep only email ids, and the losses you accepted are recorded in your words.
  - Times are in UTC.
  - Slice 0 comes first, then six slices, each crossing every layer.
- **Stories:**
  1. Serve the mailfeed page from a built binary (slice 0)
  2. See my Fastmail folders nested and keep the ones I tick (the walking skeleton)
  3. Publish a folder's unread mail the first time I tick it
  4. Get mail that reached a followed folder since its last check
  5. Let cron refresh my feeds
  6. Keep feed.xml to this week by moving older entries into a weekly archive
  7. Let cron prune my feeds
- **Dependencies:** the chain is serial up to "Get mail…". After that, the cron refresh story and the prune story can run in parallel, and the cron prune story lands after both.

The "Get mail…" story has eight scenarios, which is over the usual five. It stays one story because a slice isn't split by rule.

I couldn't load `workflow:feedback` here, so the message that showed you the stories didn't have its counts line.

## Turn 6 (owner)

DONE

