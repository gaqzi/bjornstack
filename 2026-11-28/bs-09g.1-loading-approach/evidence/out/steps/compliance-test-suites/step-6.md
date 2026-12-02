# Compliance Test Suites, step step-6
TENET: No Shared Fate

6. Test implementation-specific behavior separately. Behavior beyond
   the interface contract — performance characteristics, storage-
   specific behavior, migration compatibility — lives in the
   implementation's own test file, not the compliance suite. If a
   consumer can observe it through the interface, it is contract even
   when storage causes it: a reordered list or truncated precision
   belongs in the compliance suite.
