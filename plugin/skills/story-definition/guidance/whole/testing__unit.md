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
