---
name: go-red
description: Write failing Go tests. Load only in the test-writer and builder agents.
---
## When an operation in the story has tests, old or just written
1. At a new case, fold its operation's 3+ (sub)tests or rows varying only in
   input or outcome, except a collaborator call's only error test, in a table;
   then do step 2 (parameterized-test-structure#individual-tests-for-few).
2. For each test folded or to go, name failures it catches that the story does
   not drop. If none, remove it; else only if sure its row or, if this story
   wrote it, another test catches each (prune-and-fold#outcome-before-removing).
## When you start a unit test file
1. Use `package foo_test`; reach the code only through exports (go.md test-pkg).
2. Is it computation or coordinator? (testing__unit#classify-code-under-test).
3. Use a builder in `internal/testsetup/a`, else write one in the file; move it
   there once a second file needs it (test-data-builders#single-entry-point).
4. Build the code under test with an options function in the file where a
   builder is more than it needs (go.md test-sut-options).
## When you write or change a builder in `internal/testsetup/a`
1. Write one file per type whose constructor applies the common states, with
   `With*`, `Modify()` and a `Build()` that returns a value (go.md builders-a).
2. Add `With*` for a field `Modify()` sets in two tests (go.md builders-modify).
3. Name a recurring multi-field state for the domain, as `Expired()`, and each
   edge case; one method returns every edge case (go.md builders-states).
## When a test file's compared value is built from builders
1. Write or extend the invariant test, default input against default expected
   value, before any other (whole-object-assertion#prove-default-first).
2. Build `want` with the input's builder, overriding only the intended effect
   (whole-object-assertion#expected-from-same-builder).
3. Default a builder's id to a fixed UUID, never random (go.md builders-ids).
## When you write any test
1. Cover a case no other test covers, writing out only what it needs; test a
   limit at its first and next value, as 2 and 3 (testing#adds-something-new).
2. Only a table's `for` or `f.Add` seeding loops in a test body; move `if`,
   `switch`, `select` to an assertion function or helper (go.md no-test-logic).
3. Expect literals or values you set up, never computed (testing#no-test-logic).
4. Separate setup, action and assertion with blank lines; no comment names a
   section (go.md test-body-sections).
5. Name it subject first, then a sentence, or one per case (go.md test-names).
6. Run 3+ similar cases as a table, every field set; cases needing other setup
   are separate tests (go.md test-table).
7. Derive ctx from `t.Context()`; time out code that can hang (go.md test-ctx).
8. Make every test safe to run in parallel. Black-box tests, each its own fresh
   user or tenant, call `t.Parallel()`; unit and coordinator tests do not by
   default; break only an instance or fake of its own (go.md test-isolation).
9. Compare the whole value once, `require.Equal(t, want, got, "expected ...")`;
   decode what another package encodes first (go.md test-whole-value).
10. Assert with `require`, not `assert` (go.md test-require).
11. Diff protobuf messages with `protocmp.Transform()` (go.md test-protobuf).
12. Check errors with `require.ErrorIs`/`ErrorAs`, or `require.Error` with no
    identity; facts with `ErrorContains` (go.md err-test-identity).
13. Pass `(expected, actual)`; assert with the subtest's `t`; `require` only on
    the test's goroutine (go.md testify-traps).
14. Build times with `time.Date(..., time.UTC)` (go.md test-time).
15. Pass a fixed clock to code that reads the time, falling back in the rule's
    order; never `time.Sleep` (go.md clock-inject).
16. Expect nil if empty unless its contract needs `[]` (go.md nil-slice-want).
17. Give cleanup a ctx from `context.WithoutCancel` (go.md t-context-cleanup).
18. Put a file for a person to read in `t.ArtifactDir()` (go.md test-artifacts).
19. Give two implementations of an interface one suite (go.md compliance-suite).
20. Run a flagged change's test body with the flag off and on (go.md flag-test).
21. Leave the outer test's subject out of a case name (go.md test-case-names).
22. Begin with `t.Helper()` each helper, assertion func or double that can fail
    the test; a setup helper uses `require` and `t.Cleanup` (go.md test-helper).
23. Say in a message what was expected of which call (go.md test-messages).
## When the code under test is a computation
1. Test it with real inputs, no doubles (testing__unit#real-inputs-no-doubles).
2. Add a fuzz test for a function that parses untrusted input (go.md test-fuzz).
## When the code under test is a coordinator
1. Double each direct collaborator, in memory if code relies on state; else set
   all responses, fail any other call (testing__unit#double-every-collaborator).
2. A stateless double checks each non-ctx argument with `t.Errorf`; a table stub
   records them to compare; one method: an inline func (go.md coord-doubles).
3. Aim for a separate error test per call whose failure it checks and one happy
   path, the invariant test if builders apply (testing__unit#n-plus-one-tests).
4. Fail a call to nothing outside the coordinator by input (go.md coord-count).
5. Compare the output with a value built from the responses set up; a call
   check only beside it (testing__unit#compare-output).
6. Rewrite the tests until they alone show the collaborators, the data flow
   and the errors handled (testing__unit#excess-tests-signal-mixing).
7. Test a handler via `ServeHTTP` with an `httptest` recorder (go.md test-http).
8. Where many doubles hide what a test checks, build them with a builder of
   one method per call, chained in call order (go.md coord-doubles-story).
9. Keep a double in its test file; move a stateful one to `internal/testsetup/a`
   once another file needs it, compliance suite passed (go.md doubles-home).
## When you write a black-box test
1. Use `internal/test`, a file per feature; import `internal/testsetup`, not `a`
   or production code, even via it; parse into local structs (go.md bb-package).
2. Start the file with a comment saying where its cases went and why it is
   small, then a blank line before `package` (go.md bb-file-header).
3. Write one happy, one worst-blast-radius unhappy test (go.md proto-bb-budget).
4. Set up state only through the public interface (go.md bb-setup).
5. Run the service's own infrastructure for real (go.md tool-bb-infra).
6. Start it once per package in `TestMain` or `SetupSuite`; seed nothing a test
   changes; never clear it between tests; use `s.Require()` (go.md bb-infra).
7. Wait for an async outcome with `require.Eventually` (go.md test-eventually).
## Guard list
- none
## Not a step
- go.md err-equate-errors: the err-test-identity step checks errors, not cmpopts
