---
name: generic-red
description: Write failing tests in a language with no checklist of its own. Load only in the test-writer agent.
---
## When an operation in the story has tests, old or just written
1. Make one table of a new case and its operation's old tests or rows once they
   are 3+ varying only in input or outcome, bar a collaborator call's only error
   test; then do step 2 (parameterized-test-structure#individual-tests-for-few).
2. For each test folded or to go, name failures it catches that the story does
   not drop. If none, remove it; else only if sure its row or, if this story
   wrote it, another test catches each (prune-and-fold#outcome-before-removing).
## When you start a unit test file
1. Reach the code only through what its module offers its callers
   (public-api-surface-testing#tests-outside-package).
2. Is it computation or coordinator? (testing__unit#classify-code-under-test).
3. Use the project's shared builder, else write one in the file; move it to the
   shared place once a second file needs it
   (test-data-builders#single-entry-point).
## When you write or change a shared builder
1. Name it for its type; give every field a valid, realistic default, built
   fresh on each call (test-data-builders#builder-per-domain-type).
2. Set one field by a named modifier with the shared prefix, a one-off mix by a
   mutation function (test-data-builders#named-modifiers).
3. Name a recurring multi-field state for the domain, as "expired"
   (test-data-builders#named-state-methods).
4. Name each edge case; one call returns them all
   (test-data-builders#declare-edge-cases).
## When a test file's compared value is built from builders
1. Write or extend the invariant test, default input against default expected
   value, before any other (whole-object-assertion#prove-default-first).
2. Build the expected value with its own type's builder, overriding only the
   intended effect (whole-object-assertion#expected-from-same-builder).
## When you write any test
1. Cover a case no other test covers, writing out only what it needs; test a
   limit at its first and next value, as 2 and 3; the value before, 1, is a case
   of its own (testing#adds-something-new).
2. Only a table's loop runs in a test body; put a conditional, or a check that
   varies by row, in an assertion function; expect literals or values you set
   up, never computed (testing#no-test-logic).
3. Compare the whole value once, not field by field
   (whole-object-assertion#assert-complete-object).
4. Name each test and row as a sentence: the situation and what is expected
   (parameterized-test-structure#every-test-named-branch-free).
5. Set every field in every row of a table
   (parameterized-test-structure#define-every-field).
6. Where a value differs per run, as an id, pass in a fixed one; only if code
   you do not own makes it, check the real one, then copy it into the expected
   value (whole-object-assertion#deterministic-fields).
7. Check a failure by its identity, where it has one, and by the facts in its
   message, never its wording (failure-identity#test-identity-and-facts).
8. Give two implementations of an interface, a fake that keeps state included,
   one suite (compliance-test-suites#two-implementations-one-contract).
9. Test a flagged change with the flag off and on
   (flag-your-changes#wire-behind-flag-off).
## When the code under test depends on the time
1. Pass a decision its times as data. Else date data of some age years away,
   give a coordinator that reads the clock a fixed one, and move a clock only
   to show time passing (time-in-tests#how-tests-get-times).
2. Where it turns a time into a date or a time of day, use one time from a zone
   east of its own and one from the west, each on another date there
   (utc-computation#test-east-and-west).
## When the code under test is a computation
1. Test it with real inputs, no doubles; if it takes much more than it uses, or
   a type made for this one call, also say in your reply what to pass instead
   (testing__unit#real-inputs-no-doubles).
## When the code under test is a coordinator
1. If it branches on more than a failed or closed check or a flag, or has a
   transform needing its own cases, don't test it: name the rule to extract and
   pass in, return `NEEDS_STRUCTURE` (testing__unit#excess-tests-signal-mixing).
2. If it makes a collaborator, reads a global, or calls a clock, I/O, random or
   branching domain code not passed in, bar logs or metrics, don't patch or test
   it: name it, `NEEDS_STRUCTURE` (testing__unit#collaborators-received-set-up).
3. Past four collaborators, look for a domain concept that joins some of them;
   if one does, name it in your reply (testing__unit#list-direct-collaborators).
4. Double each direct collaborator, in memory if code relies on state; else set
   all responses, fail any other call (testing__unit#double-every-collaborator).
5. Aim for a separate error test per call whose failure it checks and one happy
   path, the invariant test if builders apply (testing__unit#n-plus-one-tests).
6. Compare the output with a value built from the responses set up; a call
   check only beside it (testing__unit#compare-output).
## When you write a black-box test
1. Enter, and set up state, only through the public interface
   (testing__black-box-integration#enter-through-public-interface).
2. Write one happy, one worst-blast-radius unhappy test per feature boundary;
   for a web page, keep to the budget your agent file gives
   (testing__black-box-integration#one-happy-one-unhappy).
3. Run what deploys with the service for real; stub the rest at the network
   (testing__black-box-integration#real-inside-stub-outside).
4. Give each test its own fresh user or tenant; assume no empty store
   (testing__black-box-integration#scope-data-per-test).
5. Keep one file per feature
   (testing__black-box-integration#organize-by-feature).
## Guard list
- none
## Not a step
- none
