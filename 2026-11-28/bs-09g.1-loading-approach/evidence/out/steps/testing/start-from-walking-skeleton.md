# Test Layer Selection, step start-from-walking-skeleton
TENET: Don't Fly Blind

1. Start from the walking skeleton. The first test for a new feature or
   boundary proves the path works end-to-end — a request enters through
   its public interface, passes through coordination, and produces a
   result. This is a black box integration test.
   - Good: the test enters through the public interface and reaches a
     result through the real wiring; such as an HTTP request to an API,
     or a command run against a CLI.
