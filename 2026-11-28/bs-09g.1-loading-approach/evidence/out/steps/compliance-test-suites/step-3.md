# Compliance Test Suites, step step-3
TENET: No Shared Fate

3. Structure scenarios around the interface's operations. For each
   operation the interface declares:
   - One success path exercising the core behavior.
   - Each error condition the interface contract specifies (not-found,
     duplicate, invalid input — whatever the types and documentation
     declare).
   - Boundary behavior the contract implies, such as idempotent
     re-calls. Unusual input values — empty collections, zero values
     — come from the builders' edge cases (step 4).
   - Mutation scenarios verifying the implementation returns
     independent copies, not references to stored state.
   - When the boundary between contract behavior and implementation
     detail is unclear: if it's visible through the interface's types
     and return values, it's contract; if it requires knowing the
     underlying mechanism, it's implementation. If still ambiguous,
     the interface contract is underspecified — flag for review.
   Use builders (per Test Data Builders) to construct scenario inputs
   and expected outputs — the compliance suite delegates object
   construction, it doesn't own it. When a scenario needs one specific
   edge case, use the builder's named variant for it, so the same
   value is also in the collection every other suite iterates.
