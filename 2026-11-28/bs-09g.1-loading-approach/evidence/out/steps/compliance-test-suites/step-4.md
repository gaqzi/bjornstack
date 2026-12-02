# Compliance Test Suites, step step-4
TENET: No Shared Fate

4. Iterate over the edge cases declared for every type this interface
   takes or returns (per Test Data Builders step 6), not only the
   realistic defaults. Run each case through the operations that take
   it and, where the interface accepts it, read it back. Decide what
   this interface promises: accept it, reject it, normalize it, or
   record that it doesn't apply. What an edge case should produce is
   the contract's decision, not the type's.
   - Record the decision for each case by name in the suite,
     including "doesn't apply". A case the suite has no decision for
     fails, so a newly declared edge case stays red in every suite
     until someone decides how that contract handles it.
   - Assert what comes back, not just that the operation succeeded,
     and not just equality. Equality can hide the exact difference an
     edge case exists to show — the same instant in two different
     time zones compares equal — so assert the properties the
     contract cares about.
     - Good: the assertion checks the property the contract promises
       for that case; such as the zone a timestamp comes back in, when
       the contract keeps zones, or the order of a list, when the
       contract promises an order.
   - When a type can hold something the realistic default never holds
     and nothing declares it yet, add the edge case where that type's
     edge cases are declared, not to the suite. Values the contract
     never pinned down are where two implementations are free to
     differ, and eventually will.
     - Bad: a millisecond timestamp, which no builder declares yet,
       written inline in one suite's scenario; no other suite whose
       interface takes that type ever sees it.
