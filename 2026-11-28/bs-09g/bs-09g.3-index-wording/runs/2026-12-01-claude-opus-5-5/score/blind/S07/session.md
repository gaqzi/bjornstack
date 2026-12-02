# Session S07

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I've read the project guidance. It's a new project with no conventions file yet. Before I write the design, I need some answers that the brief doesn't give and only you can settle. I've numbered them so you can answer in short form, like "1b, 2a…".

**Purpose and scope**
1. **Who reads the feeds, and how?** (a) Only you, in a feed reader that fetches the files from a web server. If so, what base URL will the output dir be served at? (b) A reader that opens the files locally. (c) Something else. The answer decides whether `self` and `prev-archive` links are absolute URLs or relative paths.
2. **Where does the service run?** (a) On your own machine, bound to localhost, with no login. (b) On a server, where the checkbox page needs some auth. If (b), what kind?
3. **Does it ever change anything in Fastmail,** like marking mail read or moving it? I'd assume it's read-only.
4. **How does it get the Fastmail API token?** For example an env var, or a file path given as a flag.

**Behaviour**
5. **How are refresh and prune started?** (a) CLI subcommands, run from cron or by hand. (b) Buttons on the web page. (c) A timer inside the service. Pick any combination.
6. **What counts as "new since last check"?** (a) Any email that arrived in the folder since the last refresh, read or not. (b) Only emails that are still unread when refresh runs.
7. **What goes in each Atom entry?** (a) The full HTML body. (b) A text preview plus a link that opens the email in Fastmail. (c) Both.
8. **What happens when you uncheck a folder?** (a) Its output dir is left alone and it just stops refreshing. (b) Its output dir is deleted. If you later re-check it, does it count as a "first save" again, with a new `initial-archive.xml`?
9. **What does "older than 1 week" in prune mean?**
   - Older than what: (a) the email's received time, or (b) the time it was added to `feed.xml`?
   - The cutoff: (a) a rolling 7 days, or (b) anything before the current ISO week? "feed.xml always points to the current week" suggests (b).
10. **Archive file naming:** which week's number goes in `archive-<year>w<week>.xml`? (a) The ISO week of the items, with one file per week if pruned items cover several weeks. (b) The week prune ran in. And if that file already exists (say prune runs twice in one week), should it (a) add to it or (b) make a new link in the chain?
11. **If one email in a refresh is malformed** (for example missing a received time or a subject), should refresh (a) reject the whole batch for that folder and add nothing, or (b) add the valid emails and report the bad ones?

**Names** (Domain-First Packaging: each package is named for the domain it owns)
12. **The package that wraps Fastmail and turns JMAP into our own mailbox and message types:** `fastmail` (names the provider), `jmap` (names the protocol, so it could later talk to any JMAP server), or `mailbox`?
13. **The package that builds Atom documents and manages the archive chain:** `feed` (feed.xml plus its archives, chain rules included), or `atom` (just the document format), with a separate `archive` package for the chain?
14. **The package that owns which folders are selected and when each was last checked:** `subscription` or `selection`?
15. **Repo and binary name:** do you have one in mind?

## Answer 1 (owner)

1: a, a feed reader fetching from my own web server. Base URL is a config flag (e.g. `-base-url`); `self` is absolute from that, `prev-archive` links can be relative.
2: a, my own machine, bound to localhost, no login.
3: Yes, strictly read-only. It never marks, moves or deletes anything in Fastmail.
4: The env var `FASTMAIL_API_TOKEN`.
5: a and b. CLI subcommands for cron, plus Refresh and Prune buttons on the page. No internal timer.
6: a, any email that arrived since the last refresh, read or not.
7: c, the full HTML body plus a text preview and a link to open it in Fastmail.
8: a, the output dir is left alone and refreshing stops. Re-checking resumes from the last check time and does not count as a first save, so no new `initial-archive.xml`.
9: a, the email's received time. Cutoff is b, anything before the current ISO week. The time zone for week boundaries isn't decided yet; leave it to the session's rules or a later decision.
10: a, one file per ISO week of the items. If the file already exists, add to it and keep it sorted, with no new chain link.
11: b, add the valid emails and report the bad ones, with message ID and reason, in the log and the command output.
12: `jmap`
13: `feed`, with chain rules included.
14: `subscription`
15: Repo `jmap-atom` and binary `mailfeed`.

Please put the design and stories in one markdown file, `DESIGN.md` at the repo root.

## Turn 2 (session)

I've written the design and the stories to `DESIGN.md` at the repo root. It has 18 design choices, and each says who decided it: one of your numbered answers, a cited strategy step, or "Design". "Design" means no strategy or answer settled it and I picked. Then come 6 stories: a slice 0 to set up the new project, followed by 5 slices that each deliver something you can use.

**The main decisions**
- **Packages:** `jmap`, `feed` and `subscription` (your names), plus `journal` and a coordinating `mailfeed` package. The domain packages never import each other; only `mailfeed` uses them all.
- **A change log comes first:** every change is stored as an event in `journal.jsonl` before anything else happens. The feed files and checkbox state are built from those events. If a run stops halfway, the next command finishes the job and writes the same files.
- **Weeks are in UTC.** You left the zone open, and the guidance settles it as UTC. Past prunes are stored with their cutoff instant, so switching to your own zone later wouldn't change existing archives.
- **Tests:**
  - The Playwright tests start a fake JMAP server written in Go (`cmd/jmapfake`).
  - The same checks run against that fake in every `go test`, and against real Fastmail only when you switch them on (read-only, never in CI).
  - For the tests that need time to pass (save, then refresh, then prune), Playwright builds `mailfeed` with a test-only clock; the release build doesn't contain it.
  - Go tests run under an east and a west machine time zone.
- **Stories:** see folders, then save choices, then first save creates the feeds, then refresh, then prune. Choosing folders is split three ways because it would be well over 500 changed lines as one story. Refresh and prune each ship their command and button together.

**Choices you're most likely to want to change**
- **The Fastmail link:** I haven't verified the default `-open-url-template` (`https://app.fastmail.com/mail/{mailboxId}/{threadId}.{emailId}`). Please open an email in Fastmail and tell me the real URL shape.
- **The name `journal`** is my pick, not yours, for the event-log package.
- **Refresh can miss or add mail at the edges.** It looks back 10 minutes from the last check and skips emails already in the feed. So:
  - mail moved into a folder isn't "new", because its received time is when it was first delivered;
  - clock skew over 10 minutes between your machine and Fastmail can miss mail;
  - a read email received in the 10 minutes before a first save can turn up in the first refresh.
- **Your chain rule can put an old week at the head.** A new archive file is always linked at the head of the chain, so an entry from an old week that has no file yet goes to the head too. Every file stays reachable, but the chain isn't always in date order.
- **Smaller choices:** a 30-second wait for a run that's already holding the lock; rejected emails don't change the exit code; how directory names are escaped; and the Atom id formats.

## Answer 2 (owner)

The real shape is `https://app.fastmail.com/mail/{mailboxId}/T{threadId}.M{emailId}`, with `T` and `M` prefixes and no `?u=` needed. Use that as the default, and the rest of your choices are fine as written.

DONE

## Turn 3 (session)

I've updated `DESIGN.md`, and the design is now final. The default `-open-url-template` is your link shape, `https://app.fastmail.com/mail/{mailboxId}/T{threadId}.M{emailId}`. D2 now credits that default to your answer and no longer calls it unverified.

All other choices stay as written. Each story's acceptance criteria are detailed enough to build from without coming back with questions. Slice 0 is first: it sets up the new project and the test harness.

## Answer 3 (owner)

DONE
