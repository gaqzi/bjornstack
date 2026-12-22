---
name: quality-review
description: Review a diff in any language. Load only in the reviewer-quality agent.
---
## When you get a feature diff; on a fix round's diff, skip only this section
1. Plant three mutants per story, so six for two, each changing one production
   line it touched that decides an outcome; a line can take several; replace
   any no input can tell from the original (review-by-experiment#plant-mutants).
2. Run the suite on each alone, then revert it; report each it misses with an
   input no test checks, the story's result and the mutant's
   (review-by-experiment#plant-mutants).
3. Try to break each story claim with inputs you run, then remove; report a
   failure as input / expected / actual (review-by-experiment#break-each-claim).
## When you read any code the diff adds or changes, tests included
1. Flag a function that calls collaborators and also computes in branches, error
   checks aside (compute-or-coordinate#logic-apart-from-collaborators).
2. Flag a coordinator, not start-up or test code, that makes a collaborator,
   reads global state or calls I/O or randomness directly, logs and metrics
   aside (testing__unit#collaborators-received-set-up).
3. Flag a vague name, as `data` (be-your-name#names-that-say-nothing).
4. Flag a name hiding several jobs, as `utils` (be-your-name#overloaded-names).
5. Flag a type made only to carry one function's arguments, unless it names a
   domain thing or a framework needs it (testing__unit#real-inputs-no-doubles).
6. Flag an abstraction made for later cases, with one case today
   (earned-abstraction#single-use-abstraction).
7. Flag a mode flag (earned-abstraction#mode-flags).
8. Flag code that does not follow the codebase's pattern for its situation
   (consistent-beats-correct#inconsistency-forces-investigation).
9. Flag a comment that repeats the code, not a public name's documentation
   (say-it-once#delete-what-code-says).
10. Flag one narrating the change (say-it-once#history-to-commit-or-tracker).
11. Flag a commit that changes behaviour and restructures production code older
    than the story (tidy-or-change#execute-changesets-separately).
## When the diff adds, changes or removes production code other code can use
1. Flag what only tests use (intentionally-public#unexported-need-is-signal).
2. Flag a name that repeats its package's where callers write both, as
   `cart.CartItem` (domain-first-packaging#exports-extend-package-name).
3. Flag a change that breaks callers or implementers the diff leaves as they
   were, as a new required method (grow-dont-break#add-new-alongside-old).
## When the diff has a step that can fail or a value that can be missing
1. Flag a failure or missing value silently swallowed or defaulted, unless the
   story asks for it (fail-early-and-loud#silent-default-substitution).
2. Flag a message without the values (failure-identity#message-for-the-fixer).
3. Flag code, tests aside, that searches a failure's message text
   (failure-identity#compare-identity-not-text).
4. Flag outside errors callers can match (failure-identity#translate-at-entry).
## When the diff handles a time
1. Flag a date or time of day worked out in the zone the value or the machine
   happens to have (utc-computation#compute-in-its-zone).
2. Flag a computation that reads the clock
   (time-in-tests#clock-in-coordination-only).
## When you read any test the diff adds or changes
1. Flag a test that covers no case the others miss, or sets up more than its
   case needs; tests at a limit's first and next value are kept as a pair
   (testing#adds-something-new).
2. Flag field-by-field assertions where one comparison of the whole value
   fits (whole-object-assertion#assert-complete-object).
3. Flag an expected value computed by the test instead of built with the
   input's builder (whole-object-assertion#expected-from-same-builder).
## When the diff adds a case (test, subtest or table row) of an operation
1. Count its old cases too, but none that alone makes a given collaborator call
   fail; flag 3+, one new, that differ only in input or outcome, unless all are
   in one table (parameterized-test-structure#individual-tests-for-few).
## When you read a unit test the diff adds or changes
1. Read the code it tests and classify that code as a computation or a
   coordinator (testing__unit#classify-code-under-test).
2. Flag a computation test with a double (testing__unit#real-inputs-no-doubles).
3. Flag a coordinator test that keeps a real direct collaborator
   (testing__unit#double-every-collaborator).
4. Flag a check that calls were made where it stands for an output or effect;
   also flag compared recorded calls with no note on why a design change was
   not reasonable (testing__unit#compare-output).
5. Flag a repository write checked by its calls, not by the end state of a fake
   that passes the repository's compliance suite (testing__unit#compare-output).
6. Flag a double without state that answers a call the test did not set up
   (testing__unit#double-every-collaborator).
7. Flag a mock-framework double of a single-method dependency where a plain
   function would do (testing__unit#double-every-collaborator).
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
2. Flag a fix without a test at the lowest layer that could have caught the bug,
   if one below the black-box layer could (testing#escaped-bug-lowest-layer).
## Guard list
- none
## Not a step
- none
