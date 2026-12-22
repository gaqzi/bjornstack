---
name: quality-review
description: Review a Go diff. Load only in the reviewer-quality agent.
---
## When a story's diff is handed to you
1. Plant three mutants, each a one-line change to a production line the diff
   touched that decides an outcome; run the suite on each; report each it
   misses as input / expected / actual (review-by-experiment#plant-mutants).
2. Before you report, replace a mutant that no input can tell from the
   original (review-by-experiment#plant-mutants).
3. Give as input one no test covers on which the mutant and the story differ,
   as expected the story's result, as actual the mutant's
   (review-by-experiment#plant-mutants).
4. Try to break each claim of the story with a concrete input; run it,
   remove it, and report each failure as input / expected / actual
   (review-by-experiment#break-each-claim).
5. Revert every mutant before you report, so the diff is unchanged
   (review-by-experiment#plant-mutants).
## When you read any test the diff adds or changes
1. Flag a test that covers no case the others miss, or sets up more than its
   case needs; tests at a limit's first and next value are kept as a pair
   (testing#adds-something-new).
2. Flag field-by-field assertions where one comparison of the whole value
   fits (go.md test-whole-value).
3. Flag an expected value computed by the test instead of built with the
   input's builder (whole-object-assertion#expected-from-same-builder).
## When the diff adds a case (test, subtest or table row) of an operation
1. Skip each case that alone in the suite makes a given collaborator call fail;
   of the rest, flag 3+ differing only in input or outcome, one new, unless all
   in one table (parameterized-test-structure#individual-tests-for-few).
## When you read a unit test the diff adds or changes
1. Read the code it tests and classify that code as a computation or a
   coordinator (testing__unit#classify-code-under-test).
2. Flag a computation test that uses a test double
   (testing__unit#real-inputs-no-doubles).
3. Flag a coordinator test that keeps a real direct collaborator
   (testing__unit#double-every-collaborator).
4. Flag a call check such as `AssertExpectations` that stands for an output
   or effect; also flag compared recorded calls with no note on why a design
   change was not reasonable (testing__unit#compare-output).
5. Flag a test that checks a repository write by its calls; it should compare
   the end state of an in-memory fake that passes the repository's compliance
   suite (testing__unit#compare-output).
6. Flag a double without state that answers a call the test did not set up
   (testing__unit#double-every-collaborator).
7. Flag a testify mock of a single-method dependency; its double is an inline
   function (go.md coord-doubles).
## When you read a higher-layer test the diff adds or changes
1. Flag one that only re-proves a rule a unit test covers; one happy and one
   unhappy path, a path no lower layer reaches, and an escaped bug's test
   stay (testing#push-tests-down).
2. Flag each error case in a black-box suite beyond its one unhappy path,
   except an escaped bug's test (testing#budget-each-layer).
## When the diff removes a test or table row, or folds a test
1. Unless the story drops the behaviour it checked, flag it if any failure it
   caught is caught by no test left after the diff, or you cannot tell from
   reading those left (prune-and-fold#outcome-before-removing).
2. Unless the story drops its path, flag a removed higher-layer test that is an
   escaped bug's, or whose path (happy and unhappy are two) no other one runs,
   even if unit tests cover its rules (testing#push-tests-down).
## When the story fixes a bug that escaped the tests
1. Flag a fix whose bug is not proven, as a rule, by a black-box test of what
   the user did (testing#escaped-bug-lowest-layer).
2. Flag a fix without a test at the lowest layer that could have caught the
   bug, where a layer below the black-box one could
   (testing#escaped-bug-lowest-layer).
## Guard list
- none
## Not a step
- none
