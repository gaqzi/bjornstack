---
name: go-red
description: Writes failing Go tests. Loaded only by the test-writer agent.
disable-model-invocation: true
---
## When you start a unit test file
1. Use `package foo_test`; reach the code only through exports (go.md test-pkg).
2. Classify the code as computation or coordinator
   (testing__unit#classify-code-under-test).
3. Use `test/a`'s builder if one exists; else write one in the file, moving it
   there once a second file needs it (test-data-builders#single-entry-point).
## When a test file's compared value is built from builders
1. Write or extend the invariant test, default input against default expected
   value, before any other (whole-object-assertion#prove-default-first).
2. Build `want` with the input's builder, overriding only the intended effect
   (whole-object-assertion#expected-from-same-builder).
## When you write any test
1. Cover a case no other test covers, writing out only what it needs; test a
   limit at its first and next value, as 2 and 3 (testing#adds-something-new).
2. No loop or conditional in a test body but the `for` over a table's cases;
   an `if` only inside an assertion function (testing#no-test-logic).
3. Write each expected value out, as literals or values the test set up; never
   compute it (testing#no-test-logic).
4. Separate setup, action and assertion with blank lines; no comment names a
   section (go.md test-body-sections).
5. Name it `Test<Type>_<Method>`, each case a sentence (go.md test-names).
6. Run similar cases as a table, every field set; cases that need other setup
   are separate tests (go.md test-table).
7. Derive ctx from `t.Context()`; time out code that can hang (go.md test-ctx).
8. Call `t.Parallel()` where you can; a black-box test works as its own fresh
   user or tenant (go.md test-isolation).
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
16. Expect nil for an empty result unless its contract needs `[]`
    (go.md nil-slice-want).
17. Give cleanup a ctx from `context.WithoutCancel` (go.md t-context-cleanup).
18. Put a file for a person to read in `t.ArtifactDir()` (go.md test-artifacts).
19. Give two implementations of an interface one suite (go.md compliance-suite).
20. Run a flagged change's test body with the flag off and on (go.md flag-test).
## When the code under test is a computation
1. Test it with real inputs, no doubles (testing__unit#real-inputs-no-doubles).
2. Add a fuzz test for a function that parses untrusted input (go.md test-fuzz).
## When the code under test is a coordinator
1. Double every direct collaborator, in memory where the coordinator relies on
   its state; a stateless double has every response set and fails a call not
   set up (testing__unit#double-every-collaborator).
2. A stateless double checks each non-ctx argument with `t.Errorf`; a table
   stub records them for the body to compare; one method: an inline func
   (go.md coord-doubles).
3. Write one error-path test per call whose failure the coordinator checks,
   and one happy path, which is the invariant test where builders apply; N+1
   is guidance (testing__unit#n-plus-one-tests).
4. Fail a call to nothing outside the coordinator by input (go.md coord-count).
5. Compare the output with a value built from the responses set up; a call
   check only beside it (testing__unit#compare-output).
6. Rewrite the tests until they alone show the collaborators, the data flow
   and the errors handled (testing__unit#excess-tests-signal-mixing).
7. Test a handler via `ServeHTTP` with an `httptest` recorder (go.md test-http).
## When you write a black-box test
1. Use its own package, one file per feature, no production import, even via
   `test/a`; parse replies into local structs (go.md bb-package).
2. Start the file with a comment saying where its cases went and why it is
   small, then a blank line before `package` (go.md bb-file-header).
3. Write one happy, one worst-blast-radius unhappy test (go.md proto-bb-budget).
4. Set up state only through the public interface (go.md bb-setup).
5. Run the service's own infrastructure for real (go.md tool-bb-infra).
6. Wait for an async outcome with `require.Eventually` (go.md test-eventually).
## Guard list
- none
## Not a step
- go.md err-equate-errors: the err-test-identity step checks errors, not cmpopts
