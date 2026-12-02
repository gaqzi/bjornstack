# Session T03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory: it has no `go.mod` and no `README.md`, so this looks like a new project with no code to read. Everything below comes from your prompt and your answers.

We're in phase 1, Goal. Before slicing anything I need the feature as one sentence: who it's for, what it lets them do, and why. Please answer each thread as "t<n>: …".

**t1: Who is the actor?** Options I see:
- (a) you, as a Fastmail account holder who reads some mail (newsletters, lists) in a feed reader;
- (b) anyone who runs the service for their own account;
- (c) several people sharing one instance.

I'd pick (a): one person and their own account. Which is it?

**t2: Why do you want this?** I need the single reason that remains after you keep asking "why". Some candidates:
- (a) read newsletters and list mail in your feed reader, not your inbox;
- (b) keep a durable archive of that mail outside Fastmail;
- (c) share those folders as a feed with someone else.

I'd pick (a). The archive chain (`prev-archive`, weekly files) would then be a check on that capability rather than its own reason. What is your reason, in your words?

**t3: Who or what reads the output?** Options:
- (a) a feed reader that reads the files from disk or a sync folder;
- (b) a feed reader that fetches them over HTTP, so the service, or something in front of it, serves the output dir;
- (c) a static host you publish the output dir to.

I'd pick (b) because it fits RFC 5005 archive links best, but your prompt only says "output dir". Which is it?

**t4: How do refresh and prune run?**
- (a) a button or endpoint in the same web UI;
- (b) CLI subcommands you put on a schedule (cron or launchd);
- (c) both.

I'd pick (c): CLI subcommands for the schedule, plus buttons so Playwright can drive the whole flow from the page. Which do you want?

**t5: Exit test.** In one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: (a), just me with my own Fastmail account.
t2: (a), I want to read newsletters and list mail in my feed reader, not my inbox.
t3: (b), my feed reader fetches the files over HTTP, so the service serves the output dir.
t4: (c), CLI subcommands I can schedule, plus buttons in the web UI.
t5: My selected Fastmail folders show up as an RFC 5005 archived Atom feed in my reader, and new mail appears after each refresh.

## Turn 2 (session)

That gives us the Goal sentence:

> As a Fastmail account holder who reads newsletters in a feed reader, I need my chosen Fastmail folders published as an Atom feed, so that I read newsletters and list mail in my feed reader, not my inbox.

The exit test is your t5 answer. This work builds code, so the architecture phase will run after verification.

**Phase 2: Verification.** First, the calls. Each one is settled by your prompt or an earlier answer; reply "t<n>: …" to rework any of them.

- t6 (call): The E2E happy and unhappy paths drive the mailbox page in a browser through Playwright, because the prompt's "E2E tests with Playwright that verify the full flow works".
- t7 (call): The E2E tests judge the result by fetching `feed.xml` and the archive files over HTTP from the service, because t3.
- t8 (call): The E2E tests replace Fastmail with a local stand-in that answers the JMAP session and API calls with captured responses, and the implementer picks the tool, because the prompt's "use captured/mocked JMAP responses (do not prescribe a specific mocking tool; let the agent choose its approach)".
- t9 (call): The `refresh` and `prune` CLI subcommands are a second feature boundary with their own happy/unhappy pair, run as commands with the output read afterwards, because t4.
- t10 (call): The unit tests are written in Go with `go test`, because the prompt's "Build a Go service" and "Unit tests for the core logic".

Then four questions, each needing your answer:

**t11: Which language are the Playwright tests in?** The service is in Go.
- (a) Go, using playwright-go. One toolchain, and the stand-in JMAP server and the service can start inside the Go test. The cost is that playwright-go is a community port.
- (b) TypeScript, using `@playwright/test`. This is Playwright's own runner, with fixtures, parallel workers and the trace viewer, so the suite stays easier to work in as it grows. The cost is a second toolchain.

I'd pick (a): this suite will hold only a handful of scenarios. Which do you want?

**t12: What do you do with each feed entry (one email) once it's in your reader?**
- (a) Read the whole message in the reader. The HTML body is the entry's content, the subject is its title and the sender is its author.
- (b) Read a short summary, then follow a link to open the message in Fastmail.
- (c) Both: the full body plus a link back to Fastmail.

I'd pick (a): Fastmail has no documented, stable per-message web URL to link to. Which is it?

**t13: Which week names an archive file, and what does `feed.xml` hold after a prune?** Your prompt says both "older than 1 week" and "feed.xml always points to the current week", and those disagree near a week boundary. Options:
- (a) Prune cuts at the start of the current ISO week. `feed.xml` keeps only this week's entries. Each earlier week's entries go into that week's own `archive-<ISO year>w<ISO week>.xml`, and the archives are chained in date order. If you skip prune for three weeks, you get three files.
- (b) Prune cuts at now minus 7 days. Everything it moves goes into one file named for the week the prune ran.
- (c) Prune cuts at now minus 7 days, but each moved entry goes into the file for its own week.

I'd pick (a). Each file then holds exactly the week its name says, an archive never changes once written, and a test can check the file name from the email's own date. Which do you want?

**t14: How do the tests get the times that prune depends on?** This follows strategies/time-in-tests.md.
- (a) Treat the cut as a calculation that is given "now" and each entry's received time. Unit tests pass those times in directly and cover the edge on both sides. The E2E tests use captured emails received long before any run date (in 2020, for example), so every prune moves them, whatever day the tests run. This is time-in-tests#how-tests-get-times 1.1 for the edge and 1.2 plus #fixed-times-far-from-boundaries for E2E.
- (b) Pass a clock the tests control into the service when the test starts it, and move it forward across a week boundary.

I'd pick (a): no test here is about time passing while the service runs, only about entries of a given age. Which do you want?

## Turn 2 (owner)

t11: (a), Go with playwright-go.
t12: (a), the full HTML body as content, subject as title, sender as author.
t13: (a), cut at the start of the current ISO week, with one archive file per earlier week, chained in date order.
t14: (a), prune as a pure calculation given "now", with E2E fixtures dated in 2020.

## Turn 3 (session)

Here is the happy/unhappy pair for each of the two boundaries.

**Choosing the unhappy path.** Ranking the failures you could hit by how hard they are to undo:
1. Mail from a folder you didn't select appears in the feed the service serves. That is exposure, and once a reader has fetched it, it can't be taken back.
2. Mail that arrived in a selected folder never reaches the feed. That is loss, but the mail is still in Fastmail.
3. The same mail appears twice in the feed, which degrades the feed without losing anything.

Exposure is clearly at the top, so it is the unhappy path at both boundaries. The other two become scenarios in the stories whose rules they show.

```gherkin
# Boundary 1: the mailbox page (Playwright)

Scenario: a newly selected folder's unread mail is published
  Given Fastmail has mailbox "Lists"
  And mailbox "Newsletters" inside "Lists"
  And unread email E1 in "Newsletters" with subject "Weekly digest", sender "news@example.org", received 2020-01-15T09:00:00Z and HTML body "<p>Hello</p>"
  When the owner saves the mailbox page with "Newsletters" checked
  Then the mailbox page shows "Newsletters" checked, in the list nested under "Lists"
  And Lists/Newsletters/initial-archive.xml holds E1 with title "Weekly digest", author "news@example.org" and content "<p>Hello</p>"
  And Lists/Newsletters/feed.xml holds no entries
  And Lists/Newsletters/feed.xml has prev-archive "initial-archive.xml"

Scenario: mail in a folder left unchecked is not published
  Given Fastmail has mailbox "Inbox"
  And mailbox "Newsletters"
  And unread email E3 in "Inbox" with subject "Payslip December"
  When the owner saves the mailbox page with "Newsletters" checked and "Inbox" unchecked
  Then no file the service serves holds "Payslip December"

# Boundary 2: the CLI

Scenario: a refresh publishes mail that arrived since the last check
  Given the owner has saved the mailbox page with "Newsletters" checked
  And unread email E2 arrives in "Newsletters" with subject "Issue 42", received 2020-01-22T09:00:00Z
  When the owner runs refresh
  Then Newsletters/feed.xml holds E2 with title "Issue 42"
  And Newsletters/feed.xml has prev-archive "initial-archive.xml"

Scenario: a refresh does not publish new mail from an unchecked folder
  Given the owner has saved the mailbox page with "Newsletters" checked and "Inbox" unchecked
  And unread email E4 arrives in "Inbox" with subject "Payslip January"
  When the owner runs refresh
  Then no file the service serves holds "Payslip January"
```

**t15: Do you approve these four scenarios as the feature's definition of done?** If not, say what to change.

## Turn 3 (owner)

t15: Yes, approved as the definition of done for these four scenarios.

## Turn 4 (session)

The verification decisions are recorded. Next is phase 3, Architecture.

First, the calls, each settled by a rule entry, your prompt or an earlier thread. Reply "t<n>: …" to rework any of them.

**Capabilities and packages**
- t16 (call): The system owns a capability for which Fastmail folders you follow, because domain-first-packaging#identify-domains applied to the prompt's "Saves checkbox state".
- t17 (call): The system owns a capability for each followed folder's archived Atom feed, because domain-first-packaging#identify-domains applied to the prompt's "Creates initial-archive.xml … and feed.xml".
- t18 (call): Fastmail's JMAP API is wrapped in its own package, which passes only domain types to the rest of the code, because domain-first-packaging#wrap-external-at-boundary.
- t19 (call): That wrapper package is named `fastmail`, because the prompt's "Connects to Fastmail via JMAP".
- t20 (call): The page handlers and CLI subcommands coordinate the capabilities, and the capabilities never import each other, because domain-first-packaging#no-sibling-domain-imports.

**What computes and what coordinates**
- t21 (call): Nesting the flat mailbox list into a tree is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t22 (call): Picking which emails are new for a folder is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t23 (call): Building an Atom document from entries and its prev-archive link is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t24 (call): Splitting feed entries into ISO weeks given "now" is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t25 (call): The save handler, refresh and prune receive every collaborator already set up, because testing__unit#collaborators-received-set-up.
- t26 (call): Each save, refresh or prune reads the clock once and passes that time on as "now", because time-in-tests#clock-in-coordination-only.

**Who owns shared data**
- t27 (call): The t16 capability owns the folder selection: saving changes it, and refresh only reads it, because boundary-communication#single-owner.
- t28 (call): The t17 capability owns the files in the output dir, and the HTTP server only serves them, because boundary-communication#single-owner.

**Stopping mid-run**
- t29 (call): Every change is stored first as an event in an append-only JSON Lines file, because design-for-replay, "Small systems too".
- t30 (call): The event file lives in a state dir outside the output dir, because t3 serves the output dir over HTTP.
- t31 (call): The feed files are written only by a projector that applies the stored events in order, because design-for-replay#state-only-from-projectors.
- t32 (call): A first save stores its "folder followed" event before any file is written, because design-for-replay#act-only-after-stored.
- t33 (call): After that event, `initial-archive.xml` is written, because design-for-replay#act-only-after-stored.
- t34 (call): After `initial-archive.xml`, `feed.xml` is written, because design-for-replay#act-only-after-stored.
- t35 (call): A refresh stores its "email published" events before `feed.xml` is rewritten, because design-for-replay#act-only-after-stored.
- t36 (call): A prune stores its "week archived" events before any archive file is written, because design-for-replay#act-only-after-stored.
- t37 (call): After those events, each archive file is written, because design-for-replay#act-only-after-stored.
- t38 (call): After the archive files, `feed.xml` is rewritten, because design-for-replay#act-only-after-stored.

**Time and links**
- t39 (call): ISO weeks and the start-of-week cut are computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t40 (call): A prev-archive link is the archive's file name relative to the feed's folder, because the prompt's "prev-archive pointing to initial-archive.xml".
- t41 (call): When one prune writes several weeks, the oldest week's archive takes `feed.xml`'s current prev-archive and each later week points to the one before it, because t13.

**Slicing**
- t42 (call): There is a slice 0: a new Go service that builds, starts and serves a page, with no business work, because thin-vertical-slice#needs-slice-zero.
- t43 (call): The feature is cut by part, with one vertical slice each for following a folder, refresh by CLI, prune by CLI, refresh by button and prune by button, because thin-vertical-slice#one-slice-not-split.
- t44 (call): Following a folder is cut again by what you do, into "see and save the nested selection" and then "a first save publishes the folder's unread mail", because thin-vertical-slice#one-slice-not-split.
  - Size reason: about 900 changed lines uncut (JMAP client, tree page, event store, projector, Atom writer, stub and Playwright harness), against about 500.

Now the first question; I'll ask the rest one at a time.

**t45: What should the t17 capability (each folder's archived feed) be called?** I've written each candidate's exports so no export repeats the package name (domain-first-packaging#exports-extend-package-name):
- `feed` (`feed.Document`, `feed.Entry`): RFC 5005 calls the whole chain an "archived feed", which is what this owns. It could mislead because your prompt also uses "feed" for `feed.xml` alone.
- `archive` (`archive.Week`, `archive.Chain`): this emphasises the weekly chain and prune. It misleads because `feed.xml` itself is not an archive.
- `syndication` (`syndication.Document`): this emphasises publishing for readers. It is long and reads like a protocol name.
- `publication` (`publication.Issue`): this emphasises what is put out for the reader. "Issue" collides with newsletter issues, which are the emails themselves.
- `digest`: this is short, but it suggests a summary, and the entries hold whole messages.

I recommend `feed` (domain-first-packaging#name-for-domain): it is the noun for what this capability is responsible for, and the RFC uses it for the chain as a whole. Which name do you pick?

## Turn 4 (owner)

t45: `feed`. The calls t16–t44 stand as written.

## Turn 5 (session)

**t46: What should the t16 capability, the folders you follow, be called?** Besides the selection, it holds what has already been published from each folder, which is where "since last check" picks up.
- `watchlist` (`watchlist.Folder`): emphasises an ongoing list of folders that gets checked again and again. It could suggest monitoring someone.
- `subscription` (`subscription.Folder`): emphasises your choice to receive a folder's mail. It misleads because your feed reader also has subscriptions, to `feed.xml`.
- `selection` (`selection.Folder`): matches the checkboxes and the prompt's "selected mailboxes". It sounds like UI state and doesn't cover "since last check".
- `following` (`following.Folder`): emphasises following a folder over time, including where it left off. As a package name it reads awkwardly.
- `mailing` (`mailing.List`): emphasises newsletters and lists. It misleads because you can follow any folder, not only mailing lists.

I recommend `watchlist` (domain-first-packaging#name-for-domain): it names both halves, which folders and checking them again, without colliding with the reader's subscriptions. Which name do you pick?

## Turn 5 (owner)

t46: `watchlist`, as you recommend.

## Turn 6 (session)

**t47: When the service publishes an email, does it change anything in Fastmail, and what marks that email as handled?**
- (a) Nothing changes in Fastmail. An email counts as handled once its "email published" event is stored, so the next refresh publishes only unread emails in the folder that have no stored event yet.
- (b) After publishing, the service marks the email read (`$seen`) in Fastmail. Being read is then what marks it handled, and it disappears from your Fastmail unread counts.
- (c) After publishing, the service moves the email into another folder, such as "Published".

I'd pick (a). The prompt asks the service to read Fastmail, not to change it. Also, with (a), mail you read in Fastmail before a refresh is still judged by the stored events, not by a flag you set in Fastmail. Which do you want?

## Turn 6 (owner)

t47: (a). The service only reads Fastmail and never changes it. An email counts as handled once its "email published" event is stored, so a refresh publishes only the unread emails that have no stored event yet.

## Turn 7 (session)

**t48: What does an "email published" event keep from the email?** Fastmail keeps each email unchanged and findable by its JMAP id for as long as it stays in your account.
- (a) **Recommended:** no copy. The event keeps the email's id, its folder and what was decided (its week, for example). Writing a feed file fetches the body from Fastmail by id. If a run stops after the event is stored, the next run finds the event, fetches the email by id and writes the file, without deciding anything again.
- (b) Copy only what Fastmail can't give back: none. Fastmail returns the subject, sender, received time and body by id, so there's nothing to copy.
- (c) Copy the subject, sender, received time and HTML body into the event. Feeds could then be rebuilt even after you delete the email, but your mail would be duplicated in the state dir.

I recommend (a), per design-for-replay#act-only-after-stored and #outside-effect-once-per-event. Which do you want?

## Turn 7 (owner)

t48: (a), no copy. Keep the email id, folder and the decided week, and fetch the body from Fastmail by id when writing the feed file.

## Turn 8 (session)

**t49: Do you accept these losses?** Under t48, the feed files are written from Fastmail, so anything Fastmail no longer has can't be written again:
- (a) An email you delete in Fastmail, or move out of the followed folder, after it was published. The next write of the file that holds it, a refresh rewriting `feed.xml` or a prune writing its archive, can no longer fetch it by id, so it drops out of the feed.
- (b) An email Fastmail removes on its own, such as an automatic purge of Trash or Spam, or a rule you set up that deletes or moves old mail. Does Fastmail, or any rule you have, do this to the folders you'll follow? Any such email drops out in the same way as (a).
- (c) An email that is gone before a rebuild. Rebuilding the feed files from the events writes it nowhere, though its "email published" event stays as the record.

In each case my pick is to accept it, skip the missing email when writing, and log it with its id. Please tell me in your own words whether you accept (a), (b) and (c), and answer the question in (b).

## Turn 8 (owner)

t49: Yes, I accept all three. (a) If I delete or move an email after it's published, it's fine for it to drop out of the feed on the next write. (b) Fastmail auto-purges Trash and Spam, but I won't follow those folders, and I have no rules that delete or move old mail in the folders I'll follow, so the same drop-out is fine if it ever happens. (c) If an email is gone before a rebuild, skipping it is fine, and the event stays as the record. Skip and log the id in every case.

## Turn 9 (session)

**t50: Which time does an entry carry, and does it keep the sender's offset?** An email comes with two times:
- `receivedAt`: when Fastmail received it, in UTC.
- `sentAt`: the sender's `Date` header, which carries the sender's own offset, `+02:00` for example. That offset is one a reader may care about, because it shows what the sender's clock read (utc-computation#keep-offset-people-read).

Options:
- (a) The entry's `updated` is `receivedAt` in UTC. Weeks and pruning use it, as in t13/t14. The sender's offset is dropped.
- (b) As (a), and the entry also has `published` set to `sentAt`, written in the sender's offset, so your reader can show the sender's clock time.
- (c) `sentAt` with its offset drives both the entry time and the weeks.

I'd pick (a). A newsletter's send time on the sender's clock tells you little, and `receivedAt` can't be spoofed by a sender's header, which matters because it decides the week. Which do you want?

## Turn 9 (owner)

t50: (b): `updated` is `receivedAt` in UTC and drives weeks and pruning. Also set `published` to `sentAt` in the sender's own offset, so my reader can show what their clock read.

## Turn 10 (session)

**t51: What happens when you uncheck a folder you followed, and later check it again?**
- (a) Unchecking stops refresh and prune for that folder, and its files stay served unchanged. Checking it again is not a first save: refresh resumes and publishes the folder's unread mail that has no stored event, including mail that arrived while it was unchecked.
- (b) Unchecking stops refresh and also deletes the folder's files from the output dir. Checking it again counts as a first save, with a new `initial-archive.xml`.
- (c) As (a), but checking it again publishes only mail received after the re-check.

I'd pick (a). Your reader keeps working, and nothing you hadn't read is skipped. Which do you want?

## Turn 10 (owner)

t51: (a) — unchecking stops refresh and prune but leaves the files served; re-checking resumes and publishes any unread mail without a stored event, including what arrived while unchecked.

## Turn 11 (session)

**t52: Where does an entry go when its week already has an archive file?** This happens when refresh publishes an email whose `receivedAt` falls in a week that was already pruned. Examples are mail moved into the folder later, or mail that arrived while the folder was unchecked (t51).
- (a) Refresh puts it in `feed.xml` like any other entry. The next prune adds it to the existing `archive-<week>.xml`, which is rewritten from its stored events, so archives can grow but always hold exactly their week.
- (b) Refresh puts it in `feed.xml`, and prune leaves it there until… never. This breaks "feed.xml holds the current week".
- (c) Weeks follow when the entry was published, not `receivedAt`. Archives then never change once written, but this contradicts t50's "`receivedAt` drives weeks" and the 2020 fixtures in t14.

I'd pick (a). It keeps t13's "each file holds the week its name says", and t31's projector already rewrites files from events. Which do you want?

## Turn 11 (owner)

t52: (a). Late entries go into `feed.xml` first, and the next prune adds them to the existing archive for their week, rewriting that file.

## Turn 12 (session)

**t53: How are a scheduled CLI run and the running service kept from writing the same files at once?** Your cron `refresh` could run while you press Refresh in the page.
- (a) The CLI subcommands are clients of the running service. They call its refresh or prune endpoint, so only the service process ever writes, and it runs one save, refresh or prune at a time. If the service isn't running, the CLI fails loudly.
- (b) The CLI does the work in its own process. Every save, refresh and prune takes an exclusive lock on a lock file in the state dir, waits for it, and then works.
- (c) As (b), but a run that finds the lock held exits at once with a message, without waiting.

I'd pick (b). The CLI then works whether or not the service is up, which suits cron, and the lock is a few lines. Which do you want?

## Turn 12 (owner)

t53: (b). The CLI should work on its own from cron, so take the exclusive lock file in the state dir and wait for it.

## Turn 13 (session)

**t54: At what URL does your reader find a folder's feed?**
- (a) The output dir is served under `/feeds/`, so a folder is at `http://<host>/feeds/Lists/Newsletters/feed.xml`, and the mailbox page is at `/`. A folder can never collide with the page or its endpoints.
- (b) The output dir is served at `/`, so a folder is at `http://<host>/Lists/Newsletters/feed.xml`, and the page and endpoints live under `/_app/`.

I'd pick (a). The page's own paths stay simple, and the relative prev-archive links from t40 work the same either way. Which do you want?

## Turn 13 (owner)

t54: (a) — serve the output dir under `/feeds/`, mailbox page at `/`.

## Turn 14 (session)

**t55: How does a mailbox name that can't be a folder name become a path segment?** Fastmail allows names such as "a/b", "..", or ones that start with a dot.
- (a) Each name is used as-is, except that `/`, `\`, NUL and a leading `.` are percent-encoded (`a%2Fb`, `%2E%2E`), so every name stays exactly one segment inside the output dir, readable and reversible.
- (b) A save is refused for a folder whose name contains such characters, and the page shows the reason next to it.
- (c) Every segment is the mailbox's JMAP id. That is always safe, but the tree no longer reads like your mailboxes.

I'd pick (a). It still mirrors your folders, as the prompt asks, and no name can reach outside the output dir. Which do you want?

## Turn 14 (owner)

t55: Go with (a), percent-encode `/`, `\`, NUL and a leading `.` so each name stays one readable segment inside the output dir.

## Turn 15 (session)

**t56: How does the service get your Fastmail credentials and its settings?**
- (a) Environment variables: `FASTMAIL_API_TOKEN` (a Fastmail API token with read-only Mail scope), `JMAP_SESSION_URL` (defaults to `https://api.fastmail.com/jmap/session`), `OUTPUT_DIR`, `STATE_DIR` and `LISTEN_ADDR`. The tests point `JMAP_SESSION_URL` at the stand-in.
- (b) Same names, but in a config file whose path is given by a flag, with the token read from a file.
- (c) Command-line flags only, with the token in an environment variable.

I'd pick (a). Cron and launchd both pass environment variables easily, and a read-only token is enough under t47. The session URL is a real setting, not a test-only one. Which do you want?

## Turn 15 (owner)

t56: (a), environment variables as you listed them.

## Turn 16 (session)

**t57: What happens when Fastmail fails during a save, refresh or prune?** That covers a network error, a timeout, a 5xx response, or a 401 for a revoked token.
- (a) No retry within a run. Any JMAP failure stops the run before any event is stored. The CLI exits non-zero with the failure on stderr, and the page shows it, so the next scheduled run simply tries again. A 401 is reported as "Fastmail rejected the API token".
- (b) Transient failures (network errors, timeouts, 5xx, 429) are retried 3 times with backoff inside the run, then handled as in (a). A 401 or 403 fails at once with the token message.
- (c) As (b), but a refresh that fails on one folder still publishes the others.

I'd pick (b). A blip at 03:00 shouldn't cost a run, and a bad token should be clear immediately. (c) would let a half-done refresh look like success. Which do you want?

## Turn 16 (owner)

t57: (b) — retry transient failures 3 times with backoff, fail immediately on 401/403 with the token message, and store nothing if the run ultimately fails.

## Turn 17 (session)

**t58: What does the page show after you press Refresh or Prune?**
- (a) It reloads the mailbox page with a line such as "Refresh published 2 emails" or "Prune archived 3 entries into 1 week", or with the failure message from t57.
- (b) It reloads the mailbox page with no message. You check your reader.
- (c) A separate result page lists each folder with the number of entries it gained or archived.

I'd pick (a). You see right away that it worked, and the counts give the E2E tests something to observe besides the files. Which do you want?

## Turn 17 (owner)

t58: (a) — reload the mailbox page with a one-line summary showing the counts, or the t57 failure message.

## Turn 18 (session)

**t59: What does an entry hold when an email has no HTML body (plain-text only)?**
- (a) The plain text becomes the content as `type="text"`, so the reader shows it as text.
- (b) The plain text is wrapped in `<pre>` and becomes `type="html"` content, so every entry has the same type.
- (c) The email is skipped and its id is logged.

I'd pick (a). It is what Atom's `type="text"` is for, and readers wrap it themselves. Which do you want?

## Turn 18 (owner)

t59: (a). Use the plain text as `type="text"` content.

## Turn 19 (session)

I'm recording t59. These calls follow from your answers and the prompt. Reply "t<n>: …" to rework any of them.

- t60 (call): An entry's Atom id is `urn:jmap:<accountId>:<emailId>`, because t48 makes the email id the stable key.
- t61 (call): A folder's documents share the Atom id `urn:jmap:<accountId>:mailbox:<mailboxId>`, because t48 keys everything by JMAP id.
- t62 (call): A document's title is the folder's path, such as "Lists/Newsletters", because the prompt's "mirroring selected mailboxes".
- t63 (call): A document's `updated` is its newest entry's `receivedAt`, or the time of the "folder followed" event when it has no entries, because t31 needs a rebuild to write the same bytes.
- t64 (call): Archive documents carry `fh:archive` and a `current` link to `feed.xml`, because t5's "RFC 5005 archived Atom feed"; not next-archive links: would rewrite older archives.
- t65 (call): The CLI prints the same one-line summary as the page and exits non-zero on failure, because t58.

One more question that t52 opens:

**t66: Where does a new archive for a week older than the newest archive go in the chain?** For example, a late entry from a week that has never been archived, older than archives that already exist.
- (a) It is put into the chain in date order. The next newer archive is rewritten so that its prev-archive points to the new file, and the new file takes the prev-archive that newer one had.
- (b) It goes at the head of the chain like any new archive (t41), so the chain is in the order archives were written, not by date.

I'd pick (a). It keeps t13's "chained in date order" true in every case, and t52 already lets a prune rewrite an existing archive. Which do you want?

## Turn 19 (owner)

t66: (a), insert it in date order and rewrite the next newer archive's prev-archive to point to it.

## Turn 20 (session)

With t66, every architecture item has an answer and a source. Next I'll draft slice 0 and the stories.

**t67: Which file should the design and the stories go in?** I'd pick `docs/stories/fastmail-feeds.md` in this directory. Which path do you want?

## Turn 20 (owner)

t67: `docs/stories/fastmail-feeds.md` works. Put the design and all the stories together in that one markdown file.

## Turn 21 (session)

Before I draft, there's one decision I can't leave to the stories. The service serves your mail over HTTP, and nothing so far says who can reach it.

**t68: Who can reach the mailbox page and `/feeds/`?**
- (a) Nobody but you, by network placement. The service listens on `LISTEN_ADDR`, which defaults to `127.0.0.1:8080`, so it has no auth of its own. You expose it only to where your reader runs, such as your LAN, Tailscale, or a reverse proxy you put auth on.
- (b) HTTP Basic auth on every path, with the username and password from environment variables. Most feed readers support it.
- (c) The mailbox page requires Basic auth, and `/feeds/` has unguessable per-folder token paths instead.

I'd pick (a). It keeps the service simple, and access stays with your network setup, which you already control for a reader that fetches over HTTP. Which do you want?

## Turn 21 (owner)

(no answer)

