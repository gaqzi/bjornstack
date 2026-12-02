# Unit Testing, step step-3
TENET: Compute or Coordinate

3. Coordination (calls collaborators):
   1. List the direct collaborators — the objects the coordinator calls
      directly, including what starts its work, such as a timer or a
      queue it waits on. Ignore their transitive dependencies. If a
      coordinator has more than four, look for domain concepts hiding
      in the collaboration — two or more objects often form a cohesive
      whole that could become a single dependency.
   2. **collaborators-received-set-up.** Verify every collaborator is received fully set up, not created.
      If the coordinator constructs its own dependencies, reads
      global state, or calls package functions that do real work —
      I/O, or domain logic with branches — those are hidden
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
   3. Replace every direct collaborator with a test double. All of them,
      never a subset. Where a double lives, and when to reuse one,
      follows Test Data Builders step 2.
   4. Write N+1 tests: one error-path test per collaborator that can
      fail, plus one happy-path test where all collaborators succeed.
      Each error-path test verifies that this coordinator's own error
      interface is consistent — callers should not need to know which
      internal collaborator failed. User-facing coordinators deliver
      errors appropriately for their context (HTTP status codes,
      user-safe messages), either directly or via a formatting
      collaborator.
   5. If the test count significantly exceeds N+1, or the coordinator
      contains conditionals beyond error checks or a transform that
      needs test cases of its own, it's likely mixing computation into
      coordination — extract the logic.
