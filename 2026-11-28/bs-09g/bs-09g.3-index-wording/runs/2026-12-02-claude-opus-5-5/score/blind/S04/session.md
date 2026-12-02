# Session S04

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory has no Go module or other code, so this is a new service and the prompt is the only source of facts. I'll start with the Goal phase.

Here's my draft of the feature sentence:

> As a Fastmail user who reads in a feed reader, I need the unread mail in the mailboxes I pick published as an Atom feed, so that I can read that mail in my feed reader instead of my inbox.

**t1:** Who is the actor? My pick is you, a single Fastmail account holder running this for yourself. The other option is several people, each with their own account. Which is it?

**t2:** Why do you want this? Keep asking yourself why until one reason is left. My guess is "so I can read newsletters and mailing lists in my feed reader, where I already read everything else". If there are really two reasons, such as "read it elsewhere" and "keep a lasting archive of it", then one of them is a second feature. Which reason is it?

**t3:** Is my draft sentence right, given your answers to t1 and t2? If not, what would you change?

Once the sentence is settled, I'll ask for the exit test (what's true after this ships that isn't true today) and propose out-of-scope lines.

## Turn 1 (owner)

t1: Just me, a single Fastmail account holder running it for myself.
t2: Read newsletters and mailing lists in my feed reader alongside everything else; the archive files are just how the feed stays small, not a separate goal.
t3: Yes, the sentence is right as drafted.

## Turn 2 (session)

Recorded: the actor is you, a single account holder (t1). The one reason is reading newsletters and mailing lists in your feed reader, and the archive files are a means to that, not a second feature (t2). The sentence stands as drafted (t3).

**t4:** What is true after this ships that isn't true today? Please answer in one sentence, in your own words. This is the Goal phase's exit test.

**t5:** These are the out-of-scope lines I'd propose. Which do you keep, change or strike?
- More than one Fastmail account, or more than one person using the service.
- Sending, replying to or forwarding mail from the service.
- Filtering inside a selected mailbox (by sender, subject or label). A selected mailbox contributes all of its unread mail.
- Email attachments in feed entries. An entry carries the message's text or HTML body only.

Some questions, such as whether the service changes anything in Fastmail, are left off this list on purpose. The architecture phase will ask them separately.

## Turn 2 (owner)

t4: After this ships, the unread newsletters and mailing-list mail in the Fastmail folders I pick show up in my feed reader as an Atom feed, so I can read them there instead of in my inbox.

t5: Keep all four as written.

## Turn 3 (session)

## Verification

These calls come straight from your prompt:

t6 (call): The mailbox selection is driven through the service's web page, a nested `<ol>` of mailboxes with checkboxes and a save action, because the prompt says "displays them nested with checkboxes in <ol> elements".
t7 (call): The E2E tests judge results by the files in the output directory (folders, `feed.xml`, `initial-archive.xml`, `archive-<year>w<week>.xml`) and by the checkbox state the page shows, because the prompt says "Creates folder structure in output dir" and "Saves checkbox state".
t8 (call): Fastmail is replaced at the network boundary by a stand-in JMAP server that answers with captured responses, and the implementer picks the tool, because the prompt says "use captured/mocked JMAP responses (do not prescribe a specific mocking tool)".
t9 (call): Unit tests are in Go and run with `go test`, because the prompt says "Build a Go service" and "Unit tests for the core logic".

Questions:

**t10:** How are **refresh** and **prune** triggered?
- (a) As subcommands of the same binary, such as `<bin> refresh` and `<bin> prune`, which you schedule yourself with cron or launchd.
- (b) As buttons or endpoints on the web page.
- (c) On a timer that runs inside the service.

I'd pick (a). The feed should update without you opening a page, and the service then needs no scheduler of its own.

**t11:** How does your feed reader reach `feed.xml`?
- (a) This service serves the output directory over HTTP.
- (b) Another web server or sync tool you already run serves the output directory, so this service only writes files.

I'd pick (b). It keeps the service to one job.

**t12:** What language are the E2E tests in? The main language is **Go**, using the community `playwright-go` bindings. The alternative is **TypeScript with `@playwright/test`**, Playwright's official runner, which has fixtures, parallel workers, tracing and a trace viewer. It stays easier to work in as a browser suite grows, but it adds Node to a Go repo. I'd pick TypeScript, because Playwright was named explicitly and its runner is first-class there. Which do you want?

**t13:** What does your feed reader do with each **feed entry** (one email) next? My guess is that you read the body in the reader and sometimes follow the entry's link to open that message in Fastmail's web UI. That would mean each entry links to the message in Fastmail. Is that right, or is it something else?

**t14:** How do the tests get the times that prune depends on? The rules in question are "older than 1 week", the ISO week in the archive name, and "current week". These are the options `time-in-tests.md` allows:
- (a) Prune's decisions take "now" and the entry times as data and are tested in Go unit tests, with no clock. The E2E test uses captured emails dated years in the past (for example 2020), so they are always pruned whatever day it runs, and the program reads the real clock.
- (b) The E2E tests control the clock passed into the program.

I'd pick (a), per `time-in-tests#how-tests-get-times` (steps 1.1 and 1.2) and `time-in-tests#fixed-times-far-from-boundaries`. Prune's rules are decisions on data of some age, not behaviour that unfolds over time.

## Turn 3 (owner)

t10: (a), subcommands I schedule with cron/launchd.
t11: (b), the service only writes files; I serve them with my existing web server.
t12: TypeScript with `@playwright/test`.
t13: Yes. I read the body in the reader, and each entry should link to the message in Fastmail's web UI.
t14: (a), pure-data decisions unit-tested in Go, and the E2E test uses captured emails dated far in the past (e.g. 2020) with the real clock.

## Turn 4 (session)

Recorded: refresh and prune are subcommands you schedule yourself (t10). The service only writes files and your web server serves them (t11). The E2E tests are in TypeScript with `@playwright/test` (t12). Each entry links to its message in Fastmail's web UI (t13). Time decisions are Go unit tests on plain data, and the E2E test uses emails dated 2020 with the real clock (t14).

Before I can draft the prune happy path, the time rules need pinning down. Your prompt says both "older than 1 week" and "feed.xml always points to the current week", and those two can disagree.

**t15:** What does prune move, and what is each archive named after?
- (a) **Calendar weeks.** Prune moves every entry from an ISO week before the current one. Each past week's entries go into their own `archive-<year>w<week>.xml`, named after that week, and the archives are chained oldest to newest. Afterwards `feed.xml` holds only the current ISO week.
- (b) **Rolling 7 days.** Prune moves entries older than 7×24h into one archive named after the ISO week the prune runs in.
- (c) **Rolling 7 days, named after the entries.** Same as (b), but the archive is named after the ISO week of the newest entry moved.

I'd pick (a). It matches "always points to the current week", each archive's name says which week's mail is in it, and running prune twice in one week does nothing the second time. With (b), the archive name depends on the day prune runs, so a test using fixed 2020 data couldn't predict the file name.

**t16:** Which time does an entry carry, and which time is it aged by?
- (a) `receivedAt`: when Fastmail received the message.
- (b) `sentAt`: the `Date:` header the sender wrote.

I'd pick (a). Fastmail sets it, so a sender can't backdate or future-date it, and it's when the mail actually reached you.

## Turn 4 (owner)

t15: (a), calendar ISO weeks. Each past week gets its own archive, chained oldest to newest, and feed.xml holds only the current week.
t16: (a), receivedAt.

## Turn 5 (session)

Recorded: prune works on calendar ISO weeks, one archive per past week, chained oldest to newest, so `feed.xml` holds only the current week (t15). Entries carry `receivedAt` and are aged by it (t16).

**t17:** Each email also brings the sender's `Date:` header, which carries the sender's own UTC offset (for example `+02:00`). A reader might care about that offset, as in "sent at 09:00 on the sender's clock". Should entries keep it alongside the time (`utc-computation#keep-offset-people-read`)? I'd pick no. Your reader shows `receivedAt` in your own zone, and the sender's clock isn't something you read newsletters by.

t18 (call): There are three feature boundaries: the mailbox page's save, `refresh` and `prune`, because t6 and t10 make them three separate entry points for three capabilities.
t19 (call): The archive name writes the ISO week with two digits, as in `archive-2020w03.xml`, because the prompt says "<ISO year>w<ISO week>"; not unpadded: those names sort badly.

**t20:** Do you approve these happy paths, one per boundary? Each runs against the stand-in JMAP server.

```gherkin
Scenario: ticking a folder publishes its unread mail
  Given mailbox "Newsletters"
  And mailbox "Tech" inside "Newsletters"
  And unread email "Weekly Go" in "Tech"
  And read email "Old note" in "Tech"
  When I tick "Tech" on the mailbox page and save
  Then the page shows "Tech" ticked, in a list nested under "Newsletters"
  And Newsletters/Tech/initial-archive.xml holds exactly one entry, "Weekly Go"
  And that entry links to "Weekly Go" in Fastmail's web UI
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml's prev-archive link is "initial-archive.xml"

Scenario: refresh appends mail that arrived since the last check
  Given "Tech" was ticked and saved, with unread email "Weekly Go"
  And unread email "Issue 42" arrives in "Tech" after that
  When I run refresh
  Then Newsletters/Tech/feed.xml holds exactly one entry, "Issue 42"
  And Newsletters/Tech/initial-archive.xml still holds exactly one entry, "Weekly Go"

Scenario: prune moves a past week into its own archive
  Given "Tech" was ticked and saved
  And feed.xml holds entry "Issue 42" received 2020-03-11T10:00:00Z
  When I run prune
  Then Newsletters/Tech/archive-2020w11.xml holds exactly one entry, "Issue 42"
  And archive-2020w11.xml's prev-archive link is "initial-archive.xml"
  And Newsletters/Tech/feed.xml holds no entries
  And feed.xml's prev-archive link is "archive-2020w11.xml"
```

**t21:** For the one unhappy path per boundary, I ranked the failures by how hard they are to undo. At every boundary the worst is mail that silently never reaches any feed. My picks:
- **Save:** Fastmail fails during the first fetch. My pick is that the save is refused with a message on the page, "Tech" stays unticked, and no files are written for it. Otherwise "Tech" would look subscribed, its unread backlog would never be published, and refresh would only look for newer mail. (Runner-up: an unticked folder still being published, which is a wrong result.)
- **Refresh:** Fastmail fails partway through. My pick is that refresh exits non-zero, `feed.xml` is unchanged, and the next successful refresh publishes the mail. (Runner-up: duplicate entries, which only degrades the experience.)
- **Prune:** A late entry turns up for a week that's already archived, because refresh appended mail received last week after the week's prune had run. My pick is that the next prune adds it to the existing `archive-2020w11.xml`, keeps the entries already there, and doesn't start a second archive. Otherwise the archive would be overwritten and its earlier entries lost. (Runner-up: an entry from the current week being moved, which is a wrong result.)

Do you accept these three, including the behaviour I picked for each?

## Turn 5 (owner)

t17: No, don't keep the sender's offset; `receivedAt` is enough.
t20: Approved, all three happy paths as written.
t21: Accepted, all three unhappy paths with the behaviour you picked.

## Turn 6 (session)

The verification phase is done: the happy paths are approved (t20), the unhappy paths accepted (t21), the sender's offset is dropped (t17), and the unit tests are in Go (t9).

## Architecture

These calls come from rules or from your earlier answers. Rework any of them by its number.

t22 (call): The system owns two capabilities, which mailboxes are followed and the feed with its archive chain, because domain-first-packaging#identify-domains.
t23 (call): Fastmail's JMAP sits behind its own package, `fastmail`, which returns the service's own types, because domain-first-packaging#wrap-external-at-boundary.
t24 (call): The web page and the subcommands form a coordinating layer that imports both capabilities, and the capabilities never import each other, because domain-first-packaging#no-sibling-domain-imports.
t25 (call): Building the mailbox tree, choosing which emails to publish, splitting entries by ISO week, chaining archives and rendering Atom are pure functions of their data and "now", because compute-or-coordinate#logic-apart-from-collaborators.
t26 (call): The clock is read once per run or request and passed in as "now", because time-in-tests#clock-in-coordination-only.
t27 (call): Coordinators receive the Fastmail client, the event log and the file writer already set up, because testing__unit#collaborators-received-set-up.
t28 (call): The followed-mailboxes capability is the single owner of which mailboxes are ticked, because boundary-communication#single-owner.
t29 (call): The feed capability is the single owner of every file in the output directory, because boundary-communication#single-owner.
t30 (call): Every run stores its events in an append-only JSON Lines log before it writes any feed file, because design-for-replay#act-only-after-stored.
t31 (call): The event log lives outside the output directory, because t11 has your web server serving that directory.
t32 (call): ISO weeks and the "current week" are computed in UTC, because utc-computation#utc-unless-one-zone-matters.
t33 (call): A slice 0 comes first, in which the Go binary builds and serves its page against the stand-in JMAP server and the Playwright suite loads that page, because thin-vertical-slice#needs-slice-zero.
t34 (call): The feature is cut into three vertical slices by trigger, first save, then refresh, then prune, because thin-vertical-slice#one-slice-not-split.
t35 (call): The save slice is cut again by what you do, with seeing and saving ticks before the first fetch publishes, because thin-vertical-slice#one-slice-not-split.

The reason for the t35 cut: the save slice would be about 950 changed lines uncut, against the limit of about 500.

I'll ask the remaining questions one at a time.

**t36:** What should the feed capability be called? Your prompt uses "feed" for several different things: `feed.xml` (the current page), "Atom feed" (each archive file is one too), and "feed construction" (the whole chain). Candidates:
- **`feed`**: stresses the thing your reader subscribes to. It can mislead because a single file is also called a feed. Exports would be `feed.Entry`, `feed.Page` and `feed.Archive`.
- **`publication`**: stresses making mail readable somewhere else. It can mislead by sounding like pushing or sending.
- **`archive`**: stresses the chain of weekly pages. It can mislead because `feed.xml`, the current page, isn't an archive.
- **`channel`**: stresses one followed stream per mailbox. It can mislead because of RSS `<channel>` and chat channels.
- **`syndication`**: stresses the Atom/RFC 5005 role. It's precise but heavy, and it hides the archive chain.

I recommend **`feed`**, per domain-first-packaging#name-for-domain. It's the noun for what the package owns, the paged feed a reader follows, and `Page` and `Archive` as exports tell the files apart. Which do you pick?

## Turn 6 (owner)

t36: `feed`. Use `feed.Entry`, `feed.Page` and `feed.Archive` as you proposed.

## Turn 7 (session)

**t37:** What should the capability that owns which mailboxes are followed be called? Your prompt says "selected mailboxes", "selected folders" and "checkbox state", but never uses one noun for it. Candidates:
- **`selection`**: your own word ("selected"). It can mislead by sounding like temporary UI state rather than a lasting choice. Exports would be `selection.Mailbox` and `selection.Tree`.
- **`subscription`**: stresses following a mailbox over time. It misleads because JMAP mailboxes already have an `isSubscribed` property that means something else (whether the folder shows in mail clients).
- **`follow`**: stresses the ongoing following. It reads as a verb and is awkward as a package name (`follow.Mailbox`).
- **`watchlist`**: stresses a list of watched folders. It can mislead by suggesting alerts or monitoring.
- **`source`**: stresses that these folders feed the Atom feeds. It's too generic and could mean any input.

I recommend **`selection`**, per domain-first-packaging#name-for-domain. It's your prompt's word, and it avoids the clash with JMAP's `isSubscribed`. Which do you pick?

## Turn 7 (owner)

t37: Go with `selection`. It's my word, and staying clear of JMAP's `isSubscribed` matters more than the "temporary UI state" worry.

## Turn 8 (session)

**t38:** When an email has been published to a feed, what marks it as handled, and does the service change anything in Fastmail?
- (a) Only the service's own event log records the published email's id. Nothing in Fastmail changes, and the email stays unread there.
- (b) The service also marks the email as read (`$seen`) in Fastmail.
- (c) The service sets its own keyword in Fastmail (for example `$feedpublished`) and leaves the read state alone.

I'd pick (a). The service then needs only read access to Fastmail, a bug can't change your mailbox, and the event log is already stored before any feed file is written (t30).

## Turn 8 (owner)

t38: (a). Only the service's own event log records it. Nothing changes in Fastmail, the email stays unread there, and the service only needs read access.

## Turn 9 (session)

**t39:** Should the event log keep a copy of each email's content? Fastmail keeps every email unchanged and findable by its id, and t38 means the service never touches them.
- (a) **No copy (recommended).** Each event holds what was decided: the email's id, its mailbox and its `receivedAt`. A run stores that event before writing any file. If a run stops after the store, the next run finds the stored event, fetches the email again by its id and writes it, without deciding anything again.
- (b) **Copy the subject and body into the event as well.** This only covers something Fastmail can't give back: an email you deleted after it was decided but before its file was written, or before a rebuild.

I'd pick (a), per design-for-replay#act-only-after-stored and design-for-replay#outside-effect-once-per-event. The feed files already hold the published content, and the log stays small.

## Turn 9 (owner)

t39: (a), no copy. Store the id, mailbox and `receivedAt` only, and refetch by id if a run stops partway.

## Turn 10 (session)

**t40:** With no copy kept, these are the cases where mail can be lost. Please say in your own words whether you accept each one.
- **(a) You delete or move an email out of a followed folder** after it has been decided but before its file is written. A run that stopped partway can't fetch it again, so it never reaches the feed. Emails already written to a feed file stay there.
- **(b) Fastmail removes or changes an email on its own.** Examples are auto-purging Trash or Spam, a retention setting, or one of your filter rules moving mail out. Do any of your followed folders have such a rule? The effect is the same as (a).
- **(c) A rebuild or replay of the feed files from the event log** fetches every email again by id. Any email that has since gone from Fastmail is missing from the rebuilt files.

## Turn 10 (owner)

t40: (a) Accepted. If I delete or move an email before it's written, I didn't want it in the feed anyway. (b) Accepted. Trash and Spam aren't followed folders, and I have no retention settings on the ones I follow. A few filter rules do move mail into followed folders, but none move mail out of them. (c) Accepted. A rebuilt feed only needs to reflect what's still in Fastmail, so emails that have since been removed can be missing.

## Turn 11 (session)

Recorded for t40: you accept all three losses, in the words above. Here is the order a run follows:

t41 (call): A run first stores its events in the log, and that stored event is the acknowledgement, because t38 and design-for-replay#act-only-after-stored.
t42 (call): After the store, the run writes each affected mailbox's feed files and then records a checkpoint of the last event written, because design-for-replay#outside-effect-once-per-event.
t43 (call): A run starts by writing files for any stored events past the checkpoint, refetching those emails by id, because t39.

**t44:** Which emails does **refresh** publish?
- (a) Every email in a ticked folder that is **unread when refresh runs** and hasn't been published yet.
- (b) Every email that **arrived** in the folder since the last refresh, read or not, found through JMAP's change tracking.

I'd pick (a). It matches the goal (unread newsletters), and nothing depends on comparing times. The consequences: an email you read on your phone before refresh runs is never published. An old email you mark unread again gets published, keeps its old `receivedAt`, and the next prune files it into its old week, which is the late-entry case from t21.

## Turn 11 (owner)

t44: (a) — publish emails in ticked folders that are unread when refresh runs and not yet published; I accept the phone-read and re-marked-unread consequences.

## Turn 12 (session)

**t45:** What happens when you **untick** a folder and save, and what happens if you tick it again later?
- (a) Refresh stops looking at that folder, and its output files stay as they are. Ticking it again isn't a "first save": no new `initial-archive.xml` is written. The next refresh publishes whatever in it is unread and not yet published, which by t44 includes mail that arrived while it was unticked.
- (b) Unticking deletes the folder's output files and its published records. Ticking it again starts over with a new initial archive.

I'd pick (a). It never deletes anything your reader may already have fetched, and the archive chain stays intact.

## Turn 12 (owner)

t45: (a). Unticking just stops refresh for that folder and leaves its files alone. Re-ticking resumes publishing unread, unpublished mail into the existing feed. No new initial archive is written.

## Turn 13 (session)

**t46:** Cron can start `refresh` and `prune` at the same moment, and you might save on the page during either. All three append to the event log and rewrite `feed.xml`. How should they be kept apart?
- (a) Every run (save, refresh, prune) holds one exclusive lock on the event log from start to finish. A second run **waits** for it.
- (b) Same lock, but a second run that finds it held **exits non-zero at once** with "another run is in progress". On the page, the save is refused with that message.

I'd pick (a). Runs are short, cron needs no retry logic, and a save never fails just because of bad timing.

## Turn 13 (owner)

t46: (a) — one exclusive lock held for the whole run, and a second run waits for it.

## Turn 14 (session)

**t47:** Who can reach the mailbox page? It shows all your mailbox names, and saving on it triggers fetches from your account.
- (a) The service listens on `127.0.0.1` only and has no login. You open it from the machine it runs on, or through an SSH tunnel.
- (b) The service listens on a configurable address and asks for a password.

I'd pick (a). It's a tool for one person, and a login is a whole extra rule to build and test.

## Turn 14 (owner)

t47: (a) — bind to 127.0.0.1 only, no login. It's a single-user tool; I'll use an SSH tunnel if I need it remotely.

## Turn 15 (session)

**t48:** Your mailbox names become directory names, so `Newsletters/Tech` maps to `Newsletters/Tech/`. Some names can't be used as-is: a name containing `/`, a name that is `.` or `..`, or a name starting with `.` (which a web server may hide). How should those be written?
- (a) Each name is used as-is, except that `/`, `%` and a leading `.` are percent-encoded. So `Lists/Go` becomes `Lists%2FGo` and `.hidden` becomes `%2Ehidden`, and normal names like `Tech` or `My Lists` are unchanged.
- (b) Every name is turned into a slug: lowercased, with anything other than letters and digits replaced by `-`. So `My Lists` becomes `my-lists`. Two names can then collide, for example `Go!` and `Go?`.

I'd pick (a). It mirrors your folders exactly, as "mirroring selected mailboxes" asks, and it can't collide.

## Turn 15 (owner)

t48: (a) — percent-encode `/`, `%` and a leading `.`, leave everything else as-is.

## Turn 16 (session)

**t49:** What happens when a followed mailbox is **renamed, moved or deleted** in Fastmail?
- (a) The service tracks each followed mailbox by its JMAP id. A rename or move doesn't change its output directory: the path set on its first save stays, so the URL in your reader keeps working. When a followed mailbox no longer exists, refresh skips it, prints a warning naming it, and leaves its files alone. The page then no longer lists it.
- (b) The output directory follows the current name. A rename makes refresh write to a new path, and the old files stay behind.

I'd pick (a). A feed URL that moves breaks your reader's subscription without any sign.

## Turn 16 (owner)

t49: (a). Track by JMAP id, keep the original output path, and on deletion warn and skip while leaving the files in place.

## Turn 17 (session)

**t50:** Each entry links to its message in Fastmail's web UI (t13), but I can't confirm Fastmail's URL format from here. If you open any message in Fastmail in your browser, what does the address bar show? Paste one with the IDs left in or made up, but with the shape intact. If you'd rather not, the alternative is that the implementer works out the format from the web UI and pins it in a unit test. I'd pick your pasted example, so the story names the exact format.

## Turn 17 (owner)

t50: Here's one with made-up IDs: `https://app.fastmail.com/mail/Inbox/Tf1a2b3c4d5e6f7a8.M0123456789abcdef0123456?u=a1b2c3d4`. So it's mailbox name, then `T<threadId>.M<emailId>`, then `?u=<accountId>`. Pin that shape in a unit test.

## Turn 18 (session)

Recorded for t50: the link has the form `https://app.fastmail.com/mail/<mailbox>/T<threadId>.M<emailId>?u=<accountId>`, pinned in a unit test.

**t51:** One gap in that shape: what does the `<mailbox>` segment look like for a **nested** folder such as `Tech` inside `Newsletters`? Opening a message in a nested folder and checking the address bar would settle it. The options I see are `Newsletters.Tech`, `Newsletters%2FTech` or just `Tech`. I can't tell which one Fastmail uses, so I have no pick.

## Turn 18 (owner)

t51: Use the full path joined with a dot, `Newsletters.Tech`, with each segment URL-escaped. Keep it in one helper with a unit test, so it is a one-line change if a real link turns out different.

## Turn 19 (session)

**t52:** How is the service configured?
- (a) The Fastmail API token comes from the environment variable `FASTMAIL_API_TOKEN`. Everything else is a flag shared by the page server and the subcommands: `--output` (output directory), `--state` (event log directory, kept outside output per t31), `--listen` (default `127.0.0.1:8080`, per t47) and `--jmap-session-url` (default `https://api.fastmail.com/jmap/session`). The E2E tests point `--jmap-session-url` at the stand-in.
- (b) A single config file (TOML or YAML) holding all of those, including the token.

I'd pick (a). The token stays out of files, cron lines stay readable, and the stand-in is just a different URL, not a test-only setting.

## Turn 19 (owner)

t52: (a) — token from `FASTMAIL_API_TOKEN`, everything else as shared flags (`--output`, `--state`, `--listen`, `--jmap-session-url`), no config file.

## Turn 20 (session)

Recorded for t51: a nested folder's mailbox segment is its full path joined with `.`, each part URL-escaped (`Newsletters.Tech`), built in one helper with a unit test. Recorded for t52: configuration is `FASTMAIL_API_TOKEN` plus the flags `--output`, `--state`, `--listen` and `--jmap-session-url`.

These calls follow from earlier answers:

t54 (call): An entry's title is the email's subject, because the prompt says "Atom feed with all unread" emails.
t55 (call): An entry's `updated` is its `receivedAt` in UTC, because of t16 and t17.
t56 (call): An entry's content is the HTML body when there is one, and the text body otherwise, because of t5.
t57 (call): An entry's Atom id is `urn:jmap:<accountId>:<emailId>`, because t44 makes the email's id what marks it as published.
t58 (call): An entry's link uses the t50 shape with the t51 mailbox segment, because of t50 and t51.
t59 (call): Archive pages carry RFC 5005's `<fh:archive/>` and a `current` link to `feed.xml`, because the prompt's "prev-archive" is RFC 5005's link relation.
t60 (call): Links between pages are bare relative file names, because t20 approved "prev-archive link is "initial-archive.xml"".
t61 (call): An email is published at most once per followed folder, keyed by folder id and email id, because of t44 and t49.
t62 (call): A refresh decides every ticked folder before it stores anything, then stores all its events in one write, because t21 requires feeds to be unchanged after a failure partway.
t63 (call): There are no retries inside a run, and any Fastmail error fails the run with a non-zero exit, because t10's cron runs it again.
t64 (call): Feed files are written to a temporary file and renamed into place, because t11 has your web server reading them while runs write.
t65 (call): Fetching unread mail pages through JMAP's query until nothing is left, because the prompt says "fetches all unread emails".

**t53:** One case in the chain isn't settled yet. Refresh can append an entry from a past week that has **no archive of its own** while newer archives already exist. Example: archives for 2020w11 and 2020w13 exist, and an email from 2020w12 that you marked unread again shows up (t44). Where does prune put it?
- (a) It goes into a new `archive-2020w12.xml` that is **inserted in week order**: w13's prev-archive is rewritten to point to w12, and w12 points to w11.
- (b) It goes into a new `archive-2020w12.xml` that is **appended as the newest** in the chain, exactly as your prompt states the rule ("New archive gets prev-archive pointing to feed.xml current prev-archive"). The chain is then in the order archives were made, which is still oldest week first within one prune run (t15). No existing archive's links ever change.

I'd pick (b). It is your prompt's rule as written, and it never edits a link a reader has already followed.

One related point you may want to know about: RFC 5005 says archive documents shouldn't change, so a reader that caches archives won't notice the late entry t21 merges into an existing archive. It only matters if your reader didn't fetch `feed.xml` between the refresh and the prune.

## Turn 20 (owner)

t53: (b), append it as the newest archive and never rewrite existing links. The caching caveat on late merges is fine; my reader fetches feed.xml often enough.

## Turn 21 (session)

Recorded for t53: a late archive for a week that has no archive yet is appended as the newest in the chain, and existing links are never rewritten.

**t66:** In what order does the page list sibling mailboxes inside each `<ol>`?
- (a) By JMAP's `sortOrder`, then by name. This is the order Fastmail itself returns for display.
- (b) Alphabetically by name.

I'd pick (a), so the page matches your Fastmail sidebar.

**t67:** What should the markdown file holding the design and the stories be called? I'd suggest `fastmail-feeds-stories.md` in the working directory.

## Turn 21 (owner)

(no answer)

