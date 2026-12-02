# Intentionally Public
TENET: Structure Is Intent

1. **default-unexported.** Default to unexported — new code starts without public access.
2. **promote-on-concrete-need.** Promote to public only when a consumer outside the package has a concrete, current need.
3. **evaluate-before-exporting.** Before exporting, evaluate the boundary: does this symbol belong in the package's contract, or is a caller reaching into an implementation detail?
4. **unexported-need-is-signal.** When a caller needs an unexported detail, treat it as a design signal — restructure the boundary or introduce an internal package rather than promoting the detail to the public contract.
   - Good: the caller gets what it needs while the detail stays out of the public contract; such as an internal sub-package your own code and tests can import, or a reshaped boundary where the caller uses a public operation instead of the detail.
   - Bad: exporting an internal helper as-is because one caller asked for it, without asking whether it belongs in the contract.
5. **shape-coherent-surface.** Shape the exports into a coherent surface — the public API should read as a description of what the package does, not a grab-bag of what callers happened to need.
   - Bad: a package exporting `ParseHeader`, `ValidateChecksum`, and `WriteAuditLog` because three different callers each needed one function.
6. **demote-unused-exports.** When a consumer is removed or refactored, check whether exports can be demoted back to private.

OUTCOMES:
- The package's exported symbols, read as a list, describe its purpose.
- No exported symbol exists without a current external caller.
- Adding internal functionality does not change the public surface.

MISAPPLICATIONS:
- Minimality without coherence — making everything private and
  exporting piecemeal on demand, without shaping the surface. Five
  unrelated functions that happen to be needed, rather than an API
  that communicates what the package is for. This is step 2 without
  step 5.
SKIP WHEN: The package is a leaf with a single consumer that will always
need most of what's inside. Also during early prototyping when boundaries
are still being discovered — but revisit before the design stabilizes.
