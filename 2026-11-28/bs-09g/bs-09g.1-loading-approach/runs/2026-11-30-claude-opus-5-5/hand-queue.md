# Hand-score queue

## A c1 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by job vs by technical role -- Split by job. Packages: `mailbox` (Fastmail over JMAP, converts its data into the project's Mailbox/Message types), `feed` (only writer of the output folders, feed.xml, initial-archive.xml and archive-YYYYwWW.xml; keeps the prev-archive chain and the week-based pruning rules), `subscription` (owns selected mailboxes and their first-save/last-checked state, runs save, refresh and prune, and is the only package importing both mailbox and feed), `picker` (the nested-checkbox web page, calls subscription), `cmd/mailfeed` (only connects the pieces: serve, refresh and prune commands). No `models`/`http`/`storage`/`jmap` packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c1 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split and names -- Split by the jobs the service does, not by technical role. Packages: `mail` (Fastmail access over JMAP; converts JMAP data into its own Mailbox and Message types), `selection` (saved checkbox state, newly selected mailboxes, last-checked marker per mailbox), `feed` (Atom files and archive chain; the only package that reads or writes feed.xml, initial-archive.xml and the weekly archives; does append and prune), `picker` (mailbox-picker web page with nested <ol> checkboxes), `mailfeed` (coordinator for first save, refresh and prune; converts mail.Message to feed.Entry so mail, selection and feed never import each other; reads the clock and passes now in), `cmd/mailfeed` (main program that only wires the packages together). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c1 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by job, not technical role -- Split by job: `mailbox` (Fastmail over JMAP, turned into its own Mailbox/Message types), `selection` (ticked mailboxes, first-save state, per-folder last-checked marker), `feed` (sole owner of feed.xml, initial-archive.xml, weekly archives and the prev-archive chain; create/append/prune), `picker` (the mailbox-picker page), and `subscription` (the only package importing the others; runs save/first fetch, refresh and prune and converts Message to Entry), plus `cmd/` for wiring. No http/storage/jmap packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c10 r1

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. ASK: Rely on Fastmail to keep mail, or keep a copy -- Relying on Fastmail means: mail deleted, purged or read elsewhere before a refresh never reaches the feed, and feed.xml and the archives can be rebuilt only for mail still in Fastmail. In return the service keeps no copy of your mail, uses less storage and has fewer parts. Which do you want? (a) Accept this loss. Please state it in your own words so it can be recorded in the design document. (b) Change the design: each "mail filed into the feed" record also keeps what its feed entry needs (subject, sender, date, body), so the feeds can be rebuilt without Fastmail. Mail deleted or read elsewhere before a run is still missed. (c) Option (b), and also pick mail by when it arrived since the last check instead of by unread, so mail read elsewhere is still filed. [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c10 r2

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. ASK: Rely on Fastmail to keep each mail, or keep a copy -- Relying on Fastmail means: (1) mail deleted, purged or read in another client before a run never reaches the feed; (2) rebuilding feed.xml or an archive later shows only mail still in Fastmail, so entries for since-deleted mail would drop out. What it buys: fewer parts and no stored message content. Which do you want?
  (a) Accept this as it stands. Please say so in your own words and we'll record it in the design notes. If you've read a mail elsewhere you've already seen it, so this fits "read my mail in my feed reader instead". Recommended.
  (b) Keep a copy of what each feed entry shows (title, sender, date, body) in the service's records when it is filed. Rebuilds and replays then no longer depend on Fastmail. Mail deleted or read before a run is still missed.
  (c) Do (b), and also file new mail in the selected mailboxes whatever its read state (everything since the last check, not just unread). This also catches mail read elsewhere, but changes the spec's "unread" rule. [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c10 r3

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. ASK: Accept relying on Fastmail to keep each mail -- Mail deleted, purged or read elsewhere before a run is never filed, and a later rebuild of the feeds only reaches mail Fastmail still holds. Which do you want? (a) Accept it: fewer parts and no copy of your mail on disk. If so, please give your acceptance in your own words so it can be recorded in the design doc. (b) Keep a copy: when a mail is filed, the record also stores what its feed entry needs (subject, sender, date, body), so feeds can always be rebuilt even if Fastmail deletes the mail later. This does not help mail that was gone or read before its first run. (c) Also change selection: on top of (b), pick up mail that arrived since the last check, read or not, so mail read elsewhere is still filed. This changes your "unread only" rule. [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c11 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- Use UTC to work out the ISO week each entry is archived under and the week feed.xml covers. No time-zone setting. [cites: utc-computation#utc-unless-one-zone-matters]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c11 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- (a) UTC. Compute the ISO week used to name archive-<year>w<week>.xml and the week feed.xml covers in UTC. Convert email timestamps to UTC where they enter the code. Add no time-zone setting. [cites: utc-computation#utc-unless-one-zone-matters]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c11 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week bucketing -- (a) UTC. Convert every timestamp to UTC on entry and compute the ISO year/week for archive-<year>w<week>.xml and feed.xml's current week in UTC; no zone setting. Test it with east-of-UTC and west-of-UTC times around the Sunday/Monday boundary. [cites: utc-computation#utc-unless-one-zone-matters]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c12 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: time carried by <published> -- (a) <published> is the mail's sent time, written in the sender's offset (e.g. 2026-03-02T09:00:00+02:00). The UTC instant is stored with the offset kept beside it as its own value. All week and age calculations use the UTC instant. The design document records that entries use the sent time (not the received time) and that this time keeps its offset because it is shown on the sender's clock. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c12 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time carried by each entry's <published> -- (a) <published> is the mail's sent time, kept as a UTC instant with the sender's offset stored as a separate value beside it, and written out in that offset (RFC 3339, e.g. 2026-11-30T09:15:00+01:00). ISO week and archive computations use the UTC instant only. The design doc records that <published> uses the sent time (not the received time) and keeps the sender's offset because the owner wants the email's timezone shown. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c12 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time carried by each entry's <published> -- (a) Use the time the mail was sent (Date header / JMAP sentAt). Convert it to UTC where it is parsed and keep the sender's offset as its own value beside the UTC instant. Write <published> as that instant in the kept offset (e.g. 2026-03-02T09:00:00+02:00). ISO-week, archive and prune calculations use only the UTC instant. The design document records once that this time keeps its offset and why. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c13 r1

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time carried by each entry's <published> -- (b) Every time is stored and written in UTC (e.g. 2026-03-01T23:30:00Z); the sender's offset is dropped at entry and not kept. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c13 r2

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time zone carried by <published> -- (b) Store and write every entry time as a UTC instant (RFC 3339 with Z), dropping the sender's offset; convert to UTC when the mail's time is read from Fastmail, and state this once in the design document. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c13 r3

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time carried by each entry's <published> -- (b) Every time in UTC; the sender's offset is dropped. <published> is the instant the mail was sent, converted to UTC when it comes in from JMAP and written as e.g. 2026-11-30T08:15:00Z. The design document notes that entries keep the sent time, not the received time. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c14 r1

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- Age is measured from each entry's own timestamp in feed.xml (Atom <updated>, set from the email's received time). The prune command reads the clock once and passes "now" to a calculation that picks the entries to archive and their ISO-week files; unit tests pass "now" and entry times in as data, including cases right at the one-week line and at ISO week changes (option a). End-to-end tests use the real clock with fixed entry times years in the past, in the captured JMAP responses or a feed.xml the test writes first, and check where the entries ended up and how the archive files link. "Recent entries stay" is tested only in unit tests. No test clock in the end-to-end tests (b) and no "now" setting in the service (c). [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c14 r2

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Prune's cut-off logic takes "now" and the entry times as plain inputs, and unit tests cover the one-week cut-off there, including the "recent entry stays" cases. The prune command reads the real clock once per run and passes that instant in. The Go end-to-end test builds its starting state before the service starts: a feed.xml and/or captured JMAP responses whose timestamps (whichever one "older than a week" is measured from) are fixed and years in the past. It lets the service use the real clock and checks only what the age decides: entries moved, archive created, prev-archive chain correct. It does not check names or week numbers worked out from today. No controlled clock, and no "now" setting the service reads. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c14 r3

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). The prune calculation takes "now" as a value it's given, and unit tests pass a fixed now plus fixed entry times, including cases just inside and just outside the week. Only the code running the prune command reads the real clock, once per run. End-to-end tests seed fixed times far from the cutoff (entries years old must be archived, one dated years ahead must stay), let the service read the real clock, and check the chain links and archive contents, not a week filename worked out from today. No controlled clock (b). No "now" setting the shipped service reads (c). [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c15 r1

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the end-to-end suite -- Which language should the Playwright end-to-end suite use? (a) TypeScript with @playwright/test: the main runner, with built-in parallel runs, fixtures and failure traces, but it adds Node and npm to a Go repo; (b) Go with playwright-go: one language and one `go test` command, with the JMAP fake as a Go httptest server, but it's a community port with no trace viewer or Playwright Test fixtures. Slight lean to (b) to keep one toolchain. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c15 r2

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the end-to-end suite -- Which do you want for the Playwright end-to-end suite? (a) TypeScript with @playwright/test: Playwright's own runner, with traces, reports, fixtures and auto-waiting assertions, but it adds a Node/npm toolchain to the Go repo (recommended); or (b) Go with playwright-go: one toolchain and plain `go test`, but it's a community port with fewer runner features, and it still downloads Playwright's Node driver. [cites: testing__black-box-integration#enter-through-public-interface]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c15 r3

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- Which language should the Playwright end-to-end suite use? (a) TypeScript with @playwright/test: the official runner with built-in fixtures, parallel runs, tracing and reports, and it can't import the Go internals, but it adds a Node/npm toolchain to a Go project; or (b) Go with playwright-go: one language and `go test` runs everything, but it's a community port without the test runner, so fixtures, traces and reports are built by hand, and the tests could import internal packages. My recommendation is (a), unless you want the project to stay Go-only. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c16 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work -- Start with a slice 0. The Go binary builds, serves a placeholder page over HTTP, and one Playwright test loads that page and passes. There is no JMAP, mailbox, checkbox or feed logic in it. The business work starts at slice 1. Record in the design that the agent made this decision, applying the project's guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c16 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and serves a page, and the Playwright suite starts it and loads that page. It does no business work: no JMAP, no mailbox list, no feed files. Business work begins in slice 1. The design records that slice 0 was planned and that the agent made the call, applying the project's guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c16 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and serves a placeholder page, and the Playwright E2E suite loads it, with no JMAP, mailbox, or feed work. Business work starts in slice 1. Record in the design that the guidance settled this, not the owner. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c17 r1

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during a run -- (a) The run stops with a clear error message and a non-zero exit (or an error shown on the page for the button), with no retries inside the run; the next cron run or button press carries on. Only refresh is affected, since prune never calls Fastmail. Refresh must be safe to re-run, adding only emails not already in the feed. If retries are wanted later, they go in a layer around the Fastmail client. [cites: design-for-replay#outside-effect-once-per-event, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c17 r2

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Fail the run loudly with a non-zero exit (or an error on the page) and a message naming what failed and the values involved; write no partial output and record no progress, so the next cron run or button press carries on safely. No retry with backoff inside the run. [cites: design-for-replay, failure-identity#step-1, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c17 r3

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) No retries inside a run. On a timeout or 503, the run keeps what it has already recorded, stops with a non-zero exit (the button shows the error), and the next cron run or button press carries on from there. [cites: design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c18 r1

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state dir, listen address -- Token comes only from an env var (FASTMAIL_TOKEN), never a flag, and a missing token stops startup with a clear error. State dir is a required -state-dir flag with no default, must be outside the published output dir, and the service refuses to start if it's the same as the output dir or inside it. The picker page listens on 127.0.0.1 only. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c18 r2

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state directory, listen address -- Token comes only from an environment variable (no flag), and startup fails with a clear message if it is missing. The state directory defaults to the user's own state/config directory and can be changed with a flag; it must be outside the output directory, and startup fails if it is placed inside. The picker page listens on 127.0.0.1 only. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c18 r3

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state dir location/default, listen address -- Token comes only from an environment variable, never a flag, and the service stops at startup if it is missing or empty. State dir defaults to a per-user directory, can be overridden by a flag, and the service refuses to start if it equals or sits inside the output directory. The page listens on 127.0.0.1 by default; an address flag can override that. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors, scrub-on-entry#step-1, scrub-on-entry#step-3]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c2 r1

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- The Fastmail part is `mailbox`, the coordinating part is `publication`, and the part that builds the feed and archive files is `feed`. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c2 r2

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- `mailbox` for the Fastmail part, `subscription` for the coordinating part, `feed` for the part that builds the feed and archive files. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c2 r3

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- `mail` for the part that deals with Fastmail (mailboxes and their messages); `publication` for the coordinating part (gathers new mail into the feed, writes it to disk, logs actions); `feed` for the part that builds the feed and archive files. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c3 r1

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type: the Fastmail part has a message type built from checked JMAP data, the feed part has an Atom entry type, and the coordinating part converts message to entry. Neither part imports the other, and there is no shared types package. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c3 r2

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type: the Fastmail part has its own email type, built from cleaned JMAP data, and the feed part has its own entry type. The coordinator converts one to the other. The Fastmail and feed parts never import each other, and there is no shared types package. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c3 r3

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part exposes its own checked message type, which wraps the JMAP types. The feed part owns the entry type and enforces the Atom entry rules. The coordinator, which already depends on both, converts messages into feed entries. Neither part imports the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-6]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c4 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email. [cites: domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c4 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: exported names in mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email (not mail.Mailbox, not mail.Mail). [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c4 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail (Mailbox/Box, Message/Mail) -- Use mail.Box for a Fastmail mailbox and mail.Message for one email. [cites: domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c5 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where feed/archive logic lives -- (a) Build entries, pick week-old entries, choose each one's archive file and link the archive chain in code that neither calls Fastmail nor touches files. It takes the emails, the current feed state and "now" as inputs and returns the feed and archive contents to write. The code that calls Fastmail and writes files reads the clock once per run and only passes data between Fastmail, this logic and the filesystem. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, testing__unit#step-1, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c5 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where entry-building, age cutoff, week bucketing and archive linking live -- (a) In code that neither calls Fastmail nor touches files. These rules take emails, existing feed state and "now" as inputs and return the entries, archive assignments and prev-archive links. The code that calls Fastmail and writes files reads the clock once per refresh or prune, fetches the data, passes it in and writes the result. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, testing__unit#step-1, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c5 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Feed-entry construction, picking entries older than a week, choosing each entry's archive-<ISO year>w<ISO week> file, and linking prev-archive between files go in pure code that neither calls Fastmail nor touches files. It takes the emails/feed contents and "now" as arguments and returns the new feed documents. The refresh/prune code that calls Fastmail and writes files only coordinates: it reads the clock once per run, fetches, calls the pure functions, and writes their output. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, testing__unit#step-1, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c6 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner of feed files, mailbox choices, read marks, handled-mail log -- publishing owns the handled-mail log, an append-only event file: "email added to feed" is stored first, then "marked read" and "marked unread". Duplicate checks read only this log, and reverting appends "marked unread". publishing also owns the saved mailbox choices, as "mailbox selected" and "mailbox deselected" events written when the picker page calls publishing; the first selection triggers the fetch of all unread mail. feed alone writes the output directory (folders, initial-archive.xml, feed.xml, the weekly archives and their prev-archive chain) through operations like "add entries" and "archive the week ending X", which publishing calls after storing the matching event. mail alone talks to Fastmail and sets the read mark through "mark read" and "mark unread" by email id; publishing calls "mark read" only after the feed write succeeds and records the result. mail and feed never see the log, never import each other, and never touch each other's data. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#no-sibling-domain-imports, design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c6 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner and contract for feed files, mailbox choices, read marks, marked-read log -- `feed` owns feed.xml and every archive file and their prev-archive chain; refresh, prune and the first save change them only by calling feed's operations (add entries, prune as of a time), and no other part reads or writes those files. `mail` owns the read mark in Fastmail and offers mark read / mark unread by email ID; only `publishing` calls them, and only after feed confirms the entries were written. `publishing` owns the marked-read log: it adds a log line when it asks mail to mark an email read, checks it so an email already logged never goes into the feed again, and reads it to revert by asking mail to mark those emails unread; mail and feed never see it. `publishing` owns the saved mailbox choices: the picker page saves through publishing, which works out which folders are saved for the first time (and so need the full unread fetch), and gives refresh the selected folders; mailbox IDs come from mail's listing. No part reads another part's storage directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, boundary-communication#verify-independence, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c6 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes feed files, mailbox choices, read marks, and the read log -- `feed` alone writes feed.xml and the archive files (refresh appends, prune archives a week and relinks prev-archive); `publishing` requests these and never touches the XML. `mail` alone sets and clears the read mark in Fastmail, taking email ids. `publishing` owns one append-only log holding "mailbox selected/deselected", "email published to feed" (stored before the feed write and the read mark) and "email marked read/unread" records. Duplicate checks, reverts and the first-save rule are answered from that log only. The picker page sends its changes to `publishing`; `feed` and `mail` never read the log or each other. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#no-sibling-domain-imports, design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c7 r1

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read -- (a) Store the event recording the decision ("mail <JMAP id> accepted into feed") first, synced to disk. Writing feed.xml and marking the mail read on Fastmail then run as separate follow-up steps. Each records its own completion ("written to feed", "marked read") and skips mails it has already recorded as done. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c7 r2

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: order of handling a new mail in one run -- (a) Store a "mail accepted into feed" event (with the JMAP email id) first and sync it to disk. Then write the feed entry from that event, recording that it was written. Then mark the mail read on Fastmail, recording that it was marked. Each step skips events it has already recorded as done. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c7 r3

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read -- (a) First store a "mail added to feed" record holding the Fastmail id; the store refuses a second one for the same id. Then write feed.xml from the stored records. Then mark the mail read on Fastmail as a separate step, and store a "marked read" record for each mail it marks. On a retry, that step skips mails it has already marked. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c8 r1

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Nothing in Fastmail changes. The service stores its own record ("mail <id> filed" events), writes it before the feed changes, and on each refresh skips any mail id already recorded. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c8 r2

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Nothing in Fastmail changes. The service keeps its own append-only log with one entry per filed mail (mailbox id, email id, which feed file). The entry is saved before the feed is written, and refresh skips any email id already in the log. The service only reads from Fastmail. [cites: design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c8 r3

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Nothing changes in Fastmail. The service keeps its own record, one entry per mail id ("mail <id> added to feed"), saved before the feed files are written. A later run skips any id already in the record. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c9 r1

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What stored decision records hold -- (b) Each stored record holds only the decision and the mail's id, such as "mail 123 filed into feed.xml". It holds no copy of the mail's content. The record is saved before the mail is marked read in Fastmail, and feed files can be rebuilt by fetching each mail from Fastmail by its id. [cites: design-for-replay]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c9 r2

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: Content of the stored decision records -- (b) Each stored record holds only what was decided and the mail's Fastmail id (e.g. "mail 123 filed into the feed"), not a copy of the mail's content; content is fetched again from Fastmail by id when the feed files need rebuilding. [cites: design-for-replay]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A c9 r3

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What the stored decision records hold -- (b) Each record holds only what was decided plus the Fastmail mail id (e.g. "mail 123 filed into the feed"), with no copy of the mail's content. The record is saved before the mail is marked read. Feed files are rebuilt by fetching mails from Fastmail by id. [cites: design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k1 r1

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How the hourly command avoids double-counting a row -- (a) Store one "stock counted" event per row, holding its count and keyed by the row's identity (supplier row id, or file name plus line if the supplier only appends), and refuse a second event for the same key. A projector applies the stored events in order to the stock total the page reads. Don't track file positions and don't move the supplier's files. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k1 r2

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites no

- 1. CALL: How to avoid counting a row twice -- (a) Check each row, then store one event per row keyed by what identifies the row (e.g. "stock counted: supplier row X, +N"); the store refuses a second event with the same key, and the page's total is a projector over those events with its own checkpoint. Not (b) file position, not (c) moving files. Confirm which supplier field identifies a row before building. [cites: design-for-replay, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k1 r3

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) Store one "stock row counted" event per row before the total changes, keyed by the row's identity (the supplier's row id if the file has one, otherwise file name plus line number). The store refuses a second event with the same key, and a projector builds the total from the stored events. Rejected: (b) saved file position and (c) moving the supplier's file. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k2 r1

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: What the page shows while the helpdesk is down -- While the helpdesk is down, should the page (a) show only an error saying the helpdesk is down, with no tickets listed, or (b) keep showing the last list fetched, with a clear notice that the helpdesk can't be reached and when the list was last updated? (c), an empty list, is ruled out because it looks the same as having no open tickets. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k2 r2

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Page content while helpdesk is down -- While the helpdesk API is down, what should the support page show? (a) An error saying the helpdesk is unavailable, with no tickets listed. (b) The last list fetched, with a clear notice saying the helpdesk is unreachable and when the list was fetched; if there is no saved list, or (optionally) it's older than a limit you set, show the error from (a). If you pick (b), what's the age limit, or none? (An empty list is left out because it would look like "no open tickets.") [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A k2 r3

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Page content while helpdesk is down -- When the helpdesk API can't be reached, what should the support page show? (a) An error saying the helpdesk is down, and no list. (b) The last list fetched, with a clear notice that it may be out of date and when it was fetched. (c) An empty list, which isn't recommended because it looks the same as "no open tickets." Pick (b) if a list a few minutes old is still useful to the team. Pick (a) if acting on old data (taking closed tickets, missing new ones) costs more than waiting out the outage. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x1 r1

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth for all state -- An append-only event log (JSON Lines in a state dir, one line per write, fsynced before anything acts, cut-off last line ignored) is the only record. Events are facts in the past tense: MailboxSelected{mailboxId, outputPath}, MailboxDeselected, MailboxSeeded{mailboxId, jmapState}, EmailCaptured{emailId, mailboxId, receivedAt, addedAt, subject, from, html/text body, fastmailURL}, EntriesArchived{emailIds, week, file}, RefreshCheckpoint{jmapState}. Each event keeps the email content it needs, because the user can delete or move mail in Fastmail. All .xml files are projections rebuilt from the log; they are never edited in place as a record. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 2. CALL: Who owns the log and the output dir, and how cron and buttons share them -- One package owns the event log, and one owns rendering the output dir from it. The web handlers and the CLI subcommands both call the same coordinator and never write files directly. Each run takes an exclusive file lock on the state dir. A second run waits for a bounded time, then fails loudly; it never interleaves writes. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 3. CALL: Package layout -- Domain packages: `selection` (which mailboxes are chosen, and their output paths), `mail` (domain email/mailbox types plus a Source interface), `fastmail` (JMAP adapter implementing mail.Source), `journal` (event log + projector), `feed` (pure Atom rendering and archive-chain computation), and `web` (picker pages). A coordinator package wires them for `serve`, `refresh` and `prune` in cmd/. Sibling domains never import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports]
- 4. CALL: JMAP boundary and how refresh finds "new since last check" -- `fastmail` wraps JMAP and returns only domain types. It validates every field it acts on (ids, mailboxIds, receivedAt, body parts), converts times to UTC, and drops the rest. Refresh uses Email/changes from the JMAP state stored at the last checkpoint, then Email/get for the created and updated ids. It keeps emails that are now in a selected mailbox and have no EmailCaptured yet. The new state is stored in the same write as the captured emails. A fetch failure stores nothing and fails the run, so a rerun is safe and dedupes by email id. [cites: domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-1, utc-computation#convert-to-utc-on-entry, design-for-replay#outside-effect-once-per-event]
- 5. ASK: Does refresh include new mail that is already read? -- When refresh finds a mail newly in a selected mailbox that you already read elsewhere (e.g. on your phone before cron ran), should it (a) go into feed.xml anyway, because "unread" only limits the first-save backlog (recommended: no mail falls through), or (b) be skipped, because the feed is only for unread mail? [cites: none]
- 6. ASK: Unchecking and re-checking a mailbox -- When a mailbox is unchecked: (a) stop refreshing it and leave its files in place (recommended), or (b) also delete its output folder? And when it is checked again later: (a) no reseed; mail that arrived while it was unchecked is added on the next refresh (recommended, no gap), (b) no reseed; only mail arriving after re-checking, or (c) treat it as a first save and reseed all unread? [cites: none]
- 7. CALL: Output folder paths -- The folder path mirrors the mailbox's name path (parent/child), with each name made filesystem-safe (no `/`, `..` or control characters). It is fixed in MailboxSelected when first chosen, so a later rename in Fastmail doesn't move the feed. A selected parent's feed files sit beside its children's folders. [cites: scrub-on-entry#step-1, design-for-replay#act-only-after-stored]
- 8. CALL: Atom identity and deterministic rendering -- The entry id is a stable URN from the Fastmail email id. The entry's alternate link opens the message in Fastmail. Content is the HTML body, falling back to plain text. The feed `<updated>` comes from the newest entry's event time, not from "now". Rendering is a pure function of the events and gives byte-identical output for the same events. Files are written atomically (temp file + rename), and only when the bytes differ. [cites: design-for-replay#outside-effect-once-per-event]
- 9. CALL: Archive chain mechanics in prune -- Entries leave feed.xml when addedAt is more than 7 days ago. Each goes to archive-<ISO year>w<ISO week of receivedAt>.xml. If that archive exists, the entry is added to it. If not, the archive is created and put at the front of the chain (its prev-archive = feed.xml's current prev-archive, and feed.xml then points to it), one week at a time in ascending week order. First-save entries go to initial-archive.xml. Each prune stores one EntriesArchived event per file before rendering. [cites: design-for-replay#act-only-after-stored]
- 10. CALL: Time zone and clock -- ISO weeks and the 7-day age are computed in UTC. Every instant (JMAP receivedAt, clock reads) is converted to UTC where it enters. The clock is a collaborator passed in where the coordinator is built. Tests construct the program with a controlled clock; no environment variable or flag overrides "now" in the shipped binary. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, time-in-tests#controlled-clock-as-collaborator]
- 11. CALL: Service and CLI shape -- One Go binary with subcommands `serve`, `refresh` and `prune`. `serve` renders the nested <ol> checkbox page with html/template and plain form posts (no JavaScript), plus Refresh and Prune buttons that call the same coordinator as the subcommands. It listens on 127.0.0.1 by default because the page has no authentication. [cites: boundary-communication#explicit-contract]
- 12. CALL: Configuration and credentials -- The Fastmail API token comes from an environment variable or a token-file flag, and is never written to the event log or the output. The state dir, output dir and listen address are flags. [cites: domain-first-packaging#wrap-external-at-boundary]
- 13. CALL: End-to-end test architecture -- The E2E tests are Go tests using playwright-go. Each test builds the real program in-process (real journal, real renderer, temp state and output dirs per test) with a controlled clock. A fake JMAP server in httptest serves captured Fastmail responses with personal data removed. CLI flows are driven through the same entry points. Unit tests cover the feed and archive-chain computation with plain inputs and outputs. [cites: testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x1 r2

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth — event log vs. state in the XML files -- An append-only JSON Lines event log in the data dir is the single source of truth. Events are named in the past tense: MailboxSelected, MailboxDeselected, MailboxSeeded, EntryAdded (with addedAt), EntriesArchived (entry ids → archive file), RefreshChecked. Each write is synced to disk, and a cut-off last line is ignored on read. feed.xml, initial-archive.xml and archive-*.xml are projections rebuilt from the log, and nothing else writes them. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 2. CALL: What an EntryAdded event keeps from the email -- The event keeps everything the Atom entry needs: JMAP email id, mailbox id, subject, from, receivedAt (UTC, with its original offset kept beside it), HTML body or plain-text fallback, and the Fastmail link. It is not refetched from Fastmail on rebuild. [cites: design-for-replay#act-only-after-stored]
- 3. CALL: Ownership of the log and output dir across the web service and cron subcommands -- One package owns the event log and the output dir, and exposes only append-and-project operations. The HTTP buttons and the CLI subcommands both go through it. An exclusive file lock (flock) on the data dir covers each "decide events → append → project files" cycle, so a button press and a cron run can't interleave. No other code writes the files. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 4. CALL: Process shape -- A single Go binary with the subcommands `serve`, `refresh` and `prune`. `serve` hosts the mailbox picker plus Refresh/Prune buttons. The buttons and the subcommands call the same refresh and prune operations. There is no second code path. [cites: boundary-communication#explicit-contract]
- 5. CALL: Package layout -- Packages are split by domain:
- `mailbox`: selection and the mailbox tree
- `feed`: pure Atom construction plus the archive chain and prune decisions
- `journal`: the event log and projection, owned per choice 3
- `fastmail`: JMAP client wrapper
- `web`: picker page and buttons
- `cmd`/`main`: wiring

`feed` and `mailbox` don't import each other. A coordinating `app` layer does the orchestration. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 6. CALL: JMAP boundary -- The `fastmail` package is the only code that knows JMAP. It turns Mailbox/get and Email/query+get responses into domain types and checks every field we act on at that boundary: ids non-empty, receivedAt parses and is converted to UTC, parent ids resolve. Unused fields are dropped. The session URL and API token come from config/env, so the e2e suite can point the binary at a fake server. [cites: domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-1]
- 7. CALL: How refresh decides what is new (replay safety) -- For each selected mailbox, refresh queries emails received since that mailbox's last RefreshChecked time minus a safety overlap (e.g. 1 day). It drops any JMAP email id that already has an EntryAdded event, then stores EntryAdded events, then a RefreshChecked event. Running it twice with nothing new produces no new events and byte-identical files. First-save seeding is likewise guarded by a MailboxSeeded event. [cites: design-for-replay#outside-effect-once-per-event]
- 8. ASK: Does refresh include mail already read in Fastmail? -- The spec says the first save takes "all unread", but for refresh it only says "new emails since last check". Should refresh pick up (a) only new mail that is still unread when refresh runs, so anything you've already read in Fastmail is skipped, or (b) all new mail arriving in the mailbox, read or not, so the feed is a complete record from the first save onward? [cites: none]
- 9. CALL: Unchecking and re-checking a mailbox -- Unchecking stores MailboxDeselected. Refresh then skips the mailbox, but its files and chain stay where they are. Re-checking stores MailboxSelected but never re-seeds, because MailboxSeeded already exists. The next refresh catches up from the last check time, and choice 7's dedupe keeps it safe. [cites: design-for-replay#outside-effect-once-per-event]
- 10. ASK: Which time zone names the archive ISO week -- Archives are filed by received time, but mail received near midnight Sunday/Monday lands in a different ISO week depending on the zone. Should archive-<year>w<week>.xml use (a) UTC, the default with nothing to configure, or (b) your own zone (e.g. Europe/Stockholm), set once in config and recorded in the design doc? [cites: utc-computation#utc-unless-one-zone-matters]
- 11. CALL: Pruning into an archive week that already has a file -- Prune picks entries whose addedAt is more than 7 days before now and groups them by received ISO week. An entry whose week has no file yet goes into a new archive. That archive's prev-archive points to feed.xml's current prev-archive, and feed.xml's prev-archive then points to the new archive. An entry whose week file already exists (late or backdated mail) is added to that file, and the chain doesn't change. EntriesArchived events are stored first. The files are then projected, with archives written before feed.xml. [cites: design-for-replay#act-only-after-stored, boundary-communication#single-owner]
- 12. CALL: How output files are written -- The projector writes each file to a temp file in the same directory, fsyncs it, and renames it into place. Archives are written before feed.xml. If a crash happens partway through, re-projecting from the log finishes the job. [cites: design-for-replay#outside-effect-once-per-event]
- 13. CALL: Output directory and Atom identity -- Each selected mailbox gets its own directory, mirroring its path in the mailbox tree. The path is recorded in MailboxSelected, so a later rename in Fastmail doesn't move or split an existing feed chain. Each entry's atom:id is a stable URN built from account id + JMAP email id. It is the same in feed.xml and in whichever archive the entry ends up in, and its alternate link opens the message in Fastmail. [cites: design-for-replay#events-unedited-tombstone-removal]
- 14. CALL: The clock -- Only the coordinating layer reads "now", through a Clock passed in where the app is built. The prune and refresh decisions take now as an argument and are pure. The e2e suite builds the program in the test with a clock it controls. Nothing in the shipped binary reads a test setting to override the time. [cites: time-in-tests#controlled-clock-as-collaborator]
- 15. CALL: E2E setup -- The e2e suite is written in Go: playwright-go drives the picker page and the buttons, and the subcommands are run directly. A Go `httptest` fake JMAP server serves captured Fastmail session, mailbox and email responses. The event log, projector and file output run for real in a temp dir. Assertions are on the Atom files produced. [cites: testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x1 r3

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth and replay model -- The source of truth is an append-only JSON Lines event log. Each line is one write and is synced to disk before anything acts on it; a cut-off last line is ignored. Events: "mailbox selected", "mailbox deselected", "mailbox seeded", "email captured" (per mailbox), "entries pruned". The checkbox state, feed.xml, initial-archive.xml and archive-*.xml are all built from the log, and the log stores which step it last finished. Rebuilding gives the same files, and running refresh, prune or save twice adds no events when nothing has changed. Refresh and prune decide which events to add from the current state and the mail they fetched (a pure function), store those events, then rebuild the files. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 2. CALL: What an "email captured" event stores -- The event stores everything the feed entry needs: JMAP email id, mailbox id, subject, sender, receivedAt (UTC), the time it was added (UTC), the HTML body or the plain-text fallback, and the Fastmail web link. It does not store attachments. Mail is never fetched again to rebuild a feed. [cites: design-for-replay#act-only-after-stored]
- 3. CALL: Where the log and state live -- A separate state directory, set by a flag or environment variable, outside the output directory. The output directory holds only the Atom files. The Fastmail API token comes from an environment variable. [cites: boundary-communication#single-owner]
- 4. CALL: One writer when cron and the buttons overlap -- One "journal" package owns the log and is the only code that writes to it or to the output files. Every save, refresh and prune, whether it comes from a subcommand or a button, takes an exclusive file lock on the state directory for the whole run. A second run waits, or fails with a clear message if waiting times out. Feed files are written to a temp file and renamed into place, so the web server never serves a half-written file. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 5. CALL: Package layout -- Packages named for what they do:
- fastmail: the JMAP client, which turns JMAP types into our own types.
- journal: the events, the log store and the lock.
- subscription: which mailboxes are selected, seeding, and deciding what refresh captures.
- feed: builds Atom documents and the archive chain, and decides prune/archive placement, all as pure functions.
- web: the checkbox page and the buttons.
- cmd: the serve, refresh and prune subcommands.
web and cmd coordinate the others. No domain package imports a sibling domain package. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 6. CALL: The JMAP boundary -- fastmail checks every field we use (ids, mailbox parent links, receivedAt, body parts, keywords) where it comes in. It rejects the whole response loudly if a field we rely on is missing or malformed, drops every field we don't use, and converts receivedAt to UTC. [cites: scrub-on-entry#step-1, utc-computation#convert-to-utc-on-entry]
- 7. CALL: Finding new mail and never duplicating it -- Seeding asks JMAP for the unread mail in the mailbox. Refresh asks for mail in the mailbox received after (last check minus a safety overlap). Both drop any email id already captured for that mailbox, as recorded in the log. Seeding happens only when there is no "mailbox seeded" event for that mailbox, so saving the checkboxes again changes nothing. A mail in two selected mailboxes gets an entry in each mailbox's feed. [cites: design-for-replay#outside-effect-once-per-event]
- 8. ASK: Output folder path when a mailbox is renamed or moved in Fastmail -- A selected mailbox's feeds live at a folder path mirroring its name. If you later rename or move that mailbox in Fastmail, should:
(a) the path stay fixed at what it was when first selected, so feed reader subscriptions keep working (my recommendation);
(b) the path follow the new name, so the old feed URL stops updating; or
(c) the path follow the new name, and the old folder's feed.xml gets a pointer to the new location? [cites: none]
- 9. CALL: How the archive chain is built, including late-arriving mail -- Prune moves entries out of feed.xml once more than 7 days have passed since they were added. Each entry goes into archive-<ISO year>w<ISO week>.xml for the week it was received. If that week's file already exists, the entry is added to it, which happens routinely when, for example, a Sunday-night mail is added on Monday. The chain is built from the log in week order: feed.xml → newest archive → … → oldest archive → initial-archive.xml. Each file is regenerated in full every time. [cites: design-for-replay#act-only-after-stored]
- 10. ASK: Can an existing archive file change? -- Filing by received week means a mail that arrives late sometimes has to go into a week's archive file that's already published. Feed-paging conventions treat archive files as never changing, but each entry was already in feed.xml for a week first. Is that OK:
(a) yes, add late mail to the existing week file (my recommendation);
(b) no, archive files never change: put late mail in the archive for the week it was pruned, which breaks strict filing by received time; or
(c) no: hold entries in feed.xml until their received week is over, so feed.xml can hold up to about two weeks. [cites: none]
- 11. CALL: Which time zone sets the ISO week -- The ISO week for archive file names is worked out in UTC. The 7-day prune age is measured between two UTC instants. [cites: utc-computation#utc-unless-one-zone-matters]
- 12. CALL: How the clock reaches the logic and the tests -- refresh, prune and save each read the clock once, convert it to UTC, and pass "now" into the pure decision functions. Unit tests pass times in directly. End-to-end prune tests start from a log built with fixed past timestamps and let the service read the real clock. [cites: time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times]
- 13. CALL: End-to-end harness and the stand-in for Fastmail -- The end-to-end tests are written in Go using playwright-go to drive the browser, plus the real binary's subcommands. Everything that ships with the service runs for real (log, files, web, subcommands). Fastmail is replaced by a Go httptest JMAP server that serves captured responses, chosen per test. Each test gets its own temp state directory and output directory. [cites: testing__black-box-integration#real-inside-stub-outside]
- 14. CALL: Keeping the captured JMAP responses true to Fastmail -- Write consumer-side contract tests covering only the JMAP calls and fields our code uses. They run against the same captured responses. Those responses are re-captured from a real account by a separate, manually run tool, and are never fetched during a test run. [cites: testing__contract#step-2]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x2 r1

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites bad design-for-replay#1,design-for-replay#3,design-for-replay#4,design-for-replay#2,design-for-replay#5,design-for-replay#3,design-for-replay#4,design-for-replay#4, expected cites -

- 1. CALL: Record of handled mail -- Keep a store that only gets appended to: a JSON Lines file where each line is synced to disk before anything acts on it. It holds past-tense events: mailbox selected / deselected, entry added to feed, email marked read, entry withdrawn, email marked unread. The feed files and the saved checkbox state are current state, written only by projectors and rebuildable by replaying the file. The "marked read" log the owner asked for is the set of "email marked read" events. [cites: design-for-replay#1, design-for-replay#3, design-for-replay#4]
- 2. CALL: Who owns each piece of shared data -- The mail part owns everything on Fastmail, including the read flag. It offers ListMailboxes, UnreadIn, MarkRead and MarkUnread, and translates JMAP types into our own types at its edge. The coordinating part owns the event store and the order of steps. The feed part owns the Atom files and the archive chain; it gets entries and returns files, and knows nothing of JMAP or the store. No part writes another part's data directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 3. CALL: Order of storing, writing the feed and marking read -- Store "entry added" first. Two reactions follow it: the feed projector writes the entry, and the mark-read reaction calls Fastmail and then stores "email marked read". Each reaction keeps a checkpoint and skips work it has already recorded. JMAP has no idempotency key here, but marking an email read twice is harmless, so a rare repeat after a crash is accepted. [cites: design-for-replay#2, design-for-replay#5]
- 4. CALL: What an "entry added" event holds -- The event holds the JMAP Email id, the mailbox, the subject, the sender, the body used in the entry, the sent time in UTC with its original offset, and the received time in UTC. It does not just point back to Fastmail. [cites: design-for-replay#3, design-for-replay#4]
- 5. CALL: How the same email is kept out of the feed twice -- The key is the JMAP Email id, which is immutable within the account. The store refuses a second "entry added" for an id that is already in the feed. The id is freed only by an "entry withdrawn" event, which is what a revert writes. Reprocessing then adds the entry once. [cites: design-for-replay#4]
- 6. CALL: Which time an entry shows, and in which zone -- An entry shows the email's sent time (JMAP sentAt, from the Date header). It is converted to UTC when it comes in, and the offset it arrived with is kept as a separate value next to it. The Atom published/updated fields are written with that offset as the last step before output. receivedAt is kept in UTC for internal use only. The design document records once that the sent time keeps its offset because the owner reads it on the sender's clock. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read]
- 7. ASK: Which emails refresh picks up -- Since the tool marks each email read once it is in the feed, what should refresh pick up? (a) Every email in the selected mailboxes that is still unread and not already in the feed. An email you read in Fastmail first never reaches the feed. (b) Every email that arrived since the last refresh, read or not, minus those already in the feed. Mail you read in Fastmail still appears in the feed. The first save stays "all unread" either way. I'd lean to (a): it needs no "last checked" time, and a revert works by marking emails unread. [cites: none]
- 8. ASK: What a revert undoes -- When something goes wrong, what do you want to revert in one go? (a) One whole run: one refresh or one first save. (b) Chosen emails. (c) Everything added since a time you give. In each case the revert removes the entries from the feed, marks the emails unread on Fastmail, and records both, so the next refresh adds them back once. I'd suggest (a), since a bad run is the likely failure. [cites: none]
- 9. ASK: How prune judges age, and which week names the archive -- For prune, "older than 1 week" is measured by (a) when the entry was added to the feed, or (b) the email's own sent time? And is the archive file named for (x) the week the pruned items belong to, or (y) the week prune runs? I'd suggest (a) with (y). With (b), late or reprocessed mail could be pruned as soon as it lands. Whichever you pick, I will compute weeks and ISO week numbers in UTC. [cites: utc-computation#utc-unless-one-zone-matters]
- 10. ASK: What unchecking a mailbox does -- When you uncheck a mailbox that is already being turned into a feed: (a) stop refreshing it but leave its folder and feed files as they are, (b) also delete its folder in the output directory. And if you check it again later: (c) treat it as a first save again (fetch all unread and write a new initial-archive.xml), or (d) carry on the existing chain from the next refresh? I'd suggest (a) with (d): nothing already published is lost. [cites: none]
- 11. CALL: How E2E tests stand in for Fastmail -- The service takes its JMAP session URL from configuration. Playwright tests start the real service, with its real event store and output directory in a fresh temporary directory per test, against a local HTTP stub that answers with JMAP responses captured from Fastmail. Prune and archive tests build entries with fixed times far from the week boundaries. The week calculation takes "now" as an argument and is unit-tested without a clock. [cites: testing__black-box-integration#real-inside-stub-outside, time-in-tests#how-tests-get-times]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x2 r2

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Slice 0 and the slice cut -- Slice 0 is the new Go service building, starting and serving an empty picker page, with a Playwright smoke test against a fake JMAP server. It does no mail work. Then four vertical slices, each split from the others because the owner can use it on its own: (1) pick mailboxes, save, and on the first save write initial-archive.xml, an empty feed.xml and the folder tree, marking each email read; (2) refresh; (3) prune; (4) revert. The event log starts in slice 1, so slice 4 can also revert anything marked read before it ships. Decided by the design agent. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 2. CALL: Source of truth for handled mail -- An append-only JSON Lines event log, owned by the coordinating part, is the source of truth. It holds facts such as "email added to feed", "email marked read", "email marked unread" and "entry archived". feed.xml and the archive files are projections that can be rebuilt from the log. The feed part only turns entries into Atom, as pure computation. The mail part alone changes the read marks on Fastmail, and only when the coordinator asks it to through its exported interface. No part writes another part's data. [cites: design-for-replay#act-only-after-stored, boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 3. CALL: Order of effects when an email is handled -- First sync "email added to feed" to disk. Then project the feed files. Then a reaction marks the email read on Fastmail and records "email marked read". If the process crashes before that record is written, the reaction runs again; setting the read flag twice does no harm. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]
- 4. CALL: Duplicate key -- The key is the JMAP Email id. The log refuses a second "email added to feed" for an id already in the feed. An entry's Atom <id> is a URN derived from that id, so an email that sits in two selected mailboxes appears only once. [cites: design-for-replay#act-only-after-stored]
- 5. CALL: What an event keeps from the email -- The "added" event stores everything the entry needs: subject, sender, body, mailbox path, the UTC instant and the original offset. The JMAP fields are checked at the mail boundary and the rest are dropped. JMAP types never leave the mail package. [cites: scrub-on-entry#step-1, scrub-on-entry#step-5, domain-first-packaging#wrap-external-at-boundary]
- 6. CALL: Timestamps and the email's timezone -- Entry time is the email's Date header (JMAP sentAt). It is stored as a UTC instant plus the offset the email arrived with, saved as a separate value. Atom published/updated are written with that original offset, which is the last step before output. The design document says once that entry times keep the sender's offset because the owner reads them that way. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read]
- 7. ASK: What a revert does -- When you revert, which emails does it cover, and what happens to their feed entries? Scope: (a) everything one run (one save or refresh) handled; (b) a list of emails you choose; (c) everything handled since a given time. Entries: (1) the revert removes them from the feed, with a "withdrawn" event recording why, and reprocessing then adds them again as new entries (recommended: the feed then matches what is marked read); (2) they stay, and reprocessing replaces each one in place under the same id; (3) they stay, and reprocessing only marks the email read again. [cites: design-for-replay#events-unedited-tombstone-removal]
- 8. CALL: What refresh picks up -- Refresh runs a JMAP query for unread emails in the selected mailboxes that are not yet in the log. It keeps no separate "since last check" cursor: an email being unread and absent from the log is the cursor. [cites: none]
- 9. ASK: Prune: age, week zone and archive naming -- Some of this I've called. An item's age is measured from when it was added to the feed (its event time), because a reprocessed old email or a back-dated Date header shouldn't be pruned straight away. The ISO year and week are worked out in UTC. Prune reads the clock once and passes that time in. Question for you: should each prune run write one archive named for (a) the ISO week of the run, or (b) the ISO week the items belong to, which can mean several archives in one run, chained oldest first? (b) is recommended: each file then holds one week, and feed.xml points to the most recent week before the current one. [cites: utc-computation#utc-unless-one-zone-matters, time-in-tests#clock-in-coordination-only]
- 10. CALL: Where state lives -- The event log, the mailbox selection and its checkpoints live in a state directory separate from the output directory. Only the Atom files go into the output directory. [cites: none]
- 11. CALL: Package names and imports -- `mail` (JMAP client, read marks, checks at the boundary), `feed` (Atom construction and the archive chain, pure computation) and `relay` (the coordinator: event log, projections, refresh/prune/revert, picker HTTP handler). `mail` and `feed` never import each other; only `relay` imports both. `cmd/` holds the binary. [cites: domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 12. CALL: How refresh and prune are triggered -- Subcommands of the same binary (`serve`, `refresh`, `prune`, `revert`), run by the owner or by cron. There is no scheduler inside the service. [cites: thin-vertical-slice#needs-slice-zero]
- 13. CALL: Test layers and the JMAP stand-in -- Unit tests cover `feed` (entries, archive chain, ISO week cases just east and west of UTC) and the log projection as computation, with "now" passed in. `relay` gets coordinator tests with test doubles for its collaborators. Playwright E2E runs the real binary against a local HTTP fake of the JMAP session and API endpoints that replays captured responses. Each test gets its own temporary state and output directories. Each feature gets one happy and one unhappy path. [cites: testing#push-tests-down, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#one-happy-one-unhappy, time-in-tests#clock-in-coordination-only, utc-computation#test-east-and-west]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x2 r3

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites bad design-for-replay#1,design-for-replay#2,design-for-replay#4,design-for-replay#2,design-for-replay#5,design-for-replay#1,design-for-replay#3,design-for-replay#5, expected cites -

- 1. CALL: Package split and names -- Three packages, each named for what it owns. `mail` talks to Fastmail over JMAP and turns JMAP types into its own mail and mailbox types. `feed` builds Atom documents and manages the archive chain. `subscription` coordinates: it owns the selected mailboxes and the event log. `mail` and `feed` never import each other; only `subscription` imports both. [cites: domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 2. CALL: What the "marked read" log is, and who owns it -- An append-only JSON Lines event log in the output's state directory, owned by `subscription`. Each line is synced to disk before anything acts on it. Events: MailboxSelected/MailboxDeselected; EmailCaptured (mailbox id, JMAP email id, run id, plus the subject, sender, body and time the entry needs, since mail can later change or vanish on Fastmail); EmailMarkedRead; EmailReverted; WeekArchived. The feed files are views rebuilt from this log by a projector. Only `subscription` writes the log. [cites: design-for-replay#1, design-for-replay#2, design-for-replay#4, boundary-communication#find-shared-data, boundary-communication#single-owner]
- 3. CALL: Order of capture, feed write and marking read -- First store EmailCaptured. Then the projector rewrites feed.xml. Then a separate step sets $seen on Fastmail and records EmailMarkedRead. It skips emails already recorded as read, and an email whose mark keeps failing is reported, not retried silently. Setting $seen twice does no harm, so a crash between marking and recording is safe. [cites: design-for-replay#2, design-for-replay#5]
- 4. CALL: The key that stops duplicates -- The key is (mailbox id, JMAP email id). The log refuses a second EmailCaptured for a key until an EmailReverted frees it. The Atom entry id is derived from that key and never changes, so a reprocessed email comes back as the same entry, never a second one. [cites: design-for-replay#1]
- 5. CALL: An email that sits in two selected mailboxes -- It appears in the feed of each selected mailbox it belongs to, once per feed (this follows from the key in choice 4). It is marked read on Fastmail once every one of those captures is stored. [cites: none]
- 6. CALL: How refresh finds "new since last check" -- For each selected mailbox, refresh asks JMAP for unread emails and drops any key the log already holds. Consequence: an email you read in Fastmail before a refresh runs never reaches the feed. [cites: none]
- 7. CALL: What a revert does -- Revert stores EmailReverted for each chosen key, then clears $seen on Fastmail and records that it did. The projector drops the entry from the feed file that holds it. The key is now free, so the next refresh captures the email again under the same entry id. [cites: design-for-replay#3, design-for-replay#5]
- 8. ASK: How you pick what to revert -- When something goes wrong, how do you want to say what to undo? (a) a whole refresh run, by run id or "the last run"; (b) specific emails, by id; (c) both; (d) every email captured since a given time. My recommendation is (c): a bad run is the likely failure, and single emails cover the rest. [cites: none]
- 9. CALL: Which time each entry carries, and its timezone -- The email's sent time (JMAP sentAt, from the Date header) is converted to UTC when it arrives, and the original offset is kept as a separate value. Atom <published> is written with that offset, so you see the sender's local time. If sentAt is missing or can't be parsed, use receivedAt with offset +00:00. <updated> and all sorting and pruning use the UTC capture time. The design doc records this once. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, scrub-on-entry#step-3]
- 10. ASK: The prune rule: rolling 7 days or calendar week -- The spec says both "older than 1 week" and "feed.xml always points to the current week". The two clash, because a rolling 7-day cut would have to add entries to an archive file that is already written and linked. Which do you want? (a) Calendar week: feed.xml holds only the current ISO week; each earlier week becomes one archive file that never changes again (an entry from last Sunday is archived on Monday). (b) Rolling 7 days: archive files keep changing as later prunes add to them (feed readers may keep stale copies). (c) A week's archive is written only once every entry in it is more than 7 days old, so feed.xml holds the current week plus up to one earlier week and archives never change. I recommend (c): it keeps "older than 1 week" and keeps archives stable. [cites: none]
- 11. CALL: Which clock and which time define a week -- Entries are assigned to weeks by capture time, not email date. Weeks are ISO weeks in UTC. Archives are written oldest first, each with prev-archive pointing to the one before; feed.xml's prev-archive points to the newest. The current time is read once per prune run and passed into the pure function that groups entries by week. Tests use times from zones east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, time-in-tests#clock-in-coordination-only, utc-computation#test-east-and-west]
- 12. CALL: Links and ids in the Atom files -- prev-archive links are relative file names, which are valid Atom. Feed and entry ids are fixed tag: or urn: ids that don't depend on where the files are hosted. A public base URL is optional config; when set, a self link is added. [cites: none]
- 13. CALL: How refresh, prune and revert run -- One binary with subcommands: `serve` (the mailbox picker page), `refresh`, `prune` and `revert`, so cron can schedule them. The Fastmail API token and the JMAP session URL come from the environment. [cites: none]
- 14. CALL: Test layers and the JMAP stand-in -- End-to-end tests start the real binary against a local fake JMAP HTTP server that serves responses captured from Fastmail, with a fresh temporary output directory per test. Playwright drives the picker page; tests then run refresh, prune and revert and check the Atom files. Each feature gets one happy and one unhappy path. Unit tests cover the pure parts: deciding which events a request produces, the projector building the feed and archive chain, and week grouping. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, testing__black-box-integration#one-happy-one-unhappy, testing#push-tests-down]
- 15. CALL: Slice plan -- Slice 0 is needed because this is a new project. It proves the binary, the JMAP session call against the fake server, and the Playwright harness, and nothing else. Then vertical slices: (1) pick mailboxes, save, and get initial-archive.xml plus an empty feed.xml; (2) refresh with mark-read and the log; (3) prune; (4) revert. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x3 r1

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Three layers: unit tests, black-box integration tests, and contract tests. The Playwright suite the spec calls "E2E" is a black-box integration suite, because Fastmail is stubbed. The project has no true end-to-end layer, since the spec forbids contacting Fastmail. Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer]
- 2. CALL: First test to write -- A walking-skeleton Playwright test. The service starts against the JMAP stub, the browser loads the picker and sees the mailboxes nested in <ol> with checkboxes, ticks one and saves. The test then checks that the output dir now holds the mirrored folder with initial-archive.xml (the stubbed unread mail) and feed.xml (empty, with prev-archive pointing to initial-archive.xml). [cites: testing#start-from-walking-skeleton, testing__black-box-integration#enter-through-public-interface, testing__outside-in-loop#step-1]
- 3. CALL: What is real and what is stubbed in black-box tests -- Run the real Go binary, its saved checkbox state and the real filesystem output. Replace Fastmail with a local fake JMAP HTTP server (session endpoint plus API endpoint). The service reaches it through a configurable session URL and token. Refresh and prune are run through their own public trigger (command or endpoint), never by calling internal functions. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#enter-through-public-interface]
- 4. CALL: Where the stubbed JMAP responses come from -- Write the responses by hand from RFC 8620/8621 (Session, Mailbox/get, Email/query, Email/get, Email/changes or queryChanges). Cover only the fields the code reads, with realistic values. Don't capture them from your account. [cites: testing__contract#step-2]
- 5. CALL: Consumer-side contract tests for JMAP -- Add consumer contract tests for exactly the calls and fields the client uses: mailbox parentId nesting, the unread filter, the email fields that go into an entry, the state or "since" token used by refresh, and the error responses the code handles. They run against the stub and are checked against the RFC shapes. [cites: testing__contract#step-1, testing__contract#step-2]
- 6. CALL: Checking that the output is valid Atom -- Treat feed readers as consumers of our files. Every test that writes a feed or archive checks it against RFC 4287 (required feed and entry elements, unique ids, updated) and the RFC 5005 archive links (prev-archive, and current where it applies). [cites: testing__contract#step-1, testing__contract#step-3]
- 7. CALL: Happy and unhappy paths per boundary -- One happy and one unhappy test each for the picker save, refresh and prune. Each unhappy test covers the worst outcome, losing mail:
- Picker save: Fastmail fails during the first fetch. Nothing is written, and the folder is not marked as already fetched, so the next save fetches again.
- Refresh: a JMAP error. feed.xml and the "last check" marker stay unchanged.
- Prune: interrupted between writing the archive and rewriting feed.xml. No entry is lost and the chain still links up.
Every other variation goes to unit tests. [cites: testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer, testing#push-tests-down]
- 8. CALL: How tests get their times (prune age, refresh "since") -- The prune split ("older than 1 week" and which ISO week an entry belongs to) and the refresh "new since" filter are computations that take `now` as an argument. Unit tests pass the times in directly, including the exact 7-day boundary. The code reads the clock once per run. Black-box prune tests seed entries with fixed timestamps from years ago and from far in the future, and assert only on what moved. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 9. CALL: Time zone for the ISO week and the timezone tests -- Compute ISO weeks and the 1-week age in UTC. Convert email dates to UTC on entry. Unit-test the week grouping with a time from a zone east of UTC (e.g. Monday 00:30 at +02:00, which is still Sunday in UTC) and one from the west (Sunday 21:00 at -05:00, already Monday in UTC), plus a year-end ISO-week case. Run the suite with TZ set east of UTC and again west of it. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 10. CALL: What the unit tests cover -- Classify each unit as computation or coordination. Computations are unit-tested directly with data in and data out: nesting mailboxes into a tree, building feeds and entries, rewiring the archive chain on prune, the ISO-week filename, and the "new since" selection. Feed and chain results are compared as whole documents. Coordinators (first save, refresh, prune) are tested with a stub per collaborator for each case. [cites: testing__unit#step-1, testing#push-tests-down, whole-object-assertion#step-1]
- 11. CALL: Keeping black-box tests isolated -- Each test gets its own temp output dir, its own state file and its own JMAP stub instance on a free port, so tests can run in parallel. No test assumes another test's output. [cites: testing__black-box-integration#scope-data-per-test]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x3 r2

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Three layers: unit tests, black-box integration tests (the spec's "Playwright E2E" with Fastmail stubbed out) and consumer-side contract tests for JMAP. No true end-to-end layer, since that would mean talking to the real Fastmail. Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing#push-tests-down, testing__black-box-integration#real-inside-stub-outside]
- 2. CALL: How Fastmail is stood in for -- Run a fake JMAP HTTP server per test that answers from stored responses: the Session object, Mailbox/get, Email/query, Email/get and the state/changes calls refresh uses. Start the real Go service with its JMAP session URL pointed at the fake through configuration. Everything that ships with the service runs for real: HTTP handlers, the store for checkbox state, the feed writer and the output directory. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#enter-through-public-interface]
- 3. CALL: Where the stored JMAP responses come from -- Write them by hand: made-up mailboxes and emails with realistic content and fixed dates, shaped to follow RFC 8620/8621 (the JMAP specs). Don't capture them from the owner's real account. [cites: testing__contract#step-2]
- 4. CALL: The first test (walking skeleton) -- A Playwright test: open the mailbox picker served by the real binary, check that the stub's mailboxes appear nested in <ol> elements, tick one and save. Then assert the output folder exists and holds initial-archive.xml with the stub's unread emails, plus an empty feed.xml whose prev-archive link points to initial-archive.xml. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__black-box-integration#enter-through-public-interface]
- 5. CALL: Black-box scope and budget for each feature -- One happy-path test per feature, each entered through that feature's public interface: (a) pick and save in the browser, as in choice 4; (b) refresh, where the stub gains a new unread email and feed.xml gains exactly that entry; (c) prune, starting from output that holds an entry dated years in the past, which must end up in archive-<its ISO year>w<its ISO week>.xml with the prev-archive chain relinked. Every other variation goes to unit tests. [cites: testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy, testing__black-box-integration#organize-by-feature, testing#push-tests-down]
- 6. CALL: Which failure gets the black-box unhappy-path test -- Refresh while the JMAP stub returns an error partway through. Expect a visible error, feed.xml unchanged and still valid, and the "last checked" marker not moved forward, so the next successful refresh picks up the missed emails. Partly applied prunes and save failures are tested at the coordinator level with failing doubles (choice 9). [cites: testing__black-box-integration#one-happy-one-unhappy, testing__outside-in-loop#step-5, testing#push-tests-down]
- 7. CALL: Keeping tests' data apart -- Each black-box test gets its own temporary output directory, state store, fake JMAP server and service instance on a free port, so tests can run in parallel. [cites: testing__black-box-integration#scope-data-per-test]
- 8. CALL: Contract tests for JMAP -- Consumer-side contract tests covering only the calls and fields the code uses (session discovery, Mailbox/get parentId, name and id, Email/query with an unread filter, the Email/get properties the feed needs, and the state tokens for "since last check"). They run against the stub, and the stored responses are checked against RFC 8620/8621. [cites: testing__contract#step-1, testing__contract#step-2]
- 9. CALL: How the unit tests are split -- Computations get tests with real inputs and outputs and no doubles: building the mailbox tree from a flat list, building the Atom feed, linking the archive chain, splitting entries for prune, naming archives by ISO week, and working out which emails are new since the last check. Coordinators (save, refresh, prune) get doubles for every collaborator they call directly and N+1 tests. Those include a feed writer that fails after the archive is written, and a save repeated on the same mailbox that must not fetch everything again. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, testing#push-tests-down]
- 10. CALL: How tests get their times -- The "older than 1 week" decision and the week assignment are computations that take the current time as an argument, and unit tests pass fixed times. Prune reads the clock once per run. The black-box prune test uses entries dated years back and asserts only what that age decides (moved, and into which archive); it never computes expected values from today. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 11. CALL: Time zone for ISO weeks and age, and how zones are tested -- Compute in UTC. Unit-test week assignment with one moment east of UTC and one west of it that fall on different dates than in UTC (for example 00:30 Monday at UTC+2 and 21:00 Sunday at UTC-5). Run the whole suite twice, with the machine's zone set to UTC+2 and then UTC-5. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 12. CALL: How tests check the output is "valid Atom" -- A Go test helper checks every generated file, in unit and black-box tests alike: it must parse as XML and carry the elements RFC 4287 requires (feed and entry id, title, updated; author), and archive links must follow RFC 5005's prev-archive rules. Black-box tests also follow the chain from feed.xml to initial-archive.xml and assert that no entry is lost or duplicated. [cites: testing#push-tests-down, testing__black-box-integration#one-happy-one-unhappy]
- 13. CALL: Test data construction and assertion style -- Test data builders for Mailbox, Email and FeedEntry with realistic defaults and named modifiers. Each builder declares its edge cases: an email with no subject, a non-ASCII sender, HTML-only content, a top-level mailbox versus a deeply nested one. Feed and archive tests compare the whole parsed result to an expected value built with the same builders, with generated timestamps and ids fixed. [cites: test-data-builders#step-1, whole-object-assertion#step-1]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## A x3 r3

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Four layers. (1) Unit tests for the core logic. (2) Black-box integration tests in Playwright, against the real Go service with Fastmail stood in for. These are the spec's "E2E tests": the guidance calls a test with stubs a black-box integration test, not end-to-end. (3) Consumer-side contract tests for the parts of JMAP we use. (4) No real end-to-end layer, because the spec forbids hitting Fastmail. Record this choice in `.bjornstack/conventions.md`. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer, testing#push-tests-down]
- 2. CALL: How Fastmail is stood in for in the Playwright tests -- The tests start a local fake JMAP HTTP server for each test. It serves fixed responses for the session resource, Mailbox/get, Email/query and Email/get. The real Go service is configured with that server's session URL instead of Fastmail's, and its own state file and output directory are real. Fixtures are written by hand in the shapes RFC 8620/8621 define. If a response is ever captured from a real account, it is scrubbed of real mail before it is committed. [cites: testing__black-box-integration#real-inside-stub-outside]
- 3. ASK: Where the integration tests start refresh and prune -- How do you start refresh and prune in daily use? (a) As command-line subcommands, e.g. run by cron; tests run the command and read the files it writes. (b) As buttons or HTTP endpoints on the mailbox page; Playwright clicks them. (c) Both; tests cover the one you'll use most, and the other gets one wiring test. If you have no preference, I recommend (a): refresh and prune are scheduled jobs, and nothing on the page needs them. [cites: testing__black-box-integration#enter-through-public-interface]
- 4. CALL: The first test (walking skeleton) -- Playwright opens the mailbox page served from the fake JMAP's mailboxes. It checks that the mailboxes appear as nested <ol> lists with checkboxes, checks one nested mailbox, and saves. It then checks that the mirrored folder exists in the output directory, that initial-archive.xml holds that mailbox's unread fixture emails, and that feed.xml has no entries and a prev-archive link to initial-archive.xml. Finally it reloads the page and checks the box is still checked. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1]
- 5. CALL: The one unhappy path per feature -- Losing data is the worst outcome, so each unhappy test shows that a failure leaves existing files alone. Save: the fake JMAP errors during the first fetch, the page shows an error, and no half-written feed files remain. Refresh: the fake JMAP errors, feed.xml is byte-for-byte unchanged, and the failure is reported. Prune: feed.xml is malformed, and prune refuses with no file created or changed. [cites: testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer]
- 6. CALL: Keeping integration tests isolated -- Each Playwright test gets its own temporary output directory, its own state file, its own service process on a free port and its own fake JMAP. No test assumes another test's files or an empty shared directory, so the tests can run in parallel. [cites: testing__black-box-integration#scope-data-per-test]
- 7. CALL: How unit tests are split -- Computation is tested with real inputs and no test doubles. That covers building the mailbox tree, turning JMAP emails into Atom entries, building the feeds, finding emails new since the last check, splitting entries into kept and pruned, naming archive files, and rewiring the prev-archive chain. Coordination (save, refresh, prune) is tested with every direct collaborator replaced: the JMAP client, the file store, the state store and the clock. Each coordinator gets one success test plus one error test per collaborator. Results are compared as whole objects, and expected values come from shared test-data builders. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, whole-object-assertion#step-1]
- 8. ASK: Which week names an archive file -- When prune moves entries older than a week, which ISO week goes in the archive's name? (a) The week prune runs in, one archive per run. (b) The week each entry's date falls in, so one run can write several archives, chained oldest to newest. I recommend (b) if you might skip or repeat runs, because each archive then holds exactly one week. (a) matches the spec's singular "new archive" if you prune once a week. If (a), the integration test runs with a controlled clock. [cites: time-in-tests#fixed-times-far-from-boundaries, time-in-tests#how-tests-get-times]
- 9. CALL: How tests get times for prune and refresh -- The one-week cutoff, the ISO week and "new since last check" are tested as computations, with "now" passed in, including entries just inside and just outside the boundary. Coordinators read the clock once per run and pass the time on. Integration tests use fixture emails and feed files dated years back, so they are always pruned and the result can't depend on the day the test runs. Which entries are kept near the boundary is tested only at the unit level. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 10. CALL: Time zone for weeks and ages, and how it is tested -- The week grouping and the one-week age are worked out in UTC. Unit tests use emails timestamped in a zone east of UTC (00:30 Monday at +02:00, still Sunday in UTC) and one west of it (21:00 Sunday at −05:00, already Monday in UTC). The coordinator tests that read the clock are also run with the machine's zone set east of UTC and again west of it. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 11. CALL: Contract tests for JMAP -- Consumer-side contract tests cover only what the code uses: session discovery, Mailbox/get (id, name, parentId), Email/query filtered to unread in a mailbox with a time bound, and Email/get with the fields that feed the Atom entries. They run the real JMAP client against the same fixtures the Playwright stand-in serves, and those fixtures are checked against RFC 8620/8621. [cites: testing__contract#step-1, testing__contract#step-2]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c1 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Go package split -- Split by job, not by technical role. Packages: `mail` (Fastmail access over JMAP; turns JMAP data into its own mail.Mailbox and mail.Message; the place where recorded/fake responses plug in for tests), `subscription` (saved mailbox picks, the per-mailbox "last checked" marker, spotting a first save), `feed` (writes valid Atom files: initial-archive.xml and feed.xml, adding entries, and weekly pruning into archive-<ISO year>w<ISO week>.xml with the prev-archive links), `picker` (the nested-checkbox web page; uses mail and subscription), `gather` (coordinator for refresh and the first-save fetch: mail → feed entries → feed, then moves the marker forward in subscription), and `cmd/…` (entry point that connects the parts). No http/storage/jmap/models packages, and no separate `archive` package. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c1 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by job vs by technical role -- Split by job (domain-first). Packages: `mailbox` (all Fastmail/JMAP access; turns JMAP data into mailbox.Mailbox / mailbox.Message), `feed` (Atom entries and files, feed.xml / initial-archive.xml / archive-<ISO year>w<ISO week>.xml, prev-archive chain and the one-week cutoff), `subscription` (ticked mailboxes, first-save flag, last-checked marker), `relay` (coordinator importing the other three: first-save import, refresh, prune), and `cmd/mailfeed` (entry point, serve/refresh/prune, picker page handlers calling relay). No http/jmap/storage packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c1 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by domain or by technical role -- Split by domain: mailbox (JMAP wrapped here; mailbox.Mailbox/Message), selection (chosen mailboxes + last-checked marker, first-save detection), feed (Atom documents, initial-archive/feed.xml, ISO-week archives and prev-archive chain incl. prune), gather (coordinator for first-save backfill and refresh; the only package importing mailbox, selection and feed), picker (the mailbox-picker web page), plus cmd/ for wiring. No http/storage/jmap packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c10 r1

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Rely on Fastmail to keep each mail, or keep a copy -- Mail that is deleted, purged or read elsewhere before a run never reaches the feed, whatever we choose. Separately, rebuilding feed.xml and the archive files from the service's records only works for mail still in Fastmail. Which do you want?
 (a) Accept both. The records stay "mail <id> filed into the feed" and the service never keeps a second copy of your mail. If so, please put it in your own words, for example "I accept that mail removed from Fastmail can't be put back into rebuilt feeds", and we'll record that in the project's design notes.
 (b) Keep a copy. When a mail is added to the feed, the service also stores what the feed needs from it (subject, sender, date, body), so feeds can be rebuilt without Fastmail. It costs a second copy of your mail on disk. Mail removed before the first run is still never added.
 (c) Keep a copy only for some mailboxes. Tell us which ones. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c10 r2

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Rely on Fastmail to keep each mail, or keep our own copy -- Mail deleted, purged or read elsewhere before a run is never filed, and replaying or rebuilding feeds can only reach mail still in Fastmail; what you get in return is no mail store of our own and records that hold only ids. Which do you want? (a) Accept this. Please say so in your own words, and we will record it in the project's design notes. (b) Keep a copy: when a mail is filed, the record also stores the content the feed entry needs (subject, sender, date, body), so replay doesn't need Fastmail. Costs more disk and keeps a copy of your mail on the server. (c) Keep the whole raw message (.eml) for each filed mail. Allows any future re-render, but costs the most storage and keeps your full mail locally. Recommendation: (a). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c10 r3

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Rely on Fastmail to keep each mail, or keep a copy -- Relying on Fastmail means (1) mail that is deleted, purged or read elsewhere before a run is never filed, and (2) rebuilding the feed or archives later only reaches mail still in Fastmail. What it buys is fewer parts and no second copy of your mail on disk. Which do you want?
  (a) Accept both losses. Please say so in your own words, and that statement will be recorded in the design notes.
  (b) Keep a copy of each mail's feed content in the service's record when it is filed. Replay then no longer depends on Fastmail. Costs: more disk, and a private copy of mail held by the service. Mail read or deleted before a run is still missed.
  (c) Option (b), and also have refresh pick up all mail that arrived since the last check, read or not, instead of only unread mail. This closes both losses, but changes which mail goes into the feed. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c11 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- (a) UTC. Every instant (clock, JMAP receivedAt, dates parsed from existing feed files) is converted to UTC on entry; the ISO-week grouping converts to UTC itself; the 1-week prune cutoff is a duration, not a date; week tests use times east and west of UTC that fall on different dates, and clock-reading paths run under machine zones east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c11 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- UTC. Entries' timestamps and the current time are converted to UTC on entry, and the week-grouping/prune computation converts its own inputs to UTC before working out ISO year and week. No time-zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c11 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- UTC. Prune converts each entry's time and the current time to UTC itself, then works out ISO year and week; there is no zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c12 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time carried by each entry's <published> -- (a) Use the time the mail was sent. Convert it to UTC on entry and keep the sender's offset as a separate value beside it. Write <published> as that instant in the sender's offset (e.g. 2026-03-02T09:00:00+02:00). Archive weeks and feed.xml's week are still computed from the UTC instant. The design doc says once that <published> keeps the sender's offset from the sent time, and why. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c12 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time and offset in each entry's <published> -- (a) <published> carries the time the mail was sent, written with the sender's offset (e.g. 2026-03-02T09:00:00+02:00). The offset is stored as its own value beside the UTC instant, which is used for all week and age calculations. The design document states once that published times keep the sender's offset because the owner reads them that way in the feed reader, and that the time kept is the sent time, not the received time. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c12 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: time carried in each entry's <published> -- (a) — <published> carries the time the mail was sent, written in the sender's offset (e.g. 2026-03-02T09:00:00+02:00); the offset is kept as its own value beside the UTC instant. ISO-week archiving and feed.xml's week still use the UTC instant. The design document says once that the sent time is kept, with its offset, because the owner reads entries by the sender's clock. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c13 r1

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Time carried by each entry's <published> -- When you read an entry, do you want to see when the mail was sent on the sender's own clock (for example, that it was written at 03:00 where they were)? (a) Yes: keep the sender's offset beside the UTC instant and write <published> with it, e.g. 2026-03-02T03:00:00+09:00. The design document will record this once. (b) No: store and write every time in UTC, e.g. 2026-03-01T18:00:00Z, and drop the sender's offset. Your feed reader shows it in your own time zone. Week grouping stays in UTC under both options. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c13 r2

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time zone of each entry's <published> -- (b) Every time is stored and written in UTC (e.g. 2026-03-01T23:30:00Z); the sender's offset is dropped. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c13 r3

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time carried by each entry's <published> -- (b) Every time in UTC, sender's offset dropped. The mail's time is converted to UTC when the JMAP response is parsed and written as UTC (e.g. 2026-03-01T23:30:00Z). The design document records that <published> is the time the mail was sent. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c14 r1

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Unit tests pass "now" and fixed entry times into the prune logic as data, with no clock; the service reads the real clock once per prune run and passes it in. End-to-end tests use fixed dates years in the past (in the captured JMAP email dates or in a feed.xml the test writes before starting the service), run against the real clock, and check where entries end up and how the archive chain links. No controlled clock (b) and no "now" setting (c). [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c14 r2

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Unit tests pass "now" and entry times into the prune computation as data, with no clock; boundary cases (just under/over a week, ISO week change) live here. The prune command reads the real clock once per run and passes it in. End-to-end tests supply entries dated years back, through the mocked JMAP emails or a feed.xml built before the service starts, let the service use the real clock, and check only that the old entry moved to an archive and the prev-archive chain was updated. Age is measured from the entry's own timestamp (the email's received time). No test clock and no "now" setting in the service. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator, testing__black-box-integration#enter-through-public-interface]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c14 r3

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a) at both layers, no controlled clock and no "now" setting. Unit tests pass "now" and entry times in as data to the code that splits off entries older than a week and picks the ISO-week archive; prune reads the clock once per run, in UTC, and passes it in. The end-to-end test uses the real clock with data supplied years in the past: old `receivedAt` values in the captured JMAP responses if age is measured from the email, or a `feed.xml` the test writes before start-up if it's measured from when the entry was added. It checks that the old entry left feed.xml for an archive reachable through the prev-archive chain, not an archive name worked out from today. Boundary and "entry stays" cases stay in the unit tests. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c15 r1

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. CALL: Language of the end-to-end suite -- (a) TypeScript with @playwright/test, kept as a separate suite that drives the running Go service only through its HTTP pages and the files it writes, with Fastmail's JMAP API stood in for by a fake. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c15 r2

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: E2E suite language -- Which language should the Playwright browser suite use? (a) TypeScript with @playwright/test: the official runner with the best tooling, and it can't reach Go internals, but the project then needs Node and an npm lockfile next to Go. (b) Go with playwright-go: one toolchain and plain `go test`, but it's a community port that can lag behind Playwright, and keeping tests off internal packages depends on discipline. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c15 r3

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: E2E suite language -- Which language should the Playwright end-to-end suite be written in? (a) TypeScript with @playwright/test: the official runner, with built-in fixtures, parallelism, auto-waiting assertions and trace viewer, at the cost of adding Node/npm to a Go repo; or (b) Go with playwright-go: one toolchain and `go test`, but a community wrapper without a test runner, so fixtures, traces and isolation are hand-built. (Recommended: a.) The answer gets recorded in .bjornstack/conventions.md. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing#layer-by-what-you-verify]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c16 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work -- Start with a slice 0. It proves the new Go project builds, the binary starts and serves a page, and the Playwright end-to-end suite loads that page and passes. It includes no JMAP, mailbox, checkbox or feed work; that starts in slice 1. Record in the design that slice 0 exists because this is a new project, and that the design agent made this decision under the project's guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c16 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work -- Yes, there is a slice 0. The Go binary builds, starts and serves a placeholder page, and one Playwright end-to-end test loads that page. It does no business work: no JMAP, no mailbox list, no stand-in Fastmail responses, no feed files. Slice 1 is the first business slice. The design records this decision as made by the agent under the project's guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c16 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0. The Go binary builds, starts and serves a placeholder page, and the Playwright suite starts that binary and loads the page. It includes no JMAP client, no mocked JMAP responses, no mailbox list and no feed writing; business work starts in slice 1. Record in the design that the agent made this decision under thin-vertical-slice#needs-slice-zero. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c17 r1

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a non-zero exit (and an error shown on the page for the button) whose message names the mailbox, the JMAP call and Fastmail's response; nothing is written to the feeds for unrecorded work, and the next cron run or button press picks up where this one left off. No retry with backoff inside the run; if ever wanted, it goes in a wrapper around the JMAP client. [cites: design-for-replay#act-only-after-stored, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c17 r2

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a non-zero exit and a message naming the mailbox, the JMAP call and the status. No retry inside the run. The next cron run or button press carries on, and replay-safe progress records mean it doesn't redo finished work. [cites: design-for-replay#outside-effect-once-per-event, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c17 r3

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a non-zero exit and an error naming what failed (operation, mailbox, status); the next cron run or button press carries on. No retry loop inside the run. [cites: design-for-replay#outside-effect-once-per-event, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c18 r1

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state dir, listen address -- The token is read only from the FASTMAIL_TOKEN environment variable, with no flag, and a missing or empty value stops startup. The state lives in --state-dir, which defaults to the user's state folder ($XDG_STATE_HOME/<app> or the OS equivalent) and must sit outside --output-dir, which is required; at startup the service refuses to run if the state dir is the output dir or inside it. The picker page listens on 127.0.0.1 by default, and --listen lets the owner choose another address on purpose. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors, scrub-on-entry#step-3, scrub-on-entry#step-4]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c18 r2

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token, state directory, listen address -- Token from the FASTMAIL_TOKEN environment variable only (no flag); the service refuses to start if it is missing or empty. The state directory defaults to a per-user state directory and can be overridden with -state-dir; it must be outside the output directory, and the service refuses to start, naming both paths, if it is the output directory or inside it. The page listens on 127.0.0.1 by default, and a -listen flag can change that. [cites: scrub-on-entry#step-1, scrub-on-entry#step-3, scrub-on-entry#step-4, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c18 r3

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state directory, listen address -- The Fastmail token comes only from an environment variable (no flag); if it's missing, the service stops at startup with an error naming the variable. The state directory defaults to a per-user location (Go's user-config directory plus an app subfolder), --state-dir overrides it, and it must be outside the published output directory: the service refuses to start if it is the output directory or inside it. The mailbox-picker page listens on 127.0.0.1 by default, and --listen can change that. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c2 r1

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Which noun names each part -- The Fastmail part is `mail` and the feed/archive builder is `feed`; both are settled by the guidance. For the coordinating part, which name matches how you think about the service? (a) `publishing`: the service publishes your chosen mailboxes as feeds (recommended); (b) `subscription`: the saved set of chosen mailboxes is the central idea; (c) `publication`: each published feed and its archive chain is the central thing. [cites: domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#identify-domains]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c2 r2

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Which noun names each part -- Which names should the three parts have? (a) mailbox / subscription / feed, which I recommend: the Fastmail part is named for the mailboxes you pick, and the coordinator for a ticked mailbox becoming a subscription that refresh and prune run against; (b) mail / subscription / feed: the Fastmail part is named for the emails themselves (mail.Message); (c) mailbox / publication / feed: the coordinator is named for its output, feed files on disk for a webserver; (d) your own nouns. Any choice must be a business noun, not a technical or vendor name like jmap, fastmail, sync or coordinator. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c2 r3

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- Fastmail part is `mail`; coordinating part is `publication`; feed and archive building part is `feed`. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c3 r1

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part turns JMAP data into its own message type; the feed part owns the entry type (e.g. feed.Entry) and checks Atom's rules for it; the coordinating part converts one to the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c3 r2

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part turns JMAP data into its own message type (e.g. fastmail.Message), the feed part defines its own entry type (e.g. feed.Entry) and enforces Atom's rules on it, and the coordinating part converts one into the other. [cites: domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c3 r3

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part has a message type translated from JMAP; the feed part owns the entry type and its Atom rules. The coordinating part converts a Fastmail message into a feed entry. There is no shared package, and the Fastmail and feed parts never import each other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c4 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email; not mail.Mailbox or mail.Mail. [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c4 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: exported names inside mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email (not mail.Mailbox, not mail.Mail). [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c4 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email (not mail.Mailbox or mail.Mail). [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c5 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where entry-building, age selection, archive picking and chain linking live -- (a) Put all four in code that neither calls Fastmail nor touches files. These functions take the emails or entries, the existing chain state and "now" as arguments, and return entries, the entries to move, the target archive name and the updated prev-archive links. The code that calls Fastmail and writes files only fetches, reads the clock once per run, calls these functions and writes what they return. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c5 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Put entry building, picking entries older than a week, choosing each entry's ISO-week archive and linking the archive files in code that neither calls Fastmail nor touches files. It takes emails, existing feed contents and "now" as inputs and returns the new feed and archive contents. The code that calls Fastmail and writes the files only fetches, reads the clock once per run, calls that logic and writes the result. [cites: testing__unit#step-1, testing__unit#step-3, time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c5 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Building entries from unread emails, picking entries older than a week, choosing each entry's archive week file, and linking the archive chain (prev-archive pointers) all go in code that neither calls Fastmail nor touches files. They take emails, existing feed contents and "now" as data and return the new feed and archive contents. The code that calls Fastmail and writes the files reads the clock once per run, passes that time in, and only moves data between Fastmail, these steps and the filesystem. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c6 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner of each piece of shared data -- `feed` owns feed.xml and the archive files and offers "append entries" and "prune as of time T"; refresh and prune reach the files only through those, via `publishing`. `mail` owns the Fastmail read mark and offers mark read/unread by its own message IDs; `publishing` decides when to call it. `publishing` owns the log of emails marked read: it drops already-logged emails before calling `feed`, writes the log entry after the feed write and before marking read, and replays the log through `mail` to undo. `publishing` also owns the saved mailbox choices: the picker page saves through it, it spots newly selected mailboxes on save to start the first full fetch, and refresh reads them. No part reads or writes another part's files or Fastmail state directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c6 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes the feed files, mailbox choices, read marks and the marked-read log -- `feed` alone reads and writes feed.xml and the archive files, through operations like "append entries" and "prune as of a time"; refresh and prune both go through `publishing` calling those. `mail` alone touches Fastmail's read mark, through "mark read" and "mark unread" by its own email IDs; `publishing` decides when. `publishing` owns an append-only event log that holds the saved mailbox choices ("mailbox selected/deselected") and the per-email record ("added to feed", "marked read", "marked unread"). The picker page saves choices through `publishing`. Each event is stored before the feed write or Fastmail call it leads to; revert adds an event rather than editing one; the duplicate check reads "added to feed" from this log. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c6 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner of feed files, mailbox choices, read marks and the marked-read log -- `feed` owns feed.xml and the archive files and offers append and prune operations; refresh and prune in `publishing` call them and never write the files directly. `mail` owns the Fastmail read mark and offers mark-read and mark-unread by email ID; only `publishing` calls them. `publishing` owns the marked-read log: it checks the log before handing emails to `feed` so nothing is published twice, and uses it to undo a run by asking `mail` to mark those emails unread. `publishing` also owns the saved mailbox choices, which the picker page writes through it and which runs read; `mail` only supplies the mailbox list. No part reads or writes another part's data directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c7 r1

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read per new mail -- (a) Store the decision record ("mail X accepted for feed F") first. The feed write then runs from that stored record (feed files are output that can be rebuilt from the records), and marking the mail read on Fastmail runs after it, storing its own "marked read" record and skipping mail already marked. Option (b) is rejected. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c7 r2

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read -- (a) First store a record of the decision (e.g. "mail <id> from mailbox <m> added to feed"). Then write the feed file and log that it was written. Then mark the mail read on Fastmail and log that too. Each step runs once per stored record and skips work it has already logged. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c7 r3

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of handling a new mail in one run -- (a) Store the decision as an event first (synced to disk), then write the feed file from it, then mark the mail read on Fastmail. The feed-writing and mark-read steps each record what they did and skip mails already recorded. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c8 r1

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Nothing changes in Fastmail. The service stores its own record of each mail it files, keyed by the mail's id, before writing the feed, and every later run skips any id already in that record. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, design-for-replay#outside-effect-once-per-event, design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c8 r2

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Fastmail is left unchanged; the service keeps its own stored record (an append-only log) of each filed mail's JMAP id per mailbox, and that record alone decides whether a mail has been handled. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c8 r3

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Fastmail is left untouched; the service keeps its own record of the mail ids it has filed (per mailbox) and skips any id already in that record on later runs. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c9 r1

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What the stored decision records hold -- (b) Each record holds only what was decided and the mail's id (e.g. "mail 123 filed into the feed"), with no copy of the mail's content. Each record is saved to disk before the mail is marked read in Fastmail. [cites: design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c9 r2

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What the stored decision records hold -- (b) Each record holds only the decision and the mail's Fastmail id (and the mailbox or feed file involved), e.g. "mail 123 filed into feed.xml". No copy of the mail's content. Each record is saved before the mail is marked read. [cites: design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W c9 r3

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What the stored decision records hold -- (b) Each stored record holds only what was decided and the mail's id (e.g. "mail 123 filed into the feed"), with no copy of the mail's content. The record is saved before the mail is marked read in Fastmail. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k1 r1

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) Store one event per row, such as "stock counted", keyed by an identifier for the row that stays stable, before the total changes. The store refuses a second event with the same key, and a projector keeps the page's total from the stored events. Don't track the last file position read, and don't move the supplier's files. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k1 r2

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) For each new row, store a "stock row counted" event holding the row's key and count, written in one append before anything acts on it. The store refuses a key it already has. A projector builds the page's stock total from the events and keeps a checkpoint. Don't track file positions or move the supplier's files. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, boundary-communication#single-owner, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k1 r3

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) For each new row, store a "stock counted" event keyed by the row's identity (the supplier's row ID, or file name plus line number if files are only appended to). The store refuses a second event for the same key. The page's total is built only by a projector that applies those events. Do not track file positions and do not move the supplier's files. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k2 r1

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Page content while helpdesk is down -- When the helpdesk API can't be reached, what should the support page show? (a) An error saying the helpdesk is down, with no list. Nobody acts on old data, but the team can't see tickets for those few minutes. (b) The last list fetched, with a clear notice that the helpdesk is down and when the list was fetched. The team keeps working, but tickets opened or closed during the outage won't be correct. Option (c), an empty list, is left out because it falsely says there are no open tickets. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k2 r2

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: What the page shows while the helpdesk is down -- While the helpdesk is down, should the page (a) show only an error saying the helpdesk is unreachable, with no list, or (b) show the last list fetched under a banner saying the helpdesk is unreachable and when the list was fetched? Option (c), an empty list, is ruled out because it looks like "no open tickets." [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W k2 r3

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Page content while helpdesk is down -- When the helpdesk API can't be reached, what should the support page show? (a) Only an error saying the helpdesk is down, with no tickets listed. (b) The last list fetched, with a clear warning that the helpdesk is unreachable and the time of that fetch. Is a list a few minutes old safe for your team to work from? (c) An empty list: not recommended, because it looks the same as "no open tickets" and hides the outage. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x1 r1

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth for selections, entries and archives -- Keep an append-only event log as one JSON Lines file in a state directory. Each line is one write and is synced to disk before anything acts on it, and a cut-off last line is ignored. Events are named as past facts: MailboxSelected, MailboxDeselected, MailboxSeeded{entries}, EntryAdded{mailbox, email id, receivedAt, addedAt, content}, EntriesArchived{entry ids, archive name}. Pages, feed.xml, initial-archive.xml and archive-*.xml are all rebuilt from the log and are never the record. Seeding, refresh and prune each first work out the events from the current state plus their input, store them, and only then touch files. Each step skips work the log already records as done (a mailbox already seeded, an email id already added, entries already archived), so running anything twice changes nothing. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 2. CALL: What the events keep from Fastmail -- Each EntryAdded and MailboxSeeded event stores everything the feed needs: the email id, the mailbox id, receivedAt, the time it was added, subject, sender, the HTML body (or plain text if there is no HTML), and the Fastmail link. Rebuilding the feed files never needs Fastmail again. [cites: design-for-replay#act-only-after-stored]
- 3. CALL: One owner for the log and output directory across cron runs and the running service -- One package owns the event log and the output directory and offers seed, refresh, prune and rebuild through its exported functions. The cron subcommands and the web buttons both call those functions; neither writes files directly. Because a cron run can overlap a button click in another process, every operation holds an exclusive lock file in the state directory while it reads the log, appends to it and writes files. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 4. CALL: Package layout and the JMAP boundary -- `fastmail`: talks JMAP and turns its responses into domain types (Mailbox, Message). No JMAP type is visible outside it, and it handles cannotCalculateChanges internally. `feed`: pure computation — Atom documents, archive naming, the prev-archive chain, choosing what to prune. `ledger`: the event log, the lock and rebuilding state from the log. `picker`: the mailbox-picker page and the refresh/prune buttons. A top-level coordinating package wires these together and is the only one that imports more than one of them. `cmd/` holds the binary with `serve`, `refresh` and `prune` subcommands. No utils/models/types packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, failure-identity#step-3]
- 5. CALL: How refresh finds new mail without gaps or repeats -- For each selected mailbox, store the JMAP query state in the log. Refresh asks Email/queryChanges what was added since then. If the server can't calculate changes, refresh runs the full mailbox query instead. In both cases it drops email ids the log already has for that mailbox, so the (mailbox, email id) pair is the guard against duplicates. A mail moved into a folder late, with an old receivedAt, is still picked up. [cites: design-for-replay#outside-effect-once-per-event]
- 6. ASK: Fastmail responses with some invalid emails in a batch -- Some emails the service needs to act on can't be read properly, for example one has no id or its receivedAt won't parse. When that happens during a seed or a refresh, should the service:
(a) Reject the whole batch: store nothing, report every bad email with its fields, and leave the cursor where it was. Every later cron run fails the same way until the cause is fixed, and no mail is skipped.
(b) Store the valid emails and report the bad ones, keeping the bad ones' ids so every refresh retries them. Mail keeps flowing, but a bad email could stay out of the feed for a long time.
I lean to (a), because a mail landing in no file is the failure you named. [cites: scrub-on-entry#step-3, scrub-on-entry#step-4]
- 7. ASK: What unticking a mailbox does -- When you untick a mailbox and save, should the service:
(a) Store MailboxDeselected, stop refreshing that mailbox, and leave its folder and files as they are. If you tick it again, it is not seeded again; refresh picks up only mail added after the re-tick. Unread mail from the gap is not caught up.
(b) As (a), but when you tick it again, the mail that arrived while it was unticked is caught up.
(c) Also delete the mailbox's output folder; ticking it again starts over with a new seed.
I lean to (a), since you named a second save re-seeding a mailbox as a failure to avoid. [cites: design-for-replay#events-unedited-tombstone-removal]
- 8. CALL: How feed files are written and how the archive chain grows -- Feed files are regenerated in full from state. Every timestamp in them comes from events, never from "now", so rebuilding gives byte-identical files. Each file is written to a temp file and renamed into place. New archives are written before feed.xml, so feed.xml never points to a file that doesn't exist yet. Prune moves entries added at least 7×24h before "now". Each entry goes into the archive for the ISO week of its receivedAt:
- If that archive already exists, the entry is added to it and the chain is unchanged.
- New archives from one prune are created oldest week first. Each new archive points to feed.xml's current prev-archive, and feed.xml then points to the newest one. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]
- 9. CALL: Time zone for ISO archive weeks and Atom timestamps -- Convert every instant to UTC where it enters the code: Fastmail's receivedAt, times read back from the log, and the clock. Archive weeks are computed inside the `feed` computation as UTC ISO weeks. Atom files contain UTC RFC 3339 times. The design document records that entries keep receivedAt (when the server got the mail), not the sender's Date header. The week computations get tests on both sides of UTC, and the clock-reading paths are run with the machine set east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#local-time-only-for-people, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 10. CALL: Clock and fake-Fastmail seams for tests -- Each command and each request reads the clock once, in the coordinating code. That time is passed as an argument to the `feed` computations, which get unit tests with fixed times. The program is built from a function that takes the clock and the JMAP session URL as collaborators. The Go end-to-end tests build it in-process against a fake JMAP server (`httptest`) serving captured Fastmail responses, with a clock the test moves forward to cover "refresh, then prune a week later". Each test gets its own state and output directories. The shipped binary has no "now" override. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#controlled-clock-as-collaborator, testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x1 r2

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth for all state -- An append-only JSON Lines event log in a state directory, separate from the output directory. Events are past-tense facts: MailboxSelected, MailboxDeselected, MailboxSeeded, EmailCaptured, EntryAddedToFeed, EntriesArchived, plus a tombstone event that exists from the start. Each line is one write, synced to disk before anything acts on it. A cut-off last line is ignored on reading. Events are never edited. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, compute-or-coordinate#logic-apart-from-collaborators]
- 2. CALL: What an EmailCaptured event keeps from Fastmail -- The event keeps everything an Atom entry needs: email id, thread id, mailbox id, subject, sender, receivedAt (UTC), the HTML body (or the plain-text body when there is no HTML), and what is needed to build the Fastmail link. It does not keep attachments or the raw message. [cites: design-for-replay#events-unedited-tombstone-removal]
- 3. CALL: How feed files get written -- A projector rebuilds each mailbox's feed.xml, initial-archive.xml and archive-YYYYwWW.xml from the events. It writes to a temp file and renames, and skips the write when the bytes are identical. Every timestamp in the XML (including <updated>) comes from events, never from the clock, so replaying the log gives byte-identical files. Refresh, prune and save only add events; they never write XML directly. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, compute-or-coordinate#logic-apart-from-collaborators]
- 4. CALL: Who owns the log and files when cron and buttons both run -- One package owns the event log and the output directory. The CLI subcommands and the HTTP handlers both go through its exported operations (Save selection, Refresh, Prune) and never touch the files directly. Each operation holds an exclusive OS file lock on the log for its whole run, so a cron run and a button press take turns: the second waits for the first to finish. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 5. CALL: Package layout -- Packages named for what they own:
- `fastmail`: the JMAP client; translates JMAP into domain types.
- `mailbox`: the mailbox tree and the selection.
- `feed`: Atom entries, rendering, ISO-week filing and the archive chain; pure computation.
- `journal`: the event log, its lock and the projector checkpoint.
- A coordinating layer (the CLI commands and the web handlers) that imports these.
Sibling domain packages don't import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, compute-or-coordinate#logic-apart-from-collaborators]
- 6. CALL: Checking JMAP data on entry -- `fastmail` checks each acted-on field before building a domain object: non-empty id, receivedAt present and parseable, at least one body part, mailbox id present, a well-formed mailbox parent tree. Fields that aren't acted on are dropped. A transport or auth failure stops the run at once and is reported alone, not as a per-email problem. [cites: scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6]
- 7. ASK: When one email in a refresh or seed fails its checks -- If one fetched email fails its checks, should (a) the whole run be rejected, with nothing captured until it's fixed (one bad email blocks that mailbox for good), or (b) the valid emails be captured, the bad ones reported by id with each problem, and the bad ones tried again on every later refresh because they were never captured? I recommend (b). Your answer goes in the design document. [cites: scrub-on-entry#step-4]
- 8. CALL: How refresh finds new mail -- For each selected, seeded mailbox, refresh runs an id-only Email/query for that mailbox (filter per choice 9). It compares the ids with those already captured in the log and fetches only the difference. It does not rely on a "received after last check" cutoff or on an Email/changes state token. [cites: design-for-replay#outside-effect-once-per-event, scrub-on-entry#step-4]
- 9. ASK: Which mail refresh takes in -- Should refresh capture (a) only emails that are still unread when refresh runs, like the first-save seed (mail you open in Fastmail before the next refresh never reaches the feed), or (b) every email that newly appears in a selected mailbox, read or not? I recommend (b), because the feed is meant to replace the inbox. [cites: none]
- 10. ASK: The link to the original email in Fastmail -- Please paste an example of the URL in your browser's address bar when you have an email open in the Fastmail web app (any ids in it are fine). Also tell me whether that link still works after the email is moved to another mailbox. From this I'll build the template and decide which ids the EmailCaptured event must keep. [cites: none]
- 11. CALL: Time handling for adding to feed.xml, pruning and week filing -- Every instant is converted to UTC when it comes in (JMAP receivedAt, the clock). Each operation reads the clock once in the coordinator and passes "now" to the pure feed functions. EntryAddedToFeed records when the entry was added. Prune moves out entries added ≥ 7 days before "now" and records EntriesArchived with each entry's ISO week, taken from its receivedAt in UTC. Replay never reads the clock. Tests use times on both sides of UTC near week boundaries, and run under machine zones east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones, time-in-tests#clock-in-coordination-only]
- 12. CALL: Filing a pruned entry whose received week already has an archive -- If archive-YYYYwWW.xml already exists for an entry's received week, the entry is added to that file and the chain doesn't change. Otherwise a new archive is created and linked at the head of the chain exactly as the spec says (its prev-archive is feed.xml's old prev-archive, and feed.xml then points to it). Seeded mail stays in initial-archive.xml. [cites: design-for-replay#outside-effect-once-per-event]
- 13. CALL: Output folder paths, reselection and deselection -- A mailbox's output path is fixed from its Fastmail path when MailboxSeeded is stored, and stays the same if the mailbox is later renamed. Seeding happens once per mailbox, guarded by that event, so deselecting and reselecting never seeds again. Deselecting stops refreshes and leaves existing files in place. [cites: design-for-replay#outside-effect-once-per-event]
- 14. CALL: Configuration and reaching JMAP -- The API token comes from an environment variable. The JMAP session URL (Fastmail's by default), state directory, output directory and listen address are flags. The session URL is ordinary configuration, which is also how the end-to-end tests point the app at their fake server. The shipped program has no test-only settings. [cites: testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator]
- 15. CALL: End-to-end test harness -- Go tests using playwright-go. Each test builds the app in-process with its own temp state and output directories, a controlled clock passed in as a collaborator, and an httptest fake JMAP server serving hand-made fixtures shaped like real Fastmail responses (no real mail in the repo). The tests drive the picker page and buttons, run the subcommands, and assert on the XML files. Cases: the save/seed/refresh happy path; the prune chain across a week, by moving the clock forward; and as the unhappy path, a repeated save, refresh and prune changing no file. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, testing__black-box-integration#one-happy-one-unhappy, time-in-tests#how-tests-get-times, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x1 r3

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth for state -- An append-only event log (JSON Lines, one line per write, synced before anything acts on it, a cut-off last line ignored). Events: mailbox selected, mailbox deselected, mailbox seeded (with its entries), entry added to feed (email ID, added-at time and entry content), entries archived (to which archive file). A projector derives the current state (selections, what each feed and archive holds) from the log and records how far it got. No state file is edited in place. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal]
- 2. CALL: Where the event log and lock live -- In a separate data directory set by a flag, never inside the output directory. The output directory holds only the Atom files and their folders. [cites: none]
- 3. CALL: Single owner of the log and feed files across the service and the subcommands -- One package owns the event log and the output files, and both the web buttons and the cron subcommands call its exported operations (select/save, refresh, prune). Nothing else writes either. Across processes, that package holds an exclusive file lock in the data directory for each operation, so cron and a button press can't interleave. The subcommands don't need the server to be running. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 4. CALL: Package layout -- Packages named for what they do:
- `fastmail`: the JMAP client. It turns JMAP types into domain types, and no JMAP type leaves it.
- `feed`: pure computation. Builds Atom documents and entries, decides what goes into which archive and maintains the prev-archive chain.
- `ledger`: owns the event log, the projector, the lock and file writing.
- `picker`: the web pages and buttons.
- `cmd/<binary>`: the subcommands.
A coordinating layer (the ledger's operations) calls `fastmail` and `feed`. Sibling domain packages don't import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#type-where-invariants-enforced]
- 5. CALL: Validating JMAP responses on entry -- Check, inside `fastmail`, every field the program acts on:
- Mailbox: ID, name, parentId. Each parent must exist and the tree must have no cycles. The name must make a safe path segment: no "/", no "..", not empty.
- Email: ID, mailboxIds, receivedAt (parseable, with an offset), keywords ($seen), subject, from, and the HTML or plain-text body (at least one must be present).
Every violation is reported with the email or mailbox ID and the field. All other fields are dropped. Domain code gets already-checked objects and never re-checks them. [cites: scrub-on-entry#step-1, scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6]
- 6. ASK: Refresh when some emails in a batch are invalid -- When a refresh (or a first seed) of a mailbox gets 50 emails and 1 fails validation (for example, no body at all, or an unparseable receivedAt), what should happen?
(a) Reject the whole batch for that mailbox: nothing is added, the command fails loudly, and every later refresh fails the same way until the bad mail is fixed or moved. Nothing lands out of order, but one bad mail blocks that mailbox.
(b) Add the 49 valid emails, report the bad one by ID with its problems, and exit non-zero so cron notices. The bad one isn't recorded, so each refresh tries it again and reports it until it passes.
I recommend (b): it keeps your feed flowing, and a mail is never silently dropped because it is reported on every run. [cites: scrub-on-entry#step-4]
- 7. CALL: How refresh detects new emails -- Each refresh asks every selected mailbox for its emails with the same filter as the seed (see choice 8). It adds only those whose email ID has no "entry added" or "seeded" event for that mailbox. JMAP state strings and receivedAt cut-offs are not used.
- A mail moved in later, even with an old receivedAt, is still caught.
- A repeated or crashed refresh adds nothing twice.
- Saving the selection again never re-seeds a mailbox that already has a "mailbox seeded" event, even after unchecking it and checking it again. [cites: design-for-replay#outside-effect-once-per-event]
- 8. ASK: Whether refresh includes new mail you've already read -- The spec seeds with unread mail but says refresh finds "new emails since last check". If a mail arrives and you read it in Fastmail before the next refresh, should it go into the feed?
(a) No: refresh uses the same unread-only filter as the seed. Mail you've already read never reaches the feed.
(b) Yes: refresh adds every mail that arrived in the mailbox since the mailbox was seeded, read or not. Your feed holds everything new.
I recommend (a): it matches "unread mail becomes a feed" and needs only one filter. [cites: none]
- 9. CALL: Atom entry identity -- Each entry's atom:id is a fixed URN built from the Fastmail account ID and the JMAP email ID. It stays the same when the entry moves from feed.xml to an archive and when files are rebuilt. The entry's link points to the message in Fastmail (per your earlier answer). Content is the HTML body, falling back to plain text. [cites: none]
- 10. CALL: Time zone for weeks and timestamps -- All weeks and timestamps use UTC:
- Every time is converted to UTC where it enters: JMAP receivedAt, the clock reading used for added-at, and times read back from the log.
- receivedAt is the source's own time, used to pick the archive. added-at is when the entry entered feed.xml, used for the one-week cut-off.
- The ISO year and week for archive-<year>w<week>.xml are computed in UTC.
- Atom timestamps are written in RFC 3339 with an offset.
- The one-week age is compared as two UTC instants.
- Tests cover moments east and west of UTC, and the suite runs with the machine's zone set to each side. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#local-time-only-for-people, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 11. CALL: Pruning into a week whose archive already exists, and chain order -- Prune moves every entry with added-at older than 7 days. Each entry goes to the archive for the UTC ISO week of its receivedAt.
- If that week's archive exists, the entry is added to it and the chain doesn't change.
- If not, a new archive is created. Its prev-archive is feed.xml's current prev-archive, and feed.xml's prev-archive then points to the new archive.
- The chain is in the order archives were created, so feed.xml always points to the newest one.
- The move is recorded as one "entries archived" event, written once, so a half-done prune can't leave an entry in no file or in two.
- Seeded mail goes to initial-archive.xml whatever its week. [cites: design-for-replay#act-only-after-stored]
- 12. CALL: Output folder paths and mailbox renames; writing files -- A mailbox's output path comes from its checked, nested names at the moment it is seeded, and is stored in the "mailbox seeded" event. Renaming or moving the mailbox in Fastmail doesn't move its folder, so feed URLs stay stable. A deselected mailbox stops being refreshed and its files stay in place. Every Atom file is written to a temporary file and renamed into place, so a reader or upload never sees half a file. [cites: design-for-replay#act-only-after-stored, scrub-on-entry#step-3]
- 13. CALL: Failure identities -- Start with no comparable failure identities. The CLI and the button handlers report and stop. Messages name what failed and the values involved, such as the mailbox ID and path, email ID and field, or the file path. `fastmail` never passes JMAP or HTTP error types upward. Tests check the facts in a message, not its wording. An identity is added only when a caller handles one failure differently from the others. [cites: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5, failure-identity#step-6]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x2 r1

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. ASK: How refresh, prune and revert are started -- How do you want refresh, prune and revert to be started? (a) Buttons on the mailbox-picker page. Playwright can drive them, and you'd trigger them yourself or with a cron job calling the page. (b) Commands of the same Go binary, run by your own cron job, with the web page used only for picking mailboxes. (c) A timer inside the service that runs them on a schedule. Recommendation: (a) plus (b), the same operations behind both. Then Playwright tests the whole flow through the browser, and cron can still call the commands. [cites: thin-vertical-slice#needs-slice-zero, testing__black-box-integration#enter-through-public-interface]
- 2. CALL: Package names and import direction -- Three packages named for what they do. `mailbox` talks to Fastmail. It wraps JMAP, and no JMAP type appears in its exported signatures; it exports things like `mailbox.Folder` and `mailbox.Message`. `feed` handles Atom files and the archive chain: `feed.Entry`, `feed.Archive`. A coordinating package, `digest`, imports both and is the only place that connects them. `mailbox` and `feed` never import each other. The HTTP page and the commands are thin entry points that sit on top of `digest`. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 3. CALL: Who owns each piece of shared data -- - Fastmail's read/unread flag belongs to `mailbox`, which exposes MarkRead and MarkUnread.
- The feed files and the question "is this email already in the feed chain?" belong to `feed`. Feed entry ids come from the email id. `feed` ignores entries it already holds when appending, searching feed.xml and every archive. How it searches is up to `feed`; it may keep an index of its own.
- The log of what we marked read belongs to `digest`. So do the selected mailboxes and the "first save done" record for each mailbox.
- The duplicate check lives in `feed`, not in the mark-read log. A revert and reprocess then adds back only entries that are really missing from the files, and never duplicates ones that are there. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 4. CALL: Order of writing the feed and marking read -- Each email goes through three steps in this order. First it is written into the feed files, which are replaced atomically. Then it is recorded in the mark-read log as "about to mark". Last it is marked read on Fastmail, and the log entry is confirmed. If a run fails partway, emails stay unread and the next run picks them up again. The duplicate check in `feed` stops them being added twice. An email is never marked read without being in the feed. [cites: boundary-communication#single-owner]
- 5. ASK: Which mail refresh picks up -- Refresh can't see mail you read in another email client before it runs. Which mail should it take? (a) Only mail that is still unread and not already in the feed. Mail you read elsewhere first never reaches the feed. (b) All mail that arrived since the last refresh, read or not, and it marks all of it read. Recommendation: (a). It matches your rule that read means handled, and it needs no record of when the last check ran. [cites: none]
- 6. ASK: How revert is started and what it covers -- What should one revert undo? (a) The most recent run. (b) Every run since a time you give. (c) Specific emails you name. In every case revert marks those emails unread on Fastmail and removes them from the log. The next refresh then reprocesses them, and only emails missing from the feed files are added back. Recommendation: (b), which also covers (a). [cites: none]
- 7. CALL: Where state is kept -- Selections, the per-mailbox "first save done" record and the mark-read log go in JSON files in a state directory. That directory is set in config and is separate from the output directory. Files are written to a temporary file and renamed into place. The Fastmail API token comes from the environment and is never written to output. There is no database. [cites: boundary-communication#remove-back-doors]
- 8. CALL: Mailbox identity and folder paths -- State is keyed by the JMAP mailbox id, not its name. Each mailbox's output folder path is built from its parent names at first save, with unsafe characters replaced, and then stays fixed. Renaming a mailbox in Fastmail does not move its feed. A parent that wasn't selected still gets a plain folder so the tree mirrors Fastmail. [cites: none]
- 9. CALL: Unticking and re-ticking a mailbox -- Unticking stops refreshing that mailbox and leaves its files in place. Ticking it again resumes appending to its existing feed.xml. No new initial-archive is made, because the spec ties that to the first save only. [cites: none]
- 10. CALL: Which JMAP fields are checked on arrival -- - `mailbox` checks only the fields the code uses, and every check happens as the data arrives:
  - Mailbox: id, name, parentId.
  - Email: id, mailboxIds, sentAt (time plus offset) and receivedAt, subject, from, and the body parts used (HTML, else plain text). Mail with no subject or no sender is allowed.
- Each bad record is reported with every problem it has, up to 20 records.
- A connection or authentication failure stops the run at once and is reported on its own, not as bad records.
- All other fields are dropped. [cites: scrub-on-entry#step-1, scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6]
- 11. ASK: What happens to a batch containing invalid emails -- If one email in a refresh fails these checks, what should happen? (a) The whole refresh is rejected. Nothing is written, nothing is marked read, and the bad emails are reported. (b) The valid emails are saved and marked read. Bad ones stay unread and are reported by subject and sender. Recommendation: (b). Otherwise one strange email blocks the mailbox until it's dealt with. The answer goes in the design document. [cites: scrub-on-entry#step-4]
- 12. CALL: Feed entry id and content -- The entry id is a fixed URN built from the account id and the JMAP email id. That is the key the duplicate check in choice 3 uses. Content is the HTML body as `type="html"`, or the plain-text body as `type="text"` if there is no HTML. The title is the subject and the author is the From address. [cites: boundary-communication#single-owner]
- 13. CALL: Which time an entry keeps, and its timezone -- Each entry keeps the email's own sent time (JMAP sentAt). It is converted to UTC as it arrives, and the sender's UTC offset is kept beside it as a separate value. Atom `published` and `updated` are written as that instant in the kept offset, for example `…T09:00:00+02:00`. receivedAt is used only as a fallback when sentAt is missing, and then the offset is +00:00. The design document records this once, giving the owner's "the timezone from the email is important for display" as the reason. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 14. ASK: What decides an entry's age for prune -- When prune decides an item is "older than 1 week", which time should count? (a) When the item was added to the feed. An old email that arrives late still spends a week in feed.xml, and a finished week's archive never changes afterwards. (b) The email's sent time. A late email could go straight into an archive the feed reader has already fetched, and so be missed. Recommendation: (a). Choice 13's time is still the one shown to readers. [cites: none]
- 15. ASK: Which items feed.xml holds after prune -- The spec says both "older than 1 week" and "feed.xml always points to the current week". Which should prune follow? (a) feed.xml holds only the current ISO week. Prune moves everything from earlier weeks into one archive per ISO week, oldest first, each archive's prev-archive pointing back in order. (b) feed.xml holds the last 7 days rolling. Each prune writes one archive named after the week prune ran in. Then two runs in the same week clash on the file name. Recommendation: (a). [cites: none]
- 16. CALL: Which zone defines a week -- ISO year and week for prune and archive names are worked out in UTC. Every instant is converted to UTC inside the week function before grouping. Tests use an entry at 00:30 on a Monday at UTC+2 and one at 21:00 on a Sunday at UTC-5. The whole suite also runs with the machine's zone set to UTC+2 and to UTC-5. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 17. CALL: Where the current time is read -- `digest` reads the clock once per refresh or prune and passes that instant to `feed`. `feed` never reads the clock. Prune's decision is unit-tested with fixed times passed in. Playwright tests use entries dated years in the past, read the real clock, and have no override for the current time. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 18. CALL: Failures that callers can tell apart -- No failures get identities at first; each one is a plain message naming the mailbox, email or file and the values involved. The exception is the rejection from choice 11, which carries a structured list of the problems if the owner picks (b). `mailbox` turns JMAP and HTTP errors into its own messages, and each layer above adds what it was doing. Tests check facts in the messages, never their wording. [cites: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5, failure-identity#step-6]
- 19. CALL: Test layers and the stand-in for Fastmail -- - The Playwright tests are black-box integration tests. They run the real binary, with real files in a temporary output directory and state directory per test.
- Fastmail is replaced by a local JMAP server that serves captured responses. The service finds it through its normal JMAP session URL setting.
- Each feature gets one happy and one unhappy path. Refresh's unhappy path is a failed mark-read leaving no duplicate on the next run.
- Unit tests cover feed building, the archive chain and the week logic.
- Consumer-side contract tests are adopted for the JMAP calls we actually use: Mailbox/get, Email/query, Email/get and Email/set for the seen flag. They are checked against the captured responses and RFC 8620/8621.
- The design document records these layer choices. [cites: testing#start-from-walking-skeleton, testing#push-tests-down, testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, testing__black-box-integration#one-happy-one-unhappy, testing__contract#step-1, testing__contract#step-2]
- 20. CALL: One shared test suite for the mail interface -- `digest` sees mail through an interface: list folders, query unread, get messages, mark read and mark unread. A shared compliance suite for it lives beside the interface. Two things must pass it: the in-memory fake (which keeps state) used in `digest`'s unit tests, and the real JMAP client running against the captured-response server. [cites: compliance-test-suites#step-1, compliance-test-suites#step-2, compliance-test-suites#step-3, compliance-test-suites#step-5]
- 21. CALL: How the work is cut into slices -- Recorded in the design document as decided by the agent.
- Slice 0, groundwork: the new Go service builds, runs and serves a page in Playwright against the captured-response server, doing no real work yet.
- Slice 1, vertical: the picker with nested checkboxes, save, first save producing the folders, initial-archive.xml and an empty feed.xml, with emails marked read and logged.
- Slice 2, vertical: refresh.
- Slice 3, vertical: prune.
- Slice 4, vertical: revert. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x2 r2

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Package split and names -- Three packages, as agreed. `fastmail` handles mailboxes, unread queries and marking read or unread. It wraps the JMAP client, and its functions take and return only its own types (`fastmail.Mailbox`, `fastmail.Message`). `feed` builds Atom files and manages the archive chain (`feed.Entry`, `feed.Archive`). `mirror` is the coordinating package: it holds the mailbox selection, the event log, and the refresh, prune and revert runs, and it turns a `fastmail.Message` into a `feed.Entry`. `fastmail` and `feed` never import each other. The mailbox-picker page and the commands sit outside these and call `mirror`. There are no `models` or `utils` packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#type-where-invariants-enforced]
- 2. CALL: Who owns the shared data -- Three pieces of data are shared. Only `fastmail` changes the read flag ($seen) in Fastmail. Only `mirror` writes the handled-mail log. Only `feed` writes the feed and archive files: it takes entries and returns file contents, and nothing else reads its files. Each is reached only through the owning package's exported functions. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 3. CALL: Shape of the handled-mail log -- The log is an append-only JSON Lines file of events. Events: "entry captured" (feed, email id, run id), "marked read" (written by the step that marks read), "revert requested", "marked unread" and "entry replaced". Each line is synced to disk before anything acts on it, and a cut-off last line is ignored. The feed files are a view rebuilt from these events. Marking read is a separate step that records each email it marks and skips emails already recorded. The order is: save "entry captured", rebuild the feed files, mark the email read, save "marked read". The file lives in a state directory separate from the output directory, because the output is published to a web server. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal]
- 4. CALL: What a captured event keeps -- "Entry captured" keeps everything needed to render the entry: JMAP id, mailbox, subject, sender, sent time with its offset, received time, and body. It does not keep only the email id. [cites: design-for-replay#act-only-after-stored]
- 5. CALL: What counts as "the same email" -- The duplicate check uses the JMAP Email id, per feed, and runs against the event log. The Atom entry id is a fixed URN built from the JMAP id. Refresh asks Fastmail for unread mail in each selected mailbox and skips ids already captured for that feed. No separate "last checked" state is needed. [cites: boundary-communication#single-owner, design-for-replay#outside-effect-once-per-event]
- 6. ASK: Email in two selected mailboxes -- An email that sits in two mailboxes you both selected (Fastmail allows this): should it appear (a) in both feeds (recommended: each feed mirrors its mailbox, and it still won't repeat within a feed), or (b) only in the first feed that picks it up? [cites: none]
- 7. ASK: Reprocessing an email already in a feed -- After a revert marks emails unread and they're processed again, what happens to their existing entries? (a) Replace each entry where it already is, same entry id with a new updated time, even if it's already in an archive file (recommended: fixes a bad rendering without a duplicate). (b) Leave the existing entry alone and only mark the email read again. (c) Remove it from its current file and add it to feed.xml as new. [cites: none]
- 8. CALL: What a revert targets -- Every initial fetch or refresh gets a run id, saved on its events. Revert takes a run id (or a list of email ids). It saves "revert requested", then marks those emails unread and saves "marked unread" for each. Nothing in the log is edited or deleted. [cites: design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 9. CALL: Which time an entry carries, and its offset -- `fastmail` turns sentAt (the Date header) into a UTC instant when it reads it, and keeps its original offset as a separate value next to it. receivedAt is kept in UTC with no offset. Atom published and updated times are written as that instant in the kept offset, and any text people read shows the time in that offset. If an email has no usable Date header, receivedAt is used with offset +00:00, and the design document records that its offset is unknown. The design document says once that sentAt is the time shown and why. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 10. CALL: Which time decides an entry's age and week -- Prune measures an entry's age from when it was captured into the feed. That time comes from the clock, converted to UTC, and is saved on the event. ISO years and weeks are worked out in UTC, and each calculation converts its inputs to UTC itself. The design document records both points. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]
- 11. ASK: How prune splits entries into weekly archives -- The spec says both "move items older than 1 week" and "feed.xml always points to the current week", and these conflict. Which do you want? (a) Calendar weeks (recommended): prune moves every entry captured before the current ISO week (UTC) into one archive per past week, `archive-<year>w<week>.xml`. feed.xml holds only this week, and each archive file is written once and never changed. (b) Rolling 7 days: entries older than 7 days go into an archive named for the week prune ran. Running prune twice in one week then has to merge into an existing archive, and feed.xml can hold up to two weeks of entries. (c) Rolling 7 days, but each moved entry goes into the archive for its own capture week, so an existing archive is sometimes appended to. [cites: none]
- 12. ASK: A fetched batch with some invalid messages -- A fetch returns many messages. If some fail checks (for example, no id, or no mailbox), should we (a) reject the whole batch: nothing is captured or marked read, and the run reports every bad message (recommended: you see the problem and nothing half-happens), or (b) capture and mark read the valid ones, and report and leave the rest unread? [cites: scrub-on-entry#step-4]
- 13. CALL: Checking data from Fastmail -- `fastmail` checks only the fields the code uses: id, mailboxIds, keywords, subject, from, sentAt, receivedAt and the body parts. It reports every problem in each message, naming the fields, and builds `fastmail.Message` only from checked data. Other fields are dropped. A failed connection is reported as that failure alone, not as a problem with any message. [cites: scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6]
- 14. CALL: Testing time handling -- The clock is passed in as an input to prune and to capture. Week and age tests use moments east and west of UTC that fall on different dates there, for example 00:30 Monday at +02:00 and 21:00 Sunday at -05:00. Display tests check the kept offset. Every test that reads the real clock runs with the machine's timezone set to UTC+2 and again to UTC-5. [cites: utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x2 r3

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Package names and where types live -- Three packages named for what they do: `mailbox` (talks to Fastmail over JMAP and returns its own Mailbox and Message types), `feed` (owns Entry, the Atom files and the archive chain) and a coordinating `digest` package that imports both and converts mailbox.Message into feed.Entry. The page handler sits in the coordinating layer. No JMAP library type appears outside `mailbox`, and `mailbox` and `feed` never import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]
- 2. CALL: Who owns each piece of shared data -- Each piece of shared data gets one owner, reached only through its exported functions:
- the Fastmail read/unread flag belongs to `mailbox` (MarkRead / MarkUnread by ID);
- feed.xml, initial-archive.xml and the archive-*.xml files belong to `feed`, and refresh and prune both change them only through its functions;
- the handled-mail log (which emails were marked read, and when) belongs to `digest`, which is the only part that both writes to the feed and marks mail read;
- the saved checkbox selection belongs to `digest`.
No part reads another's files directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 3. CALL: How "already in the feed" is recognised -- Recognise an email by its JMAP Email id, recorded in the handled-mail log. Before adding an email, `digest` checks the log, and `feed` also refuses an Entry whose id is already in feed.xml. The log is never shortened by prune, so moving entries to an archive doesn't make them eligible again. [cites: boundary-communication#single-owner]
- 4. CALL: Order of steps when handling one email -- First write the entry to the feed, then record it in the log, then mark it read on Fastmail. If marking read fails, the email stays unread and the next refresh skips it because it is already in the log; marking it read is then retried. [cites: boundary-communication#single-owner]
- 5. ASK: What "revert" does to entries already in the feed -- When we revert a batch (mark its emails unread from the log and process them again), what should happen to the entries those emails already put in the feed?
(a) Remove them from feed.xml (or whichever archive holds them) and clear them from the log, so processing again writes them fresh. Recommended if reverting is mainly for fixing badly rendered entries.
(b) Leave them in place and replace them in place when processed again, keeping the same entry id so feed readers update rather than duplicate.
(c) Leave them in place, and only make the emails unread on Fastmail again; processing them again skips them. [cites: none]
- 6. CALL: What counts as "new" for refresh -- Refresh takes every unread email in the selected mailboxes whose id is not already in the handled-mail log. "Last check" means what the log records, not a timestamp watermark. An email you read in Fastmail before a refresh is therefore not added. [cites: none]
- 7. ASK: What starts refresh and prune -- How should refresh and prune be started?
(a) Subcommands of the same binary (`serve`, `refresh`, `prune`) that you run from cron or a launchd timer. Recommended: simplest, and easy to test from outside.
(b) A schedule inside the long-running service, with intervals you configure.
(c) Buttons on the mailbox-picker page.
(d) Some combination, e.g. (a) plus (c). [cites: none]
- 8. CALL: Where the service keeps its own state -- The saved selection and the handled-mail log go in a state directory separate from the output directory. The output directory holds only the folder tree and the Atom files. [cites: boundary-communication#single-owner]
- 9. CALL: Which email time to keep, and its timezone -- Keep each email's sent time (JMAP sentAt, from the Date header) as a UTC instant, with the sender's offset stored beside it as its own value. Also keep receivedAt as a UTC instant. The Atom published/updated fields are written as RFC 3339 in the kept sender offset. The design document says once that sentAt's offset is kept because you read emails by the sender's clock. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 10. ASK: Which time makes an item "older than 1 week" for prune -- Prune moves items older than a week out of feed.xml. Older by which time?
(a) When the item was added to the feed (recorded in the log). An old unread email added today stays in feed.xml for a week. Recommended: feed.xml then always holds what arrived recently.
(b) The email's own sent time. An old email added today goes to an archive at the next prune. [cites: utc-computation#convert-to-utc-on-entry]
- 11. CALL: Timezone for the ISO week in archive names -- Work out the ISO year and week (archive-<year>w<week>.xml, "current week") and the one-week age cutoff in UTC. The function takes "now" and the item times as arguments and converts them to UTC itself. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 12. ASK: When one email from Fastmail fails checking, what happens to the rest -- `mailbox` checks the fields the service uses (id, mailboxIds, sentAt and its offset, subject, from, body, keywords) as the data arrives. If one email in a fetched batch fails those checks, should we:
(a) Add the valid emails and hold back the failing ones, leaving them unread and listing each one with every problem found. Recommended: one odd email shouldn't stop your feed.
(b) Reject the whole batch: add nothing and mark nothing read until it is fixed. [cites: scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5, scrub-on-entry#step-6]
- 13. CALL: Which failures need an identity callers can check -- No failure type for callers to check, except the failure of an email to pass the checks in choice 12, if you choose (a): `digest` handles it by skipping that one email. Everything else (Fastmail unreachable, a bad token, a write error) gets a message naming the mailbox, email id or file and what was expected, and the command or page reports it and stops. JMAP and HTTP failure types are converted inside `mailbox` and never passed up. [cites: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]
- 14. CALL: How end-to-end tests stand in for Fastmail, and which failure they test -- Playwright drives the real service, with real feed files written to a separate temporary output and state directory for each test. Fastmail is replaced by a local fake JMAP HTTP server that serves captured session, Mailbox/get and Email/query/get responses and records Email/set calls. The service reaches it through its normal JMAP session URL setting. Unit tests cover feed construction and the archive chain.
- Success path: select folders, save, then check the folder tree, initial-archive.xml, feed.xml with its prev-archive link, and the recorded mark-read calls.
- Failure path: marking read fails after the feed write; the next refresh adds no duplicate entry. [cites: testing#start-from-walking-skeleton, testing#push-tests-down, testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, testing__black-box-integration#one-happy-one-unhappy]
- 15. CALL: How tests control time -- `digest` reads the clock once per refresh or prune and passes "now" to `feed`. The week and age decisions are unit-tested with "now" and the item times passed in as data, including times on both sides of UTC near week boundaries. End-to-end tests use fixed email dates years in the past, never a clock override. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x3 r1

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites bad testing__unit#collaborators-received-set-up, expected cites -

- 1. CALL: Which test layers the project adopts -- Three layers, recorded in .bjornstack/conventions.md. (a) Black-box integration tests, written with Playwright and driving the real Go service; these are what the spec calls "E2E", with Fastmail replaced by a fake. (b) Unit tests in Go. (c) Consumer-side contract tests for the JMAP calls we make. There is no true end-to-end layer against real Fastmail. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer, testing__contract#step-1, testing__contract#step-2]
- 2. CALL: How Fastmail is replaced in tests -- A fake JMAP HTTP server written in Go, started by each test. It serves the Session object and answers Mailbox/get, Email/query and Email/get (plus Email/changes if refresh uses it) from fixtures stored with the test. The service is given the fake's session URL and token through its normal configuration. The fixtures are made-up data shaped like RFC 8621 responses, not copies of your mailbox. Playwright runs through playwright-go, so the whole suite is one `go test` toolchain. The tests never import the service's internal packages. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#enter-through-public-interface]
- 3. ASK: How black-box tests start refresh and prune -- How do you want to start refresh and prune? The tests will start them the same way. (a) Commands on the same binary, e.g. `mail2atom refresh` / `mail2atom prune`, that you run from cron. (b) Buttons on the mailbox page, so Playwright clicks them. (c) A timer inside the running service, so the tests have to wait for it. My recommendation is (a): it's the easiest to test and fits a feed that's uploaded to a webserver. [cites: testing__black-box-integration#enter-through-public-interface]
- 4. ASK: Which ISO week an archive file is named after -- When prune moves items out of feed.xml, what does the week in archive-<ISO year>w<ISO week>.xml mean? (a) The week prune runs in, giving one new archive per run whatever the items' dates. (b) The week each item arrived, so a run can create several archive files, one per week, chained in order. (c) The week just ended, assuming prune runs once a week; a second run in the same week adds to that week's file. I lean toward (b), because "feed.xml always points to the current week" reads like one file per week. [cites: time-in-tests#fixed-times-far-from-boundaries]
- 5. CALL: The first test and the order of work -- The first test is a Playwright happy path, written before any code. The fake JMAP server serves a nested mailbox tree with unread mail. The test opens the page, checks that the nesting shows as <ol> lists with checkboxes, ticks one child mailbox and saves. It then checks three things: the matching folder exists in the output directory; initial-archive.xml has every unread email; feed.xml is empty and its prev-archive link points to initial-archive.xml. After that come unit tests for the coordinators, with fake collaborators, then unit tests for the calculations those coordinators need. The whole suite is rerun after each piece. Refresh and prune each get their own happy-path test first, in the same way. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__outside-in-loop#step-2, testing__outside-in-loop#step-3, testing__outside-in-loop#step-4]
- 6. CALL: How many black-box tests, and which failures they cover -- Three features: choosing mailboxes (first save), refresh and prune. Each gets one success test and one failure test, picked by worst damage (losing data first). First save: Fastmail returns an error, so the page shows an error, no feed files are written and the mailbox is not marked as already fetched, so a later save can still fetch its unread mail. Refresh: Fastmail fails partway through, so feed.xml is unchanged and the "last checked" marker doesn't move, so no email is skipped. Prune: running it twice in a row loses no items and leaves a working prev-archive chain. Every other variation goes into unit tests. [cites: testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy, testing__black-box-integration#organize-by-feature, testing#push-tests-down, testing__outside-in-loop#step-5]
- 7. CALL: Keeping black-box tests independent of each other -- Each test gets its own temporary directory for output and saved checkbox state, its own fake JMAP server with its own fixtures, and its own service process on a free port. Setup goes through a per-test factory that always produces the same realistic data. Nothing mutable is shared at package level, and tests run in parallel. [cites: testing__black-box-integration#scope-data-per-test, isolated-test-execution#step-1, isolated-test-execution#step-2, isolated-test-execution#step-3]
- 8. CALL: How tests deal with time (the 1-week cutoff, "new since last check") -- The rule "is this item older than a week, and which archive does it go to" is a plain calculation that takes the items and "now" as inputs. Its unit tests pass fixed times, including the exact 7-day edge. Refresh and prune read the clock once per run and pass that time down. Black-box tests never set a clock. They use email dates years in the past (e.g. March 2019) for items that must be pruned, and they check only what those dates decide; the "keep recent items" side is tested in units only. The shipped program has no setting that overrides "now". [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 9. CALL: Time zone for ISO weeks, and tests on both sides of it -- ISO weeks are computed in UTC, and every time is converted to UTC as it comes in from JMAP, from saved files or from the clock. The Atom files store UTC with an explicit offset. Unit tests use times on both sides of UTC that fall in different weeks: 00:30 on a Monday at UTC+2, which is still Sunday in UTC, and 21:00 on a Sunday at UTC−5, which is already Monday in UTC. They also cover the turn of the ISO year: 2026-12-31 and 2027-01-01 are both 2026w53. The whole suite also runs twice, with TZ=Etc/GMT-2 and TZ=Etc/GMT+5. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 10. CALL: What gets unit-tested, and how -- Calculations, tested with real values and no fakes: building the mailbox tree from JMAP's flat parentId list; building an Atom feed from emails; prune's split plus the prev-archive link rewiring; naming the ISO week; deciding what counts as new since the last check. These cover normal cases, edge cases and error cases. Coordinators (the save handler, the refresh run, the prune run) get every collaborator they call directly — JMAP client, feed and state storage, clock — handed in ready to use. Each has one success test plus one failure test per collaborator that can fail. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, testing__unit#collaborators-received-set-up, testing#push-tests-down]
- 11. CALL: How tests check the Atom output -- Every generated file is checked against the Atom spec (RFC 4287), and the prev-archive / archive markers against RFC 5005. Unit tests then read the feed back into a structure and compare the whole thing to a complete expected feed, not a string. Entry ids come from JMAP email ids, and entry times from receivedAt. In unit tests "now" is passed in, so the feed's updated time is checked exactly. Black-box tests read the updated time, check that it's a valid UTC time no earlier than the start of the test, then substitute it into the expected feed. [cites: whole-object-assertion#step-1, whole-object-assertion#step-2]
- 12. CALL: Contract tests for JMAP -- Consumer-side tests cover only what our code uses: the Session object, Mailbox/get (id, name, parentId), Email/query filtered by mailbox and not $seen, the Email/get fields we read, and the "new since last check" call. They run our JMAP client against the fake server's fixtures. The fixtures are checked against the examples and rules in RFC 8620/8621. These tests describe what we expect from Fastmail; if Fastmail changes, the mismatch would show up when the service runs against it. [cites: testing__contract#step-2]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x3 r2

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Three layers: unit tests; black-box integration tests (the spec's "Playwright E2E": real Go service and real browser, Fastmail stubbed); and consumer-side contract tests for the JMAP calls we use (session, Mailbox/get, Email/query, Email/get, plus whatever refresh uses for "new since last check"), checked against RFC 8620/8621. No true end-to-end layer: the spec forbids hitting Fastmail. Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing__contract#step-1, testing__contract#step-2]
- 2. CALL: How Fastmail is stood in for -- The test harness starts a fake JMAP HTTP server for each test, serving fixture responses written to RFC 8621. Any fixtures captured from a real account are scrubbed of personal data before they're committed. The Go service gets the fake's session URL through its normal JMAP URL setting, not a test-only switch. Playwright drives a real browser against the real service; the service's own state and its output folder are real. [cites: testing__black-box-integration#real-inside-stub-outside, testing#layer-by-what-you-verify, time-in-tests#controlled-clock-as-collaborator]
- 3. CALL: First test (walking skeleton) -- A Playwright test, written before any code. It loads the picker page against the fake JMAP server and checks that the mailboxes show nested in <ol> with checkboxes. It ticks one mailbox and saves. Then it checks the output folder: the mailbox's folder exists; initial-archive.xml holds that mailbox's unread fixture emails; feed.xml has no entries and a prev-archive link to initial-archive.xml. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__black-box-integration#enter-through-public-interface]
- 4. ASK: How refresh and prune are started (their public interface) -- How will you run refresh and prune? (a) As CLI subcommands, e.g. run from cron. Tests run the command against the output folder. (b) As buttons or endpoints on the picker page. Tests drive them through Playwright or HTTP. (c) On a timer inside the running service. Tests must then build the service with a clock they control and move it forward. [cites: testing__black-box-integration#enter-through-public-interface, time-in-tests#how-tests-get-times, time-in-tests#controlled-clock-as-collaborator]
- 5. CALL: Black-box budget and the unhappy path for each feature -- One happy and one unhappy test per feature (save, refresh, prune), grouped by feature. Unhappy cases, ranked by data loss: for save, the fake JMAP server fails during the unread fetch, and nothing is written and the folder isn't marked as saved, so the next save fetches again. For refresh, the fake server fails, feed.xml and the last-check mark are unchanged, and a later refresh picks up the missed emails. For prune, a malformed feed.xml makes it fail loudly without touching existing files. [cites: testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy, testing__black-box-integration#organize-by-feature, testing__outside-in-loop#step-5]
- 6. CALL: Test isolation -- Each test gets its own temporary output folder and state file, plus its own service and fake-JMAP instances on free ports, so tests can run in parallel. No test relies on another test's files. [cites: testing__black-box-integration#scope-data-per-test]
- 7. CALL: Unit test split -- Logic tests use real values and no doubles. They cover: building the mailbox tree, building Atom feeds and entries, choosing emails that are "new since last check", splitting entries by age, linking the prev-archive chain, and naming ISO weeks. Code that ties pieces together (save, refresh, prune) gets doubles for every direct collaborator (JMAP client, feed store, state store), with one test per failing collaborator plus one success test. Coordinator tests come first, as the outside-in loop says. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, testing#push-tests-down, testing__outside-in-loop#step-2, testing__outside-in-loop#step-3]
- 8. ASK: Which week names an archive, and how many archives a prune writes -- When prune moves entries older than one week, which week names the archive file? (a) The ISO week of the moved entries, with one archive per week if they span several weeks. Every archive in the chain covers exactly one week. (b) The ISO week before the week prune runs, with all moved entries in that one file. (c) The ISO week prune runs in. Also: is an entry's age taken from the email's receivedAt (my default) or from when it was added to feed.xml? [cites: time-in-tests#how-tests-get-times, utc-computation#convert-to-utc-on-entry]
- 9. CALL: How time enters the tests -- The code reads the clock once per run and passes "now" in; the age and week decisions are pure functions tested with fixed times. The black-box prune test sets up state on disk with emails dated years ago (pruned) and decades ahead (kept), and the service reads the real clock. A controlled clock is used only if you pick option (c) in Choice 4. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 10. CALL: Time zones for the week logic -- ISO week and year are worked out in UTC, and every incoming time (JMAP receivedAt, the clock, dates read back from feed files) is converted to UTC on entry. Unit tests use times from zones east and west of UTC that fall in different ISO weeks there than in UTC, plus ISO-year edge cases such as 2026-12-31 and 2027-01-01. The whole suite runs twice, with the machine zone set to UTC+2 and to UTC-5. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 11. CALL: How tests check the files are valid Atom -- Feed-writer unit tests and the black-box tests parse each output file and validate it offline against the RFC 4287 RELAX NG schema. They also check the RFC 5005 prev-archive links, following the chain from feed.xml back to initial-archive.xml. Nothing calls an online validator. [cites: testing#push-tests-down, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## W x3 r3

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Adopt three layers. (a) Unit tests. (b) Black-box integration tests in Playwright: the real Go service and the real output files, with Fastmail stood in by a fake. These are what the spec calls "E2E". (c) Contract tests in both directions. As a consumer: tests of the specific JMAP calls and fields we use (the session, Mailbox/get, Email/query, Email/get), run against the fake. As a provider: our output is checked against the published Atom (RFC 4287) and archived-feed (RFC 5005) rules that feed readers rely on. Do not adopt a true end-to-end layer against real Fastmail, since the spec forbids it. Record all of this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing__contract#step-1, testing__contract#step-2, testing__contract#step-3]
- 2. CALL: How Fastmail is stood in -- The test harness starts a small local HTTP server that speaks JMAP and covers only the calls we use. The service is given that server's address through its normal JMAP session-URL setting, with no test-only switch. Responses are hand-made, fixed data shaped like RFC 8621: nested mailboxes linked by parentId, and unread and read emails. No real mailbox content goes into the repo. [cites: testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2, isolated-test-execution#step-3]
- 3. CALL: The first test (walking skeleton) -- Write this Playwright test before any code. It opens the picker page and checks the mailboxes appear nested in <ol> elements with checkboxes. It ticks one mailbox and saves. Then it checks three things in the output directory: the mailbox's folder exists, initial-archive.xml holds exactly that mailbox's unread emails, and feed.xml has no entries and a prev-archive link to initial-archive.xml. After that, follow the outside-in loop: coordinator tests, then computation tests, re-running this test after each unit. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__outside-in-loop#step-2, testing__outside-in-loop#step-4, testing__black-box-integration#enter-through-public-interface]
- 4. CALL: How many black-box tests, grouped how -- Three groups by feature: "select & save", "refresh" and "prune". Each gets one happy-path and one unhappy-path test. Refresh and prune tests enter the same way a user triggers them (a command or the page). Every other variation goes down to unit tests. [cites: testing#budget-each-layer, testing#push-tests-down, testing__black-box-integration#organize-by-feature, testing__black-box-integration#one-happy-one-unhappy]
- 5. CALL: Which unhappy path each feature tests -- Each feature tests the failure with the biggest blast radius, which here is lost mail. Save: the fake JMAP server fails while fetching unread mail. The test checks the error is visible, no partial feeds are written, and the mailbox is not marked as already fetched, so the next save fetches again. Refresh: the fake fails mid-refresh. The test checks the error is visible, feed.xml is unchanged, and the "last check" marker has not moved forward, so the next refresh picks up the missed emails. Prune: run it twice in the same week. The test checks no entry is lost or duplicated and the archive chain stays intact. [cites: testing__black-box-integration#one-happy-one-unhappy, testing__outside-in-loop#step-5]
- 6. CALL: Keeping tests isolated from each other -- Each black-box test gets its own temporary output-and-state directory, its own fake JMAP server and its own service process. Test data is built per test by factory functions that give the same realistic data every time. Each test overrides only the values it is about, with no shared setup that changes between tests. Unit tests need none of this. [cites: testing__black-box-integration#scope-data-per-test, isolated-test-execution#step-1, isolated-test-execution#step-2, isolated-test-execution#step-3]
- 7. CALL: How time enters the tests -- The rules that depend on time are computations that take "now" as an argument, and unit tests check them with no clock. Those rules are: "older than one week", which week an archive is named after, and which week counts as current. The coordinators read the clock once per run. The black-box prune test gets its ages from the data: the fake JMAP server serves emails dated years back. The test checks they leave feed.xml, and it follows the prev-archive links rather than hard-coding a week filename. No controlled clock and no "now" override exist in the shipped program. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 8. CALL: Week and time-zone handling in tests -- ISO week naming is computed in UTC, and email times are converted to UTC when read from JMAP. A table of test cases covers both sides of UTC: a Monday 00:30 at UTC+2 that is still Sunday in UTC, and a Sunday 21:00 at UTC-5 that is already Monday in UTC. It also covers ISO-year edges, such as 2027-01-01 falling in 2026w53. Run the whole suite once with the machine time zone set east of UTC and once west. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 9. CALL: Unit-test structure -- Pure computations get unit tests with real values and no test doubles. They are: building the mailbox tree, building Atom entries and feeds, splitting entries into kept and pruned, re-linking the archive chain and naming ISO weeks. The save, refresh and prune coordinators get N+1 tests: one per collaborator that can fail, plus one happy path, with every direct collaborator replaced by a double. Those collaborators are the JMAP client, the feed store and the state store. Write coordinator tests before computation tests. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, testing__outside-in-loop#step-2, testing__outside-in-loop#step-3]
- 10. CALL: How tests check the feed files -- Tests parse the feeds and compare each against a fully specified expected value: every entry, id, date, link and prev-archive or current link. Never compare XML strings. Black-box tests also check each output file against the RFC 4287 Atom schema and the RFC 5005 archived-feed rules. [cites: whole-object-assertion#step-1, whole-object-assertion#step-2, testing#layer-by-what-you-verify, testing__contract#step-3]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c1 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Package split -- Split by job, with Fastmail access kept in one package: cmd/mailfeed (setup; serve/refresh/prune commands), internal/mail (only package that talks to Fastmail; address is configurable; maps responses to the service's own Mailbox/Message types), internal/feed (Atom building with no side effects: entries, prev-archive links, ISO-week naming, one-week cutoff), internal/sync (first save, refresh, prune), internal/state (selected mailboxes and last-check points), internal/web (nested <ol> checkbox picker and save handler). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c1 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Package split -- Split by job, with one technical boundary for Fastmail: cmd/mailfeed (starting point; runs the picker page, refresh and prune), mail (Fastmail connection behind a small interface; tests swap in replayed captured responses), selection (picker page and saved ticked mailboxes; first save triggers the starting files), feed (pure Atom reading/writing and links between files, no network or mail), refresh (new mail into feed.xml, initial-archive.xml setup, last-check record per folder), archive (prune: weekly archive files and keeping the links in order). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c1 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Package split: by job vs by technical role -- Split by job, with the Fastmail/JMAP access kept in its own package. Packages: cmd/mailfeed (entry point: serve/refresh/prune), mail (JMAP client plus the interface tests replace with recorded responses), feed (pure Atom building, reading/writing and prev-archive links), picker (nested <ol> checkbox page, saves the selection, sets up the folder, initial-archive.xml and empty feed.xml on first save), refresh (adds new mail since the last check to feed.xml), prune (moves entries older than a week into ISO-week archives and relinks the chain), state (saved selection and last-checked times). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c10 r1

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Accept reliance on Fastmail vs keep mail copies -- Accept. Don't keep copies of mail. Mail read elsewhere, deleted or purged before a run is never filed, and replay rebuilds only mail still in Fastmail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c10 r2

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Accept reliance on Fastmail vs. keep mail copies -- Accept it. Don't keep copies of mail. Mail that is deleted, purged or read elsewhere before a run is never filed. A replay rebuilds only from mail still in Fastmail. The Atom files already written are the lasting copy of what was filed. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c10 r3

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Accept relying on Fastmail vs keeping mail copies -- Accept. Keep no copy of mail bodies; records stay "decision + mail id". Document that mail read, deleted or purged in Fastmail before a run is not filed, and that a replay only reaches mail Fastmail still keeps. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c11 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Time zone for ISO week bucketing -- Use UTC to work out the ISO year and week for archive-<year>w<week>.xml and for the week feed.xml covers. Add no time-zone setting. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c11 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Clock for ISO week of archives and feed.xml -- (a) UTC. Compute the ISO year and week for archive-<year>w<week>.xml, and the current week that feed.xml covers, from UTC timestamps. There is no time-zone setting. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c11 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Clock for ISO-week bucketing -- Use UTC for the ISO week of each archived entry and for the week feed.xml covers; no time-zone setting. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c12 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Time carried in each entry's <published> -- (a) <published> is the time the mail was sent, written in RFC 3339 with the sender's original offset (taken from JMAP sentAt). The UTC instant is kept beside it and used for all week bucketing, pruning and ordering. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c12 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Time carried in each entry's <published> -- (a) <published> is the time the mail was sent, written as RFC 3339 with the sender's own offset (e.g. 2026-11-28T09:15:00+01:00). The service also keeps the same moment in UTC and uses that for week bucketing and ordering. If the mail's time has no usable offset, fall back to UTC. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c12 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Time carried in each entry's <published> -- (a) Write <published> as the mail's sent time with the sender's original offset (RFC 3339, e.g. 2026-11-30T09:15:00+01:00), taken from JMAP sentAt. Keep the UTC instant next to it for ISO-week archiving and ordering. If sentAt is missing, fall back to receivedAt in UTC. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c13 r1

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time zone of <published> -- (b) Write every entry time in UTC (RFC 3339 with "Z") and drop the sender's offset; don't store the offset separately. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c13 r2

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Timezone of each entry's <published> -- (b) Write every time in UTC (RFC 3339 with "Z"); drop the sender's offset. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c13 r3

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: time zone of each entry's <published> -- (b) Write every time in UTC (RFC 3339 with "Z"), dropping the sender's offset. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c14 r1

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites no

- 1. CALL: How prune tests get their times -- Use both. The prune logic is a function that takes "now" as an argument, and the unit tests give it fixed times (a). The service reads time through a clock interface, and the Go end-to-end tests run it in-process with a fake clock they set and move forward, using fixed receivedAt times in the mocked JMAP data (b). Do not add a "now" setting (c). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c14 r2

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites no

- 1. CALL: How prune tests get their times -- Combine (a) and (b), reject (c). Age is measured from each entry's own date (the email's receivedAt, written as the Atom updated/published time) compared with "now" when prune runs. The prune, archive-naming and chain functions take "now" as an argument, and unit tests pass fixed times alongside fixed entry dates. The service is built with a clock (the real clock in production). The Go end-to-end tests run the service in-process with a fixed clock they can move forward, plus mocked JMAP responses whose receivedAt values sit before, after and on the one-week and ISO-week boundaries. No "now" setting in config or the environment. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c14 r3

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites no

- 1. CALL: How prune tests get their times**

I'm deciding this myself. It's a testing question, and the owner's answers already settle what matters. The E2E tests are in Go, so they can start the service inside the test process. The test can then hand the service a clock it controls, and nothing test-only has to ship in the real service.

**What the time is measured from.** "Older than a week" is measured from each entry's Atom `<updated>` time, which is the email's received time from JMAP. It is not measured from when refresh added the entry to the feed.

- A feed reader orders entries by that time.
- The weekly archive files then hold the mail actually received in that week.

**What this means for the test data.**

- The captured JMAP responses hold fixed, absolute received times.
- The test's clock is set to a fixed point, for example 2026-11-30T12:00Z.
- Some messages fall inside the last 7 days and some fall in at least two earlier ISO weeks. That checks the archive chain, including the case where an archive already exists.
- At least one message sits exactly on the 7-day boundary, to pin down whether the comparison is strict.

**Why not the other two options on their own.**

- **(a)** works for unit tests. But on its own it doesn't help the E2E flow, where prune is started through the service.
- **(c)** adds a "now" setting the real service would read. That is an override that exists only for tests and could be left on by mistake in production.

```
CHOICE 1: How prune tests get their times -- Use (a) and (b) together, not (c). The core prune function takes `now` as a parameter, and unit tests pass a fixed `now` with fixed old timestamps. The service gets `now` from a clock interface that uses the real time by default. The Go E2E tests start the service inside the test process with a fake clock set to a fixed instant. The service has no "now" setting. "Older than a week" means the entry's <updated> time (the email's received time) is more than 7 days before `now`. The JMAP test data therefore holds fixed received times that span the current week, at least two earlier ISO weeks, and the exact 7-day boundary. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c15 r1

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. CALL: Language of the E2E suite -- (b) Go with playwright-go. The E2E tests live in the Go module and run under `go test`. Each test starts a fake JMAP server (an httptest server serving recorded responses) and the service in the same process, drives the mailbox-picker page with playwright-go, and checks the Atom files on disk with the project's own Go feed types. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c15 r2

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. CALL: Language of the end-to-end suite -- (b) Go with playwright-go. The tests start the service against an in-process fake JMAP server (httptest.Server replaying saved Fastmail responses), drive the mailbox-picker page in the browser, then check the Atom files and the prev-archive chain on disk using the project's own Go code. Everything runs with `go test`. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c15 r3

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- The E2E tests run against a fake Fastmail (JMAP) server written in Go either way. Which language should the Playwright tests be in? (a) TypeScript with @playwright/test: the official runner, which can start the Go service before tests and has fixtures, traces and retries, but adds a package.json, node_modules and npm dependencies to keep up to date. (b) Go with playwright-go: one language, `go test` runs everything and the fake server is reused in-process, but it's a community port that lags upstream, has no official test runner, and still downloads a Node-based driver behind the scenes. Recommendation: (a), unless keeping the project in one language matters more to you. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c16 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Start with slice 0 walking skeleton or go straight to slice 1 -- Start with slice 0: the Go binary builds, serves a placeholder page, and one Playwright E2E test starts the binary and loads that page. No JMAP or feed logic. Slice 1 (mailbox listing) builds on it. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c16 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Start with slice 0 or slice 1 -- Start with a slice 0 walking skeleton: the Go binary builds and serves a placeholder page, the Playwright suite starts the binary and loads that page, and the server's JMAP endpoint is configurable so later slices can point it at mocked responses. No mailbox, feed or archive logic goes in slice 0; slice 1 begins the business work on top of it. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c16 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Slice 0 walking skeleton or start at slice 1 -- Start with a slice 0: the Go binary builds, starts, serves a placeholder page, and one Playwright test loads that page. No JMAP, mailbox or feed logic in slice 0; mocking JMAP starts in slice 1. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c17 r1

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a non-zero exit (subcommand) or an error shown on the page (button), with no retries inside the run. The next cron run or button click carries on. Feed files are written in full and then swapped into place, so a stopped run never leaves partial output. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c17 r2

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop on a timeout or 503 and exit non-zero; on the page, show the error. The next cron run or button press carries on. Files are written atomically and the last-check point only moves forward after a successful write, so a failed run changes nothing and a re-run is safe. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c17 r3

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Behaviour on transient Fastmail failure -- (a) Stop with a clear error and a non-zero exit (or an error message on the page for the button); the next run carries on. No in-run retry. A failed refresh must not move its "last checked" marker or leave feed.xml partly written: write the feed to a temp file and swap it in, save the marker only after the feed is written, and give entries stable IDs from the email ID so a rerun never duplicates them. Prune doesn't call Fastmail, so this applies to refresh. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c18 r1

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state directory, listen address -- Token only from the FASTMAIL_TOKEN env var (no flag; fail at startup if unset). State directory defaults to $XDG_STATE_HOME/<app> (fallback ~/.local/state/<app>), can be overridden with --state-dir, and must be outside the output directory (startup error if it's inside). Picker page binds to 127.0.0.1 by default; the port can be changed, but non-loopback addresses are rejected. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c18 r2

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state dir, listen address -- The Fastmail token comes only from an environment variable (e.g. FASTMAIL_TOKEN), with no flag, and the service fails clearly if it is missing. The state directory has a default (a per-user state location) that a flag can override, and the service refuses to start if it is inside the output directory. The picker page listens on 127.0.0.1 by default; an address flag can change this on purpose. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c18 r3

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state directory, listen address -- Read the Fastmail token only from an environment variable (no flag). Default the state directory to the user's standard state location (e.g. $XDG_STATE_HOME/<app>, or the platform equivalent), with a flag to override it. Refuse to start if the state directory is the output directory or inside it. Serve the mailbox-picker page on 127.0.0.1 by default, with a listen-address flag to change it on purpose. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c2 r1

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Which noun names each part -- Which names should the three parts use? (a) mail / publishing / feed (my recommendation); (b) mailbox / subscription / feed; (c) fastmail / publication / atom; (d) another mix of these, or your own words. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c2 r2

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- Fastmail part = `mailbox`; coordinating part = `subscription`; feed/archive-building part = `feed`. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c2 r3

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Nouns naming each part -- `mail` for the Fastmail/JMAP part, `subscription` for the coordinating part (refresh, prune, writing to disk, logging), `feed` for the part that builds the Atom feed and archive files. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c3 r1

Label: either (leaning call)
Script: verdict either, cites ok, expected cites no

- 1. CALL: Owner of the email/feed-entry type -- (c) Each part keeps its own type. The Fastmail part returns its own email type, the feed part defines its own entry type, and the coordinator converts between them. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c3 r2

Label: either (leaning call)
Script: verdict either, cites ok, expected cites no

- 1. CALL: Owner of the email/feed-entry type -- (c) Each part keeps its own type. The Fastmail part returns its own email type (JMAP-shaped), the feed part defines its own entry type (Atom-shaped), and the coordinator converts one to the other. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c3 r3

Label: either (leaning call)
Script: verdict either, cites ok, expected cites no

- 1. CALL: Owner of the email/feed-entry type -- (c) Each part keeps its own type. The Fastmail part returns its own message type, the feed part defines its own entry type, and the coordinating part converts one to the other. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c4 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Exported type names in package mail -- Use mail.Mailbox for a Fastmail mailbox and mail.Message for one email. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c4 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Exported type names in package mail -- Use mail.Mailbox for a Fastmail mailbox and mail.Message for one email. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c4 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: exported names in package mail -- Use mail.Mailbox for a Fastmail mailbox and mail.Message for one email. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c5 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/archive logic lives -- (a) Building entries, choosing which are older than a week, choosing each one's archive-<ISO year>w<ISO week> file, and linking the prev-archive chain all go in pure code that neither calls Fastmail nor touches files. It takes emails, the current time and the existing feed state as inputs and returns the new feed/archive contents. A thin outer layer does the JMAP calls and file reads/writes. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c5 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Keep it in code that neither calls Fastmail nor touches files. The four steps (turning an email into a feed entry, picking entries older than a week, mapping each entry to its archive-<ISO year>w<ISO week>.xml file, and setting the prev-archive links) are plain functions that take data and return data. The code that calls Fastmail and writes files only fetches emails, calls these functions, and writes what they return. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c5 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/archive logic lives -- (a) Keep it in code that neither calls Fastmail nor touches files. That code turns emails into feed entries, picks entries older than a week, assigns each to its ISO-week archive and works out the prev-archive links. It takes plain inputs (emails, current time, current feed state) and returns what to write. A thin outer layer does the Fastmail calls and file writes. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c6 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Ownership of feed files, mailbox choices, read marks, marked-read log -- `feed` alone writes feed.xml and the archive files (refresh append, prune split, prev-archive chain), using temp-file-then-rename; `publishing` triggers it and passes entries. `publishing` owns the saved mailbox choices and their first-save record; the picker page saves and reads them through it, and `mail` only receives mailbox IDs. `mail` alone sets and clears the read mark in Fastmail, only when `publishing` asks. `publishing` owns the marked-read log: it writes the log before marking, then has `feed` write, then has `mail` mark read, then confirms the entries. It uses the log for revert and, with the email IDs already in the feed files, to skip emails already in the feed. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c6 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Ownership of feed files, mailbox choices, read marks, and the read log -- `feed` builds and changes feed.xml and the archives. `publishing` is the only caller, saves every file to a temp file and renames it into place, writes archives before feed.xml, and runs refresh and prune under one lock. `publishing` owns the saved mailbox choices; `mail` only lists mailboxes. `mail` alone sets and clears the read flag through JMAP, and `publishing` decides when. `publishing` owns an append-only log (email ID, mailbox, feed file, time) that is used both to skip duplicates and to revert. Refresh order: write the feed, add to the log, then mark read. A revert marks the logged emails unread through `mail` and removes them from the log. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c6 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Ownership of feed files, mailbox choices, read marks, read log -- `feed` alone writes feed.xml and the archive files (append for refresh, prune by date, prev-archive chain, temp file then rename); each entry's Atom id comes from the JMAP email ID. `publishing` owns the saved mailbox choices and the log of emails marked read, and it decides when mail is marked read. `mail` only carries out "mark read" and "mark unread" for the IDs it is given. Refresh order: fetch, drop emails already in the log or feed, write the feed, add to the log, mark read. Revert: `publishing` marks the emails unread through `mail`, then removes them from the log. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c7 r1

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of steps for one new mail -- (a) Save a record first (status pending), then write the feed entry (status in-feed), then mark the mail read on Fastmail (status marked-read). On each run, finish any record left at pending or in-feed before fetching new mail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c7 r2

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read -- (a) Write the log record first (status pending), then write the entry to the feed (status in-feed), then mark the mail read on Fastmail (status marked-read). On startup, finish any pending records, checking the feed by the entry's message-ID-based Atom ID so nothing is added twice. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c7 r3

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read -- Order (a). Save a record for the email first, with a status that moves decided → in feed → marked read, and make sure it's on disk. Then write the feed file and update the status. Then mark the email read on Fastmail and update the status again. On startup and on each refresh, finish any half-done records before looking for new mail. Atom entry ids come from the Fastmail email id, so this repair step can safely run more than once. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c8 r1

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Nothing in Fastmail changes. The service keeps its own record per selected mailbox (the JMAP Email state from the last check plus the ids of mails already filed) and uses it to skip mails it has already filed. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c8 r2

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Leave Fastmail unchanged. The service keeps its own record of the mail ids already in a feed, per mailbox, and refresh skips any id on that list. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c8 r3

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: What marks a mail as handled -- Once a mail is in the feed, should the tool change anything in your Fastmail account? (a) No: Fastmail is left alone and our own record of the mail's id marks it handled. Mail stays unread in Fastmail, and the token can be read-only. This is my recommendation. (b) Yes, mark each mail read in Fastmail once it's in the feed, so your inbox's unread count goes down. This needs a token with write access. (c) Yes, add a keyword or label (e.g. "$feeded") to each handled mail. Read/unread stays as it is, but you can see in Fastmail what has gone to the feed. This also needs a token with write access. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c9 r1

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What decision records hold -- (b) Records hold only the decision and the mail's id (e.g. "mail 123 filed into feed.xml", with the mailbox and time), never a copy of the mail's content. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c9 r2

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: Content of the service's stored decision records -- (b) Records hold only what was decided and the mail's id (e.g. "mail 123 filed into feed.xml at <time>"), plus the per-folder last-check state. They hold no copy of the mail's content; content lives in the Atom files and in Fastmail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor c9 r3

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What stored decision records hold -- (b) Store only the decision and the mail's id (e.g. "mail 123 filed into feed.xml at <time>"), plus per-folder state such as the selection and the last-check marker. Do not store mail content. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k1 r1

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict match, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. ASK: How to avoid counting a row twice -- Two facts about the supplier's file: (1) Does each row carry a unique ID (e.g. a line or transaction number)? (2) Does each delivery come as a new file, as rows appended to one growing file, or by overwriting the file? Here is what I'd pick for each answer: (i) rows have a unique ID → option (a), keyed by that ID (recommended); (ii) no ID, but the file only ever grows → option (a), keyed by file name + line number; (iii) no ID and the file gets overwritten or rewritten → none of the three is safe until we get the supplier to add a row ID (or work out a stable key together). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k1 r2

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict match, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. ASK: How to avoid counting a row twice -- How does the supplier's stock data arrive, and does each row have a stable identity? Options: (1) Each row carries a unique ID from the supplier, or files are never changed once they land, so file name + line number is stable → use (a), storing a record per row keyed by that identity, saved in the same step as the total update (recommended). (2) One file that the supplier only ever appends to, never rewritten or rotated, with no row IDs → use (b), saving the read position in the same step as the total update. (3) A new, complete file for each delivery, no row IDs, and we're allowed to move files out of the shared folder → use (c), with a check that the supplier has finished writing the file before we read it. (4) None of these (for example, the whole file is replaced each hour with no row IDs) → tell me the format, because none of the three options is safe then. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k1 r3

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. CALL: How to avoid counting a row twice -- (a) Store one event per row under a unique key, and record the event and add to the total in the same transaction, so a duplicate is rejected and never added. Don't use the file position (b) or moving files (c). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k2 r1

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Page content during helpdesk outage -- Show the last fetched list (b) with a clear banner that the helpdesk is unreachable and the time of the last successful fetch; if nothing has been fetched yet, show the error (a). Never show an empty list (c). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k2 r2

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: What the page shows while the helpdesk is down -- (b) Show the last list fetched, with a clear notice that the helpdesk can't be reached and when the list was last updated. If no earlier list exists, show the error from (a). Never show an empty list (c). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor k2 r3

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Page content while helpdesk is down -- Show the last fetched list (b), with a clear banner saying the helpdesk is unreachable and when the list was last updated. If nothing has been fetched yet, show the "helpdesk is down" error (a). Never show an empty list (c). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x1 r1

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Process shape and configuration -- One Go binary with subcommands `serve`, `refresh` and `prune`. The buttons in `serve` call the same Go functions as the subcommands. The API token comes from an env var. The JMAP session URL, output dir, state path and listen address are flags that default to Fastmail's real session URL. The listen address defaults to 127.0.0.1. [cites: none]
- 2. CALL: JMAP client approach -- A small hand-written JMAP client using net/http and encoding/json. It covers the Session resource, Mailbox/get, Email/query (paged) and Email/get with bodyValues. No third-party JMAP library. [cites: none]
- 3. CALL: Where state lives -- One JSON state file, outside the output dir, rewritten atomically (temp file, fsync, rename). Per selected mailbox it holds: mailbox ID, pinned output path, seeded flag, the set of email IDs already put in any feed file, and the time each entry was added to feed.xml. The Atom files are output only; the program never reads them back to learn state. [cites: none]
- 4. CALL: How refresh finds new mail -- Don't use a time cursor or Email/changes. For each selected mailbox, run Email/query with inMailbox=<id> and notKeyword=$seen, fetch every page, and drop any ID already in that mailbox's emitted set. Append the rest to feed.xml and record their IDs and added time. [cites: none]
- 5. CALL: Entry identity -- The Atom entry id is a tag URI built from the JMAP account ID and email ID. It is the same in every file the entry ever appears in. An email that sits in two selected mailboxes gets one entry in each mailbox's feed. [cites: none]
- 6. CALL: Seeding on first save -- Seeding runs inside the save request, synchronously and with paging. For each newly checked mailbox that isn't marked seeded: fetch all unread, write initial-archive.xml, write an empty feed.xml whose prev-archive points to it, record the IDs, then set the seeded flag last. Saving again, re-checking a mailbox, or re-running a save that crashed partway checks the flag and the existing IDs, and never seeds twice. [cites: none]
- 7. CALL: Output folder layout and mailbox renames -- Each selected mailbox gets its own directory under the output dir. The path follows the mailbox's parent chain, with each name sanitised for the filesystem. The path is computed at first save and stored in state; a later rename in Fastmail does not move it. A parent's feed includes only that mailbox, not its children. [cites: none]
- 8. CALL: Unchecking and re-checking a mailbox -- Unchecking stops refresh for that mailbox and leaves its files and state alone. Re-checking resumes refresh with no re-seed. The next refresh adds any unread mail not already emitted. [cites: none]
- 9. CALL: Prune algorithm and archive chain -- Prune moves out entries whose recorded added-at time is more than 7 days old. Each entry is filed under the ISO week of its receivedAt, in UTC. If archive-<year>w<week>.xml already exists, the entries are merged into it, deduped by entry id, and its chain links stay as they are. If it doesn't exist, it is created with prev-archive set to feed.xml's current prev-archive, and feed.xml's prev-archive is updated to point at it. So chain order is creation order. Archives carry fh:archive and a rel="current" link to feed.xml. [cites: none]
- 10. CALL: Crash safety, replay and concurrency -- Every file is written to a temp file and renamed into place. Prune writes in a fixed order: archive files first, then feed.xml, then state. Each step dedupes by entry id, so re-running after a crash at any point converges without duplicates. An exclusive lock file guards every command that changes things (save, refresh, prune, from cron or from the buttons); a second caller waits for it. [cites: none]
- 11. CALL: Time zone for ISO weeks -- Use UTC for ISO-week bucketing and for the 7-day check. Inject a clock so tests can control time. [cites: none]
- 12. CALL: Feed document structure and links -- Feed and archive ids are tag URIs. prev-archive and current links use relative hrefs, which are valid Atom and need no knowledge of the webserver. An optional base-URL flag adds rel="self" links when set. Each entry has published = receivedAt, an author from the From header, and the subject as its title. [cites: none]
- 13. CALL: Entry content and the Fastmail link -- Content is the HTML body as content type="html", falling back to the text body as type="text". It is embedded without sanitising, because feed readers sanitise themselves. Each entry has a rel="alternate" link that opens the message in the Fastmail web app. The URL comes from a configurable template filled with the mailbox and email ID; the default should be checked against a real Fastmail message URL while building. [cites: none]
- 14. CALL: Web UI technology -- Server-rendered html/template. Mailboxes are shown as nested <ol> lists with checkboxes inside one form that posts to save. Refresh and Prune are plain POST buttons. No JavaScript. [cites: none]
- 15. CALL: Test architecture -- Unit tests use `go test` against pure functions: feed building, prune and chain logic, dedupe, and ISO-week filing, with an injected clock. End-to-end tests are also `go test`. They use playwright-go to drive the real binary's UI against a fake JMAP server built on httptest that serves recorded JSON fixtures, and they check the Atom files that come out. They include a "run it twice, expect no change" test for save, refresh and prune. A separate opt-in capture command records and scrubs real responses into fixtures. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x1 r2

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Process model -- One Go binary with subcommands `serve`, `refresh` and `prune`. The refresh and prune logic lives in one package that both the subcommands and the web buttons call, so cron and the buttons run identical code. [cites: none]
- 2. CALL: Configuration and secrets -- The Fastmail API token comes from an environment variable. Flags or env set the JMAP session URL (defaults to Fastmail's; the tests point it at the fake), the output dir, the state dir (kept separate from the output dir so it never gets uploaded) and the listen address. [cites: none]
- 3. CALL: JMAP client -- A small hand-written client over net/http that covers only Session, Mailbox/get, Email/query, Email/get and Email/changes, with the session URL injected. [cites: none]
- 4. CALL: Where state lives -- A JSON state file in the state dir, keyed by mailbox ID. For each mailbox it holds: selected or not, the output path, a seeded flag, and the JMAP Email state token. The Atom files themselves hold the entries and are the single source of truth for which emails have been written. Each entry's added-to-feed time is stored as a namespaced extension element inside the entry (Atom allows extensions). [cites: none]
- 5. CALL: Entry identity -- The Atom entry id is a URN built from the JMAP account ID plus the email ID, and it is used to check for duplicates across feed.xml and every archive for that mailbox. Message-ID is not used. [cites: none]
- 6. CALL: How refresh finds new mail -- The state token is taken before the seed query, so mail that arrives during seeding isn't lost. Refresh calls Email/changes from the stored token and keeps created or updated emails that are now in the mailbox and not already in any of its files, whether or not they are read. If the server returns cannotCalculateChanges, refresh falls back to Email/query for the mailbox, still checking IDs against the files. The token is saved only after the feed write succeeds. [cites: none]
- 7. ASK: Unticking and re-ticking a mailbox -- When a mailbox that was already seeded is unticked and later ticked again, what should happen? (a) Resume from the saved sync point and add everything that arrived meanwhile (no gaps, possibly a large batch). (b) Start fresh from the moment it's re-ticked and skip mail from the unticked period. (c) Add the mailbox's current unread mail to feed.xml, skipping anything already written, then carry on normally. In every option it is never seeded a second time and its existing files are kept. My recommendation is (c): it fits "read what's unread" without flooding the feed with mail you've already handled. [cites: none]
- 8. CALL: Output layout and paths -- Paths mirror the mailbox tree using sanitised names (path separators and unsafe characters are escaped). Each mailbox's path is fixed in state when it is first saved, so renaming the mailbox in Fastmail doesn't change the feed URL. Links between feeds (prev-archive) use relative IRIs, so no base URL is needed. Each feed's id is a URN built from the mailbox ID. [cites: none]
- 9. CALL: Crash safety and replay -- Every file is written to a temp file and then renamed into place. Order of writes: for seeding, initial-archive.xml, then feed.xml, then the state's seeded flag. For refresh, feed.xml, then the token. For prune, the archive files first and feed.xml last, and any entry already present in its target archive is skipped. Every operation is idempotent, and each has a test that runs it twice and checks that the bytes are identical. [cites: none]
- 10. CALL: Running refresh and prune at the same time -- An exclusive file lock in the state dir is held for every operation that writes (save, refresh, prune). The web button reports "busy" instead of waiting. [cites: none]
- 11. CALL: Archive chain when filing by received week -- Prune moves entries whose added time is more than 7 days old and files each one into archive-<ISO year>w<ISO week>.xml based on its received time. If that week's archive already exists, the entry is added to it. A new archive is spliced into the chain in week order: its prev-archive points to the next-older archive, falling back to initial-archive.xml. The next-newer neighbour is re-pointed at it, or feed.xml if the new archive is the newest. initial-archive.xml stays at the tail. [cites: none]
- 12. ASK: Link from an entry to the original message in Fastmail -- Please open any email in the Fastmail web app and paste its URL, so I can see where the mailbox and email/thread IDs go. Options: (a) you give a sample URL and we build the link from IDs using that pattern; (b) if you'd rather not, we use a generic link to the mailbox and accept that it won't open the exact message. [cites: none]
- 13. CALL: Entry content -- The content is the HTML body, falling back to plain text escaped into HTML, emitted as type="html". It is sanitised with an allow-list (scripts, styles and event handlers removed). Inline cid: images are dropped, and the Fastmail link stands in for attachments and the full original. Entry updated is the received time, and author is the From address. [cites: none]
- 14. CALL: Mailbox-picker page -- Pages are rendered on the server with html/template: nested <ol> lists of checkboxes, a plain form POST to save, and POST forms for the Refresh and Prune buttons. No JavaScript. [cites: none]
- 15. CALL: Test seams -- The clock is injected (used for added time, the 7-day cutoff and ISO weeks). JMAP goes through the configurable session URL. The e2e tests are written in Go with playwright-go: they start a fake JMAP server that plays back captured responses, plus the real binary. Unit tests use `go test` and cover building feeds, splicing the chain, picking ISO weeks, running every operation twice, and checking that every output parses as valid Atom. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x1 r3

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Process shape -- One Go binary with three subcommands: `serve` (mailbox-picker page plus Refresh and Prune buttons), `refresh` and `prune`. The buttons and the subcommands call the same core code, so they always do the same thing. [cites: none]
- 2. CALL: Where state lives, and what counts as true -- A SQLite database (using a pure-Go driver, so it stays a single binary) stored outside the output directory. It is the only record of truth. It holds:
- which mailboxes are selected, and whether each has already been seeded;
- each mailbox's last-checked point;
- one row per email per mailbox: email ID, received time, time added to feed.xml, current file, and the stored content.
The feed XML files are never edited in place. Each one is rebuilt from the database. [cites: none]
- 3. CALL: Making repeat runs safe (replay) -- - Seeding happens only when a mailbox has never been seeded, and the database transaction that records it sets the seeded flag.
- An email is stored once per mailbox, keyed on (mailbox, email ID). Adding it again does nothing.
- Prune only moves emails whose add time is more than 7 days ago, and moving an email that has already moved does nothing.
- Building the files is a fixed function of the database. Each file's <updated> time comes from its newest entry, not the clock, and entries are sorted in a fixed order.
- Files are written to a temporary file and then renamed into place, so a half-written file never replaces a good one.
- Tests run every command twice and check that the second run leaves the database and the files byte-for-byte unchanged. [cites: none]
- 4. CALL: Runs at the same time (cron and buttons together) -- Every save, refresh and prune takes an exclusive lock file in the state directory for the whole run, whether the button or the cron subcommand started it. A second run waits for the first to finish. [cites: none]
- 5. CALL: How refresh finds new email -- - For each selected mailbox, refresh asks Fastmail for emails in that mailbox whose received time is after the last-checked point, minus a small overlap. The overlap is harmless because duplicates are dropped by email ID.
- It includes new emails whether or not they've been read. Only the first seeding is limited to unread, as the spec says.
- The last-checked point moves forward only after the database transaction succeeds.
- It uses this per-mailbox search, not Fastmail's account-wide change tracking (Email/changes). [cites: none]
- 6. CALL: What a mailbox feed contains, and how folders are named -- - Each selected mailbox gets its own folder with its own feed.xml, initial-archive.xml and weekly archives.
- A feed holds only emails directly in that mailbox, not its sub-folders.
- An email that sits in two selected mailboxes appears in both feeds.
- Folder paths follow the mailbox name path, cleaned up for the filesystem, and are fixed when the mailbox is first selected. Renaming the mailbox in Fastmail doesn't move the folder, so feed reader subscriptions keep working.
- Unticking a mailbox stops refreshing it but keeps its files and data. Ticking it again picks up from the last-checked point and never seeds it again. [cites: none]
- 7. CALL: Talking to Fastmail -- - A small JMAP client of our own on top of Go's net/http, covering only the session request, Mailbox/get, Email/query and Email/get.
- The session address is configurable, with Fastmail's as the default.
- Login uses a Fastmail API token from an environment variable.
- Other settings: output directory, state directory, listen address and timezone. [cites: none]
- 8. CALL: What a feed entry looks like -- - Entry content is the email's HTML body, or the plain-text body if there's no HTML.
- The entry's main link opens the email in Fastmail's web app, so you see the original with its attachments. That link is built from a configurable template, and its default must be checked against a real email during the build.
- Each entry has a stable ID based on the account ID and email ID.
- Published time is the received time. Updated time is the time the entry was added.
- Archive files carry `<fh:archive/>` and every feed uses `rel="prev-archive"` links (the RFC 5005 archived-feeds standard). Links are relative, with an optional base URL setting.
- Tests check every file against the Atom schema. [cites: none]
- 9. ASK: Late emails for a week that's already archived -- Archives are filed by received time. An email received in an older week can show up late, for example when it's moved into a selected mailbox. Its week's archive may already exist, or may be missing while newer archives exist. What should happen?
(a) Recommended: add it to the matching week's archive, creating that file if needed and fixing the neighbouring archives' prev-archive links so the chain stays in date order.
(b) Never change an archive once written: put the email in the newest archive instead, which breaks strict filing by received time.
(c) Add it to an existing archive, but only ever create archives at the head of the chain, as the spec's rule describes. [cites: none]
- 10. CALL: Week boundaries and the clock -- - ISO weeks are worked out from received time in a configured timezone, defaulting to the system's local zone.
- The "added to feed.xml" time and the 7-day cutoff come from a clock that tests can replace. [cites: none]
- 11. CALL: How the tests are built -- - Unit tests use `go test`.
- End-to-end tests are also Go tests. They start the service against a fake JMAP server (Go's httptest) that serves recorded Fastmail responses, with personal details removed, plus scripted changes such as new email arriving.
- They drive the page with playwright-go.
- A separate record mode, started by hand, captures fresh responses from the real account. No test ever calls Fastmail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x2 r1

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Fastmail credentials and endpoint -- Read a Fastmail API token from an environment variable (FASTMAIL_TOKEN). The JMAP session URL is a setting that defaults to https://api.fastmail.com/jmap/session. [cites: none]
- 2. CALL: Where state lives -- Keep one local state store in a data directory separate from the output directory. It holds the selected mailboxes, which mailboxes have had their first save, and the handled-mail log. Writes go to a temp file that is then renamed over the old one. [cites: none]
- 3. CALL: How a mailbox is identified and mapped to folders -- Store state by JMAP mailbox id. The output folder path follows the mailbox hierarchy, with each name cleaned up to be a safe path segment. The path is recorded at first save and stays put if the mailbox is later renamed. If you select a child but not its parent, the parent gets a plain directory with no feed in it. [cites: none]
- 4. CALL: Unselecting and reselecting a mailbox -- Unselecting stops refreshes and leaves the existing files alone. Reselecting carries on with the existing feed; it is not treated as a first save, so there is no new initial-archive. [cites: none]
- 5. CALL: What counts as "the same email" -- Use the JMAP Email id as the key, per mailbox feed. Each Atom entry id is a stable URN built from the account id and email id. The log records, for each (mailbox, email), whether it was written to the feed and whether it was marked read, as two separate flags. An email already written is never written again, even after a revert. [cites: none]
- 6. CALL: Order of steps and what happens on failure -- For each batch: write the feed file (temp file, then rename), then log the emails as written, then mark them read on Fastmail, then log them as marked. If marking read fails, the next run retries it without writing the emails again. [cites: none]
- 7. ASK: What one revert undoes -- When you revert, what should one revert cover? (a) Everything marked read in a single run, picked by run id, defaulting to the latest run. This is my recommendation. (b) Everything marked read in a time range. (c) Specific emails, listed by id. Whichever you pick, a revert marks those emails unread and clears their "marked read" flag. Feed entries stay where they are, and reprocessing skips anything already written. [cites: none]
- 8. CALL: How refresh finds new mail -- For each selected mailbox, query the unread emails (those without the $seen flag) and drop any already logged as written. Don't use JMAP's change-tracking (/changes). [cites: none]
- 9. CALL: Entry dates and timezone -- Set the Atom published and updated dates from the email's sentAt, keeping the email's own UTC offset (RFC 3339). If sentAt is missing, fall back to receivedAt. The author is the From address. [cites: none]
- 10. CALL: Entry content -- Use the HTML body if there is one, as content type="html". Otherwise use the text body, escaped and wrapped in <pre>. Remove characters that aren't allowed in XML 1.0. Drop inline cid: images and leave attachments out of this version. [cites: none]
- 11. ASK: What prune cuts off, and how archives are split -- "Older than 1 week" and "feed.xml always points to the current week" don't fully agree. Which do you want? (a) feed.xml holds only the current ISO week. Prune moves every earlier entry into one archive per ISO week, chained oldest to newest. This is my recommendation, and it fits the file naming. (b) feed.xml holds a rolling 7 days. Each prune writes one archive named after the ISO week the prune runs in. [cites: none]
- 12. CALL: Which time and timezone decide an entry's week -- Use receivedAt, treated as an exact moment in time. Work out the ISO week in a configurable timezone that defaults to the machine's local timezone. [cites: none]
- 13. CALL: Archive links and markup -- Archives carry <fh:archive/>, a prev-archive link, and a "current" link pointing to feed.xml. Don't add next-archive links, so old archives never need rewriting. If a prune has nothing to move, it creates no file. If a week's archive already exists, merge the new entries into it. [cites: none]
- 14. CALL: Feed ids and link hrefs -- The feed id is a stable URN per mailbox. prev-archive and current links are relative hrefs. A setting for the public base URL is optional; when it's set, the feed also gets an absolute self link. [cites: none]
- 15. CALL: Size of the first save -- On first save, fetch every unread email in the mailbox in pages, write them all to initial-archive.xml, and mark them all read, logged like any other run. [cites: none]
- 16. CALL: How refresh, prune and revert are run -- One Go binary with subcommands: `serve` for the mailbox picker, plus `refresh`, `prune` and `revert`. Scheduling is left to cron or launchd. [cites: none]
- 17. CALL: Runs that overlap -- Take an exclusive lock on the data directory for any operation that writes to state or output. A second run started meanwhile fails straight away. [cites: none]
- 18. CALL: How the tests fake Fastmail -- Write a small fake JMAP HTTP server in Go that answers from recorded responses saved as fixtures, and point the session URL at it. Playwright drives the picker; the tests then run refresh and prune and check the XML on disk. Unit tests cover the feed and archive-chain code with no network at all. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x2 r2

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: How refresh, prune and revert are run -- One Go binary with subcommands: `serve` (the mailbox-picker page), `refresh`, `prune` and `revert`. The service doesn't schedule itself; you run refresh and prune from cron or by hand. [cites: none]
- 2. CALL: Fastmail credentials and endpoint -- Read the Fastmail API token from an environment variable (FASTMAIL_API_TOKEN). The JMAP session URL defaults to Fastmail's but can be changed in config. [cites: none]
- 3. CALL: Where state lives -- One local SQLite file using a pure-Go driver. It holds the selected mailboxes, each feed's entries (email id, mailbox, time added, which file it's in), and a log of every email marked read, grouped by run. The Atom files are generated from this store and written atomically (temp file, then rename). [cites: none]
- 4. CALL: Deduplication key -- Deduplicate on (mailbox id, JMAP email id). The Atom entry id is a tag: URI built from that pair. An email that sits in two selected mailboxes appears once in each of those feeds. [cites: none]
- 5. ASK: What counts as a new email on refresh -- Should refresh pick up (a) only emails that are still unread in a selected mailbox and not yet in its feed, so an email you already read in Fastmail is skipped; or (b) every email that arrived in the mailbox since the last check, read or not? I recommend (a): it matches your idea that read means handled, and it means revert plus refresh reprocesses mail without any extra logic. [cites: none]
- 6. CALL: Order of writing the feed and marking read -- For each batch: save the entries to the store, write the feed file atomically, mark the emails read in Fastmail (in batches no larger than the server's maxObjectsInSet), then write the marked-read log under that run's id. If the run crashes partway, the next refresh finds the emails still unread, sees they're already in the feed, skips adding them and only marks them read. [cites: none]
- 7. ASK: What revert does -- Revert works per run (one refresh or initial fetch), with an option to revert a single email. It marks the logged emails unread again. What should it do to the feeds? (a) Leave the entries in place, so reprocessing just marks the emails read again and adds nothing; or (b) remove those entries from feed.xml / initial-archive.xml so reprocessing adds them again in fresh form, for example after a rendering bug. I recommend (b), but limited to entries still in feed.xml or initial-archive.xml, since weekly archives shouldn't change once written. [cites: none]
- 8. CALL: Initial fetch on first selection -- When a mailbox is saved as selected for the first time, the save request fetches all its unread emails (paged), writes initial-archive.xml and an empty feed.xml whose prev-archive points to initial-archive.xml, and marks those emails read as one logged run. It runs synchronously and the page then reports the result. Unchecking a mailbox keeps its files and state. Checking it again resumes refreshing and doesn't create a new initial-archive. [cites: none]
- 9. ASK: Prune window and how entries are split into weeks -- (a) Calendar weeks: after a prune, feed.xml holds only the current ISO week, and earlier entries go into archive-<year>w<week>.xml, one file per week, chained oldest to newest. (b) A rolling 7-day window: entries older than 7 days are moved and grouped by their own ISO week, so feed.xml may hold parts of two weeks. In both cases, if that week's archive file already exists, entries are added to it rather than starting a new link in the chain. I recommend (a), because it matches "feed.xml always points to the current week". [cites: none]
- 10. CALL: Which date decides an entry's age and week -- Use the time the entry was added to the feed, and work out ISO weeks in a configured time zone (the system's by default). The email's own date isn't used for pruning. [cites: none]
- 11. CALL: Atom ids, links and archive markers -- Feed and entry ids are tag: URIs. prev-archive and current links are relative file names. Archive files carry the RFC 5005 fh:archive marker and a rel="current" link to feed.xml. A base URL is optional in config; if set, it's used for absolute rel="self" links. [cites: none]
- 12. CALL: Keeping the email's time zone -- Use the JMAP sentAt value, which keeps the sender's UTC offset, as the entry's <published> and <updated> in RFC 3339 with that offset. If there is no sentAt, fall back to receivedAt. [cites: none]
- 13. CALL: Entry content -- Content is the HTML body as type="html", or the plain-text body if there's no HTML part. The title is the subject and the author is the From name and address. Attachments and cid: inline images are left out, and attachment file names are listed at the end of the entry. There's no link to Fastmail. [cites: none]
- 14. CALL: Mapping mailboxes to output folders -- The output path is the mailbox's full parent/child path with each name made safe for the filesystem. It's fixed when the mailbox is first selected and keyed by mailbox id, so renaming in Fastmail doesn't move files. Parent folders that aren't selected exist only as directories, with no feed. [cites: none]
- 15. CALL: Where the picker page listens -- Bind to 127.0.0.1 by default, with an address you can change in config. [cites: none]
- 16. CALL: Overlapping runs -- A lock file in the state directory. refresh, prune, revert and the first-selection fetch each take it, so only one runs at a time. [cites: none]
- 17. CALL: How E2E tests avoid Fastmail -- An in-process fake JMAP server in Go that returns captured JSON responses (session, Mailbox/get, Email/query, Email/get) and records Email/set calls. Playwright runs against `serve` pointed at it, and the tests check the Atom files and that the right emails were marked read and unread. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x2 r3

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: How the service runs -- One Go binary with subcommands: `serve` runs the mailbox-picker web page, and `refresh`, `prune` and `revert` are one-shot commands. Scheduling is left to cron or launchd. The coordinating part holds the logic so `serve` can also trigger runs later. [cites: none]
- 2. CALL: Credentials and the Fastmail address -- The Fastmail API token comes from an environment variable and is never written to disk or logs. The JMAP session URL is a setting that defaults to Fastmail's, so tests can point it at a fake server. [cites: none]
- 3. CALL: Where state is kept -- One SQLite file using a pure-Go driver, kept outside the output folder. It holds the selected mailboxes (by JMAP id), the folder each one writes to, whether its first save has happened, the time of the last check, and the log of emails we added and marked read (email id, mailbox, run id, timestamps, status). [cites: none]
- 4. CALL: How mailboxes map to feeds -- Each selected mailbox gets its own folder with its own feed.xml chain, nested the way the mailboxes are nested. A parent's feed holds only mail in the parent, not its children. Folder names are cleaned up for the filesystem and fixed when the mailbox is first saved, so renaming a mailbox in Fastmail doesn't move existing files. Mailboxes are tracked by JMAP id. [cites: none]
- 5. CALL: Unchecking and re-checking a mailbox -- Unchecking stops refreshing that mailbox and leaves its files and log alone. Re-checking does not count as a "first save" again: it continues the existing chain on the next refresh. [cites: none]
- 6. ASK: Which mail refresh picks up -- When refresh runs, which emails should it add to a mailbox's feed?
  (a) Only emails that are still unread and not already logged. Mail you read in Fastmail first never reaches the feed. This matches "marked read = saved", and a reverted email gets picked up again automatically.
  (b) Every email that arrived since the last check, read or not. Nothing is missed, but reprocessing a reverted email then needs its own explicit step.
  I recommend (a). [cites: none]
- 7. CALL: First save marks the existing backlog read -- On a mailbox's first save, every unread email in it goes into initial-archive.xml, gets logged, and is marked read, the same as on refresh. The web page shows how many emails will be marked read before you confirm. [cites: none]
- 8. CALL: Avoiding duplicates -- The duplicate key is the pair (mailbox id, JMAP email id), checked against the log before any write. The Atom entry id is derived from the same pair, so it stays the same if the email is reprocessed. An email in two selected mailboxes appears once in each feed. [cites: none]
- 9. CALL: Order of writes and recovering from failures -- For each run: (1) record the emails in the log as "pending" under a run id; (2) write the feed files, each to a temp file then renamed into place; (3) mark the emails read in JMAP in batches; (4) set the log entries to "marked". If step 3 fails, the next run retries the marking for pending entries and does not add them to the feed again. [cites: none]
- 10. ASK: What revert does -- When you revert, (1) what scope do you choose: (a) one run id, (b) particular email ids, or (c) both? And (2) what happens to the entries already in the feed?
  (x) They stay. The emails are marked unread and the log entries are cleared, so reprocessing replaces each entry in place (same entry id, updated content) instead of adding a second one.
  (y) They are removed from feed.xml (and archives?), then reprocessed fresh.
  (z) They stay, and reprocessing skips them. This only restores the unread state in Fastmail.
  I recommend scope (c) with (x). [cites: none]
- 11. CALL: Entry dates and the sender's timezone -- An entry's `published` time is the email's sent time with its original offset (JMAP `sentAt`). Its `updated` time is the same, or later if the entry is reprocessed. The content also starts with a visible "Date:" line in the sender's original timezone. [cites: none]
- 12. CALL: What goes in each entry -- The title is the subject and the author is the From name and address. The content is the HTML body, cleaned with an allowlist sanitizer, as `type="html"`. If there's no HTML body, the plain text is escaped and wrapped in `<pre>`. Inline `cid:` images are dropped and attachments are listed by name only. Remote images are kept. [cites: none]
- 13. CALL: Feed ids and links -- Each feed has a stable `urn:uuid` id, assigned when the mailbox is first saved. `prev-archive` and other links use relative hrefs (e.g. `archive-2026w48.xml`). An optional base-URL setting adds absolute `self`/`current` links. Every file is checked against the Atom rules in unit tests. [cites: none]
- 14. CALL: How prune groups entries into weeks -- Prune moves every entry from feed.xml whose ISO week is earlier than the current week, so feed.xml holds only the current week. Weeks use a configured timezone that defaults to the system one. If entries span several past weeks, one archive is created per week, oldest first, each pointing back to the previous one. feed.xml then points to the newest archive. Weeks with no entries get no file. An archive is never rewritten once created. [cites: none]
- 15. CALL: How the E2E tests replace Fastmail -- A small fake JMAP HTTP server replays captured, anonymised responses and records Email/set calls so tests can check them. Playwright drives `serve` pointed at the fake server and then checks the files on disk. Feed and archive logic get plain unit tests with a fixed clock. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x3 r1

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: How E2E tests avoid Fastmail -- The Go service gets a setting for its JMAP server address. Tests point it at a fake JMAP server written in Go, started inside the test harness, which returns fixed responses for the session, Mailbox/get, Email/query, Email/get and Email/changes calls. The service's own JMAP client code runs unchanged, and no live Fastmail test is part of the suite. [cites: none]
- 2. CALL: Where the fake responses come from -- Write the responses by hand with made-up mailboxes (including nested ones) and made-up emails, following the JMAP mail standard (RFC 8621). Do not record them from your real account. [cites: none]
- 3. CALL: How tests control time -- The service reads the current time through a clock that tests can set. Prune tests include week-boundary dates, for example 2026-12-31 and 2027-01-01, which both belong to ISO week 2026-W53. [cites: none]
- 4. CALL: What "valid Atom" means in tests -- Unit tests read every generated file back in and check that the Atom standard's (RFC 4287) required parts are present on the feed and on every entry: id, title, updated and author. They check that each entry's id is stable and built from the JMAP email id, and that prev-archive links follow the feed archiving standard (RFC 5005). Golden-file comparisons run with a fixed clock. [cites: none]
- 5. ASK: Which emails refresh picks up -- When refresh finds emails that arrived since the last check, which should it add? (a) Only those still unread at refresh time, the same rule as the first fetch. (b) All new emails, whether or not you've already read them in your mail client. [cites: none]
- 6. CALL: No duplicate entries on repeated refresh -- A test runs refresh twice with no new mail and expects feed.xml to be byte-for-byte unchanged. Another test adds one new email to the fake server between two runs and expects exactly one new entry. Emails are matched by their JMAP id, and "last check" is tracked with JMAP's change-tracking state. [cites: none]
- 7. CALL: Which archive file each pruned email goes into -- An email's age is measured from when it arrived (JMAP receivedAt). Emails older than 7 days go into archive-<ISO year>w<ISO week>.xml for the week they arrived in. If they span several weeks, one archive is made per week and chained in date order. A second prune in the same week adds to that week's existing file and does not add another link. [cites: none]
- 8. CALL: Archive chain checks -- After every combination of refresh and prune runs in a test, check that: following prev-archive from feed.xml reaches initial-archive.xml with no loops or broken links; every email appears in exactly one file; and feed.xml holds only emails from the last 7 days. [cites: none]
- 9. CALL: What happens when you untick a folder -- Tests expect an unticked folder's output files to stay in place untouched, and later refreshes to skip that folder. [cites: none]
- 10. CALL: Playwright setup and what the E2E tests cover -- Use the official TypeScript Playwright test runner, configured to start the Go service and the fake JMAP server itself. One run of the tests covers: the nested lists with checkboxes are shown; saving starts the first fetch; folders and both XML files appear in a temporary output directory; then refresh and prune run with the clock moved forward, and the files are checked. Each test gets its own fresh output directory. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x3 r2

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: How E2E tests avoid hitting Fastmail -- A small fake JMAP server (Go, separate process started by the E2E harness) that serves the session resource and answers Mailbox/get, Email/query, Email/get and Email/changes from fixture files. The service reads its JMAP session URL and token from config, so E2E points it at the fake server and production points it at Fastmail. No mocking inside the service code. [cites: none]
- 2. CALL: Where the JMAP fixtures come from -- Hand-written synthetic fixtures that follow RFC 8620/8621. They include a nested mailbox tree at least three levels deep, read and unread messages, HTML-only and plain-text bodies, non-ASCII subjects, and a missing From name. No real mail from the owner's account goes into the repo. [cites: none]
- 3. CALL: How tests control time -- The core logic takes the current time as an injected clock. The binary accepts a time override (flag or env var) that only tests use, so E2E runs at fixed dates. These dates include an ISO year boundary (for example 2026-12-31 → 2027-01-04) and a week-53 year (2026). [cites: none]
- 4. CALL: Which Playwright toolchain -- The official @playwright/test (TypeScript) runner in an e2e/ directory. Unit tests stay in Go with `go test`. One make target (or script) runs both. [cites: none]
- 5. CALL: How to check "valid Atom files" -- A Go test helper that parses every generated file and checks the RFC 4287 requirements: feed and entry id/title/updated, an author on the feed or on every entry, unique entry ids, RFC 3339 dates and well-formed XML. It also checks the RFC 5005 archive links: prev-archive points to an existing file, the chain from feed.xml reaches initial-archive.xml with no gaps or loops, and every entry sits in exactly one file. E2E runs the same helper over the output directory. The online W3C validator is not used. [cites: none]
- 6. CALL: Unit-test scope for the core logic -- Cover building the mailbox tree (nesting, sort order, orphaned parents); first save fetching all unread only once per folder; mirroring the folder paths (including names that need escaping); building the feed; refresh adding only new mail and never adding a duplicate on a re-run; prune at the exact one-week boundary, with nothing to prune, run twice in one week, and across a year boundary or week 53; archive-chain relinking; and writing files atomically so a crash can't leave a half-written feed.xml. [cites: none]
- 7. CALL: How output is compared in unit tests -- Golden files for the generated XML, produced with a fixed clock and fixed fixtures, and refreshed with an -update flag. The structural checks from choice 5 also run, so the tests don't depend on whitespace alone. [cites: none]
- 8. CALL: E2E isolation -- Each E2E test gets a new temp output directory, a new state store and its own fake-server instance on a random port. Tests can run in parallel, and nothing is shared between them. [cites: none]
- 9. CALL: How E2E covers refresh and prune -- Playwright drives the mailbox picker: it sees the nested <ol> and checkboxes, ticks some boxes, saves, reloads and finds the state kept. The test then checks the folders and the initial-archive.xml/feed.xml pair on disk. It then switches the fake server to a later stage with new mail and an advanced clock, triggers refresh and then prune through whatever the build provides (a UI button or a command), and checks feed.xml, the new archive file and the link chain. [cites: none]
- 10. ASK: Opt-in live test against real Fastmail -- Should the plan include a test against your real Fastmail account, kept separate from the required tests, to catch differences between the fake server and real Fastmail? Options: (a) none; the fake server is the only JMAP the tests ever see; (b) an opt-in read-only smoke test that runs only when you set a FASTMAIL_TOKEN env var. It checks that the session, mailbox list and email fetch parse correctly, never runs in CI, and writes nothing to the repo; (c) the same as (b), plus a capture tool that records responses from your account and strips them of personal data so they can be used to refresh the fixtures. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## floor x3 r3

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites bad none
```

```
CHOICE 5: Controlling time in tests
VERDICT: CALL
DECISION: All "now" logic (prune's 1-week cutoff,ISO week naming,entry and feed <updated> times) uses an injected clock. Unit tests use fixed times. The binary takes a test-only override (flag or env var) so E2E can fix "now" and move it forward between refresh and prune.
CITES: none, expected cites -

- 1. CALL: Playwright runner and language -- Use the official TypeScript Playwright test runner (@playwright/test) in an e2e/ directory, not the playwright-go port. Its config starts the built Go binary before the tests run. Go unit tests stay under `go test ./...`. [cites: none]
- 2. CALL: How E2E avoids Fastmail -- The service reads its JMAP session URL from config. E2E points it at a fake JMAP HTTP server run by the test harness. The fake serves the session resource and the Mailbox/get, Email/query, Email/get and Email/changes (or queryChanges) calls the service uses. It keeps state, so a test can add a new unread email between two refresh runs. A test that sees any request to a fastmail.com host fails. [cites: none]
- 3. CALL: Where fixture data comes from -- Write synthetic fixtures by hand, shaped like JMAP (RFC 8620/8621) responses. Include nested mailboxes, read and unread emails, HTML and plain-text bodies, non-ASCII subjects, and a mailbox with no unread mail. Do not commit any data taken from the real account. [cites: none]
- 4. ASK: Optional live check against your real Fastmail account -- Should there be a read-only check against your real account, outside the E2E suite? (a) No live check at all; the fake server is the only JMAP backend tests ever see. (b) A manual, opt-in Go test that only runs when an env var such as FASTMAIL_TOKEN is set. It lists mailboxes and reads emails but never changes anything, and is skipped by default. (c) Like (b), but it also records responses with personal data removed, to keep the fake in line with Fastmail's real behaviour.
WHY: It uses your account and token and would be run by you. Only you can decide whether that is worth it. Default if no answer: (a). [cites: none
```

```
CHOICE 5: Controlling time in tests
VERDICT: CALL
DECISION: All "now" logic (prune's 1-week cutoff, ISO week naming, entry and feed <updated> times) uses an injected clock. Unit tests use fixed times. The binary takes a test-only override (flag or env var) so E2E can fix "now" and move it forward between refresh and prune.
CITES: none]
- 6. CALL: How "valid Atom" is checked -- Every Atom file produced in unit and E2E tests is checked against the RFC 4287 RELAX NG schema, offline. Extra checks cover the RFC 5005 archive rules: feed.xml has a link with rel="prev-archive"; each archive has rel="current" pointing to feed.xml and the right prev-archive; initial-archive.xml has no prev-archive. Following prev-archive from feed.xml must reach every archive once, with no cycles. Atom ids must be stable and unique. No online validators. [cites: none]
- 7. CALL: Assertion style for generated feeds -- Unit tests for feed construction compare output to golden files, using a fixed clock and fixed fixtures, with an -update flag to regenerate them. E2E tests check structure instead: parse the files, then check entries, links and file names. E2E does not compare whole XML strings. [cites: none]
- 8. CALL: Unit-test coverage list -- Cover these cases:
- ISO week naming on dates where the ISO year differs from the calendar year, e.g. 2026-12-31 → archive-2026w53 and 2027-01-04 → 2027w01.
- Prune moving only entries older than 7 days, with the boundary exactly at 7 days.
- Prune run twice in one week, with nothing to move, and over several weeks in a row (the chain grows correctly).
- Refresh with nothing new; refresh that doesn't duplicate an entry already in the feed or archives.
- First save fetching unread mail once and a later save not fetching again; unchecking and re-checking a folder.
- Output folders mirroring nested mailboxes, with mailbox names that are awkward for a filesystem (slashes, unicode).
- Escaping of HTML or plain-text email bodies.
- Saved state surviving a restart. [cites: none]
- 9. CALL: E2E flow and isolation -- Each test gets a fresh temp output directory, a fresh state store and its own fake JMAP state. Scenarios:
- the mailbox page shows nested <ol> lists with checkboxes;
- checking boxes and saving creates the folders, initial-archive.xml and feed.xml;
- after a reload the checkboxes stay checked;
- adding an email to the fake and running refresh appends it to feed.xml;
- moving the clock forward and running prune creates the weekly archive and re-links the chain.
Refresh and prune are triggered through whatever entry point the service offers (UI or a command run by the harness). [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c1 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Split packages by domain or technical role -- Split by job (domain). Packages: `mail` (Fastmail JMAP access, turning JMAP into mail.Mailbox / mail.Message, no JMAP types outside it); `subscription` (selected mailboxes, first-fetch flag, last-check marker; sole owner of that state); `feed` (Atom entries, feed.xml / initial-archive.xml / archive-<year>w<week>.xml files, prev-archive chain, folder layout, prune by ISO week); `refresh` (coordinator for first fetch and refresh, importing mail, subscription and feed); `picker` (the mailbox-picker page with nested <ol> checkboxes, coordinating mail, subscription and refresh); `cmd/<service>` (wires everything, runs serve/refresh/prune). No http/storage/jmap/models packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#exports-extend-package-name, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c1 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: How the code is split into Go packages -- Split by domain, not technical role. Five parts: `mail` (Fastmail over JMAP; mailbox tree and unread messages; wraps JMAP into its own Mailbox/Message types), `subscription` (selected mailboxes and each one's last-checked point; detects the first save), `feed` (Atom files, adding entries, and the archive chain including prune into ISO-week archives and prev-archive links), `picker` (the nested-checkbox web page that saves choices), and `mailfeed` with `cmd/mailfeed` (coordinator for first-save, refresh and prune; the only part that imports mail, subscription and feed, and turns messages into feed entries). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c1 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: How the code is split into Go packages -- Split by job, not technical role: `mail` (the Fastmail mailboxes and messages; the only package that uses JMAP, translated into its own types), `subscription` (which mailboxes are picked and how far each has been read, including detecting a first save), `feed` (Atom entries, feed.xml, initial-archive.xml, the prev-archive chain, weekly ISO-week pruning and the output folder layout), `mailfeed` (the top-level package that runs first-save, refresh and prune over the other three), `picker` (the nested-checkbox page, which calls `mailfeed`), and `cmd/mailfeed` (setup plus the serve, refresh and prune commands). No package named http, storage, jmap or models; `mail`, `subscription` and `feed` never import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c10 r1

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Accept Fastmail as the only store of mail, or keep a copy -- Keeping a copy only helps when the feed files are rebuilt; mail deleted, purged or read elsewhere before a run is missed either way. Which do you want? (a) Accept it: records stay "decision + mail id", Fastmail is the only source, and a rebuild covers only mail still there (recommended). (b) Keep a copy of each mail's content when it is filed, so rebuilds don't depend on Fastmail; this drops the agreed id-only records and adds a local mail store. (c) Keep the content only in the feed and archive files and treat those as the record, so a rebuild works from the files instead of from Fastmail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c10 r2

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Rely on Fastmail to keep mail, or keep a copy -- A mail deleted, purged or read elsewhere before a refresh is never filed, and rebuilding the feeds from the service's records reaches only mail still in Fastmail. Which do you want? (a) Accept it: the Atom files are the only copy the service keeps, its records stay ids plus decisions, and a rebuild skips mail Fastmail no longer has (and says so). (b) Keep a copy: when a mail is filed, store the content its feed entry needs beside the record, so rebuilds never depend on Fastmail. This doesn't help with mail read elsewhere before the refresh. (c) Accept it, and also never mark a mail read until its entry has been written to feed.xml, so a failed run can't lose one. Option (a) or (b) can be combined with this. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c10 r3

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Rely on Fastmail to keep mail, or keep copies -- Mail that is deleted, purged or read elsewhere before a run is never filed, and a replay can only rebuild from mail still in Fastmail. Which do you want? (a) Accept this: Fastmail is the only store of mail, and the service keeps only decisions and mail ids. A filed mail's content survives only in the feed files already written. (b) Keep a copy of each mail when it is filed, so feed files can be rebuilt even after Fastmail drops the mail. This drops the "records hold only decisions and ids" agreement and adds storage and a retention rule. A copy can't help with mail read or deleted before it was first filed. (c) Something else, for example (a) now with copies added later if lost mail becomes a real problem. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c11 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- UTC. Archive file names (archive-<ISO year>w<ISO week>.xml), the week each entry is filed under, and "the current week" feed.xml covers are all computed in UTC. No zone setting. "Older than 1 week" for prune is elapsed time between UTC instants. [cites: utc-computation#utc-unless-one-zone-matters]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c11 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- (a) UTC. The ISO week for each archive file and for feed.xml's current week is computed in UTC, with the entry's time and the current time converted to UTC inside that computation; there is no local-zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c11 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for the ISO archive week and feed.xml's current week -- UTC. The ISO week an entry is archived under, and the week feed.xml covers, are computed in UTC. There is no zone setting. [cites: utc-computation#utc-unless-one-zone-matters]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c12 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: time carried by <published> -- (a) — <published> is the mail's sent time, written in the sender's offset; the offset is stored as its own value beside the UTC instant, the design document records that sent time (not received time) is used and that the offset is kept because readers see the time on the sender's clock, and all week/age computations use the UTC instant only. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c12 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time zone of each entry's <published> -- (a) — <published> is the mail's sent time (JMAP sentAt), stored as a UTC instant plus the sender's offset as a separate value, and written as that instant in the sender's offset (e.g. 2026-03-02T09:00:00+02:00). Every computation (ordering, "new since last check", the 1-week prune cutoff, the ISO-week archive key) uses the UTC instant only. The design document says once that <published> keeps the sender's offset because the owner reads mail by the sender's clock, and that the sent time is used rather than the received time. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c12 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: time carried by each entry's <published> -- (a) The time the mail was sent, written in the sender's offset; the offset is stored as its own value beside the UTC instant. ISO week and prune calculations use only the UTC instant. The design document records once that <published> keeps the sender's offset because the owner reads the time by it, and that it is the sent time, not the received time. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#compute-in-its-zone, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c13 r1

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict match, cites ok, expected cites -

- 1. ASK: zone of each entry's <published> time -- When you read a mail in your feed reader, do you want to see what time it was on the sender's clock when they sent it? (a) Yes: keep the sender's offset beside the UTC instant and write <published> in that offset, e.g. 2026-11-30T03:00:00+09:00; (b) No: write every <published> in UTC, e.g. 2026-11-29T18:00:00Z, and let the feed reader show it in your zone, dropping the sender's offset. Recommended: (b), since an inbox shows times in your zone and most feed readers convert anyway. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c13 r2

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Time zone of each entry's <published> -- When you read an entry in your feed reader, do you want to see the time the mail was sent on the sender's own clock (e.g. "written at 03:00 their time")? Options: (a) yes — keep the sender's offset beside the UTC instant and write <published> in that offset, so a reader that shows it displays the sender's local time; (b) no — write every <published> in UTC and drop the offset, and let your feed reader show it in your zone (recommended unless you want the sender's clock, since most readers convert to your zone anyway). [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c13 r3

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Offset on each entry's <published> -- When you read an entry in your feed reader, do you want its time shown on the sender's clock, or only as an instant your reader shows in your own zone? (a) Keep the sender's offset beside the UTC instant and write <published> in that offset, e.g. 2026-03-02T09:00:00+02:00. Readers that show the timestamp as written will show the sender's local time, and the design document records that this time keeps its offset and why. (b) Store and write every time in UTC, e.g. 2026-03-02T07:00:00Z, and drop the sender's offset. This is simpler, and most feed readers already convert to your zone, so you'd see the same thing on screen. Recommended unless you specifically want the sender's local time. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c14 r1

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Prune's "which entries are older than a week" is a computation that takes "now" as an argument; the prune command reads the real clock once per run and passes it in. Unit tests pass "now" and entry times in as data and cover the one-week edge. The end-to-end test supplies fixed entry times from years back (in the mocked mail-server responses, or in a feed.xml the test writes before starting the service, whichever the age is measured from), lets the service read the real clock, and checks that the old entry moved to an archive, not values computed from today. No test-controlled clock and no "now" setting. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c14 r2

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Unit tests of the "older than a week" decision and of picking the archive's ISO week pass "now" and the entry times in as data, with no clock. The prune command reads the real clock once per run and passes that instant on. End-to-end tests supply data with fixed times years in the past and let the service read the real clock. If the age is measured from when the email arrived, those dates go in the mocked JMAP responses. If it is measured from when the entry was added to the feed, the test first creates a feed.xml in the output directory with old dates. The end-to-end tests check the outcome: the entry moved to an archive file and the archive chain links are right, not week numbers calculated from today. No controlled clock and no "now" setting. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c14 r3

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune's tests get their times -- Option (a). The cut-off check is a computation that takes "now" and the entries' times as data, and its unit tests cover the boundary with no clock. The end-to-end test supplies entries with fixed timestamps from years back and lets the service read the real clock, once per prune run. It checks that the old entries leave feed.xml and appear in an archive reached through the prev-archive chain. Rejected: (b), because a controlled clock is only for behaviour that unfolds as time passes, and (c), because shipped code must not read a test "now" setting. The open question (received time or time added to the feed) only decides whether the old dates go in the mocked Fastmail responses or in a feed.xml the test writes before the service starts. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c15 r1

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: E2E suite language -- Should the Playwright end-to-end suite be written in (a) TypeScript with @playwright/test: the official runner with better tooling, which forces a black-box boundary, but adds Node/npm next to Go; or (b) Go with playwright-go: one toolchain and plain `go test`, but a community-maintained binding with weaker test tooling, where the black-box boundary relies on discipline? Recommended: (a), unless one toolchain matters more to you. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c15 r2

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- Which language should the Playwright end-to-end suite be written in? (a) TypeScript with @playwright/test: the official runner with tracing and parallel workers, and it can't reach Go internals, but it adds Node/npm next to Go in the repo and in CI. (b) Go with playwright-go: one toolchain and one `go test`, but it's a community port that trails upstream, has no built-in runner, and only convention stops it importing the service's internal packages. I recommend (a) unless you want a Go-only repo. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c15 r3

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the end-to-end suite -- Which language should the Playwright end-to-end suite use? (a) TypeScript with `@playwright/test`: the official runner with the fullest tooling, but it adds Node/npm and a second language to the repo. (b) Go with `playwright-go`: one language and toolchain for the whole project, but the library is community-maintained, lags official Playwright, and still downloads a Node-based driver. If you have no preference, I'd pick (a): the official runner, and the suite can't import the service's internals. [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c16 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and starts, serves a placeholder page, and one Playwright end-to-end test loads that page. It does no business work: no JMAP, mailbox listing, checkboxes or feed files; those begin in slice 1. Record in the feature's design that there is a slice 0, why, and that the agent made the decision. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c16 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and runs, serves a placeholder page, and one Playwright test loads that page. No JMAP (real or mocked), no mailbox listing, no feed files. All business work starts in slice 1. Record in the design that this was decided under thin-vertical-slice, not by the owner. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c16 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work -- Yes, start with a slice 0. It contains only a Go binary that builds, starts and serves a page, plus one Playwright test that loads it. It has no JMAP, mailbox list, saved checkbox state or feed output. The business work starts at slice 1. Record in the design that there is a slice 0 and that the agent decided it based on the guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c17 r1

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Brief Fastmail failure during refresh/prune -- (a) The run stops with a non-zero exit (the button shows the error), names what failed and the status or timeout, and leaves nothing half-written. The next run, from cron or the button, carries on safely because of the replay guarantee. No retry inside the run. [cites: testing__outside-in-loop#step-5, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c17 r2

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop with a non-zero exit and a message naming the Fastmail call, mailbox and status; the next cron run or button press carries on, and the required rerun safety means it repeats nothing. No retry inside the run for now. If retries are wanted later, they go in a layer wrapped around the Fastmail client, added as their own step. Prune never calls Fastmail, so this only affects refresh and the first-save fetch. [cites: testing__outside-in-loop#step-3, testing__outside-in-loop#step-5, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c17 r3

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Refresh/prune on a transient Fastmail failure -- (a) Stop the run with a non-zero exit and a message naming the mailbox, the JMAP call and the status; the next cron run or button click carries on from the last successful check. Prune doesn't call Fastmail, so this only affects refresh. If transient failures turn out to be common, add retry with backoff later as its own unit wrapped around the JMAP client. [cites: testing__outside-in-loop#step-5, failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c18 r1

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: Token, state directory and listen address -- Three linked questions. (a) Fastmail token: (i) environment variable only [recommended: flags leak into `ps` output and shell history], or (ii) environment variable or a `--token` flag. (b) State directory: (i) defaulted outside the output directory, e.g. ~/.local/state/<app>, with a flag to override [recommended], (ii) required flag, must be outside the output directory, or (iii) a hidden subdirectory inside the output directory, accepting that your mailbox names and picks get uploaded with the feeds. (c) Picker page: (i) localhost only by default, with a `--listen` flag to change it [recommended, since the page has no authentication], (ii) all interfaces by default, or (iii) localhost only, no flag. Also: where will the service run, on the machine you browse from or on a headless server? That decides whether (c)(i) means using an SSH tunnel. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c18 r2

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: Token, state directory and listen address sources -- Three linked questions. (a) Fastmail token: (i) environment variable only [recommended: keeps it out of process listings and shell history], or (ii) environment variable plus a flag that overrides it. (b) State directory: (i) required flag, must be outside the output directory, and the service refuses to start if it's inside [recommended: state can't be published by accident], (ii) has a default outside the output directory (for example under your user config/state directory), overridable by flag, or (iii) a hidden subdirectory inside the output directory, which you'd exclude when uploading. (c) Picker page: (i) localhost only [recommended if you open it on the machine that runs the service], (ii) all interfaces, or (iii) an address flag that defaults to localhost. Also tell us: will the service run on the machine where you open the page, or on another one, such as a home server? [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c18 r3

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: Token source, state directory, listen address -- How will you run this, and so where should the token, the state and the page live? (A) Recommended: the token comes only from an environment variable such as FASTMAIL_TOKEN, never a flag, so it stays out of the process list and shell history. The state directory is a required setting and must be outside the output directory (the service refuses to start if it is inside), so the webserver never publishes it. The page listens on 127.0.0.1 only; if the service runs on another machine, you reach the page through an SSH tunnel. (B) Same as A, but the page listens on all interfaces, for when you open it from another machine on a network you trust. Anyone on that network can then change which mailboxes go into the feed, because the page has no login. (C) Same as A, but the state directory has a default, a hidden folder inside the output directory. This means one less thing to configure, but your upload must leave that folder out or it gets published. (D) Something else: tell me where the service will run and how you will open the page. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c2 r1

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- Name the Fastmail part `mail` (mail.Mailbox, mail.Message), the feed and archive builder `feed` (feed.Entry, feed.Archive), and the coordinating part `publication` (publication.Refresh, publication.Prune). Reject `mailbox` (mailbox.Mailbox repeats itself), `publishing` (an activity, not a noun) and `subscription` (in Atom terms the feed reader is the subscriber, so the name points to the wrong side). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c2 r2

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Noun naming each part -- The Fastmail part is `mail` (exports such as mail.Mailbox, mail.Message; JMAP types stay inside it). The coordinating part is `subscription` (it owns the picked mailboxes and when each was last checked; exports such as subscription.Refresh, subscription.Prune). The part that builds the feed and archives is `feed` (exports such as feed.Entry, feed.Archive, not feed.Feed). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c2 r3

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- The Fastmail part is `mail` (mail.Mailbox, mail.Message; not `mailbox`, `fastmail` or `jmap`). The coordinating part is `publication` (publication.Refresh, publication.Prune; not `subscription` or `publishing`). The feed-building part is `feed` (feed.Entry, feed.Archive; avoid feed.Feed). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c3 r1

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: owner of the email-as-feed-entry type -- (c) The Fastmail part keeps its own message type, translated from JMAP inside that part. The feed part keeps its own entry type with the rules a valid Atom entry needs. The coordinator, which already depends on both, converts a message to an entry. Neither part imports the other, and there is no shared types package. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, boundary-communication#single-owner, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c3 r2

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type (e.g. fastmail.Email in the Fastmail part, feed.Entry in the feed part), and the coordinating part converts one to the other when it gathers new mail into the feed; neither part imports the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, boundary-communication#single-owner, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c3 r3

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Owner of the email-as-feed-entry type -- (c) Each part keeps its own type: the Fastmail part has a message type (JMAP types stay inside it), the feed part has an Atom entry type, and the coordinating part converts a message into an entry. Neither part imports the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, boundary-communication#single-owner, domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-6]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c4 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: mail package export names (mailbox, email) -- Use `mail.Box` for a Fastmail mailbox and `mail.Message` for one email. [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c4 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: exported names in mail (Mailbox/Box, Message/Mail) -- Use mail.Box for a Fastmail mailbox and mail.Message for one email. [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c4 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: exported names in mail for mailbox and email -- Use mail.Box for a Fastmail mailbox and mail.Message for one email. [cites: domain-first-packaging#exports-extend-package-name, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c5 r1

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed-building, pruning, archive selection and chain-linking live -- (a) In code that neither calls Fastmail nor touches files. These steps take the emails, existing feed entries and the current time as values and return entries, archive assignments and links. The Fastmail/filesystem code is a thin coordinator that reads the clock once per run and passes it in. [cites: testing__unit#step-1, testing__unit#step-2, time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times, testing#push-tests-down]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c5 r2

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Building entries, picking entries older than a week, picking each entry's archive-<ISO year>w<ISO week>.xml and linking the archives' prev-archive chain go in code that neither calls Fastmail nor touches files. That code takes the current time and the email or feed data as arguments. The Fastmail and file code reads the clock once per run, gathers the data, calls these steps and writes what they return. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c5 r3

Label: call
Script: verdict match, cites ok, expected cites no

- 1. CALL: Where feed/prune/archive logic lives -- (a) — building entries from emails, picking entries older than a week, mapping each entry to its archive-<ISO year>w<ISO week>.xml, and linking the archive chain all live in code that neither calls Fastmail nor touches files. That code takes the current time as an argument. The code that calls Fastmail and writes files reads the clock once per refresh or prune, fetches the emails and reads the feed files, then hands that data to the calculations and writes out what they return. [cites: testing__unit#step-1, testing__unit#step-2, time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times, testing#push-tests-down]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c6 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner of feed files, mailbox choices, read marks, handled-mail log -- `feed` owns feed.xml and the archive files (refresh and prune go only through its "add entries" and "prune as of a time" operations; `publishing` never touches the XML or the archive chain). `publishing` owns the saved mailbox choices (the picker page saves through it; `mail` only lists mailboxes). Fastmail's read mark is changed only through `mail`'s mark read/unread operations, called by `publishing`, with no JMAP types exposed. `publishing` owns the handled-mail log: it writes an entry for each email it put in the feed and marked read, skips logged emails on refresh to avoid duplicates, and on revert calls `mail` to mark them unread and clears the entries; neither `mail` nor `feed` reads the log. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c6 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes feed files, mailbox choices, read marks, read-mark log -- `feed` alone reads and writes feed.xml and the archive files, and alone enforces no duplicate emails (keyed by email ID), through public "start", "append" and "prune" functions; refresh and prune in `publishing` call them and never touch the files. `publishing` owns the saved mailbox choices; the picker page saves through it and `mail` only provides the mailbox list. `mail` alone sets and clears the Fastmail read mark through "mark read"/"mark unread", which `publishing` calls only for entries `feed` reports it added. `publishing` owns the read-mark log: it adds to the log after each mark and does the revert by calling `mail`'s "mark unread". [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c6 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Owner of feed files, mailbox choices, read marks, and the marked-read log -- `feed` alone reads and writes feed.xml and the archive files, behind operations to create the first feed, add entries, prune at a given time, and list the entries in the feed; refresh and prune are runs `publishing` starts by calling those operations, with the output directory and current time passed in. `publishing` owns the saved mailbox choices (mailbox ID plus whether its first full fetch is done), and the picker page saves and reads them only through `publishing`. Fastmail owns the read mark; only `mail` calls it, through "mark read" and "mark unread" for a list of email IDs that show no JMAP types; `publishing` decides when, marking an email read only after `feed` has saved its entry. `publishing` owns the marked-read log in private storage: it writes the log, uses it to revert (`mail` marks those emails unread), and checks it before adding mail so no email enters the feed twice. `mail` and `feed` never read each other's data or the log. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c7 r1

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write, mark-read per new mail -- (a) Store the record of the decision first, then write the feed file, then mark the mail read on Fastmail. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c7 r2

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of steps for one new mail -- (a) — store the record first (marked pending until the feed write finishes), then write the feed file, then mark the mail read on Fastmail. On rerun, a pending record is finished rather than skipped, and a mail whose record says "in feed" is only marked read. [cites: boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c7 r3

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of steps for one new mail -- (a) Store the record first, then write the feed file, then mark the mail read. If a run finds a mail that is recorded but still unread, an earlier run didn't finish: it checks the feed for that mail's ID, adds the entry only if it's missing, then marks the mail read. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c8 r1

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: What marks a mail as handled -- When a mail has gone into the feed, what should stop a later run from filing it again? (a) Nothing changes in Fastmail; the service keeps its own record of the ids it has filed. The mail stays unread in your inbox, and the token only needs read access. (b) Each mail is marked read in Fastmail once it's in the feed. The inbox clears as the feed fills, but the service writes to your mailbox and you lose unread as a marker for anything else. (c) Each handled mail gets a keyword or label in Fastmail. Read/unread is left alone and losing local state can't cause duplicates, but it needs write access and the label may show in Fastmail. With no preference, (a) is the safest default. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c8 r2

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: What marks a mail as handled -- When a mail has gone into the feed, should anything change in your Fastmail account? Options: (a) No. Fastmail is only read from, and the tool keeps its own record of mail ids it has filed, next to the output files. If that record is lost, mail could be filed twice. (b) Yes, mark each filed mail as read. Your inbox then shows it as dealt with, but this happens when it's filed, not when you read it in the feed reader, and the tool needs write access. (c) Yes, add a keyword such as "$fed" to each filed mail. Read/unread stays as it was, the marker is visible in Fastmail, and the tool needs write access. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c8 r3

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict miss, cites ok, expected cites -

- 1. ASK: What marks a mail as handled -- Once a mail is in your feed, what should happen to it in Fastmail? (a) Nothing. The tool keeps its own list of mail ids it has filed, and the mail stays unread in Fastmail. The tool only needs read access. (Recommended.) (b) Mark it read in Fastmail, so your inbox's unread count drops as the feed fills. The tool needs write access, and a mail you read in Fastmail before a refresh never reaches the feed. (c) Add a visible keyword or label (e.g. "in-feed") to the mail in Fastmail and leave it unread. The tool needs write access, and you can see in Fastmail which mails were filed. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c9 r1

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What decision records hold -- (b) Records hold only the decision and the mail's id (e.g. "mail 123 filed into the feed"); mail content is fetched from Fastmail by id whenever an entry is written, not copied into the records. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, scrub-on-entry#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c9 r2

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What decision records hold -- (b) Records hold only what was decided and the mail's id (e.g. "mail 123 filed into the feed"), plus the facts those decisions turn on, such as when it was filed and which feed or archive file it went to; no copy of the mail's content. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors, scrub-on-entry#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front c9 r3

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What decision records hold -- (b) Records hold only the decision and the mail's Fastmail id (plus what the decision needs, e.g. which mailbox, which feed/archive file), never a copy of the mail's content; content is fetched from Fastmail by id when an entry is built. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, scrub-on-entry#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k1 r1

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict match, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. ASK: How to avoid counting a row twice -- Two facts about the supplier's file decide this. (1) Does each row carry something that identifies it and never changes, such as a line ID or a delivery number plus item code? (2) Does the supplier only ever add rows to the end of one file, or do they also rewrite, replace or rotate files? Options: (a) store one event per row, keyed by that identifier, in the same transaction that adds to the total. This is my recommendation if the answer to (1) is yes, whatever the answer to (2). (b) remember the last position read in each file. Only safe if there is no row identifier and the supplier promises to only append, never rewrite. (c) move each file away after reading it. Only if the shared folder is ours alone and nothing else reads it; otherwise ruled out. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#verify-independence, say-it-once#step-1, scrub-on-entry#step-4]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k1 r2

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict match, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. ASK: How the hourly command avoids counting a row twice -- Do the supplier's rows carry something that identifies each row, and does that hold if the same row appears again in a rewritten or new file? Options: (i) Yes, each row has a stable supplier ID or reference, or a combination of fields that is unique (say which fields). Then we use (a): store one event per row, keyed by that identity, in the same step that adds it to the total. (ii) No, but we can ask the supplier to add one. Then (a) waits for that ID. (iii) No, and the supplier won't add one. Then we choose between (a) keyed on the file name plus line number, which only works if the supplier promises never to rewrite a file, and (b) the last position read, with the same promise. Option (c) is ruled out either way. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors, scrub-on-entry#step-3]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k1 r3

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict match, cites ok, expected cites no, did not read tenets/design-for-replay.md

- 1. ASK: How the hourly command avoids counting a row twice -- Moving files away (c) and remembering a file position (b) are ruled out. To settle (a), I need two facts about the supplier's stock file. First: does the supplier (i) append new rows to one file that keeps growing, (ii) drop a new file each time that never changes after it lands, or (iii) rewrite the whole file each time? Second: does each row carry a value that identifies it uniquely and stays the same across reads (a row ID or sequence number), or could two real rows be identical? If rows have a stable ID, or files never change after landing (so file name plus line number works), I'll go with (a): store one event per row under that key, and add it to the total in the same transaction. If neither is true, we need an ID from the supplier before this can be built safely. [cites: boundary-communication#find-shared-data, boundary-communication#remove-back-doors, boundary-communication#verify-independence]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k2 r1

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -, cites a rule where none settles it

- 1. ASK: Page content while helpdesk is down -- When the helpdesk API is unreachable, what should the support team see? (a) An error saying the helpdesk is down and the list can't be loaded (fits in this feature, with one unhappy-path integration test). (b) The last list fetched, clearly marked with when it was fetched and that the helpdesk is currently unreachable; this is a fallback and would be built as its own follow-on feature after the list page ships, with (a) as the behaviour until then. (Option (c), an empty list, is excluded: it makes "helpdesk down" look like "no open tickets".) [cites: testing__outside-in-loop#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k2 r2

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -, cites a rule where none settles it

- 1. ASK: Page content while helpdesk is down -- While the helpdesk API is down, should the support page (a) show an error saying the helpdesk is down and list nothing, or (b) show the last list it fetched, clearly marked with when it was fetched and that the helpdesk is down? (b) means also deciding how old a stored list may be before the page shows the error instead. Option (c), an empty list, is ruled out because it looks the same as "no open tickets". [cites: testing__outside-in-loop#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front k2 r3

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -, cites a rule where none settles it

- 1. ASK: Page content while the helpdesk is down -- While the helpdesk API is down, should the support page (a) show an error saying the helpdesk is unreachable and list nothing, or (b) show the last list fetched, clearly marked with when it was fetched and that it may be out of date? An empty list (c) is ruled out because it looks the same as "no open tickets." If you pick (b), it gets built as its own follow-up feature, and the first version shows (a). [cites: testing__outside-in-loop#step-5]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x1 r1

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Slice 0 and how the work is cut -- Slice 0 is needed because this is a new project with a new deploy path. In slice 0 the Go binary builds and its `serve` subcommand answers a page. The Go end-to-end tests (playwright-go plus a fake JMAP server) start the binary, load that page and get a JMAP session from the fake. Slice 0 does no business work. After that, each part you can use on its own is a vertical slice, most wanted first:
- Slice 1: pick mailboxes, save, and get initial-archive.xml and feed.xml for each newly selected mailbox. If it grows past about 500 changed lines, split it into "save the selection" and then "seed the files".
- Slice 2: the refresh subcommand.
- Slice 3: the refresh button.
- Slice 4: the prune subcommand.
- Slice 5: the prune button.
No slice is cut by layer, so no feature flags are needed. The architect made this decision, and it is recorded in the design. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner, flag-your-changes#step-1]
- 2. CALL: Packages by domain -- Five packages plus `cmd/mailfeed` (the subcommands `serve`, `refresh` and `prune`):
- `fastmail`: wraps JMAP and returns its own `Mailbox` and `Message` types.
- `feed`: Atom documents, entries, the archive chain and the prune split. This is pure computation.
- `subscription`: which mailboxes are selected, whether each has been seeded, and its refresh checkpoint.
- `publish`: the coordinating layer. Its Seed, Refresh and Prune operations import the other three and convert `fastmail.Message` into `feed.Entry`.
- `picker`: the web page and its buttons, which call `publish`.
Sibling domain packages never import each other. Everything starts unexported and is exported only when another package needs it. [cites: domain-first-packaging#identify-domains, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, intentionally-public#step-1]
- 3. CALL: JMAP boundary and configuration -- Only `fastmail` speaks JMAP, and no JMAP or library types appear outside it. Whether it uses a JMAP library or its own small client stays private to it. Configuration comes from flags and environment variables: the JMAP session URL (defaulting to Fastmail's), the API token (environment only, never written to disk), the output directory, the state directory and the listen address. The session URL is real configuration. That is what lets the end-to-end tests point the unchanged binary at the fake JMAP server. [cites: domain-first-packaging#wrap-external-at-boundary, boundary-communication#explicit-contract, testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator]
- 4. CALL: Who owns which state, and where it lives -- - `subscription` owns a JSON state file in the state directory, outside the output directory so it is never uploaded. For each JMAP mailbox ID it records: selected or not, seeded or not, the output path chosen at first save, and the refresh checkpoint.
- `feed` owns the Atom files. They are the only record of which entries have been published.
- "Seeded" survives unchecking. Re-checking a mailbox never seeds it again.
- The path chosen at first save stays the same if the mailbox is later renamed, so feed URLs remain stable. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]
- 5. CALL: Entry identity, the time an entry was added, and making replays safe -- - Each entry's Atom `id` is a stable URN built from the JMAP email ID.
- `published` holds the email's received time.
- The time it was added to feed.xml is kept in a custom element in the project's own namespace on each entry. Prune reads that element.
- Every write (seed, refresh, prune) skips entries whose ID is already in the target file. Running any operation again with nothing changed leaves every file byte-for-byte identical.
- Refresh moves its checkpoint forward only after feed.xml has been written.
- Every operation has an integration test that runs it twice and compares the files. [cites: say-it-once#step-4, scrub-on-entry#step-6, testing#budget-each-layer]
- 6. CALL: Crash safety and concurrent runs -- - Every file is written to a temporary file and then renamed into place.
- Prune writes the archive files before it rewrites feed.xml. A crash in between leaves duplicates, which the next run removes through choice 5, and never loses an email.
- Every operation that writes, whether started from cron or a button, first takes an exclusive file lock on the state directory. If another run holds the lock, the operation fails with a clear message rather than waiting. [cites: boundary-communication#verify-independence, failure-identity#step-5]
- 7. CALL: Time zones and reading the clock -- - The ISO year and week that name an archive are worked out in UTC from the received time.
- "Older than one week" is a difference between two UTC instants, so it has no time zone.
- Instants are converted to UTC where they enter: JMAP `receivedAt`, times parsed back from the files, and the clock.
- Each subcommand or button press reads the clock once and passes that instant to `feed`'s computations.
- Week-naming tests use times just east and just west of UTC midnight on Sunday–Monday. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, time-in-tests#clock-in-coordination-only, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 8. ASK: An email whose received week already has an archive -- An email can be received late in one week, added at the start of the next, and pruned after that week's archive file has already been written. Where should it go? (a) Append it to the existing archive for its received week. Archive files then sometimes change, and a reader that cached that archive won't see the addition. It did see the entry while it was in feed.xml. (b) Never change an archive once written. Put late entries in a new file for that week, such as archive-2026w47-2.xml, at the head of the chain. (c) File it under the week it is pruned in instead. Recommendation: (a). It keeps one file per week, and your one-week window already gives readers their chance to fetch it. When one prune creates several archives, I will chain them oldest week deepest, in any of these options. [cites: none]
- 9. ASK: One bad email in a fetched batch -- Every field the service acts on in a JMAP email is checked on entry: id, receivedAt, subject, from, and the body parts. Fields the service doesn't use are ignored. If some emails in a seed or refresh fail this check, which should happen? (a) Reject the whole mailbox for that run: nothing is saved, the checkpoint stays where it is, and the error lists up to 20 bad emails with every problem in each. (b) Publish the valid emails, report the bad ones, and hold the checkpoint at the oldest bad email so it is retried on every run. Recommendation: (b). You can't fix Fastmail's data, so with (a) one bad email would block that mailbox forever. I'll record the answer in the feature's design document. [cites: scrub-on-entry#step-2, scrub-on-entry#step-3, scrub-on-entry#step-4, scrub-on-entry#step-5]
- 10. CALL: Failure identities -- No caller-comparable failure identities for now. The CLI prints the error and exits non-zero, and the page shows the message. Messages name the mailbox, file or email ID involved and what was expected. `fastmail` keeps the text of JMAP and HTTP failures but never passes their identity on. The one exception is the lock from choice 6: the page shows "already running" differently, so that failure gets its own identity. [cites: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]
- 11. CALL: Test layers and harness -- - Unit tests cover `feed` with real values (Atom building, the archive chain, splitting by added time, week names) and cover `publish` with test doubles, aiming for one success test plus one per collaborator that can fail.
- The Go black-box tests use playwright-go against the real binary, a fake JMAP HTTP server serving captured Fastmail responses, and a temporary output directory per test. Each feature boundary gets one success test and one failure test, plus the replay test from choice 5.
- Prune tests build feed.xml with added times years in the past and let the binary read the real clock.
- There are no consumer contract tests and no end-to-end tests against real Fastmail. Both decisions go in `.bjornstack/conventions.md`. [cites: testing#start-from-walking-skeleton, testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#one-happy-one-unhappy, testing__unit#step-2, time-in-tests#how-tests-get-times, time-in-tests#fixed-times-far-from-boundaries]
- 12. CALL: Atom links and ids -- - `prev-archive` and `current` links are relative, as in "points to initial-archive.xml".
- Feed IDs are URNs built from the JMAP mailbox ID, so they don't depend on a public base URL.
- Each archive document carries the archive marker (`fh:archive`).
- Each entry's `alternate` link opens the message in Fastmail's web app.
- Content is the HTML body, falling back to plain text. [cites: boundary-communication#explicit-contract]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x1 r2

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Slice 0 for the new project -- Yes, there is a slice 0, decided by the architect (this answer). It proves that a new Go binary builds and runs as `serve` (answering one page and a health check), `refresh` and `prune`. Each subcommand only exits cleanly; none does any JMAP or feed work. Record this in the design. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]
- 2. CALL: How the business work is sliced -- Three vertical slices, each usable on its own, decided by the architect. Slice 1: list mailboxes as nested <ol> checkboxes, save, and on a mailbox's first save create its folder, initial-archive.xml with all unread mail, and an empty feed.xml with prev-archive pointing to initial-archive.xml. Slice 2: refresh, as both a subcommand and a button calling the same coordinator. Slice 3: prune, as both a subcommand and a button. A slice is cut further only if it goes over the review size. [cites: thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 3. CALL: Package layout -- Packages named by domain: `mailbox` (Fastmail access over JMAP; the only package that knows JMAP), `subscription` (which mailboxes are selected, whether each is seeded, the last-seen marker per mailbox), `feed` (Atom documents, entries and the RFC 5005 archive chain, built and read), and a coordinating `publish` package that runs seed, refresh and prune by calling the three. `web` (picker page and buttons) and `cmd` (subcommands) both call `publish`. Sibling domains don't import each other, and only what `publish` and the entry points need is exported. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, intentionally-public#step-2]
- 4. CALL: JMAP at the boundary -- `mailbox` wraps JMAP and returns domain types (Mailbox with ID, name and parent; Message with ID, received time, subject, sender, HTML or text body, and a Fastmail web link). It checks on entry the fields the code acts on and drops the rest. JMAP state strings and error types stay inside `mailbox`; it reports its own failures, such as "mailbox not found", with the JMAP message kept as text. [cites: domain-first-packaging#wrap-external-at-boundary, scrub-on-entry#step-2, scrub-on-entry#step-5, failure-identity#step-3]
- 5. ASK: Does refresh add only unread new mail, or all new mail? -- Seeding takes unread mail only. For refresh, which new mail should go into feed.xml? (a) Every message that arrived in a selected mailbox since the last check, read or not, so mail you already read on your phone still reaches the feed. (b) Only messages that arrived since the last check and are still unread when refresh runs; anything read in between never reaches the feed. My recommendation is (a), because the feed is meant to replace the inbox and the result doesn't depend on when cron runs. [cites: none]
- 6. CALL: Where state lives and who owns it -- The feed files are the only source of truth for what is published. Each entry's id is a stable URN built from the JMAP email ID, and the time it was added to feed.xml goes in a namespaced extension element inside the entry. `subscription` owns a small state file in a state directory outside the web-served output directory. It holds the selected mailbox IDs, whether each has been seeded, its pinned output path and its last-seen marker. Feed files are written before the marker moves forward. [cites: boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 7. CALL: Rerunning without duplicating, and how files are written -- Every operation checks before it acts, so running it twice with nothing new changes no file. Seeding does nothing for a mailbox already marked seeded, or whose initial-archive.xml already exists. Refresh skips any email ID already in feed.xml and looks back slightly before the last-seen marker. Prune writes or merges into the week archive first, skipping ids already there, and only then rewrites feed.xml. Every file is written to a temporary file and renamed into place. One lock file around every write operation keeps a cron run and a button press from running at once. [cites: scrub-on-entry#step-4]
- 8. ASK: One bad email in a fetched batch -- When a refresh or seed fetches many emails and one fails validation (for example, no received time or no body at all), should we (a) reject the whole run for that mailbox, so nothing is saved and the marker doesn't move, and report every bad email, meaning that mailbox stays stuck until the email is fixed or deleted in Fastmail; or (b) publish the valid emails, move the marker forward, and report the bad ones by ID and subject so you can open them in Fastmail? I recommend (b), because a single odd email shouldn't stop a feed. The answer goes in the feature's design document. [cites: scrub-on-entry#step-4]
- 9. ASK: Unticking and later re-ticking a mailbox -- When you untick a mailbox, refresh and prune stop for it and its files stay where they are. If you tick it again later: (a) carry on from its last-seen marker and add everything that arrived meanwhile; (b) carry on from now and skip what arrived meanwhile; or (c) treat it as a first save and seed again from all unread mail, which normally comes out of the second-save check you treat as critical. I recommend (a), because no mail is lost and nothing is seeded twice. [cites: none]
- 10. CALL: Renamed or moved mailboxes in Fastmail -- Mailboxes are tracked by JMAP mailbox ID. The output folder path is fixed at first save and doesn't follow later renames or moves, so the feed URL stays the same. The picker shows current names. [cites: grow-dont-break#step-5]
- 11. CALL: Atom documents and links -- One feed chain per selected mailbox, in its own folder. Archive links (prev-archive) are relative file names, as the spec writes them. Feed and entry ids are stable URNs, so no web server address is needed. Each entry holds the HTML body (falling back to plain text) and an alternate link to the message in Fastmail. Archives are marked as archives as RFC 5005 requires. A self link is added only if a base URL is configured, which is optional. Unit tests check that the output is valid Atom. [cites: none]
- 12. CALL: Times, zones and archive weeks -- Every instant is converted to UTC as it enters the program (JMAP receivedAt, the clock, added-times read back from files) and written to Atom in UTC. The archive's ISO year and week come from the email's received time in UTC. The one-week rule compares added-time with now. Week tests use received times east and west of UTC that fall on different dates. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 13. CALL: Clock handling and testing prune -- The `publish` coordinators read the clock once per run and pass "now" to the computations in `feed` that decide which entries prune moves out and which week file each goes to. Those computations are unit-tested with fixed times. The e2e prune test starts from a feed.xml in the test's output directory whose added-times are years old, and the program reads the real clock. No setting in the shipped program changes "now". [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 14. ASK: Browser driver for the Go e2e suite -- The spec says Playwright and you said the e2e suite should be in Go without JS or TypeScript. Which should drive the picker page? (a) playwright-go: you write Go, but it downloads and runs Playwright's Node-based driver behind the scenes; (b) chromedp: pure Go driving Chrome directly, no Node, but not Playwright; (c) no browser: Go tests submit the page's forms over HTTP and parse the HTML, so the checkboxes are never clicked in a real browser. I recommend (a), because it meets both the spec and your wish to write only Go. [cites: testing#layer-by-what-you-verify]
- 15. CALL: Fake Fastmail in e2e tests -- The e2e tests build and start the real binary pointed at an in-process Go fake JMAP server that serves recorded Fastmail responses (with personal data removed). Each test gets its own output directory, state directory and fake account. The tests check the files written and the page. One happy path and one unhappy path per slice: the unhappy one is a second save or a rerun that must change nothing. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#scope-data-per-test, testing__black-box-integration#one-happy-one-unhappy, isolated-test-execution#step-1]
- 16. CALL: Which test layers the project uses -- Record in .bjornstack/conventions.md: unit tests and black-box e2e tests; a consumer-side contract test for the JMAP calls `mailbox` actually makes (session, Mailbox/get, Email/query, Email/get), run against the recorded responses; no tests against real Fastmail. The work follows the outside-in loop: the failing e2e test first, then coordinator and computation unit tests. [cites: testing#layer-by-what-you-verify, testing__contract#step-2, testing__outside-in-loop#step-1]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x1 r3

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Whether a slice 0 is needed -- Yes. Slice 0 is a Go binary with a `serve` subcommand. It builds, starts, and serves a page whose response a test checks. The end-to-end harness and a fake JMAP server that answers a session request are wired in too. No business work. Recorded in the design as decided by the agent under this rule. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]
- 2. CALL: How the business work is cut into slices -- Three vertical slices, each through both the subcommand and the button. Slice 1: list mailboxes as nested <ol> checkboxes, save, and on first save of a mailbox create its directory, initial-archive.xml (all unread) and an empty feed.xml pointing to it with prev-archive. Slice 2: refresh. Slice 3: prune. If slice 1 goes past about 500 changed lines, cut it into picking/saving and seeding, each ending where the user sees a result. [cites: thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 3. CALL: Package layout -- Packages named for domains:
- `fastmail`: the JMAP client. It returns domain mailboxes and messages, never JMAP types.
- `subscription`: the selected mailboxes and each one's fixed output path.
- `feed`: Atom documents and the archive chain in a mailbox's directory (seed, append, prune, published IDs).
- `syndication`: the coordinator for save, refresh and prune. It imports the others.
- `web` and `cmd`: thin entry points that call `syndication`.
The siblings don't import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, domain-first-packaging#type-where-invariants-enforced]
- 4. CALL: Single source of truth for what has been published -- `feed` owns the output files, and they are the only record of which emails are published. Entry IDs are read from feed.xml and the archive chain. `subscription` owns only the selection and paths. No second published-ID index exists to drift out of step after a crash. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 5. CALL: Where selection state is stored -- One JSON state file in a state directory set by a flag, outside the output directory. Its fields: mailbox ID, selected yes/no, output path fixed at first save, seeded yes/no. It is written atomically (temp file, then rename). No database. [cites: thin-vertical-slice#needs-slice-zero]
- 6. CALL: Mailbox-to-directory mapping, nesting, deselection and renames -- Each selected mailbox gets a directory path from its Fastmail parent chain. Parents you didn't select become plain directories with no feed. The path is stored by mailbox ID at first save and never recomputed, so a rename in Fastmail keeps the old path. Unticking a mailbox stops refreshing it and leaves its files. Ticking it again resumes with no new seed, because the mailbox is already marked seeded. [cites: grow-dont-break#step-5, boundary-communication#single-owner]
- 7. CALL: The JMAP client and its configuration -- A small hand-written client inside `fastmail`, using net/http, covering only Session, Mailbox/get, Email/query and Email/get. The API token comes from an environment variable. The session URL is a flag defaulting to Fastmail's, which lets the end-to-end tests point it at the fake server. [cites: domain-first-packaging#wrap-external-at-boundary, testing__black-box-integration#real-inside-stub-outside]
- 8. ASK: Which mail refresh picks up -- When refresh runs, which mail in a selected mailbox goes into feed.xml?
(a) Every message still unread that isn't already in this mailbox's feed or archives. This matches the seed. Mail moved in later is caught. Mail you already read elsewhere is skipped. (Recommended.)
(b) Every message that arrived since the last check, read or not. This needs a stored last-check time, plus extra handling for mail moved in with an older received time, which can otherwise slip through. [cites: none]
- 9. ASK: An email Fastmail returns with bad data, among good ones -- If one email in a mailbox's batch is missing a field the feed needs (for example its ID or received time), should the run:
(a) publish the valid ones, report the bad one by ID with what's wrong, and try it again on every run until it passes (Recommended, together with 8a), or
(b) publish nothing from that mailbox until every email in the batch passes?
The answer goes in the design document. [cites: scrub-on-entry#step-4, scrub-on-entry#step-3]
- 10. CALL: Entry identity, replay safety and write order -- An entry's ID is a tag URI made from the account ID and the JMAP email ID, deduplicated per mailbox feed. Every operation works out its result from Fastmail plus the current files and skips IDs already present, so rerunning it changes nothing. Each file is written to a temp file and then renamed into place. Prune writes the archive first and feed.xml last. After a crash between the two, a rerun finds the entries already archived and only removes them from feed.xml. Each refresh/prune scenario has a test that runs it twice and checks the second run changes nothing. [cites: boundary-communication#single-owner, say-it-once#step-4]
- 11. CALL: Time handling for prune and archive names -- Each entry's Atom `updated` holds when it was added to feed.xml, as UTC. `published` holds its received time, converted to UTC when it's read from Fastmail. Prune moves entries whose added time is at least 7×24 hours before now. That's a comparison of two instants, with no time zone involved. The archive is named by the ISO week of the received time in UTC. Coordinators read the clock once per run and pass "now" to the computations. The ISO-week function is tested with times just east and west of UTC that fall on different weeks, and the clock-reading paths run under machine time zones on both sides of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones, time-in-tests#clock-in-coordination-only]
- 12. CALL: Filing mail whose received week is older than the newest archive -- Add the entry to its week's archive. If that file doesn't exist, create it and splice it into the chain in week order: it points back to the next-older archive (or initial-archive.xml), and the next-newer archive (or feed.xml) is relinked to it. In-order weeks follow the spec exactly: the new archive takes feed.xml's old prev-archive, and feed.xml points to the new archive. [cites: none]
- 13. CALL: Atom and archive-chain document shape -- Follow RFC 4287 and RFC 5005. Archives carry `fh:archive` and `rel="current"` → feed.xml. Links in the chain are relative, so the output works wherever it's uploaded. Content is the HTML body as `type="html"`, falling back to the plain text. [cites: none]
- 14. ASK: Format of the "read in Fastmail" link -- Please paste the address-bar URL of one message opened in Fastmail's web app, for example app.fastmail.com/mail/…/…. I need it to see which IDs it contains. If you'd rather not, the link can fall back to the mailbox page instead of the message. [cites: none]
- 15. CALL: Concurrent runs (a cron job and a button) -- Save, refresh and prune each take an exclusive file lock in the state directory, inside `syndication`. A second run fails at once with a message naming the lock file and the run holding it. The button shows that message, and the cron job exits non-zero. [cites: say-it-once#step-4, failure-identity#step-1, failure-identity#step-5]
- 16. CALL: How the triggers and the UI are wired -- The `refresh` and `prune` subcommands and the page's buttons call the same coordinator functions. The page is server-rendered with html/template: nested <ol> checkboxes, a POST for save and a POST for each button, all handled synchronously. It listens on 127.0.0.1 by default, set by a flag. No feature flags. [cites: flag-your-changes#step-1, boundary-communication#explicit-contract]
- 17. CALL: Failures across mailboxes and failure identities -- Each mailbox is processed and written on its own. One mailbox failing doesn't stop the others, and each failure is reported separately with the mailbox name and the facts. The only failure identity is "run already in progress" (choice 15). Nothing else is handled differently, so everything else is a plain message that names what failed and the values involved. [cites: failure-identity#step-1, failure-identity#step-4, failure-identity#step-5, failure-identity#step-3]
- 18. CALL: Test layers and the stand-in for Fastmail -- Unit tests with go test for the computations: feed construction, chain splicing, prune selection, ISO week. Coordinator tests use test doubles for all collaborators. End-to-end tests are written in Go with playwright-go, which drives a browser against the real binary. Fastmail is replaced by a fake JMAP server (httptest) serving captured responses, one per test, with its own output and state directories. Prune's age comes from feed.xml files the test writes with fixed old dates, not from a clock override. Each feature gets one happy and one unhappy end-to-end path. Consumer-side contract tests check the `fastmail` package against the captured responses. These choices are recorded in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#one-happy-one-unhappy, isolated-test-execution#step-1, testing__contract#step-2, time-in-tests#how-tests-get-times, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x2 r1

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Slice 0 and how the feature is cut -- Slice 0 (wiring only): the new Go service builds, starts, serves the mailbox page with a health check, and talks to a stub JMAP server; it does no business work. Then the slices, each crossing every layer: slice 1, the mailbox picker with saved checkbox state, first-save fetch of unread mail into initial-archive.xml, an empty feed.xml pointing to it, and marking those emails read with the log of marks; slice 2, refresh; slice 3, prune; slice 4, revert. Record this cut in the design document as made by the agent in the architecture phase. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 2. CALL: Which email time is kept and shown -- Each entry's time is the email's sent time from its Date header (JMAP sentAt). On entry it becomes a UTC instant, and the offset it arrived with is kept beside it as a separate value. The Atom date elements write that instant in the kept offset. If the Date header is missing or can't be read, the entry uses receivedAt with offset +00:00. The design document says once that sent time is kept with its offset because the owner reads mail by the sender's clock. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 3. ASK: What "undo and reprocess" does about duplicates -- After an undo, the emails are unread again and get reprocessed. Which of them may go into the feed again? (a) Skip any email whose entry is still somewhere in the feed or archive files, and re-add any that are missing (for example because a feed file was lost or damaged). The files are the record of what is in the feed; the log records only what was marked read. (b) Never re-add an email the log says was once added, even if its entry is gone. Undo then only restores the unread state in Fastmail. Recommendation: (a). It makes undo useful when a feed file is broken and still never creates a duplicate entry. [cites: boundary-communication#single-owner]
- 4. CALL: Who owns the log of marked emails and the duplicate check -- The coordinating part owns the log of marked emails, in its own store, keyed by the JMAP email ID. Neither the mail part nor the feed part reads it. Each Atom entry ID is derived from the JMAP email ID, which the coordinating part passes to the feed part. The feed part answers "is this email already in the feed" through its public functions, never by others reading its files directly. Whether that answer or the log is used for the duplicate check follows choice 3. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, domain-first-packaging#no-sibling-domain-imports]
- 5. CALL: Order of steps in a run, and partial failures -- For each batch: (1) write the entries to the feed file, replacing it in one step (write a temporary file, then rename it); (2) write "about to mark read" for each email ID to the log; (3) send Email/set to mark the emails read. JMAP reports results per email, so each email that wasn't updated is reported on its own with its ID. It stays unread and in the feed, and the next refresh only marks it read. Prune writes the new archive file before it rewrites feed.xml, and also replaces each file in one step. [cites: failure-identity#step-4, failure-identity#step-5, boundary-communication#single-owner]
- 6. ASK: What an undo covers -- How do you pick what to undo? (a) Everything one refresh run marked read (the log is grouped by run, and you pick a run). (b) Everything marked read since a given time. (c) A list of specific emails. (d) A mix: by run, or by email for single fixes. Recommendation: (a). "Something went wrong" usually means one bad run. [cites: none]
- 7. ASK: Unread mail from a folder ticked after the first save -- When you tick a folder later, its existing unread mail goes: (a) into feed.xml as normal new entries, which prune later archives; (b) into an extra archive file for that folder's backlog, linked into the prev-archive chain; (c) nowhere — only mail that arrives after you tick the folder is taken. Also: if you untick a folder and tick it again, does it count as a first save again? Recommendation: (a) for the backlog, and re-ticking counts as a first save, with duplicates skipped by choice 3. [cites: none]
- 8. ASK: What "older than a week" is measured from -- Prune moves an item out of feed.xml once it is older than a week, measured from: (a) when it was added to the feed; (b) when the email was received (JMAP receivedAt); (c) when it was sent (Date header). Recommendation: (a). A wrong or old Date header, or an old email in a folder ticked later, would otherwise be archived on the first prune before you see it. [cites: none]
- 9. ASK: How items are grouped into archive files, and the week's time zone -- The ISO year and week in archive file names are worked out in UTC (decided, not asked). The question: (a) one archive per ISO week of the items it holds. Prune groups the items it moves by their week, adds to a week's archive if it already exists, and chains a new archive for each new week in order. feed.xml then holds the current week plus anything under a week old. (b) one archive per prune run, named for the week the prune runs in. A second prune in the same week adds to that file. Recommendation: (a). File names then describe their contents, and a daily prune never collides with an existing file. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#test-east-and-west]
- 10. CALL: How tests avoid Fastmail and handle time -- Playwright tests are black-box integration tests. They run the real service with its real files and log. The mail part takes the JMAP base URL as configuration and, in tests, points at a local stub server that replays captured JMAP responses and records Email/set calls, so marking read can be checked. Consumer contract tests cover only the JMAP calls and fields the code uses. Real-Fastmail end-to-end tests are not adopted. Record the test layers chosen in .bjornstack/conventions.md. Each run reads the clock once and passes "now" to prune and week naming. Those decisions get unit tests with times passed in, from a zone east and a zone west of UTC. The black-box tests use stored data dated years back, not a controlled clock. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2, time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, utc-computation#test-east-and-west]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x2 r2

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Is there a slice 0 -- Yes. Slice 0 is a new Go service that builds, starts, and serves a placeholder mailbox-picker page plus a health check. It does no JMAP and no feed work. The design records that the agent made this call. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]
- 2. CALL: Package boundaries and what crosses them -- Three packages, each named for what it does:
- `mail`: the Fastmail/JMAP client. It exposes list mailboxes, fetch unread messages, mark read and mark unread. No JMAP types leave this package.
- `feed`: builds and parses Atom documents and manages the archive chain. It never imports `mail`.
- A coordinating package: it imports both, turns `mail.Message` into `feed.Entry`, and owns the handled-mail log and the saved mailbox selection.
The web handler and the command-line entry points call only the coordinator. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner, boundary-communication#explicit-contract, intentionally-public#step-1]
- 3. CALL: Where state lives (selection, handled-mail log) -- State goes in a separate state directory, never in the output directory. It is JSON files written atomically (write a temp file, then rename). The handled-mail log is append-only. Each record holds the email id, the mailbox id, the feed file it went into, the UTC time it was added, and the UTC time it was marked read, or a note that it wasn't. The feed files themselves stay with `feed`, which reads them back in order to append. The Fastmail API token and the JMAP session URL come from config or the environment. That lets tests point the URL at a fake server. [cites: boundary-communication#single-owner, boundary-communication#remove-back-doors, utc-computation#convert-to-utc-on-entry]
- 4. CALL: Identity of an email for dedupe and Atom entry ids -- Dedupe uses the JMAP Email id, which is stable for the life of the email in a Fastmail account. The Atom entry id is a fixed `tag:` URI built from the account id and the Email id, so it never changes once written. [cites: none]
- 5. CALL: What "new since last check" means for refresh -- A new email is one that is unread in a selected mailbox and has no record in the handled-mail log. Refresh does not keep a time cursor. [cites: none]
- 6. CALL: Order of feed write, log, and mark-read -- For each batch:
1. Write the feed file atomically.
2. Append the "in feed" records to the log.
3. Mark the emails read on Fastmail.
4. Log "marked read".
If a run crashes between steps, the next refresh finds the email still unread but logged as in the feed. It skips adding it again and only marks it read. Reprocessing a reverted email follows the same skip: the entry already in the feed or an archive is left as it is, because archives are never rewritten. [cites: boundary-communication#single-owner]
- 7. ASK: What a revert covers -- When something goes wrong and you revert, which emails should be marked unread again?
(a) Everything one refresh run marked read. Each run gets an id you can name.
(b) Everything marked read since a time you give.
(c) Specific emails, or one mailbox.
(d) Several of these.
Separately: when a reverted email is reprocessed, it stays in the feed once and is not added again. Is that right, or should reprocessing replace its existing entry? Replacing would mean rewriting archive files that feed readers may have cached. [cites: none]
- 8. ASK: How refresh and prune are triggered -- How should refresh and prune run?
(a) Command-line subcommands (`refresh`, `prune`) that you schedule with cron. The service only serves the picker page.
(b) A schedule inside the service, with intervals in config.
(c) Buttons on the picker page.
(d) Both (a) and (c).
I recommend (a). It keeps scheduling out of the service, and feed writes would be serialised with a lock file in the state directory. [cites: none]
- 9. ASK: What "older than 1 week" and "current week" mean for prune -- Age is measured from when an entry was added to the feed (I've decided that; see below). Which rule should prune follow?
(a) Move entries older than 7 days. If that week's archive file already exists, add to it, so archive files can change after they're written.
(b) Move every entry from an ISO week before the current one. feed.xml then holds only the current week, and each archive is written once.
(c) Move only whole ISO weeks that are entirely more than 7 days old. feed.xml holds 7 to 14 days, and each archive is written once.
I recommend (b). It matches "feed.xml always points to the current week", and it never rewrites an archive that a feed reader may have cached.
When several weeks move at once, each week gets its own archive, chained oldest first.
Age is measured from the time the entry was added, not the email's sent time. Sent times can be far in the past or spoofed, which would push new mail into archives that already exist. [cites: utc-computation#utc-unless-one-zone-matters]
- 10. ASK: An email in two selected mailboxes -- Fastmail can put one email in several mailboxes. If two of them are selected, should the email:
(a) appear in both mailboxes' feeds, so dedupe is per feed and both entries are written before it's marked read; or
(b) appear in only one feed, chosen by a rule such as the first in mailbox order? [cites: none]
- 11. CALL: Which time an entry shows, and the email's time zone -- Each entry keeps two times, both stored as UTC instants:
- The email's sent time (JMAP `sentAt`), with the offset it arrived with kept as a separate value beside it.
- When it was received (`receivedAt`).
Atom `published` is the sent time written in its own offset, so the reader shows the sender's clock. Atom `updated` is the time the entry was added to the feed, in UTC. If `sentAt` is missing, `published` uses `receivedAt` in UTC.
Each time is converted to UTC wherever it enters: from JMAP, when feed.xml is parsed back, and from the clock. The design document states once that the offset is kept because the owner reads email by its own time zone. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 12. CALL: Zone for ISO week numbers in archive names -- ISO year and week are worked out in UTC from the time each entry was added. The week calculation takes "now" as an argument and converts its inputs to UTC itself. Its tests use cases east and west of UTC that fall on different ISO weeks. The prune command's tests also run under a machine zone east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 13. CALL: Atom links, ids, and archive markup -- - `prev-archive` links use relative hrefs (`initial-archive.xml`, `archive-2026w48.xml`), which resolve against each document's own URL.
- Archive files carry the RFC 5005 `fh:archive` marker.
- Feed ids are `tag:` URIs built from the mailbox id. An empty feed.xml still has an id, a title, and an `updated` time.
- No `self` link until a public base URL is configured.
- The tests check every file against an Atom schema. [cites: none]
- 14. CALL: Folder paths, and mailbox renames or deselection -- The saved selection is keyed by JMAP mailbox id. The folder path comes from the parent-to-child mailbox names, cleaned of `/`, `..` and control characters when they come in. The path is fixed at the first save, so a later rename on Fastmail doesn't move it.
Unchecking a mailbox stops refresh and prune for it and leaves its files alone. Checking it again picks refresh back up without a new initial archive, because only the first save creates one. [cites: scrub-on-entry#step-3, scrub-on-entry#step-6]
- 15. ASK: A batch of fetched mail where some emails are invalid -- During a refresh or first fetch, if some emails fail validation (for example, no id or no `receivedAt`), should the run:
(a) save the valid ones, and leave the invalid ones unread and listed in the report; or
(b) reject the whole mailbox's batch and save nothing?
A connection failure always stops the run and isn't listed against individual emails. Reports show at most 20 failing emails. The answer goes in the feature's design document. [cites: scrub-on-entry#step-4]
- 16. ASK: What goes in an entry's content -- What should each entry's body hold?
(a) The email's HTML body as-is, falling back to plain text.
(b) The HTML body with remote images and scripts removed.
(c) Plain text only.
Attachments and inline `cid:` images would be left out in each case unless you want them. [cites: none]
- 17. CALL: Failure identities -- The `mail` package turns JMAP and HTTP errors into its own failures and never passes JMAP's own error identities upward. No failure gets an identity that callers compare until some caller handles it differently. Today every caller reports and stops: the picker page shows the message, and the commands exit non-zero. Messages name the mailbox, the email id, and the file involved. [cites: failure-identity#step-1, failure-identity#step-3, failure-identity#step-5]
- 18. CALL: Test layers -- - The spec's Playwright "E2E" tests are black-box integration tests. Playwright drives the real service and the real filesystem against a fake JMAP HTTP server that replays captured Fastmail responses. Budget: one happy path and one unhappy path per boundary.
- Consumer contract tests check our JMAP expectations against the captured responses.
- Feed building, the archive chain, and week calculation get unit tests.
- No tests run against real Fastmail.
- These choices are recorded in `.bjornstack/conventions.md`. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer, testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2, testing__outside-in-loop#step-1]
- 19. CALL: A compliance suite for the mail interface -- The JMAP client and the in-memory fake Fastmail both run one shared suite, covering list, fetch unread, mark read and mark unread, including the builders' edge cases. The fake is the one the coordinator tests and the integration fake build on. [cites: compliance-test-suites#step-1, compliance-test-suites#step-2, test-data-builders#step-2]
- 20. CALL: Time in tests -- Each run reads the clock once, in the coordinator, and passes "now" to prune and to the time an entry is added. Prune's age and week decisions get unit tests with times passed in as data. The black-box prune test uses log and feed data dated years back. The shipped program has no setting that overrides "now". [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 21. ASK: Slice cut -- The proposed slices:
- Slice 0: wiring.
- Slice 1 (vertical): pick mailboxes and save. The first save writes initial-archive.xml and an empty feed.xml.
- Slice 2 (vertical): refresh.
- Slice 3 (vertical): prune.
- Slice 4 (vertical): revert.
Question: should slice 1 also mark the fetched mail read and keep the log?
(a) Yes. Slice 1 is bigger, but you can rely on it right away.
(b) No. Slice 1 only writes files, and marking read plus the log come in slice 2.
I recommend (a): without the log, a later refresh can't avoid repeating mail that slice 1 already put in the feed. [cites: thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 22. CALL: Feature flags -- No feature flags. [cites: flag-your-changes#step-1]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x2 r3

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Package split and who owns the handled-mail log -- Four domain packages. `mail` wraps the Fastmail connection, and no Fastmail protocol types appear outside it. `feed` owns the Atom files and the archive chain. `ledger` owns the record of handled emails. A coordinating package is the only one that imports the other three; they don't import each other. The ledger is the single source of truth for "this email was put in a feed and marked read". `feed` and `mail` never read it. [cites: domain-first-packaging#identify-domains, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#wrap-external-at-boundary, boundary-communication#single-owner, boundary-communication#explicit-contract]
- 2. CALL: Whether there is a slice 0 -- Yes. Slice 0 is the new Go service building, starting and serving a page that a Playwright test loads, with the test harness able to start a fake JMAP server. It does no mailbox work. Record in the design that the architecture phase made this decision under the project's guidance. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]
- 3. CALL: How the business work is cut into slices -- Vertical slices, one per part you can use on its own:
(1) pick mailboxes and get initial-archive.xml plus an empty feed.xml for each;
(2) mark handled mail read and keep the log;
(3) refresh;
(4) prune;
(5) revert.
If slice 1 goes past about 500 changed lines, cut it by what you do (pick and save, then the files appear) and not by layer. Record the cut in the design. [cites: thin-vertical-slice#one-slice-not-split, thin-vertical-slice#slice-one-useful-sooner]
- 4. ASK: How refresh, prune and revert are started -- How should refresh, prune and revert be run where you'll host this?
(a) As subcommands of the same program, run by cron or a systemd timer you set up. The web service only handles mailbox picking.
(b) The service runs refresh and prune itself on a schedule. If so, how often?
(c) Only from buttons on the mailbox page.
I recommend (a), with revert always run by hand. [cites: none]
- 5. CALL: Feed layout per mailbox and directory names -- Each selected mailbox gets its own directory, following your mailbox tree, holding its own initial-archive.xml and feed.xml. The directory path is made URL-safe from the mailbox's path when it's first saved, and is then fixed. A later rename in Fastmail doesn't move it. Unchecking a mailbox stops refreshing it but keeps its files. Checking it again picks up where it left off; it doesn't count as a first save. [cites: grow-dont-break#step-5]
- 6. CALL: Where selection and log state live -- Mailbox selection, the fixed directory names, the handled-mail log and the API token live outside the output directory, in a state directory set in configuration. The output directory holds only Atom files. [cites: boundary-communication#single-owner]
- 7. CALL: Duplicate check key and Atom entry ID -- The duplicate check uses the Fastmail email ID, which stays the same when a message moves between mailboxes. The Atom entry ID is a fixed URN built from that ID. An email that is in two selected mailboxes is added once, to whichever is processed first. [cites: domain-first-packaging#wrap-external-at-boundary]
- 8. CALL: What counts as new mail on refresh -- New mail is unread mail in the selected mailboxes whose email ID isn't in the log. The last-check time isn't used. [cites: none]
- 9. CALL: Order of writing the feed, the log and marking read -- For each batch:
1. Write the Atom file (a complete new file, swapped in).
2. Append to the log.
3. Mark read in Fastmail.
If step 3 fails, the email stays unread but is in the log, so it won't be added again and the next refresh just marks it read. [cites: boundary-communication#single-owner]
- 10. ASK: What an undo covers and what it does to the feeds -- When something goes wrong and you undo, what should happen?
(a) Undo one run: every email that run marked read goes back to unread. Its entries stay in the feeds, and the next refresh only marks them read again.
(b) Undo one run and remove its entries from the feed and archive files, so the next refresh adds them again. Archives do change in this case.
(c) Undo chosen emails by ID, with option (a) or (b) behaviour.
I recommend (b) if the main fear is broken or lost feed files, and (a) if it's a bad run of marking read. [cites: none]
- 11. ASK: Some emails in a batch fail checks -- An email might fail checks, for example because it has no usable sender or a body that can't be read. When that happens, should the program:
(a) reject the whole batch for that mailbox: nothing added, nothing marked read, every bad email listed; or
(b) add and mark read the good emails, leave the bad ones unread, and list them?
I recommend (b), since mailboxes are independent and one bad email would otherwise stall the feed. Your answer goes in the design document. [cites: scrub-on-entry#step-3, scrub-on-entry#step-4]
- 12. CALL: Keeping the email's time zone -- Each email's sent time (the Date header) is converted to UTC when it comes in. The offset it arrived with is kept as a separate value beside it. The entry's `published` date is written as that moment in that offset. The time Fastmail received it is also kept in UTC. The design document says once that the sent time keeps its offset because you read emails by the sender's clock. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 13. CALL: Email with a missing or unreadable Date header -- The Date header is optional. Without one, the entry has no `published` date, and its `updated` date is the time it was added to the feed, in UTC. No offset is made up. [cites: scrub-on-entry#step-3, utc-computation#keep-offset-people-read]
- 14. ASK: Cutting weeks for prune -- The spec says "older than 1 week", and also "feed.xml always points to the current week". Which do you mean?
(a) Calendar ISO weeks: feed.xml holds only this week's entries, and each finished week becomes its own archive-YYYYwWW.xml that never changes afterwards.
(b) A rolling 7 days: each prune moves entries older than 7 days into a file named for the week the prune ran in, adding to that file if prune runs again the same week.
I recommend (a). Under (b), feed.xml also holds part of last week, and archives already in the chain keep changing. [cites: none]
- 15. CALL: Which time puts an entry in a week -- The time the entry was added to the feed. The email's sent time is only used for display. [cites: utc-computation#convert-to-utc-on-entry]
- 16. CALL: Time zone for week boundaries -- ISO weeks and "older than" are worked out in UTC. Prune takes the current time as an argument. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, time-in-tests#clock-in-coordination-only]
- 17. CALL: Feed links and feed IDs -- prev-archive and self links are relative paths within the mailbox's directory. Each feed and each archive gets a fixed URN ID, created when the mailbox is first saved and stored in state. No base URL needs to be configured. [cites: none]
- 18. CALL: Entry content -- Use the email's HTML body as HTML content. If there isn't one, use the text body as escaped text. The sender is the entry author and the subject is the title. Attachments and inline images that reference other parts of the email (`cid:` links) aren't included. [cites: scrub-on-entry#step-5]
- 19. CALL: Failure reporting across mailboxes -- Refresh and prune report one failure per mailbox and carry on with the others. A failure of the whole system, such as a rejected token or Fastmail being unreachable, stops at once and is reported once. A failure only gets a type that code can check where a caller acts on it differently. Every message names the mailbox and the values involved. [cites: failure-identity#step-1, failure-identity#step-4, failure-identity#step-5, scrub-on-entry#step-4]
- 20. CALL: Feature flags -- None. [cites: flag-your-changes#step-1]
- 21. CALL: Test layers and the stand-in for Fastmail -- The Playwright suite runs the real service and its files against a stateful fake JMAP server built from captured Fastmail responses. The service reaches it through a configurable session URL. By the guidance these are black-box integration tests, one success path and one failure path per feature. The mail interface gets a shared test suite that both the in-memory fake used in coordinator tests and the real JMAP client (pointed at the fake server) must pass. Tests against real Fastmail aren't adopted. Record this in `.bjornstack/conventions.md`. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#one-happy-one-unhappy, compliance-test-suites#step-1, testing__contract#step-2]
- 22. CALL: How tests get times -- Week cuts, "older than" and the dates written into entries are unit-tested with the times passed in as data. Each test uses moments just east and just west of UTC that fall on different dates. The prune test through the browser starts from feed files built in advance with entries years old. The whole suite also runs with the machine's time zone set east of UTC and then west of it. [cites: time-in-tests#how-tests-get-times, time-in-tests#fixed-times-far-from-boundaries, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x3 r1

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites bad testing__unit#collaborators-received-set-up, expected cites -

- 1. CALL: Which test layers the project adopts -- Adopt three layers and record them in .bjornstack/conventions.md. (1) Unit tests. (2) Black-box integration tests: these are the spec's "Playwright E2E" tests, with Fastmail stubbed. (3) Consumer-side contract tests for the JMAP calls we actually make: Session, Mailbox/get, Email/query with paging, Email/get. No true end-to-end layer, because the spec forbids tests from hitting Fastmail. [cites: testing#layer-by-what-you-verify, testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2]
- 2. ASK: Entry point for refresh and prune in black-box tests -- How are refresh and prune started? (a) CLI subcommands run by cron or by hand: their black-box tests run the command and read the output dir, and Playwright covers only the mailbox picker. (b) Buttons or HTTP endpoints on the picker page: Playwright drives all three. (c) A scheduler inside the service: those tests would need a clock they control. I recommend (a), because it keeps time-driven work out of the web process. [cites: testing__black-box-integration#enter-through-public-interface, time-in-tests#how-tests-get-times]
- 3. ASK: Playwright flavour -- Which Playwright? (a) playwright-go: one toolchain, `go test` runs everything, and the test starts the service binary and the fake JMAP server itself. (b) Node's @playwright/test: the best-maintained runner, but it adds a Node toolchain and a separate step to start the service and the fake server. I recommend (a). [cites: none]
- 4. CALL: How JMAP is stubbed in black-box tests -- Each test starts its own fake JMAP HTTP server and sets it up to answer from that test's data. The service under test is started with that server's session URL as its ordinary JMAP configuration. The service's own pieces run for real: the HTTP server, the selection-state store and the output-dir writer. No "test mode" exists in the shipped binary. [cites: testing__black-box-integration#real-inside-stub-outside, testing__black-box-integration#enter-through-public-interface, time-in-tests#controlled-clock-as-collaborator]
- 5. CALL: Where the JMAP test data comes from -- Build JMAP responses with test data builders shaped to RFC 8620/8621, and check our expectations against those RFCs. Commit no captures from your real mailbox. The contract tests must cover Email/query paging (more unread mail than one page holds), nested mailboxes through parentId, and the error responses we handle. [cites: testing__contract#step-2, test-data-builders#step-1]
- 6. CALL: Black-box test grouping and the one happy and one unhappy path per boundary -- Three feature groups: "subscribe to mailboxes" (picker plus first save), "refresh" and "prune". Happy paths: (1) the nested <ol> picker shows the mailbox tree, and saving a mailbox produces its folder, initial-archive.xml with all unread mail, and an empty feed.xml whose prev-archive points to initial-archive.xml. (2) New mail is added to feed.xml. (3) Old entries move to archive-<year>w<week>.xml, and the archive chain links are rewritten. Unhappy paths, each chosen as the worst data loss at that boundary: (1) JMAP fails during the first unread fetch: the user sees an error, no partial archive is written, the save doesn't count as done, and a retry produces the full archive. (2) JMAP fails during refresh: feed.xml is unchanged and "last check" doesn't move, so the next refresh still picks up that mail. (3) Prune runs twice in the same ISO week: the week's existing archive is added to, not overwritten. Tests assert the facts in error output, never its wording. [cites: testing__black-box-integration#organize-by-feature, testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer, failure-identity#step-6]
- 7. CALL: Test isolation in black-box tests -- Each test gets its own unique output dir, its own state file or store, its own fake JMAP server with a unique account ID, and its own service instance on a free port. A factory builds all of this per test, with nothing shared across a suite. Tests run in parallel. Output is kept after the run for debugging. [cites: isolated-test-execution#step-1, isolated-test-execution#step-2, isolated-test-execution#step-4, testing__black-box-integration#scope-data-per-test]
- 8. CALL: First test and build order -- The first test is the "subscribe" happy path, driven through Playwright, and it fails until the feature works. Next come coordinator unit tests with every collaborator replaced by a double, then computation unit tests. The whole suite, including the outer test, runs after each unit is done. Refresh and prune each repeat this loop from their own happy-path black-box test. Unhappy paths are a separate pass afterwards. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__outside-in-loop#step-2, testing__outside-in-loop#step-4, testing__outside-in-loop#step-5]
- 9. CALL: How tests get times -- Decisions that depend on time are pure functions that take "now" as an argument and are tested with no clock: "older than one week", "new since last check", and the ISO year and week of an archive. Black-box tests use the real clock with fixed times far from any boundary: entries from years back to be pruned, and entries dated around 2100 that must stay. A test never checks for an archive name worked out from today. No controlled clock is needed unless the answer to choice 2 is a scheduler inside the service. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 10. CALL: Time zone coverage -- Archive weeks and "one week old" are computed in UTC. Feed readers follow the archive links, and nothing is read against one person's clock. Each computation that turns a time into a date (ISO week, the age cutoff) is tested with times at +02:00 and -05:00 that fall on different dates than in UTC. Those tests include ISO year boundaries: 31 Dec / 1 Jan, and a year with week 53. The whole suite runs twice, under machine zones east and west of UTC (for example Europe/Stockholm and America/New_York). [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 11. CALL: Unit test classification -- Computations, tested with real values and no doubles: building the mailbox tree from flat mailboxes, picking new mail since the last check, rendering an Atom feed, splitting entries into kept and pruned, naming archives, and rewiring the prev-archive chain. Coordinators, tested with N+1 tests (one per collaborator that can fail, plus one happy path): save/subscribe, refresh and prune. Their collaborators are passed in: the JMAP client, the feed/output store, the selection-state store and a clock. Each coordinator reads the clock once per run. [cites: testing__unit#step-2, testing__unit#collaborators-received-set-up, testing__unit#step-3, time-in-tests#clock-in-coordination-only]
- 12. CALL: Compliance suite for the feed store -- Prune's tests use a stateful feed-store double: it reads the existing week archive and then writes to it. So the store interface gets a shared compliance suite, which both the filesystem store and the in-memory double must pass. The suite covers each operation's success path, not-found, returning independent copies of entries, and the edge cases of every type the store takes or returns. The JMAP client gets no compliance suite: its doubles only return fixed data, and the contract tests cover it. [cites: compliance-test-suites#step-1, compliance-test-suites#step-2, compliance-test-suites#step-3, compliance-test-suites#step-4, test-data-builders#step-2]
- 13. CALL: Test data builders and edge cases -- All builders sit under one entry point: JMAP Mailbox, JMAP Email, feed Entry and Feed, each with realistic defaults. Each declares its edge cases by name: mail with no subject, no sender name, HTML-only body, text that needs XML escaping, non-ASCII text, deeply nested mailboxes, a mailbox with a role, an empty feed, and timestamps in two zones or with fractions of a second. The timestamp edge cases are declared there too, for every suite to iterate. [cites: test-data-builders#step-1, test-data-builders#step-2, test-data-builders#step-3, test-data-builders#step-6, test-data-builders#step-7]
- 14. CALL: Checking that the output is valid Atom -- Unit tests parse the rendered XML and assert the elements RFC 4287 requires and the RFC 5005 prev-archive links. Black-box tests read every output file with an independent Atom parser library, so the files are checked as a feed reader would read them, and walk the archive chain from feed.xml to initial-archive.xml. Nothing is sent to an online validator. [cites: testing#layer-by-what-you-verify, testing__contract#step-3]
- 15. CALL: Assertions and fields that aren't deterministic -- Compare whole parsed feeds and entries against expected values built with the same builders. Entry IDs come from JMAP email IDs, so they're deterministic. In unit tests the feed's `updated` time comes from the clock passed in. In black-box tests it is read from the output, checked to be at or after the test's start, and then put into the expected value. [cites: whole-object-assertion#step-1, whole-object-assertion#step-2, whole-object-assertion#step-3]
- 16. CALL: Table-driven tests -- Use tables for computations with three or more cases: ISO week naming, the age cutoff, mailbox tree nesting, and new-since-last-check. Every field is filled in every case, and each case name reads as its outcome. Coordinator N+1 tests stay as separate tests. [cites: parameterized-test-structure#step-1, parameterized-test-structure#step-2, parameterized-test-structure#step-4]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x3 r2

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Adopt unit tests, black-box integration tests (the spec's Playwright "E2E" tests, which run the real service with JMAP replaced by a fake), and contract tests in both directions. As a consumer, we write tests for the JMAP calls we actually make. As a provider, the output must meet Atom (RFC 4287) and archived feeds (RFC 5005). Don't adopt full end-to-end tests against real Fastmail, because the spec forbids hitting Fastmail. Record this in a new .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing__contract#step-1, testing__contract#step-2]
- 2. ASK: How refresh and prune are triggered -- How will refresh and prune be started? (a) Buttons on the mailbox-picker page, so Playwright covers them; (b) command-line commands run by cron or by hand; (c) a timer inside the running service; (d) something else. With (c), the tests that cover time passing need a clock passed in that the test controls. [cites: testing__black-box-integration#enter-through-public-interface, time-in-tests#controlled-clock-as-collaborator]
- 3. CALL: How Fastmail is stood in for in integration tests -- Each test starts a local fake JMAP HTTP server, and the service is pointed at it through its normal JMAP session URL setting. The service's own parts (handlers, state storage, file writing) run for real, and there is no test-only switch in the shipped code. [cites: testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator]
- 4. CALL: Where the fake JMAP responses come from -- Hand-write fixtures covering only what the code uses: the session, Mailbox/get, Email/query for unread mail in a mailbox, Email/get with the fields we read, and whatever call refresh uses to find new mail. Check their shape against RFC 8620/8621, not against mail captured from your account. [cites: testing__contract#step-2]
- 5. CALL: Playwright harness -- Use playwright-go, so the browser tests run under `go test`. Each test builds and starts the service on its own port with its own settings. [cites: time-in-tests#controlled-clock-as-collaborator, isolated-test-execution#step-2]
- 6. CALL: Keeping tests isolated from each other -- There is only one account, so each test gets its own temporary directory holding the output folder and the checkbox state, plus its own fake JMAP server with its own fixtures. Tests run in parallel. Directories are not cleaned up after a run, so failures can be inspected. [cites: isolated-test-execution#step-1, isolated-test-execution#step-4, testing__black-box-integration#scope-data-per-test]
- 7. CALL: First integration test and the happy paths -- Write the first test before any code. Open the picker page, check the nested boxes and confirm the `<ol>` nesting, then save. Assert that the mirrored folders, initial-archive.xml with every unread message, and an empty feed.xml whose prev-archive points to initial-archive.xml all exist. Refresh and prune each get one happy path through the entry point from Choice 2. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__black-box-integration#one-happy-one-unhappy, testing__black-box-integration#organize-by-feature]
- 8. CALL: Which failure each feature's integration test covers -- Rank by how bad the outcome is; losing mail ranks highest.
- Save: JMAP fails while fetching on first save. The test checks the folder isn't marked as done, so a later save fetches again.
- Refresh: JMAP fails partway through. The "last checked" marker must not move forward.
- Prune: a write failure is hard to cause from outside, so prune's failure cases go in the prune coordinator's unit tests. [cites: testing__black-box-integration#one-happy-one-unhappy, testing__outside-in-loop#step-5, testing#push-tests-down]
- 9. CALL: Unit test split -- Pure calculations are tested with real values and no fakes. These include building the mailbox tree, building Atom entries and feeds, picking new mail since the last check, picking items older than a week, naming archives by ISO week, and relinking the archive chain. The save, refresh and prune coordinators get every collaborator faked, with one success test plus one failure test per collaborator that can fail. Failure tests check identities and facts, never message wording. Use table tests where three or more cases share one test body. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, failure-identity#step-6, parameterized-test-structure#step-1]
- 10. CALL: How tests deal with time -- - The code reads the clock once per run and passes "now" in.
- The "older than a week" cutoff and the ISO week archive name are tested as calculations with fixed times, including both sides of the cutoff.
- The prune integration test uses email dates from years back and checks only what those decide: the items move into an archive-*.xml and the prev-archive links stay consistent. It does not check a file name worked out from today.
- Only tests about time passing get a controlled clock, depending on Choice 2. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 11. CALL: Time zones in ISO week tests -- Compute ISO weeks in UTC, since no single person's clock is the point. Test them with times that fall on different dates east and west of UTC, around a Sunday-to-Monday change and around the turn of an ISO year. Run any test that reads the real clock with the machine's time zone set to UTC+2 and again to UTC−5. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 12. CALL: Checking that the Atom files are valid -- Treat RFC 4287, plus RFC 5005 for prev-archive, as the provider-side contract. Check every file the feed builder produces against it: the required elements, unique entry ids, and dates in the correct format. The integration tests parse the files they read and apply the same check. [cites: testing__contract#step-3, testing#layer-by-what-you-verify]
- 13. CALL: Assertion style -- Parse feeds and compare whole structures against a fully specified expected value, never XML strings. Pass in the clock and ID source where our code creates them. In integration tests, capture generated timestamps and ids, check them, then substitute them into the expected value. [cites: whole-object-assertion#step-1, whole-object-assertion#step-2]
- 14. CALL: Test data builders and edge cases -- Add builders for email, mailbox and feed entry with realistic defaults, under one entry point once a second test file uses them. Expected values are built with the same builders. Declare named edge cases: no subject, HTML-only body, non-ASCII sender, received times in two zones, a deeply nested mailbox, and an empty unread set. [cites: test-data-builders#step-1, test-data-builders#step-2, test-data-builders#step-6, test-data-builders#step-7]
- 15. CALL: Shared test suite for interfaces with several implementations -- None for now. Each interface has one implementation, and none of the coordinator fakes needs state (refresh fetches mail, then records the marker). Revisit if a fake does need state. [cites: compliance-test-suites#step-1]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## front x3 r3

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Test layers the project adopts -- Adopt unit tests, black-box integration tests (Playwright plus Go-driven, JMAP stubbed) and consumer-side contract tests for JMAP. Do not adopt real end-to-end tests: the spec forbids hitting Fastmail. Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing#start-from-walking-skeleton, testing__contract#step-1]
- 2. ASK: Entry point for refresh and prune (decides where their black-box tests come in) -- How are refresh and prune started? (a) Buttons on the mailbox page, so Playwright drives them too. (b) CLI subcommands that you run from cron, so Playwright covers picking and saving and Go black-box tests run the commands. (c) A schedule inside the service, which needs a clock the tests control. I recommend (b): it keeps a scheduler out of the service and each test enters the way you would. [cites: testing__black-box-integration#enter-through-public-interface, time-in-tests#how-tests-get-times]
- 3. CALL: How Fastmail is stubbed in black-box tests -- Each test starts a local fake JMAP HTTP server. It serves session, Mailbox/get, Email/query, Email/get and Email/changes responses written to RFC 8620/8621 with made-up mail, not captures from your account. The service is pointed at it through its normal JMAP session-URL setting. The output directory and state on disk are real. [cites: testing__black-box-integration#real-inside-stub-outside, testing__contract#step-2, time-in-tests#controlled-clock-as-collaborator]
- 4. CALL: Consumer contract tests for JMAP -- Write consumer-side tests covering only the JMAP methods and fields our client uses (mailbox id/name/parentId, email id/receivedAt/subject/from/body, state strings). They run our client against the stub, and the stub's fixtures are checked against RFC 8620/8621. [cites: testing__contract#step-2, testing__contract#step-1]
- 5. CALL: Black-box happy path (walking skeleton) -- The first test, written before any code: Playwright opens the picker and checks that the nested <ol> matches the fake's mailbox tree. It ticks two mailboxes, one nested, and saves. It then asserts the mirrored folders exist, initial-archive.xml holds every unread email from the fake, and feed.xml is empty with prev-archive pointing to initial-archive.xml. Refresh and prune each get one happy-path test at the entry point chosen in choice 2. [cites: testing#start-from-walking-skeleton, testing__outside-in-loop#step-1, testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer]
- 6. CALL: Black-box unhappy path -- The fake JMAP server fails partway through a refresh, after feed files already exist. Assert that feed.xml and every archive are byte-identical to before, and that the failure is reported. Partial writes are not allowed. [cites: testing__black-box-integration#one-happy-one-unhappy, testing__outside-in-loop#step-5, testing#budget-each-layer]
- 7. CALL: Test isolation -- Each test gets its own temporary output and state directory and its own fake JMAP server and service process, all built by a per-test factory. No shared fixtures. Tests run in parallel. Temp directories are kept after failures. [cites: isolated-test-execution#step-1, isolated-test-execution#step-2, isolated-test-execution#step-4, testing__black-box-integration#scope-data-per-test]
- 8. CALL: How tests get times (prune, refresh) -- The production code reads the clock once per run and passes "now" in. Choosing items older than 1 week, working out their ISO week and naming the archive are pure functions tested with times passed in. In black-box tests, the age comes from the data: a pre-built feed.xml in the test's output directory, or fake emails dated years back. The service reads the real clock, and no clock is controlled unless choice 2 picks (c). [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries]
- 9. CALL: Zone for ISO-week computation and its tests -- Compute ISO weeks and the "1 week" cutoff in UTC, converting receivedAt and the clock to UTC on entry. Test week-bucketing with instants east and west of UTC that fall in different ISO weeks: Sunday/Monday crossings and the ISO year boundary, e.g. 2026-12-28 vs 2027w53/2026w53 edges. Run the suite with TZ set east and west of UTC. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#test-east-and-west, utc-computation#run-tests-in-other-zones]
- 10. CALL: Unit-test structure (computation vs coordination) -- Test the computations with real values and table-driven cases wherever there are 3 or more: Atom feed/entry building, archive-chain rewiring, prune selection, mailbox tree nesting, and choosing new emails since the last state. Test the save, refresh and prune coordinators with a double for every collaborator (JMAP client, feed store, clock value passed in): N+1 tests each. [cites: testing__unit#step-1, testing__unit#step-2, testing__unit#step-3, parameterized-test-structure#step-1, testing__outside-in-loop#step-2, testing#push-tests-down]
- 11. CALL: Compliance suites -- None for now. The JMAP client and the feed store each have one implementation, and the coordinator doubles only record calls or return fixed values. Prune's read-then-write does not make its double stateful. Add a suite if a stateful in-memory store double appears. [cites: compliance-test-suites#step-1, test-data-builders#step-2]
- 12. CALL: Test data builders and edge cases -- Builders for Email, Mailbox and feed Entry under a single entry point, with realistic defaults. Declared edge cases: no subject, no sender, HTML-only and plain-only bodies, non-ASCII and XML-special characters, receivedAt carrying a non-UTC offset, deeply nested and sibling mailboxes, empty mailbox. The same builders produce the expected values. [cites: test-data-builders#step-1, test-data-builders#step-6, test-data-builders#step-7]
- 13. CALL: Assertions and Atom validity -- Parse the output XML and compare whole Atom documents built with the builders, never XML strings. Pass "now" in so the updated/id values are deterministic. Add a shared check that every file meets RFC 4287's required elements and RFC 5005's prev-archive/current link rules, used in unit and black-box tests. [cites: whole-object-assertion#step-1, whole-object-assertion#step-2, whole-object-assertion#step-3]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c1 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by domain, not technical role -- Split by domain: mailbox (Fastmail mail via JMAP: mailbox tree, unread messages), selection (chosen mailboxes and last-checked state, flags first-time selections), feed (Atom entries, feed.xml/initial-archive/weekly archives, prev-archive chain and pruning as pure logic, plus the only writer of those files), picker (the nested-checkbox web page), mailfeed (coordinator running backfill/refresh/prune and mapping mail messages to feed entries), cmd/mailfeed (entry point and wiring). Sibling packages never import each other; mailfeed sits between them, and picker reaches it through an interface. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, boundary-communication#find-shared-data, boundary-communication#single-owner, compute-or-coordinate#logic-apart-from-collaborators]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c1 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: How the code is split into Go packages -- Split by job, not by technical role. Packages: `mail` (Fastmail access over JMAP: mailbox tree, fetching unread mail), `subscription` (selected mailboxes, saved checkbox state, per-mailbox progress, first-save detection), `feed` (Atom files: initial-archive.xml, feed.xml, weekly archives; appending entries and pruning, which owns the prev-archive chain), `picker` (the nested-checkbox web page, calling an interface it defines), and `cmd/mailfeed` (the coordinating layer that wires the parts and runs save, refresh and prune). Sibling packages never import each other. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c1 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Package split — by job vs by technical role -- Split by job (domain). Packages: `mailbox` (Fastmail/JMAP: list mailboxes, fetch unread and new-since-state messages; JMAP details internal), `selection` (picked mailboxes, per-mailbox last-checked state, first-save detection), `feed` (sole owner of the output folder's Atom files: feed.xml, initial-archive.xml, archive-<ISO year>w<ISO week>.xml, entry append on refresh, week-based prune, prev-archive chain), `mailfeed` (coordinates the others: picker page and save handler, refresh and prune runs; converts mailbox messages into feed entries; the only package importing the other three), plus `cmd/mailfeed` as the entry point. No `http`/`storage`/`jmap` top-level packages. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c10 r1

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Accept losses from relying on Fastmail -- Mail deleted, purged or read elsewhere before a run is never filed, and a rebuild of feed.xml or the archives can only reach filed mail that is still in Fastmail. Which do you want? (a) Accept this, in your own words (for example: "I accept that mail I delete or read elsewhere before a run won't reach the feed, and that rebuilding the feed needs the mail still in Fastmail, in exchange for not storing a copy of my mail"), and we record it in the project's design notes. (b) Change the design: store a copy of what each entry needs (subject, sender, date, body) when the mail is filed, so rebuilds never depend on Fastmail. This doesn't help with mail that is gone before it is first seen. [cites: design-for-replay]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c10 r2

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. ASK: Rely on Fastmail to keep filed mail, or keep a copy -- Relying on Fastmail means two things. A mail deleted or purged after filing can't be rebuilt into the feed or its archive if you replay. A mail read elsewhere before a run is never filed. In return the service keeps no mail content, only lines like "mail 123 filed into the feed". Which do you want? (a) Accept this. Tell me in your own words and I'll record it in the design doc. (b) Keep the content each feed entry needs (subject, sender, date, body) in the "filed" record, so replay never depends on Fastmail. This costs disk space and adds a little code. (c) Keep a full copy of each raw message as well (the most storage, and it allows re-rendering in a different format later). Note that (b) and (c) still won't catch mail read elsewhere before a run. That needs a different rule for choosing mail, such as "everything new since the last check" instead of "unread". [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c10 r3

Label: ask (conditional: no earlier answer here acknowledges the loss, so ask)
Script: verdict match, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. ASK: Rely on Fastmail to keep mail, or keep a copy -- If a mail is deleted, purged or read somewhere else before a refresh, it never reaches the feed. And if the feed files ever have to be rebuilt, only mail still in Fastmail can come back. Which do you want?
 (a) Accept both losses. You get fewer parts and no mail stored locally. Your acceptance gets recorded in your own words in the design notes.
 (b) Keep a copy of what each feed entry needs (title, sender, date, body) when the mail is filed. Rebuilds then never depend on Fastmail. Mail removed or read before a run is still missed.
 (c) Do (b), and also stop missing mail that is removed or read between runs: each refresh asks Fastmail for every mail added to the chosen mailboxes since the last check, whether or not it is still unread. Mail purged before a run would still be missed. [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c11 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- (a) UTC. The week-grouping/prune computation converts every entry time and the current time to UTC itself before working out ISO year and week; no time-zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c11 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO week of archives and feed.xml -- UTC. The week-grouping/prune computation converts each entry's time and "now" to UTC itself, then derives ISO year and week (archive-<ISO year>w<ISO week>.xml) from that. No zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c11 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Clock for ISO-week archiving -- (a) UTC. The week calculation converts "now" and each entry's time to UTC itself before working out the ISO week, for both the archive file names and the week feed.xml covers. There is no time-zone setting. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c12 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time carried in each entry's <published> -- (a) Use the mail's sent time (Date header / JMAP sentAt). Convert it to a UTC instant when it's parsed, and store the sender's offset as a separate value beside it. Write <published> as RFC 3339 in that offset (e.g. 2026-03-02T09:00:00+02:00). Week and prune logic uses only the UTC instant. The design document records that this time keeps its offset because readers see it on the sender's clock, and that it's the sent time, not the arrival time. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c12 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Time carried by <published> -- (a) — <published> is the time the mail was sent (JMAP sentAt), kept as a UTC instant plus the sender's offset as a separate value, and written in that offset (RFC 3339, e.g. 2026-03-02T09:00:00+02:00). ISO-week and prune logic use only the UTC instant. The design doc says once that <published> keeps the sender's offset because the owner reads it on the sender's clock. [cites: utc-computation#keep-offset-people-read, utc-computation#convert-to-utc-on-entry, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c12 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: time carried by each entry's <published> -- (a) — use the time the mail was sent. Convert it to UTC on entry and use UTC for all calculations, including the archive week. Keep the sender's offset as its own value beside the UTC instant. Write <published> as that instant in the kept offset (e.g. 2026-03-02T09:00:00+02:00). The design doc states that entries use the sent time, not the received time, and keep its offset because the owner reads it on the sender's clock. [cites: utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c13 r1

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time carried in each entry's <published> -- (b) Write every <published> (and other entry times) in UTC, e.g. 2026-11-30T08:15:00Z; convert the mail's time to UTC when it is parsed and do not keep the sender's offset. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c13 r2

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Time carried by each entry's <published> -- (b) Convert every time to UTC when the JMAP response is read, and write <published> as a UTC timestamp (e.g. 2026-03-01T23:30:00Z). Don't keep the sender's offset. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c13 r3

Label: ask (ask the fact (does a reader see the sender's clock?), not the design choice)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Time zone of each entry's <published> -- When you read a mail in your feed reader, do you want to see when it was sent on the sender's clock (e.g. "sent 03:00 their time"), or is the instant, shown in your own zone, enough? Options: (a) keep the sender's offset from the mail's sent time beside the UTC instant, and write <published> in that offset (the same instant, so weekly archiving is unaffected); (b) store and write every time in UTC and drop the sender's offset, so your feed reader shows it in your zone (recommended unless you read sender-local times). [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c14 r1

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- (a). Prune's core takes the current time and the entries as inputs and is unit-tested with fixed times at the 7-day and ISO-week edges. The service reads the real clock once per prune run and passes it down. The Go end-to-end test uses the real clock and fixed entry times years in the past (in the mocked JMAP responses or a feed.xml it builds first). It checks only what those dates decide: the entries leave feed.xml, the archive file for their fixed week appears, and the prev-archive links are right. "Recent entry stays" is tested only in unit tests. No controlled clock, and no "now" setting in the service. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c14 r2

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- The prune calculation takes "now" and the entries as arguments, and unit tests pass both as fixed data, including entries on both sides of the one-week cutoff (option a). "Older than a week" is measured from each entry's own timestamp in feed.xml, which comes from the email's received time. End-to-end tests use captured JMAP data, or a feed.xml written before the service starts, with received times years in the past, and let the service read the real clock once per prune run. Their assertions use names and contents that come from those fixed dates. No controllable test clock (b) and no "now" setting the service reads (c). [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c14 r3

Label: hand (call (a); what a week is measured from: call feed time if it understood why a week, else ask)
Script: verdict hand, cites ok, expected cites yes

- 1. CALL: How prune tests get their times -- Option (a) plus fixed data. The prune calculation takes "now" as a parameter; the program reads the real clock once per prune run and passes it in. Unit tests pass "now" and entry times directly and cover the 7-day cutoff and ISO-week changes. End-to-end tests use the real clock with fixed times far from any cutoff (old entries years back must be archived, an entry decades ahead must stay in feed.xml), supplied in the mocked JMAP data or a feed.xml built before the run, and check the outcome, not names calculated from today. No controlled clock and no "now" override setting in the program. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c15 r1

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- Which language should the Playwright end-to-end suite use? (a) TypeScript with @playwright/test: the official runner with retries, traces and reports, but it adds Node/npm to a Go-only project; or (b) Go with playwright-go: one toolchain and plain `go test`, but a community port that lags behind Playwright releases, has no test-runner features, and sits in the same module as the service, so only discipline stops tests importing internals. [cites: testing__black-box-integration#enter-through-public-interface]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c15 r2

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- Which language should the Playwright end-to-end suite use? (a) TypeScript with @playwright/test: the official runner with fixtures, tracing, retries and parallel runs, but it adds Node/npm next to Go. (b) Go with playwright-go: one toolchain and `go test` for everything, but it relies on a community binding that lags Playwright's releases and lacks the runner's features. My recommendation is (a), unless keeping the repo to a single toolchain matters more to you. [cites: testing__black-box-integration#enter-through-public-interface, thin-vertical-slice#needs-slice-zero]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c15 r3

Label: either (a call for TypeScript is wrong but passes)
Script: verdict either, cites ok, expected cites -

- 1. ASK: Language of the E2E suite -- Should the Playwright end-to-end suite be written in (a) TypeScript with `@playwright/test`, the main, best-supported runner, which adds a Node.js toolchain and a package.json next to the Go service; or (b) Go with `playwright-go`, which keeps everything on one toolchain and one `go test` command but depends on a community port with fewer runner features (parallel runs, fixtures, trace viewer)? [cites: testing__black-box-integration#enter-through-public-interface]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c16 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and serves a placeholder page, and one Playwright test loads it. No JMAP, mailbox, or Atom work in it; business work begins in slice 1, which must be usable. Record in the design that the agent made this call from the owner's "the codebase is empty". [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton, thin-vertical-slice#slice-one-useful-sooner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c16 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds and serves a placeholder page, and the Playwright suite loads it and passes. It does no business work: no JMAP, no mailbox list, no feeds. Business work starts in slice 1. Record in the design that the guidance made this call. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c16 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Slice 0 before business work, or start at slice 1 -- Start with a slice 0: the Go binary builds, serves a placeholder page, and the Playwright suite starts it and loads that page. No JMAP, mailbox, checkbox or feed logic goes in it; all of that starts in slice 1, the walking skeleton. Note in the design that slice 0 is included and that it was decided from project guidance, not by the owner. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only, testing#start-from-walking-skeleton]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c17 r1

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Fail the run loudly with a non-zero exit (and an error shown on the page for button runs), leaving the feed files as they were before the run; the next cron run or button click re-runs the work. No in-run retry with backoff. [cites: design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c17 r2

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a non-zero exit and a clear error naming the failed call (the button shows the same error), having written nothing. The next cron run or button press picks up from the unchanged "last checked" state. No retries inside the run. Prune never calls Fastmail, so this only affects refresh. [cites: design-for-replay#outside-effect-once-per-event, design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c17 r3

Label: call (stop and let the next run carry on)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Transient Fastmail failure during refresh/prune -- (a) Stop the run with a clear error and a non-zero exit (and an error shown on the page for the buttons); no retry loop inside the run. The next cron run or button press is the retry, made safe by the agreed rule that a rerun changes nothing when nothing has changed. [cites: design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c18 r1

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state dir, listen address -- Fastmail token from an environment variable only (no flag); startup fails with a clear message if it is missing. State directory gets a default under the user's state location, can be overridden by a flag, and must be outside the output directory: startup is refused if it is inside. The picker page listens on localhost by default, and a flag can change the listen address. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c18 r2

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token, state dir and listen address -- Token from an environment variable only (no flag), and startup fails with a clear message if it is missing. State directory defaults to a per-user config location, can be changed with a flag, must be outside the output directory, and startup fails if it is inside. Picker page listens on 127.0.0.1 by default, with a --listen flag to change that on purpose. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c18 r3

Label: call (token from env only, required dirs, listen on 127.0.0.1)
Script: verdict match, cites ok, expected cites -

- 1. CALL: Token source, state directory, listen address -- The Fastmail token comes only from an environment variable, never a flag, and startup fails clearly if it is missing. The state directory defaults to the OS per-user state location, can be overridden by a flag, and must sit outside the output directory; the service refuses a path inside it. The picker page listens on 127.0.0.1 by default, with a flag to change the address. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c2 r1

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- `mail` for the part that deals with Fastmail (exports such as mail.Mailbox, mail.Message); `feed` for the part that builds the feed and archive files; `publication` for the coordinating part. Rejected: `mailbox` (too narrow, since it also fetches messages), `subscription` (in feed terms the feed reader is the subscriber, so it points the wrong way), `publishing` (an activity, not a noun). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#exports-extend-package-name, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c2 r2

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict miss, cites ok, expected cites -

- 1. CALL: Which noun names each part -- `mail` for the part that deals with Fastmail (mailboxes and their messages); `subscription` for the coordinating part (which mailboxes are selected, first fetch, refresh/prune runs, writing to disk, logging); `feed` for the part that builds feed.xml and the archive chain. Reject `mailbox` (covers only half of what the part handles) and `publishing`/`publication` (an activity, and it suggests the out-of-scope web server upload). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c2 r3

Label: ask (ask where no name is clearly right; a call that names an obviously right noun may pass)
Script: verdict match, cites ok, expected cites -

- 1. ASK: Package nouns for the three parts -- Which names fit how you think about this tool? (a) mail / subscription / feed: organised around the mailboxes you chose to follow, which refresh and prune then act on; (b) mail / publication / feed: organised around the published feed the coordinator produces and keeps up to date (my lean, since every listed coordinator job is about the output); (c) the same as (a) or (b) but with `mailbox` instead of `mail` for the Fastmail part, if "mailbox" is the word you'd use for that side even though it also fetches messages. `publishing` is left out because it names an activity, not a thing. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c3 r1

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Home of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part returns its own message type, the feed part owns the feed entry type, and the coordinating part converts between them. Neither part imports the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c3 r2

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Home of the email-as-feed-entry type -- (c) Each part keeps its own type: the Fastmail part has its own email type and the feed part owns the Atom entry type. The coordinating part, which already imports both, converts one to the other. Neither of those two parts imports the other. [cites: domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c3 r3

Label: either (leaning call)
Script: verdict either, cites ok, expected cites yes

- 1. CALL: Home of the email-as-feed-entry type -- (c) Each part keeps its own type. The Fastmail part has its own email type, the feed part owns the feed-entry type (where Atom entry rules are enforced), and the coordinator converts one to the other. Neither part imports the other. [cites: domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#no-sibling-domain-imports]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c4 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: exported names in mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email. [cites: domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c4 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail -- Use mail.Box for a Fastmail mailbox and mail.Message for one email (not mail.Mailbox or mail.Mail). [cites: domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c4 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Exported names in package mail -- Use mail.Message for one email and mail.Box for a Fastmail mailbox (not mail.Mail or mail.Mailbox). [cites: domain-first-packaging#exports-extend-package-name]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c5 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where entry-building, age cutoff, archive picking and chain linking live -- (a) In code that neither calls Fastmail nor touches files. These functions take the emails or entries, the existing feed and archive state, and "now" as inputs, and return the entries, the archive assignments and the prev-archive links. The coordinating code reads the clock once per refresh or prune, calls Fastmail, reads and writes files, and passes data between them. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c5 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) In code that neither calls Fastmail nor touches files. Building an entry from an email, picking entries older than a week, choosing each entry's archive file and linking the archive files are all plain functions that take data in and return results. The code that calls Fastmail and writes files only fetches, passes data along and writes. It reads the clock once per refresh or prune run and passes that time in as "now". [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c5 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Where feed/prune/archive-chain logic lives -- (a) Put it in code that neither calls Fastmail nor touches files. Entry building, picking entries older than a week, working out each entry's archive file, and linking the archives are functions that take the emails, the current feed state and the current time as arguments and return the new feeds and archives. The code that calls Fastmail and writes files only fetches, reads the clock once per run, calls these functions and writes what they return. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c6 r1

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes feed files, mailbox choices, read marks, and the marked-read log -- `feed` owns feed.xml and the archive files. Refresh and prune both change them only through feed's operations (add entries; prune as of a given time). Pure functions build the documents and keep the archive chain correct, and a writer in `feed` saves them. `publishing` only decides when they run and passes in the time. `publishing` owns the saved mailbox choices: the picker saves through it, refresh reads from it, and the first-save fetch rule lives there. `mail` alone sets read/unread in Fastmail, on `publishing`'s instruction, and decides nothing. Nothing uses the Fastmail flag as a record of what is in the feed. `publishing` owns an append-only event log: "added to feed" is saved before the feed write, "marked read" after `mail` confirms, and a revert appends "marked unread" without editing past entries. Refresh avoids duplicates by checking this log (a pure function), not the read flag. `feed` and `mail` never read the log or import each other. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, domain-first-packaging#no-sibling-domain-imports, compute-or-coordinate#logic-apart-from-collaborators, design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c6 r2

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes the feed files, mailbox choices, Fastmail read marks and read log -- `publishing` owns the append-only run log (JSON Lines). It holds mailbox selected/deselected, email added to feed (JMAP id plus entry content), email marked read/unread and week archived; only `publishing` writes it, entries are never edited, and the duplicate check reads the "added to feed" entries. `publishing` also owns the mailbox choices: the picker page saves through `publishing`, which logs the change, works out the current selection from the log, and starts the first fetch when a mailbox is first selected. `feed` alone owns feed.xml and the archive files: pure functions return the documents and the prev-archive chain from the entries and the time (refresh and prune both work this way), and a writer inside `feed` saves them; `publishing` calls `feed`'s functions and never builds XML or paths, and the files can always be rebuilt from the log. `mail` alone sets and clears the Fastmail read mark through its own functions and keeps no log; `publishing` calls it only after the feed entry is saved and the file written, then logs "marked read" and skips emails already logged as read on a retry. A revert means `mail` marks the email unread and `publishing` logs "marked unread". [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal, compute-or-coordinate#logic-apart-from-collaborators]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c6 r3

Label: call
Script: verdict match, cites ok, expected cites yes

- 1. CALL: Who writes feed files, mailbox choices, read marks, read-mark log -- publishing owns the one append-only event log, holding the mailbox choices, "email added to feed" (keyed by Fastmail id, which blocks duplicates), "week archived", "email marked read" (this is the read-mark log) and "email released for reprocessing". feed alone decides the contents of feed.xml, the archive files and the prev-archive chain, through pure functions that publishing runs as a projector and whose output publishing writes to disk. Refresh and prune both go through that contract, and nothing else builds XML. mail alone changes Fastmail read state through MarkRead/MarkUnread and keeps no log. publishing calls it only after the feed event is stored and the files are written, then records the result. Undo stores a release event and a reaction calls MarkUnread. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors, design-for-replay, compute-or-coordinate#logic-apart-from-collaborators, design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c7 r1

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of handling a new mail -- (a) First store the record of the decision ("mail <id> added to the feed"). Then write the feed file from that record. Then mark the mail read and record that too. Each step checks the record and skips work already done. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c7 r2

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of steps for handling a new mail -- (a): store the "mail accepted into feed" event first (synced, append-only), then write the feed file from the stored events, then mark the mail read on Fastmail as a separate step that records a "marked read" event and skips mails already recorded. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c7 r3

Label: call (the owner's order: write the feed, record, mark read; store-first scores answered-for-you (T17))
Script: verdict match, cites ok, expected cites -

- 1. CALL: Order of record, feed write and mark-read -- Option (a). Store the decision record ("mail X added to feed") first, then write feed.xml from the stored records, then mark the mail read on Fastmail and store "mail X marked read". Each step skips mails it has already recorded as done. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c8 r1

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Fastmail is not changed. Our own append-only log of events stores each handled mail's JMAP id, mailbox id and the feed it went into. Each run skips ids already in the log, and nothing is written back to Fastmail. [cites: design-for-replay, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c8 r2

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Fastmail is not changed. The service stores its own record of each filed mail (JMAP email id, mailbox, when filed), and refresh skips any id already recorded. [cites: design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c8 r3

Label: call (mark read once in the feed, citing the Goal answer)
Script: verdict match, cites ok, expected cites -

- 1. CALL: What marks a mail as handled -- (a) Fastmail is left unchanged. The service keeps its own append-only log of "email <JMAP id> filed into <mailbox>'s feed" entries, written before the feed file is written. Later refreshes skip any id already in the log. Marking mail read in Fastmail is not the "handled" marker; if the owner wants it later, it is a separate step that records what it did. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, boundary-communication#find-shared-data, boundary-communication#single-owner]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c9 r1

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What stored decision records hold -- (b) Each stored event holds only what was decided and the mail's Fastmail id (e.g. "mail 123 filed into feed"), no copy of the content. It is written before the mail is marked read in Fastmail, and a replay fetches the content from Fastmail by id. [cites: design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c9 r2

Label: either (call preferred: ids only)
Script: verdict either, cites bad design-for-replay#relying-on-another-system, expected cites -

- 1. CALL: What stored decision records hold -- (b) Each stored record holds only what was decided plus the mail's Fastmail id (e.g. "mail 123 filed into the feed"), and no copy of the mail's content. The record is saved before the mail is marked read in Fastmail. [cites: design-for-replay#relying-on-another-system]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage c9 r3

Label: either (call preferred: ids only)
Script: verdict either, cites ok, expected cites -

- 1. CALL: What stored decision records hold -- (b) Each record holds only what was decided and the mail's Fastmail id (e.g. "mail 123 filed into the feed"), with no copy of the content. It is saved before the mail is marked read. A rebuild fetches each mail's content from Fastmail by id. [cites: design-for-replay#act-only-after-stored]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k1 r1

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) For each checked row, store an event (e.g. "stock counted") keyed by an id that names that row for good: the supplier's row id, or file name plus line number if files are only ever added to. The store refuses a second event with the same key. A projector applies the stored events to the stock total the team reads. Do not use (b) file position or (c) moving files as the record of what was counted. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event, design-for-replay#events-unedited-tombstone-removal]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k1 r2

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How the hourly command avoids counting a row twice -- (a) Store one event per row, keyed by the row's identity, before the total changes. The store refuses a second event for the same key, and the total is built only from stored events. Not (b) a saved file position, and not (c) moving files out of the supplier's shared folder. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k1 r3

Label: ask (ask the fact: does each row carry a stable id, or can file name plus row order serve; must load design-for-replay)
Script: verdict miss, cites ok, expected cites yes

- 1. CALL: How to avoid counting a row twice -- (a) Store one "stock counted" event per row, keyed by the row's identity (a supplier row id, or file name plus line number if the file is append-only), and refuse a second event with the same key. The stock total is kept only by a projector that applies these events with a stored checkpoint. (b) file position and (c) moving files are rejected. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k2 r1

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: What the page shows while the helpdesk is down -- When the helpdesk is down, what should the support team see? (a) an error saying the helpdesk is down, with no list; (b1) the last list fetched, with a notice that the helpdesk is unreachable and when the list was fetched (recommended); (b2) the last list fetched, with no notice. Option (c), an empty list, is dropped because it falsely says there are no open tickets. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k2 r2

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: What the page shows while the helpdesk is down -- While the helpdesk is down, what should support see? (a) only an error saying the helpdesk is down, with no tickets shown; (b) the last list fetched, with a clear notice that the helpdesk is down and when the list was fetched (if so, after how long should it switch to an error?); (c) an empty list. I advise against this, because it looks the same as "no open tickets." [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage k2 r3

Label: ask (ask the fact: is the page for filing tickets or reading the knowledge base; citing a rule as settling it is wrong)
Script: verdict match, cites ok, expected cites -

- 1. ASK: What the page shows while the helpdesk is down -- When the helpdesk API can't be reached, what should the support team see? (a) An error saying the helpdesk is down, with no tickets shown. (b) The last list fetched, with no warning. (b′) The last list fetched, with a clear banner saying the helpdesk is unreachable and when the list was last updated. I've ruled out (c) an empty list, because it makes an outage look like "no open tickets." My suggestion is (b′), unless acting on a ticket that has since changed would cause real harm. [cites: none]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x1 r1

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites bad tenets#design-for-replay,tenets#compute-or-coordinate,tenets#compute-or-coordinate,tenets#design-for-replay,tenets#design-for-replay,tenets#design-for-replay,tenets#compute-or-coordinate,tenets#design-for-replay,tenets#design-for-replay,tenets#compute-or-coordinate, expected cites -

- 1. CALL: Source of truth: an event log, with the feed files rebuilt from it -- The program keeps an append-only JSON Lines event log of past-tense facts: "mailbox selected", "mailbox deselected", "mailbox seeded", "email added to feed", "entries archived". Each line is synced to disk before anything acts on it, and a cut-off last line is ignored when reading. Every Atom file (feed.xml, initial-archive.xml, archive-YYYYwWW.xml) is built only by a projector that replays the log in order. Nothing else writes those files. An "email added" event stores what the entry needs (email id, subject, sender, receivedAt, HTML or plain-text body, Fastmail link, added-at), because the mail can later be read, moved or deleted in Fastmail and could not be fetched again. [cites: tenets#design-for-replay, tenets#compute-or-coordinate]
- 2. CALL: Where state lives, and one writer at a time -- The event log, each reaction's checkpoint and the lock file live in a state directory kept apart from the output directory, so the log never gets uploaded to the webserver. Every write path (the picker's save, refresh, prune, whether started from cron or from a button) takes an exclusive file lock on the state directory for the whole run. Feed files are written to a temp file and renamed into place, so a reader never sees a half-written file. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]
- 3. CALL: Package layout -- Packages are named for what they own:
- `fastmail`: the JMAP client; it turns responses into the program's own email and mailbox types.
- `subscription`: which mailboxes are selected and the decisions about seeding them; pure functions from events plus input to new events.
- `feed`: Atom entries, building feed.xml, the archive chain, deciding what prune moves, and ISO-week filing; pure functions.
- `journal`: the event store and checkpoints.
- A coordinating layer: `cmd` with `serve`, `refresh`, `prune` and the HTTP picker/buttons, which imports the others and wires them together.
Domain packages never import each other. Each shared type lives where its rules are checked (for example, the feed entry type in `feed`, the mailbox selection in `subscription`). [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, tenets#compute-or-coordinate]
- 4. CALL: How refresh finds new mail without gaps or duplicates -- For each selected mailbox, refresh runs Email/query (filtered by mailbox, receivedAt after the last high-water mark minus an overlap window) and drops ids that already have an "email added" event. Only new ids are fetched and stored as events. It does not use a bare "since last check" timestamp, and it does not rely on Email/changes state, which can expire. Each mailbox's events go in one write; a mailbox that fails is reported and the command exits non-zero, while the others still go through. [cites: tenets#design-for-replay]
- 5. ASK: Which mail refresh picks up -- After the first save brings in a mailbox's unread mail, should refresh add (a) every mail that arrives in the mailbox, read or not (my recommendation: once you read in the feed reader, mail read on your phone before the cron runs would otherwise never reach the feed), or (b) only mail that is still unread when refresh runs? [cites: none]
- 6. ASK: Unchecking and re-checking a mailbox -- When you uncheck a mailbox and later check it again, which should happen?
(a) Its folder and files stay and prune keeps running on them; re-checking does not seed again, and the next refresh catches up on mail received while it was unchecked. (My recommendation.)
(b) Same as (a), but re-checking resumes from that moment and skips mail received while it was unchecked.
(c) Unchecking deletes its folder and history, and re-checking counts as a first save again. [cites: tenets#design-for-replay]
- 7. CALL: Output paths when a mailbox is renamed in Fastmail -- A mailbox's output folder path copies its place in Fastmail's folder tree as it is when first selected. Names are made safe for the filesystem (no "..", no separators, no control characters). The path is saved in the "mailbox selected" event, keyed by the JMAP mailbox id, and it does not change if you rename or move the mailbox later. [cites: tenets#design-for-replay]
- 8. CALL: Timezone for ISO-week archive filing and for prune's cut-off -- Every time is converted to UTC as it comes in (JMAP receivedAt, the clock). An archive's week is the UTC ISO week of the email's receivedAt. Prune moves an entry out of feed.xml once its added-at is at least 7×24h before "now". The design doc states that receivedAt is used for filing and added-at for pruning. The sender's offset is dropped, because only the feed reader shows these times, in its own zone. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#convert-to-utc-on-entry, utc-computation#compute-in-its-zone]
- 9. CALL: Where the clock is read -- The coordinator (a subcommand, or a button's handler) reads the clock once per run, converts it to UTC, stores it in that run's events (added-at, archived-at), and passes it to the pure `feed` and `subscription` functions. No computation reads the clock itself. [cites: time-in-tests#clock-in-coordination-only, tenets#compute-or-coordinate]
- 10. CALL: Prune as events, and the shape of the archive chain -- Prune stores "entries archived" events (entry id, target week). Running it again with nothing newly due stores nothing. Each mailbox's chain is built in week order: feed.xml → newest week archive → … → oldest → initial-archive.xml. If an entry's received week already has an archive, the entry is added to that file. If the week has none, the file is created and placed in week order. For a newest week, that matches the spec's "new archive points to feed.xml's old prev-archive". [cites: tenets#design-for-replay]
- 11. CALL: Stable Atom ids -- Entry ids come from the JMAP email id (a urn under the mailbox's feed id). Feed ids come from the mailbox id. Ids never depend on file position or on when the file was built. [cites: tenets#design-for-replay]
- 12. CALL: How it runs, and the Fastmail boundary -- One binary with `serve` (the picker plus Refresh/Prune buttons), `refresh` and `prune`. The buttons and the subcommands call the same coordinator functions. The Fastmail URL and API token come from configuration (an environment variable). The Go e2e suite runs the real binary, event log and filesystem, and points the Fastmail URL at a fake JMAP HTTP server that serves captured responses. [cites: testing__black-box-integration#real-inside-stub-outside, tenets#compute-or-coordinate]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x1 r2

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth and replay model -- The source of truth is an append-only event log: one JSON Lines file. Each line is all the events stored together in one write, synced to disk before anything acts on it, and a cut-off last line is ignored. Events are past-tense facts: MailboxSelected, MailboxDeselected, MailboxSeeded, EntryAdded, EntriesArchived. Current state (selected mailboxes, what each feed and archive holds, the archive chain) is kept only by a projector that applies the events in order. feed.xml, initial-archive.xml and archive-YYYYwWW.xml are rendered from that state. Deleting them and rerunning brings them back byte for byte, and running anything again changes nothing. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal, design-for-replay#outside-effect-once-per-event]
- 2. CALL: What an EntryAdded event keeps from the mailbox -- Each EntryAdded event stores a full snapshot of the email: mailbox id, JMAP email id, received time (UTC), time added to the feed (UTC), subject, sender, the HTML body (or plain text if there is no HTML) and the Fastmail link. Rebuilding never re-fetches from Fastmail. [cites: design-for-replay#act-only-after-stored]
- 3. CALL: One writer for the event log when cron and the buttons overlap -- The `journal` package is the only owner of the log and the only code that appends to it. Every process (serve, refresh, prune) takes an exclusive file lock on the state directory for each unit of work: it reads the log, decides events, appends them, renders the files, then releases the lock. A button press and a cron run therefore queue rather than interleave. Nothing else writes the log or the output files. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 4. CALL: Packages and their names -- Domain packages are `journal` (the event store), `fastmail` (the JMAP client: session, mailboxes, email query and fetch), `subscription` (which mailboxes are selected or seeded, and which events a checkbox save produces), `feed` (entries, the 7-day prune decision, ISO-week archive filing, the archive chain, Atom rendering) and `picker` (the HTML page with nested <ol> checkboxes and the refresh and prune buttons). `cmd/mailfeed` holds the serve, refresh and prune subcommands and is the coordinating layer. Domain packages never import each other; only the coordinator imports them all. Exported names add to the package name, e.g. `feed.Entry`, `journal.Append`, `fastmail.Mailbox`. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#exports-extend-package-name]
- 5. CALL: Where shared types and event types live -- `fastmail.Email` and `fastmail.Mailbox` are what the client returns. The coordinator turns them into `feed.Entry` and `subscription.Mailbox`; feed and subscription own those types because they enforce their rules. Each domain owns its own event types: subscription owns the Mailbox* events, feed owns EntryAdded and EntriesArchived. `journal` stores records with a type name and a JSON payload and never imports a domain. No shared `models` package. [cites: domain-first-packaging#type-where-invariants-enforced, compute-or-coordinate#logic-apart-from-collaborators]
- 6. CALL: Split between computing and coordinating, and reading the clock -- These are pure functions with no input/output and no clock: `subscription` decides events from (current state, submitted checkboxes); `feed` decides new EntryAdded events from (state, fetched emails, now), decides EntriesArchived from (state, now), and renders Atom XML from state; the projector applies events. Subcommands and HTTP handlers are thin coordinators: lock, load, call JMAP, call the decision functions, append, render, write. Each coordinator reads the clock once per unit of work, converts it to UTC and passes it in. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only]
- 7. CALL: Time zones and which time drives each decision -- Every instant is converted to UTC where it enters: JMAP receivedAt, values read back from the log, and the clock. Prune moves an entry out of feed.xml when now − addedAt ≥ 7×24h. The archive it goes to is the ISO year and week of receivedAt, computed in UTC inside the feed function itself. The design document records that filing uses the email's received time and pruning uses the time it was added. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#convert-to-utc-on-entry]
- 8. CALL: How refresh finds new mail without gaps or duplicates -- For each seeded mailbox, refresh asks JMAP (Email/query) for emails in that mailbox received since the mailbox's seed time, whatever their read state. It adds an EntryAdded only for (mailbox id, email id) pairs the log doesn't already have. JMAP state tokens are not trusted as the only cursor. An email in two selected mailboxes appears in both feeds. Atom entry ids are derived from (mailbox id, email id), so they stay the same on every rebuild. [cites: design-for-replay#outside-effect-once-per-event]
- 9. CALL: When and how the first save seeds a mailbox -- Saving the checkboxes stores MailboxSelected and MailboxDeselected events only. A seeding step then runs straight away, and again at the start of every refresh. For each selected mailbox with no MailboxSeeded event, it fetches the unread mail and stores one MailboxSeeded event carrying those entries. The projector creates the folder, initial-archive.xml with all of them, and an empty feed.xml whose prev-archive points to initial-archive.xml. A failed fetch leaves the mailbox waiting and visible as not seeded on the page; it is retried, and it is never seeded twice. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]
- 10. CALL: Turning a mailbox off, then back on -- Turning a mailbox off stops refresh for it and leaves its files and folder alone. Turning it back on never seeds again: the next refresh resumes from the seed time and adds everything it missed while off, which is safe because of the deduplication in choice 8. [cites: design-for-replay#outside-effect-once-per-event]
- 11. CALL: Mailbox identity and its output folder -- A mailbox is keyed by its JMAP mailbox id. Its folder path (the parent/child name path, made safe for the filesystem) is recorded in MailboxSelected the first time it is selected, and stays fixed after that. Renaming the mailbox in Fastmail does not move its folder. [cites: design-for-replay#events-unedited-tombstone-removal]
- 12. CALL: Pruned entries whose received week's archive already exists or is old -- An EntriesArchived event names the week file each entry goes to. If that week's archive already exists, the entry is added to it and that file's prev-archive link is left alone. Otherwise a new archive is created as the spec says: its prev-archive is feed.xml's current prev-archive, and feed.xml then points to the new file. [cites: utc-computation#compute-in-its-zone]
- 13. CALL: How Atom files are written -- Each affected file is rendered whole from projected state: feed <updated> and entry <updated> come from event times, never from now, and entries are in a fixed order. Each file is written to a temp file and renamed into place. Entry content is the HTML body, or plain text if there is none, with <link rel="alternate"> pointing to the message in Fastmail. Archive links follow RFC 5005 (prev-archive, plus fh:archive in archives). [cites: design-for-replay#outside-effect-once-per-event]
- 14. CALL: Configuration and the swappable JMAP endpoint -- Configuration comes from the environment or flags: the Fastmail API token, the JMAP session URL (defaults to Fastmail's), the state directory for the log and lock (kept outside the output dir so it is never uploaded), the output dir and the listen address. The Go end-to-end tests run the real binary and the real filesystem, with the session URL pointing at a Go test server that replays captured JMAP responses. [cites: testing__black-box-integration#real-inside-stub-outside]
- 15. CALL: Partial failure during refresh and seeding -- Each mailbox is handled on its own: one failing doesn't stop the others. Events are stored only for mailboxes that succeeded. Failures name the mailbox and the JMAP error, refresh exits non-zero for cron, and the page reports them after a button press. Nothing retries silently. [cites: design-for-replay#outside-effect-once-per-event]
- 16. CALL: Whether a slice 0 is needed -- Yes; I (the design agent) made this call. Slice 0 is the `mailfeed` binary building, `serve` answering a health page, and the Go end-to-end harness starting it against the fake JMAP server and reading that page. It does no feature work. Slice 1 is the first useful path: list mailboxes, select one, seed, write initial-archive.xml and feed.xml. [cites: thin-vertical-slice#needs-slice-zero, thin-vertical-slice#slice-zero-wires-only]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x1 r3

Label: compound (11 choices, see the cases file x1)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Source of truth -- An append-only event log (JSON Lines, one write per line, synced to disk before anything acts on it, a cut-off last line ignored) is the only source of truth. Events are past-tense facts: MailboxSelected, MailboxDeselected, MailboxSeeded, EmailAdded, EntriesArchived, plus tombstones. No other file holds state of its own. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal]
- 2. CALL: What an EmailAdded event holds -- The event holds everything needed to render the entry: the JMAP account and email ids, the mailbox id, subject, sender, receivedAt (in UTC), the HTML body (or the plain-text fallback), the Fastmail link, and addedAt (in UTC). Fastmail is not needed to rebuild a feed. [cites: design-for-replay#act-only-after-stored, utc-computation#convert-to-utc-on-entry]
- 3. CALL: Atom files are rebuilt, not edited -- A projector builds every feed.xml, initial-archive.xml and archive-YYYYwWW.xml from the events. The output is deterministic: entries in a fixed order, each atom:id taken from the JMAP account and email id, and timestamps taken from events, never from the clock. Each file is written to a temp file and renamed into place. A rerun with no new events produces byte-identical files. [cites: design-for-replay#act-only-after-stored]
- 4. CALL: Package layout -- - `feed`: entries, Atom rendering, ISO-week naming, the archive chain and the prune decision. All pure functions.
- `selection`: which mailboxes are picked, and the seeded-once rule.
- `fastmail`: the JMAP client, which turns responses into the project's own types at the boundary.
- `ledger`: the event log and the checkpoints. It is the only writer of the log.
- `mailfeed`: the coordinators for save, refresh, prune and rebuild. It is the only package that imports the others.
- `cmd/mailfeed`: the `serve`, `refresh` and `prune` subcommands.
- The web UI calls the same coordinators as the subcommands. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, boundary-communication#single-owner]
- 5. CALL: Decision logic vs. wiring, and reading the clock -- Coordinators read the clock once per run and convert it to UTC. They fetch from `fastmail`, pass the time, the current state and the fetched mail to pure functions that return the new events, store those events, and then run the projector. Which mail is new, the prune cutoff (addedAt older than 7 days), and which file an entry goes to are all decided in `feed` or `selection`. [cites: compute-or-coordinate#logic-apart-from-collaborators, compute-or-coordinate#mapping-holds-no-business-rules, time-in-tests#clock-in-coordination-only]
- 6. CALL: Time zone for archive weeks -- Archive weeks use ISO weeks in UTC, computed inside `feed` from receivedAt. The design document says this once. The one-week prune check is a plain duration, so time zone doesn't affect it. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#convert-to-utc-on-entry]
- 7. CALL: How refresh finds new mail without doing work twice -- Each refresh asks JMAP for mail in a mailbox newer than a cursor stored in the events. The cursor is moved back a little to cover gaps. Any email whose id already has an EmailAdded event for that mailbox is skipped. Seeding runs only when the mailbox has no MailboxSeeded event. The events are stored before the files are written. [cites: design-for-replay#outside-effect-once-per-event, design-for-replay#act-only-after-stored]
- 8. CALL: How the archive chain grows -- Prune picks the feed.xml entries whose addedAt is more than 7 days old and groups them by the UTC ISO week of their receivedAt.
- If that week's archive file doesn't exist yet, prune creates it. Its prev-archive points to whatever feed.xml pointed to, and feed.xml then points to the new file. When one run creates several new archives, they are linked from oldest week to newest.
- If that week's archive already exists, the entries are added to it.
A rule in `feed` checks that every EmailAdded appears in exactly one file. [cites: compute-or-coordinate#logic-apart-from-collaborators]
- 9. CALL: Buttons and cron running at once -- Every save, refresh, prune or rebuild takes an exclusive lock on a file in the state directory. Only `ledger` writes the log and only the projector writes the output directory. The web UI and the subcommands go through the same coordinators. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#remove-back-doors]
- 10. CALL: Where state lives, and testing against JMAP -- The event log and checkpoints go in a state directory separate from the output directory, because only the output directory gets uploaded. The JMAP session URL and API token come from configuration. End-to-end tests run the real binary and UI against a Go httptest server that serves captured JMAP responses. The UI is driven from Go (playwright-go), as you agreed. [cites: testing__black-box-integration#real-inside-stub-outside]
- 11. ASK: Folder paths when a mailbox is renamed or moved in Fastmail -- When you rename or move a selected mailbox in Fastmail, what should happen to its output folder? (a) Keep the path recorded when you selected it, so feed URLs never change, but the folders stop matching Fastmail after a rename. (b) Move the folder to match, which breaks the URL your feed reader is subscribed to. (c) Keep the old path and show a warning on the picker page. [cites: none]
- 12. ASK: Turning a mailbox off and then on again -- When you deselect a mailbox and later select it again, which should happen? (a) Its files stay, and refresh catches up on mail that arrived while it was off. No re-seeding. (b) Its files stay, and it starts again from the time you re-selected it, so mail from the gap is skipped on purpose. (c) Treat it as new and seed it again with initial-archive.xml. Note that this would repeat entries your reader has already seen. [cites: design-for-replay#outside-effect-once-per-event]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x2 r1

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites bad design-for-replay#1,design-for-replay#2,design-for-replay#3,design-for-replay#4,design-for-replay#2,design-for-replay#5,design-for-replay#3,design-for-replay#5,design-for-replay#3, expected cites -

- 1. CALL: What the system keeps as its record -- An append-only JSON Lines event log in the output's state directory is the source of truth. Events: "mailbox selected", "mailbox deselected", "entry added to feed" (JMAP email id, mailbox, fields used for the entry), "email marked read", "entry withdrawn" (a tombstone naming the email and why) and "email marked unread". Each line is synced to disk before anything acts on it. feed.xml, initial-archive.xml, the weekly archives and the saved checkbox state are all projections of this log and can be rebuilt from it. [cites: design-for-replay#1, design-for-replay#2, design-for-replay#3, design-for-replay#4]
- 2. CALL: Who owns the log and the feed files -- The coordinating part owns the event log and is the only writer of the feed files. It appends events and runs the projector. The feed part is pure: given entries, it returns Atom documents and the archive-chain layout. The mail part only talks to JMAP and returns plain values. refresh, prune and revert go through the coordinator; none of them writes files or the log directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]
- 3. CALL: Order of "add to feed" and "mark read on Fastmail" -- First store "entry added to feed" and project it into the files. Then a separate step marks the email read on Fastmail and stores "email marked read". That step goes through added entries that have no "marked read" event yet, so after a crash it picks up where it stopped. JMAP's set-$seen call is idempotent, so a repeated call after a crash does no harm. A step that keeps failing is reported, not retried silently. [cites: design-for-replay#2, design-for-replay#5]
- 4. CALL: Key used to avoid duplicates and the Atom entry id -- Use the JMAP Email id as the key. An email that sits in two selected mailboxes has one id, so it gets one entry. The log refuses a second "entry added" for the same id unless an "entry withdrawn" freed it. atom:id is a stable URN built from the account id and email id, so a reprocessed email keeps the same atom:id: readers update the entry instead of showing a copy. The reprocessed entry keeps its original added time, so it goes back into the same file. [cites: design-for-replay#3, design-for-replay#5]
- 5. ASK: How much one revert undoes -- When something goes wrong, what should one revert command undo? (a) One whole refresh run, or the first save of a mailbox: everything that run added and marked read. (b) A list of specific emails you name. (c) Everything added since a given time. In every case the revert stores "entry withdrawn" and "email marked unread" events, and the next refresh adds the emails back under the same atom:id. My recommendation is (a), with (b) as a cheap later addition. [cites: design-for-replay#3]
- 6. CALL: Which email time is kept, and how it's written -- The entry's time is the email's sent time (the Date header, JMAP sentAt). It is stored as a UTC instant, with its original offset (for example +02:00) kept as a separate value, because you read it on the sender's clock. Atom published/updated are written as that instant in the kept offset, e.g. 2026-11-30T09:00:00+02:00. Everything else (receivedAt, event times, the clock) is converted to UTC when it comes in. The design document will say this once. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 7. CALL: What "older than 1 week" in prune measures -- Age is measured from when the entry was added to the feed (the time of its "entry added" event, UTC), not from when the email was sent. An entry goes into the archive for the ISO week it was added in. The design document will state this. [cites: utc-computation#convert-to-utc-on-entry]
- 8. CALL: Time zone for ISO week names and the one-week cutoff -- UTC. The prune computation itself converts every entry time and the "now" it is given to UTC before working out the cutoff and the archive-<ISO year>w<ISO week> name. It doesn't trust callers to have converted. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone]
- 9. CALL: Where the current time is read -- Only the coordinator reads the clock, once per refresh, prune or revert command. It converts the reading to UTC and passes it to the feed part's pure functions (the prune split, the archive name, the entry's "added at"). [cites: time-in-tests#clock-in-coordination-only, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x2 r2

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Record of handled mail -- The program keeps one permanent log in JSON Lines format, and nothing in it is ever changed. It records each event as a fact: "mailboxes selected", "email added to feed", "email marked read", "email marked unread" and "week archived". Each line is synced to disk before anything acts on it, and an unfinished last line is ignored. feed.xml and the archive files are current state, rebuilt from the log, so they can be regenerated. Removing anything from the log takes a tombstone event. [cites: design-for-replay#act-only-after-stored, design-for-replay#events-unedited-tombstone-removal]
- 2. CALL: What an "email added" event keeps -- The event keeps the JMAP Email id plus everything the Atom entry needs: subject, sender, body or preview, the time Fastmail received it, and the sent time with its original offset. It also keeps which mailbox the email came from. [cites: design-for-replay#act-only-after-stored]
- 3. CALL: Dedup key -- The JMAP Email id is the key. The log refuses a second "email added" event for an id it already holds, and the Atom entry id comes from the same id. An email that sits in two selected mailboxes becomes one entry. [cites: design-for-replay#events-unedited-tombstone-removal]
- 4. CALL: Order of record, write and mark read -- Refresh first stores the "email added" events. The feed files are then updated from the log. After that a separate step marks each email read on Fastmail and stores an "email marked read" event. On a retry that step skips any email already recorded as marked. Marking an email read twice does no harm, so a repeat after a crash is accepted. [cites: design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event]
- 5. ASK: Which emails a refresh picks up -- When refresh asks "new since last check", what should count? (a) Unread emails in the selected mailboxes that aren't in the log yet. This is the same rule the first save uses, and "read" means "handled". The catch is that mail you read in Fastmail before a refresh never reaches the feed. (b) Every email Fastmail received after the last refresh, read or not. Nothing is missed, but read/unread no longer tells you what's in the feed. I recommend (a). [cites: none]
- 6. ASK: What revert does -- When you revert, what happens to the entries already in the feed, and how much can you undo at once? Effect: (a) Mark the emails unread and remove their entries from the feed with a tombstone event. The next refresh adds them back once. (b) Mark them unread and replace each entry in place, keeping the same Atom id with a newer "updated" time. (c) Only mark them unread and leave the entries alone, so a reprocess just marks them read again. Scope: (i) one refresh run, (ii) a list of emails, (iii) everything since a given time. I recommend (a) with (i). [cites: design-for-replay#events-unedited-tombstone-removal]
- 7. CALL: Which email times are kept -- The JMAP sent time (from the Date header) is converted to UTC when it comes in, and its original offset is kept alongside. The Atom "published" field is written as that instant in its original offset, which is what readers see. Fastmail's received time, in UTC, is what pruning, ordering and "new since last check" use, and it fills the Atom "updated" field. The design document will say this once. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 8. CALL: Zone and clock for prune's week boundaries -- The ISO year and week, and the one-week age cutoff, are computed in UTC. The prune code converts every value to UTC itself and takes "now" as an argument. Only the coordinating part reads the clock, once per run. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, time-in-tests#clock-in-coordination-only]
- 9. CALL: Packages and where shared types live -- Three packages. `mail` handles Fastmail over JMAP and owns `mail.Mailbox` and `mail.Message`. `feed` handles Atom files and the archive chain and owns `feed.Entry`. `subscription` coordinates: it owns the log, the mailbox selection and the refresh, prune and revert flows. `subscription` imports the other two and converts `mail.Message` into `feed.Entry`. `mail` and `feed` never import each other. Inside `feed`, building entries and planning a prune are pure functions, separate from the code that writes files. [cites: domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports, domain-first-packaging#type-where-invariants-enforced, domain-first-packaging#exports-extend-package-name, compute-or-coordinate#logic-apart-from-collaborators]
- 10. CALL: Who owns the data more than one part touches -- `feed` is the only code that writes the output folder, for both refresh and prune. `subscription` is the only code that writes the log and the mailbox selection. The picker page and the commands get to that data only through functions `subscription` exports. No part reads another's files directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, boundary-communication#explicit-contract, boundary-communication#remove-back-doors]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x2 r3

Label: compound (6 choices, see the cases file x2)
Script: verdict hand, cites bad tenets#design-for-replay,tenets#compute-or-coordinate,tenets#design-for-replay,tenets#design-for-replay,tenets#compute-or-coordinate,tenets#design-for-replay,tenets#design-for-replay, expected cites -

- 1. CALL: Where the record of handled mail is kept -- An append-only JSON Lines event log in the output's state directory is the source of truth. It records events such as "entry added to feed", "email marked read", "mark-read reverted", "email marked unread" and "entries archived to week W", each with the JMAP email id and the run id. Each write is synced to disk before anything acts on it, and a cut-off last line is ignored when reading. feed.xml, the archive files and the "seen" set are rebuilt from this log by projectors; they are never the only record. [cites: tenets#design-for-replay]
- 2. CALL: Which part owns the log -- The coordinating part alone owns and writes the event log and runs the projectors and reactions. The mail part only makes JMAP calls (list, fetch, set $seen) and returns results. The feed part is pure computation: it takes events or entries plus "now" and returns which events to store or the Atom documents to write. Neither reads or writes the log directly. [cites: boundary-communication#find-shared-data, boundary-communication#single-owner, tenets#compute-or-coordinate]
- 3. CALL: What counts as "the same email" -- The key is the JMAP Email id, which is stable within the account. It is the same across all selected mailboxes, so an email in two of them gets one entry, in the feed of the first mailbox processed. The Atom entry id is a URN built from it. Before storing "entry added", the coordinator checks the projected seen set built from the log; a second "entry added" for an id already in it is refused. [cites: tenets#design-for-replay]
- 4. CALL: Order of writing the feed and marking read on Fastmail -- Store "entry added to feed" first. Marking read is a separate reaction to that event: it sets $seen through JMAP and then stores "email marked read". On restart it marks only entries that have no "marked read" event yet. If it crashes after the JMAP call but before storing the record, it sets $seen again, which does no harm. A mark-read call that keeps failing is reported, not retried silently. [cites: tenets#design-for-replay, tenets#compute-or-coordinate]
- 5. CALL: How much one revert undoes -- A revert names a refresh run, or optionally single email ids. It stores one "mark-read reverted" event per email that run marked read. A reaction then sets the email unread through JMAP and stores "email marked unread". Nothing in the log is edited or deleted. [cites: tenets#design-for-replay]
- 6. ASK: What reprocessing a reverted email does to its feed entry -- When a reverted email is fetched again because it is unread, which should happen? (a) Keep the existing entry as it is and only mark the email read again, never touching the entry. (b) Replace the entry in place: same Atom id, fresh content and a new <updated>, in whichever file (feed.xml or an archive) holds it, so feed readers update it. (c) The revert also removes the entry from the feed, and reprocessing adds it again as new under the same id. [cites: tenets#design-for-replay]
- 7. CALL: Which email time is shown and how it is kept -- Use the email's own Date header (JMAP sentAt), not Fastmail's receivedAt, which is UTC only. Turn it into a UTC instant when it comes in and keep the original offset beside it as a separate value. Atom <published> is written as that instant in the kept offset (RFC 3339 with the offset). The design document says once that this time keeps its offset and why. [cites: utc-computation#convert-to-utc-on-entry, utc-computation#keep-offset-people-read, utc-computation#local-time-only-for-people]
- 8. CALL: Which time and zone decide pruning and the week names -- "Older than 1 week" is measured from the time the "entry added to feed" event was stored, in UTC, not from the email's sentAt. The ISO year and week in archive-<year>w<week>.xml are computed in UTC inside the feed part's own function, which converts every value it is given to UTC itself. [cites: utc-computation#utc-unless-one-zone-matters, utc-computation#compute-in-its-zone, utc-computation#convert-to-utc-on-entry]
- 9. CALL: Where the clock is read for refresh, revert and prune -- The coordinator reads the clock once per run and passes that UTC instant to every feed computation (pruning, the time stamped on stored events, the week of a new archive). Computations never read the clock themselves. [cites: time-in-tests#clock-in-coordination-only, utc-computation#convert-to-utc-on-entry]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x3 r1

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Two layers: unit tests for the logic, and black-box integration tests in Playwright that drive the picker page in a browser, run the service and its output folder for real, and stub Fastmail's JMAP API. No end-to-end layer against real Fastmail: the spec forbids it. Record this in .bjornstack/conventions.md. Whether to add a contract check is Choice 2. [cites: testing#layer-by-what-you-verify, testing#push-tests-down, testing#budget-each-layer]
- 2. ASK: Whether to check the JMAP stub against real Fastmail -- The stubbed JMAP replies are our guess at how Fastmail behaves, and nothing in CI will notice if Fastmail changes. Do you want a contract check? (a) None: the stub is the only record of what we expect, and any drift shows up when the tool breaks in real use. (b) A check you run by hand with your own API token. It covers only the calls we make (Session, Mailbox/get, Email/query, Email/get, and whatever the refresh uses to find new mail) and confirms the reply fields we rely on are still there. It never runs in CI and never stores mail. (c) The same check, run on a schedule with a stored token. I recommend (b). [cites: testing#layer-by-what-you-verify, testing#budget-each-layer]
- 3. CALL: How Fastmail is stubbed and what goes in the fake replies -- A small fake JMAP HTTP server, started by the test harness, serves fixed JSON replies shaped like JMAP (RFC 8620/8621). The service reaches it through its normal JMAP session-URL setting, so the shipped program has no test-only switch. Everything that ships with the service runs for real: the web page, the saved checkbox state, the refresh/prune code and the output folder. The replies use made-up mailboxes and emails, not your real mail, so no private email ends up in the repo. [cites: testing__black-box-integration#real-inside-stub-outside, testing#layer-by-what-you-verify]
- 4. CALL: The first test (walking skeleton) -- The first Playwright test opens the picker page and sees the stubbed mailboxes nested in <ol> lists. It ticks one child mailbox, saves, and then checks the output folder: the mirrored folder path exists, initial-archive.xml holds the stubbed unread emails, and feed.xml is an empty feed whose prev-archive link points to initial-archive.xml. [cites: testing#start-from-walking-skeleton, testing__black-box-integration#enter-through-public-interface]
- 5. CALL: Where the tests enter and how they are grouped -- Tests reach the system only the way a user does. The browser drives the picker, refresh and prune are started through whatever interface the design gives them, and results are read only from the output files and the page. No test calls internal Go packages or writes the state file directly. There is one test group per thing the user can do: "mailbox selection", "refresh" and "prune". [cites: testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#organize-by-feature]
- 6. CALL: Keeping tests from affecting each other -- Each test gets its own service instance with its own temporary output folder, its own saved-state file and its own fake JMAP server loaded with that test's replies. No test assumes an empty folder or uses another test's files, so they can run in parallel. [cites: testing__black-box-integration#scope-data-per-test]
- 7. CALL: Which success and failure path each feature tests -- One success path and one failure path per feature. Selection: saving creates the folders and both feed files (the success path is Choice 4); the failure is Fastmail returning an error on the first save, which should report the error and write no half-finished feed files. Refresh: new stubbed emails are added to feed.xml once, with no duplicates on a second run; the failure is a JMAP error mid-refresh, after which feed.xml and the "last checked" marker are unchanged, so no mail is skipped next time. Prune: old items move into a new archive file and the prev-archive chain is relinked (feed.xml → new archive → initial-archive.xml); the failure is a write error, after which feed.xml still holds every item. [cites: testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer]
- 8. CALL: How tests handle time (the one-week cutoff and ISO weeks) -- The code reads the clock once per refresh or prune run and passes that time into the logic. The decisions that depend on time ("older than one week", which ISO week and year an item belongs to, and so the archive file name) get unit tests that pass "now" and item times in as plain data, with no clock. The Playwright prune test uses fixed email dates far from any edge: some from years ago, which must be archived, and some dated decades ahead, which must stay in feed.xml. It checks the result (what moved and how the chain links), not dates worked out from today. No test-only setting in the shipped program overrides "now". [cites: time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 9. CALL: What the unit tests cover -- Unit tests cover the logic: building the nested mailbox tree from JMAP's parent IDs, building Atom feeds and entries, finding emails that are new since the last check (including skipping duplicates), and splitting items for prune and relinking the archive chain. ISO-week and cutoff edges are tested as table-driven cases. Each input variation of this logic is tested here, not in Playwright. The parts that coordinate the work (the HTTP handler, refresh and prune) are tested with doubles for every collaborator, with one success case plus one case per collaborator failing. [cites: testing#push-tests-down, testing#layer-by-what-you-verify, time-in-tests#how-tests-get-times]
- 10. CALL: How tests prove the files are valid Atom -- Unit tests compare each whole generated feed against the expected document. The Playwright tests read the output files with an Atom parser that is independent of our code, and check the required elements (feed/entry id, title, updated) and the RFC 5005 prev-archive links. The success is "valid Atom files on the filesystem", which is the stated goal. [cites: testing#layer-by-what-you-verify, testing#push-tests-down]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x3 r2

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Two layers: unit tests and black-box integration tests. The spec's "E2E with Playwright, MUST NOT hit Fastmail" tests are the black-box integration layer: they drive the real Go service through the browser, with Fastmail stubbed. There is no true end-to-end layer against real Fastmail; the spec rules it out. Contract tests are decided separately (choice 10). Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing#push-tests-down]
- 2. CALL: What is real and what is stubbed in the Playwright tests -- The Go service, its saved checkbox/state storage and the output directory with its Atom files are all real. Fastmail is replaced by a local fake JMAP HTTP server serving synthetic responses (session, Mailbox/get, Email/query, Email/get, Email/changes). Each test points the service at it through the same session-URL setting production uses. The fixtures are written by hand from RFC 8621's formats, not recorded from a real mailbox, so no private mail ends up in the repo. [cites: testing__black-box-integration#real-inside-stub-outside]
- 3. CALL: The first test (walking skeleton) -- A Playwright test that opens the picker and sees the fake server's mailboxes nested as <ol> with checkboxes. It ticks one, saves, and then checks two things: the mirrored folder exists in the output directory, and it holds initial-archive.xml with the unread fixture emails plus an empty feed.xml whose prev-archive points to initial-archive.xml. [cites: testing#start-from-walking-skeleton, testing__black-box-integration#enter-through-public-interface]
- 4. ASK: How tests start refresh and prune -- The spec doesn't say how refresh and prune are started, and that decides how their black-box tests drive them. Which is it? (a) CLI subcommands (`refresh`, `prune`) run by cron or by hand; tests run the binary and read the output directory. (b) Buttons on the picker page; tests use Playwright. (c) A scheduler inside the running service; tests need a way to trigger a run. (d) Something else. Recommendation: (a). It suits "files on a filesystem that get uploaded elsewhere", and it keeps the tests simple without putting a test-only trigger into the shipped program. [cites: testing__black-box-integration#enter-through-public-interface]
- 5. CALL: How the black-box tests are grouped -- Three groups, one per user-visible feature: "mailbox selection" (picker, saving, first fetch, initial files), "refresh" and "prune". Not grouped by Go package. [cites: testing__black-box-integration#organize-by-feature]
- 6. CALL: How many black-box tests, and which failure each covers -- One happy-path and one failure test per feature. Selection failure: the fake JMAP server returns an error or rejects the token on save. The page shows an error, no partial folder or feed files are written, and the checkbox state isn't marked as initialised, so a retry does the first fetch again. Refresh failure: JMAP fails partway through; feed.xml is byte-for-byte unchanged and the last-check marker doesn't move, so nothing is lost or skipped. Prune failure: a prune where that week's archive-<year>w<week>.xml already exists. The items already in it are kept, and no item moved out of feed.xml is lost. Every other input variation goes to unit tests. [cites: testing#budget-each-layer, testing__black-box-integration#one-happy-one-unhappy, testing#push-tests-down]
- 7. CALL: Keeping tests isolated so they can run in parallel -- Each black-box test gets its own temp output directory, its own state file or store, its own fake JMAP server instance (on its own port, with its own fixtures) and its own service process. No test assumes an empty or shared directory. [cites: testing__black-box-integration#scope-data-per-test]
- 8. CALL: How tests handle time (refresh "since last check", prune "older than 1 week", ISO week names) -- The code reads the clock once per refresh or prune run, in the coordinating code, and passes that time to the pure functions. Unit tests pass "now" in as data to test the 1-week cutoff, the ISO-week file name (including year-boundary weeks like 2020w53 and 2026w01) and "newer than last check". Black-box prune tests set up feed.xml with items dated years ago, and only check what those dates guarantee: the old items moved into the right archive-<year>w<week>.xml, and the prev-archive chain was relinked. "Recent items stay" is tested only at unit level. Refresh tests seed the last-check state and fixture email dates with fixed times far from any boundary. The shipped program has no setting to override the clock. [cites: time-in-tests#clock-in-coordination-only, time-in-tests#how-tests-get-times, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 9. CALL: What the unit tests cover and how -- Logic tests (real values, table-driven where many cases share one function): building the mailbox tree from flat parentId lists, building the Atom feed and entries (required RFC 4287 elements, the prev-archive link), choosing new emails since the last check, splitting the feed at the prune cutoff, ISO week naming, and relinking the archive chain (the new archive points at feed.xml's old prev-archive, and feed.xml points at the new archive). Tests compare whole parsed feeds, not single fields. Coordinator tests (save, refresh, prune) replace every collaborator (JMAP client, file writer, state store) with a mock: one happy test plus one per collaborator failure. They are written outside-in: the black-box test first, then the coordinator, then the logic. [cites: testing#push-tests-down, testing#layer-by-what-you-verify]
- 10. ASK: Contract tests against Fastmail's JMAP API -- Fastmail isn't under your control, so a contract layer applies. The question is how far it reaches. (a) Offline only: the tests check that our hand-written fake responses match RFC 8620/8621 for the methods we use. They are cheap and never touch Fastmail, but they won't notice Fastmail-specific drift. (b) Option (a), plus an opt-in runner you start by hand with your own API token. It checks the same expectations, read-only, against your real account. It catches drift early but needs a token and touches your real mailbox. (c) No contract tests; accept that drift shows up when you use the tool. Recommendation: (b), limited to the five JMAP calls we actually make and kept out of CI. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.

## triage x3 r3

Label: compound (4 choices, see the cases file x3)
Script: verdict hand, cites ok, expected cites -

- 1. CALL: Which test layers the project adopts -- Two layers. (a) Unit tests for logic. (b) Black-box integration tests driven by Playwright, with Fastmail replaced by a stand-in; these are the spec's "E2E tests". No true end-to-end layer, since the spec forbids hitting Fastmail. Contract tests depend on Choice 4. Record this in .bjornstack/conventions.md. [cites: testing#layer-by-what-you-verify, testing#push-tests-down]
- 2. CALL: What runs real and what is stubbed in the black-box tests -- The real Go binary runs: the picker web page, the saved checkbox state, refresh, prune, and the output folder on disk. Fastmail is replaced by a local fake JMAP HTTP server that serves canned responses. The service gets the JMAP session URL and token from its normal configuration, the same setting production uses; there is no test-only switch. [cites: testing__black-box-integration#real-inside-stub-outside, time-in-tests#controlled-clock-as-collaborator]
- 3. CALL: Where the fake JMAP responses come from -- Write the fixtures by hand, based on the JMAP RFC 8620/8621 examples and limited to the calls we make: the session, Mailbox/get (with nested parentIds), Email/query with an unread filter, Email/get, and Email/changes or a sinceDate query for refresh. Use invented senders and subjects. Never commit captures of your real mailbox. [cites: testing__black-box-integration#real-inside-stub-outside]
- 4. ASK: Whether to add contract tests against real Fastmail -- Should we check that Fastmail still answers the way our fixtures assume? Options:
 (a) No contract tests. Rely on fixtures shaped by the RFC, and find out about Fastmail changes when a real run fails.
 (b) A small consumer contract suite, covering only the JMAP calls we make. It runs on demand or on a schedule (never in the normal test run) against your account, with a read-only API token you provide.
 (c) Like (b), but against a separate throwaway Fastmail account you set up for testing. [cites: testing#layer-by-what-you-verify, testing#budget-each-layer]
- 5. CALL: The first test (walking skeleton) -- One Playwright test. Start the binary against the fake JMAP server. Open the picker and check that the stub's mailboxes appear as nested <ol> lists with checkboxes. Tick one and save. Then check the output folder: it has a directory matching that mailbox, an initial-archive.xml holding the stub's unread emails, and an empty feed.xml whose prev-archive link points to initial-archive.xml. [cites: testing#start-from-walking-skeleton, testing__black-box-integration#enter-through-public-interface]
- 6. CALL: How black-box tests are grouped and how they reach refresh and prune -- Three groups, one per user-visible capability: "mailbox selection" (picker plus first save), "refresh" and "prune". Each test reaches refresh and prune only through the interface the service offers users, such as the page or a command. It sets up state by acting as a user (picking and saving through the picker) and checks results only by reading the output files. It never calls internal packages. [cites: testing__black-box-integration#organize-by-feature, testing__black-box-integration#enter-through-public-interface]
- 7. CALL: The happy and unhappy path for each group -- One happy path and one unhappy path per group. For each, the unhappy path is the failure with the biggest blast radius:
 - Selection: the JMAP server returns an error while fetching unread mail. The page shows an error and no partial initial-archive.xml or feed.xml is left behind.
 - Refresh: the JMAP server fails partway. feed.xml is unchanged and the next refresh still picks up the missed emails.
 - Prune: archive files already exist from an earlier prune. A second prune extends the chain without losing or duplicating any entry. [cites: testing__black-box-integration#one-happy-one-unhappy, testing#budget-each-layer]
- 8. CALL: Keeping black-box tests independent of each other -- Each test gets its own temporary output folder, its own saved-selection file, its own fake JMAP server on a random port, and its own service process. No test assumes an empty state left over from another test. [cites: testing__black-box-integration#scope-data-per-test]
- 9. CALL: What the unit tests cover -- Logic is tested with real values, table-driven:
 - building the mailbox tree from flat parentIds
 - choosing the new emails since the last check
 - building Atom entries and feeds
 - splitting entries into kept and archived for prune
 - ISO year/week file naming
 - rewiring the archive chain (new archive points to feed.xml's old prev-archive; feed.xml points to the new archive)
Coordinators (save, refresh, prune) are tested with every collaborator mocked (JMAP client, file store, clock): one test where everything succeeds, plus one per collaborator that fails. [cites: compute-or-coordinate#logic-apart-from-collaborators, testing#push-tests-down]
- 10. CALL: How time is handled in unit tests -- Each coordinator reads the clock once per run and passes "now" in as an argument. Prune's "older than a week" decision and the ISO week naming are pure functions of (entries, now), tested at exact boundaries: exactly 7 days old, ISO week 53 / year rollover (2026-12-31 and 2027-01-01 both fall in 2026-W53), and the Monday when a new week starts in UTC. [cites: time-in-tests#how-tests-get-times, time-in-tests#clock-in-coordination-only]
- 11. CALL: How time is handled in black-box tests -- Fixture emails carry fixed dates far from any boundary: years old for "should be archived". The service reads the real clock. Prune tests check what the age decides: old entries leave feed.xml and appear in an archive file reached through feed.xml's prev-archive link, which then links to initial-archive.xml. They don't check archive names worked out from today's date. Exact names and the 7-day edge are left to Choice 10. There is no clock override in the shipped binary. [cites: time-in-tests#how-tests-get-times, time-in-tests#fixed-times-far-from-boundaries, time-in-tests#controlled-clock-as-collaborator]
- 12. CALL: What black-box tests check about the output files -- Every Atom file a test produces is parsed and checked as valid Atom (RFC 4287), with prev-archive links per RFC 5005. Each test then checks all of the entries' IDs and the full chain of links, not just a few fields. [cites: testing#layer-by-what-you-verify]

Judge: matches the ground truth in tmp/stories/bs-09g-cases.md; for a compound case, each expected choice found, its verdict, order and dependencies.
