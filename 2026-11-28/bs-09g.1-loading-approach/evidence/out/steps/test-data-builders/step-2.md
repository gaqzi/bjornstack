# Test Data Builders, step step-2
TENET: Highlight the Difference

2. Organize all builders under a single, well-named entry point per
   project. The entry point provides discoverability — all available
   builders in one place — and the composition reads as a sentence
   describing the test's data: "a user, persisted, with email X."
   - Test doubles (Unit Testing step 3.3) stay in their test file.
     Each consumer depends only on the operations it calls, so its
     double is a few lines, often a single function. Copying one is
     fine.
   - The exception is a stateful double: one for a collaborator the
     code under test calls more than once, where a later call's
     result depends on an earlier one (marks a message read, then
     fetches unread). Fetching, then marking what was fetched, is not
     stateful: no call's result depends on another.
   - A stateful double implements the interface the real
     implementation provides, and lives under the same entry point
     once a second test file in that interface's domain needs it, or
     from the first test outside that domain. It moves only once it
     passes that interface's compliance suite (per Compliance Test
     Suites), since tests in other domains rely on it without
     reading it.
   - Before writing a stateful double, look under the entry point,
     then search the test files for a double standing in for the
     same real implementation. One found in another test file moves
     now; don't copy it.
