# Public API Surface Testing
TENET: Be Your Name

1. **tests-outside-package.** Position tests outside the package boundary — they interact through
   exported symbols only, the same way external consumers would.
   - Good: the test reaches the package only as a caller can; such as
     passing real values to an exported function and checking what it
     returns, or handing test doubles to a coordinator through the
     constructor a real caller uses.
   - Bad: a test that calls an unexported helper to check its result.
2. **unreachable-behavior-is-signal.** When a test can't exercise behavior through the public surface,
   classify what it needs to reach:
   - The behavior belongs in the package's contract but isn't exported →
     the surface is too narrow. Widen it.
   - State setup with no public path → add a construction or
     configuration entry point.
   - Complex internal algorithm → extract to an internal sub-module with
     its own testable surface.
   - When unclear → catalog what the test reaches for, separate behavior
     from mechanism, present the classification for review.

OUTCOMES:
- Tests compile without importing unexported symbols — the boundary is
  enforced mechanically, not by convention.
- Tests depend on what the package declares (its exports), not how it
  works internally — renaming private functions or reorganizing internals
  doesn't break any test.
- When tests couldn't reach behavior through the public surface, the
  resolution was a design change — not a test-only export.
- Tests exercise the package's behavior without reaching past its
  exports — the surface is sufficient to validate what the package does.

MISAPPLICATIONS:
- Exporting internals solely for tests — `ExportedForTest` functions
  or test-only flags that pollute the public surface to route around
  API gaps.
- Refusing the internal sub-module escape hatch — when complex
  internals genuinely need direct testing, forcing circuitous tests
  that exercise them through awkward public paths instead of
  extracting a testable sub-module.
SKIP WHEN: The package is itself an internal sub-module — it exists
specifically to be directly testable by its parent's tests.
