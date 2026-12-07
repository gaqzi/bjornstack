# Where test-design's rules went

workflow's test-design skill leaves workflow (bs-5sz7). This file holds
one row per rule it states: where the rule now lives in bjornstack, or
why it was not carried.

Rules are read from the workflow repo (skills--private) at commit
6614cf315bd6ced0b3b9509d13947380512b2cd2. Every source below is in that
commit, so a row can be checked against the text it came from.

A destination is a strategy step cited as `<stem>#<id>` (the file
`strategies/<stem>.md`, step id `<id>`), a protocol step, or
"not carried: <reason>". Each story that moves rules fills its own
section; no story edits another's.

## Strategies

Source file: `workflow/skills/test-design/SKILL.md`. Language-free
rules under Layers, The sociable test is the design, The state object
and Writing rules (bs-hy2p.3). The skill's Procedure, Self-check and
Reviewing sections go to the protocols, in their own section.

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 1 | Layers | A behaviour is tested in the lowest layer that can observe it. | testing#push-tests-down |
| 2 | Layers | A higher-layer test that only re-proves a lower-layer rule is removed. | testing#push-tests-down |
| 3 | Layers | Unit tests are written whether or not a story lists them; the rules beneath a story go to the unit layers. | testing__outside-in-loop#coordinator-tests, testing__outside-in-loop#computation-collaborators-demand |
| 4 | Layers | A solitary unit is a pure function: inputs are arguments, the result is the return value, nothing else is read or changed. | testing__unit#classify-code-under-test, testing__unit#collaborators-received-set-up (narrower: testing__unit#cover-input-space still lets a computation test check a side effect. It stands because testing__unit classifies code by collaborators, not purity (step 1): a function that only changes a value passed to it, such as a list sorted in place, calls no collaborator, so its test still needs no double; it passes the value in and compares it afterwards) |
| 5 | Layers | Rules, calculations, validation, formatting and decisions are tested as solitary units, where most tests go. | testing#layer-by-what-you-verify, testing#push-tests-down |
| 6 | Layers | Code that needs state, time, randomness, I/O or other objects is a coordinator, not a solitary unit. | testing__unit#collaborators-received-set-up, time-in-tests#clock-in-coordination-only, whole-object-assertion#deterministic-fields |
| 7 | Layers | A function that would need a mock to be tested has its logic extracted into pure functions until only coordination remains. | testing__unit#classify-code-under-test, testing__unit#excess-tests-signal-mixing |
| 8 | Layers | A sociable unit test mocks all of a coordinator's direct collaborators. | testing__unit#double-every-collaborator |
| 9 | Layers | A sociable test checks data flow and error handling. | testing__unit#n-plus-one-tests, testing__unit#compare-output |
| 10 | Layers | A sociable test has roughly two cases per collaborator. | not carried: bjornstack's coordinator budget, testing__unit#n-plus-one-tests, stands; the open rule on test counts is bs-5rnf.2 |
| 11 | Layers | A sociable test proves intent, not that the real objects honour it; only the black-box layer catches a mock encoding a wrong assumption. | not carried: this is the reason the black-box layer exists, not a step; testing#start-from-walking-skeleton already requires that layer |
| 12 | Layers | A sociable test with real collaborators is a slow duplicate of the solitary tests and still cannot prove the wiring. | testing__unit#double-every-collaborator |
| 13 | Layers | A black-box test drives the real entry point with the real wiring; nothing inside the code is replaced. | testing__black-box-integration#enter-through-public-interface, testing__black-box-integration#real-inside-stub-outside |
| 14 | Layers | Third-party services are stubbed only at the network boundary, so the code still makes the real call. | testing__black-box-integration#real-inside-stub-outside |
| 15 | Layers | One black-box test per visual state, interaction path and persistence rule. | not carried: bjornstack's black-box budget, testing__black-box-integration#one-happy-one-unhappy, stands; the open rule on test counts is bs-5rnf.2 |
| 16 | Layers | A black-box test file's header says where the cases went and why the file is small. | not carried here: a test file's layout, for the Go test-writer protocol (bs-5rnf.3) |
| 17 | The sociable test is the design | A reader can reconstruct a coordinator's collaborators, the order data flows through them and the errors it handles from its sociable test alone. | testing__unit#excess-tests-signal-mixing |
| 18 | The sociable test is the design | Write the sociable test first when you can. | testing__outside-in-loop#coordinator-tests |
| 19 | The sociable test is the design | For an existing coordinator, write the test from its signature and its collaborators' interfaces only; needing to read the body means the body holds logic to extract. | testing__unit#excess-tests-signal-mixing |
| 20 | Verification in sociable tests | The test verifies the coordinator's output, never the calls it made. | testing__unit#compare-output (wider: a check that every call the test set up was made may run beside the comparison, never in place of it; the owner, 2026-12-07: "we don't accept a test *as working* by call checking alone") |
| 21 | Verification in sociable tests | Mocks are verified implicitly: the expected output is built from the values the mocks return. | testing__unit#compare-output |
| 22 | Verification in sociable tests | Mocks carry no defaults: every response is set in the test, distinctive enough to trace into the output, and a call the test did not stub fails. | testing__unit#double-every-collaborator (stricter than the source: the double refuses the call, including one with other arguments, rather than only leaving the output without its data) |
| 23 | Verification in sociable tests | When effects do not show in the return value, change the design so they become output, such as a returned sequence of events. | testing__unit#compare-output |
| 24 | Verification in sociable tests | Reading a mock's recorded calls is the last resort, with the reason written beside the read. | testing__unit#compare-output |
| 25 | The state object | Describe the whole state under test as one value, built from a default with overrides and compared in one assertion. | whole-object-assertion#assert-complete-object, test-data-builders#builders-for-input-and-expected |
| 26 | The state object | Design code so its state reads as one value; when it cannot, fix the design rather than skip the pattern. | whole-object-assertion#assert-complete-object |
| 27 | The state object | A scalar result, an interaction test's state and a coordinator's output are each the one compared value. | whole-object-assertion#assert-complete-object, testing__unit#compare-output |
| 28 | Factories | One factory per state, named for the concept, never `state`, `helpers`, `utils` or `fixture`. | test-data-builders#builder-per-domain-type |
| 29 | Factories | A factory needed by one test file is a function in that file returning the default with overrides applied. | test-data-builders#single-entry-point (narrower: a type built in only one test stays inline, unless it is nested in a value another builder constructs (test-data-builders#delegate-to-related-builders), per that strategy's SKIP WHEN and its Premature extraction misapplication. It stands because with one test no shared default exists for other tests to differ from: that test spells every field out (whole-object-assertion#expected-from-same-builder), and a factory pays off only once tests repeat those fields) |
| 30 | Factories | Builders for objects several test files need live under one namespace, the one place to find how to build any object. | test-data-builders#single-entry-point |
| 31 | Factories | A factory moves to the shared namespace the moment a second test file needs it, not before. | test-data-builders#single-entry-point |
| 32 | Factories | A scenario is a factory built on another with its own overrides, named for the scenario, never for what a test checks. | test-data-builders#named-state-methods |
| 33 | Factories | The default is only the scenario the invariant test pins. | whole-object-assertion#prove-default-first |
| 34 | Factories | Builder setters share the `with` prefix, so they read as a sentence and stand apart from scenarios and accessors. | test-data-builders#named-modifiers |
| 35 | Observers and drivers | When the subject's state is not already a comparable value, such as a page, a process or a store, an observer reads it into the factory's shape. | whole-object-assertion#assert-complete-object |
| 36 | Observers and drivers | A class whose state cannot be read as one value is a design smell, not a reason for an observer. | whole-object-assertion#assert-complete-object |
| 37 | Observers and drivers | A driver applies the input fields through the real interface, so one value both drives and describes a test. | whole-object-assertion#assert-complete-object |
| 38 | Observers and drivers | Name observers and drivers for what they do in context, in the language's idiom. | not carried for Go: go.md has no observers or drivers to name; Node and Python: bs-hy2p.5 |
| 39 | Observers and drivers | Round floats to a fixed precision in the observer so plain equality works. | **test-whole-value** for Go (compare floats within a tolerance, then copy); Node and Python: bs-hy2p.5 |
| 40 | Observers and drivers | A function with several parameters needs no driver: a factory returns the arguments and the call spreads them. | not carried for Go: Go cannot spread a value into several arguments; the wrapper half is testing__unit's MISAPPLICATION "A wrapper made for one call"; Node and Python: bs-hy2p.5 |
| 41 | Shape rules | Keep the state flat where possible, so any one field can be overridden alone. | not carried: bjornstack builds domain objects; a compared value of several parts nests their builders (test-data-builders#delegate-to-related-builders), and a single field is overridden alone through test-data-builders#named-modifiers |
| 42 | Shape rules | Every nested group gets its own factory; an override is one level deep and never a nested literal. | test-data-builders#delegate-to-related-builders, test-data-builders#named-modifiers |
| 43 | Shape rules | An override that restates a default value means a factory is missing. | test-data-builders#named-modifiers (holds for one-file builders too, test-data-builders#single-entry-point; narrower: except a time the test is about, Time in Tests step 1. It stands because the override says what the test is about: a test whose subject is a time, such as an age, sets that time itself rather than rely on a default it does not show (Time in Tests, Rationale, cross-reference to Test Data Builders: a test whose subject is age "sets the time on the builder itself ... rather than relying on the builder's default")) |
| 44 | Shape rules | Expected values are literals, never derived; a helper computing them reimplements the code under test. | whole-object-assertion#expected-from-same-builder (narrower: an override may also be a value the test itself set up, such as an input, a double's response or a value captured per whole-object-assertion#deterministic-fields. It stands because none of these is computed from the inputs, so none reimplements the code under test; a captured value is checked as that step says before it is used) |
| 45 | Shape rules | State not on the surface (URL, storage, emitted events, recorded calls) is a nested group of the compared value. | whole-object-assertion#assert-complete-object, testing__unit#compare-output |
| 46 | Shape rules | Non-deterministic fields get their source injected; normalising both sides is the fallback. | whole-object-assertion#deterministic-fields |
| 47 | The invariant test | The first test in every file shows that a default construction or call equals the default, against the real code, before any other test. | whole-object-assertion#prove-default-first (narrower: only where the compared value is built from builders, and not under that strategy's SKIP WHEN. It stands because the invariant test proves the default that other tests' overrides differ from: without builders each test spells out every field (whole-object-assertion#expected-from-same-builder), so no test's data differs from a default, and under the SKIP WHEN tests may check chosen fields, so there is no default expected value for a default call to equal) |
| 48 | The invariant test | In a sociable test the invariant is the happy path, every collaborator answering its configured response. | whole-object-assertion#prove-default-first |
| 49 | Tables | Several instances of one behaviour go in a table of name, inputs and expected state, looped through one body. | parameterized-test-structure#define-every-field, parameterized-test-structure#one-test-body |
| 50 | Tables | Three or more similar cases make a table; fewer are individual tests. | parameterized-test-structure#individual-tests-for-few |
| 51 | Tables | Every row sets every column. | parameterized-test-structure#define-every-field |
| 52 | Tables | A row's expected state is still built from a factory with overrides; every column does not mean every default field. | parameterized-test-structure#define-every-field |
| 53 | Writing rules | Test names are sentences describing the situation and the outcome. | parameterized-test-structure#every-test-named-branch-free |
| 54 | Writing rules | No conditionals in a test body; vary the data, or an assertion function carried by the case. | parameterized-test-structure#every-test-named-branch-free, parameterized-test-structure#one-test-body, parameterized-test-structure#encode-assertion-difference |
| 55 | Writing rules | Blank lines separate setup, action and assertion; no section comments. | not carried here: a test file's layout, for the Go test-writer protocol (bs-5rnf.3) |
| 56 | Writing rules | One comparison per test; a test that needs two is missing a field. | whole-object-assertion#assert-complete-object (narrower: its SKIP WHEN still allows field-by-field checks for transforms between unrelated types and types with one or two fields. It stands for that SKIP WHEN's reasons: the properties of a transform between unrelated types read more clearly checked one by one, and a type with one or two fields has no unchecked field for a failure to hide in) |
