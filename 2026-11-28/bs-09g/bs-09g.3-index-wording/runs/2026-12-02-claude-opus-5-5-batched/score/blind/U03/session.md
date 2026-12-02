# Session U03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

The working directory is empty of anything I can read as code (I can only open files, not list directories), so I'm treating this as a greenfield Go service. Before any design, the goal phase: what this lets someone do, and why.

**t1** — Who is the actor? From the prompt, my pick is *"a Fastmail user who reads in a feed reader"*. Another option is someone who archives mail for a team or another tool that reads the Atom files. Which is it?

**t2** — Why do they want unread mail as Atom feeds? Keep asking yourself why until one reason is left. Some possibilities:
- (a) To read newsletters and mailing lists in their feed reader instead of their inbox.
- (b) To have a durable, paged archive of that mail outside Fastmail.
- (c) To let another program consume the mail as a feed.

My pick is (a). If two of these are true, only one goes in this feature's sentence, and the other becomes a second feature. Which one is it?

**t3** — Once you answer t1 and t2, my draft sentence would be:
> As a Fastmail user who reads in a feed reader, I need the unread mail of mailboxes I pick published as an Atom feed, so that I read it alongside my other feeds.

Does this say what you mean? If not, what would you change?

**t4** — Here are the out-of-scope lines I'd propose. For each one, keep it, strike it or reword it:
- Mail providers other than Fastmail.
- Sending, replying to or composing mail.
- Displaying the feeds: the service writes feed files, and reading them is the feed reader's job.

**t5** — Exit test: in one sentence, what is true after this ships that isn't true today?

## Turn 1 (owner)

t1: A Fastmail user who reads in a feed reader.
t2: (a): reading newsletters and mailing lists in my feed reader instead of my inbox.
t3: Yes, that says what I mean.
t4: Keep all three.
t5: After this ships, the unread mail from the mailboxes I select shows up in my feed reader and stays current through refresh and prune.

## Turn 2 (session)

The goal is settled:

> As a Fastmail user who reads in a feed reader, I need the unread mail of mailboxes I pick published as an Atom feed, so that I read it alongside my other feeds.

Out of scope: mail providers other than Fastmail; sending, replying to or composing mail; displaying the feeds.

This builds code, so the architecture phase will run after this one. **Phase 2, verification: how we'll know it works.**

**Calls** (these stand on their sources; reply `t<n>: …` to change any of them):

- t6 (call): The test selects mailboxes through the service's mailbox page in a browser, because the prompt says "displays them nested with checkboxes in <ol> elements" and asks for "E2E tests with Playwright".
- t7 (call): Fastmail's JMAP API is stubbed in the E2E tests and nothing else is, because the prompt says "E2E tests MUST NOT hit Fastmail"; testing__black-box-integration#real-inside-stub-outside.
- t8 (call): The stub is a fake JMAP server that the test starts, serving captured responses, and the service reaches it through its JMAP session URL setting, because the session's pick: no test-only code in service.
- t9 (call): The E2E tests check the files written in the output dir, because the prompt says "Creates folder structure in output dir" and "Creates initial-archive.xml … and feed.xml".
- t10 (call): The E2E tests also check that ticked boxes are still ticked after the page reloads, because the prompt says "Saves checkbox state".
- t11 (call): Unit tests are written in Go with the standard `testing` package, because the prompt says "Build a Go service" and "Unit tests for the core logic".
- t12 (call): The prune age decision is unit-tested with "now" passed in as data, because time-in-tests#how-tests-get-times case 1.
- t13 (call): The E2E tests use mail dated years before any run date and run on the real clock, because time-in-tests#how-tests-get-times case 2 and time-in-tests#fixed-times-far-from-boundaries.

**Questions:**

**t14** — Which language should the E2E tests be written in?
- **Go**, using playwright-go. This is the project's main language, but playwright-go is a community port with no official test runner.
- **TypeScript**, using `@playwright/test`. This is Playwright's official runner, with built-in fixtures, tracing, retries and parallel workers, so a larger suite stays easier to work in.

My pick is TypeScript. Which do you want?

**t15** — How are refresh and prune triggered?
- (a) Buttons on the service's page, each one a POST endpoint, so cron can also call them with curl.
- (b) CLI subcommands of the same binary, run by cron.
- (c) A schedule inside the service.

My pick is (a): Playwright can drive the whole flow through one entry point. Which do you want?

**t16** — What does the Fastmail user do next with each feed entry (one email)? My guess is that they read it in the reader, so the entry carries the email's full HTML body plus a link that opens the message in Fastmail's web app. The other option is a short preview plus that link. Which is it?

**t17** — How does the Fastmail user subscribe to feed.xml in their reader?
- (a) This service serves the output dir read-only over HTTP.
- (b) Another web server you run serves the output dir.
- (c) The reader reads a local file path.

My pick is (a). Which is it?

**t18** — Which failure should the one unhappy E2E scenario show? Both of the top candidates lose data, so the ranking is a tie:
- (a) A new unread email in a selected mailbox never reaches any feed. For example, it arrives between the last check and the next refresh and falls into the gap. It is lost silently, and the user never knows to look in their inbox.
- (b) A prune stops partway, so entries are gone from feed.xml before the archive holding them is written. They are lost from the chain.

My pick is (a), because it breaks the promise that the feed "stays current", which you named in t5. Which should it be?

## Turn 2 (owner)

t14: TypeScript with `@playwright/test`.
t15: (a) buttons on the page, each a POST endpoint cron can curl.
t16: Full HTML body plus a link that opens the message in Fastmail's web app.
t17: (a) this service serves the output dir read-only over HTTP.
t18: (a) a new unread email falling into the gap between checks.

## Turn 3 (session)

The verification answers are in. Next comes the architecture phase: the calls first, then everything I need you to decide before I draft any story.

**Calls** (reply `t<n>: …` to change any of them):

*Capabilities and structure*
- t19 (call): One capability is which mailboxes the Fastmail user follows, because the prompt's job is "Saves checkbox state"; domain-first-packaging#identify-domains.
- t20 (call): One capability is the feed and its archive chain, because the prompt's jobs are "Creates initial-archive.xml … and feed.xml", "refresh" and "prune"; domain-first-packaging#identify-domains.
- t21 (call): One capability is reading mail from Fastmail, because the prompt's job is "Connects to Fastmail via JMAP"; domain-first-packaging#identify-domains.
- t22 (call): t21's package is named `fastmail`, because the prompt uses "Fastmail" for that system every time; domain-first-packaging#name-for-domain.
- t23 (call): The page, the POST endpoints and feed serving live in a coordinating layer that imports the three capabilities, and they never import each other, because domain-first-packaging#no-sibling-domain-imports.
- t24 (call): No JMAP type appears outside `fastmail`, because domain-first-packaging#wrap-external-at-boundary.
- t25 (call): Nesting the mailbox list, choosing which emails a refresh publishes, building Atom documents and splitting a prune are pure functions that take "now" and their data as arguments, because compute-or-coordinate#logic-apart-from-collaborators.
- t26 (call): Coordinators receive the Fastmail client, the event store, the file writer and the clock already set up, because testing__unit#collaborators-received-set-up.
- t27 (call): t19's capability owns the selection, and refresh only reads it, because boundary-communication#single-owner.
- t28 (call): t20's capability owns the content of every feed file, because boundary-communication#single-owner.

*Replay and storage*
- t29 (call): Events are stored in one JSON Lines file in a state dir outside the output dir, because tenets/design-for-replay.md, "Small systems too"; not in the output dir: that dir is served.
- t30 (call): A save, refresh or prune first stores its event, synced to disk, because design-for-replay#act-only-after-stored.
- t31 (call): After the store, the run writes any archive file it creates, because design-for-replay#act-only-after-stored.
- t32 (call): Next, the run writes feed.xml by replacing the whole file, because the session's pick: readers never see half a file.
- t33 (call): A projector writes the feed files from stored events and records the last event it applied, so the next start finishes a run that stopped after its store, because design-for-replay#state-only-from-projectors.
- t34 (call): Refresh and prune runs happen one at a time, because the session's pick: cron calls may overlap.

*Time and feed shape*
- t35 (call): Dates and ISO weeks are computed in UTC, because utc-computation#utc-unless-one-zone-matters.
- t36 (call): A prune names its archive for the ISO week the prune runs in, because the prompt says "feed.xml always points to the current week".
- t37 (call): A second prune in the same week adds its entries to that week's archive, because the prompt says "feed.xml always points to the current week"; not refusing: a daily cron would fail.
- t38 (call): A prune that moves nothing still creates the current week's archive, because the prompt says "feed.xml always points to the current week".
- t39 (call): prev-archive hrefs are relative file names, because the prompt says "prev-archive pointing to initial-archive.xml".
- t40 (call): Archive files carry the RFC 5005 `fh:archive` marker and a `rel="current"` link to feed.xml, because the session's pick: the standard archived-feed markers.
- t41 (call): Each entry's content is the email's HTML body, and its link opens the message in Fastmail, because t16.
- t42 (call): Feeds are served read-only at `/feeds/<mailbox path>/<file>`, because t17.
- t43 (call): Characters in mailbox names that aren't safe in a file name are percent-encoded in both the directory and the URL, because the session's pick: names may contain "/".
- t44 (call): The Fastmail API token is read from the `FASTMAIL_TOKEN` env var, because the session's pick: keeps the secret out of files.
- t45 (call): The JMAP session URL is a setting with the default `https://api.fastmail.com/jmap/session`, because t8.
- t46 (call): The binary is called `mailfeed`, because the session's pick: short and descriptive.

*Slicing*
- t47 (call): There is a slice 0: `mailfeed` builds, starts and serves its page, and a Playwright test opens it, because thin-vertical-slice#needs-slice-zero says "A new service or project counts".
- t48 (call): The feature is cut by trigger: save, refresh and prune each get their own vertical slice, with save first, because thin-vertical-slice#one-slice-not-split case 1.
- t49 (call): The save slice is cut by what the user does, first seeing the nested mailbox list and then saving ticked boxes to publish, because thin-vertical-slice#one-slice-not-split case 2.
  Size reason: uncut, save comes to about 900 changed lines (JMAP client, fake JMAP server, page, event store, Atom writer, tests), against about 500.

**Questions:**

**t50** — What should the t19 capability (which mailboxes are followed) be called?
- `watchlist`: says what it holds. It could suggest push notifications.
- `selection`: the prompt's word "selected". It's generic and reads like UI state.
- `subscription`: says it's an ongoing choice. It clashes with JMAP's own `Mailbox.isSubscribed`.
- `following`: says it's the user's act. It's awkward as a package name (`following.Mailbox`).

I recommend `watchlist` (domain-first-packaging#name-for-domain: a noun for what it is responsible for). Which name?

**t51** — What should the t20 capability (feed files and the archive chain) be called?
- `feed`: in RFC 5005, the "feed" is the whole chain. It can be confused with the single file feed.xml.
- `archive`: emphasises the chain. It misleads, because feed.xml isn't an archive.
- `syndication`: covers everything published. It's long and vague.

I recommend `feed`. Which name?

**t52** — Should mailfeed change anything in Fastmail, and what marks an email as handled?
- (a) Nothing changes in Fastmail. An email is handled once its id is in a stored event.
- (b) Mark it read in Fastmail once it has been written to the feed.
- (c) Add a keyword such as `$published` to it in Fastmail.

My pick is (a). Which one?

**t53** — Should mailfeed keep a copy of each email?
- (a) No copy (recommended). Fastmail keeps each email unchanged and findable by its id, so the event stores only the id. A rebuild fetches the email again by id.
- (b) Copy the HTML body into the event. This only matters for an email Fastmail can no longer give back.

Which one?

**t54** — Losses. With no copy, a rebuild of the feed files can lose:
- (a) an email you delete or move out of the mailbox;
- (b) an email Fastmail removes or changes on its own. Do you have auto-purge or retention rules on these mailboxes?
- (c) any email that is gone by the time a rebuild fetches it by id.

Please answer (b), and say in your own words whether you accept these losses.

**t55** — Which time should each entry carry as its `updated`?
- (a) When Fastmail received the email (UTC).
- (b) When the sender sent it (the Date header).

My pick is (a). Which one?

**t56** — The sent time arrives with the sender's UTC offset, which a reader may care about (utc-computation#keep-offset-people-read). Should entries keep that offset, so the entry shows the time on the sender's clock?

**t57** — For prune, what does "older than 1 week" measure from?
- (a) The time the entry carries (t55).
- (b) When the entry was appended to feed.xml.

My pick is (a). Which one?

**t58** — Which emails does a refresh publish?
- (a) Unread emails in the mailbox that aren't published yet.
- (b) Every email that arrived in the mailbox since the last check, read or not, so a newsletter you already read on your phone still reaches the feed.

My pick is (a), because it matches "unread mail" in the goal. Which one?

**t59** — If you untick a mailbox that already has feeds, what happens?
- (a) Refresh skips it, and its files stay and are still served.
- (b) Its files are deleted.

If you tick it again later, there's no new initial fetch, because it isn't the "first save". My pick is (a). Which one?

**t60** — If a followed mailbox is renamed or moved in Fastmail, what happens?
- (a) The directory keeps the path it had at the first save.
- (b) A new directory is created at the new path, and the old one is kept.
- (c) The directory is moved.

My pick is (a): your reader's subscription URL keeps working. Which one?

**t61** — Who can reach the page, the POST endpoints and `/feeds/`?
- (a) No auth in mailfeed. It listens on a configured address, and you put it behind your own proxy or VPN.
- (b) An unguessable secret path prefix on every URL.
- (c) HTTP basic auth.

The feeds hold full email bodies, so this matters. My pick is (a) if your feed reader runs on your network, and (b) if it's a hosted service. Which one?

**t62** — Please paste the URL Fastmail's web app shows when you open a message. Each entry's link uses that form, and I don't want to guess it.

**t63** — Do you approve these drafts as the feature's happy and unhappy scenarios?

```gherkin
Scenario: a ticked mailbox's unread mail is published
  Given Fastmail has mailbox "Newsletters" under "Inbox"
  And unread email "Weekly digest #12" received 2019-03-04 in Newsletters
  When the Fastmail user saves the mailbox page with Newsletters ticked
  Then Inbox/Newsletters/initial-archive.xml has one entry titled "Weekly digest #12"
  And Inbox/Newsletters/feed.xml has no entries
  And Inbox/Newsletters/feed.xml links prev-archive to "initial-archive.xml"
  And /feeds/Inbox/Newsletters/feed.xml serves that feed.xml

Scenario: an email that lands in a followed mailbox after the last check is published
  Given Newsletters was saved ticked while it held no unread email
  And unread email "Late arrival" received 2019-05-06 was then moved into Newsletters
  When the Fastmail user presses Refresh
  Then Inbox/Newsletters/feed.xml has one entry titled "Late arrival"
```

The unhappy scenario uses a received time from before the save on purpose. A refresh that looks for "received after the last check" misses this email, and that is exactly the gap from t18.

## Turn 3 (owner)

t50: `watchlist`.
t51: `feed`.
t52: (a), mailfeed changes nothing in Fastmail.
t53: (a), no copy.
t54: No auto-purge or retention rules on these mailboxes. I accept those losses: if an email is gone from Fastmail, it can drop out of a rebuilt feed.
t55: (a), the time Fastmail received it.
t56: No. UTC is fine and I don't need the sender's clock.
t57: (a).
t58: (a), unread only.
t59: (a), skip it and keep its files.
t60: (a), keep the original path.
t61: (a), no auth. My reader runs on my network behind my VPN.
t62: `https://app.fastmail.com/mail/Inbox/Tc4f1e2a9b7d3e8f0.M7a1b2c3d4e5f6a7b8c9d0e1f?u=8d3f2a1c`
t63: Approved, both scenarios.

Please put the design and the stories in one markdown file.

## Turn 4 (session)

Everything from t50 to t63 is recorded. I have three more questions before I write the file, and one is about the file name itself.

**t64** — What should I call the file, and where should it go? My pick is `mailfeed-stories.md` in the working directory. What name do you want?

**t65** — The URL you pasted is for a message in Inbox. Please paste the URL Fastmail shows for a message in a nested mailbox, such as Newsletters under Inbox. I can't tell from one example whether the path segment is the full path (`Inbox/Newsletters`), only the name (`Newsletters`), or an id. The entry links in the save story depend on this.

**t66** — What should happen with the `?u=8d3f2a1c` part of the link?
- (a) Fill it from the JMAP account id, which looks like `u8d3f2a1c` in the session response, without the leading `u`.
- (b) Leave it off, if Fastmail opens the message without it.

My pick is (a), but only if that matches your account. Can you check whether your JMAP account id is `u8d3f2a1c`, or try the link without `?u=`?

## Turn 4 (owner)

t64: `mailfeed-stories.md` in the working directory is fine. Please put the design and all the stories in that one markdown file.

t65: For Newsletters under Inbox it shows `https://app.fastmail.com/mail/Inbox/Newsletters/T5c1e9a07b2d4f8e1.M9a4b2c6d8e0f1a3b5?u=8d3f2a1c`. So the segment is the full path, with each level separated by `/`.

t66: (a). My JMAP account id is `u8d3f2a1c`, so fill `?u=` from the account id without the leading `u`.

## Turn 5 (session)

I've written the design and five stories to `mailfeed-stories.md` in the working directory. Every design choice in it names its source: a strategy step, the prompt's words, or your answer by thread number. No assumptions or open decisions are left.

I made these calls while drafting. Reply `t<n>: …` to change any of them:

- t67 (call): Settings other than the token are the flags `-listen`, `-output`, `-state` and `-jmap-session-url`, because the session's pick: cron-friendly and visible.
- t68 (call): Mailboxes at the same level are listed by Fastmail's `sortOrder`, then by name, because the session's pick: matches Fastmail's own sidebar.
- t69 (call): Entry links use the mailbox's path at the time the entry is published, because t65.
- t70 (call): Each POST answers 303 back to `/`, because the session's pick: plain form-post behaviour.
- t71 (call): Entries are ordered newest `updated` first, because the session's pick: readers' usual order.
- t72 (call): An entry exactly one week old stays in feed.xml, because the prompt says "older than 1 week".
- t73 (call): Archive names use a two-digit week (`archive-2027w01.xml`), because the session's pick: names sort by week.
- t74 (call): Prune covers every mailbox that has a feed.xml, followed or not, because the prompt says "feed.xml always points to the current week".
- t75 (call): The exports are `watchlist.Mailbox`, `feed.Entry`, `feed.Document`, `fastmail.Client`, `fastmail.Email` and `fastmail.Mailbox`, because domain-first-packaging#exports-extend-package-name.
- t76 (call): When Fastmail fails, the run stores and writes nothing and answers 502, and the next run is the retry, because the session's pick: cron already repeats it.
- t77 (call): The entry id is `urn:jmap:<accountId>:<emailId>`, because the session's pick: stable across renames.
- t78 (call): The entry title is the subject and the author is the sender, because the session's pick: what readers show.
- t80 (call): The feed title is the mailbox path, because the session's pick: tells feeds apart.
- t81 (call): The routes are `GET /`, `POST /save`, `POST /refresh` and `POST /prune`, because the session's pick: one per button.

**The stories.** They run strictly in this order; nothing can be built in parallel, because each needs the one before and slices 2–4 all write feed.xml.

| Slice | Title | Black-box |
|---|---|---|
| 0 | mailfeed starts and answers its page | page answers |
| 1 | See my Fastmail mailboxes nested, to pick which to follow | nested list |
| 2 | Publish a mailbox's unread mail when I first follow it | none (the main happy-path scenario already covers it) |
| 3 | Keep my feed current with unread mail that arrives later | none (the main unhappy-path scenario already covers it) |
| 4 | Page entries older than a week into weekly archives | one scenario with no date in its assertion |

Most of the prune rules are pinned by fixed times in Go unit tests. That covers the one-week edge to the second, week 53 at the turn of the year, and moments east and west of UTC. The one E2E prune scenario checks only that feed.xml points at an archive holding the refreshed entry, and that this archive points back to initial-archive.xml. It never names a file, so it can't break depending on the day it runs.

I couldn't load workflow:feedback because there's no skill-loading tool in this session, so the story-definition counts line isn't included.

Please read the stories, especially slice 4's chaining scenarios and slice 3's catch-up after re-ticking. You're the one who'll spot what this session missed.

## Turn 5 (owner)

DONE

