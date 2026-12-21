# Session S06

The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer.

## Turn 1 (session)

I haven't written the file yet. Your brief leaves eight choices that only you can settle, and I found no recorded project conventions to answer them. Reply in the form "1a, 2b…".

## Questions

**1. What is this for, and who reads the feeds?** Please tell me:
- which feed reader you use, and whether anyone else will use this
- how the reader gets the files: does this service serve them, or something else, and at what base URL?
- whether an entry needs the full HTML message or just the subject, sender and a short text

**2. What starts refresh and prune?**
- a) Buttons on the page
- b) Commands, run by cron or a systemd timer
- c) A schedule inside the service
- d) A combination: which?

**3. When does an item leave `feed.xml`?** "Older than 1 week" and "always the current week" disagree. Today is Monday of 2026-W52, and a mail from last Thursday is 4 days old but belongs to W51.
- a) **By ISO week (recommended):** it moves at the first prune after its week ends. Each archive is written once.
- b) **By 7 days of age:** it stays until Thursday. A daily prune would then keep adding to the W51 archive after readers may have fetched it.

**4. Which date decides an item's week?** Suppose a mail arrives late on Sunday, but is first fetched on Monday after the prune.
- a) **When it was added to the feed (recommended):** it goes in the new week, so finished archives never change. The entry still shows the received date.
- b) **When Fastmail received it:** it goes in the old week, so that archive must be reopened.

**5. What counts as "new" on refresh?**
- a) Every mail that has arrived since the last check, even if already read elsewhere
- b) Only those still unread

Should a mail you *move* into a selected folder count too?

**6. Do you delete mail from these folders, or does Fastmail expire it?** If so, I'll store each entry's content locally so the feeds can be rebuilt. If not, storing the mail's ID is enough.

**7. What should happen in these two cases?**
- **One mail in a fetch is unusable, such as one with no received date:** a) save the rest and report it, or b) save nothing from that fetch. I recommend a.
- **A folder is renamed or moved in Fastmail:** a) keep its output path so subscriptions still work, or b) follow the new name. I recommend a.

**8. Which names fit?**

| What it covers | Options |
|---|---|
| The service | `mailfeed` (mail in, feeds out) or `mailarchive` (keeping mail is the point) |
| Folder tree and mails read from Fastmail | `mailbox` (folders and their mail) or `mail` (messages first) |
| `feed.xml`, the archives and the links between them | `feed` (all of it, recommended) or `feed` plus `archive` (splits rules that change together) |
| Which folders are ticked | `selection` (just the ticks) or `subscription` (ticks plus how far each folder has been read) |

## Already settled
You don't need to confirm these, but correct any that are wrong.

| Choice | Decision | Settled by |
|---|---|---|
| Package boundaries | Domain packages don't import each other; a coordinating layer connects them. JMAP types stay inside the Fastmail-facing package. | `domain-first-packaging#no-sibling-domain-imports`, `#wrap-external-at-boundary` |
| Who writes the XML | Only the package that owns feeds writes `feed.xml` and the archives. | `boundary-communication#single-owner` |
| Stored state | Ticks, added mails and prunes are saved as events in an append-only file. The XML is built from them. | Design for Replay tenet |
| Stopping halfway | The event is saved before any XML changes, so the next run finishes the job without duplicates. | Design for Replay tenet, `act-only-after-stored` |
| Time zone | ISO weeks are computed in UTC, because feed programs read the files. | `utc-computation#utc-unless-one-zone-matters` |
| Several weeks due at once | One archive per ISO week, linked oldest to newest. | Your brief: file naming and `prev-archive` rules |
| Unticking a folder | Refresh skips it and its files stay. Ticking it again doesn't repeat the initial archive. | Your brief: "on first save", "selected folders" |
| Fastmail access | Read-only: mail is never marked read, moved or deleted. | Your brief: it only lists and fetches |
| E2E tests | Playwright drives the real service, with JMAP replaced at the network boundary. Each page interaction gets one browser test. | Your brief; `testing__black-box-integration#real-inside-stub-outside`, `testing__web-ui#browser-test-per-interaction` |
| Unit tests | Week, feed and archive-chain rules are tested as pure functions, with the current time passed in. | Your brief; `testing__unit#real-inputs-no-doubles`, `time-in-tests#clock-in-coordination-only` |
| First story | Slice 0 only proves that the new service starts and answers. Slice 1 is the first story you can use. | `thin-vertical-slice#needs-slice-zero`, `#slice-one-useful-sooner` |

Once you've answered, I'll write the design and stories to `design.md` in this directory, unless you'd like another name. If an answer opens a new choice, I'll ask about that first.

## Answer 1 (owner)

1: Just me, reading in FreshRSS. My existing static web server serves the output dir, so make the base URL a config setting. Entries need the full HTML message, plus subject, sender and received date.
2: d, buttons on the page plus commands I can run from cron or a systemd timer. No schedule inside the service.
3: a, by ISO week.
4: a, the date it was added to the feed. Still show the received date.
5: a, everything that arrived since the last check, even if already read. Yes, mail I move into a selected folder counts too, but never add the same mail twice to the same folder's feed.
6: Yes, I delete mail now and then, so store each entry's content locally so the feeds can be rebuilt.
7: a for both. Save the rest and report the bad mail, and keep the output path when a folder is renamed or moved.
8: `mailfeed`, `mailbox`, `feed` (all of it), and `subscription`.

The already settled list is fine, including leaving the time zone to your UTC rule. Write it all to one markdown file, `design.md`.

## Turn 2 (session)

I've written the design and stories to `design.md`: 42 design choices, each with who decided it, then slice 0 and six stories. No code is written or tested yet.

| Story | What you get |
|---|---|
| Slice 0 | The service starts and shows a page |
| 1 | See your folders nested, tick them and save |
| 2 | First save writes `initial-archive.xml` and `feed.xml` |
| 3 | Refresh button |
| 4 | Prune button |
| 5 | `mailfeed refresh` and `mailfeed prune` for cron or a systemd timer |
| 6 | `mailfeed rebuild` recreates every file from local data |

**Check this early:** I haven't confirmed that your FreshRSS version follows `prev-archive` links. If it doesn't, your initial unread mail won't show up from `feed.xml` alone. Items pruned before FreshRSS next fetches the feed would also be missed. Test it after story 2; the design has workarounds.

Where neither the guidance nor your answers settled something, I picked an option and marked it **Default** in the file. These are the ones most worth a look:

- **Page access:** it listens only on `127.0.0.1:8080` and has no login. To use it from another machine, you need a tunnel or an authenticated proxy.
- **Removing mail:** there is no way to remove a stored mail from the feeds, even if you delete it in Fastmail. Your guidance expects removal support from the start, so tell me if you want it added as a story.
- **Bad mail:** it is retried and reported on every refresh until it can be read or leaves the folder.
- **Unticked folders:** prune skips them as well as refresh.
- **Embedded images and attachments:** these are left out, so images embedded in a mail will appear broken. Remote images still work.

The feed files contain your full private mail, so make sure your web server restricts who can read that directory.

## Answer 2 (owner)

DONE
