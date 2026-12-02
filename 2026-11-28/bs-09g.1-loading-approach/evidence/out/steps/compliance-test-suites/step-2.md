# Compliance Test Suites, step step-2
TENET: No Shared Fate

2. Write a shared test function alongside the interface definition,
   parameterized by a factory. The factory creates a ready-to-use
   implementation with isolated state per call. The test function
   exercises the interface's behavioral contract — what the interface
   promises, not how any implementation fulfills it.
   - Good: no call sees or changes state any other call writes; such
     as a fresh in-memory instance per call, or a shared database
     scoped to a namespace unique to that call.
