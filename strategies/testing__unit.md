# Unit Testing
TENET: Compute or Coordinate

1. **classify-code-under-test.** Classify the code under test: does it call other objects and pass data
   between them? If classification is unclear, the code is likely mixing
   concerns — refactor until it classifies cleanly.
2. Computation (no collaborators):
   1. **real-inputs-no-doubles.** Test with real inputs and outputs — no mocks, no test doubles,
      even for other pure functions it calls. The function's
      signature and types define the test surface.
      Every test spells that signature out, so check its values are
      cohesive. Three or four are fine; past that, they usually
      describe something in the domain worth naming — pass that. The
      number prompts the question; it is not a limit. Pass what the
      function works on: nothing much bigger than it uses, and nothing
      invented for this one call.
   2. **cover-input-space.** Cover the meaningful input space: valid cases, boundary conditions,
      and error cases. Each test verifies a return value or side effect
      directly.
3. Coordination (calls collaborators):
   1. **list-direct-collaborators.** List the direct collaborators — the objects the coordinator calls
      directly, including what starts its work, such as a timer or a
      queue it waits on. A context passed along for cancellation,
      deadlines or request values is not a collaborator until the
      coordinator reads it itself, such as its deadline, a value it
      carries, or whether it was cancelled. Ignore their transitive
      dependencies. If a coordinator has more than four, look for
      domain concepts hiding in the collaboration — two or more
      objects often form a cohesive whole that could become a single
      dependency.
   2. **collaborators-received-set-up.** Verify every collaborator is received fully set up, not created.
      If the coordinator constructs its own dependencies, reads
      global state, or calls package functions that do real work —
      I/O, randomness, or domain logic with branches — those are hidden
      collaborators: they can't be replaced in tests. A value built
      inside one call only to fit its data to an interface the
      coordinator doesn't own may not be one; Rationale, "Signatures
      that say what they work on", says when. Diagnostic logging
      and metrics, unlike audit records the work requires, are
      another accepted exception: passing them through every call
      costs more than it gives, so they are not collaborators and
      stay out of the count, the doubles and the N+1 tests.
      For each data value in its signature, ask what it is for. One
      the coordinator acts on — a request, a message, an order its
      caller loaded, and anything that comes with it, such as a
      format the user picked — is its input. One fixed before the
      call that only says how or for whom to do the work — which
      tenant it serves, how many items to fetch at a time — is chosen
      while setting up the work: build it into the collaborator that
      uses it, so the coordinator never hands it on. Where a value
      travels, as its own argument or inside the
      request, does not change which kind it is. Values one
      collaborator returns and the coordinator passes to another are
      its work, not its signature.
   3. **double-every-collaborator.** Replace every direct collaborator with a test double. All of them,
      never a subset. Define each collaborator's interface where the
      coordinator uses it, holding only the calls the coordinator
      makes, so that a plain function or a small object written in
      the test can stand in for it. Where a double lives, and when to
      reuse one, follows Test Data Builders step 2. A plain function
      falls short when the double must do more than check each
      call's arguments, in order, against the values the test set
      up, such as checking the order of calls across several
      collaborators, or when several tests would repeat the same
      double code beyond the values each sets up.
      Make each double the first of these that fits:
      1. The coordinator relies on the collaborator's state: in one
         test, a call's result depends on what an earlier call
         passed in, such as a store that returns what the
         coordinator saved, or the test compares the state it ends
         with, such as a repository's records (step 3.6 case 2).
         Scripting the answer a store would give after the save does
         not take it out of this case, and a store the coordinator
         only reads from does not bring it in; a fake's place in its
         script is not state. Use a stateful in-memory double that
         passes its interface's compliance suite (Compliance Test
         Suites step 1) and answers from the state the test gives it.
      2. A plain function falls short, and a fake (case 3) would
         take more setup than a double from a mock framework for the
         tests that use it. Use the mock. Weigh this again as tests
         are added: once the repeated mock setup outweighs the fake,
         replace the mock with the fake.
      3. A plain function falls short. Use a fake: a small object in
         the test file, written once for the tests that use it, that
         holds one script of the calls the test set up, across one or
         more collaborators, checks each call against the next one in
         it and answers with that call's response. The calls it holds
         are the test's script, not state of the real implementation,
         so it needs no compliance suite; a double that answers from
         state it builds up is case 1.
      4. Otherwise: a plain function, for a collaborator that is a
         single function, or a small object holding only the calls
         the coordinator makes. A coordinator that calls a
         collaborator once per item, such as sending a notice to each
         of three users, still takes this case: the function checks
         each call against the next value the test set up.

      A double without state, case 2, 3 or 4, has no default response:
      each test sets every response it gives, with a value
      distinctive enough to trace into the coordinator's output, and
      a call the test did not set up, including one with other
      arguments than it set up, fails. A plain function does this by
      comparing the arguments it receives with the values the test
      set up, and failing the test on any other; a fake or a mock
      does the same for each call it holds.
   4. **n-plus-one-tests.** Write one error-path test for each of the N calls in the
      coordinator that can fail, plus one happy-path test where every
      call succeeds. A call counts when the coordinator checks
      whether it failed; most of N comes from calls to collaborators.
      N+1 is guidance: most coordinators come to it, but it is not a
      count to hit. To decide what a call adds to N, take the first
      of these that fits:
      1. It can fail only by a panic, which the coordinator does not
         check: a panic is not a path, and the call adds nothing.
      2. It waits on a timer, ticker or queue: it adds one only when
         what it returns changes the coordinator's path, such as a
         queue reporting it is closed and the coordinator stopping.
      3. It calls nothing outside the coordinator, such as parsing a
         number out of text: it adds one, and its error-path test
         makes it fail with an input, not a double.
      4. Any other call whose failure the coordinator checks adds
         one.
      A call that can fail in several ways, such as not found or
      timed out, still gets one error-path test. Two calls to the
      same collaborator are two calls: fetching a record and then
      saving it adds two.
      Each error-path test checks that the returned error identifies
      the failure, so callers need not know which collaborator
      failed (failure-identity#test-identity-and-facts). Mapping
      different failures to a caller's form, such as not found to 404
      and any other to 500, is computation, extracted and tested
      there.
      Where the compared value is built from builders,
      the happy-path test is Whole-Object Assertion step 4's default
      test.
   5. **excess-tests-signal-mixing.** If the test count significantly exceeds N+1, or the coordinator
      contains conditionals beyond error or closed checks or a
      transform that needs test cases of its own, it's likely mixing
      computation into coordination — extract the logic (step 3.7).
      The same holds when a test can't be written from the
      coordinator's signature and its collaborators' interfaces
      alone, without reading its body. When
      the tests alone don't show a reader the coordinator's
      collaborators, the order data flows through them and the errors
      it handles, rewrite the tests until they do.
   6. **compare-output.** Check each test by comparing the coordinator's output with an
      expected value built from the responses the test set up. Those
      responses are the only way that output can exist, so the
      comparison proves the doubles were called as intended. A check
      that every call the test set up was made may run beside the
      comparison, but a test that checks only which calls were made
      proves nothing. The call check stands in for no effect: each
      effect still takes the first of these that fits:
      1. The effect shows in what the coordinator returns: compare
         that.
      2. The effect is state a collaborator keeps, such as a
         repository's records: its double is a stateful in-memory
         implementation that passes the same compliance suite as the
         real one (Compliance Test Suites), and the state it ends
         with is part of the compared value. A write that tempts a
         test to check calls means that double is missing.
      3. Otherwise: change the design so the effect shows in what
         the coordinator returns, such as returning the events the
         work produced for something else to apply.
      4. That change is not reasonable here: make what a double
         recorded about its calls part of the compared value, and
         write beside it in the test why the design change was not
         reasonable.
   7. **wrap-retry-and-fallback.** Put a retry policy in a unit that wraps the collaborator it
      retries, and a fallback in a unit that wraps the primary and its
      fallback, so the coordinator makes one call for each and its
      tests count one. The wrapper and the fallback are tested on
      their own.

OUTCOMES:
- Computation tests use real values only — no test doubles.
- Every coordinator's direct collaborators are received as dependencies
  and replaced with test doubles — no real implementations, no hidden
  construction.
- Each collaborator's interface holds only the calls its coordinator
  makes; a fake stands in where a plain function falls short, and a
  double from a mock framework only where a fake would take more
  setup for the tests that use it.
- Coordinator test count approximates N+1: one error path per call
  that can fail plus one success path.
- Coordinator test failures indicate wiring problems, not logic problems.
- A coordinator's tests alone show its collaborators, the order data
  flows through them and the errors it handles.
- Coordinator tests compare output with values built from the
  responses they set up, and with the state their stateful doubles
  end with; a test that compares a double's recorded calls says
  beside them why.
- Coordinators with more than four direct collaborators are rare, and
  each has been checked for a domain concept that would combine some
  of them.
- Every signature says what its function works on — not much more
  than it uses, and no wrapper made for one call.
- Besides its collaborators, a coordinator takes only the input it
  acts on — no value chosen while setting up the work passes through
  it to reach a collaborator.

MISAPPLICATIONS:
- Mocking transitive dependencies — replacing a collaborator's own
  dependencies instead of only direct ones, creating brittle tests
  coupled to internal wiring two layers deep.
- Mixing mocked and real collaborators — replacing some but not all
  direct collaborators with test doubles, making failures
  uninterpretable (wiring problem vs. logic change in the real
  dependency).
- Reaching for a mock framework first — a collaborator a plain
  function or a fake could stand in for gets a mock whose setup fills
  the test, so a reader has to dig through it to find what the
  coordinator does; or many tests repeat the same mock setup a fake
  would hold once.
- Splitting a coordinator to hit the collaborator-count heuristic
  when no cohesive domain concept unifies a subset — if all
  collaborators serve the same purpose, bundling them under an
  artificial boundary just moves wiring around without clarifying
  anything.
- Passing more than the function uses — one large value in place of
  the few things the function reads, so the signature no longer says
  what it uses and every caller must build all of it; at its worst, a
  god object. As a rule of thumb, pass a whole object when the
  function reads about half its fields or needs the object itself,
  such as to attach it to another; otherwise pass the fields it
  reads, or what a method it would call returns.
  Examples:
  - `Summarize(state)`, where `state` carries every record the
    program holds.
  - `Invoice(order, customer)`, where the invoice reads the
    customer's name out of fifteen fields and calls
    `customer.BillingAddress()` — pass the name and the address.
- A wrapper made for one call — a type that exists only to carry one
  function's arguments, often repeating fields of a real domain
  object.
  Examples:
  - `Price(PriceParams{Base, Discount, TaxRate, Shipping, Qty})`, when
    callers already hold the quote those values came from.
  - `Rename(RenameFields{ID, Name})` — two values that need no
    wrapper.
  - `Notify(user, message, NotifyOptions{Channel, Urgent})` — flags
    that choose which behavior runs are the problem Earned
    Abstraction step 4 covers; wrapping them only hides it.
- Turning a coordinator's input into a collaborator — what it acts on
  is its input, not part of setting up the work; wrapping it in a
  provider object to keep the signature collaborator-only hides what
  the call is about. A queue the coordinator already waits on is a
  collaborator; a wrapper built to hand over one value is not.

SKIP WHEN: The code is a thin wrapper or trivial accessor where
classification adds ceremony without insight — the test is obvious from
reading the function signature.

---
<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### Foundation vocabulary

This strategy establishes the compute/coordinate testing vocabulary that
downstream strategies reference. The classification descends from Jay
Fields' solitary vs. sociable unit tests (*Working Effectively with Unit
Tests*) via Justin Searls' compute-or-collaborate framing — which we adopt
because it names what the code *does* rather than how the test *behaves*.
"Isolated Test Execution" assumes you've already classified code to know
what to isolate. "Public API Surface Testing" assumes you know which side
of the split you're testing. "Earned Abstraction" uses collaborator count
as an extraction signal. Changes to the vocabulary here propagate
everywhere — hold this strategy to a higher coherence bar than most.

### Why all-or-none serves Consistent Beats Correct

Step 3.3's all-or-none rule exists because mixing mocked and real
collaborators makes failures uninterpretable — a failure could be a
wiring problem *or* a behavior change in the real dependency. The
all-or-none rule eliminates that ambiguity: every coordinator test
failure means wiring, every computation test failure means logic.
The consistency makes failures interpretable without investigation.
This is also why it's listed as a MISAPPLICATION above — it's the
most common way the strategy goes wrong in practice.

### Why a plain function first

Step 3.3 keeps each interface small so a plain function can stand in
for it. A test whose doubles are a few lines shows the coordinator
under test; one whose mock setup fills the screen hides it. Where a
plain function falls short, a fake written once keeps each test short;
a mock earns its place only where that fake costs more setup than
the tests it serves.

### The trivial-transform edge case

A coordinator that does `result := svc.Get(id); name := toUpper(result.Name);
svc2.Save(name)` — is `toUpper` computation? Is it a hidden collaborator?

Neither. A trivial inline transform (one operation or a short chain of
them) is still coordination. Its effect is checked where its result goes:
in a call the next collaborator's double was set up for, or in the result
it returns, which the test compares as a whole (step 3.6). If `toUpper`
disappeared or was wrong, the double for `svc2`, set up for the exact
name, would refuse the call — the test already covers this behavior
without separate logic tests. Whether `Save` happened at all is the
question step 3.6 answers.

A transform is computation when checking it needs test cases of its own:
coordinator tests that vary the input only to see what the transform makes
of it. Then it's computation hiding inside coordination: extract it and
name it. The usual causes are branches, error cases, and values combined by
a rule the domain defines, such as a total from quantity, price and tax.
Less obvious ones count too: converting a price to cents needs rounding
cases, and a lookup table needs a case for the missing key. Forcing
extraction of every inline transform violates Practicality Beats Purity: a
chain of operations that needs no cases of its own, such as trimming a name
and lower-casing it, or joining a first and last name, is still a trivial
transform, whether nested in one expression or split across statements:
leave it.

### Coordinators that scrub

A coordinator's collaborator may be responsible for scrubbing — an HTTP
handler that calls a mapper to convert raw input into domain types is
coordinating validation, not performing it. The handler receives a request,
calls a collaborator to scrub it into domain types, then calls services
with clean data. The scrubbing collaborator is tested separately as
computation. The handler's test mocks the scrubber like any other
collaborator and verifies the wiring: raw input goes in, and the
services' doubles are set up for the scrubbed data only.

### Signatures that say what they work on

A signature is what every caller and every test spells out, so it
should say what the function works on. For computation that is its
values: a long list says it in pieces nobody has named, a god object
doesn't say it at all, and a one-call wrapper says it twice — once in
the wrapper and again in the object its fields came from.

Which concept to name depends on what is being built. Pairs of x and
y values might become points, or points might become richer shapes;
that is seldom clear up front, and the name should follow the domain
as it grows rather than be settled in one go.

A coordinator's work is calling collaborators, so its signature should
be its collaborators and the input it acts on. Take a coordinator
that copies new records from a source into a store:
`Sync(source, store, tenant, batchSize, runID)`. Sync acts on the
records the source returns; none of the three values is among them.
The tenant and batch size only say whom to fetch for and how many at
a time, and the run ID only labels what the store writes, so Sync
does nothing with them but hand them on. Built into the source and
the store, they leave `Sync(source, store)`: calls, and checks on
what they return. The tests shrink with it: each builds its doubles
already set up instead of repeating five arguments.

A coordinator may build a value inside one call only to fit that
call's data to an interface it doesn't own, such as adapting what it
reads so the reading stops when the call is cancelled. That value is
part of the call's work, not a collaborator, when all of these hold:

- it holds nothing chosen while setting up the work;
- nothing keeps it after the call returns;
- it does no I/O beyond calling what it adapts;
- it decides nothing beyond fitting the call's data, so the
  coordinator's tests need one case for it, such as the one that
  cancels the call, checked through what the collaborator it is
  handed to sees.

Failing any of these, it is a hidden collaborator (step 3.2), or
computation to extract if it decides more than fitting the call's
data, such as whether to drop a byte-order mark (step 3.5).

### Why N+1

Each collaborator error path is independent — the coordinator's job is
to present a consistent error interface to its callers, not to recover
from failures. One test per call that can fail proves the coordinator
handles it and that callers don't need to know which collaborator
failed. The happy path proves the wiring works when nothing fails. If
you find yourself needing significantly more tests, the coordinator
likely contains decision logic that should be computation.

N+1 is guidance because it counts calls, and a call that cannot fail
or whose result does not change the path adds no test. Mapping
failures to a status, retrying a call and falling back to another
source each branch on which failure came back, which needs a test per
branch; in a unit of their own those tests stay with that unit, and
the coordinator keeps one call.

This consistent error interface is what makes one unhappy path
integration test enough at the layer above (see Outside-In Development
Loop). Because each coordinator's N+1 error tests verify consistent
handling per call that can fail, the integration test only needs to
prove the error path is wired end-to-end — it doesn't re-test each
call's failure.

### Relationship to the meta-strategy

This sub-strategy provides the technique for the meta-strategy's step 3
bullet: "Logic and computation → unit test." The meta-strategy selects when
to use unit tests; this strategy explains how to write them by classifying
code as computation or coordination. The meta-strategy's SKIP WHEN also
delegates directly here — when no integration boundaries exist, unit tests
are the only layer and this strategy covers it.

### Cross-references

- **Be Your Name**: The signature checks in steps 2.1 and 3.2 apply
  BYN's test that understanding comes from reading signatures — a
  signature should say what its function works on.
- **Domain-First Packaging**: Where domain types live between compute and
  coordinate modules. Coordinators pass domain types between collaborators
  — those types should live at the domain boundary, not be owned by either
  side.
- **Scrub on Entry**: See "Coordinators that scrub" above. A coordinator
  delegates scrubbing to a collaborator rather than performing it inline.
  The boundary validation is computation; the coordinator just wires it.
- **Isolated Test Execution**: ITE governs test state setup when tests
  share real infrastructure. Computation tests (no external state) and
  coordinator tests (all collaborators mocked) don't need it — integration
  tests that hit real databases or caches do.
- **Earned Abstraction**: EA's configuration bloat check (step 4) is a
  complementary detection signal — when an abstraction requires callers to
  configure which behavior path to follow, the coordinator is mixing
  computation into coordination. Collaborator count (step 3.1 here) and
  configuration bloat (EA step 4) detect the same problem from different
  angles.
- **Public API Surface Testing**: PAST determines testing posture — test
  through the public surface. UT classifies code as computation or
  coordination; PAST says to exercise it through the public API. The two
  compose: classify, then test through the public surface.
- **Compliance Test Suites**: CTS verifies interface implementations
  using the boundary interfaces that UT's compute/coordinate classification
  creates. The trust chain runs through UT's stateful test doubles.
- **Parameterized Test Structure**: PTS provides the table-driven
  structure for computation tests. UT classifies code as computation; PTS
  structures the resulting test cases into input/expected/assertion rows.
- **Outside-In Development Loop**: Determines the order in which
  coordinator and computation tests are written. Coordinator tests come
  first (defining interfaces via mocks), computation tests second
  (satisfying them). The consistent error interface from step 3.4 is
  what makes one unhappy path integration test sufficient.
- **Whole-Object Assertion**: Step 3.6's comparison is WOA step 1
  applied to a coordinator: one comparison of the whole output, with
  an expected value built as WOA step 3 says, and, where the compared
  value is built from builders, a first test that proves the default
  (WOA step 4), which for a coordinator is its success path test, not
  one more test beside it.
