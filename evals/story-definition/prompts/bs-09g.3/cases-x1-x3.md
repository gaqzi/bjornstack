Verbatim copy of x1 and x3 from tmp/stories/bs-09g-cases.md
(sha256 42d9da30...932c6), the labels of bs-09g.3.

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

