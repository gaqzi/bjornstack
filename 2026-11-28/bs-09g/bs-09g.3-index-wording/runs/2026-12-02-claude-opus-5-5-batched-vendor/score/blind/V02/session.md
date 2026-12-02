# Session V02

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory has no code yet (no `go.mod`, README or CLAUDE.md), so this is greenfield, and I can't settle anything by reading code. Before any design I need to pin down the goal. I'm treating you as present, so each item below has a thread number. Reply with "t1: …" and so on.

**t1 — Who is this for, and why?** What can someone do once this ships that they can't do today, who is that person, and what single reason makes them want it? Here's my draft, built on a guess:

> As a Fastmail user who reads in a feed reader, I need my unread mail from chosen folders published as an Atom feed, so that I can read it in my feed reader alongside everything else.

If you have more than one reason (for example "read newsletters away from my inbox" *and* "keep a permanent archive"), tell me which one comes first. The other one becomes a second feature.

**t2 — Out of scope.** These are my proposed lines. Tell me which to keep, strike or rework:
- Serving the feed files over HTTP. The service writes files to the output dir, and something else serves them to the reader.
- More than one Fastmail account per running service.
- Attachments and inline images inside feed entries.
- Mail providers other than Fastmail.

**t3 — Exit test.** In one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: Your draft is right. The main reason is to read newsletters and mailing lists in my feed reader instead of my inbox. Keeping a permanent archive comes second; the archive chain exists mainly so the feed stays small.

t2: Keep all four. One clarification on attachments: link to them or mention them if that's easy, but don't embed them.

t3: I pick folders in a web page, and from then on my feed reader shows the unread mail from those folders, with older items moved into weekly archive files linked from feed.xml.

## Turn 2 (session)

I've read the strategies for time in tests, black-box testing, packaging, replay, UTC, slicing, shared data, compute-or-coordinate and unit testing.

**Goal (from t1–t3):**

> As a Fastmail user who reads in a feed reader, I need unread mail from the folders I choose published as Atom feeds, so that I can read newsletters and mailing lists in my feed reader instead of my inbox.

Out of scope: serving the feed files over HTTP; more than one Fastmail account; embedding attachments or inline images in entries; mail providers other than Fastmail.

This builds code, so the architecture phase runs after this one. Next is **verification**: how we'll know it works.

**Calls** (decided by a source, not asked; reply "t<n>: …" to rework one):

- t4 (call): Each selected mailbox gets its own `feed.xml` and `initial-archive.xml` in its mirrored directory, because "on first save for a folder, fetches all unread emails".
- t5 (call): Unit tests are in Go with `go test`, because "Build a Go service".
- t6 (call): Fastmail's JMAP API is stood in for by captured responses, and the implementer picks the tool, because "do not prescribe a specific mocking tool; let the agent choose its approach".
- t7 (call): The E2E tests judge results by reading the files in the output directory, because "Creates initial-archive.xml … and feed.xml".
- t8 (call): Decisions that depend on time (which items prune moves, which week they fall in) get "now" passed in and are tested in unit tests, because time-in-tests#how-tests-get-times (case 1.1).
- t9 (call): E2E tests get time from data dated in 2019, far from any week boundary, while the service reads the real clock, because time-in-tests#fixed-times-far-from-boundaries; not a controlled clock: nothing here unfolds over time.

**Questions:**

**t10 — E2E test language.** The main language is Go, which has a community binding, playwright-go. The alternative is TypeScript with `@playwright/test`, Playwright's official runner, which comes with fixtures, parallel runs and the trace viewer, so the suite stays easier to work in as it grows. Which one? My pick is TypeScript.

**t11 — How do refresh and prune run?** Options:
- (a) `refresh` and `prune` subcommands of the same binary, which you run from cron.
- (b) A timer inside the running service.
- (c) Buttons on the page or HTTP endpoints.

My pick is (a): it keeps the web service to the page and makes each run something you can see.

**t12 — What does the owner do with a feed entry (one email) next?** My guess: read it in the reader, and sometimes follow a link that opens the message in Fastmail's web UI to reply or delete. The entry would carry the HTML body (or the text body if there's no HTML), the sender as author, and the subject as title.

**t13 — Attachments.** Should an entry (a) list each attachment by file name and size, or (b) link to it? A link to a Fastmail blob URL only works with a Fastmail login, so it won't open in most readers. My pick is (a).

**t14 — What does the owner do with an archive file next?** My guess: their reader follows `prev-archive` from `feed.xml` back through the chain to page through older entries, and nothing more.

**t15 — What does prune move, and into which file?** The prompt says both "items older than 1 week" and "feed.xml always points to the current week". My pick: prune moves every entry in `feed.xml` that was **added to the feed** before the current ISO week began (Monday 00:00), into one `archive-<year>w<week>.xml` per ISO week it was added in. Archives chain oldest to newest, and once written an archive never changes. The alternative is to group by the email's received time, but then a mail moved into a folder late belongs to a week whose archive is already written.

**t16 — What counts as "new" for refresh?** Either (a) mail that arrived in the folder since the last check and is still unread at refresh, or (b) every arrival, read or not. My pick is (a), to match the first save's "all unread".

**t17 — Unchecking and re-checking a folder.** My pick: unchecking stops refreshes for that folder and leaves its files alone. Checking it again resumes refresh from its last check, with no second initial archive. Is that what you want?

**t18 — Do you approve this feature-level happy and unhappy path?** These are the E2E tests to write first, driven through the folders page. For the unhappy path I ranked data loss highest: if a failed first fetch still recorded the folder as saved, its unread mail would never be fetched.

```gherkin
Scenario: the owner saves a first folder
  Given a Fastmail account with mailbox "Newsletters" inside mailbox "Lists"
  And unread email "Weekly digest #12" in "Newsletters"
  And read email "Weekly digest #11" in "Newsletters"
  When the owner saves the folders page with "Newsletters" checked
  Then Lists/Newsletters/initial-archive.xml in the output directory has one entry, "Weekly digest #12"
  And Lists/Newsletters/feed.xml has no entries
  And Lists/Newsletters/feed.xml links prev-archive to "initial-archive.xml"

Scenario: a first save whose mail cannot be fetched leaves the folder unsaved
  Given a Fastmail account with mailbox "Newsletters"
  And unread email "Weekly digest #12" in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner saves the folders page with "Newsletters" checked
  Then the page says the save failed because Fastmail could not be reached
  And the output directory has no Newsletters directory
  And the folders page shows "Newsletters" unchecked
```

## Turn 2 (owner)

t10: TypeScript with `@playwright/test` is fine.
t11: (a): `refresh` and `prune` subcommands, run from cron.
t12: Yes, read it in the reader, with a link to open the message in Fastmail to reply or delete. Use the HTML body (text if there's no HTML), sender as author and subject as title.
t13: (a): list attachments by file name and size.
t14: Yes, the reader just follows `prev-archive` back through the chain. Nothing more.
t15: Agreed. Group by when the entry was added to the feed, one archive per ISO week, and archives never change once written.
t16: (a): new arrivals that are still unread at refresh.
t17: Yes, that's what I want.
t18: Approved, both scenarios.

## Turn 3 (session)

Verification is settled: the happy and unhappy paths are approved (t18), the E2E tests run in TypeScript with `@playwright/test` (t10), and the unit tests run in Go with `go test` (t5).

Next is the **architecture**. First, the calls the strategies or your answers settle. Reply "t<n>: …" to rework any of them.

**Capabilities and code shape**
- t19 (call): One capability is the set of mailboxes the owner follows and when each was last checked, because domain-first-packaging#identify-domains.
- t20 (call): One capability is publishing a mailbox's Atom feed and its archive chain, because domain-first-packaging#identify-domains.
- t21 (call): One capability is reading mail from Fastmail, which turns JMAP types into the service's own types, because domain-first-packaging#wrap-external-at-boundary.
- t22 (call): A coordinating layer imports all three for `serve`, `refresh` and `prune`, and none of them imports another, because domain-first-packaging#no-sibling-domain-imports.
- t23 (call): Which entries a prune moves, and into which ISO weeks, is a pure function of the feed's entries and "now", because compute-or-coordinate#logic-apart-from-collaborators.
- t24 (call): Which emails a refresh publishes is a pure function of the unread emails and the ids already published, because compute-or-coordinate#logic-apart-from-collaborators.
- t25 (call): Building each Atom document from its entries and links is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t26 (call): Nesting the mailboxes into a tree is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t27 (call): The coordinators receive the Fastmail client, the event store and the clock already set up, because testing__unit#collaborators-received-set-up.

**Who owns shared data**
- t28 (call): The publishing capability (t20) is the only writer of feed files, and save, refresh and prune go through it, because boundary-communication#single-owner.
- t29 (call): The following capability (t19) owns which mailboxes are followed: the page changes it and refresh only reads it, because boundary-communication#single-owner.

**Replay and the order of steps**
- t30 (call): Events are kept in one JSON Lines file in a state directory, because tenets/design-for-replay.md, "Small systems too".
- t31 (call): Each event is stored before any feed file is written, because design-for-replay#act-only-after-stored.
- t32 (call): After its event is stored, a first save writes `initial-archive.xml`, then `feed.xml`, because design-for-replay#act-only-after-stored.
- t33 (call): After its event is stored, a refresh writes `feed.xml`, because design-for-replay#act-only-after-stored.
- t34 (call): After its event is stored, a prune writes each new archive file and then `feed.xml`, because design-for-replay#act-only-after-stored.
- t35 (call): A run after a stop writes the files for stored events that have none yet and decides nothing again, because design-for-replay#outside-effect-once-per-event.

**Clock**
- t36 (call): ISO weeks are worked out in UTC, because utc-computation#utc-unless-one-zone-matters.

**Slicing**
- t37 (call): There is a slice 0, because thin-vertical-slice#needs-slice-zero.
- t38 (call): Saving folders, refresh and prune are three vertical slices with saving first, because thin-vertical-slice#one-slice-not-split.
- t39 (call): Saving is cut into seeing the folders and saving them, because thin-vertical-slice#one-slice-not-split.

Saving uncut would be about 900 changed lines (JMAP client, page, tree, event store, Atom writer, tests) against a limit of about 500.

**Other choices**
- t40 (call): Refresh publishes each unread email in the mailbox whose id no stored event for that mailbox names, because t16.
- t41 (call): A failed refresh or prune exits non-zero and retries nothing, because the session's pick: the next cron run retries.
- t42 (call): An archive links `prev-archive` and `current` but never `next-archive`, because t15.
- t43 (call): The API token comes from the `FASTMAIL_API_TOKEN` environment variable, and the JMAP session URL is a flag that defaults to Fastmail's, because the session's pick: the stub needs a URL.
- t44 (call): The state directory is separate from the output directory, because the session's pick: the output directory may be published.
- t45 (call): Runs take a lock file in the state directory, and a run waits for one already running, because t28.
- t46 (call): A mailbox's directory uses its name with `/` replaced by `-`, because the session's pick: keeps one level per mailbox.
- t47 (call): Mailboxes are listed by JMAP `sortOrder` and then by name, because the session's pick: matches Fastmail's own order.
- t48 (call): An entry's Atom id is `urn:jmap:email:<emailId>`, because the session's pick: stable across mailbox moves.

**Questions**

**t49 — Name for the following capability (t19).**
- `following` stresses that this is your choice; it reads a little like a verb.
- `subscription` stresses an ongoing follow; it misleads because your feed reader also has "subscriptions".
- `selection` matches the prompt's "selected mailboxes"; it misleads because it sounds like temporary UI state.
- `watchlist` stresses a watched set; it misleads because it implies alerts.

My recommendation is `following`, per domain-first-packaging#name-for-domain.

**t50 — Name for the publishing capability (t20).**
- `feed` stresses the Atom document; it may suggest only `feed.xml` and not the archives.
- `syndication` stresses publishing to readers; it's long and formal.
- `archive` stresses the chain; it hides the current feed.
- `publication` stresses the output; it's vague.

My recommendation is `feed`.

**t51 — Name for the capability that reads Fastmail (t21).**
- `mail` stresses messages and mailboxes; it's neutral about who supplies them.
- `mailbox` misleads because it suggests a single mailbox.
- `inbox` misleads because it suggests only the inbox.
- `fastmail` names the supplier, not the responsibility.

My recommendation is `mail`.

**t52 — Does the service change anything in Fastmail, and what marks an email as handled?**
- (a) Nothing changes in Fastmail. An email is handled once a stored event names its id.
- (b) The email is also marked read once it's in a feed file, which clears your inbox unread counts.
- (c) The email is moved to another mailbox.

My pick is (a), because it never touches your mailbox. (b) is worth considering if the unread counts will bother you.

**t53 — Copy of the mail.** I recommend this: the event log keeps only email ids and decisions, never content. After a stop, a run fetches each email again by id to write its files. The other option is to keep each email's content in the event log, but that is only needed for something Fastmail can't give back, and nothing here is like that. Which do you want?

**t54 — Do you accept these losses?** Please say so in your own words:
- (a) An email you delete or move out of the folder between its event being stored and its file being written (after a crash) is left out of that file.
- (b) Does Fastmail delete mail on its own in folders you'd follow, for example through auto-purge or a rule that removes old mail? If so, the same applies.
- (c) Rebuilding files fetches emails by id, so any email already gone from Fastmail is left out of the rebuilt files.

**t55 — Which times does an entry carry?** My pick: Atom `published` is the email's Date header, and `updated` is when the service added it to the feed.

**t56 — Should entries keep the sender's offset?** An email's Date header carries the sender's offset, for example `+01:00`, and a reader may care when it was written on the sender's clock. Should `published` keep that offset (`…T09:00:00+01:00`), or be written in UTC? This is utc-computation#keep-offset-people-read. My pick is to keep it.

**t57 — The link format for "open in Fastmail".** I don't know Fastmail's web URL format for one message. Could you open a message in Fastmail's web app and paste its URL here, with any personal parts replaced?

**t58 — A followed mailbox renamed or moved in Fastmail.** Should (a) its directory stay where it was first created, or (b) follow the new name? My pick is (a), because moving files would break the URLs your feed reader subscribed to.

## Turn 3 (owner)

t19–t48: all fine as stated.
t49: `following`.
t50: `feed`.
t51: `mail`.
t52: (a). Don't touch anything in Fastmail.
t53: Keep only ids and decisions; refetch by id after a stop.
t54: (a) Yes, I accept losing an email I delete or move during that crash window. (b) I have no auto-purge or delete rules on folders I'd follow, so this doesn't apply. (c) Yes, I accept that rebuilt files leave out mail already gone from Fastmail.
t55: Yes. `published` is the Date header, and `updated` is when it was added to the feed.
t56: Keep the sender's offset.
t57: It looks like `https://app.fastmail.com/mail/<MailboxName>/<emailId>?u=<accountId>`, for example `https://app.fastmail.com/mail/Inbox/M1a2b3c4d5e6f7a8b9c0d1e2f?u=abcd1234`.
t58: (a). The directory stays where it was first created.

## Turn 4 (session)

Everything from t19–t58 is recorded. Before I draft the stories, here are some smaller calls the drafts rely on and three questions.

**Calls**
- t59 (call): The followed folder type is `following.Folder`, because domain-first-packaging#exports-extend-package-name.
- t60 (call): A feed entry is `feed.Entry`, because domain-first-packaging#exports-extend-package-name.
- t61 (call): An archive file is `feed.Archive`, because domain-first-packaging#exports-extend-package-name.
- t62 (call): An email is `mail.Message`, because domain-first-packaging#exports-extend-package-name; not `mail.Email`: it echoes "mail".
- t63 (call): A Fastmail mailbox is `mail.Folder`, because domain-first-packaging#exports-extend-package-name; not `mail.Mailbox`: it echoes "mail".
- t64 (call): The JMAP client is `mail.Client`, because domain-first-packaging#exports-extend-package-name.
- t65 (call): The week in an archive name always has two digits (`archive-2025w01.xml`), because the session's pick: names sort by week.
- t66 (call): An entry's content is always Atom `type="html"`, and a text-only body is escaped inside `<pre>`, because the session's pick: one place to list attachments.
- t67 (call): An attachment is listed as its file name followed by its size in KB, or in MB from 1 MB up, because t13.
- t68 (call): Entries are ordered newest first by `updated`, because the session's pick: readers re-sort anyway.
- t69 (call): Unfollowing and following again is its own vertical story, landing after refresh, because thin-vertical-slice#one-slice-not-split.
- t70 (call): The E2E prune test writes the event log itself, with entries added in 2019, before it starts the service, because time-in-tests#how-tests-get-times.

For t69: even after splitting off seeing the folders, saving is still about 700 changed lines against about 500. Unfollowing is a separate action the owner takes, so it goes to its own story.

**Questions**

**t71 — The Fastmail link for a nested mailbox.** For `Newsletters` inside `Lists`, what goes in the `<MailboxName>` part of the URL: `Lists/Newsletters`, `Lists.Newsletters`, or something else? If you have a nested folder, opening a message there and pasting its URL (with personal parts replaced) would settle it.

**t72 — Do you approve the second pair of feature-level tests?** `refresh` and `prune` are a second kind of entry point (commands), so they get their own happy and unhappy path. For the unhappy path I again ranked lost mail highest:

```gherkin
Scenario: a refresh publishes new unread mail
  Given "Newsletters" followed, with "Weekly digest #12" in its initial archive
  And unread email "Weekly digest #13" arrived in "Newsletters"
  When the owner runs refresh
  Then Newsletters/feed.xml has one entry, "Weekly digest #13"

Scenario: a refresh that cannot reach Fastmail changes nothing
  Given "Newsletters" followed, with "Weekly digest #12" in its initial archive
  And unread email "Weekly digest #13" arrived in "Newsletters"
  And Fastmail fails when the mail in "Newsletters" is fetched
  When the owner runs refresh
  Then refresh exits with a non-zero status
  And Newsletters/feed.xml has no entries
```

**t73 — What should the file holding the design and stories be called?** My pick is `docs/fastmail-feeds-stories.md` in this directory.

## Turn 4 (owner)

t71: Use `Lists.Newsletters`, with the parent and child names joined by a dot, the same way Fastmail shows nested folders in its web URLs.
t72: Yes, I approve both scenarios.
t73: Yes, put the design and stories in one markdown file, `docs/fastmail-feeds-stories.md`.

## Turn 5 (session)

I've written the design and stories to `docs/fastmail-feeds-stories.md`. Each design choice there names who decided it: a strategy step, your answer by thread number, or the session's pick for builder's choices you can correct.

**What's in it**
- **Epic:** the goal sentence, out-of-scope lines, verification (both approved feature-level pairs, how tests get their times, where the Fastmail stub sits) and the architecture tables.
- **Stories:** six, in this order:
  - 0, slice 0: run the feed service and both test suites.
  - 1, the walking skeleton: see my Fastmail folders as they nest, each with a checkbox.
  - 2: publish a folder's unread mail when I first follow it.
  - 3: get new unread mail from followed folders on each refresh.
  - 4: pause a folder's feed and pick it up again later.
  - 5: keep `feed.xml` to this week, with earlier weeks in archives.
- **Order:** 0 → 1 → 2 → 3 run one after another. Stories 4 and 5 can run in parallel once 3 lands.

**Calls made while drafting** (reply "t<n>: …" to rework one):
- t74 (call): The binary is `fastmail-feeds` with `serve`, `refresh` and `prune` subcommands, because the session's pick: one binary for cron and page.
- t75 (call): `serve` answers `GET /healthz`, because the session's pick: slice 0's visible proof.
- t76 (call): Archive files carry the RFC 5005 `<fh:archive/>` marker, because the session's pick: readers recognise archives.
- t77 (call): A feed's Atom id is `urn:jmap:mailbox:<mailboxId>` and its title is the mailbox name, because the session's pick: stable across renames.
- t78 (call): The event names are `FolderFollowed`, `FolderUnfollowed`, `MessagePublished` and `WeekArchived`, because the session's pick: one contract for parallel stories.

**Things to check while reading**
- **Story 2 is about 600 changed lines,** a little over the 500 guideline. It stays one story because the first save, the entry contents and finishing after a crash all serve one rule.
- **The E2E prune test writes the service's event log directly** (t70), with entries dated 2019, so it depends on the event log's format.
- **The `workflow:feedback` skill wasn't available,** so I couldn't run it, and there's no feedback counts line.

**t79 — Do you approve the stories as written in the file?** If not, name the story and the line, and I'll change them in the file.

## Turn 5 (owner)

t79: Yes, I approve the stories as written; t74–t78 calls are fine as they stand.

## Turn 6 (session)

Thanks. The stories in `docs/fastmail-feeds-stories.md` are final as written, and t74–t78 stay as they are.

The stories aren't filed anywhere else, since you asked for a single markdown file and I didn't use a story tracker.

To start building, give an implementer story 0, "Run the feed service and both test suites". Each story after it lands once the one before it has. Stories 4 and 5 can go to two implementers at the same time once story 3 has landed. The event names (t78) and the lock file (t45) are already fixed in the design, so the two won't conflict on them.

## Turn 6 (owner)

DONE

