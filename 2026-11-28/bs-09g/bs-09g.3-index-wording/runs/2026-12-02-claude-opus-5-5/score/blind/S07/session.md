# Session S07

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory for existing code (`go.mod`, `README.md`, `CLAUDE.md`) and found none, so I'm treating this as a new project. I've loaded the strategy index and the session phases.

**Phase 1: Goal.** I need you to answer three things before I go on to verification and architecture.

**t1:** Who is the actor, and what can they do after this ships that they can't do today? Here is my guess as a story sentence:

> As a Fastmail user who subscribes to newsletters, I need the mail in folders I pick published as Atom feeds, so that I can read it in my feed reader.

Other roles I can see:
- (a) a Fastmail user reading their own mail in a feed reader (my pick)
- (b) someone publishing a mailing list's mail as a public feed for other people
- (c) someone keeping a long-term archive of mail as files

Which is it, or what is the real one?

**t2:** Why do they want it? I need one reason, which becomes the outcome clause. Options I can see:
- (a) to read newsletters next to their other feeds instead of in the inbox (my pick)
- (b) to keep the inbox for person-to-person mail only
- (c) to have a paged archive that any feed reader can walk back through

If two of these are true, one becomes a second feature. Which one is the reason?

**t3:** In one sentence, what is true after this feature ships that is not true today?

## Turn 1 (owner)

t1: (a) — a Fastmail user reading their own mail (newsletters in chosen folders) in their own feed reader.
t2: (a) — to read newsletters alongside their other feeds instead of in the inbox.
t3: Unread mail in the folders I tick shows up as entries in my feed reader, with older items paged back through weekly archive files.

## Turn 2 (session)

Goal is pinned:

> As a Fastmail user who subscribes to newsletters, I need the mail in folders I pick published as Atom feeds, so that I can read newsletters alongside my other feeds instead of in the inbox.

This work builds code, so the architecture phase (phase 3) will run after verification.

**t4:** Here are proposed out-of-scope lines. Strike or keep each one:
- One Fastmail account only: no other accounts, users or mail providers.
- No sending, replying to or composing mail.
- No full-text search over the feeds or archives.
- No feed formats other than Atom (no RSS, no JSON Feed).

**Phase 2: Verification.** First, the calls (correct any by its number):

t5 (call): Unit tests are written in Go with the standard `testing` package, because "Build a Go service".
t6 (call): The E2E tests stand in for Fastmail with captured JMAP responses, and the implementer chooses how, because "E2E tests MUST NOT hit Fastmail … let the agent choose its approach".

Now the questions, each needing its own answer:

**t7:** How do refresh and prune get run? This decides what the E2E tests drive.
- (a) Subcommands of one binary (`serve`, `refresh`, `prune`), with refresh and prune run from cron or a timer you own (my pick)
- (b) Buttons on the mailbox page that post to the service
- (c) The service runs them itself on a schedule while `serve` is up

**t8:** The E2E tests could be written in Go (the main language) with `playwright-go`, or in TypeScript with `@playwright/test`. TypeScript's advantage here is the official runner: fixtures, tracing, parallel workers and the reference docs, which keep a large browser suite easier to work in. `playwright-go` is community-maintained. Which one? My pick is TypeScript.

**t9:** What do you do next with each feed entry, meaning one newsletter in your reader?
- (a) Read the whole newsletter there, so the entry carries the email's HTML body (my pick)
- (b) Skim a summary, then click through to open it in Fastmail
- (c) Both: the full body plus a link to the message in Fastmail

**t10:** How does your feed reader get `feed.xml`?
- (a) A web server you already run serves the output dir, and this service only writes files (my pick)
- (b) This service also serves the output dir over HTTP

**t11:** What happens when you untick a folder that was ticked?
- (a) Refresh stops updating it and its files stay where they are (my pick)
- (b) Its folder in the output dir is deleted
- (c) Unticking is refused once a folder has been saved

**t12:** Prune depends on the time ("older than 1 week", the ISO week). How should the tests get their times? (strategies/time-in-tests.md)
- (a) The week and cutoff decisions take "now" as an argument and are unit-tested with literal times. The E2E tests use mail dated long before any run date, such as 2020, so prune always moves it, and let the program read the real clock. (my pick, time-in-tests#how-tests-get-times 1.1 and 1.2, time-in-tests#fixed-times-far-from-boundaries)
- (b) A time the tests control: the E2E test builds or starts the program with a clock it sets and moves forward. Under time-in-tests#controlled-clock-as-collaborator, that clock is passed in as a collaborator and never read from a test setting in the shipped binary.

## Turn 2 (owner)

t4: Keep all four.
t5, t6: Both correct.
t7: (a), subcommands run from cron.
t8: TypeScript with `@playwright/test`.
t9: (c), the full HTML body plus a link to the message in Fastmail.
t10: (a), my existing web server serves the output dir.
t11: (a), refresh stops and the files stay.
t12: (a).

## Turn 3 (session)

Recorded. One message to finish phase 2.

**t13:** Please approve, or rework, the two happy paths below: one for the mailbox page and one for the `refresh` command. Prune gets its own story later. Names like E1 are labels for the emails within a scenario.

```gherkin
Background:
  Given Fastmail has mailbox "Newsletters" with child mailbox "Tech"
  And "Tech" holds unread email E1 "Go 1.30 is out" received 2020-03-04T10:00:00Z

Scenario: ticking a folder publishes its unread mail
  When the owner saves the mailbox page with "Tech" ticked
  Then output/Newsletters/Tech/initial-archive.xml holds one entry, titled "Go 1.30 is out"
  And output/Newsletters/Tech/feed.xml holds no entries
  And feed.xml's prev-archive link is "initial-archive.xml"
  And the mailbox page, reloaded, shows "Tech" ticked inside the list under "Newsletters"

Scenario: refresh adds mail that arrived since the last check
  Given the owner saved the mailbox page with "Tech" ticked
  And unread email E2 "Rust 2.0 is out" arrived in "Tech" after that save
  When the owner runs refresh
  Then output/Newsletters/Tech/feed.xml holds one entry, titled "Rust 2.0 is out"
  And initial-archive.xml still holds one entry, titled "Go 1.30 is out"
```

**t14:** Which failure is the page's unhappy path? Both of my top two lose data:
- (a) Fastmail fails while the unread mail is fetched on the first save. If the tick is still stored, a later save is no longer "first", so that folder's existing unread mail is never published. My proposed behaviour: the page shows an error, the tick is not stored, and the next save fetches again. (my pick: it happens whenever Fastmail has a hiccup)
- (b) A mailbox named with `/` or `..` makes the mirrored folder land outside the output dir and overwrite files there. My proposed behaviour: the name is written as one safe path segment inside the output dir.

**t15:** Which failure is the CLI's unhappy path? Again both lose data:
- (a) Refresh fails partway through, for example when Fastmail errors on the second folder. If the "last check" has already moved on, an email is never appended. My proposed behaviour: the command exits non-zero, and a folder whose fetch failed keeps its old last-check point, so the next refresh picks the email up. (my pick: it's the common failure, and a stand-in Fastmail can show it)
- (b) Prune stops after removing entries from feed.xml but before the archive file is written, so those entries are gone. This is hard to provoke from outside, and phase 3's replay question settles the write order anyway.

## Turn 3 (owner)

t13: Approved as written.
t14: (a), with your proposed behaviour: show the error, don't store the tick, refetch on the next save.
t15: (a), with your proposed behaviour: exit non-zero and keep the old last-check point for any folder whose fetch failed.

## Turn 4 (session)

**Phase 3: Architecture.** I've read the rule files. Below are the answers that the prompt or a rule settles, as calls. You can correct any of them by its number. After that come the open items, asked one at a time.

**Packaging**
t16 (call): One capability the system owns is following the mailboxes the owner ticks, including when each was last checked, because domain-first-packaging#identify-domains applied to "Saves checkbox state" and "finds new emails since last check".
t17 (call): The other capability is publishing followed mail as Atom feeds with their archive chain, because domain-first-packaging#identify-domains applied to "Creates initial-archive.xml … and feed.xml" and "prune".
t18 (call): Fastmail access sits in a wrapper package that turns JMAP data into the domain's own types, because domain-first-packaging#wrap-external-at-boundary.
t19 (call): That wrapper is named `fastmail`, because the prompt names it "Fastmail" throughout.
t20 (call): The capabilities of t16 and t17 never import each other, and the subcommands coordinate between them, because domain-first-packaging#no-sibling-domain-imports.

**Logic apart from wiring**
t21 (call): Every rule in this design is a pure function that takes its data and "now" as arguments, and the subcommands only coordinate, because compute-or-coordinate#logic-apart-from-collaborators.
t22 (call): Each subcommand's coordinator receives every collaborator it uses, the clock included, already set up, because testing__unit#collaborators-received-set-up.

**Shared data**
t23 (call): The t16 capability owns the ticked set and each mailbox's last-check point, and refresh moves a last-check point only through it, because boundary-communication#single-owner.
t24 (call): The t17 capability owns every file in the output dir, and save, refresh and prune change those files only through it, because boundary-communication#single-owner.
t25 (call): A subcommand holds an exclusive lock on the state directory while it writes, because t7 runs refresh and prune as separate cron processes; not per-folder locks: no gain at this size.

**Replay**
t26 (call): State is kept as a JSON Lines event log, with each write as one line synced to disk, because design-for-replay, Small systems too.
t27 (call): The event log lives in a state directory separate from the output dir, because t10 has your web server serve the output dir.
t28 (call): The feed files are current state, written from the stored events, so a rebuild rewrites them from the log, because design-for-replay, Small systems too.
t29 (call): Every run stores its event before it writes any file, because design-for-replay#act-only-after-stored.
t30 (call): After a first save's event is stored, the run writes initial-archive.xml and then feed.xml, because the prompt has feed.xml's prev-archive point "to initial-archive.xml".
t31 (call): After refresh's event is stored, the run writes feed.xml, because "appends to feed.xml".
t32 (call): After prune's event is stored, the run writes the new archive file and then feed.xml, because the prompt has feed.xml's prev-archive "point to the new archive file".

**Clock**
t33 (call): Weeks and the one-week cutoff are computed in UTC, because utc-computation#utc-unless-one-zone-matters and the prompt names no single person's clock.
t34 (call): Each subcommand reads the clock once and passes that instant on, because time-in-tests#clock-in-coordination-only.

**Technical**
t35 (call): The JMAP session URL is a setting that defaults to Fastmail's, because t6 points the E2E tests at a stand-in.
t36 (call): Each entry's Atom id comes from its Fastmail email id, because the prompt "moves items" between files, and an item that moves keeps its identity.

**Slicing**
t37 (call): There is a slice 0 that proves the new Go binary and the Playwright suite run together, because thin-vertical-slice#needs-slice-zero counts a new project as a new deploy path.
t38 (call): Ticking a folder and getting its unread mail published comes first, as a vertical slice, because thin-vertical-slice#one-slice-not-split case 1 and t2's reason.
t39 (call): Refresh is its own vertical slice, because thin-vertical-slice#one-slice-not-split case 1 and the prompt's "Features".
t40 (call): Prune is its own vertical slice, because thin-vertical-slice#one-slice-not-split case 1 and the prompt's "Features".
t41 (call): The t38 slice is split into choosing mailboxes, then publishing on the first save, because thin-vertical-slice#one-slice-not-split case 2.
(Size reason for t41: about 1,100 changed lines uncut, against about 500.)

**The first open question:**

**t42:** What should the t16 capability be called (domain-first-packaging#name-for-domain)?
- `watch`: stresses that mailboxes are watched for new mail, which covers both the tick and the last-check point. It misleads if it's read as a live push watcher.
- `following`: stresses your ongoing choice to follow a folder. It misleads with its social-media sense.
- `selection`: stresses the checkbox state. It misleads by sounding like a one-off UI pick, and it hides the last-check point.
- `subscription`: stresses ongoing intake. It misleads badly, because your feed reader has subscriptions too.
- `intake`: stresses mail coming in from Fastmail. It's vague about your choice.

I recommend `watch`. It names what the package is responsible for, and its exports read well, as in `watch.Mailbox` and `watch.Checkpoint`.

## Turn 4 (owner)

t42: `watch` is fine, go with it. The calls t16–t41 look right to me, no corrections.

## Turn 5 (session)

t42: the t16 capability is `watch`.

**t43:** What should the t17 capability be called (domain-first-packaging#name-for-domain)? The prompt uses "feed" both for feed.xml and for any Atom file ("Atom feed with all unread"), so there are candidates:
- `feed`: stresses the Atom documents that your reader consumes. It misleads by being read as feed.xml alone, when the package also owns the archives.
- `syndication`: the Atom and RFC 5005 term for publishing feeds and paging them. It's accurate but formal, and it hides the archive chain.
- `archive`: stresses the chain of weekly files. It misleads because feed.xml is not an archive.
- `publication`: stresses that mail becomes something published. It's vague about Atom and the weeks.

I recommend `feed`. In your reader everything here is one feed, paged back through archives, and the exports extend the name without repeating it: `feed.Entry`, `feed.Archive`, `feed.Chain`.

## Turn 5 (owner)

t43: Go with `feed`. It's all one feed to me, with the archives just being its older pages.

## Turn 6 (session)

t43: the t17 capability is `feed`.

**t44:** Does the service change anything in Fastmail, and what marks an email as handled, meaning "already published"?
- (a) Nothing in Fastmail changes. An email counts as handled once a "published" event with its Fastmail id is stored in the event log, and each mailbox's last-check point is read from that log. (my pick: your mail stays exactly as it is, and the service's own log is the record)
- (b) After publishing, the service marks the email as read in Fastmail.
- (c) After publishing, the service puts a keyword such as `$published` on the email, and refresh skips anything that carries it.

## Turn 6 (owner)

t44: (a). Nothing in Fastmail changes; the service's own event log is the record of what's been published, and each mailbox's last-check point comes from that log.

## Turn 7 (session)

t44: nothing in Fastmail changes, and the event log is the record.

**t45:** Should the event log keep a copy of each email's content?
- (a) No copy. Fastmail keeps each email unchanged and findable by its id, so every event holds only the email's id and what was decided about it (its mailbox and the time the entry carries). A file write that a stop cut short is redone by fetching the email again by id; nothing is decided again. (my pick, recommended by design-for-replay#act-only-after-stored and design-for-replay#outside-effect-once-per-event)
- (b) Copy the subject and HTML body into each event. This only covers what Fastmail can no longer give back, which is an email deleted from Fastmail before a rebuild.

## Turn 7 (owner)

t45: (a), no copy. Keep only the email id and what was decided. If an email was deleted from Fastmail before a rebuild, it's fine for it to drop out of the rebuilt feed.

## Turn 8 (session)

t45: no copy. I've recorded your words as accepting loss (c): an email deleted from Fastmail before a rebuild drops out of the rebuilt feed.

**t46:** Two more losses need your acceptance in your own words:
- (a) An email you delete in Fastmail, or move out of a watched folder, **before** refresh sees it is never published. Once it's published, its entry stays in the files until a rebuild. Do you accept that?
- (b) Does Fastmail remove or change mail in the watched folders on its own, for example an auto-purge rule that deletes mail after N days? If it does, any such email that refresh hasn't seen yet is never published. Do you accept that?

## Turn 8 (owner)

t46: (a) Yes, I accept that. Mail deleted or moved out of a watched folder before refresh sees it is never published, and published entries stay until a rebuild.
(b) I don't have any auto-purge rules on the watched folders, but if Fastmail ever removes mail before refresh sees it, I accept that it's never published.

## Turn 9 (session)

t46: losses (a) and (b) are accepted in your words.

**t47:** Which time does each entry carry? It's the time shown in your reader and the time prune ages by.
- (a) When Fastmail received the email (JMAP `receivedAt`, a UTC instant). (my pick: a sender can't fake it, and it orders entries the way your inbox does)
- (b) When the sender says they sent it (the email's `Date` header, `sentAt`).

**t48:** An email's `Date` header arrives with the sender's own offset, such as `+09:00`, and you might care about it: the newsletter went out at 07:00 on the sender's clock. Should entries keep that offset beside the UTC instant (utc-computation#keep-offset-people-read)?
- (a) No. Entries carry only the t47 time in UTC, and the sender's offset is dropped. (my pick: a reader shows times in your own zone anyway)
- (b) Yes. Keep the sender's offset and write the entry's `published` time in it.

## Turn 9 (owner)

t47: (a) receivedAt, the time Fastmail received it.
t48: (a) No, keep only the UTC time and drop the sender's offset.

## Turn 10 (session)

t47: entries carry `receivedAt`. t48: the sender's offset is dropped.

**t49:** The prompt says both "older than 1 week" and "feed.xml always points to the current week". Which rule does prune follow?
- (a) An entry stays in feed.xml exactly when its `receivedAt` falls in the current ISO week (UTC). Every other entry moves to the archive file named for **its own** ISO week, one file per week. A week that already has a file gets the entry added to that file. Archive files that are new in one run are chained oldest first, behind feed.xml's old prev-archive. (my pick: it matches "always points to the current week" and the per-week file names)
- (b) An entry moves once it is more than 7×24 hours old, and the archive file is named for the week prune **runs** in. That file can then hold entries from two weeks, and feed.xml can hold last week's entries.

## Turn 10 (owner)

t49: (a), your pick. Entries stay in feed.xml only if they fall in the current ISO week (UTC), and everything else goes to its own week's archive file, chained oldest first.

## Turn 11 (session)

t49: prune follows rule (a).

t50 (call): An archive file created for a week older than one already in the chain is still linked in right behind feed.xml, because the prompt says "New archive gets prev-archive pointing to feed.xml current prev-archive".

**t51:** Which mail does refresh publish from a watched folder?
- (a) Every email that has turned up in the folder since the last check and is still unread when refresh sees it. This includes mail moved into the folder, using Fastmail's change tracking (JMAP `Email/queryChanges`). (my pick: it matches the first save's "all unread", and a newsletter you've already read on your phone stays out of the feed)
- (b) Every email that has turned up since the last check, read or not.
- (c) Only email whose `receivedAt` is after the last check, so mail moved in from elsewhere is skipped.

## Turn 11 (owner)

t51: (a), every email that has arrived in the folder since the last check (moved-in mail included) and is still unread when refresh sees it.

## Turn 12 (session)

t51: refresh publishes mail that arrived since the last check, moved-in mail included, if it is still unread.

**t52:** If you untick a folder and later tick it again, what happens?
- (a) It resumes. Refresh picks up from the folder's old last-check point, so unread mail that arrived while it was unticked goes into feed.xml, and the existing files are kept. (my pick: nothing is lost, and the chain stays whole)
- (b) It resumes from now. Mail that arrived while the folder was unticked is skipped.
- (c) It counts as a first save again. The service fetches all unread mail and rewrites initial-archive.xml and feed.xml.

## Turn 12 (owner)

t52: (a) — it resumes from the folder's old last-check point, so unread mail that arrived while it was unticked goes into feed.xml, and the existing files are kept.

## Turn 13 (session)

t52: a re-ticked folder resumes from its old last-check point.

**t53:** Who can reach the mailbox page that `serve` runs? Anyone who reaches it can change which of your folders get published.
- (a) `serve` listens on 127.0.0.1 only and has no login. You reach it locally or through an SSH tunnel. (my pick: no credentials to manage, and nothing exposed)
- (b) It listens on a configurable address, behind HTTP basic auth with a password from a setting.
- (c) It listens on a configurable address with no login, and you put it behind your own web server's auth.

## Turn 13 (owner)

t53: (a) — listen on 127.0.0.1 only, no login; I'll reach it locally or over an SSH tunnel.

## Turn 14 (session)

t53: `serve` listens on 127.0.0.1 only, with no login.

**t54:** How does the service get your Fastmail API token?
- (a) From an environment variable, `FASTMAIL_TOKEN`, which cron and `serve` both read. A missing token stops the subcommand with an error naming the variable. (my pick: it suits cron and keeps the secret out of the state and output dirs)
- (b) From a file whose path is a setting, such as `~/.config/…/token`, which must be mode 0600.
- (c) From the macOS Keychain or a secret tool.

## Turn 14 (owner)

t54: (a) — read the token from the `FASTMAIL_TOKEN` environment variable, and fail with an error naming it if it's missing.

## Turn 15 (session)

t54: the token comes from `FASTMAIL_TOKEN`, and the subcommand fails with an error naming the variable if it's missing.

**t55:** t9 put a link to the message in Fastmail on each entry. I don't know Fastmail's web URL scheme for certain, so this one is a fact from your setup. What does the address bar show when you open a newsletter in Fastmail's web app? Paste one with the ids blanked out, and tell me which of these you want:
- (a) Build the link from a URL template setting with placeholders for the mailbox and the email or thread ids, defaulting to the pattern you paste. (my pick: if Fastmail changes its URLs, a setting fixes it)
- (b) Hard-code the pattern you paste.

## Turn 15 (owner)

t55: The address bar shows something like `https://app.fastmail.com/mail/Newsletters/Txxxxxxxx.Mxxxxxxxx?u=xxxxxxxx`, so it has the mailbox name, the thread id, the email id, and my user id. Go with (a): a URL template setting with placeholders for the mailbox, thread id, email id and user id, defaulting to that pattern.

## Turn 16 (session)

t55: the link comes from a URL template setting with `{mailbox}`, `{threadId}`, `{emailId}` and `{userId}` placeholders, defaulting to the pattern you pasted.

**t56:** For a folder nested under another, such as Tech under Newsletters, what does the `{mailbox}` part of the address bar show?
- (a) Only the folder's own name, as in `/mail/Tech/…`
- (b) The path with a separator, as in `/mail/Newsletters.Tech/…` or `/mail/Newsletters%2FTech/…` (please paste which)
- (c) Fastmail's mailbox id, not a name

My pick is (b) with a dot, but this is a fact about Fastmail, so please check one.

## Turn 16 (owner)

t56: (b) with a dot. I checked one: Tech under Newsletters shows as `/mail/Newsletters.Tech/…`.

## Turn 17 (session)

t56: `{mailbox}` is the dot-joined path, such as `Newsletters.Tech`.

**t57:** How does a mailbox name become a folder name in the output dir? The folder names appear in your feed URLs, and a name like `../x` or `a/b` must not escape the output dir.
- (a) Keep the name as it is, percent-encoding only what is unsafe in a path segment (`/`, `\`, `%`, control characters) and a name that is exactly `.` or `..`, so `Tech` stays `Tech` and `a/b` becomes `a%2Fb`. (my pick: folders read like Fastmail, and the encoding can be reversed)
- (b) Slugify: lowercase, with spaces and symbols turned into `-`, so `Tech News` becomes `tech-news`. Two names can collide.
- (c) Use Fastmail's mailbox ids as folder names. That's safe but unreadable.

## Turn 17 (owner)

t57: (a) — keep the names as in Fastmail, percent-encoding only unsafe characters and exact `.`/`..`.

## Turn 18 (session)

t57: names are kept and only unsafe characters are percent-encoded.

**t58:** In what order are mailboxes listed on the page, within each level of nesting?
- (a) Fastmail's own order (JMAP Mailbox `sortOrder`, then name), so the list matches Fastmail's sidebar. (my pick)
- (b) Alphabetical by name.

## Turn 18 (owner)

t58: (a) Fastmail's own order (`sortOrder`, then name), so it matches the sidebar.

## Turn 19 (session)

t58: Fastmail's order, `sortOrder` then name.

**t59:** What title does each folder's feed show in your reader?
- (a) The dot-joined path, as in `Newsletters.Tech`, to match t56. (my pick)
- (b) The path with a slash, as in `Newsletters / Tech`
- (c) Only the folder's own name, as in `Tech`

## Turn 19 (owner)

t59: (a) the dot-joined path, like `Newsletters.Tech`.

## Turn 20 (session)

t59: the feed title is the dot-joined path.

**t60:** Does prune also cover folders you've unticked, whose files t11 keeps?
- (a) Yes. Prune covers every folder that has feed files, so an unticked folder's feed.xml still pages its entries out week by week, and its feed stays consistent. (my pick)
- (b) No. Prune only covers ticked folders, and an unticked folder's files stay frozen as they were.

## Turn 20 (owner)

t60: (a) Yes, prune covers every folder that has feed files, ticked or not, so unticked folders' feeds keep paging out week by week.

## Turn 21 (session)

t60: prune covers every folder that has feed files.

**t61:** If you rename a ticked folder in Fastmail, or move it under another parent, what happens to its files? Your reader is subscribed to the old URL.
- (a) The files stay at the path the folder had when it was first saved, so the subscription keeps working. The page shows the new name, and new entries keep going to the old path. (my pick)
- (b) The files move to the new path, and you resubscribe.
- (c) The files move to the new path, and the old feed.xml keeps a final entry that points to the new URL.

## Turn 21 (owner)

(no answer)

