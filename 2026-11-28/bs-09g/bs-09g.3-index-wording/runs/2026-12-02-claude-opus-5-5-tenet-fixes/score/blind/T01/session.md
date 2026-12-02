# Session T01

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I checked the working directory: it's an empty temp directory with no code, so this is a new Go service and the prompt is the only source of facts. I'll start with the Goal phase.

**t1:** Who uses this, and why do they want it? Here is my guess at the story sentence:

> As a Fastmail user who follows newsletters, I need unread mail from the folders I choose published as an Atom feed, so that I can read it in my feed reader instead of my mail client.

Please correct the role, the capability or the outcome. If you have more than one reason for wanting this, tell me which one matters most. I'll keep that one as the outcome, and each other reason becomes its own feature.

**t2:** In one sentence, what is true after this ships that isn't true today? My guess is: "My feed reader shows the unread mail from the Fastmail folders I ticked, and new mail appears there after a refresh." I can only use your own answer to this, so please give it in your words.

## Turn 1 (owner)

t1: That's right: I'm a Fastmail user who'd rather read newsletters and mailing lists in my feed reader than my mail client. The main reason is reading them in the feed reader. A second reason is keeping my inbox uncluttered, and that can be its own feature.

t2: After this ships, my feed reader shows unread mail from the Fastmail folders I selected, and new mail shows up there each time I run refresh.

## Turn 2 (session)

The Goal is settled:

> As a Fastmail user who'd rather read newsletters and mailing lists in a feed reader than in a mail client, I need unread mail from the Fastmail folders I choose published as Atom feeds, so that I can read it in my feed reader.

Exit test (your t2): "After this ships, my feed reader shows unread mail from the Fastmail folders I selected, and new mail shows up there each time I run refresh."

This builds code, so the architecture phase will run. Next is verification: how we'll know it works. A few of these questions decide what the stories are, so I'm asking them together.

**t3:** Here are my proposed out-of-scope lines. Which should I keep, strike or reword?
- Keeping the inbox uncluttered (your second reason; it becomes its own feature).
- Composing, replying to or sending mail.
- Mail providers other than Fastmail, and more than one Fastmail account.

**t4:** What do the tests drive? The mailbox list with checkboxes is clearly a web page. For **refresh** and **prune**, the options are:
- (a) Subcommands of the same Go binary, like `mailfeed refresh`. You said "each time I run refresh", and a subcommand is easy to put in cron.
- (b) Buttons on the page, backed by HTTP endpoints.
- (c) Both.

I'd pick (a).

**t5:** Does each selected mailbox get its own `feed.xml`, `initial-archive.xml` and weekly archives inside its mirrored folder? Or is there one feed for all of them? I'd pick one feed per mailbox folder, so each newsletter is its own subscription.

**t6:** Which language should the Playwright E2E tests use?
- **Go**, the project's main language, through playwright-go (a community binding).
- **TypeScript** with `@playwright/test`, the official runner. It has built-in fixtures, parallel workers and a trace viewer, and it's the best-maintained binding, so the suite stays easier to work in as it grows.

I'd pick TypeScript. Which do you want?

**t7:** On the mailbox page, what do you do with a mailbox next? Ticking one is covered. What should happen when you untick a mailbox you saved earlier? I'd pick: refresh stops fetching it, and its folder and feed files stay as they are.

**t8:** For a feed entry (one email), what do you do with it next? I'd guess you read it in the feed reader and sometimes open the original. So my pick is:
- The entry's content is the email's HTML body, or its text body when there's no HTML.
- The entry links to the message in Fastmail's web app.

**t9:** For a mailbox's `feed.xml`, what do you do with it next? Your feed reader has to reach it. Options:
- (a) The Go service also serves the output directory over HTTP, at a URL you subscribe to.
- (b) The service only writes files, and you serve or sync the output directory yourself.

I'd pick (b). It keeps the service to one job.

**t10:** For an archive file, what do you do with it next? I'd guess nothing by hand: your feed reader follows `prev-archive` back through the chain (RFC 5005 archived feeds) when you page back. Is that right, or do you open archives some other way?

**t11:** Which items does prune move, and which week names the archive? The prompt says "older than 1 week", and it also says feed.xml "always points to the current week". Those two can disagree. Options:
- (a) Every item whose ISO week is before the current ISO week moves to `archive-<that week>.xml`, one file per week. After a gap of several weeks, prune writes several archives chained oldest to newest. feed.xml then holds exactly the current week.
- (b) Every item received more than 7×24 hours before prune runs moves into one archive named for the week prune runs in.

Either way, an item's time is when Fastmail received the email. I'd pick (a).

**t12:** How should the tests get the times that prune depends on? Per `time-in-tests#how-tests-get-times`, the options are:
- (a) Prune's decision is a function given "now" and the items, unit-tested with times passed in as data. The Playwright test uses emails dated years back, so the outcome can't change whatever day it runs (`time-in-tests#fixed-times-far-from-boundaries`). No clock override ships in the program.
- (b) A time the tests control: a clock passed in where the program is built for the test.

I'd pick (a). The test shows a decision about the age of data, which is step 1.1 for the unit tests and step 1.2 for the E2E test.

Calls:
- **t13 (call):** The E2E tests stand in for Fastmail with captured JMAP responses, and the implementer chooses the mechanism, because the prompt says "use captured/mocked JMAP responses (do not prescribe a specific mocking tool; let the agent choose its approach)".
- **t14 (call):** Unit tests are Go with `go test`, because the prompt says "Build a Go service" and "Unit tests for the core logic (feed construction, archive chain management, etc.)".

## Turn 2 (owner)

t3: Keep all three as written.
t4: (a), subcommands of the same binary.
t5: One feed per mailbox folder.
t6: TypeScript with @playwright/test.
t7: Agreed. Refresh stops fetching it, and its folder and files stay as they are.
t8: Agreed. Use the HTML body, falling back to text, and link to the message in Fastmail's web app.
t9: (b), the service only writes files.
t10: Yes, the reader follows prev-archive. I don't open archives by hand.
t11: (a), one archive per ISO week. feed.xml holds exactly the current week.
t12: (a).
t13: Fine.
t14: Fine.

## Turn 3 (session)

Thanks, all recorded. Here is the verification draft: the feature-level happy and unhappy scenarios that define done. The tests drive two kinds of entry point, so there are two boundaries and two pairs.

**Entry points**
- The mailbox page, driven in a browser (t4).
- The `refresh` and `prune` subcommands of the same binary (t4). They are one kind of entry point, so they share one boundary.

**What the tests observe**
- The Atom files under the output directory, one folder per selected mailbox (t5).
- The page's checkboxes after a reload.
- Each subcommand's exit status.

**What is stood in for:** Fastmail's JMAP API, using captured responses (t13).

**Tests:** E2E in TypeScript with `@playwright/test` (t6). Unit tests in Go with `go test` (t14). For time, prune's decision is unit-tested with "now" passed in, and the E2E data is dated years back (t12).

**What you do with each output next:**
- A mailbox row: tick it, or untick it to stop fetching (t7).
- An entry: read it, or open it in Fastmail (t8).
- `feed.xml`: you serve the files yourself and subscribe (t9).
- An archive: your reader follows `prev-archive` (t10).

```gherkin
# Boundary 1: the mailbox page
Background:
  Given a Fastmail account with mailbox "Newsletters"
  And mailbox "Rust Weekly" under "Newsletters"
  And unread email "This Week in Rust 580" in "Rust Weekly"

Scenario: saving a ticked mailbox publishes its unread mail
  And read email "This Week in Rust 579" in "Rust Weekly"
  When the owner saves the mailbox page with "Rust Weekly" ticked
  Then Newsletters/Rust Weekly/initial-archive.xml holds one entry, "This Week in Rust 580"
  And Newsletters/Rust Weekly/feed.xml holds no entries
  And Newsletters/Rust Weekly/feed.xml has prev-archive "initial-archive.xml"
  And the reloaded mailbox page shows "Rust Weekly" ticked

Scenario: saving again leaves an already published mailbox's files alone
  And "Rust Weekly" was saved earlier
  And Rust Weekly's feed.xml holds entry "This Week in Rust 581"
  And mailbox "Go Weekly" under "Newsletters"
  When the owner saves the mailbox page with "Rust Weekly" and "Go Weekly" ticked
  Then Rust Weekly's initial-archive.xml holds one entry, "This Week in Rust 580"
  And Rust Weekly's feed.xml holds one entry, "This Week in Rust 581"

# Boundary 2: the refresh and prune subcommands
Scenario: refresh adds mail that arrived since the last check
  Given "Rust Weekly" saved with initial archive holding "This Week in Rust 580"
  And email "This Week in Rust 581" arrived in "Rust Weekly" after that save
  When the owner runs refresh
  Then Rust Weekly's feed.xml holds one entry, "This Week in Rust 581"

Scenario: mail is not lost when a refresh fails
  Given "Rust Weekly" saved with initial archive holding "This Week in Rust 580"
  And email "This Week in Rust 581" arrived in "Rust Weekly" after that save
  And the owner's previous refresh failed because Fastmail was unreachable
  When the owner runs refresh
  Then Rust Weekly's feed.xml holds one entry, "This Week in Rust 581"
```

Why these two unhappy scenarios: each is the top-ranked failure at its boundary, and both are about data lost.
- **Mailbox page:** a second save could re-fetch or overwrite a mailbox that's already published, which would drop entries that refresh added.
- **Subcommands:** a failed refresh could still move "last check" forward, so that mail never reaches your reader.

Other failures, such as a duplicate entry or a bad Fastmail token, go into the stories whose rules they show.

**t15:** Do you approve this verification draft, the happy paths in particular? Say what to change if not.

## Turn 3 (owner)

t15: Approved, with one addition: add a happy-path scenario for prune at the subcommand boundary. An entry older than a week should move from feed.xml into archive-<ISO year>w<ISO week>.xml. The new archive's prev-archive should point to feed.xml's old prev-archive, and feed.xml's prev-archive should then point to the new archive.

## Turn 4 (session)

The prune scenario is now part of the approved verification, and the verification exit test passes.

The architecture phase is next. I've read the rules for its questions. Below are the answers that a rule or your prompt settles, as numbered calls. Reply to any of them by number to change it. Until a capability has a name, I refer to it by the number of the thread that introduced it.

**Capabilities**
- t16 (call): The system owns a capability for reading mailboxes and mail from Fastmail, because domain-first-packaging#identify-domains.
- t17 (call): No JMAP type leaves the t16 capability, because domain-first-packaging#wrap-external-at-boundary.
- t18 (call): The system owns a capability for which mailboxes the owner has selected, because domain-first-packaging#identify-domains.
- t19 (call): The system owns a capability for the published feeds and their archive chain, because domain-first-packaging#identify-domains.
- t20 (call): The page and the subcommands are a coordinating layer that imports the t16, t18 and t19 capabilities, none of which imports another, because domain-first-packaging#no-sibling-domain-imports.

**Logic kept apart from calls to outside systems**
- t21 (call): Turning Fastmail's flat mailbox list into the nested list is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t22 (call): Choosing which of a mailbox's emails to publish is a pure function of its emails and the record of published ones, because compute-or-coordinate#logic-apart-from-collaborators.
- t23 (call): Building an Atom document with its prev-archive link is a pure function, because compute-or-coordinate#logic-apart-from-collaborators.
- t24 (call): Prune's split of feed entries into ISO-week archives is a pure function given "now", read once per run, because time-in-tests#clock-in-coordination-only.
- t25 (call): Each subcommand and the page handler receives its Fastmail client, event store and file writer already set up, because testing__unit#collaborators-received-set-up.

**Who owns shared data**
- t26 (call): The t18 capability owns which mailboxes are selected; the page changes it and refresh only reads it, because boundary-communication#single-owner.
- t27 (call): The t19 capability owns the feed files and the record of published emails; save, refresh and prune change them only through it, because boundary-communication#single-owner.

**After a stop**
- t28 (call): Every change is stored as an event in one append-only JSON Lines file, because tenets/design-for-replay.md, Small systems too.
- t29 (call): A run stores its event first and writes files after, because design-for-replay#act-only-after-stored.
- t30 (call): After storing, save writes the mailbox's initial-archive.xml, because "Creates initial-archive.xml (Atom feed with all unread)".
- t31 (call): Then save writes the mailbox's feed.xml, because "feed.xml (empty, with prev-archive pointing to initial-archive.xml)".
- t32 (call): After storing, refresh rewrites feed.xml, because "appends to feed.xml".
- t33 (call): After storing, prune writes each archive-<ISO year>w<ISO week>.xml, because "Moves items older than 1 week from feed.xml into archive-<ISO year>w<ISO week>.xml".
- t34 (call): Then prune rewrites feed.xml, because "feed.xml prev-archive updates to point to the new archive file".
- t35 (call): Feed files are written only by a projector applying stored events, so they can be rebuilt, because design-for-replay#state-only-from-projectors.
- t36 (call): A refresh that cannot reach Fastmail stores no event, because t15 approved "mail is not lost when a refresh fails".

**Clock**
- t37 (call): Weeks and dates are computed in UTC, because utc-computation#utc-unless-one-zone-matters.

**Slicing**
- t38 (call): There is a slice 0, because thin-vertical-slice#needs-slice-zero.
- t39 (call): Slice 0 shows the new Go binary serving a page that the Playwright suite loads, with no business work, because thin-vertical-slice#slice-zero-wires-only.
- t40 (call): The feature is cut into vertical slices for its parts (save, refresh and prune), with save first, because thin-vertical-slice#one-slice-not-split.
- t41 (call): The save part is cut again by what you do (see the nested list, then save your ticks), because thin-vertical-slice#one-slice-not-split.

Why t41 makes a second cut: uncut, the save part is about 900 changed lines against the limit of about 500. That size includes the JMAP client, the nested page, the event store, the Atom writer and both test harnesses.

Next come the questions, one at a time.

**t42:** What should the t18 capability be called? It holds which mailboxes you have chosen to publish. The candidates:
- **`selection`**: stresses your ticking, and matches the prompt's "selected mailboxes". It misleads by being generic: it doesn't say the choice persists and drives refresh.
- **`subscription`**: stresses an ongoing choice to follow a mailbox. It misleads because your feed reader also has subscriptions (to feed.xml), so the word means two things.
- **`following`**: stresses that refresh keeps watching. It misleads with its social-media sense, and it's a gerund rather than a noun.
- **`watchlist`**: stresses the list that refresh walks. It misleads by sounding like alerting or monitoring.
- **`publication`**: stresses that a ticked mailbox is published. It misleads by overlapping with the t19 capability, which writes the published files.

I recommend `selection`. Per domain-first-packaging#name-for-domain, the name should say what the package is responsible for, and that is the set of mailboxes you selected, in the prompt's own word.

## Turn 4 (owner)

t42: `selection` — go with it.

## Turn 5 (session)

Recorded: t18 is named `selection`.

**t43:** What should the t16 capability be called? It reads mailboxes and emails from Fastmail and hands the rest of the system its own types (t17). The candidates:
- **`mail`**: stresses what it supplies, the messages and the mailboxes they sit in. It misleads by being broad enough to suggest sending, which is out of scope (t3).
- **`mailbox`**: stresses the folders you tick. It misleads because it also hands out emails, and it overlaps with `selection`, which holds mailbox choices.
- **`fastmail`**: stresses the one provider it talks to. It misleads by naming a vendor rather than what the package is responsible for, and the rule asks for a business noun.
- **`jmap`**: stresses the protocol. It names a technical role, which domain-first-packaging#identify-domains calls out as the bad case.
- **`postbox`**: stresses where mail is collected from. It misleads by being unfamiliar, so a reader has to learn what it means.

I recommend `mail`. Per domain-first-packaging#name-for-domain it names what the package is responsible for, the mail being read. Its exports would read as `mail.Message` and `mail.Mailbox`, with no repeated words (domain-first-packaging#exports-extend-package-name).

## Turn 5 (owner)

t43: `mail` — it's read-only by scope, so the sending connotation isn't a real risk; `mail.Message` and `mail.Mailbox` read well.

## Turn 6 (session)

Recorded: t16 is named `mail`.

**t44:** What should the t19 capability be called? It owns each mailbox's `feed.xml`, `initial-archive.xml` and weekly archives, the prev-archive chain between them, and the record of published emails (t27). The prompt uses "feed" both for `feed.xml` alone and for any Atom file ("initial-archive.xml (Atom feed…)"), so the word points at two things. The candidates:
- **`feed`**: stresses what your reader subscribes to. It misleads by reading as `feed.xml` alone, while the package also owns the archives.
- **`archive`**: stresses the chain of weekly files. It misleads because it suggests only old entries, while `feed.xml` holds the current week.
- **`syndication`**: stresses the whole RFC 5005 job, a current document plus archives. It misleads by being jargon a newcomer has to look up.
- **`publication`**: stresses that the mail is published out to files. It misleads by sounding like the act of publishing rather than the files and their chain.
- **`journal`**: stresses an append-and-page-back log. It misleads by colliding with the event file (t28), which really is a journal.

I recommend `feed`. It is the noun your reader and the Atom standards use for the whole thing being published (domain-first-packaging#name-for-domain). Exports would keep the "current vs archive" distinction: `feed.Entry`, `feed.Document`, and `feed.Chain` for the prev-archive links. None of them repeats the package name.

## Turn 6 (owner)

t44: Go with `feed`. It's the word I'd use for the whole thing, archives included.

## Turn 7 (session)

Recorded: t19 is named `feed`.

**t45:** Does the service change anything in Fastmail, and what marks an email as handled? The options:
- (a) It changes nothing in Fastmail. An email counts as handled once its id is in a stored "email published" event, the service's own record.
- (b) After publishing, it marks the email read in Fastmail. That is Fastmail's own acknowledgement, and the next run would then skip it as no longer unread.
- (c) After publishing, it moves the email to another mailbox.

I'd pick (a). Keeping the inbox tidy is the second feature you set aside in t1. With (a), the service only reads from Fastmail, which matches t43's "read-only by scope".

## Turn 7 (owner)

t45: (a). The service only reads from Fastmail and changes nothing there; an email is handled once its id is in a stored "email published" event.

## Turn 8 (session)

Recorded under t45: the service only reads from Fastmail, and an email is handled once its id is in a stored "email published" event.

**t46:** Should the event file keep a copy of each email? Fastmail keeps an email unchanged and findable by its JMAP id for as long as it isn't deleted. The options:
- (a) **No copy (recommended).** The "email published" event holds the mailbox id, the email id and its received time. Whenever the projector writes a file, it fetches each entry's subject, body and link from Fastmail by id. Say a run stops after storing the event but before writing. The next run finds the event and fetches the email by id to write it, deciding nothing again.
- (b) **Copy the content into the event.** The event also holds the subject and the HTML or text body. That is only worth having for something Fastmail can no longer give back, which means an email deleted before a later rewrite (prune, or a rebuild).

I'd pick (a), per design-for-replay#act-only-after-stored. The section on relying on another system says to keep the id and not the content when that system keeps the input. Option (b) only guards against the losses in t47.

## Turn 8 (owner)

t46: (a), no copy. The event stores the mailbox id, email id and received time, and the projector fetches the content from Fastmail by id when it writes.

## Turn 9 (session)

Recorded under t46: no copy.

**t47:** Because nothing is copied, any rewrite that needs an email Fastmail no longer has loses it. Please accept each of these losses in your own words, or tell me which ones you don't accept:
- **(a)** You delete an email, or move it out of a selected mailbox, before a later rewrite touches its entry. A rewrite happens on refresh for the current week, on prune when the entry moves to an archive, and on a rebuild. The rewrite can't fetch the email, so its entry is lost from your feed.
- **(b)** Fastmail removes or changes an email on its own. Do any of your selected mailboxes use Fastmail's auto-purge ("delete messages older than N days") or a rule that moves mail out? If so, an email purged before prune archives it is lost the same way.
- **(c)** An email is gone when a rebuild of all feed files from the event file fetches it by id, perhaps years later. The rebuilt archives lack that entry even though the archive written at the time had it.

## Turn 9 (owner)

t47: (a) Accepted. If I delete an email or move it out of a selected mailbox before a rewrite touches its entry, losing that entry from the feed is fine. Reading it in mail and then cleaning up is my choice. (b) Accepted. None of my selected mailboxes use auto-purge or move-out rules. If I add one later, losing those entries is on me. (c) Accepted. A rebuild reflects what Fastmail has now, and it's fine if old archives lose entries for emails that no longer exist.

## Turn 10 (session)

Recorded under t47: you accept losses (a), (b) and (c).

- t48 (call): A rewrite leaves out an entry whose email Fastmail no longer has and carries on, because t47 (a) says "losing that entry from the feed is fine".

**t49:** Should entries keep the sender's own clock time? An email arrives with two times:
- Fastmail's received time, which JMAP gives in UTC.
- The sender's `Date:` header (JMAP `sentAt`), which carries the sender's own offset, for example `+02:00`. That offset is one a reader may care about, because it shows when the sender wrote the email on their own clock.

Per utc-computation#keep-offset-people-read, should each entry keep that offset? If yes, the entry's Atom `<published>` would be the sent time written in the sender's offset, beside `<updated>` as the received time in UTC. If no, each entry carries only the received time in UTC, and the sent time and its offset are dropped.

I'd pick no. Your reader sorts and shows by arrival, and t11 already made received time the time that prune judges.

## Turn 10 (owner)

t49: No. Each entry carries only Fastmail's received time in UTC, and the sent time and its offset are dropped.

## Turn 11 (session)

Recorded under t49: received time in UTC only.

**t50:** Which emails does refresh publish? Your prompt says "new emails since last check", and the goal says unread mail. The options:
- (a) Every email in a selected mailbox that is unread when refresh runs and whose id isn't yet in an "email published" event. This is the same test the first save uses, applied again. Unread mail moved into the mailbox later is included. An email you already read in Fastmail before refresh ran is skipped. If you later mark it unread, the next refresh publishes it.
- (b) Every email that entered the mailbox since the previous refresh, read or unread, that isn't yet published. The service would then have to record each mailbox's state as of every run.
- (c) Every email whose received time is after the previous refresh. Older mail moved into the mailbox would be missed.

I'd pick (a). It is one rule for the first save and for refresh, it needs no "last check" time to be stored, and a refresh that failed (t36) loses nothing.

## Turn 11 (owner)

t50: (a). Unread and not yet published, the same rule as first save; no "last check" timestamp needed.

## Turn 12 (session)

Recorded under t50: unread and not yet published, the same rule as the first save.

**t51:** How do you give the binary its settings? It needs four: your Fastmail API token, the output directory, where the event file lives, and the address the page listens on. The options:
- (a) Flags on every subcommand: `--out`, `--state` (the event file) and `--listen` (for `serve`, default `127.0.0.1:8080`). The token comes from an environment variable, `FASTMAIL_API_TOKEN`, so it never shows up in shell history or `ps`.
- (b) One config file (`--config path`) holding all four, the token included.
- (c) Environment variables for all four.

I'd pick (a). There is also a fifth flag, `--jmap-session-url`, defaulting to Fastmail's session URL `https://api.fastmail.com/jmap/session`. It is an ordinary setting of the product, and the E2E tests use it to point the binary at the captured responses.

Separately, the event file should live outside the output directory, because you serve that directory (t9).

## Turn 12 (owner)

t51: Go with (a): flags for `--out`, `--state`, `--listen` (default `127.0.0.1:8080`) and `--jmap-session-url`, with the token from `FASTMAIL_API_TOKEN`. And yes, keep the event file outside the output directory.

## Turn 13 (session)

Recorded under t51: settings come from flags, the token from `FASTMAIL_API_TOKEN`, and the event file lives outside the output directory.

- t52 (call): Ticking a mailbox again after unticking it writes no new initial archive and lets refresh resume, because "on first save for a folder, fetches all unread emails".

**t53:** How are the mirrored folders named on disk? You serve these paths (t9), so they become URLs too. The options:
- (a) The Fastmail names as they are, nested by parent, e.g. `Newsletters/Rust Weekly/`. A `/` inside a name becomes `_`, and the names `.` and `..` are refused. Your URLs then contain spaces (`%20`).
- (b) Each name lowercased and slugged, e.g. `newsletters/rust-weekly/`. URLs are clean, but two names that slug alike, like "Rust Weekly" and "rust-weekly", would collide, and something has to break the tie.

I'd pick (a), because the prompt says "mirroring selected mailboxes", and (a) is the only one that can't collide.

## Turn 13 (owner)

t53: Go with (a): Fastmail names as-is, nested by parent, `/` → `_`, refuse `.` and `..`. Spaces in URLs are fine.

## Turn 14 (session)

Recorded under t53: Fastmail names as they are, nested by parent, `/` becomes `_`, and `.` and `..` are refused.

**t54:** Where does prune put an entry whose received week already has an archive? Under t50, refresh can publish an old email: one moved into the mailbox later, or one you marked unread again. Its received week may already have an archive, or it may be older than the newest archive. The options:
- (a) Every entry goes to the archive of its received week. If that week's file exists, prune rewrites it with the entry added. If it doesn't exist, prune creates it and links it into the chain the usual way (its prev-archive is feed.xml's old prev-archive), even though that puts the chain out of week order. Your reader already saw the entry in feed.xml before prune, so it misses nothing.
- (b) An entry whose received week is at or before the newest archive's week goes into the newest archive. The chain stays in week order, but an entry can sit in an archive whose name doesn't match its week.
- (c) Prune archives by the week the entry was published to feed.xml, not its received week. The chain is always in order and archives never change once written. It reverses t11's "an item's time is when Fastmail received the email", and the E2E prune test would then need a controlled clock (t12 chose fixed data).

I'd pick (a). It is the prompt's rule applied as written, and the reader loses nothing.

## Turn 14 (owner)

t54: (a). Every entry goes to the archive of its received week: rewrite the archive if it exists, or create it and link it into the chain the usual way even if that breaks week order.

## Turn 15 (session)

Recorded under t54: every entry goes to the archive of its received week.

**t55:** What do you see when a mailbox's name is refused (`.` or `..`, t53)? The options:
- (a) The page lists it in its place with its checkbox disabled, and a note: "can't be mirrored to a folder named '..'". No save can select it.
- (b) The checkbox works, but saving with it ticked is refused. The page shows the reason, and nothing from that save is stored.

I'd pick (a). You find out before you tick it, and nothing has to be undone.

## Turn 15 (owner)

t55: (a). Show it in place with the checkbox disabled and the note, so it can never be selected.

## Turn 16 (session)

Recorded under t55: a refused mailbox is shown in place with its checkbox disabled and the note.

**t56:** How is a week below 10 written in an archive's file name? The options:
- (a) Two digits: `archive-2021w03.xml`. This matches ISO 8601's `2021-W03`, and the files sort in week order in a directory listing.
- (b) No padding: `archive-2021w3.xml`.

I'd pick (a).

## Turn 16 (owner)

t56: (a) Two digits, e.g. `archive-2021w03.xml`.

## Turn 17 (session)

Recorded under t56: two digits, `archive-2021w03.xml`.

**t57:** What happens when you rename or move a mailbox in Fastmail after it was first saved? The options:
- (a) Its folder path is fixed at the first save and stored in that save's event. Refresh and prune keep writing there, so your reader's subscription URL keeps working. The page shows the mailbox under its new name and in its new place.
- (b) Refresh follows the rename: it moves the folder and its files to the new path. Your subscription URL breaks, and every prev-archive link is relative, so those survive the move.
- (c) Leave it undecided for now, as an out-of-scope line: renames aren't handled.

I'd pick (a). The feed URL is what your reader holds on to.

## Turn 17 (owner)

t57: (a). Keep the folder path fixed at first save so the feed URL never breaks; the page just shows the mailbox under its current name and place.

## Turn 18 (session)

Recorded under t57: the folder path is fixed at the first save.

A few Atom details follow from "Atom feed" (RFC 4287) and from t10 (RFC 5005):
- t58 (call): Each document's title is the mailbox's Fastmail name at first save and its id is a URN built from the Fastmail account id and mailbox id, because "Atom feed".
- t59 (call): Each entry's id is a URN built from the Fastmail email id, its title is the subject and its author is the sender's name and address, because "Atom feed".
- t60 (call): An entry's `<updated>` is the email's received time in UTC, because t49.
- t61 (call): A document's `<updated>` is the time of the run that wrote it, because "Atom feed".
- t62 (call): Archive documents carry RFC 5005's `<fh:archive/>` marker, because t10.

**t63:** What should an entry's link to the message in Fastmail's web app (t8) look like? I don't know Fastmail's exact URL scheme for a single message, and I'd rather not guess it into the stories. The options:
- (a) You give me the URL pattern you see in your browser when you open one message, such as `https://app.fastmail.com/mail/<mailbox>/<id>`, and the stories use it.
- (b) The implementer works the pattern out from Fastmail's documentation. The stories only say "a link that opens this message in Fastmail's web app", and I note it as a fact to look up.

I'd pick (a), if you have a message open to copy from.

## Turn 18 (owner)

t63: (b). Write "a link that opens this message in Fastmail's web app" and note the URL pattern as a fact for the implementer to look up. I'd rather not paste one from memory and get it wrong.

## Turn 19 (session)

Recorded under t63: the stories say "a link that opens this message in Fastmail's web app", and the URL pattern is noted as a fact for the implementer to look up.

**t64:** In what order are entries written inside a document? The options:
- (a) Newest first by received time, which is how most feeds are written and how a human skimming the file reads it.
- (b) Oldest first, in the order the emails arrived, so refresh truly appends at the end, as the prompt's "appends to feed.xml" says.

Feed readers sort by date themselves, so this only affects anyone reading the XML directly. I'd pick (a).

## Turn 19 (owner)

t64: (a) — newest first by received time.

## Turn 20 (session)

I couldn't find the `workflow:feedback` skill at the path I expected, so I'll note that when I show the stories rather than skip it silently.

Two things remain before I draft. I also need to state two calls the stories rest on:

- t65 (call): Each run takes an exclusive lock on the event file while it stores and projects, because t28 puts every change in one file that `serve` and the subcommands share.
- t66 (call): Each feed file is written to a temporary file and renamed into place, because t9 has you serving the output directory while runs write to it.
- t67 (call): Prune leaves an unticked mailbox's files alone, because t7 says "its folder and files stay as they are".

**t68:** What is the binary called? You'll type it in cron, and it names the Go module and the Playwright suite's commands. I've been writing `mailfeed` (`mailfeed serve`, `mailfeed refresh`, `mailfeed prune`). Other options are `fastfeed` or `jmapfeed`. I'd pick `mailfeed`.

**t69:** What should the markdown file holding the design and stories be called? It goes in the working directory. I'd pick `mailfeed-stories.md`.

## Turn 20 (owner)

t65–t67: agreed, all three calls are fine.
t68: `mailfeed` — `mailfeed serve`, `mailfeed refresh`, `mailfeed prune`.
t69: `mailfeed-stories.md`, one markdown file in the working directory.

## Turn 21 (session)

I've written the design and the five stories to `mailfeed-stories.md`, in the working directory. Every design line says who decided it: your answer by thread number, or the call with the rule step it cites. Nothing is filed anywhere else.

**The epic:**
- **Goal:** your t1 story sentence and your t2 exit test.
- **Out of scope:** your three lines from t3.
- **Verification:** the five scenarios you approved in t15, including the prune one you added. All five run in Playwright against captured JMAP responses. No E2E test depends on the date it runs.
- **Design:** every decision from t16 to t69, each with its source, including the three losses you accepted in your own words (t47).

**The stories, which run strictly in order:**

| # | Title | Slice |
|---|---|---|
| 0 | Show the new mailfeed binary serving a page the Playwright suite loads | slice 0 |
| 1 | See my Fastmail mailboxes as they nest, ready to tick | slice 1, the walking skeleton |
| 2 | Publish a mailbox's unread mail when I first save it ticked | vertical |
| 3 | Bring new unread mail into my feed each time I run refresh | vertical |
| 4 | Keep feed.xml to the current week by moving older entries into weekly archives | vertical |

- **Story 3** has seven scenarios of its own beyond the epic's, over the rough limit of five. I kept it whole because every scenario tests one thing: what refresh publishes, and to where.
- **Story 4's week table** covers the edge of a week (one second before Monday 00:00 UTC, and Monday 00:00 itself), times east and west of UTC, the 53-week year 2020 and the two-digit week. Those rows pass "now" into a unit test of the week split. The Playwright test keeps to data from 2021.

**Not done:** the skill asks me to run `workflow:feedback` over the session before showing the stories and to report its counts line. I couldn't find that skill, so it wasn't run and there are no counts.

**One question is still open, and I've drafted nothing that depends on it:**

**t70:** In what order should sibling mailboxes be listed on the mailbox page?
- (a) Fastmail's own order: each mailbox's `sortOrder`, then its name. This matches what you see in Fastmail.
- (b) Alphabetically by name.

I'd pick (a), because the prompt asks the page to mirror your mailboxes. Story 1 checks no sibling order until you answer, and the file lists it as open.

Please read the stories: you're the one who will spot what this session missed.

## Turn 21 (owner)

(no answer)

