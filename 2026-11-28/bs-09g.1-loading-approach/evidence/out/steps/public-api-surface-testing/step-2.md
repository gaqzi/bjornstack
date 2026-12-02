# Public API Surface Testing, step step-2
TENET: Be Your Name

2. When a test can't exercise behavior through the public surface,
   classify what it needs to reach:
   - The behavior belongs in the package's contract but isn't exported →
     the surface is too narrow. Widen it.
   - State setup with no public path → add a construction or
     configuration entry point.
   - Complex internal algorithm → extract to an internal sub-module with
     its own testable surface.
   - When unclear → catalog what the test reaches for, separate behavior
     from mechanism, present the classification for review.
