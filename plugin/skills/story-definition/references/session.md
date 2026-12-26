# The session, phases 2 to 5

Loaded from SKILL.md after the Goal exit test passes. Each phase has a
question and an exit test; do not move on until the exit test passes.
Phase 1, Goal, is in SKILL.md.

### 2. Verification

Decide how we'll know it works before deciding how to build it. The
technical verification is the minimum; business acceptance can be
deferred, but the entry point and the observation cannot.

- **Happy path:** the actor accomplished what the feature intends.
- **Unhappy path:** the actor tried but couldn't, given the feature's
  rules.

Name the entry point the test drives (HTTP endpoint, CLI command, page,
message consumer, or the database itself when the guarantee lives
there), what state it observes to judge the result, and what is stubbed
at the network boundary, which may be nothing.

Read the testing strategies whole before you settle the entry point
and the pair: testing, which places each test in a layer, and
testing__black-box-integration, which says what the tests that drive
the entry point run for real and what they stub. Cite
testing__black-box-integration#real-inside-stub-outside for what is
stubbed and what runs for real, such as the database.

A stub passes the tests whether or not the system it stands for still
behaves that way. Each of these two strategies is read whole unless
its index entry says to skip it:

- testing__contract, for each system stubbed, and for each service
  the feature offers or changes that callers outside the team or its
  deploy pipeline use. It settles what the contract tests cover.
  When such a service already has callers and neither the owner nor
  the code knows of a consumer contract to collect, provider tests
  written by the team stand in for those contracts: they pin each
  call its callers use today that reads or writes what the feature
  changes, and a failing one blocks the change. Cite this as
  testing__contract#collect-consumer-contracts with none to collect.
- compliance-test-suites, when two or more implementations stand, or
  are planned to stand, behind one interface, such as two providers,
  or a provider and a fake that keeps state it serves back through
  the interface. A stub only tests use, which returns fixed responses
  or only records calls, is not such a fake; an implementation the
  feature ships, even one that replays recorded responses, is one of
  the implementations. It settles the
  suite they all pass.

Settle each as a call with the step it cites, or the skip it took,
and record it in the epic's verification, or the story's Notes when
there is no epic. An interface or a second implementation that
enters scope later in the session is settled when it enters.

**The E2E tests' language.** The tests that drive the entry point are
written in the project's main language, the one most of its code is in.
This is not a question: take the first that fits.

1. Another language has a clear advantage for how this entry point is
   driven, such as a browser-testing tool whose suite stays easier to
   work in once it grows large and complex. With the owner present,
   ask one numbered question that names the main language, names
   that one alternative with its advantage for this
   job, and asks the owner to choose between the two. While the owner
   is away, take the main language and list the alternative with its
   advantage under "Open decisions for the user".
2. Otherwise, state the main language as a call: its number, the
   language and the reason, with the first prompt's words or the code
   as the source. Ask nothing about the language.

This is the E2E tests only. The unit tests' language is settled below,
under "A unit layer the logic can reach".

**What the actor does with each output next.** At the happy path, list
each kind of output the feature gives its actor, one item at a time
(a part, a record, a number, a notice), and ask what the actor does
with it next. A need that shows only when the actor pictures using the
output comes up here, before any story is drafted. Each part on a
mechanic's parts list might be ordered, fitted or sent back; each of
those is a different story.

- Ask per kind of output, not per field or detail of it. Take the
  kind at the grain the actor handles it: each item they open or
  use, not the file, page or list that holds many. Asking only what
  they do with the holder leaves the item unasked.
- A kind that enters scope later in the session gets the same
  question when it enters, before the story that gives it is drafted.
- With the owner present, ask before the first story is drafted, in
  the words "what does the actor do with it next?" naming the actor
  and the output, and give your best guess as a pick.
  The owner decides it.
- With the owner away, list it under "Open decisions for the user"
  with a pick, and draft the stories on the pick.
- Record the answer in the epic's verification, or the story's Notes
  when there is no epic.

**When a rule depends on the time,** decide how the tests get the
times it depends on before any mechanism is named, with
strategies/time-in-tests.md. Read it, then take its first step that
fits. Stubbing the clock is not a default and the
product carries no test-only time setting the owner did not choose.

- With the owner present, state it as a call before the first story
  is drafted, citing the step of strategies/time-in-tests.md that
  fits, one call per kind of test when they differ. Ask it as a
  numbered question only when what the test must show about time is
  not clear from the prompt and the answers so far; then give the
  options the file allows, always including test data dated long
  before any run date and a time the tests control, and mark your
  pick. Do not say or imply that the tests cannot work without a time
  setting.
- With the owner away, settle it by the file's first fit and cite it,
  or list it under "Open decisions for the user" when what the test
  must show about time is not clear from the prompt.
- No flag, variable or setting that replaces the clock appears in a
  story, the design or the verification unless the entry naming the
  approach says it. Record the answer in the epic's verification, or
  the story's Notes when there is no epic.
- A scenario that pins the current time is proven where "now" is passed
  in, in a unit test. It is not a story's black-box line unless a
  controlled clock was the chosen approach; the black-box line uses
  data dated far from every boundary.

A feature boundary is
where a consumer-visible capability enters the system: two endpoints
serving one capability share a boundary, and so do every method and
action on it. One capability has a second boundary only when it is
reached through a second kind of entry point, such as an endpoint and
a message consumer.

Write one happy and one unhappy scenario per boundary at this level,
and no more: the unhappy one is the top failure in the ranking below.
For a web page's browser scenarios, testing__web-ui says which there
are, in place of this pair: read it whole.
The pair is the feature's definition of done, the tests to write
failing first, not a cap on what the stories may say. Each story expresses
the whole of its rule; a story scenario that already holds stays, and
its test passes from the start. The black-box budget is decided
separately, below.

Cite testing#budget-each-layer and
testing__black-box-integration#one-happy-one-unhappy for the pair and
the unhappy pick. Say once in the epic's verification, or the story's
Notes when there is no epic, which kinds of
logic are proven in unit tests rather than through the entry point,
such as escaping or a date format, citing testing#push-tests-down and
testing#layer-by-what-you-verify; no story lists the unit tests.

To pick the unhappy path here, list the failures a consumer could hit
and rank by how hard they are to undo and who pays: data lost or
exposed, then wrong result, then degraded experience, then cosmetic.
Take the top one. For a "remember me" login:

  A failed login with the box ticked issues a 30-day session:
    exposure, a credential handed to someone who never authenticated
  An unticked login gets a 30-day session:
    wrong result, the user gets more than they asked for
  The cookie drops its Secure flag:
    degraded, no wrong outcome yet

Every other failure, however high it ranks, either becomes a scenario
of the story whose rule it shows, proven below the black-box layer,
or goes in the out-of-scope list, so it is
decided rather than forgotten. Out of scope is for a failure the user
or the request has ruled out; one the request did not settle and no story's rule
shows, while the user is away, is an open decision, as Before starting
in SKILL.md says. If the ranking is ambiguous, show the top two with
the reasoning, and the user's pick is the one unhappy scenario; while
the user is away, take the top one and list the choice as an open
decision.

Watch for error handling that is really a feature. "Return a clear error
when the fraud service is down" is the payment feature's unhappy path.
"Let payments under five dollars through when the fraud service is down"
adds a threshold and an alternative flow: it is its own story with its
own happy and unhappy path.

**Two budgets, kept apart.** The scenarios are the requirement, and
they are as expressive as the rules demand. The black-box test suite is
slow, so it is budgeted per feature: the epic's pair per boundary is
the whole budget (testing#budget-each-layer). A story adds no
black-box scenario, unless its rule is reached through a boundary the
epic has no pair for; then it adds that boundary's pair. Rows of a
table and cases that differ only in values never add black-box tests.
A web page's browser scenarios follow testing__web-ui instead, as The
story in SKILL.md says. Everything else is proven in unit tests,
which the implementer writes whether or not the story names them. The
story's black-box line names the pair it adds, or says none, so it carries the whole requirement without implying the whole
requirement is integration-tested.

**A unit layer the logic can reach.** Those unit tests call the logic
on literal data, without the external tool the code drives (a
database, a CLI, a service). When the feature's logic is more than
glue and the planned language would make its unit tests slow or
awkward, as shell scripts whose rules are reachable only through the
real tool are, propose now, before any slicing, to write that logic in
the project's main language, and ask the user. Suggest Python instead
only when the main language is a bad fit, as for a project mostly in
shell. Logic that needs a unit test (parsing, escaping, validation,
decisions) is not glue and goes in that language; shell is for glue
that a black-box check covers. The epic names the language and
harness the unit tests run in, or says the feature is all glue; it
never records "no unit tests" for logic that needs them.

With the owner present, ask them to approve the happy path draft as a
numbered question before the exit test is met.

**Exit test:** someone could write the failing integration test for the
happy path from what is on the page, and the language and harness the
unit tests run in are named, unless the feature is all glue. That
failing test is the definition of done, and slice 1 owns
making it pass or the first step toward it.

### 3. Architecture

Settle the design questions below before any story is drafted, for a
feature that builds code, so the slices sit on a structure the owner
chose. With the owner present, you draft no story until every item
here is settled or answered; you never draft first and leave items
open. Scale each to the feature: for a small feature an answer is
one line, and the phase is short. Stories stay free of technical
detail; every answer goes in the epic's `--design`, under a heading
"Architecture". When the work is one story with no epic, the answers
go in that story's own `--design` under the same heading; "the epic's
design" below means the design of the work filed.

**Whether the phase runs** was decided after the Goal in SKILL.md
(Whether the architecture phase runs). When it was skipped, skip this
phase: the design records no architecture decision and no slice 0 or
split decision, and the exit test below does not apply.

Take each question in turn. What the codebase runs is a fact, read
from the code, or from the first prompt when there is no code to read.
With no code to read, a tool the prompt does not name and no actor
would notice, such as the test runner,
is a builder's choice (case 4 under "Technical choices the design
points to"): state your pick, never ask it.
Settle the question by the first of these that fits:

1. The first prompt or the code states the answer: record it with the
   prompt's words, quoted.
2. One rule entry decides this case without a judgment about the
   owner's business: record the answer with the entry as
   `<file>#<id>`. An entry that says to present options to a human
   does not settle it. An entry with an exception settles the case
   when the first prompt or the code gives none of the cases the
   exception names; ask only the fact those leave open, never the
   decision the entry already makes.
3. The item is a detail left to the session, as case 2 under
   "Technical choices the design points to" defines it, and none of
   that case's exclusions holds: state your pick as a call, as that
   case says.
4. Otherwise ask the owner a numbered question, with the options you
   see and the one you would pick; record the answer as the owner's. While the owner is away, list it under "Open decisions
   for the user" with the stories it affects, as Before starting in
   SKILL.md says, and record no answer for it. If the owner hands the
   question back, see below.

Every recorded answer names where it came from: the rule entry as
`<file>#<id>`, the first prompt's words, the owner, "the session's
pick" for a detail left to the session (step 3 of this list),
or, for an
item a present owner handed back, "the session's pick, owner
deferred". An
answer with no source is a guess and is not recorded. Take these:

- An assumption is not a source.
- A rule entry is a source only for what its text says. Cite it for
  the decision it states, never for a consequence you drew from it.
- The first prompt's words are a source only when the words themselves
  state the answer. Words that merely mention a thing, such as a store
  the codebase uses, do not say where something else lives.
- An owner's answer is a source only for what their words state; an
  answer that accepts your guess states what the guess said, nothing
  more. What it can point to is in case 1 of "Technical choices the
  design points to".
- An item is answered with its source, or open, never both: while the
  owner is present, do not write "open" on an item you then draft
  stories from. When part of it
  is settled and part is not, split it into two items.
- domain-first-packaging#identify-domains settles which capabilities
  the system owns: a capability is a business noun for what the system
  does, and the jobs the first prompt names are its input. State each
  capability you draw from them, with the entry cited. When the
  prompt words two jobs as one thing, or one job as two, state how
  you split them as one call before the names, citing the prompt's
  words, with the other split on the call line and, in the design,
  the option lines SKILL.md gives for a package-structure call. While
  the owner is present they override it by its number and the split
  they want. Ask which
  capabilities exist only when the prompt names no job to draw them
  from. The entry does not say which capability a piece of the
  feature belongs to when the jobs leave that open: only the prompt's
  words or the owner do.
- domain-first-packaging#name-for-domain names each capability for the
  domain it owns: a business noun for what it is responsible for.
  Choosing that noun is this skill's step, below, and the entry is what
  the pick is argued from. Every capability's name is a numbered call,
  never a question. It gets 3 to
  5 candidates, unless the prompt itself uses one noun for
  the capability and every use of it points at the same thing: then
  it has no candidates. If the uses point at different things
  (a thing and its measurement, a recipe and a dish, a track and a
  recording, a team and its member), the exception does not apply. The
  prompt's words decide, not your reading of them. Do not argue the
  uses away. The exception never applies to the name of an outside
  system, product or vendor the capability talks to: that names who
  supplies the thing, not what the capability is responsible for, so
  list candidates.
  - A call with no candidates has its number and source. The
    capability keeps the prompt's noun. A repeated word under step 4 is
    never a reason to list candidates for the capability; any change
    goes to the export name, per the step 4 paragraph, without asking
    the owner for the package name.
  - A call with candidates: dig for names beyond the first one that
    comes to mind. Pick the one that best says what the capability is
    responsible for, and state it as a call whose source is "the
    session's pick" and that reason, naming the other candidates on
    the call line as SKILL.md shows. In the design, under the call
    line, list every candidate, the pick included, each on its own
    line as `<letter>. <name>: stresses <what>; misleads <where>`, and
    on each line but the pick's add `; loses: <why the pick is
    better>`. These lines are not part of the call, and with the owner
    present the message gives the call line alone. The
    word picked is a detail left to the session, as case 2 under
    "Technical choices the design points to" says. The pick chooses
    the word only. Which thing the capability owns is settled before
    it, as the identify-domains bullet says, and so is any zone,
    country or market, when a candidate would name or imply one, as
    case 2's exclusion for zones says. Do not ask the owner to
    pick or confirm the word; while present, they override it by its
    number and the candidate they want, such as "t5: ledger".

  While the owner is away, the call goes in the design with its
  source and its candidates under it, not under "Open decisions for
  the user".
- boundary-communication#single-owner settles who owns a piece of
  shared data: one owner, chosen among the parts the design names. When
  one part decides what values are valid and accepts the changes and
  the others only read, name it, with the entry cited. When the
  entry's other cases apply (the parts enforce different rules, or
  identical ones), follow that case and say so.
- Where an answer names a part of the code, read that code. With no
  code to read, a part the design has settled is known, such as a
  capability stated under identify-domains or an owner chosen from
  them. A part the design has not settled is not known: ask, or while
  the owner is away list it as open.

While the owner is away, every item no source settles goes under
"Open decisions for the user", using that heading exactly. An item a
rule entry or the prompt settles, or a detail left to the session
(step 3), is recorded as answered with its source and is never
listed there. Each entry
holds the item, the pick you would make, its reason and the stories
that rest on it, including a "none" the prompt does not state (no
worker, queue or scheduler needed). In the design the item reads
"open, see Open decisions for the user" and holds no pick. A pick
written in the design is an answer with no source. A story may rest on
a pick only when that pick is in the list. Inside this phase that
heading is the only one: SKILL.md's "Assumptions made in the user's
absence" is for facts outside the phase's questions, and no answer
here rests on one.

While the owner is present, an item no source settles is asked before
the first story is drafted. Ask the questions of this phase even when
the owner has just answered the Goal questions. Before drafting, show
the owner in one message every answer settled from a rule or the
prompt as a numbered call, each with its source, so they can correct
it by its number; this includes a planned slice 0. In the same message,
after the calls, ask every question of this phase, each with its own
number: the names, the acknowledgement, the no-copy options, the
losses, the kept offset and any other. A question whose options depend
on another question in that message is asked there too: say which
pick of the other it assumes. Each message waits on the owner, so a
later message asks only what an answer newly raises. Do not draft
while any item is unasked or unanswered.

An instruction at the Goal, such as "leave the code facts open" or
"draft the stories without it", does not defer these items. Each is
still asked, or settled from a rule or the prompt, before drafting.
"The session's pick, owner deferred" applies only to an item the owner
was asked and handed back.

When a present owner hands an item back, take these in order:

1. Settle it from the rule entry that decides it, and cite the entry.
2. Otherwise state your own pick with its reason, tell the owner in
   one line as a numbered call, and record it as "the session's pick,
   owner deferred".

Never leave the item open, and go on drafting. The owner is still
present: one deferral does not switch you to the away way of working.
An owner's "just draft it" hands back every item still open: take
these two steps for each item in turn, tell the owner the picks, then
draft.

When the owner hands back the zone and
utc-computation#utc-unless-one-zone-matters says one local zone
matters, the pick is one business zone kept as a setting the owner
fills in, with no default value, such as "the business zone, a setting
the owner fills in". Record it as "the session's pick, owner
deferred". Stories compute in UTC and convert at that one setting. It
names no place.

Never assume where the owner is. A zone, country, locale, currency or
a name that points to one is stated only when the prompt or the owner
gave it: in an answer, an example in a question, or a name or figure
in a scenario. Ask for the zone
without naming one, and write amounts and dates without a currency or
offset the owner did not give. A test input may carry an offset that
points at no place, as utc-computation asks for east and west of UTC;
it never stands for the owner's place.

| Question | Rule entries |
|----------|--------------|
| Which business capabilities does the system own, each named by a noun? | domain-first-packaging#identify-domains, domain-first-packaging#name-for-domain, domain-first-packaging#no-sibling-domain-imports (how the capabilities refer to one another), structure-is-intent#tree-shows-boundaries, and for the name of what a package exports, domain-first-packaging#exports-extend-package-name |
| Which steps decide on data, kept apart from the steps that call outside systems? | compute-or-coordinate#logic-apart-from-collaborators, testing__unit#collaborators-received-set-up |
| Which one part owns each piece of data that more than one part writes or reads? | boundary-communication#find-shared-data, boundary-communication#single-owner (tenet: no-shared-fate), and for each part that reads or writes that data without its owner, boundary-communication#remove-back-doors |
| Does the feature add another case of work the code already does elsewhere, such as a third export or a second notifier, and what do the cases share? | earned-abstraction#search-before-implementing, earned-abstraction#keep-duplication-under-three, earned-abstraction#evaluate-at-three, earned-abstraction#extract-shared-part |
| What happens if a run stops between acting on an input and recording that it did? | design-for-replay#act-only-after-stored, design-for-replay#outside-effect-once-per-event |
| Which clock and zone decides the date a time falls on? | utc-computation#utc-unless-one-zone-matters |
| Where does data from outside the system enter the feature, which of its fields does the feature act on, and what values does each accept or refuse? | scrub-on-entry#identify-system-boundary, scrub-on-entry#classify-fields, scrub-on-entry#define-valid-values, scrub-on-entry#validate-at-boundary, scrub-on-entry#discard-unused-fields, scrub-on-entry#construct-domain-object |
| Which failures does a caller handle differently, and where is each outside system's error turned into them? | failure-identity#give-failure-identity, failure-identity#split-by-what-caller-acts-on, failure-identity#translate-at-entry |
| Which changes ship and roll back on their own? | many-more-much-smaller-steps#shared-rollback-fate, many-more-much-smaller-steps#mixed-structural-behavioral |
| What, if anything, needs a flag, and how is it turned on, widened and removed? | flag-your-changes#decide-what-needs-flag, flag-your-changes#name-and-classify-flag, flag-your-changes#activate-progressively, flag-your-changes#remove-rollout-flags |
| What signal shows each change failing, before it goes live? | dont-fly-blind#no-failure-signals, dont-fly-blind#vanity-metrics |
| Which of the feature's names does a package export, and what stays unexported? | intentionally-public#default-unexported, intentionally-public#promote-on-concrete-need |
| Where is the reasoning behind the feature's design kept? | say-it-once#feature-reasoning-in-design-doc |

When you propose the name of what a capability's package exports, such
as the type that holds its main thing, apply
domain-first-packaging#exports-extend-package-name before you show it.
Write the qualified name, package then export, and check that the
export repeats no word of the package name: the export adds what is
new. When a word repeats, pick another export name first. Cite that
step as the source. Check too that the name says all the export does,
citing be-your-name#overloaded-names, and that a short name is used
only where its definition is in sight, citing
be-your-name#short-name-far-from-definition. It does not choose the package name; that stays
with the rows above.

Read each entry in the rule file before citing it; the table says where
to look, not what the file says. When a rule has no id for an item, cite the
file and its section as the source, and note in the design, on its
own line, that the rule has no id there. Add no id of your own. Each
entry's file is the strategy's copy in guidance/whole/ or the tenet's
in guidance/tenets/ (SKILL.md, "Loading the guidance"), with its ids
marked as `**<id>.**`.

If a rule file cannot be read, tell the owner and ask the item. A rule
file's own limits apply: if the file says the rule does not cover the
case, ask.

The replay question scales to the feature, as design-for-replay's
"Small systems too" section does: a program that runs alone needs the
answer at its own size, not a broker or a framework. Name what is
recorded and where, and what a second run does.

What a run does after a stop follows design-for-replay's order, which
no owner answer changes: the event is stored before anything acts on
it. Say it in the design with
design-for-replay#act-only-after-stored cited, as an order: store the
event, then write, then acknowledge the input. Name each step the run
takes after the store (each file written), as one call per step. The
acknowledgement enters the order once it is asked or listed open, as
the step after the store, and the design says the stored event comes
before it. While it is open, the design names that step and says what
acknowledges the input only once the owner answers. Design-for-replay's loss exceptions never cover storing
before acting, so Losses below is never a reason to ask about this
order.

Whenever the feature touches a system it does not own, ask whether it
changes anything there. Inside the feature's own system, the one
exception is another part that reads or writes data the feature makes one part own:
boundary-communication#remove-back-doors decides that its direct
access goes, so state that as a call. When
the feature reads inputs from a system it does not own, also ask what
marks an input as handled there. When its
inputs wait in such a system, such as a topic, an object store or
another team's API, also take design-for-replay's "Relying on another
system" section, which has no id. Cite
design-for-replay#act-only-after-stored and
design-for-replay#outside-effect-once-per-event for the decision, and
name the section as context only; never cite the section, or the
numbered steps in its own list, as a source. Take these in order,
before any story is drafted:

- Acknowledgement. Settle what acknowledges an input in that system,
  that is, what marks it as handled, and whether the feature changes
  anything there. Only the prompt's words or the owner know this; no
  rule entry does. Ask it, with the options you see and the one you
  would pick, unless the prompt states it. While the owner is away,
  list it under "Open decisions for the user" and record no answer for
  it in the design.
- No copy. When that system keeps each input unchanged and findable by
  its id for as long as the system may need it, the section says to
  keep no copy. The id is one the acknowledgement does not change: a
  message id, not an IMAP UID that a move to a folder changes. A
  system that deletes or changes the input when it is acknowledged,
  such as a queue, does not keep it: the event keeps what the system
  needs from the input, as the section's second case says, and the
  rest of this bullet does not apply. A system whose inputs may later
  be expired or deleted, by it or by a user, other than by the
  acknowledgement, still keeps them while they exist: each such loss
  is under Losses below, and the no-copy option rests on the owner
  accepting it. The design then records each decision with the input's
  id and no copy of the input's content. Offer that option as the
  recommended one; an option that copies the content is offered only
  for something that system cannot give back even while it holds the
  input, and is named as such. With no copy, the event naming the
  input's id is stored before any write the run makes, such as an
  output file, and before the input is acknowledged
  (design-for-replay#act-only-after-stored). The design states that a
  stop after that store is redone by fetching the input again by its
  id: a second run finds the stored event and fetches the input to act
  on that event, deciding nothing again. While the owner is away, the
  no-copy option still goes in the design, and the Losses entry says
  it rests on that acceptance. The one exception: when the open
  acknowledgement itself could delete or edit the input (marking it
  read is not an edit), the design records neither option, and the
  entry for the acknowledgement says the copy question waits on it.
  Never record an option that copies the content while the losses are
  open.
- Losses. Always name each of these for the owner to accept, even if
  the owner never raised it, and ask about each one that the prompt
  does not state:
  - (a) an input the owner deletes or moves out of the system;
  - (b) an input the system removes or changes on its own (expiry,
    retention, a rule): ask whether it does;
  - (c) an input gone before it is decided again, when a rebuild or a
    replay fetches it by id.
  Ask the owner to accept them in their own words; while the owner is
  away, list them under "Open decisions for the user" as a separate
  entry from the acknowledgement.

The clock question names a zone only when the rule says a zone
matters; the design says once which zone and why, from the prompt or
the owner, never from a guess at where the owner is. Take the first
that fits:

1. The first prompt names no result read against one person's or one
   place's clock: the answer is UTC, recorded with
   utc-computation#utc-unless-one-zone-matters. Do not ask the owner
   for a zone, and with the owner away list no clock or zone entry.
2. The prompt names a result read against one place's clock, such as
   a deadline that falls at the end of a named business's day, and
   gives that zone: the zone is an input, from the prompt's words.
3. The prompt names such a result and gives no zone: ask for the zone
   without naming one, or while the owner is away list it as open. Name
   no place the prompt did not give.

When one zone matters, a time set by that clock, such as an
appointment at 09:00, is kept as local date and time plus the zone's
name, never as a UTC instant, citing
utc-computation#utc-unless-one-zone-matters; each occurrence is
converted to UTC when it is needed. Code that keeps such times in UTC
today is a fact about the code, not the answer: state the change to
local time plus zone as a call. An owner who decides to keep UTC
decides against the rule: record it as theirs, with the step it
breaks and their reason in their words.

The same question also calls out a time that enters with a zone a
reader may care about, such as a photo's capture time from the
camera. Settle it with utc-computation#keep-offset-people-read (the
kept offset). Whether the feature keeps that offset is a business
choice only the owner knows, so rule entries do not settle it. Take
the first that fits:

1. The first prompt states whether the offset is kept: record its
   words.
2. The owner is present: ask it as its own question, with the first ask
   or call that names which time an entry carries, in whichever phase
   that is, and before any choice of which time an entry carries,
   never after. Ask it whenever the input brings a time with its
   source's own offset. Say the offset is one a reader may care about,
   ask whether entries keep it, and cite the step. An approved
   list of fields, a field you proposed, or the owner's choice to carry
   another time does not answer it, unless the owner says so. Record
   the answer as the owner's.
3. The owner is away: list it under "Open decisions for the user" as
   its own entry, apart from the clock question, which has no entry
   when UTC settles it. It holds the item, the
   pick you would make, its reason and the stories that rest on it;
   the design reads "open, see Open decisions for the user".

When the owner hands this back, the handing-back steps above apply;
the pick names no zone or place.

**Technical choices the design points to.** Besides the table's
questions, technical choices come up as the design takes shape: how
something is written, answered, named, stored or ordered. Take each
when the session reaches it, in any phase, before a draft relies on
it. These asks win over the list below, and are asked, never
stated as calls: the kept offset, acknowledgement, losses, the no-copy options, and the language
alternative. For any other choice, take the first that fits:

1. The prompt, the code, a rule entry or a settled part of the design
   points to an answer, even though another would also work: state it
   as a call in the form SKILL.md gives, one sentence with its
   `; not` options, nothing else on the line. A call is never
   confirmed and never asked: do not ask
   the owner to confirm, reword or check it. An owner's answer never
   points to a choice one of case 2's exclusions holds for, such as
   no refund drawn from what support does when a parcel is lost:
   unless its words state the choice, ask it as case 3 says. Name
   the other options a reader could expect on the call line, as
   SKILL.md shows,
   with one short reason they lost. A second choice is
   its own call when it has its own source.
2. A detail left to the session. The word picked from candidates
   for a capability's name is always one, as the name-for-domain
   bullet under the answer sources says. What the capability owns is
   settled as the identify-domains bullet says; when the jobs leave it
   open, the exclusions below apply to it. The one for zones applies
   to any zone, country or market a candidate names or implies, and
   to that alone: it is settled first, and the word is still picked
   after. Otherwise this case never
   applies when any of these holds; go on to case 3:
   - this skill or a rule entry says to ask it, in any phase, such as
     the asks above, what the actor does next with an output, what a
     quick part may skip, how the
     feature is cut and which slice comes first, or an approval;
   - it is a fact about the code or an outside system;
   - it is a fact about the business that the pick depends on and
     no source gives, such as whether finance closes a month on its
     last working day. Which option the owner would like is not such
     a fact, and a pick that serves the part whatever the fact is,
     such as the latest rate loaded, is still a call;
   - it picks between two readings of the first prompt's or the
     owner's own words, that is, the plain words already mean either
     option. A detail the words do not touch, such as which day's
     rate converts a price the prompt says only to show in euros, is
     not a second reading;
   - one of the options you see would leave a want of the first
     prompt unmet as the prompt words it, while another option meets
     it in all its words;
   - the options differ in what happens to something the first
     prompt asks for, in a case the prompt or the owner's own words
     name, such as a timeout, a move, a rollout or a redelivered
     message, not a case only the session thought of;
   - the options differ in what data is kept, removed or refused:
     which records or fields, not the value a pick works out for
     them, such as a price at one day's rate or another's. A
     value that only records how the part did its work, such as the
     rate it used, and that no person or other system reads as a
     result, does not count, here or as kept data below; anything
     taken from a person or an input, and anything removed or
     refused, still does;
   - the options name different zones, countries, locales or
     currencies.
   When no reading of a want's words can hold in a case, such as a
   notice due a week before an event booked two days ahead, the
   exclusions for two readings and for a want left unmet do not
   apply; the others still do.
   When none of the exclusions holds, the choice decides how a part
   behaves, and the prompt and the answers so far say nothing that
   decides it, state your pick as a call. The part is one of these:
   - a part the session proposed, a part the first prompt does not
     ask for, even after the owner accepted it, such as the threshold
     of an alert it added, or how its sums share out a remainder;
   - a part the first prompt asks for, when the pick is easy to undo
     (changing it later changes only code, with no kept data to
     repair, nothing deleted that cannot be got back, and nothing
     outside the company, or a system another team runs, that will
     rely on it, such as an API or a file format customers or
     partners use; a screen, report or endpoint that only the
     company's own staff use, and no other team's system calls, is
     not such a thing) and it is not a builder's
     choice (case 4). The pick is either how the part works, such
     as which day's exchange rate prices a change or how finance
     staff ask for a month's revenue, or what it does in a case
     neither the prompt nor the owner's own words name. A call on a
     day or a date never settles which zone it falls in.
   Take each case on its own. When one rule would settle both a case
   the prompt or the owner names and one neither names, such as how
   late a reminder may go out after a failed send and after a
   booking made too late for it, send the named one on to case 3.
   Once it is answered, or at once while the owner is away, take the
   other through case 2 on its own, unless the answer already
   settles it.
   Derive the pick from what the part is for: name why it exists, and
   pick what serves that in this case. A shipping email exists so the
   buyer knows when the parcel comes; for an order collected in the
   shop the buyer already has it, so the call is no email.
   The call's source is "the session's pick" and its reason, one short
   clause naming what the part is for and why this case does or does
   not need it. The owner may correct it by its number. While the
   owner is away it goes in the design with that source, as case 4
   does.
3. Neither the design nor a rule points to an answer, and the choice
   changes what the actor can do or what a rule of the domain decides:
   ask it as a numbered question with the options and your pick, as
   in "Numbered threads" in SKILL.md. While the owner is away, list
   it under "Open decisions for the user".
4. Otherwise it is a builder's choice: any answer leaves the actor
   able to do the same things, such as how settings are passed, what a
   file, binary or module is called, how a number is padded, or the
   order of a list the actor's own tools sort. State your pick as a
   call whose source is "the session's pick" and its reason in at most
   six words, naming any option turned down as SKILL.md shows. The
   owner may correct it by its number. While the owner
   is away it goes in the design with that source, not under "Open
   decisions for the user".

Several calls that come up together are one message, each on its own
line with its own number. Each call goes in the design, under the
heading of the phase it belongs to, with its source and the options
it turned down. A "this rule has no id" remark, a size, a mark or
any other detail goes on its own line in the design, never on the call line. While the owner is away no call is
numbered and none is an open decision: each is in the design with its
source, and an item with no source is listed as open instead.

**The first-slice decisions.** Then settle two decisions with
strategies/thin-vertical-slice.md, in the order of the questions above (the first prompt or the code, a rule entry, then the owner):

- `thin-vertical-slice#needs-slice-zero`: does the path need
  infrastructure, a runtime or a deploy path the codebase has never
  run? If so, plan a slice 0 for what is new; if not, there is none.
- `thin-vertical-slice#one-slice-not-split`: how is the feature cut?
  Ask of the whole feature, then again of each slice a cut makes. Try
  these in order and take the first that fits. Slice 1 is the first
  slice the business work is cut into; when case 1 or 2 cuts slice 1
  again, the first slice of that cut is slice 1, however many times
  it is cut.
  1. It has parts someone can use apart, such as kinds, cases or
     triggers: each part the prompt names is its own vertical slice,
     the most wanted first. A want that names several kinds, cases or
     triggers someone can use apart names one part for each: "when a
     parcel is delayed or lost" is two triggers, each handled its own
     way, so two slices; "a form saved twice or from two tabs keeps
     the last edit" is one rule for both, so one slice. A part is
     never dropped, and a cut by rule is not a cut by part. Whether
     cases are one part is read from the want's words, never from the
     design: cases the prompt names that someone sees handled each its
     own way stay apart, even when one piece of the design covers them
     all. A part the design already covers is still its own slice;
     that slice may hold only the part's scenarios, and however
     wanted, it is never the first slice.
  2. It is too large to review, and the user does it in several
     actions or it covers many of something: cut it by what the user
     does (ask, wait, receive) first, or by how much it covers. When
     one part is too large, the cut and its size reason are for that
     part, not for the whole feature.
  3. It is too large to review and no such cut is left. When it is
     slice 1, or the whole feature that would become slice 1, it
     stays one vertical slice, larger than the limit, because it also
     carries the scaffolding later slices build on; record its
     estimated changed lines against the limit, and that it stays
     whole. Any other slice: cut it by layer, behind a flag.
  4. Otherwise it stays one slice.

Each of these that the prompt, the code or a rule settles is stated as a
call (SKILL.md's call line); the size reasons and slice marks go on
their own line in the design, never in the call. Record in the design whether there is a slice 0, how the feature is
cut, who made each decision (the rule entry as `<file>#<id>`, the
first prompt's words, the owner, or the session's pick, owner
deferred), and, when the feature is split,
every slice marked slice 0, vertical or horizontal; no slice goes
unmarked. For every cut made
because something was too large to review (case 2, and case 3 for a
slice other than slice 1), record why
the uncut piece was too large: its estimated changed lines against
the limit for its kind in thin-vertical-slice#one-slice-not-split
(for example, "about 600 changed lines uncut, against about 500").
Naming only the limit is not a reason, and a cut of that kind with no
such reason is incomplete. A slice is never cut by rule: a rule is not
a part, an action or an amount of coverage. A feature that stays one
slice has no marks and no cut reason: nothing is cut. A slice 1 over
the limit records its estimate and that it stays whole (case 3).
While the owner is away, an unsettled one of these two goes under
"Open decisions for the user" like the rest.

**When the prompt asks for a part done quickly or only once**, such
as a one-off import, ask the owner which of the usual rules that part
may skip, with your pick. Record each skip the owner agrees to with
what following the rule would cost and what skipping it gains, and how
its result is checked instead, citing
practicality-beats-purity#undocumented-deviation. While the owner is
away, list it under "Open decisions for the user".

**When the owner decides against a thin-vertical-slice step**, they may.
Tell them in that message which step the decision breaks, by
`<file>#<id>` (for example, "this decision breaks
thin-vertical-slice#needs-slice-zero"). Record the decision as the
owner's, the step it breaks, and the owner's reason in their words;
tenets/practicality-beats-purity.md asks for the tradeoff to be
documented. When they gave no reason, ask for one in a single line,
without suggesting an answer. A
design with no such decision names no step as broken.

**Exit test:** when the phase ran, the epic's design holds an answer,
with its source, or
an open decision for each question in the table and the two
first-slice decisions, and no answer is without a source (the
rule entry, the first prompt's words, the owner, the session's pick,
owner deferred, the session's pick for a builder's choice or a
detail left to the session, or the
skip in the strategy's index entry, cited).

### 4. Skeleton

The first story is slice 0 when phase 3 planned one, and slice 1, the
walking skeleton, otherwise. When phase 3 was skipped there is no
slice 0, and the first story is slice 1. Each story says in its text
which slice it is: "Slice 0", or "Slice 1, the walking skeleton".
When the owner declined a slice 0 that phase 3 planned (see "When the
owner decides against a thin-vertical-slice step"), no story says it
is slice 0; the first story is slice 1, and what slice 0 would have
wired is built in the first story that needs it.

**Slice 0** (thin-vertical-slice#needs-slice-zero,
thin-vertical-slice#slice-zero-wires-only) proves the new
infrastructure, runtime or deploy path and nothing else. It is the
exception to "one thing of value": it is written as a technical
outcome, for the people who run the system, and it does no business
work. Its scenarios show the new path working end to end in a way
someone can see: a message the app sends is received by a worker that
only logs it, or a new project that builds, deploys and answers a
health check. A scenario that does a first piece of the feature's real
job does not belong in it; that is slice 1.

**Slice 1** is the feature's walking skeleton: the thinnest path
through every layer the feature will touch, demonstrable end to end.
It shows use, not just wiring (thin-vertical-slice#slice-one-useful-sooner):
someone can do something with it, and it stops at a point the user can
see, even though it does less than was wanted. Which thing it shows
follows phase 3's cut: with parts someone can use apart, it is the
most wanted part; with a cut by what the user does, it may be only the
first thing the user does in that part, such as asking for a report
and seeing a page saying it is being built. Slice 1 is never cut by
layer: when it is larger than the size limits, it stays one slice,
because it also carries the scaffolding later slices build on. A
flag is how a slice ships safely, not what it does: behind the flag
it still crosses every layer.

  Not a skeleton:  Service foundation, routing, auth middleware, test
                   harness; every ledger route returns 501
  Skeleton:        Record a ledger entry: POST one entry, get 201 and
                   the stored row back, through real Postgres
  Skeleton:        A sales report takes a minute to build: ask for
                   it and see a page saying it will reload when the
                   report is ready

The first is a horizontal layer with nothing to demonstrate. The
others cross every layer, someone can use them, and the harness gets
built because this one scenario needs it.

Slice 1 proves the wiring of the feature's own path, which is the one
thing unit tests cannot prove, and it is the template later stories
copy. So it carries only what its one scenario needs, built to the
standard you want everywhere. Scaffolding that no scenario exercises
is not thin, it is speculative; the next story will show which parts
of the pattern need adjusting, and that is cheaper than guessing.

A layer is a tier the path the scenario drives crosses, such as the
entry point, the logic and the storage, or a command, the script it
runs and the file it writes; it is not a file the feature will ship.
Slice 1 builds the part of each layer its scenario needs. Every
other mechanism, file or deliverable lands with the story whose rule
needs it, and a step the repo's conventions ask of every change is
listed in no story.

Agents put later tests wherever slice 1 put its own, so unless
the feature is all glue, slice 1's tests run in both layers, the
black-box check and the unit tests. It builds whichever harness is
missing and uses the one that exists, and it carries the first thing
someone can use, such as one kind's report with its rows; the
implementer's empty-input unit test covers the empty case in the unit
harness. No rule is
ported or built in slice 1 to give the tooling something to
test.

In an existing system where the path is already wired, slice 1 is the
first thing someone can use, through the existing path, its
acceptance written as its end state. Don't invent a scaffolding story
for wiring that exists. When existing code has to be extracted before
the new path can reach it, that is a structural story that lands
before slice 1; with slice 0, it is one of two cases where slice 1 is
not story one.

**Exit test:** slice 0, when there is one, has a scenario that shows
the new path working end to end and none that does business work.
Slice 1 has at least one scenario that crosses every layer and shows
use and stops at a point the user can see, and it could ship alone.

### 5. Slices

Every later story is one slice of phase 3's cut, on top of the
skeleton; when phase 3 was skipped there is no cut, and the slices
follow from the rules below alone. Order them so
each is demonstrable on top of what came before, retiring the biggest
unknown first and otherwise in the order the actor would notice.

Once the stories are ordered, group them into delivery phases, as Goal
in SKILL.md says. These are not the phases of this session: "phase 3's
cut" is always the Architecture phase's.

Each story is either structural (reorganising code that exists, no
behaviour change) or behavioural (new or changed behaviour), never
both. When a behaviour needs structural work first, that is a separate
story that lands before it and leaves every existing test passing,
checking what it checked before. The reviewer of a mixed change cannot
tell which differences are intentional. A capability the story assumes,
which the system lacks and no story in the set provides, is not
structural work; it is a gap raised to the user, as The story in
SKILL.md says.

**What makes a story: one rule.** Phase 3's slice is one story and is
never split by rule. Only a slice too large to review by the sizes in
thin-vertical-slice#one-slice-not-split, which count changed lines, is
cut again, by phase 3's order, with its size reason; slice 1 is
never cut by layer. A rule is a
business decision the system enforces: a threshold, a permission, an
ordering guarantee, an alternative flow. A story's scenarios show each
rule from both sides, so a happy path and the failure of the same rule
belong together, even when the failure looks like error handling.

Instances of a rule are not rules. "A submission must be well-formed"
is one rule, and the email format, the required fields, and the ticked
checkbox are its instances, written as rows of one table in one story.
A check earns its own story when it needs a mechanism of its own, an
external lookup, its own state or a different actor, and that
mechanism has a failure the actor sees. Its own handler or module is
not one. The test is the same as
for scenarios: instances differ in values, rules differ in shape. One
story per validator is the horizontal split this skill exists to
prevent.

Conventional responses are not rules: not-found, malformed input, and
the framework's default validation sit in the story whose path they
guard, as one line each, unless the user has asked for designed
behaviour there.

**Size: one valuable commit.** A story lands as one commit that a
reviewer can read as one thing: the black-box scenario, the wiring, and
the unit tests underneath, all in service of the one rule. The layers
are driven out separately while building, but they are reviewed
together, because a human understands "refuse deletes of ledger
entries" as one change and not as three. The commit subject is derived
from the story title, in code terms; commit-style owns its shape.

How large a slice may be depends on the work
(thin-vertical-slice#one-slice-not-split), counted in changed lines:
about 500 for ordinary application code with its tests; about half
that for code that handles money, security or concurrency; more for
generated code or test data; and the smallest of these when a slice
mixes kinds. A slice over its size is cut again by phase 3's order,
with its size reason, except that slice 1 is never cut by layer. A
much smaller one that is not demonstrable alone is a scenario of
another story. Structural stories are their
own commits, which is what keeps them reviewable as pure moves.

Each story's one rule gives the actor a capability the system did not
have, testable on its own. That is the unit of growth: the skeleton
is the first capability, and every later story is the next one the
actor would notice. Slice by how the capability grows, not by how the
code is laid out; a handler, a file, a middleware or a module is how
the code is laid out. Scenarios are enumerated from the actions the
actor takes on the system, each in a state where the capability has
already been used and one where it has not, and what is observed
after each; an action that only observes is the Then of the others,
and the When where no other action precedes it; a combination that
repeats another scenario or shows nothing is dropped. The scenarios
that show one rule are one story. Where the code changes to make a
scenario pass is the implementer's finding, not a story.

  Cut on code:     Story: Pin a note (the pin handler sets pinned_at)
                   Story: List pinned notes first (first task: check
                     whether the list already sorts by pinned_at; if it
                     does, add the scenario as a test and close)
                   Story: Unpin a note (the unpin handler clears
                     pinned_at)
  Cut on actions:  Story: Keep a note at the top of my list while it
                     is pinned
                   Scenario: a note the owner pins is listed first
                   Scenario: a list with nothing pinned keeps its order
                   Scenario: a note the owner unpins returns to its
                     place

Taking it apart: the three stories are cut where the code changes,
the pin handler, the list, the unpin handler, which is how the code
is laid out. The new capability is pinning. The actions the actor
takes on the system are pin, unpin and view the list. Viewing only
observes, so it is the Then of pin and unpin, and the When where no
other action precedes it, with nothing pinned. Enumerated with and
without a pinned note: pin then view; view with nothing pinned; unpin
then view. Pin with a note already pinned and view with a pinned note
each repeat pin then view, and unpin with nothing pinned shows
nothing, so all three are dropped. The three that remain show one
rule, a pinned note is listed first, so they are one story. "Check
whether the list already sorts" asks what the system does today; the
story describes the end state, as The story in SKILL.md says, so its
Then says the pinned note is listed first whether or not the list
sorts today, and the implementer reads the code to find what is left
to build. The check is settled in the session, as Before starting in
SKILL.md says, not filed as a story.

Signs a story may be too big, and what they mean. Each is a prompt to
check the slice's size against the sizes in
thin-vertical-slice#one-slice-not-split; none is a reason to cut by
rule:

- The title needs an "and" whose halves could each ship and be checked
  on their own: two rules.
- You could not pause after it and hand the next story to someone
  else: it is not a real boundary.
- The Given sets up more than three things that differ from the
  skeleton's state: the reader can no longer hold the setup in their
  head, and the implementer will get one of them wrong.
- The scenarios introduce a new threshold, fallback, or alternative
  flow under the name of error handling: a second rule.
- More than about five scenarios: either a second rule has crept in, or
  instances of one rule are written as separate scenarios when they
  should be rows of one outline.

The counts are smells, not limits. A cohesive story one over stays; a
story that trips two of these splits.

Merge two stories when neither could be demonstrated without the other.

Gherkin's verbosity is a feature. When a scenario gets long because of
setup, trim the story. When it is long because the steps are imperative
("click", "type", "then click"), rewrite them declaratively.

**Parallel work is a consequence, never a goal.** Stories are sliced
by capability; where two capabilities happen to be independent, their
stories can run concurrently, and the output says so. Never split a
story, or arrange the code, to make more lanes: a poor slice costs
more than a serial one. A `Depends on` line records a real dependency:
a story that needs another's schema, contract, or wiring, or that
edits the same function or path. Two stories with independent rules
that both change the write path are serial, because two agents
rewriting one function is a merge nobody asked for. Anything parallel
agents would collide on is decided once in the epic and referenced
from the stories: migration numbering, constraint and index names and
who creates them, the error shape and which error wins when several
apply, file ownership.

**Exit test:** each story passes the handoff checklist, including
the readiness reviewer at its end.

