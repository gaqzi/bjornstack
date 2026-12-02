# Session S03

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read all 25 strategies and both tenet files. Before I write the design, I need answers to some questions. Your prompt doesn't settle these, and the guidance leaves them to you.

**1. What the feeds are for.** Who reads `feed.xml`, and how does it reach them? For example, a feed reader polls a web server that serves the output directory. What should each entry carry?
- (a) Only subject, sender, received time and a link to the message in Fastmail. The feed is a notification.
- (b) The above plus Fastmail's text preview.
- (c) The full body, so you read the mail in the feed reader.

Also: does only you use the checkbox page, on localhost? Or does it need login?

**2. How refresh and prune start.**
- (a) Buttons on the page.
- (b) CLI subcommands, e.g. run by cron.
- (c) A timer inside the service. If so, how often?
- (d) A mix of these.

**3. What counts as "new" on refresh.** The first fetch takes unread mail only. Should refresh also take unread mail only, or every email that arrives? Should an old email that is moved into a selected folder count as new?

**4. The prune rule.** "Older than 1 week" and "feed.xml always points to the current week" can be read in different ways.
- (a) **My recommendation:** move every entry from before the current ISO week, with one archive file per ISO week of the moved entries, chained oldest to newest. `feed.xml` then holds only this week. A second prune in the same week finds nothing to move.
- (b) A rolling 7 days, with everything moved going into one archive named for the week the prune runs.
- (c) Everything before the current week goes into one archive named for last week.

Which time gives an entry its age? I recommend the time it was added to the feed. If it's the email's received time, an old email found today would be archived at once.

**5. Unchecking a folder.**
- (a) **My recommendation:** stop refreshing it and leave its files alone. Checking it again resumes appending without fetching all unread mail again, since that fetch happens only on the first save.
- (b) Delete its output folder. Checking it again starts over.

**6. A malformed email in a fetch** (for example, one with no id or no received time). Should the whole fetch for that folder be rejected, with nothing saved and the error shown? Or should the valid emails be saved and the bad ones reported? Our guidance requires me to ask you this (scrub-on-entry#step-4).

**7. Names.** These are my proposals. Change any you like:
- **Binary/module:** what should it be called?
- **`feed`**: Atom documents and the archive chain. The alternative is `atom`, which names the format rather than the domain.
- **The package that reads Fastmail and turns JMAP into our own Mailbox/Email types:** `fastmail` (names the provider), `jmap` (names the protocol, so it fits any JMAP server) or `mailbox` (names what we get from it).
- **The package that owns which folders are chosen and which emails each one has recorded:** `subscription`, `selection` or `watch`.

**8. Playwright runtime.** Should it be the official Node/TypeScript Playwright Test (my recommendation: official, best maintained, but a second toolchain) or `playwright-go`, which keeps everything in Go but is maintained by the community?

Some calls I've already made, so you can correct them early:
- **State history:** state is kept as stored events in a JSON Lines file (folder selected, entries added, entries archived). The feed files are rebuilt from those events. This means a run that stops halfway is finished on the next start (design-for-replay).
- **Folder paths:** each output path is fixed when its folder is first selected, so renaming the folder in Fastmail never breaks a feed URL that someone has subscribed to (grow-dont-break#step-5).
- **Week boundaries:** ISO weeks are worked out in UTC (utc-computation#utc-unless-one-zone-matters).
- **Credentials:** the Fastmail token comes from an environment variable, not a flag, so it doesn't show up in `ps`.
- **Browser tests:** the Playwright tests run against a fake JMAP server that the test harness starts. The service takes its JMAP session URL as configuration. Strictly speaking these are black-box integration tests, not end-to-end tests (testing#layer-by-what-you-verify).

## Answer 1 (owner)

1: (b) subject, sender, received time, Fastmail link plus the text preview. A feed reader polls a plain web server that serves the output directory. Only I use the checkbox page, on localhost, with no login.
2: (d) Buttons on the page plus CLI subcommands `refresh` and `prune` that I run from cron. No internal timer.
3: Unread only, as with the first fetch. An old unread email moved into a selected folder counts as new; read ones don't.
4: (a) as you recommend, with age taken from the time the entry was added to the feed.
5: (a) as you recommend.
6: Save the valid emails and report the bad ones on the page and in the CLI output. Don't reject the whole fetch.
7: Binary/module is `mailfeed`. Use `feed`, `jmap` and `subscription`.
8: Official Node/TypeScript Playwright Test.

Your other calls (event log, fixed paths, UTC weeks, token from an env var, fake JMAP server) are all fine. Write the design and stories to one markdown file.

## Turn 2 (session)

I've written the design and stories to `mailfeed-design.md`. It has 25 design choices, and each one says what was decided and who decided it: your answer, a cited strategy step, or my own call.

**Main calls I made beyond your answers:**
- **No sideways imports:** `mailfeed.Service` in the module root is the coordinator. `jmap`, `subscription` and `feed` never import each other (domain-first-packaging#no-sibling-domain-imports).
- **Interrupted runs:** if a run stops halfway, the next run of any command writes the missing files. Each file is written to a temporary copy and then renamed into place. Archives are written before `feed.xml`, so a `prev-archive` link never points to a file that doesn't exist yet (design-for-replay).
- **Cron and the page at the same time:** `mailfeed refresh` from cron can run while `serve` is running. Only one of them works on the state at a time, using a file lock on the state directory (boundary-communication#single-owner).
- **How refresh finds new mail:** an email is new if its id isn't recorded for that folder yet. No timestamps are involved, so a repeated refresh changes nothing.
- **Testing prune:** the Playwright test for prune needs time to pass. It uses a build with the `clocktest` tag, which reads "now" from a file the test writes. Your shipped binary doesn't contain that code (time-in-tests#controlled-clock-as-collaborator).

**Slices:**
- **0:** the skeleton: the service starts, and Playwright and the fake JMAP server run.
- **1–3:** see your mailboxes, save the selection, then the first fetch writes `initial-archive.xml` and `feed.xml`. These were cut along what you do because together they were too large to review.
- **4:** the Refresh button.
- **5:** `mailfeed refresh` from cron.
- **6:** prune, from both the button and the CLI.

**I need from you:**
1. **One real Fastmail message URL**, copied from the browser address bar, before Story 3. Each entry's link is built from it, and I didn't want to guess the pattern.
2. **Three names you haven't seen:** `journal` (the event log package), `internal/a` (test data builders) and `jmap/jmaptest` (the fake JMAP server). Change any of them before Story 0 if you like.

## Answer 2 (owner)

1: Here's one from my address bar: `https://app.fastmail.com/mail/Inbox/T7f3a9c2e1b4d5a60.M5e8b2c1d9f0a7e34?u=8a2f4c19`. That's thread id, then message id, then account id.
2: Keep `journal` and `jmap/jmaptest`. Rename `internal/a` to `internal/testdata/build`.

DONE

## Turn 3 (session)

I've updated `mailfeed-design.md` with both answers, and every choice is now settled.

- **Names:** I renamed `internal/a` to `internal/testdata/build` everywhere, and builders are now called as `build.Entry(...)`. D6 records `journal`, `jmap/jmaptest` and `internal/testdata/build` as your decision.
- **Link pattern:** D13 now has `https://app.fastmail.com/mail/<mailbox>/<threadId>.<emailId>?u=<account>`, taken from your URL. Story 3 no longer waits on anything. It has a new first acceptance criterion: a table test in which your sample URL is the expected output.

Your one URL left three things I had to assume. They're all in one function in `jmap`, so fixing a wrong one touches only that function and its tests:
1. **Thread and message ids:** the `T` and `M` letters are part of the ids Fastmail's API returns, so mailfeed adds nothing to them.
2. **`u` parameter:** this is Fastmail's account id (`u8a2f4c19`) with its leading `u` removed.
3. **Mailbox segment:** for nested mailboxes this is the weakest guess. Your sample only shows `Inbox`, so I don't know how Fastmail writes a mailbox inside another one. I've assumed it's the mailbox name, URL-escaped.

The only open item left is for you after Story 3: open one generated link to a nested mailbox and check it opens the message. That checks the third assumption; your sample URL already covers the other two.

## Answer 3 (owner)

DONE
