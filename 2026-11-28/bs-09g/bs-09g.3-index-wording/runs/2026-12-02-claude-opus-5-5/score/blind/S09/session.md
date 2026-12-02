# Session S09

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory: there's no `go.mod` or `CLAUDE.md`, so this looks like a new project and the code can't answer anything yet. Before slicing, I need the goal from you.

**t1:** Who reads these feeds, and why do they want Fastmail folders as Atom feeds? Here's my guess, written as a story sentence:

> As a Fastmail user who follows newsletters, I need the unread mail in the folders I pick published as Atom feeds, so that I can read it in my feed reader instead of my inbox.

Possible reasons I can see:
- (a) Reading in a feed reader is nicer than reading in a mail client.
- (b) It gets newsletters out of the inbox.
- (c) Another program or person consumes the feed, not you.

I'd pick (a). What is the one reason? If two reasons apply, say which one this feature serves.

**t2:** When this ships, what will be true that isn't true today? Please answer in one sentence.

## Turn 1 (owner)

t1: (a) — I want to read my newsletter folders in my feed reader instead of my mail client; your story sentence is right.
t2: My feed reader shows new unread mail from the Fastmail folders I selected, with older items kept in a weekly archive chain instead of being lost.

## Turn 2 (session)

Goal is set:

> As a Fastmail user who follows newsletters, I need the unread mail in the folders I pick published as Atom feeds, so that I can read it in my feed reader instead of my mail client.

This builds code, so the architecture phase will run. Next is **verification**: how a test can prove this works. These questions block the happy-path test:

**t3: How are refresh and prune triggered?** The prompt calls them "features" of a "Go service" and wants Playwright to verify "the full flow". Options:
- (a) Buttons on the mailbox page, backed by HTTP endpoints.
- (b) CLI subcommands, run by cron.
- (c) A timer inside the service.
- (d) HTTP endpoints, called by an outside scheduler.

My pick is (a) plus (d), with the same endpoints behind both. Playwright can then drive the whole flow from one page, and cron can still call the endpoints. Which do you want?

**t4: Which language should the Playwright E2E tests use?** The service is in Go, so Go with `playwright-go` keeps one toolchain. The alternative is TypeScript with `@playwright/test`. Its runner has auto-waiting assertions, fixtures, traces and parallel workers, so the suite stays easier to work in as it grows. My pick is TypeScript. Which do you want?

**t5: How does your feed reader get to the files?** Options:
- (a) The Go service serves the output dir over HTTP.
- (b) Something else publishes the output dir, such as a static host or a synced folder.

My pick is (a). The test can then read the feeds by URL, as a reader would. Which is it?

**t6: What do you do with a feed entry next?** I'm asking about each entry, one per email. My guess: you read the newsletter in the reader. That means the entry carries the email's HTML body (or the text body if there's no HTML), the subject as the title, and the sender as the author. Is that right? Do you also want a link back to the message in Fastmail's web UI?

**t7: What does prune move, and into which file?** The prompt says "older than 1 week" but also "feed.xml always points to the current week", and these can disagree. Options:
- (a) Items from ISO weeks before the current one leave feed.xml. Each goes into the archive file for **its own** week, so one prune can write several archive files, chained oldest to newest.
- (b) Items older than 7 days leave feed.xml. All of them go into one archive file named after the week of the prune run.
- (c) Items older than 7 days leave feed.xml. Each goes into its own week's archive file.

My pick is (a). Then feed.xml always holds exactly the current week, and each archive is one complete week. Which do you want?

**t8: Which time decides an entry's age and week?** JMAP gives two times:
- `receivedAt`: when Fastmail received the mail, in UTC.
- `sentAt`: the sender's `Date:` header, with the sender's offset.

My pick is `receivedAt`, both for the entry's `published` and for prune's week. Senders can't fake it, and it orders entries the way they arrived. Which do you want?

**t9: Should entries keep the sender's offset next to the UTC time?** `sentAt` arrives with the sender's own offset, which a reader might care about ("sent at 07:00 their time"). This is the `utc-computation#keep-offset-people-read` step. My pick is no: entries carry UTC only, and nothing shows the sender's clock. Should they keep it?

**t10: Is there one output folder per selected mailbox?** I'd give each selected mailbox its own folder (e.g. `out/Newsletters/Tech/`), with its own `feed.xml`, `initial-archive.xml` and archives. The alternative is one combined feed for all selected mailboxes. My pick is one folder per mailbox. Which do you want?

## Turn 2 (owner)

t3: (a) plus (d): buttons on the mailbox page, with the same HTTP endpoints callable by cron.
t4: TypeScript with `@playwright/test`.
t5: (a). The Go service serves the output dir over HTTP.
t6: Yes. HTML body (text if no HTML), subject as title, sender as author. Also add a link back to the message in Fastmail's web UI.
t7: (a). Each item goes to its own ISO week's archive, chained oldest to newest.
t8: `receivedAt` for both.
t9: No, UTC only.
t10: One folder per selected mailbox, mirroring the hierarchy.

## Turn 3 (session)

With those answers, here are the verification calls and the questions still open.

**Calls** (each one stands on its source; reply "t<n>: …" to rework one):

- t11 (call): Unit tests are written in Go and run with `go test`, because the prompt says "Build a Go service"; not TypeScript: the logic lives in Go.
- t12 (call): The E2E tests replace Fastmail with a local HTTP server that serves captured JMAP session and method responses, and the service is pointed at it through its JMAP session URL setting, because the prompt says "use captured/mocked JMAP responses" and testing__black-box-integration#real-inside-stub-outside.
- t13 (call): The E2E entry points are the mailbox page in a browser, plus the feed files the service serves over HTTP, because of t3 and t5.

**t14: How should tests get the times that prune depends on?** Prune decides which ISO week each item falls in and whether that week is before the current one. Options from `time-in-tests`:
- (a) The prune decision takes "now" as an argument. Unit tests pass every time in as data. The E2E tests use emails received in 2020, which are always in a past week, so the outcome can't change with the day the suite runs. The current-week side and the week edges are proven in unit tests only.
- (b) The E2E tests start the service with a clock the test controls and move it forward.

My pick is (a), because of time-in-tests#how-tests-get-times (1.1 for the decision, 1.2 for E2E data of some age) and time-in-tests#fixed-times-far-from-boundaries. Which do you want?

**t15: Which failure should be the feature's one unhappy path?** Both of these top candidates lose data:
- (A) **Refresh fails partway.** Fastmail returns an error for "Tech". The page shows the error, feed.xml is unchanged, and the next successful refresh adds the email exactly once. The risk: an email that never reaches the feed, or reaches it twice.
- (B) **Prune into a week that already has an archive.** A late refresh adds a last-week item after last week's archive was written. The next prune adds it to the existing `archive-2020w10.xml` without overwriting what's there, and without linking that week into the chain twice. The risk: archived items silently overwritten.

My pick is (A). It fails whenever Fastmail or the network has a bad moment, while (B) needs a late refresh. Whichever you don't pick becomes a scenario in its own story. Which do you pick?

**t16: Do you approve this happy-path draft?** It's the feature's definition of done.

```gherkin
Scenario: new unread mail in a selected folder reaches its feed
  Given Fastmail mailbox "Newsletters" with child mailbox "Tech"
  And the reader has checked "Tech" on the mailbox page and saved
  And email E1 arrives unread in "Tech" with subject "Weekly digest #42", sender "Ada <ada@example.org>", HTML body "<p>Hello</p>", received 2020-03-04T10:00:00Z
  When the reader presses Refresh on the mailbox page
  Then the feed served for "Newsletters/Tech" has one entry {title: "Weekly digest #42", author: "Ada", content: "<p>Hello</p>", published: 2020-03-04T10:00:00Z, link: E1's message in Fastmail's web UI}
  And that feed's prev-archive link is "initial-archive.xml"
```

Black-box: this scenario, through the mailbox page and the served feed.

## Turn 3 (owner)

t11–t13: fine as called.
t14: (a).
t15: (A), refresh failing partway.
t16: Approved.

## Turn 4 (session)

The verification phase is done. Next is **architecture**. Below are the answers that the prompt or a rule already settles, each a numbered call you can rework by its number. After them is the first open question; I'll ask the open questions one at a time.

**Calls**

- t17 (call): The system owns two capabilities, choosing which mailboxes are followed and publishing a followed mailbox as an archived Atom feed, because domain-first-packaging#identify-domains applied to the prompt's jobs "Saves checkbox state" and "feed construction, archive chain management".
- t18 (call): JMAP types stay inside a wrapper that hands the capabilities their own types, because domain-first-packaging#wrap-external-at-boundary.
- t19 (call): That wrapper package is named `fastmail`, because the prompt says "Connects to Fastmail via JMAP".
- t20 (call): The two capabilities of t17 never import each other, and the HTTP service coordinates between them, because domain-first-packaging#no-sibling-domain-imports.
- t21 (call): Every decision on mailbox, email or feed data is a pure function that receives its data and "now", kept apart from the code that calls Fastmail, the disk or HTTP, because compute-or-coordinate#logic-apart-from-collaborators.
- t22 (call): Coordinators receive every collaborator already built, the clock included, because testing__unit#collaborators-received-set-up.
- t23 (call): t17's selection capability owns which mailboxes are followed, and the feed side only reads it, because boundary-communication#single-owner.
- t24 (call): t17's feed capability owns the output dir and the record of which emails each feed holds, and the file server only reads them, because boundary-communication#single-owner.
- t25 (call): Changes are stored as events in an append-only JSON Lines file, synced to disk before anything acts on them, because design-for-replay.md, Small systems too.
- t26 (call): Each save, refresh or prune stores its events before it writes any file, because design-for-replay#act-only-after-stored.
- t27 (call): After the store, the run writes each archive file it changes, because design-for-replay#act-only-after-stored.
- t28 (call): After the store, the run writes feed.xml, because design-for-replay#act-only-after-stored.
- t29 (call): Every ISO week and date is computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t30 (call): Slice 0 builds the new Go service and runs it under the Playwright suite with the JMAP stand-in, and the service answers one page, because thin-vertical-slice#needs-slice-zero.
- t31 (call): The feature is cut into three vertical slices by trigger (first save, then refresh, then prune), because thin-vertical-slice#one-slice-not-split.

**t32: Does the service change anything in Fastmail, and what marks an email as handled?** Options:
- (a) Nothing changes in Fastmail. An email counts as handled once our event log has stored an event naming that email's JMAP id for that mailbox. Refresh publishes the unread emails in the mailbox whose ids aren't in the log yet.
- (b) The service marks each published email as read in Fastmail.
- (c) The service adds a custom keyword (e.g. `$published-to-feed`) in Fastmail.

My pick is (a). Your mail client stays exactly as it is, and the service only needs read access. Which do you want?

## Turn 4 (owner)

t32: (a). Nothing changes in Fastmail; read-only access is all the service gets, and the event log is what marks an email as handled.

## Turn 5 (session)

**t33: Should the event log keep a copy of each email?** JMAP keeps every email unchanged and findable by its id until someone deletes it. Options:
- (a) **No copy.** An event such as `EntryPublished{mailbox, emailId, receivedAt}` holds the email's id and nothing of its content. If a run stops after storing its events, the next run sees those events and fetches the emails again by id to write the files. It decides nothing a second time.
- (b) **Copy the content.** Each event also holds the subject, sender and body. This only buys something JMAP can't give back, which here is just an email that has since been deleted.

My pick is (a). Which do you want?

## Turn 5 (owner)

t33: (a), no copy. Store only the ids and refetch from JMAP when needed. If an email has been deleted by then, skip it and log that it's gone.

## Turn 6 (session)

**t34: Do you accept these losses?** With no copy, there are three ways content can be lost:
- (a) **You delete an email, or move it out of the followed mailbox,** before a feed file that holds it is rewritten. The rewrite skips it, so the entry disappears from that file. Prune is the main case: it moves entries out of feed.xml. An entry already in a file is only lost if that file is rewritten from the events.
- (b) **Fastmail removes or changes an email on its own.** Examples are auto-purge after N days (Fastmail does this for Trash and Spam), or a filter rule that moves mail later. Does anything like that apply to your newsletter folders?
- (c) **A rebuild or replay finds an email gone.** Per your t33 answer, the run skips it and logs it.

Do you accept (a) and (c) in your own words? And for (b), does Fastmail remove or move mail in these folders on its own?

## Turn 6 (owner)

t34: Yes, I accept (a) and (c): if I delete or move an email out of a followed mailbox before a file holding it is rewritten, it's fine for it to drop out of that file, and a rebuild that finds an email gone should just skip and log it. For (b), no, these are ordinary newsletter folders with no auto-purge or later-moving filter rules; only Trash and Spam auto-purge, and I won't follow those.

## Turn 7 (session)

**t35: What should the capability that holds which mailboxes are followed be called?** (t17's first capability.) Candidates:
- **`selection`** stresses the prompt's own words ("selected mailboxes", "selected folders") and the checkbox. It misleads by sounding like UI state rather than a lasting choice.
- **`subscription`** stresses that you subscribe to a mailbox as you would to a feed. It misleads because your feed reader also has "subscriptions", to the feeds this service serves.
- **`following`** stresses your ongoing act of following a mailbox. It misleads by reading as a verb, and `following.Mailbox` reads oddly.
- **`watchlist`** stresses a kept set of watched mailboxes. It misleads by suggesting alerts or notifications.

My pick is `selection`, with exports like `selection.Mailbox` and `selection.Tree`. Per domain-first-packaging#name-for-domain, it names what the package is responsible for, in the prompt's own vocabulary. Which name do you want?

## Turn 7 (owner)

t35: Go with `selection` — it matches the prompt's wording and the checkboxes; `selection.Mailbox` and `selection.Tree` are fine.

## Turn 8 (session)

**t36: What should the capability that publishes a followed mailbox as an archived Atom feed be called?** (t17's second capability.) The prompt uses "feed" for both feed.xml alone and the whole chain, so here are candidates:
- **`feed`** stresses the thing you subscribe to and read entries from. It misleads because it can be read as feed.xml only, not the archives behind it.
- **`archive`** stresses the weekly chain and prune. It misleads because the current-week feed.xml isn't an archive.
- **`syndication`** stresses Atom and RFC 5005 publishing. It's jargon, and it misleads by hinting at several formats.
- **`publication`** stresses turning a mailbox into something published. It misleads by being vague about what is published.

My pick is `feed`, with exports like `feed.Entry`, `feed.Document` and `feed.Chain`, per domain-first-packaging#name-for-domain. It's the noun you and your reader use, and `feed.Chain` makes the archive half visible. Which name do you want?

## Turn 8 (owner)

t36: Go with `feed`, with `feed.Entry`, `feed.Document` and `feed.Chain` as you proposed.

## Turn 9 (session)

**t37: When you check a parent mailbox, what happens to its children?** Options:
- (a) Each checkbox follows only its own mailbox. Checking "Newsletters" doesn't follow "Newsletters/Tech", and the parent's feed holds only mail filed directly in the parent.
- (b) Checking a parent also follows every child, each with its own feed folder.
- (c) Checking a parent makes one feed holding the parent's mail and all its children's mail.

My pick is (a). It's what nested checkboxes in `<ol>` show, and every feed maps to exactly one Fastmail mailbox. Which do you want?

## Turn 9 (owner)

t37: (a). Each checkbox follows only its own mailbox, and checking a parent doesn't touch its children.

## Turn 10 (session)

**t38: What happens when you uncheck a followed mailbox and save?** Options:
- (a) Refresh and prune stop touching it. Its output folder and files stay where they are, and are still served, frozen. If you check it again later, that counts as a first save: refresh resumes with emails not yet in the log, and no new initial-archive is written.
- (b) The same as (a), except that checking it again writes a fresh initial-archive with whatever is unread at that moment.
- (c) Unchecking deletes the mailbox's output folder.

My pick is (a). Nothing you've read disappears, and the event log already knows which emails were published. Which do you want?

## Turn 10 (owner)

t38: (a). Unchecking freezes the folder in place and keeps serving it; re-checking resumes refresh from the event log with no new initial-archive.

## Turn 11 (session)

**t39: Which emails does refresh add?** Options:
- (a) Only emails that are **unread** in Fastmail when refresh runs and aren't in the log yet. A newsletter you already read in your mail client never reaches the feed.
- (b) **Every** email in the mailbox that isn't in the log yet, read or not. The first save still takes only unread, as the prompt says.

My pick is (a). It matches the first save's "all unread" rule, and the feed shows what you haven't read yet. Which do you want?

## Turn 11 (owner)

t39: (a), only emails that are still unread when refresh runs and aren't in the log yet.

## Turn 12 (session)

**t40: When Fastmail fails for one followed mailbox during a refresh, what happens to the others?** Options:
- (a) **Each mailbox stands alone.** Mailboxes that succeed get their new entries. The failed one is unchanged. The page names the failed mailbox and its error, and the endpoint answers 502 with the same list, so cron sees a failure.
- (b) **All or nothing.** One failure means no mailbox changes in this refresh.

My pick is (a). One broken mailbox shouldn't hold back your other feeds, and the event log makes each mailbox's progress independent anyway. Which do you want?

## Turn 12 (owner)

t40: (a). Each mailbox stands alone; succeeded ones get their entries, the failed one is named with its error on the page, and the endpoint returns 502 so cron notices.

## Turn 13 (session)

**t41: What happens when two runs overlap?** For example, you press Refresh while cron's refresh or prune is running. Options:
- (a) **Queue it.** The service runs one save, refresh or prune at a time. A second request waits for the first to finish, then runs. Because emails already in the log are skipped, a refresh that waited adds nothing twice.
- (b) **Refuse it.** A second request gets 409 "a run is already in progress", and the page says so.

My pick is (a). Cron and the button never have to handle a refusal, and the runs are short. Which do you want?

## Turn 13 (owner)

t41: (a), queue it. One run at a time, the second waits and then runs.

## Turn 14 (session)

**t42: Where does prune put an item from a week that is already in the chain, or that falls between archives?** This happens when an older unread email reaches feed.xml late, for example after you re-check a mailbox (t38). Options:
- (a) **Its own week, always.** If that week's archive exists, the item is added to it and the chain doesn't change. If not, `archive-2020w09.xml` is created and spliced in where it belongs: its prev-archive takes the older neighbour, and the newer neighbour's prev-archive (or feed.xml's) is rewritten to point to it.
- (b) **Its own week if that archive exists. Otherwise it goes into the newest archive the chain has.** No splicing, but an archive can then hold an item from another week.
- (c) **Its own week if that archive exists. Otherwise it gets a new archive linked after the newest one.** The chain is then no longer in week order.

My pick is (a). Every archive then holds exactly one ISO week, and the chain stays oldest to newest, which is what your t7 answer asked for. Which do you want?

## Turn 14 (owner)

t42: (a). Each item goes into its own ISO week's archive. Create and splice in a missing week so the chain stays in week order, oldest to newest.

## Turn 15 (session)

**t43: Which URL should an entry's link use to open the message in Fastmail's web UI?** I can't settle this from code, and I'm not sure of Fastmail's current URL scheme. Options:
- (a) `https://app.fastmail.com/mail/<mailbox name>/<threadId>.<emailId>`, the shape I believe the web app uses when you open a message (unverified).
- (b) A link-template setting you fill in, with `{mailboxId}`, `{threadId}` and `{emailId}` placeholders, with no default value.
- (c) You paste a URL from your browser with a message open, and I derive the template from it.

My pick is (c) if you can paste one now. Otherwise I'd pick (b), so a wrong guess about Fastmail's URL scheme isn't built into the code. Which do you want?

## Turn 15 (owner)

t43: Go with (b), a link-template setting with `{mailboxId}`, `{threadId}` and `{emailId}` placeholders and no default. If the template is empty, entries get no Fastmail link. I'll fill it in myself from my browser once it's running.

## Turn 16 (session)

**t44: Who can reach the service over HTTP?** The mailbox page can change what is followed, and the feeds carry your mail. Options:
- (a) **Local only.** It listens on localhost or your LAN, your feed reader runs where it can reach it, and there's no authentication.
- (b) **Reachable from the internet** (e.g. a cloud feed reader). The feeds and the page sit behind HTTP Basic auth with credentials from settings.
- (c) **Reachable from the internet, feeds only.** Feeds are behind a secret path segment, and the page and endpoints stay on localhost.

My pick is (a) for this feature, with the listen address as a setting. Auth is then its own later feature if you want a cloud reader. Which do you want?

## Turn 16 (owner)

t44: (a) — local only, no auth, listen address as a setting. Auth can be a later feature.

## Turn 17 (session)

**t45: How does the service get its settings and the Fastmail API token?** The settings are the listen address, output dir, data dir for the event log, JMAP session URL and link template. Options:
- (a) **Environment variables for everything,** e.g. `FASTMAIL_API_TOKEN`, `FEEDS_OUTPUT_DIR`, `FEEDS_DATA_DIR`, `FEEDS_LISTEN`, `FASTMAIL_SESSION_URL` (default `https://api.fastmail.com/jmap/session`) and `FASTMAIL_LINK_TEMPLATE`.
- (b) **Command-line flags for the settings, with the token from an environment variable only,** so it never shows in `ps` output.
- (c) **A config file** (TOML), with the token in it.

My pick is (b). Flags are visible and self-documenting via `-help`, and the token stays out of process listings and files. Which do you want?

## Turn 17 (owner)

t45: Go with (b) — flags for the settings, `FASTMAIL_API_TOKEN` from the environment only.

## Turn 18 (session)

**t46: How is a mailbox's output folder named, and what happens when you rename the mailbox in Fastmail?** Options:
- (a) **Fixed at first save.** The path comes from the names at that moment, e.g. `Newsletters/Tech`, with each segment URL-path-escaped and `.`/`..` escaped too, so a name can't escape the output dir. Later renames in Fastmail don't move it, so your feed reader's URL never breaks.
- (b) **Follows renames.** The next run after a rename moves the folder to the new path. The URL changes and the reader's subscription breaks.

My pick is (a). Feed URLs are what your reader subscribes to, and it can't follow a move. Which do you want?

## Turn 18 (owner)

t46: (a) — fix the path at first save, escaped as you describe; renames in Fastmail don't move the folder, so feed URLs stay stable.

## Turn 19 (session)

All the architecture questions are answered. Here are the calls that follow from your answers and the rules. Two questions remain before I show you the stories.

**Calls**

- t47 (call): initial-archive.xml stays the first document of each chain, and a spliced week never goes before it, because the prompt's "feed.xml (empty, with prev-archive pointing to initial-archive.xml)".
- t48 (call): A refresh makes no retry within the run, and the next refresh is the retry for a failed mailbox, because t15.
- t49 (call): The first-save slice is cut into seeing the mailbox tree, then saving a selection, because thin-vertical-slice#one-slice-not-split.
  - Uncut, it's about 900 changed lines, against a limit of about 500.
- t50 (call): The prune slice is cut into the weekly prune, then late items going into an archived or missing week, because thin-vertical-slice#one-slice-not-split.
  - Uncut, it's about 700 changed lines, against a limit of about 500.
- t51 (call): The events are `MailboxSelected`, `MailboxUnselected`, `EntryPublished` and `EntriesArchived`, each naming the mailbox by its JMAP id, because t25, t32 and t33.
- t52 (call): The buttons and cron use `POST /refresh` and `POST /prune`, and saving the checkboxes uses `POST /selection`, because t3.
- t53 (call): The output dir is served under `/feeds/`, because t5 and t46; not at the root: the page lives there.
- t54 (call): Archive documents carry RFC 5005's `fh:archive` marker and a `current` link to feed.xml, because the prompt's "prev-archive" is RFC 5005's link relation.
- t55 (call): Save, refresh and prune each read the clock once and hand that instant to every decision, because time-in-tests#clock-in-coordination-only.
- t56 (call): Unit tests of the week computation use instants east and west of UTC that fall on different dates, because utc-computation#test-east-and-west.
- t57 (call): The Go tests run once with `TZ=Etc/GMT-2` and once with `TZ=Etc/GMT+5`, because utc-computation#run-tests-in-other-zones.
- t58 (call): Each Playwright test starts its own service with its own output dir, event log and JMAP stand-in, because testing__black-box-integration#scope-data-per-test.
- t59 (call): The stories land one after another, because t26 to t28 put every story on one write path.

**t60: In what order should sibling mailboxes appear on the page?** Options:
- (a) Fastmail's own order: JMAP `sortOrder`, then name. The page matches your Fastmail sidebar.
- (b) Alphabetical by name.

My pick is (a). Which do you want?

**t61: What should the stories file be called?** My pick is `stories/fastmail-feeds.md` in the project root. What name do you want?

## Turn 19 (owner)

t60: (a), Fastmail's own order: `sortOrder`, then name.
t61: `stories/fastmail-feeds.md` is fine. Put the design and all the stories in that one markdown file.

## Turn 20 (session)

I've drafted the design and stories below. One more call came up while drafting the save story:

- t62 (call): If a save can't fetch a mailbox's unread mail, it stores no event for that mailbox and shows the mailbox unchecked with Fastmail's error, because t26 and t40.

I couldn't run the `workflow:feedback` step, because no skill-loading tool is available in this session, so there's no counts line for story-definition.

---

## Epic: Read my Fastmail newsletter folders in my feed reader

As a Fastmail user who follows newsletters, I need the unread mail in the folders I pick published as Atom feeds, so that I can read it in my feed reader instead of my mail client.

**Exit test (t2):** "My feed reader shows new unread mail from the Fastmail folders I selected, with older items kept in a weekly archive chain instead of being lost."

**Out of scope:** authentication and access from the internet (t44); changing anything in Fastmail (t32); a scheduler inside the service, since cron calls the endpoints (t3); following renames (t46); guarding against following Trash or Spam (t34: "I won't follow those").

**Design and verification:** every answer from t3 to t62, each with its source, goes in the file under Architecture and Verification. The epic's happy path is the one approved in t16. The unhappy path is (A) from t15:

```gherkin
Scenario: a mailbox Fastmail fails for keeps its feed unchanged and is named
  Given Fastmail mailbox "Newsletters" with child mailbox "Tech"
  And the reader has checked "Tech" on the mailbox page and saved
  And email E1 arrives unread in "Tech" with subject "Weekly digest #42", received 2020-03-04T10:00:00Z
  And Fastmail answers every request about "Tech" with a server error
  When the reader presses Refresh on the mailbox page
  Then the mailbox page names "Newsletters/Tech" as failed
  And the feed.xml served for "Newsletters/Tech" has no entries
```

## Stories (each one lands after the one before it)

**0. Run the service and its browser tests from a fresh checkout** (Slice 0)
- `go build` gives a binary that, started with `-listen`, answers `GET /` with 200.
- `npx playwright test` in `e2e/` starts that binary and passes one test that opens `/`.

Black-box: the page answering 200.

**1. See my Fastmail mailboxes nested, each with a checkbox** (Slice 1, the walking skeleton)

There are two scenarios:
- One scenario checks nesting and order. Given "Newsletters" (sortOrder 20), "Inbox" (sortOrder 10), and "Tech" under "Newsletters" (sortOrder 0), the page shows "Inbox" then "Newsletters" in the top `<ol>`, with "Tech" in an `<ol>` nested in "Newsletters"'s item, and every checkbox unchecked.
- Siblings with equal sortOrder ("Beta", "Alpha") are shown "Alpha" then "Beta".

There is also a checklist item: when Fastmail refuses the token, the page answers 502 with "Fastmail refused the API token".

Constraint: the token is read only from `FASTMAIL_API_TOKEN` and never written to a log, page or file.

Black-box: the nesting scenario.

**2. Follow a mailbox and get its feed of what's unread now**
1. **First save publishes the mail that's unread at that moment.** E1 is unread and E2 is read. After checking "Tech" and saving, `initial-archive.xml` has one entry: E1's title, author, content and published time. `feed.xml` is empty, with prev-archive `"initial-archive.xml"`. "Tech" shows checked, and nothing is served for "Newsletters".
2. **An outline of how an entry is built** from the HTML or text body and the link template. With an empty template, the entry has no link.
3. **Unchecking freezes the feed.** `initial-archive.xml` is still served, and "Tech" shows unchecked.
4. **Re-checking writes no new initial archive.**
5. **An outline of folder paths:** `Newsletters/Tech`, `News%2FLetters`, `%2E%2E`.

There is also a checklist item: a failed fetch leaves the mailbox unchecked with Fastmail's error (t62).

Constraint: events are stored before any file is written, and they hold ids only.

Black-box: scenario 1.

**3. Get newly arrived unread mail into my feed on refresh**
This story makes the epic's happy and unhappy scenarios pass, plus seven more scenarios:
1. An email already in the feed isn't added again.
2. An email read before refresh is skipped.
3. A mailbox that failed catches up on the next refresh.
4. One mailbox failing doesn't hold back another. `POST /refresh` gives 502 naming "Newsletters/Design", and "Tech" gets its entry.
5. An unchecked mailbox isn't refreshed.
6. A mailbox renamed in Fastmail keeps the feed at `Newsletters/Tech`.
7. A re-checked mailbox gets mail that arrived while it was unchecked.

Constraint: one run at a time, and a second request waits.

Black-box: the epic's pair.

**4. Keep only this week in my feed and past weeks in a weekly archive chain**
1. **One past week moves.** E1 (received 2020-03-04) moves to `archive-2020w10.xml`, whose prev-archive is `"initial-archive.xml"`. feed.xml is left empty, with prev-archive `"archive-2020w10.xml"`.
2. **Two past weeks are chained oldest to newest:** w10, then w11.
3. **An outline of week edges, with "now" given.** These all happen when the reader presses Prune at the time in the row:

   | received | it is | goes to |
   |---|---|---|
   | 2026-11-29T23:59:59Z | 2026-11-30T00:00:00Z | archive-2026w48.xml |
   | 2026-11-30T00:00:00Z | 2026-11-30T00:00:00Z | feed.xml |
   | 2024-12-30T10:00:00Z | 2025-01-08T12:00:00Z | archive-2025w01.xml |
   | 2021-01-03T12:00:00Z | 2021-01-11T12:00:00Z | archive-2020w53.xml |
4. **An unchecked mailbox isn't pruned.**

Black-box: scenario 1.

**5. File a late newsletter under its own week in the archive chain**
The Background is that w08 and w10 are already archived. There are three scenarios:
1. A w10 late item is added to `archive-2020w10.xml`, and the chain doesn't change.
2. A w09 item creates `archive-2020w09.xml`, spliced between w08 and w10.
3. A w03 item creates `archive-2020w03.xml` right after `initial-archive.xml` (t47).

Black-box: none.

---

**t63:** Do you approve these stories so I can write them, with the full design, to `stories/fastmail-feeds.md`?

## Turn 20 (owner)

t62: Agreed, store no event and show it unchecked with Fastmail's error.
t63: Approved. Write them, with the full design, to the one markdown file `stories/fastmail-feeds.md`.

## Turn 21 (session)

I wrote the design and all six stories to `stories/fastmail-feeds.md`.

**How the file is laid out:**
- **Epic:** the goal sentence, your exit test from t2, what's out of scope, and the verification, including both black-box scenarios.
- **Architecture:** grouped into tables. Every row says what was decided and who decided it: your answer by thread number, the prompt's words, or the strategy step it cites.
- **Six stories, in order:**
  - Slice 0: the service builds and the browser tests run.
  - Slice 1: see your mailboxes nested, each with a checkbox.
  - Slice 2: first save publishes what's unread now.
  - Slice 3: refresh adds new unread mail.
  - Slice 4: weekly prune into the archive chain.
  - Slice 5: late items go under their own week.
- **Dependency summary:** the stories land one after another, and none can run in parallel.

**Differences from the outline you approved:**
- **How an entry is built (slice 2):** this table checks the content and the link only. I left out how the author is shown when the sender has no display name, because neither you nor a rule decided that. As written, the author is checked only as "Ada" in the first-save scenario.
- **Endpoint responses:** slices 3 and 4 each gained a checklist line that the endpoint answers 200 when it succeeds.
- **Archive markers:** slices 2 and 4 now check that archive files carry the RFC 5005 archive marker and a `current` link to feed.xml. This comes from my call in t54.

**Not done:**
- The `workflow:feedback` step didn't run, because there was no skill-loading tool in this session, so there's no counts line.
- No beads were filed. You asked for the markdown file instead.

**Still for you:** before the happy-path test can pass against real Fastmail, you need to fill in the link-template flag from your browser (t43). The E2E tests use their own template.

## Turn 21 (owner)

(no answer)

