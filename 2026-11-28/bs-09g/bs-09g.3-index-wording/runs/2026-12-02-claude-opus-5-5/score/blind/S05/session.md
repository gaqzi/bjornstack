# Session S05

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all 25 strategies and both tenets. Most design choices are settled by the guidance or by your prompt, and I'll list those as calls when I write the doc. Seven things are left that only you can decide. Each one has my recommendation.

**1. What a feed entry carries.** What do you want to see in your feed reader?
- (a) The full HTML body, sanitized, so you can read the email in the reader.
- (b) Subject, sender and a text preview, plus a link that opens the email in Fastmail's web app.
- (c) Both.

I recommend (c). Also: is this only ever for your own Fastmail account, with the checkbox page reachable only by you?

**2. What counts as "new" for refresh.**
- (a) Every email that arrived in the mailbox since the last check, read or unread.
- (b) Only emails that are still unread when refresh runs.

I recommend (a). With (b), an email you read on your phone before the next refresh never reaches the feed.

**3. What starts refresh and prune.**
- (a) The service runs both on its own schedule (for example, refresh every 15 minutes and prune daily), with buttons on the page to run either now.
- (b) `refresh` and `prune` subcommands that cron or systemd runs.
- (c) Buttons only.

I recommend (a). One process then writes all the state. Option (b) puts a second writer next to the web service, so the two need a lock.

**4. How prune decides weeks.** As written, the rule has a conflict. Archives must never change once published (RFC 5005), but a "rolling 7 days, archive named for this week" rule would rewrite the same `archive-2026w49.xml` file if prune runs twice in one week, and the archive would end up pointing to itself.
- (a) **Recommended:** `feed.xml` holds only the current ISO week. Prune moves every earlier entry into the archive for that entry's own week. That gives one file per week, each written once, and a second prune in the same week does nothing.
- (b) Rolling 7 days, with a rule you choose for a second prune in the same week.

If you pick (a), I also need to know which time decides an entry's week:
- (i) When the service added the entry to the feed. I recommend this, because a late email can never land in a week that's already archived.
- (ii) The email's Fastmail `receivedAt`. An old email moved into a folder would then belong to a week that's already archived, and we'd need a rule for that.

**5. Unchecking a mailbox.**
- (a) Refresh stops. The files stay. Checking it again carries on from where it stopped: no new initial archive, and emails that arrived in the meantime come in at the next refresh.
- (b) Refresh stops and the mailbox's folder is deleted.
- (c) Checking it again starts over with a new initial archive. That needs a new file name, because `initial-archive.xml` must not change.

I recommend (a).

**6. An unusable email in a fetch,** for example one with no received time.
- (a) Skip it, add the rest, and show which emails were skipped and why.
- (b) Add nothing for that mailbox and show the bad emails. This is the guidance's default, and you could fix it by moving the email out of the folder.

I lean towards (a), because you can't fix the email itself.

**7. Names.**
- **The service and binary:** `mailfeed`, `foldercast`, or a name of your own?
- **The package that owns which mailboxes are selected and how far each has been read:**
  - `subscription`: `subscription.Mailbox`, `subscription.Checkpoint`. This uses the language of feed readers.
  - `selection`: only the checkbox state. Read progress would live elsewhere.
  - `watch`: `watch.List`.

  I recommend `subscription`.
- **The package that wraps Fastmail JMAP:**
  - `mail`: owns `mail.Mailbox` and `mail.Message`, with the JMAP client inside it. This names the domain.
  - `fastmail`: names the provider.

  I recommend `mail`. A package called `jmap` would name the technology, which the packaging guidance rules out (`domain-first-packaging#identify-domains`).

**Calls I'll record unless you correct them:**
- A `feed` package builds the Atom documents and manages the archive chain as pure computation (`domain-first-packaging`, `compute-or-coordinate`).
- State is kept as an append-only event log on disk, and the feed files are rebuilt from it (Design for Replay). The events keep each entry's content, because a mailbox doesn't keep emails unchanged: you can delete them.
- A mailbox's folder path is fixed at its first save, so a rename in Fastmail doesn't move feed URLs that readers have subscribed to.
- ISO weeks are counted in UTC (`utc-computation#utc-unless-one-zone-matters`).
- The Playwright tests are black-box integration tests. They run against a fake JMAP server built from captured Fastmail responses, and each test gets its own output directory (`testing#layer-by-what-you-verify`, `isolated-test-execution#step-1`).
- There will be a slice 0, because this is a new service (`thin-vertical-slice#needs-slice-zero`).
- There are no feature flags (`flag-your-changes#step-1`).

## Turn 1 (owner)

t1: (c), both the sanitized full HTML body and subject/sender/preview with a link to Fastmail. Yes, it's only for my own Fastmail account, and only I can reach the checkbox page.
t2: (a), every email that arrived since the last check, read or unread.
t3: (a), the built-in schedule (refresh every 15 minutes, prune daily) plus "run now" buttons.
t4: (a), feed.xml holds only the current ISO week, and each entry is archived to its own week. Use (i): the time the service added the entry decides its week.
t5: (a), refresh stops, the files stay, and re-checking resumes from where it stopped.
t6: (a), skip the bad email, add the rest, and show what was skipped and why.
t7: Call the service and binary `foldercast`. Use `subscription` and `mail` for the packages.
Calls: all fine. On the UTC call, I haven't decided the time zone yet, so leave that to your guidance's rules.

## Turn 2 (session)

I've written the design and the stories to `foldercast-design.md`: 27 design choices (D1–D27) and 11 slices (slice 0 to slice 10). Each choice records what was decided and who decided it, either your answer (t1–t7) or the guidance step that settles it.

Some calls in the doc came from following your answers through, and you may want to check them:

- **Reading a mailbox again after a gap (D10, D11):** refresh treats an email as new when its ID isn't already in that mailbox's feed. So at first save foldercast also records the IDs of emails that were already read, or refresh would later pull them all in. This also means checking a mailbox again after a long gap still works (t5).
- **No `next-archive` links (D8):** adding one would mean editing an older archive, and archives must never change once published.
- **Old archives can't be rewritten (D13):** if prune tries to write an archive file that already exists with different content, it refuses loudly.
- **Time zone (D14):** you left this to the guidance, so ISO weeks and archive names use UTC. Programs read the archive files, so no one person's clock is involved. If you later want weeks to follow your own zone, that zone becomes a setting.
- **Testing prune in the browser (D25, slice 5):** an entry's week comes from when foldercast added it, so the browser tests can't make old entries through Fastmail. Instead, the prune test writes a state log with entries dated June 2020 before the service starts. That ties the test to the stored event format, which has to stay stable anyway because old events are read again later.
- **The schedule is only unit-tested (slice 6):** a browser test can't wait 15 minutes, and the guidance forbids a setting that changes "now". So unit tests drive the schedule with a ticker the test controls.
- **New names I chose:** the root package `foldercast` is the coordinating layer, `internal/eventlog` stores the events, and `a` is the entry point for test builders. You named only the service and the `subscription` and `mail` packages; tell me if you want different names for these three.

Two things are left to whoever builds it:

- **The Fastmail link format:** the URL that opens an email in Fastmail's web app needs checking against Fastmail's docs. It lives in one place in the `mail` package.
- **The fake JMAP server:** how to build it is left to the builder, as your prompt asked. Its fixtures follow the JMAP specs rather than captures from your account. Recapturing from your account is out of scope.

## Turn 2 (owner)

DONE

