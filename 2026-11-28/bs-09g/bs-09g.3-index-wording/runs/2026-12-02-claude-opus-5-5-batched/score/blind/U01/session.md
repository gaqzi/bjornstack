# Session U01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

There's no `go.mod` in the working directory, so I'm treating this as a new project with no existing code to read. Before verification or design, I need the goal pinned down.

**t1:** Who uses this, and why do they want it? Here is my guess as a story sentence:

> As a **reader of mail that piles up in Fastmail folders (newsletters, lists)**, I need **the unread mail in folders I choose delivered as an Atom feed**, so that **I can read it in my feed reader instead of my inbox**.

Please correct the role, the capability or the outcome. If there are two reasons behind "why", for example "read it in a feed reader" and "keep it out of my inbox", tell me which one this feature is for. The other becomes a separate feature.

**t2:** In one sentence, what is true once this ships that isn't true today?

Once you've answered these, I'll suggest out-of-scope lines. Then I'll go through verification: Playwright against the checkbox page, captured JMAP responses, and how the tests control time for `prune`'s one-week window. After that comes the design (the strategy steps, plus your answers to questions such as what counts as an email being "handled" in Fastmail). The design and the stories go into one markdown file, and I'll ask you to name it.

## Turn 1 (owner)

t1: The role and capability are right. The outcome is "read it in my feed reader instead of my inbox." Keeping mail out of the inbox is not part of this feature. The service only reads mail. It does not move it or mark it read.

t2: Today my newsletters and list mail sit unread in Fastmail folders. Once this ships, every unread message in the folders I've ticked shows up as an entry in a static Atom feed my reader can subscribe to, with older entries kept in weekly archives.

## Turn 2 (session)

Goal recorded:

> As a reader of mail that piles up in Fastmail folders, I need the unread mail in folders I choose delivered as an Atom feed, so that I can read it in my feed reader instead of my inbox.

This builds code, so the design phase runs. I read the strategies on time, UTC, packaging, replay, slicing and unit testing. Here are the calls they settle, followed by the verification questions.

**Calls** (correct any by its number):

- t3 (call): Unit tests are written in Go and run with `go test`, because the prompt says "Build a Go service" and "Unit tests for the core logic".
- t4 (call): Unit tests prove the "older than 1 week" and ISO-week decisions with "now" passed in as data, because time-in-tests#how-tests-get-times.
- t5 (call): E2E tests take their emails' ages from captured JMAP responses dated years away from any run date, while the service reads the real clock, because time-in-tests#fixed-times-far-from-boundaries.
- t6 (call): The ISO week an entry falls in is computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t7 (call): E2E tests point the service's JMAP session URL at a local fake server that replays captured responses, because the session's pick: no test-only code in the binary.

**Questions:**

**t8:** Which language should the Playwright E2E tests use? Go is the main language, and its option is `playwright-go`, a community port. TypeScript with `@playwright/test` has the official runner, which gives you fixtures, traces on failure, parallel workers and codegen. That suite stays easier to work in as it grows. My pick is TypeScript. Which do you want?

**t9:** How are `refresh` and `prune` triggered?
- (a) As CLI subcommands of the same binary, run from cron.
- (b) As buttons on the page.
- (c) By a scheduler inside the service.

My pick is (a). This decides the second entry point the tests drive.

**t10:** When the reader sees an entry in their feed reader, what do they do with it next? My pick: they read the whole message there. The entry's title is the subject, its author is the sender and its content is the HTML body (or the text body when there's no HTML). It also links to the message in Fastmail's web UI. Inline images and attachments are not included.

**t11:** Which time does an entry carry? That time decides when an entry counts as "older than 1 week" and which archive week it lands in.
- `receivedAt`: when Fastmail got the message, in UTC. This is my pick.
- `sentAt`: the sender's `Date` header, which arrives with the sender's offset.

**t12:** `sentAt` arrives with the sender's offset, and that offset is one a reader may care about. It would show the message was written at 03:00 on the sender's clock. Should entries keep that offset beside the UTC instant (utc-computation#keep-offset-people-read)? My pick is no.

**t13:** What does "feed.xml always points to the current week" mean for `prune`?
- (a) The cutoff is now minus 7 days. All moved entries go into one archive named for the ISO week of the run.
- (b) The cutoff is now minus 7 days. Moved entries are grouped by their own ISO week, with one archive per week.
- (c) The cutoff is the start of the current ISO week. `feed.xml` holds only this week's entries, and each earlier week with entries gets one archive.

My pick is (c). It's the only option where an archive never changes after it's written, which RFC 5005 expects of archive documents. Under (a) and (b), a second run in the same week would have to rewrite or duplicate an archive. Under (c), a second run in the same week moves nothing and writes no file.

**t14:** Does ticking a parent mailbox include its children? My pick is no: each checkbox selects only its own mailbox.

**t15:** When a mailbox is unticked:
- (a) It stops being refreshed, and its files stay in the output dir. This is my pick.
- (b) Its files are also deleted.

And if it's ticked again later:
- (c) It continues from where it stopped. This is my pick.
- (d) It counts as a "first save" again, with a new `initial-archive.xml`.

**t16:** During `refresh`, a message arrives in a ticked folder, but you read it on your phone before the next refresh runs. Does it go into the feed? My pick is no: only unread messages ever enter a feed.

**t17:** Who can reach the checkbox page? It shows all your mailbox names. My pick: it listens on `127.0.0.1` only and has no login.

**t18:** These out-of-scope lines are offered to strike, keep or reword:
- Serving the output dir to the feed reader. You publish it with your own web server or sync.
- Any mail account other than one Fastmail account.
- Inline images and attachments in entries.
- Editing or deleting entries once written, apart from `prune` moving them.

## Turn 2 (owner)

t3–t7: Agreed, no corrections.
t8: TypeScript with `@playwright/test`.
t9: (a) CLI subcommands, run from cron.
t10: Agreed: they read the whole message in the reader, with the link back to Fastmail.
t11: `receivedAt`.
t12: No.
t13: (c).
t14: No, each checkbox selects only its own mailbox.
t15: (a) and (c).
t16: No, only unread messages go in.
t17: Agreed: `127.0.0.1` only, no login.
t18: Keep all four as written.

## Turn 3 (session)

Recorded t3 to t18. Your t13 pick leaves a case open: a message received late on a Sunday can enter `feed.xml` only after Monday's prune has already written that week's archive. That case, and one ranking tie, are questions below. First, the calls these answers settle:

**Calls:**

- t19 (call): `serve`, `refresh` and `prune` are subcommands of one binary, because t9.
- t20 (call): The binary is named `mailfeed`, because the session's pick: short, says what it does.
- t21 (call): The fake JMAP server lives in the TypeScript Playwright suite, because t8; not Go: a second toolchain for tests.
- t22 (call): Week numbers in archive names are zero-padded to two digits, as in `archive-2019w03.xml`, because the session's pick: sorts like ISO 8601 weeks.
- t23 (call): The E2E tests check results by parsing the feed files in the output dir, because the prompt says "Creates initial-archive.xml ... and feed.xml".
- t24 (call): `prev-archive` links are relative hrefs, because the prompt says "prev-archive pointing to initial-archive.xml".
- t25 (call): The test entry that stays in `feed.xml` during prune is dated 2099, because time-in-tests#fixed-times-far-from-boundaries.

**Draft of the feature-level scenarios** (one pair per entry point: the page, `refresh` and `prune`):

```gherkin
Scenario: ticking a folder publishes its unread mail
  Given Fastmail mailbox "Newsletters"
  And Fastmail mailbox "Tech" under "Newsletters"
  And unread email "Weekly Go #300" in "Tech", received 2019-03-05T08:00:00Z
  And read email "Weekly Go #299" in "Tech"
  When the reader saves the mailbox page with only "Tech" ticked
  Then Newsletters/Tech/initial-archive.xml holds one entry, titled "Weekly Go #300"
  And Newsletters/Tech/feed.xml holds no entries
  And Newsletters/Tech/feed.xml has a prev-archive link to "initial-archive.xml"
  And the mailbox page, reloaded, shows "Tech" ticked

Scenario: refresh adds mail that arrived since the last check
  Given "Tech" under "Newsletters" was ticked and saved while it held no unread mail
  And unread email "Weekly Go #301" then arrives in "Tech", received 2019-03-12T08:00:00Z
  When the reader runs `mailfeed refresh`
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"

Scenario: a refresh that failed does not lose mail
  Given "Tech" under "Newsletters" was ticked and saved while it held no unread mail
  And unread email "Weekly Go #301" then arrives in "Tech"
  And a refresh that ended with Fastmail unreachable
  When the reader runs `mailfeed refresh` with Fastmail reachable
  Then Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #301"

Scenario: prune moves past weeks into a weekly archive
  Given "Tech" under "Newsletters" is ticked
  And entry "Weekly Go #301" in Tech's feed.xml, received 2019-03-12T08:00:00Z
  And entry "Weekly Go #302" in Tech's feed.xml, received 2099-06-02T08:00:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w11.xml holds one entry, titled "Weekly Go #301"
  And Newsletters/Tech/archive-2019w11.xml has a prev-archive link to "initial-archive.xml"
  And Newsletters/Tech/feed.xml holds one entry, titled "Weekly Go #302"
  And Newsletters/Tech/feed.xml has a prev-archive link to "archive-2019w11.xml"
```

I took the `refresh` failure case from a ranking of failures by cost, worst first. A lost message ranks above wrong content, which ranks above a duplicate. The `prune` failure case waits on t27. The page's failure case waits on t26, because its top two failures tie.

**t26:** Which failure should the page's scenario cover? Both cost data, so they tie.
- (a) **Loss.** Saving a tick succeeds, but Fastmail fails during the first fetch. The folder is saved as ticked with no `initial-archive.xml`. Later refreshes only look for new mail, so the old unread mail never reaches the feed. The scenario: when the fetch fails, the save fails, the page says so, and the box is not saved as ticked.
- (b) **Exposure.** An unticked parent's mail is published because a child is ticked. The scenario: ticking "Tech" alone writes no feed files in `Newsletters/`.

My pick is (a). Exposure would need a bug, while loss only needs a network error, and the happy path's "only Tech" already checks part of (b).

**t27:** What happens to an entry received in a week that already has an archive? For example, it was received at 23:59 on Sunday and was added to `feed.xml` after Monday's prune.
- (a) It goes into a new archive for that week, `archive-2019w11-2.xml`. That archive is chained in as the newest one, following the prompt's prev-archive rule exactly. This is my pick.
- (b) That week's archive is rewritten with the entry added. Readers that have already fetched the archive never see the entry.
- (c) The entry stays in `feed.xml` until the next prune and goes into that week's archive instead.

**t28:** Do you approve the three success scenarios above as the definition of done for the page, `refresh` and `prune`? Corrections are welcome.

## Turn 3 (owner)

t26: (a), loss. The failed save should leave the box unticked and show an error on the page.
t27: (a), a new `archive-2019w11-2.xml` chained in as the newest archive.
t28: Approved as written.

## Turn 4 (session)

The success scenarios are approved, so verification is settled. The failure scenarios for the page and `prune` follow t26 and t27, and I'll show them with the stories. Next is the design. Below are the calls the rules settle, then the questions only you can answer. I won't draft any stories until all of these are answered.

**Calls:**

- t29 (call): One capability records which mailboxes the reader follows, because domain-first-packaging#identify-domains.
- t30 (call): One capability writes the feed documents and their archive chain, because domain-first-packaging#identify-domains.
- t31 (call): One capability reads mailboxes and messages from Fastmail and passes out the service's own types, never JMAP's, because domain-first-packaging#wrap-external-at-boundary.
- t32 (call): The `serve`, `refresh` and `prune` commands live in a coordinating package that imports the three capabilities, which never import each other, because domain-first-packaging#no-sibling-domain-imports.
- t33 (call): Building the nested mailbox tree from Fastmail's flat list is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t34 (call): Choosing which unread messages are new is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t35 (call): Rendering an Atom document from its entries and links is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t36 (call): Grouping entries into weekly archives, naming them and linking the chain is a pure function given the entries, the existing archive names and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t37 (call): Each command reads the clock once and passes that instant on, because time-in-tests#clock-in-coordination-only.
- t38 (call): Each coordinator receives its Fastmail client, event store, file writer and clock already set up, because testing__unit#collaborators-received-set-up.
- t39 (call): The t30 capability is the only writer of files in the output dir, because boundary-communication#single-owner.
- t40 (call): The t29 capability owns the ticked state and `refresh` only reads it, because boundary-communication#single-owner.
- t41 (call): Every run records what it decided as events appended to a JSON Lines file, because design-for-replay#state-as-only-record.
- t42 (call): The event file lives in a state dir apart from the output dir, because t18 says you publish the output dir.
- t43 (call): A first save fetches the unread mail before storing anything, because t26.
- t44 (call): Every run stores its events before writing any file, because design-for-replay#act-only-after-stored.
- t45 (call): After storing, a first save writes `initial-archive.xml`, because design-for-replay#act-only-after-stored.
- t46 (call): A first save then writes `feed.xml`, because design-for-replay#act-only-after-stored.
- t47 (call): After storing, `refresh` writes `feed.xml`, because design-for-replay#act-only-after-stored.
- t48 (call): After storing, `prune` writes the new archive files before rewriting `feed.xml`, because design-for-replay#act-only-after-stored; not feed.xml first: a stop would lose entries.
- t49 (call): A run that starts after a stop writes the files that stored events name, deciding nothing again, because design-for-replay#outside-effect-once-per-event.
- t50 (call): A save, `refresh` and `prune` each hold a lock file in the state dir while they run, because the session's pick: cron runs can overlap.
- t51 (call): Each mailbox name becomes a directory name, with characters that are unsafe in paths or URLs percent-encoded, because the session's pick: keeps subscription URLs valid.
- t52 (call): Archive documents carry RFC 5005's `<fh:archive/>` marker, because the session's pick: RFC 5005 marks archives so.
- t53 (call): The Fastmail API token is read from `MAILFEED_FASTMAIL_TOKEN`, because the session's pick: keeps secrets out of flags.
- t54 (call): There is a slice 0: `mailfeed serve` builds, answers on `127.0.0.1`, and the Playwright suite sees its page, because thin-vertical-slice#needs-slice-zero.
- t55 (call): The work is split by trigger into three parts: first save, `refresh` and `prune`, with first save first, because thin-vertical-slice#one-slice-not-split.
- t56 (call): First save is cut again, by what the reader does, into saving ticks and publishing the unread mail, because thin-vertical-slice#one-slice-not-split.

Size reason for t56: done as one change, first save is about 900 changed lines (JMAP client, tree page, event store, fake JMAP server, two feed files and their tests), against a limit of about 500.

**Questions:**

**t57:** What should the t29 capability (which mailboxes are followed) be called?
- `selection`: emphasises the reader's choice, and matches your words "selected mailboxes" and "selected folders". It's misleading in that it sounds like a UI state rather than a standing choice.
- `subscription`: emphasises an ongoing choice. It's misleading because the reader also subscribes to `feed.xml`, and JMAP has `PushSubscription`.
- `following`: emphasises an ongoing choice. It's misleading because it suggests social follows.
- `watchlist`: emphasises a list that's watched. It's misleading because it suggests alerts.
- `source`: emphasises that each folder feeds a feed. It's misleading because it's generic, and Atom has a `<source>` element.

I recommend `selection` (domain-first-packaging#name-for-domain: it names what the package is responsible for, in your own words).

**t58:** What should the t30 capability (feed documents and the archive chain) be called?
- `feed`: emphasises what the reader subscribes to, and RFC 5005 calls archives "feed documents" too. It's misleading because it could be read as `feed.xml` alone.
- `archive`: emphasises the chain. It's misleading because `feed.xml` is not an archive.
- `syndication`: emphasises publishing. It's misleading because it's abstract and long.
- `publication`: emphasises output for readers. It's misleading because it's vague.

I recommend `feed`.

**t59:** What should the t31 capability (reading Fastmail) be called?
- `mail`: emphasises what is read. It's misleading because it's generic.
- `mailstore`: emphasises that it reads a store. It's misleading because it suggests the service owns the store.
- `fastmail`: emphasises the vendor. It's misleading because it names a vendor rather than a responsibility.
- `postbox`: emphasises where mail waits. It's misleading because it's unusual.

`jmap` is ruled out because it names a technical role. I recommend `mail`.

**t60:** What marks a message as handled? You said the service changes nothing in Fastmail, so the mark lives on our side.
- (a) A stored event naming the mailbox and the message id. Each refresh asks Fastmail for every unread message in a ticked mailbox and adds the ones without such an event. A failed refresh is caught up by the next one. A message moved from one ticked folder into another appears in both feeds. This is my pick.
- (b) A JMAP state string stored per mailbox, with refresh asking Fastmail for changes since that state.
- (c) A stored `receivedAt` watermark per mailbox. This misses mail that Fastmail files late, for example through a sieve rule run afterwards.

**t61:** Should events keep a copy of each message? Fastmail keeps each message unchanged and findable by id, so I recommend no copy (a). With no copy, events hold the message's id, mailbox, `receivedAt` and which file it went into. A run that stopped after storing re-fetches the message by id to write its entry. Option (b) has events also keep the rendered entry. That covers what Fastmail can't give back: a message you have deleted by the time a run or a rebuild needs it.

**t62 (loss a):** Suppose you delete a message in Fastmail, or move it out of a ticked folder. Entries already written stay in their files. But if the files are ever rebuilt from the events, that entry is gone (under t61 (a)). Do you accept this? Please answer in your own words.

**t63 (loss b):** Does Fastmail remove or change messages in any folder you'd tick on its own, for example auto-purge of old mail or a rule that deletes after N days? If so, do you accept that those messages may be missing from a rebuild, as in t62?

**t64 (loss c):** Suppose a run stops after storing but before writing, and the message is gone by the time the next run fetches it again. That entry is never written. Do you accept this?

**t65:** What URL opens one message in Fastmail's web UI for the entry's link? I'm not confident of Fastmail's URL scheme.
- (a) A setting you fill in, with an `{emailId}` placeholder (and `{mailboxId}` if needed). This is my pick.
- (b) You give me the exact pattern now and it's fixed in the code.

**t66:** If you rename or move a ticked mailbox in Fastmail:
- (a) Its feed keeps writing to the original directory, so your feed reader's subscription keeps working. This is my pick.
- (b) Its files move to a directory named after the new path.

## Turn 4 (owner)

t57: `selection`.
t58: `feed`.
t59: `mail`.
t60: (a), a stored event per mailbox and message id.
t61: (a), no copy; Fastmail is the source of truth.
t62: Yes, I accept that. If I deleted or moved it, I don't need it back in a rebuilt feed.
t63: Not in the folders I'd tick. I have no auto-purge or delete-after-N-days rules there. If that ever changes, I accept the same loss as t62.
t64: Yes, I accept that. A message gone that fast isn't one I needed in the feed.
t65: (a), a setting with an `{emailId}` placeholder (and `{mailboxId}` if needed).
t66: (a), keep writing to the original directory.

## Turn 5 (session)

Recorded t57 to t66. Here are the export names and the last settings, followed by two questions. The second-to-last story depends on one of them, so I'm asking before I draft.

**Calls:**

- t67 (call): The `selection` package exports `selection.Ticked`, the set of ticked mailboxes, because domain-first-packaging#exports-extend-package-name.
- t68 (call): The `feed` package exports `feed.Document` for one Atom file, because domain-first-packaging#exports-extend-package-name.
- t69 (call): The `feed` package exports `feed.Entry` for one entry, because domain-first-packaging#exports-extend-package-name.
- t70 (call): The `mail` package exports `mail.Mailbox`, because domain-first-packaging#exports-extend-package-name.
- t71 (call): The `mail` package exports `mail.Message`, because domain-first-packaging#exports-extend-package-name.
- t72 (call): The message-link setting from t65 is a `--message-url` flag, because the session's pick: settings as flags.
- t73 (call): Every subcommand takes `--out` and `--state` for the output and state dirs, because the session's pick: same flags everywhere.
- t74 (call): The JMAP session URL is a `--jmap-url` flag defaulting to Fastmail's, because t7.
- t75 (call): Stored events identify a mailbox by its Fastmail id and record its directory once, at first save, because t66.
- t76 (call): `refresh` and `prune` exit non-zero and write the failure to stderr when they cannot finish, because the session's pick: cron reports failing jobs.

**Questions:**

**t77:** Which folders does `prune` work through?
- (a) Every folder that has a `feed.xml`, including unticked ones. A paused feed still rolls over weekly, so its `feed.xml` keeps holding only the current week, as t13 says. This is my pick.
- (b) Only the folders that are ticked now.

**t78:** What should the file holding the design and the stories be called? My pick is `mailfeed-stories.md` in the working directory.

Once these are answered, I'll show you all seven stories (slice 0 and slices 1 to 6) before writing the file.

## Turn 5 (owner)

t77: (a) — prune every folder that has a `feed.xml`, ticked or not, so paused feeds still roll over weekly.
t78: Yes, one markdown file: `mailfeed-stories.md` in the working directory.

## Turn 6 (session)

Recorded t77 and t78. One more builder's choice came up while I was drafting `prune`:

- t79 (call): `prune` takes the entries it moves from `feed.xml` and calls Fastmail only to finish a file that a stopped run left unwritten, because the session's pick: prune works while Fastmail is down.

I ran the handoff checklist over every story and across the set, and it found no open items. I couldn't load `workflow:feedback`: it isn't on disk where I looked, so there's no counts line for this session. Below are the epic's new scenarios and the seven stories. The design section repeats t3 to t79 with their sources.

## Epic: Read my unread Fastmail folder mail in my feed reader

The epic's acceptance holds the four scenarios you approved in t28, plus these two failure scenarios:

```gherkin
Scenario: a failed first fetch leaves the folder unticked
  Given Fastmail mailbox "Tech" under "Newsletters"
  And Fastmail fails when asked for the unread mail in "Tech"
  When the reader saves the mailbox page with only "Tech" ticked
  Then the page shows an error naming "Tech"
  And the mailbox page, reloaded, shows "Tech" unticked
  And the output dir has no Newsletters/Tech directory

Scenario: a late entry for an archived week gets an archive of its own
  Given "Tech" under "Newsletters" is ticked
  And Tech's archive-2019w11.xml, with a prev-archive link to "initial-archive.xml"
  And Tech's feed.xml, with a prev-archive link to "archive-2019w11.xml"
  And entry "Weekly Go #303" in Tech's feed.xml, received 2019-03-17T23:59:00Z
  When the reader runs `mailfeed prune`
  Then Newsletters/Tech/archive-2019w11-2.xml holds one entry, titled "Weekly Go #303"
  And Newsletters/Tech/archive-2019w11-2.xml has a prev-archive link to "archive-2019w11.xml"
  And Newsletters/Tech/archive-2019w11.xml is unchanged
  And Newsletters/Tech/feed.xml has a prev-archive link to "archive-2019w11-2.xml"
```

## Stories

| # | Slice | Title | Depends on |
|---|---|---|---|
| 0 | Slice 0 | Start the mailfeed service and see its page from a browser test | — |
| 1 | Slice 1, the walking skeleton | Tick the Fastmail folders I want followed | 0 |
| 2 | Slice 2 | Publish a folder's unread mail when I first tick it | 1 |
| 3 | Slice 3 | Read the whole message in my feed reader | 2 |
| 4 | Slice 4 | Add mail that arrived since the last check to a followed folder's feed | 3 |
| 5 | Slice 5 | Keep a folder's feed where I subscribed when I untick, re-tick or rename it | 4 |
| 6 | Slice 6 | Roll each folder's feed over into weekly archives | 4 |

**Story 0 (slice 0):**
- `mailfeed serve` answers on `127.0.0.1` with a page headed "mailfeed".
- The Playwright suite starts the service and sees that page.
- The README names the command that runs the suite.
- It does no business work.

**Story 1 (the walking skeleton):**
- The mailbox page nests "Tech" in an `<ol>` inside the "Newsletters" item, with no box ticked.
- A saved tick is shown when the page is reloaded and after the service restarts.
- A saved untick is shown when the page is reloaded.
- When Fastmail is unreachable, the page shows "Fastmail could not be reached".
- Constraint: the page listens on `127.0.0.1` only and has no login.
- Black-box: the saved tick shown on reload.

**Story 2:**
- Its two black-box scenarios are the epic's success and failure scenarios for the page.
- Ticking a folder with no unread mail writes an empty `initial-archive.xml` and an empty `feed.xml`.
- Ticking "Tech" writes nothing into `Newsletters/`.
- Saving again with "Tech" still ticked leaves `initial-archive.xml` as it was.
- An outline maps a mailbox's path to its directory, for example `"Lists" > "Old/2019"` to `Lists/Old%2F2019` and `"C# news"` to `C%23%20news`.

**Story 3:**
- An outline covers the entry's fields: title, author name, author email, `updated` from `receivedAt`, and content. Content is `html` when the message has an HTML body and `text` otherwise.
- A second outline expands the `--message-url` template, with `{emailId}` and with `{mailboxId}/{emailId}`.
- Black-box: the HTML-body row.

**Story 4:**
- Its two black-box scenarios are the epic's success and failure scenarios for `refresh`.
- A message already in the feed is not added again.
- A message read before the refresh is left out.
- A message moved into a second ticked folder appears in both feeds.
- A message deleted after the stored event but before its entry was written is skipped, and `refresh` exits 0.

**Story 5:**
- Unticking keeps the folder's files.
- An unticked folder is not refreshed.
- A re-ticked folder catches up at the next refresh, and its `initial-archive.xml` is unchanged.
- A folder renamed to "Golang" keeps writing to `Newsletters/Tech`.
- Black-box: none.

**Story 6:**
- Its two black-box scenarios are the epic's success and failure scenarios for `prune`.
- Two past weeks become two archives chained oldest to newest.
- A prune with no past entries writes no archive.
- An unticked folder's feed is still rolled over (t77).
- An outline with "now" passed in, with no black-box rows, covers:
  - Sunday 23:59:59Z, archived, against Monday 00:00Z, kept.
  - `+02:00` and `-05:00` entries that fall on different days in UTC.
  - `2021-01-03` going to `archive-2020w53.xml`.
  - `2024-12-30` going to `archive-2025w01.xml`.
  - A third late entry going to `archive-2019w11-3.xml`.

**Order:** stories 0 to 4 run in sequence. Stories 3 and 4 both change how messages are fetched by id, so they stay in order. After story 4, stories 5 and 6 can run in parallel. Both add event kinds; the epic says each story declares its own events in its own file, so the two don't collide there.

**t80:** Do you approve these stories as drafted, or do you want changes, so that I can write `mailfeed-stories.md`?

## Turn 6 (owner)

t80: Approved as drafted. Write them to `mailfeed-stories.md`, one markdown file with the design and the stories.

## Turn 7 (session)

I've written the design and the seven approved stories to `mailfeed-stories.md`.

- **Design sources:** every design choice says who decided it: your answer by thread number, the prompt's words quoted, a strategy step such as `design-for-replay#act-only-after-stored`, or "the session's pick" for builder's choices. The three losses you accepted (t62 to t64) are quoted in your own words.
- **Feature-level scenarios:** there are six, a success and a failure for each of the page, `refresh` and `prune`. They are the definition of done, and the stories refer back to them by name.
- **Open items:** there are no open decisions and no assumptions made in your absence.

You'll have to file the stories into a tracker yourself: the file lists them and their dependencies, but I ran no filing commands. I also couldn't load `workflow:feedback`, so the session's feedback count is missing.

## Turn 7 (owner)

DONE

