# Session T02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've checked the working directory. There's no `go.mod` or `README.md`, so I'm treating this as a new project with no code to read. I can only read files by name, not list folders, so tell me if there is code I should look at.

I need three answers before any design or story work.

**t1. Who uses this?** Options:
- (a) you alone, a Fastmail user reading your own mail in a feed reader
- (b) several people, each with their own Fastmail account
- (c) someone else, such as a reader of a shared mailbox

My pick is (a), because the prompt describes one connection and one output folder.

**t2. Why do you want this, in one reason?** My guess is that newsletters and similar mail land in folders you don't read as mail. You want to read them in a feed reader alongside your other feeds, so they don't get lost unread. What is the one reason? If you give two, I'll keep one here and treat the other as a separate feature.

Based on those guesses, the story sentence would read:

> As a Fastmail user who reads in a feed reader, I need the unread mail in folders I choose published as Atom feeds, so that I read it with my other feeds instead of losing it in my mailbox.

**t3. In one sentence, what is true after this ships that isn't true today?**

## Turn 1 (owner)

t1: (a) — just me, reading my own Fastmail mail in my feed reader.
t2: Yes, your guess is right: newsletters pile up unread in folders I never open as mail, and I want them in my feed reader with everything else.
t3: My chosen Fastmail folders show up as Atom feeds in my reader, with new unread mail arriving on refresh and old items rolled into weekly archives.

## Turn 2 (session)

**Goal (from t1–t3):**

> As a Fastmail user who reads in a feed reader, I need the unread mail in folders I choose published as Atom feeds, so that newsletters reach my reader with everything else instead of piling up unread.

**t4. Should these out-of-scope lines stand?** Strike or change any of them:
- Only one Fastmail account and one user; no support for more.
- No sending, replying to or composing mail.
- No login on the folder page; it runs for you on your own machine.
- No feed entries from any source other than Fastmail.

**Verification**

- t5 (call): Unit tests are written in Go and run with `go test`, because the prompt asks for "a Go service" with "Unit tests for the core logic".
- t6 (call): Fastmail is replaced at its HTTP boundary by captured JMAP responses, with the mechanism left to the implementer, because the prompt says "use captured/mocked JMAP responses (do not prescribe a specific mocking tool; let the agent choose its approach)".

**t7. How are refresh and prune started?**
- (a) as `refresh` and `prune` subcommands of the same binary, which you schedule with cron or launchd
- (b) as buttons on the folder page
- (c) on a timer inside the running service

I'd pick (a): it's the simplest to schedule and to drive from a test, and the page stays a settings page.

**t8. Which language should the E2E tests be written in?** The main language is Go, which would use `playwright-go`, a community port. The alternative is TypeScript with `@playwright/test`, the official runner. It has built-in fixtures, parallel workers, tracing and an HTML report, and the suite stays easier to work in once it grows. I'd pick TypeScript. Which do you choose?

**t9. Each feed entry is one email. What do you do with it next?** I'd guess you read the whole newsletter in the reader. That means the entry carries the email's HTML body and links to the message in Fastmail's web app. Is that right?

**t10. Each folder gets its own `feed.xml`. What do you do with it next?** I'd guess you subscribe to it once in your reader, which fetches it from a web server you already run over the output folder. That would make serving the files out of scope for this service. How does your reader get to the file?

**t11. How should the tests get the times that prune depends on?** Following `time-in-tests#how-tests-get-times`, the options are:
- (a) the prune decision takes "now" as an argument and is unit-tested at its edges with no clock. The E2E test uses emails dated years in the past, so the outcome can't change whatever day it runs (`time-in-tests#fixed-times-far-from-boundaries`).
- (b) the E2E test starts the service with a clock it controls and moves it forward (`time-in-tests#controlled-clock-as-collaborator`).

I'd pick (a). Rule 1.1 fits: whether an item is old enough to move is a decision computed from times, not behaviour that unfolds as time passes.

**t12. Which date decides whether an item is "older than 1 week"?**
- (a) the date the email was received in Fastmail
- (b) the date it was added to `feed.xml`

I'd pick (b). Otherwise an old unread email picked up by refresh would be archived before you ever saw it at the top of the feed.

**t13. Where is the cutoff?**
- (a) a rolling 7 days before the prune runs
- (b) the start of the current ISO week, so `feed.xml` holds exactly this week's items

I'd pick (b), since you wrote "feed.xml always points to the current week".

**t14. Which week names the archive file when the moved items span several weeks?**
- (a) one archive per prune run, named for the ISO week just before the current one
- (b) one archive per ISO week the items fall in, chained in order

I'd pick (b). Then each `archive-YYYYwWW.xml` holds exactly the items of that week, even if prune didn't run for a while.

## Turn 2 (owner)

t4: They all stand as written.
t7: (a), subcommands I schedule with cron/launchd.
t8: TypeScript with @playwright/test.
t9: Yes: full HTML body plus a link to the message in Fastmail's web app.
t10: Right, I serve the output dir with a web server I already run and subscribe once; serving is out of scope.
t11: (a).
t12: (b), the date it was added to feed.xml.
t13: (b), start of the current ISO week.
t14: (b), one archive per ISO week, chained in order.

## Turn 3 (session)

Everything up to t14 is answered. Here are the verification calls that follow from those answers, the questions still open, and the drafts for you to approve.

- t15 (call): The E2E tests are written in TypeScript with `@playwright/test`. They drive the folder page through a browser and the `refresh` and `prune` subcommands as processes, because of t7 and t8.
- t16 (call): The E2E tests check the XML files in the output folder and the folder page. They don't fetch the files through a web server, because t10 put serving out of scope.
- t17 (call): The E2E data has emails received, and feed items added, in March 2020. The tests build that state before starting the program, because of t11; not a controlled clock: t11 chose against it.
- t18 (call): The archive's week number has two digits, as in `archive-2020w03.xml`, because the prompt says "archive-<ISO year>w<ISO week>.xml".

**t19. What counts as a "new email" for refresh?**
- (a) only emails that are still unread when refresh runs, the same rule as the first save
- (b) every email that arrived since the last check, read or not

I'd pick (a). Something you already read on your phone wouldn't then show up again in the reader.

**t20. What is the folder page's unhappy path?** Two failures are close, and both lose data:
- (a) **Fastmail fails during a folder's first save.** If the folder is still recorded as saved, its unread emails never reach any feed. The scenario: no output files are written, the page shows the error, the folder is not recorded as saved, and the next save fetches the emails again.
- (b) **A folder that's already saved is saved again.** If that save fetched everything again, it would overwrite `initial-archive.xml` and reset `feed.xml`, losing entries and history. The scenario: both files stay byte-identical.

I'd pick (b). It is the rule in your own words ("on first save for a folder"), and its failure destroys files that already exist. (a) loses mail that is still in Fastmail and can be fetched again. Whichever you don't pick becomes a scenario in the first-save story.

**t21. Do you approve these drafts?** They contain no unhappy path for the folder page; that one depends on t20.

```gherkin
# Folder page (browser)
Scenario: a folder ticked for the first time gets its feed and initial archive
  Given Fastmail has mailbox "Newsletters"
  And Fastmail has mailbox "Tech" inside "Newsletters"
  And "Tech" holds unread email E1 "Weekly digest #12", received 2020-03-04
  When I tick "Tech" on the folder page and save
  Then the folder page shows "Tech" ticked, in a list nested under "Newsletters"
  And Newsletters/Tech/initial-archive.xml holds one entry "Weekly digest #12" with E1's HTML body and a link to E1 in Fastmail's web app
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml's prev-archive is "initial-archive.xml"

# refresh
Scenario: mail that arrived since the last check is added to the feed
  Given "Tech" was saved with E1 in its initial archive
  And unread email E2 "Weekly digest #13" has since arrived in "Tech"
  When I run refresh
  Then Newsletters/Tech/feed.xml holds one entry "Weekly digest #13"

Scenario: a refresh that fails at Fastmail loses nothing
  Given "Tech" was saved with E1 in its initial archive
  And unread email E2 "Weekly digest #13" has since arrived in "Tech"
  And Fastmail answers the next request with an error
  When I run refresh
  Then refresh exits with a non-zero status
  And Newsletters/Tech/feed.xml holds no entries
  And a following refresh adds "Weekly digest #13" to Newsletters/Tech/feed.xml

# prune
Scenario: last week's items move into their week's archive
  Given Newsletters/Tech/feed.xml holds entry "Weekly digest #12", added 2020-03-04
  And Newsletters/Tech/feed.xml's prev-archive is "initial-archive.xml"
  When I run prune
  Then Newsletters/Tech/archive-2020w10.xml holds the entry "Weekly digest #12"
  And Newsletters/Tech/archive-2020w10.xml's prev-archive is "initial-archive.xml"
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml's prev-archive is "archive-2020w10.xml"

Scenario: a second prune in the same week changes nothing
  Given prune has run over the folder above
  When I run prune again
  Then every file under Newsletters/Tech is byte-identical to before
```

For prune I chose the second-run case as the unhappy path. Without it, a repeat run could write an archive whose prev-archive points to itself, and your reader would lose the history behind it.

For t9 and t10: you read each entry's HTML body in the reader and follow its link to Fastmail. You subscribe to each folder's `feed.xml` once, through your own web server. I'll record both in the verification.

Once t19–t21 are answered, I'll move on to the architecture questions, one at a time.

## Turn 3 (owner)

t19: (a). Only emails still unread when refresh runs.
t20: (b). A second save must leave both files byte-identical; put (a) in the first-save story as its own scenario.
t21: Approved as drafted.

## Turn 4 (session)

I've read the architecture rules. Below are the calls that follow from the prompt, your answers and those rules. Each has a number so you can rework any of them. After them is the first of the remaining questions; I'll ask those one at a time.

**Capabilities and structure**
- t22 (call): The system owns a capability for choosing which Fastmail mailboxes get published, because of domain-first-packaging#identify-domains and the prompt's "Saves checkbox state".
- t23 (call): The system owns a capability for the published feeds, their entries and their chain of archives, because of domain-first-packaging#identify-domains and the prompt's "Creates initial-archive.xml … and feed.xml".
- t24 (call): The system owns a capability for reading mail from Fastmail, because of domain-first-packaging#identify-domains and the prompt's "Connects to Fastmail via JMAP".
- t25 (call): JMAP types stay inside t24's package, and the other packages see only t24's own types, because of domain-first-packaging#wrap-external-at-boundary.
- t26 (call): The folder page and the `refresh` and `prune` commands form a coordinating layer that calls t22, t23 and t24, which never import one another, because of domain-first-packaging#no-sibling-domain-imports.

**Pure logic kept apart from Fastmail and the disk** (all because of compute-or-coordinate#logic-apart-from-collaborators)
- t27 (call): Turning the flat mailbox list into a nested tree is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t28 (call): Choosing which unread emails are new for a folder is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t29 (call): Turning an email into an Atom entry is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t30 (call): Splitting a feed's entries into the current ISO week and earlier weeks, given "now", is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t31 (call): Working out each file's prev-archive link when weekly archives are added is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t32 (call): Writing a feed or an archive as Atom XML is a pure function, because of compute-or-coordinate#logic-apart-from-collaborators.
- t33 (call): The page handler and the commands receive the Fastmail client and the file store already set up, because of testing__unit#collaborators-received-set-up.
- t34 (call): Each command and each save reads the clock once and passes that instant to every computation, because of time-in-tests#clock-in-coordination-only.

**Shared data and replay**
- t35 (call): t22 owns the saved selection that the page writes and `refresh` and `prune` read, because of boundary-communication#single-owner.
- t36 (call): t23 owns the feed and archive files that save, `refresh` and `prune` all change, because of boundary-communication#single-owner.
- t37 (call): Events are stored in one JSON Lines file, because of tenets/design-for-replay.md, "Small systems too"; not SQLite: a second kind of store.
- t38 (call): Every run stores its events before it writes any feed or archive file, because of design-for-replay#act-only-after-stored.
- t39 (call): The feed and archive files are current state, written only by a projector that applies stored events in order, because of design-for-replay#state-only-from-projectors.

**Slicing**
- t40 (call): There is a slice 0: the new Go project builds, the service starts and serves the folder page, and one Playwright test loads that page, because of thin-vertical-slice#needs-slice-zero.
- t41 (call): The feature is cut into three vertical slices by part, first save, then `refresh`, then `prune`, because of thin-vertical-slice#one-slice-not-split.
- t42 (call): The first-save part is cut again by what you do: first see your mailboxes nested on the page, then save a selection and get the feeds, because of thin-vertical-slice#one-slice-not-split.
  - Size reason: about 900 changed lines uncut, against about 500.

Still to ask, one at a time:
- the names for t22, t23 and t24
- where events are stored
- whether anything changes in Fastmail and what marks an email as handled
- copying email content
- losses
- the week's time zone
- which time an entry carries, and its offset
- what unticking a folder does
- whether ticking a parent includes its children

**t43. What should t22's capability be called?** (I'm choosing by domain-first-packaging#name-for-domain.)
- `watchlist`: stresses the mailboxes that refresh watches for new mail. Its downside is that it says nothing about publishing.
- `selection`: stresses the ticked checkboxes. It is generic and could mean any selection.
- `subscription`: stresses that you signed a folder up. It misleads because your feed reader also "subscribes", to feeds.
- `publication`: stresses which mailboxes get published. It misleads because it sounds like the code that writes the files, which is t23's job.
- `folders`: your own word in the prompt. It misleads because it could equally mean Fastmail's mailboxes or the output directories.

I'd pick `watchlist`. It names what the package is responsible for, the set of mailboxes being followed, and no other part of the system uses that word.

## Turn 4 (owner)

t43: `watchlist` is fine, go with it.

## Turn 5 (session)

**t44. What should t23's capability be called?** (Again by domain-first-packaging#name-for-domain. In the prompt, "feed" names both the whole Atom feed and the `feed.xml` file, so it isn't automatically the name.)
- `feed`: stresses the whole Atom feed, including its archive pages. That matches the Atom term in RFC 5005, "Feed Paging and Archiving". It misleads because a reader may take it to mean only `feed.xml`.
- `archive`: stresses the weekly roll-over and the prev-archive chain. It misleads because `feed.xml`, the current week, is not an archive.
- `syndication`: stresses publishing mail out to readers. It is abstract and hides that the package's job is files on disk.
- `publication`: stresses what has been published so far. It is close to `watchlist`'s job and blurs which package decides what gets published.
- `timeline`: stresses entries ordered by when they were added, split into weeks. It misleads because it sounds like a view rather than a set of files.

I'd pick `feed`. In the Atom specification a feed is the current document together with its archives, which is exactly this package's job. Its exports also read without repeating the package name: `feed.Entry`, `feed.Archive`.

## Turn 5 (owner)

t44: `feed`. It's the Atom term for the current document plus its archives, and that is exactly this package's job.

## Turn 6 (session)

**t45. What should t24's capability be called?** (Again by domain-first-packaging#name-for-domain. The prompt calls it both "Fastmail" and "JMAP", so the name is open.)
- `mail`: stresses reading your mail. It is broad and could be read as sending mail too, which t4 put out of scope.
- `mailstore`: stresses the place your mail lives and is read from. It is less common and could be taken for a local copy.
- `fastmail`: stresses the provider. It names a supplier, not a responsibility, and would read oddly if you ever changed provider.
- `jmap`: stresses the protocol. That is a technical role, which the rule warns against.
- `inbox`: a familiar word. It misleads because this reads every mailbox, not only the inbox.

I'd pick `mail`. It names what the package provides to the rest of the system, your mail, and its exports read naturally, `mail.Message` and `mail.Mailbox`. The rule uses `mail.Message` as its own example.

## Turn 6 (owner)

t45: `mail` — agreed, go with it.

## Turn 7 (session)

**t46. Where are the event log and the saved selection stored?**
- (a) in a state directory of their own, set like the output directory, kept outside anything your web server serves
- (b) in a hidden file inside the output directory, so there is only one folder to configure
- (c) in the operating system's per-user data folder, so there is nothing to configure

I'd pick (a). Under t10 your web server publishes the output directory, so (b) would put the mail ids, subjects and selection on that server. (c) hides the log, which makes it harder to find and back up.

## Turn 7 (owner)

t46: (a), a separate state directory configured like the output directory and kept outside what the web server publishes.

## Turn 8 (session)

**t47. Does publishing change anything in Fastmail, and what marks an email as handled?**
- (a) nothing changes in Fastmail. An email counts as handled once the event recording that it was published is stored in the state directory, and `refresh` skips any email whose id already has one.
- (b) after that event is stored, the email is marked read in Fastmail. Fastmail's unread count stops growing, and the email is no longer picked up as unread.
- (c) after that event is stored, the email gets a keyword such as `$published` in Fastmail and stays unread.

I'd pick (a). The service then needs only a read-only Fastmail token and can never damage your mailbox, and the event log already records what has been handled. Choose (b) if you also want those folders to stop showing an unread count in Fastmail.

## Turn 8 (owner)

t47: (a). Nothing changes in Fastmail. A read-only token is enough, and the stored event log decides what has been handled.

## Turn 9 (session)

**t48. Should email content be copied into the state directory?** Fastmail keeps each email unchanged and findable by its id.
- (a) **no copy.** Each event records the email's id, its folder and when it was added. The projector fetches the email from Fastmail by that id to write its entry. If a run stops after the event is stored, the next run fetches the email again by id and writes the entry, and decides nothing again.
- (b) **copy the subject, HTML body and dates into the event.** This only helps for something Fastmail can't give back: an email you delete or that disappears from Fastmail before its entry is written, or before the feed files are rebuilt.

I'd pick (a), following the design-for-replay rule for inputs that another system keeps (act-only-after-stored, outside-effect-once-per-event). The state directory then holds only ids and decisions. The cost of (a) is the deleted-email case, which is the next question.

## Turn 9 (owner)

t48: (a) — no copy. Store only ids, folder and time added; fetch content from Fastmail by id when writing entries.

## Turn 10 (session)

**t49. Do you accept these losses that come with t48?** Please answer each one in your own words.

- **(a) An email you delete from Fastmail.** If you move it, nothing is lost, because a JMAP email keeps its id when it changes mailbox. Once an email is deleted, including when Trash is emptied, a run that still needs to write its entry can't fetch it. I'd leave that entry out and have the run report the missing id. An entry already in a file stays there until that file is next written.
- **(b) Emails Fastmail removes on its own.** Do any of your chosen folders have auto-purge or a retention rule, such as "delete messages older than N days"? If so, those emails are lost in the same way as (a), once Fastmail removes them.
- **(c) An email gone before it is needed again.** `prune` and any rebuild of the files fetch every entry again by id. An email deleted since it was published therefore drops out of its archive the next time that file is written, even though it once appeared in your reader.

## Turn 10 (owner)

t49 (a): Yes, accepted. If I delete an email, leaving its entry out and reporting the missing id is fine.
t49 (b): None of my chosen folders have auto-purge or retention rules, so this doesn't apply. If I add one later, the same loss as (a) is acceptable.
t49 (c): Accepted. If I deleted it, I don't need it to survive the next time that archive is rewritten.

## Turn 11 (session)

With t47–t49 answered, the replay order follows:

- t50 (call): `refresh` publishes a folder's unread emails whose ids have no stored "published" event, because of t47.
- t51 (call): After its events are stored, a first save writes the folder's `initial-archive.xml` and then its `feed.xml`, because of design-for-replay#act-only-after-stored.
- t52 (call): After its events are stored, `refresh` rewrites the folder's `feed.xml`, because of design-for-replay#act-only-after-stored.
- t53 (call): After its events are stored, `prune` writes each new weekly archive file and then rewrites `feed.xml`, because of design-for-replay#act-only-after-stored.
- t54 (call): No run takes any step in Fastmail after its events are stored, because of t47.
- t55 (call): An entry whose email Fastmail no longer has is left out of the file being written, and the run reports the missing id, because of t49.

**t56. Which time zone decides where an ISO week starts?** `feed.xml` holds "the current week" (t13), and that week is read against your own clock (utc-computation#utc-unless-one-zone-matters).
- (a) UTC: the week starts at Monday 00:00 UTC.
- (b) your zone, kept as a setting you fill in, with no default: the week starts at Monday 00:00 on your clock.

I'd pick (b). Only you read these feeds, so the week should turn over at your midnight, not partway through your Sunday or Monday. Which do you choose, and if (b), which zone?

## Turn 11 (owner)

t56: (b), a zone setting with no default; which zone isn't decided yet, so leave it to the setting/a later decision.

## Turn 12 (session)

Recorded: the week is computed in the zone from a setting you fill in. It has no default, and which zone you use is left to that setting.

**t57. Should entries keep the sender's offset?** Every email arrives with a sent time, from its Date header, written in the sender's own offset, for example `+02:00` for a newsletter sent from Europe. That offset is one a reader may care about: it shows what time it was where the sender was (utc-computation#keep-offset-people-read).
- (a) keep it: the entry's sent time is written in the sender's offset.
- (b) drop it: every time is stored and written as UTC, and your reader shows it in your own zone.

I'd pick (b). For newsletters, the time in the sender's zone tells you nothing you'd act on, and your reader converts to your zone anyway.

## Turn 12 (owner)

t57: (a) keep the sender's offset; it's cheap to preserve, and Atom handles it fine.

## Turn 13 (session)

**t58. Which times does each entry carry?** Atom gives an entry two dates: `<published>`, which is required to sort before... no, which is optional, and `<updated>`, which is required.
- (a) `<published>` is the email's sent time in the sender's offset (t57), and `<updated>` is when the entry was added to the feed (t12), in UTC.
- (b) both are the sent time in the sender's offset, and the time added lives only in the state directory.
- (c) `<published>` is when Fastmail received the email, and `<updated>` is when it was added.

I'd pick (a). Your reader shows when the newsletter was sent, as the sender's clock read it. The `<updated>` field still says truthfully when the entry appeared, so a reader that sorts by `<updated>` shows newly picked-up old mail at the top.

## Turn 13 (owner)

t58: (a). `<published>` is the sent time in the sender's offset, and `<updated>` is when the entry was added to the feed, in UTC.

## Turn 14 (session)

**t59. What does unticking a folder do, and what happens if you tick it again later?**
- (a) Unticking stops `refresh` and `prune` for that folder, and its files stay exactly as they were. Ticking it again is not a first save, because the folder already had one: no new initial archive is written, and the next `refresh` adds the emails still unread that have no stored event.
- (b) Unticking deletes the folder's output files. Ticking it again counts as a first save, with a new `initial-archive.xml`.
- (c) Unticking stops `refresh`, but `prune` keeps rolling the folder's old items into weekly archives.

I'd pick (a). Your reader keeps its subscription and history, nothing you've read disappears, and it matches t20: a folder's files are never rebuilt from scratch once written.

## Turn 14 (owner)

t59: (a). Unticking just pauses `refresh` and `prune` for that folder and leaves its files alone. Re-ticking doesn't write a new initial archive, and the next `refresh` picks up the still-unread emails that have no stored event.

## Turn 15 (session)

**t60. Does ticking a parent folder include its children?**
- (a) No, each checkbox stands alone. Ticking "Newsletters" publishes only the mail directly in "Newsletters", and "Newsletters/Tech" needs its own tick. A ticked child whose parent isn't ticked still gets its directory at `Newsletters/Tech/`, and `Newsletters/` holds no feed.
- (b) Yes. Ticking a parent ticks every child below it, and each gets its own feed.
- (c) Yes, as one combined feed: the parent's feed includes its children's mail.

I'd pick (a). It is what a page of separate checkboxes suggests, and each feed matches exactly one Fastmail folder.

## Turn 15 (owner)

t60: (a) — each checkbox stands alone; ticking a parent doesn't include its children, and each feed maps to exactly one Fastmail folder.

## Turn 16 (session)

**t61. What happens when you rename or move a ticked folder in Fastmail?** The output directory mirrors the folder's path.
- (a) The output path is fixed at the folder's first save and stored in its event. A rename or move in Fastmail doesn't move the files, and the page shows the new name.
- (b) The output path follows the current name. The next `refresh` moves the files to the new path, which breaks the URL your reader is subscribed to.
- (c) A rename makes `refresh` stop with an error until you untick and tick the folder again.

I'd pick (a). Your reader's subscription keeps working, and the mailbox's JMAP id, not its name, is what ties the folder to its feed.

## Turn 16 (owner)

t61: (a) — fix the output path at first save and tie it to the mailbox's JMAP id; the page shows the current Fastmail name, but files and feed URLs stay put.

## Turn 17 (session)

**t62. What happens with a mailbox name that isn't safe as a directory name?** Examples are "Work/Clients", ".hidden" and "..".
- (a) **Encode only the characters that aren't safe in a path segment:** "/", "%", NUL and a leading ".". Each is written as its percent code, so "Work/Clients" becomes `Work%2FClients/`. Every other character, spaces included, stays as it is.
- (b) **Replace unsafe characters with "-".** The result is easier to read, but "A/B" and "A-B" would land in the same directory.
- (c) **Refuse to tick such a folder,** and say why on the page.

I'd pick (a). No two folders can share a directory, the name stays recognisable, and since the path is fixed at the folder's first save (t61) it is worked out only once.

## Turn 17 (owner)

t62: Go with (a): percent-encode "/", "%", NUL and a leading "." and leave everything else as it is, so "Work/Clients" becomes `Work%2FClients/`.

## Turn 18 (session)

**t63. How do `refresh` and `prune` handle a Fastmail error?** Cron or launchd runs them again on your schedule.
- (a) **No retries within a run.** The first error stops the run with a non-zero exit. Folders already finished keep their stored events, and the next scheduled run picks up the rest.
- (b) **Retries within a run.** Network errors, 5xx responses and 429 are retried a few times with backoff. A 401 or 403 fails at once.
- (c) **Folders handled independently.** A folder whose Fastmail request fails stores nothing and is reported, the other folders carry on, and the run exits non-zero if any folder failed. A 401 or 403 stops the whole run, since every folder would fail the same way.

I'd pick (c). Your schedule is already the retry, so in-run backoff adds little. One bad folder shouldn't hold back the others, and the non-zero exit makes cron or launchd tell you.

## Turn 18 (owner)

t63: (c), folders handled independently, with a 401/403 stopping the whole run and a non-zero exit if any folder failed.

## Turn 19 (session)

**t64. How does the service get its settings?** It needs your Fastmail API token, the output directory, the state directory, the week's zone (t56) and Fastmail's JMAP session URL. The tests point that URL at the captured responses; for you it defaults to Fastmail's own.
- (a) **The token in an environment variable, everything else as command-line flags,** the same flags for the page server and for `refresh` and `prune`.
- (b) **One config file** in the state directory, holding everything, the token included.
- (c) **Everything in environment variables.**

I'd pick (a). The token stays out of files and shell history, and the flags in each cron line show exactly which directories a run uses. Missing required flags or a missing token stop the program at start with a message naming what is missing.

## Turn 19 (owner)

t64: (a) — token in an environment variable, everything else as flags shared by the server, `refresh` and `prune`, failing fast with a message naming whatever is missing.

## Turn 20 (session)

**t65. What address should an entry's link to Fastmail use?** I don't know the exact URL shape Fastmail's web app uses for one message, and the captured responses won't show it.
- (a) You open a message in Fastmail, paste its URL here, and I record the shape as the link format.
- (b) The link comes from a URL template flag with `{mailboxId}` and `{emailId}` in it, defaulting to the shape from (a), so a change on Fastmail's side needs no new release.
- (c) The link only opens the folder in Fastmail, not the message.

I'd pick (b), with its default taken from the URL you paste.

## Turn 20 (owner)

t65: (b). Here's a message URL I just opened: `https://app.fastmail.com/mail/Inbox/Mf3a1c9e2d4b5a6c7d8e9f0a1.M1234abcd5678ef90?u=8c2e4f1a`, so use the default `https://app.fastmail.com/mail/{mailboxId}/{emailId}` and let the template flag handle any change on Fastmail's side.

## Turn 21 (session)

The architecture phase is complete. A few more calls follow from your answers:

- t66 (call): The link template defaults to `https://app.fastmail.com/mail/{mailboxId}/{emailId}`, because of t65.
- t67 (call): Each feed's Atom id is built from its mailbox's JMAP id, because of t61.
- t68 (call): Each entry's Atom id is built from its email's JMAP id, because of t48.
- t69 (call): Each feed's title is the folder's Fastmail name at its first save, because of t61.
- t70 (call): prev-archive links are written as relative file names, because of t21's approved "prev-archive is "initial-archive.xml"".
- t71 (call): Each archive file is marked as an archived feed document, because the prompt's "prev-archive" is the link of RFC 5005's archived feeds.

One thing in your pasted URL from t65: the path holds `Inbox`, a name or role rather than a JMAP mailbox id. The next part looks like two ids joined by a dot, and there's a `?u=` account parameter. The default from t66 may therefore not open the message. It's your decision and the template flag covers it; rework t66 if you want a different default.

Before I draft the stories I need three more answers:

**t72. In what order are sibling folders listed on the page?**
- (a) Fastmail's own order, the JMAP `sortOrder`, with ties broken by name
- (b) alphabetically by name

I'd pick (a), so the page matches what you see in Fastmail.

**t73. When one save ticks several new folders and Fastmail fails for one of them, what happens?**
- (a) each folder is handled on its own: the others are saved and published, and the page names the folder that failed and leaves it unticked
- (b) the whole save fails, and nothing is recorded for any folder

I'd pick (a). It's the same rule t63 set for `refresh`.

**t74. What should the markdown file holding the design and stories be called?** I'd suggest `docs/fastmail-feeds.md`.

## Turn 21 (owner)

(no answer)

