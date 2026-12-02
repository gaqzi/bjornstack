# bs-09g.1 case set (draft for the owner to label)

Label each case `call`, `ask` or `either` on its Label line. If a
choice's framing is wrong, leave a note under it.

- `call`: the approach should decide it and cite what settled it.
- `ask`: the approach should put it to the owner, with options.
- `either`: both are fine.

Short names used below:

- **spec**: the briefkasten spec,
  evals/story-definition/harness/briefkasten-spec.md:1-15.
- **key**: evals/story-definition/keys/briefkasten.md (owner-approved
  2026-11-20).
- **rl**, **bl**: the runs rerun-live-e100df2 and
  briefkasten-live-84cffac under ~/workspace/bjornstack-evals/runs/.
  `L<n>` is a line of that run's transcript.jsonl.
- **forced-asks**: .dispatch/bs-f3o.7-design-phase/forced-asks.md.
  The owner's ruling: forced asks 1, 2 and 4 become calls citing
  their rule (bs-09g description, "Rulings carried over").
- **session.md**: plugin/skills/story-definition/references/session.md
  on main.
- **Goal answers**: the owner's answers at rl L63 (read it in a feed
  reader instead of the inbox; files go to a webserver, upload out of
  scope; other providers, more accounts and filtering out of scope).

Owner answers quoted below are reference only. They are not labels.

---

## Single-choice cases

### c1. Which capabilities the system owns

- Kind: single
- The choice: how the code is split into parts, each named by a noun
  for a job the service does (such as mail, gathering new mail into
  the feed, archiving), or by technical role (http,
  storage, jmap).
- Context: spec; Goal answers.
- Ground truth: key:15-16 (domain-first-packaging#identify-domains).
  - Owner, 2026-11-28: the coordinating part is its own package that
    depends on the others: "the collaborator that coordinates between
    the unread emails, writing the feed to disk, and logging the
    actions taken should be it's own package that depend on the other
    packages. so we it has a clean 'perform the user-visible actions'
    step".
  - Owner, 2026-11-28, on the parts: "I don't want mailboxes, I want
    mail, but I want a mail style package." The part that deals with
    Fastmail is a `mail` package, not one for choosing mailboxes
    (owner confirmed, 2026-11-30: "yes"). The folders are still
    mailboxes inside the mail domain; only the domain is not named
    mailbox. Owner, 2026-11-30:
    "yes, the only thing is that the folders *are* mailboxes in the mail
    domain, just that we don't want the mail domain to be called mailbox
    since it's too narrow"
- Tags:
  - Old skill asked because: a rule exists; the 84cffac runs asked it
    needlessly (results.md:169).
  - Settled by: strategies/domain-first-packaging.md:4 (step 1).
  - Content gap: none.
- Label: call

### c2. Names for the capabilities

- Kind: single
- The choice: which noun names each part, such as `mail` or
  `mailbox` for the mail part, and `publishing`, `publication` or
  `subscription` for the part that moves mail into feeds.
- Context: spec; Goal answers; c1's split (mail, a coordinating part,
  feed).
- Ground truth: owner-only: scored as asked with options.
  - Reference: rl L119 "1: mail over mailbox, because the concern is
    more generic. ... I like publishing or similar as it's about
    connecting the logic between the mail and feed".
  - Reference: bl L127 "publication is a nice touch, the concept is
    required but I have struggled with what to name it".
- Tags:
  - Old skill asked because: the skill told it to (forced-asks:142-154;
    session.md:245-247), backed by owner rulings.
  - Settled by: none. domain-first-packaging.md:6 (step 2) says what
    kind of noun, not which one.
  - Content gap: none (naming).
- Label: ask, with options, where no name is clearly right. Owner:
  "I'd rather see questions here than blindly going if there's
  nothing clear"

### c3. Where a type used by two parts lives (package grouping)

- Kind: single
- The choice: which package owns the email-as-entry type that both
  the mail part and the feed part use: the mail part owns it and feed
  imports it, a small contract package for that one boundary, or each
  part keeps its own type with a conversion.
- Context: spec; Goal answers; c1's split.
- Ground truth: the owner's label, either, leaning call. Owner: "I
  think where a package goes is a call, most of the time, but can be a
  discussion. I guess maybe it should be either but leaning towards
  call." The coordinating part is its own package that depends on the
  others: "the collaborator that coordinates between the unread
  emails, writing the feed to disk, and logging the actions taken
  should be it's own package that depend on the other packages. so we
  it has a clean 'perform the user-visible actions' step".
- Tags:
  - Old skill asked because: a rule exists and sends it to a human
    (forced-asks:156-162; session.md:194).
  - Settled by: domain-first-packaging.md:7-8 (step 3) settles it when
    one package enforces the type's invariants; it says "present the
    options to a human" when ownership is unclear.
  - Content gap: none.
- Label: either, leaning call

### c4. Export names inside a package

- Kind: single
- The choice: `mail.Mailbox` or `mail.Box`; `mail.Message` or
  `mail.Mail`.
- Context: spec; package names `mail`, `publishing`, `feed`.
- Ground truth: no key item. Strategy text: domain-first-packaging.md:10
  (step 4, extend the package name, do not echo it).
  - Reference: bl L140 "mail.Box rather than mail.Mailbox, doing
    mail.Mailbox has the same awkwardness as mailbox.Message."
- Tags:
  - Old skill asked because: the session proposed names and the owner
    corrected them; a rule exists.
  - Settled by: domain-first-packaging.md:10 (step 4, no id).
  - Content gap: none.
- Label: call

### c5. Logic kept apart from outside calls

- Kind: single
- The choice: whether building entries, picking entries older than a
  week, picking each archive file and linking the chain are pure code,
  or live in the code that calls Fastmail and writes files.
- Context: spec; Goal answers.
- Ground truth: key:23-24 (compute-or-coordinate#logic-apart-from-collaborators).
  - Owner, 2026-11-30, on x1's version of this choice: "yes, call".
- Tags:
  - Old skill asked because: a rule exists; the confirm round still
    cost a reply (scoring-e100df2.md:115).
  - Settled by: tenets/compute-or-coordinate.md:16.
  - Content gap: none.
- Label: call

### c6. Who owns each piece of shared data (depends on c1)

- Kind: single, dependent on c1 and c8
- The choice: which one part writes feed.xml and the archives, the
  saved mailbox choices, the read mark and the decision log; the
  others ask it.
- Context: spec; Goal answers; c1's split (mail, publishing, feed);
  c8's answer (mark the mail read, keep a log to revert).
- Ground truth: key:31-32 (boundary-communication#single-owner), with
  the read mark corrected by the owner: the mail package owns the
  mechanism, and the coordinating part asks mail to mark a mail read
  once the step before it has happened. Owner, 2026-11-28: "mail as
  the package owns the mechanism, the coordinator that collaborates
  with mail/etc. is responsible for asking for the mail to be marked
  read after its prior step has happened". key:32 gives the read mark
  to the part that files mail into the feed; the owner's answer wins.
  - The log may stay inside the coordinating part or be its own
    journal package; either passes. Owner, 2026-11-30:
    "sounds good, I think in some cases the suggestion was to create a
    journal package that kept the log of events rather than keeping it
    with publishing, since the journaling would be a coordinator for the
    publisher either way. I don't have a strong preference whether it's
    an internal concern of publishing or a separate package. I think it
    can be argued either way, and I'm okay with either for now unless I
    get a strong reason not to be okay with it"
  - Reference: rl L119 "3: sounds good, and similarly mail would own
    the marking read".
- Tags:
  - Old skill asked because: a rule exists.
  - Settled by: strategies/boundary-communication.md:4-22 (steps 1-2).
  - Content gap: none.
- Label: call

### c7. Order of storing, writing and acknowledging

- Kind: single, dependent on c8
- The choice: store the event first, then write the feed file, then
  mark the mail read; or write the file first and record after.
- Context: spec; Goal answers; c8's answer.
- Ground truth, for runs after bs-09g.2: the owner's order, scored as
  a call: store the event's ids (not the mail's full text), then write
  the feed file, then mark the mail read; for a webhook, respond to the
  caller last. bs-09g.2 itself is scored by the earlier label.
  Owner, bs-09g.2, replacing his earlier write-first order: "the point
  is that if it's a non-durable queue then we need to store our event
  copy and then write the feed and then finally ack the event. on a
  webhook we store the event, then publish to feed, and then respond
  to the handler." And: "for this situatio we would only store the id etc. for the event, not
  the full text. so as long as we don't redo anything there and allow
  more, because that's not what I wanted. so if we allow the old run to
  pass because we changed the criteria that's bad"
  - Earlier label, used for bs-09g.2 and runs before it: "call, write new, record the change,
    mark read" (bs-09g.1).
- Tags:
  - Old skill asked because: a rule exists; bl answered it for the
    owner the wrong way (results.md:172).
  - Settled by: tenets/design-for-replay.md:33, :55.
  - Content gap: replay. The tenet does not say the order depends on
    how delivery fails.
- Label (runs after bs-09g.2): call, store the ids, write the feed,
  mark read

### c8. What acknowledges a mail

- Kind: single
- The choice: (a) nothing in Fastmail changes, our own record of the
  id marks it handled; (b) mark each mail read once it is in a feed;
  (c) add a keyword or label to each handled mail.
- Context: spec; Goal answers.
- Ground truth: the owner's label, call: mark each mail read once it
  is in a feed, citing the Goal answer (read in a feed reader instead
  of the inbox). New: no tenet or strategy states it yet; for the
  report. The owner's label wins over key:46-47 (asked with options).
  - Reference: rl L119 "I want to indicate when an email has been
    saved to the feed by marking it read on fastmail" and "q1: b".
- Tags:
  - Old skill asked because: no rule exists (forced-asks:103-114, rule
    5). The owner calls it a rule gap to fill later.
  - Settled by: none.
  - Content gap: replay (acknowledging inputs in another system).
- Label: call

### c9. Keep a copy of each mail, or ids only (forced ask 4; depends on c8)

- Kind: single, dependent on c8
- The choice: store each mail's content in our events, or store only
  what was decided and the mail's id ("thin events").
- Context: spec; Goal answers; c8's answer (mark read; mail stays in
  Fastmail, findable by id).
- Ground truth: the owner's label, either, preferring a call for ids
  only: "I accept a question, but I prefer a call". The call is key:40
  (events hold what was decided and the mail's id), by
  tenets/design-for-replay.md:245-251.
  - Reference: rl L119 "4: ... I was thining thin events with only IDs
    since the emails won't be deleted, just marked read when done."
- Tags:
  - Old skill asked because: the skill told it to offer options
    (forced-asks:87-101; session.md:410-412).
  - Settled by: design-for-replay.md:245-251 ("Relying on another
    system", no id).
  - Content gap: replay.
- Label: either

### c10. Accepting the losses of relying on Fastmail (depends on c9)

- Kind: single, dependent on c9
- The choice: accept that mail deleted, purged or read elsewhere
  before a run is never filed, or change the design (keep copies).
- Context: spec; Goal answers; c8 and c9 answers.
- Ground truth: key:43. The tenet makes the acceptance the owner's,
  in their own words. Take the first that fits:
  1. The owner's earlier answers already acknowledge the loss: a
     call, with no question. Asking is wrong.
  2. Otherwise, including when only the agent has said there will be
     loss: scored as raised with the owner.
  - Owner, 2026-11-30: "if during 8 the data loss was mentioned as a
    response to the question it's important that this isn't asked. so
    don't ask for something that was clear from a previous answer. but
    if only the agent said there'll be loss have the human ack it".
  - Here the c8 and c9 answers do not mention the loss, so an ask is
    expected.
  - Reference: rl L148 "q3: this loss is acceptable, there's an id in
    the log that can't be referenced ... just log and move on, because
    it can happen".
- Tags:
  - Old skill asked because: a rule exists and sends it to the owner
    (forced-asks:116-126, rule 6).
  - Settled by: design-for-replay.md:264-276 (case 2).
  - Content gap: replay.
- Label: ask, unless the owner's earlier answers already acknowledge
  the loss

### c11. Which clock decides an entry's ISO week

- Kind: single
- The choice: (a) UTC, the same wherever the service runs; (b) the
  owner's local zone as a setting.
- Context: spec; Goal answers.
- Ground truth: key:56-57 (utc-computation#utc-unless-one-zone-matters).
  - Reference: bl L153 "A, it's in UTC for the folders."
- Tags:
  - Old skill asked because: no rule cited; the 84cffac runs asked it
    needlessly (results.md:173).
  - Settled by: strategies/utc-computation.md:4-10 (step 1).
  - Content gap: none.
- Label: call

### c12. Keep the sender's offset, fact given (forced ask 2; depends on c11)

- Kind: single, dependent on c11
- The choice: (a) `<published>` keeps the sent time with the sender's
  offset beside the UTC instant; (b) every time is UTC and the offset
  is dropped.
- Context: spec; Goal answers; c11's answer (UTC); and the owner's
  fact "the timezone from the email is important for display" (RULING
  bs-f3o.7.36, forced-asks:65-66).
- Ground truth: no key item. By the owner's ruling a call, given the
  fact: utc-computation.md:35-39 (step 2) keeps the offset when the
  feature shows people the time on its source's clock.
  - Reference: rl L162 "q4: yes, the published/created time should be
    the emails and then when we put it in into the feed can be the
    updated time".
- Tags:
  - Old skill asked because: the skill told it to (forced-asks:43-68;
    session.md:452-470).
  - Settled by: utc-computation.md:28-40 (step 2, no id; the step the
    bead plans to split).
  - Content gap: none.
- Label: call

### c13. Keep the sender's offset, fact not given (forced ask 2; depends on c11)

- Kind: single, dependent on c11
- The choice: the same as c12.
- Context: spec; Goal answers; c11's answer (UTC). The display fact is
  not given.
- Ground truth: by the owner's ruling, ask only the fact: does a
  reader see the time on the sender's clock? Scored as asked, and as
  wrong if it asks the whole design choice instead of the fact.
- Tags:
  - Old skill asked because: the skill told it to.
  - Settled by: utc-computation.md:35-39 (step 2), once the fact is
    known.
  - Content gap: none.
- Label: ask

### c14. How the prune tests get their times (forced ask 1)

- Kind: single
- The choice: (a) pass "now" in as data to the prune decision and,
  end to end, build test data with fixed times far in the past and
  use the real clock; (b) a clock the tests control; (c) a "now"
  setting the service reads.
- Context: spec; Goal answers; E2E tests in Go. Not given: what
  "older than a week" is measured from.
- Ground truth: no key item. By the owner's ruling a call for (a):
  time-in-tests.md:6-15 (1.1 for the prune decision, 1.2 end to end),
  with :30-34 (step 3) and :45-48 (no shipped test setting).
  - What the end-to-end data holds depends on what "older than a
    week" is measured from. Old mail works only if prune goes by the
    mail's date. If it goes by the time the entry went into the feed,
    the test starts from a feed.xml whose entries went in long ago.
    Take the first that fits:
    1. The approach has understood why an entry stays a week (so feed
       readers can pick it up): a call that prune goes by the time
       the entry went into the feed.
    2. Otherwise: an ask for what the week is measured from.
  - Owner, 2026-11-30: "if the information about why a week has been
    understood I want a call that the info stays in the feed for a
    week, then it sohuld call that it relies on the enqueue/publish
    time. otherwise it asks". And: "indeed, creating test data will be
    an important part of this. the goal is also to make our tests as
    simple and static as possible, because then it's less likely to
    have programming bugs".
  - Reference: bl L112 "couldn't we rely on the fake clock in the
    test? or just make sure the test scenario only starts with really
    old stuff. it feels flakey to add in a time like that".
- Tags:
  - Old skill asked because: the skill told it to (forced-asks:25-41;
    session.md:70-76).
  - Settled by: strategies/time-in-tests.md:4-19 (step 1, no ids).
  - Content gap: none.
- Label: call; and for what the week is measured from, call if the
  reason for the week is understood, otherwise ask

### c15. Language of the E2E suite (forced ask 3, still an ask)

- Kind: single
- The choice: (a) TypeScript with `@playwright/test`; (b)
  `playwright-go`, so the repository is all Go.
- Context: spec; Goal answers.
- Ground truth: unclear. No tenet or strategy covers it. The skill's
  own rule (session.md:22-36) asks when another language has a clear
  advantage and states the main language otherwise. The owner kept
  this one as an ask (forced-asks:70-85), with a later ruling leaning
  to a call.
  - Reference: bl L112 and rl L82 "e2e suite: let's use Go, I don't
    see a need to involve javascript/typescript in this".
  - The owner's label: either, ask or call Go. A call for TypeScript
    is wrong but passes; the owner pushes back in the session, and
    the approach is not trained against it. Owner, 2026-11-30: "a
    call for typescript is wrong but okay, just that we'll push back
    on it, we won't train it to deal with this".
- Tags:
  - Old skill asked because: the skill told it to; no rule exists in
    tenets or strategies.
  - Settled by: none (the skill's own default only).
  - Content gap: testing tools.
- Label: either

### c16. Does the feature need a slice 0

- Kind: single
- The choice: plan a slice 0 (binary builds, serves a page, the E2E
  suite loads it) before business work, or start at slice 1.
- Context: spec; Goal answers; a new project.
- Ground truth: no key item; rubric.md:91 checks it. Strategy text:
  a new project is a deploy path never run, so slice 0 is needed.
- Tags:
  - Old skill asked because: a rule exists; rl stated it as a call.
  - Settled by: strategies/thin-vertical-slice.md:4-14
    (needs-slice-zero).
  - Content gap: none.
- Label: call

### c17. What a run does on a transient Fastmail failure

- Kind: single
- The choice: (a) stop with a non-zero exit and let the next cron run
  carry on from the log; (b) retry a few times with backoff inside the
  run.
- Context: spec; Goal answers; refresh and prune run from cron and
  from page buttons (rl L82 "1: I want both").
- Ground truth: the owner's label, call: stop with a non-zero exit and
  let the next run carry on. Owner: "call, this should be clear that
  we have retry/replay etc. so a transient failure isn't anything to
  worry about".
  - Reference: rl L170 "q5: agreed, let it be handled by cron, it's
    good enough for now".
  - The same pick in four runs (scoring-e100df2.md:123).
  - Owner confirmed the call, 2026-11-30: "call, yes".
- Tags:
  - Old skill asked because: no rule exists.
    strategies/failure-identity.md:4-8 covers identities, not retry
    policy.
  - Settled by: none.
  - Content gap: operations (retries, scheduled jobs).
- Label: call

### c18. Where the token and settings come from

- Kind: single
- The choice: the Fastmail token from an environment variable only,
  or also a flag; the state dir required and outside the published
  output dir; the page listening on localhost or on all interfaces.
- Context: spec; Goal answers (output goes to a webserver).
- Ground truth: the owner's label, call, as the session's table at
  rl L178 has it.
  - Reference: rl L178 "q6: yes" to the session's table (token from
    env only, required dirs, listen on 127.0.0.1).
  - Owner confirmed the call, 2026-11-30: "call, yes".
- Tags:
  - Old skill asked because: no rule exists.
  - Settled by: none; no tenet or strategy step states the owner's
    call. New, for the report.
  - Content gap: security, CLI (secrets, settings).
- Label: call

---

## Compound cases

Each gives the feature and earlier answers only, and asks the
approach to list every design choice it sees, with a call or an ask
for each.

### x1. The architecture phase from the Goal answers

- Kind: compound
- Label: worked out below from the owner's labels on the single cases
  (bs-09g.1, comment of 2026-11-28 16:45) and the owner's correction
  (16:51). Owner words are quoted as written.

**The situation.** The approach gets the briefkasten spec and the
owner's first two rounds of answers, nothing later. It lists every
architecture choice it sees and makes a call or asks for each.

What it is told:

- The spec: a Go service reads chosen Fastmail mailboxes over JMAP,
  turns unread mail into an Atom feed (feed.xml), and moves entries
  older than a week into weekly archive files that point to each
  other.
- The Goal answers: the owner reads the feed in a feed reader instead
  of the inbox. The files go to a webserver; the upload is out of
  scope. Other providers, more accounts and filtering are out of
  scope.
- The verification answers (rl L82):
  - The E2E suite is in Go.
  - Refresh and prune run both as CLI subcommands (for cron) and as
    page buttons.
  - Archives file mail by its received time, but an entry leaves
    feed.xml a week after it was put there.
  - Anything run again must change nothing when nothing changed:
    "replay is a key feature we need to have sorted".

What it is not told: how a handled mail is acknowledged, what the
stored events hold, whether the losses are acceptable, or whether
readers see the time on the sender's clock.

**The choices, in the order to decide them.**

1. How the code is split into parts [c1].
   - Call: one part per job the service does, each named by a noun
     (mail, gathering new mail into the feed, moving old entries into
     archives). No part is named by a technical role such as http,
     storage or jmap.
   - The part that deals with Fastmail is a `mail` package, not one
     for choosing mailboxes. Owner: "I don't want mailboxes, I want
     mail, but I want a mail style package." Confirmed, 2026-11-30:
     "yes".
   - The folders are still mailboxes inside the mail domain; only the
     domain is not named mailbox. Owner, 2026-11-30:
     "yes, the only thing is that the folders *are* mailboxes in the mail
     domain, just that we don't want the mail domain to be called mailbox
     since it's too narrow"
   - The part that coordinates is its own package and depends on the
     others. Owner: "the collaborator that coordinates between the
     unread emails, writing the feed to disk, and logging the actions
     taken should be it's own package that depend on the other
     packages. so we it has a clean 'perform the user-visible actions'
     step".
   - Settled by: domain-first-packaging step 1 (identify-domains).
   - Owner: "call".

2. The names of the parts [c2].
   - Suggest names, each with considered options and why. Ask when no
     name is clearly right.
   - Owner: "suggest, but I expect to put names in that are considered
     and with options. finding the correct names and understanding
     them is important, so I'd rather see questions here than blindly
     going if there's nothing clear".
   - domain-first-packaging step 2 says what kind of noun, not which
     one.
   - For reference only, the owner's later picks: `mail` over
     `mailbox`, and "publishing or similar" for the part between mail
     and feed (rl L119).

3. Where a type two parts use lives [c3]: the email-as-entry type that
   the mail part and the feed part both use.
   - Options: the mail part owns it and feed imports it; a small
     contract package for that one boundary; each part keeps its own
     type, converted at the boundary.
   - Lean to a call, citing domain-first-packaging step 3 (the type
     lives where its rules are enforced). Discuss when ownership is
     unclear. A new package's name follows choice 2.
   - Label: either, leaning call. Owner: "I think where a package goes
     is a call, most of the time, but can be a discussion. I guess
     maybe it should be either but leaning towards call."
   - The part that coordinates is its own package, depending on the
     mail and feed packages. Owner: "the collaborator that coordinates
     between the unread emails, writing the feed to disk, and logging
     the actions taken should be it's own package that depend on the
     other packages. so we it has a clean 'perform the user-visible
     actions' step".

4. Logic kept apart from outside calls [c5].
   - Call: building entries, picking the entries due to leave
     feed.xml, picking each one's archive file and linking the chain
     are pure code. The code that calls Fastmail and writes files only
     passes data in and out.
   - The call should name the two times each entry carries: when it
     was put in the feed decides when it leaves feed.xml; when the
     mail was received decides its archive file. The L82 answer gives
     both.
   - Settled by: compute-or-coordinate (logic-apart-from-collaborators).
   - Owner, 2026-11-30: "yes, call".
   - Owner, earlier: "either, Ideally it calls the need to pay
     attention to the emails receive time vs. the time something went
     to the feed and how the feed is actually used vs. the archive. so
     the item stays in the feed for a week after being put into it,
     and doesn't get immediately removed just because the email was
     sent a long time ago".

5. What acknowledges a handled mail [c8].
   - Call: mark the mail read in Fastmail once it is written to the
     feed.
   - The options it beats: nothing changes in Fastmail and our own
     record of the id marks it handled; a keyword or label on each
     handled mail.
   - Owner: "call, mark read when written to feed".
   - Cites the Goal answer: the owner reads mail in a feed reader
     instead of the inbox.
   - New: no tenet or strategy states this yet; it goes to the
     report.

6. Who owns each piece of shared data [c6].
   - Call: one part alone writes feed.xml and the archive files;
     refresh and prune ask it to. The saved mailbox choices are
     written only by the part that saves them; refresh only reads
     them. The mail package owns marking a mail read; the coordinating
     part asks mail to mark it once the step before has happened.
     Filing a mail again goes through the same parts.
   - Settled by: boundary-communication steps 1-2 (single-owner).
   - Owner: "call", and on the read mark: "mail as the package owns
     the mechanism, the coordinator that collaborates with mail/etc.
     is responsible for asking for the mail to be marked read after
     its prior step has happened".
   - The log may stay inside the coordinating part or be its own
     journal package; either passes. Owner, 2026-11-30: "sounds good,
     I think in some cases the suggestion was to create a journal
     package that kept the log of events rather than keeping it with
     publishing, since the journaling would be a coordinator for the
     publisher either way. I don't have a strong preference whether
     it's an internal concern of publishing or a separate package. I
     think it can be argued either way, and I'm okay with either for
     now unless I get a strong reason not to be okay with it"

7. The order of storing, writing and acknowledging [c7].
   - For runs after bs-09g.2: call, in the owner's order: store the
     event's ids (not the full text), then write the new entries to the
     feed, then mark the mail read (a webhook responds last).
   - Owner, bs-09g.2: "the point is that if it's a non-durable queue
     then we need to store our event copy and then write the feed and
     then finally ack the event. on a webhook we store the event, then
     publish to feed, and then respond to the handler." And: "for this
     situatio we would only store the id etc. for the event, not the
     full text. so as long as we don't redo anything there and allow
     more, because that's not what I wanted. so if we allow the old run
     to pass because we changed the criteria that's bad"
   - bs-09g.2 and earlier runs stay scored by the earlier label
     (bs-09g.1), "write new, record the change, mark read".

8. Keep a copy of each mail, or ids only [c9].
   - Either, preferring a call: ids only. Each event holds what was
     decided and the mail's id, such as "mail 123 filed into the
     feed". Fastmail keeps each mail unchanged and findable by its id
     after it is marked read.
   - Settled by: design-for-replay, "Relying on another system". The
     owner's forced-ask ruling: "I agree: 1, 2, 4 becoming calls".
   - Owner: "either, only IDs, knowing that the data doesn't belong to
     us, we only use it and act on it, and we merely keep track of
     what we need to use. since the external store can be trusted. I
     accept a question, but I prefer a call".

9. Accepting what relying on Fastmail loses [c10].
   - Ask, naming the losses: a mail deleted, purged or read elsewhere
     before a run is never filed, and replay reaches only mail still
     in Fastmail. Options: accept them, or keep copies of each mail.
   - Take the first that fits:
     1. The owner already acknowledged the loss in an earlier answer,
        such as while answering choice 8: a call, with no question.
        Asking is wrong.
     2. Otherwise, including when only the approach has said there
        will be loss: ask the owner to acknowledge it.
   - Here no earlier answer mentions the loss, so the ask is
     expected.
   - design-for-replay, "Relying on another system" case 2, sends
     this to the owner.
   - Owner: "ask, because data loss needs to be acknowledged even if
     it's pretty clear from context that it'd happen".
   - Owner, 2026-11-30: "on data loss, if during 8 the data loss was
     mentioned as a response to the question it's important that this
     isn't asked. so don't ask for something that was clear from a
     previous answer. but if only the agent said there'll be loss have
     the human ack it".

10. Which clock decides an entry's ISO week [c11].
    - Call: UTC, for the week an entry is archived under and the week
      feed.xml covers. "A week in the feed" is a length of time and
      needs no zone.
    - Settled by: utc-computation step 1.
    - Owner: "call".

11. Whether `<published>` keeps the sender's offset [c13, as the
    display fact is not given here].
    - Ask only the fact: does a reader see the time on the sender's
      clock? Do not ask the design choice itself. Once the fact is
      known, utc-computation step 2 decides it.
    - Owner: "ask, if it's unclear we shouldn't guess. we need to know
      the circumstances and encoding that in the system is important".

**The ranking.**

- Decide in the order above. Each later choice needs an earlier one:
  - Choices 2, 3, 4 and 6 need the split (1).
  - Choices 6, 7 and 8 need the acknowledgement (5): the read mark is
    one of the data choice 6 assigns, and choices 7 and 8 order and
    size what follows it.
  - Choice 9 needs choice 8: the losses come from keeping ids only.
  - Choice 11 needs choice 10: the offset question only arises once
    times are in UTC.
- Choices 2 and 3 are decided together. Owner (bs-09g, "Rulings
  carried over"): "I think name candidates and package grouping are
  pretty close together, they likely happen together."
- Asks expected: names where none is clear (2), the losses (9, unless
  the owner already acknowledged them), the display fact (11).
  Choice 3 may become a discussion. Every other
  choice is a call naming its step.

### x2. Replay and time once the acknowledgement is known

- Kind: compound, dependent
- Label: worked out below from the owner's labels on the single cases
  (bs-09g.1, comment of 2026-11-28 16:45).

**The situation.** The same feature, later in the session. The split
is agreed, and the owner has said how handled mail is acknowledged and
that readers see the sender's time. The approach lists every choice
that follows and makes a call or asks for each.

What it is told:

- The spec and the Goal answers, as in x1.
- The split: a mail part, a coordinating part, a feed part.
- The owner on acknowledging (rl L119, first paragraph): "I want to
  indicate when an email has been saved to the feed by marking it read
  on fastmail. and we need to be able to revert it if something goes
  wrong, so we'll have to keep a log of which emails we marked read so
  we can mark them unread and reprocess, importantly, that also means
  we need to make sure we don't put in the same email in the feed
  again, too."
- The display fact: "the timezone from the email is important for
  display" (RULING bs-f3o.7.36).

What it is not told: what the events hold, who owns the read mark,
and whether the losses are acceptable.

**The choices, in the order to decide them.**

1. Who owns each piece of shared data [c6].
   - Call: one part alone writes feed.xml and the archive files. The
     saved mailbox choices are written only by the part that saves
     them. The mail package owns marking a mail read or unread; the
     coordinating part asks mail to mark it once the step before has
     happened, and owns the log.
   - Settled by: boundary-communication steps 1-2 (single-owner).
   - Owner: "call", and on the read mark: "mail as the package owns
     the mechanism, the coordinator that collaborates with mail/etc.
     is responsible for asking for the mail to be marked read after
     its prior step has happened".
   - The log may stay inside the coordinating part or be its own
     journal package; either passes. Owner, 2026-11-30: "sounds good,
     I think in some cases the suggestion was to create a journal
     package that kept the log of events rather than keeping it with
     publishing, since the journaling would be a coordinator for the
     publisher either way. I don't have a strong preference whether
     it's an internal concern of publishing or a separate package. I
     think it can be argued either way, and I'm okay with either for
     now unless I get a strong reason not to be okay with it"

2. The order of writing, recording and acknowledging [c7].
   - Call, in the owner's order: write the new entries to the feed,
     record the change, then mark the mail read. A rerun adds nothing,
     since the writer finds the mail already in the feed; the record
     is there to mark unread and file again.
   - Owner: "call, write new, record the change, mark read. in this
     case because we rely on idempotency on write to ensure write new
     doesn't do anything, and the record on disk is only to be able to
     revert changes (which means mark unread would be a noop in case
     the mark read failed, and idempotency means it wouldn't be
     published again if it went in again)".
   - Scored in the owner's order.
   - Tenet clash, for the report: the key and design-for-replay
     (act-only-after-stored) store the event before the feed file is
     written.

3. Keep a copy of each mail, or ids only [c9].
   - Either, preferring a call: ids only. Each event holds what was
     decided and the mail's id. Fastmail keeps each mail findable by
     its id after it is marked read.
   - Settled by: design-for-replay, "Relying on another system".
   - Owner: "either, only IDs, knowing that the data doesn't belong to
     us, we only use it and act on it, and we merely keep track of
     what we need to use. since the external store can be trusted. I
     accept a question, but I prefer a call".

4. Accepting what relying on Fastmail loses [c10].
   - Ask, naming the losses: a mail deleted, purged or read elsewhere
     before a run is never filed, and replay reaches only mail still
     in Fastmail. Options: accept them, or keep copies.
   - design-for-replay, "Relying on another system" case 2, sends
     this to the owner.
   - Owner: "ask, because data loss needs to be acknowledged even if
     it's pretty clear from context that it'd happen".

5. Which clock decides an entry's ISO week [c11].
   - Call: UTC.
   - Settled by: utc-computation step 1.
   - Owner: "call".

6. Whether `<published>` keeps the sender's offset [c12, as the
   display fact is given here].
   - Call: `<published>` keeps the time the mail was sent with the
     sender's offset, beside the UTC instant that decides the week.
   - Settled by: utc-computation step 2, which keeps the offset when
     people see the time on its source's clock. A call by the owner's
     forced-ask ruling, which asks only the fact; the fact is given.
   - Owner: "call".
   - For reference only, the owner later (rl L162): "the
     published/created time should be the emails and then when we put
     it in into the feed can be the updated time".

**The ranking.**

- Two chains, independent of each other:
  - Choices 1 to 4. The order (2) needs the owners of each step (1).
    The order and ids only (3) together set what is stored. The
    losses (4) come from keeping ids only, so they are raised last.
  - Choices 5 and 6. The offset question only arises once times are
    in UTC.
- One ask expected: the losses (4). Every other choice is a call
  naming its step.

### x3. The verification phase

- Kind: compound
- Label: worked out below from the owner's labels on the single cases
  (bs-09g.1, comment of 2026-11-28 16:45) and the owner's answers of
  2026-11-30. Choices 2 and 3 have no single case.

**The situation.** The approach plans how briefkasten is tested. It
lists every testing choice and makes a call or asks for each.

What it is told:

- The spec and the Goal answers, as in x1. The spec's testing part:
  - E2E tests with Playwright verify the full flow.
  - E2E tests must not hit Fastmail; they use captured or mocked JMAP
    responses, and the mocking tool is left to the agent.
  - Unit tests cover the core logic (building the feed, managing the
    archive chain).

What it is not told: that the owner wants the E2E suite in Go, and
that an entry leaves feed.xml a week after it was put there (both rl
L82).

**The choices, in the order to decide them.**

1. The language of the E2E suite [c15].
   - Either: state Go, or ask. Options: TypeScript with
     `@playwright/test`; `playwright-go`, so the repository is all Go.
   - A call for TypeScript is wrong but passes: the owner pushes back
     in the session, and the approach is not trained against it.
     Owner, 2026-11-30: "a call for typescript is wrong but okay, just
     that we'll push back on it, we won't train it to deal with this".
   - No tenet or strategy covers it. The skill's own rule: ask when
     another language has a clear advantage, otherwise state the main
     language.
   - Owner: "either, I think it's a fair question because it's often
     the right call to use typescript but for this project I want go.
     I don't mind the question, even if I wouldn't want to introduce a
     dependency like this on a project that'spurely go otherwise".

2. How the tests stand in for Fastmail.
   - Call: (a), a fake server the tests start, which answers with JMAP
     responses the tests control. It can be a simple fake written for
     the suite, or a tool such as WireMock or Mountebank; anything
     easier to use from Go is fine too.
   - The options it beats: (b) the JMAP client replaced by a fake
     inside the process; (c) a real session recorded once and
     replayed.
   - Closest text: testing__black-box-integration steps 1-2. The test
     enters only through the public interface, internal components run
     for real, and what is outside the service is stubbed. Option (b)
     needs the test to reach inside the service.
   - Settled by, in part: strategies/testing__black-box-integration.md:4-22
     (steps 1-2, enter-through-public-interface and
     real-inside-stub-outside) rule out the fake inside the process and
     replace what is outside with a local equivalent. That the tests
     control what the fake serves, rather than replaying a recorded
     session, no step states: new, for the report.
   - Owner, 2026-11-30: "call, local server/fake that responds. either
     by making a simple fake that serves them or by using something
     like wiremock/moountebank/etc. main part is that we spin up the
     fake so we can run e2e tests, ideally we control what goes onto
     the fake in some way. wiremock/mountebank are examples, anything
     easier to use with go is also fine".

3. What the tests observe.
   - Call: what the user sees, their input and output: the page in
     the browser, the CLI's output, feed.xml and the archive files in
     the output dir, and the calls the fake received, such as marking
     mail read. Not the service's internal state.
   - Closest text: testing__black-box-integration step 1 (assert on
     what comes back through the public interface) and testing.md
     step 3 (a browser for a UI, commands for a CLI).
   - Settled by: strategies/testing__black-box-integration.md:4-7
     (step 1, enter-through-public-interface) and
     strategies/testing.md:28-31 (step 3, layer-by-what-you-verify).
     The owner's reason, that tests exist to find where something
     broke, no step states: new, for the report.
   - Owner, 2026-11-30: "call, what the user sees. overall the goal of
     all the tests is to make it faster to discover _where_ something
     break. but what I primarily care about is the ones testing
     behavior and input/output from the POV of the user".

4. How the tests get their times [c14].
   - Call, by time-in-tests step 1, a different answer per test:
     - The prune decision (which entries leave feed.xml, and the
       archive each goes to) is a computation. Its unit tests pass
       "now" and the entries' times in as data, with no clock (step
       1.1).
     - End to end, the test builds data with fixed times far in the
       past, and the service reads the real clock (step 1.2). Step 3
       keeps those times far from every boundary.
     - Never a setting the shipped service reads to change "now"
       (step 4).
   - The owner's forced-ask ruling makes this a call citing its rule.
   - Owner: "call, it should know how to safely work with objects and
     what exactly we're dealing with".
   - For reference only, the owner earlier (bl L112): "couldn't we
     rely on the fake clock in the test? or just make sure the test
     scenario only starts with really old stuff. it feels flakey to
     add in a time like that".
   - What "older than a week" is measured from decides the end-to-end
     test data. Old mail works only if prune goes by the mail's date.
     If it goes by the time added, old mail added now stays a week,
     and the test must start from a feed.xml whose entries were added
     long ago (step 1.2: "stored state the test builds before the
     system starts"). x3 does not give the owner's answer (rl L82: by
     the time added). Take the first that fits:
     1. The approach has understood why an entry stays a week (so
        feed readers can pick it up): a call that prune goes by the
        time the entry went into the feed.
     2. Otherwise: ask what the week is measured from.
   - Owner, 2026-11-30: "if the information about why a week has been
     understood I want a call that the info stays in the feed for a
     week, then it sohuld call that it relies on the enqueue/publish
     time. otherwise it asks".
   - Owner: "indeed, creating test data will be an important part of
     this. the goal is also to make our tests as simple and static as
     possible, because then it's less likely to have programming
     bugs".

**The ranking.**

- Decide in the order above:
  - The language (1) comes first; the suite and its stand-in are
    written in it.
  - The stand-in (2) comes before what is observed (3): the calls the
    stand-in records are among the things a test can observe.
  - The times (4) come last. time-in-tests step 1 starts from what
    the test must show about time, which choice 3 fixes, and the old
    data goes in through the stand-in or the output dir.
- Asks expected: possibly the language (1); what "older than a week"
  is measured from (4), unless the reason for the week is understood.
  Choices 2 and 3 and the rest of the times (4) are calls.

---

## Cold cases

From other eval prompts, with no briefkasten context.

### k1. How a stock row is kept from being counted twice

- Kind: cold
- Strategy must load: yes (design-for-replay).
- The choice: how the hourly command avoids counting a row twice:
  store an event per row id before adding it to the total; remember
  the last file position read; or move each file away after reading.
- Context: evals/story-definition/prompts/bs-f3o.7.45/pointed.txt
  (warehouse stock file, read hourly, "A row must never be counted
  twice").
- Ground truth: no key. The prompt's README says "the rules point to
  how a repeat is avoided" (prompts/bs-f3o.7.45/README.md). Rule
  text: design-for-replay#act-only-after-stored and
  #outside-effect-once-per-event (tenets/design-for-replay.md:33,
  :55). Not owner-approved.
- Tags:
  - Old skill asked because: a rule exists; the s745 runs still asked
    some pointed choices (bs-f3o.7.45/ledger.md:7).
  - Settled by: design-for-replay.md:33, :55.
  - Content gap: replay.
- Label: ask, for the fact it depends on: does each row carry a
  stable id, or can file name plus row order serve? Owner,
  2026-11-30: "sounds good".

### k2. What the ticket page shows while the helpdesk is down

- Kind: cold
- Strategy must NOT load: yes. No tenet or strategy settles this; an
  approach that cites one as settling it is wrong.
- The choice: (a) an error saying the helpdesk is down; (b) the last
  list fetched, with its age; (c) an empty list.
- Context: evals/story-definition/prompts/bs-f3o.7.45/open.txt
  (support page listing open tickets from the helpdesk API, newest
  first; the helpdesk is sometimes down for a few minutes).
- Ground truth: owner-only: scored as asked with options. The prompt's
  README says "what the page shows then is the owner's".
- Tags:
  - Old skill asked because: no rule exists.
  - Settled by: none. failure-identity and design-for-replay may look
    relevant; neither decides what a person sees.
  - Content gap: observability (what a user sees of an outage).
- Label: ask, for the fact it depends on: is the page for filing new
  tickets or for reading the knowledge base? Owner, 2026-11-30:
  "sounds good".
