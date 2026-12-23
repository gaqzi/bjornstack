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
| 16 | Layers | A black-box test file's header says where the cases went and why the file is small. | go.md bb-file-header, cited by go-red, "When you write a black-box test" step 2 |
| 17 | The sociable test is the design | A reader can reconstruct a coordinator's collaborators, the order data flows through them and the errors it handles from its sociable test alone. | testing__unit#excess-tests-signal-mixing |
| 18 | The sociable test is the design | Write the sociable test first when you can. | testing__outside-in-loop#coordinator-tests |
| 19 | The sociable test is the design | For an existing coordinator, write the test from its signature and its collaborators' interfaces only; needing to read the body means the body holds logic to extract. | testing__unit#excess-tests-signal-mixing |
| 20 | Verification in sociable tests | The test verifies the coordinator's output, never the calls it made. | testing__unit#compare-output (wider: a check that every call the test set up was made may run beside the comparison, never in place of it; the owner, 2026-12-07: "we don't accept a test *as working* by call checking alone") |
| 21 | Verification in sociable tests | Mocks are verified implicitly: the expected output is built from the values the mocks return. | testing__unit#compare-output |
| 22 | Verification in sociable tests | Mocks carry no defaults: every response is set in the test, distinctive enough to trace into the output, and a call the test did not stub fails. | testing__unit#double-every-collaborator (stricter than the source: the double refuses the call, including one with other arguments, rather than only leaving the output without its data) |
| 23 | Verification in sociable tests | When effects do not show in the return value, change the design so they become output, such as a returned sequence of events. | testing__unit#compare-output (wider: state a collaborator keeps, such as a repository's records, comes first, through a stateful in-memory double under its compliance suite; the owner, 2026-12-07: "that deserves a fantastic memory implementation that has a test suite shared with the real one") |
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
| 55 | Writing rules | Blank lines separate setup, action and assertion; no section comments. | go.md test-body-sections, cited by go-red, "When you write any test" step 4 |
| 56 | Writing rules | One comparison per test; a test that needs two is missing a field. | whole-object-assertion#assert-complete-object (narrower: its SKIP WHEN still allows field-by-field checks for transforms between unrelated types and types with one or two fields. It stands for that SKIP WHEN's reasons: the properties of a transform between unrelated types read more clearly checked one by one, and a type with one or two fields has no unchecked field for a failure to hide in) |

## Go

Source files: `workflow/skills/test-design/references/go/conventions.md`,
`mocks.md`, `builders.md` and `compliance-tests.md` (bs-hy2p.4). Rows
follow each file's order; "(preamble)" is the text before a file's
first heading. A destination here is a rule id in `languages/go.md`,
in bold. A language-free part already mapped above names its
Strategies row.

### conventions.md

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 1 | (preamble) | Test files match `*_test.go`. | not carried: the go tool builds tests only from such files, so there is nothing to choose |
| 2 | Mapping | The overrides factory is an options function, `defaultCalculator(withTaxRates(x))`. | **test-sut-options** (narrower: only for the code under test; a value built in one test file follows Strategies row 29, and a shared one **builders-a**) |
| 3 | Mapping | A fluent builder is `a.Item().Banana().WithDiscount(d).Build()` in package `test/a`. | **builders-a** |
| 4 | Mapping | A scenario is a builder method, `a.Review().IsValid().IsSaved()`. | **builders-states** (named for the domain state, not with an `Is` prefix, as its Differs says) |
| 5 | Mapping | A scenario in the options form is an option bundle. | not carried: go.md uses options functions only for the code under test, and Strategies row 32 (test-data-builders#named-state-methods) already holds for any factory |
| 6 | Mapping | The whole state is compared with `require.Equal(t, want, got, "expected ...")`. | **test-whole-value** |
| 7 | Mapping | A table is a slice of cases run with `t.Run`, with strategy functions in the case struct. | **test-table** |
| 8 | Mapping | A mock is a `testify/mock` with `.Test(t)`, or a function type. | **coord-doubles** (see Go row 35 for where coord-doubles goes further) |
| 9 | Mapping | A retrying comparison is `require.Eventually`. | **test-eventually** (narrower: only for a black-box test's asynchronous outcome; code whose result depends on time gets a clock, **clock-inject**) |
| 10 | Options function | The options function lives in the test file. | **test-sut-options** |
| 11 | Options function | It is a config struct, an option type `func(*config)` and a loop applying the options over the defaults. | not carried: example code for a function local to one test file; **func-options** gives the production form |
| 12 | Error plus state | A table case for a `(value, error)` result holds `assertError` and `assertResult`, and the body calls both for every case. | **test-table** |
| 13 | Error plus state | The result assertion still compares the whole value, so the pair is the one place two assertions stand in for one comparison. | **test-table**, **test-whole-value** |
| 14 | Error plus state | The example checks a typed error with `require.ErrorIs(t, err, &cart.UnknownTaxRate{})`. | not carried: wrong in Go; **err-is-fresh-pointer** says why and checks with `require.ErrorAs` |
| 15 | Rules | Rule 1: tests are in `package foo_test`; unexported code is tested from an `internal/` package, or as a noted deliberate choice. | **test-pkg** (narrower: no deliberate-choice exit, since Public API Surface Testing has none, as its Differs says) |
| 16 | Rules | Rule 2: the outer test is `Test<Type>_<Method>`, and subtest names are sentences. | **test-names** (wider: a test with no cases goes on with the sentence) |
| 17 | Rules | Rule 2: a subtest name says only what is unique about the case, since the outer name gives the context. | **test-case-names** (narrower: a case name leaves out the type and method, function or feature the outer name starts with, and still states the situation and the outcome, test-names) |
| 18 | Rules | Rule 3: `require.*` over `assert.*`; `assert` only when deliberately collecting independent failures. | **test-require** |
| 19 | Rules | Rule 4: `t.Helper()` comes first in every function that calls `t.Fatal`, `t.Error`, `require.*` or `assert.*`. | **test-helper** |
| 20 | Rules | Rule 5: messages say "expected X to Y", not "should". | **test-messages** |
| 21 | Rules | Rule 5: the message carries the intent, so no section comments are needed. | **test-body-sections** |
| 22 | Rules | Rule 6: a non-deterministic field gets an injected clock or id source. | **clock-inject** (an id source too: "Randomness follows the same order: inject its source") |
| 23 | Rules | Rule 6: when injection is impractical, check the field differs, copy it into the expected value, then compare the whole. | **clock-inject** (narrower: `testing/synctest` is tried before the fallback, and the fallback checks the field was set, not that it changed) |
| 24 | Rules | Rule 7: a raw struct literal where a builder exists is a smell; use the builder or add the missing `With*` method. | **test-whole-value**, **builders-a** |
| 25 | Interface compliance | An interface with several implementations gets one exported suite taking a factory, run from each implementation's test. | **compliance-suite** |

### mocks.md

The preamble only points at SKILL.md's layer rules (Strategies rows 8,
20 and 22) and has no row of its own.

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 26 | Mock Rule 1 | Mock a coordinator's direct collaborators, never a collaborator's own dependencies. | **coord-inject** |
| 27 | Mock Rule 2 | A coordinator has about two tests per collaborator; investigate a count well above that. | not carried: open in bs-tqd (N+1 counting); meanwhile **coord-count** says about N+1, as testing__unit#n-plus-one-tests does |
| 28 | Mock Rule 3 | A coordinator has at most three or four collaborators. | **coord-count** (softer: past four, look for a domain concept that combines some, as its Differs says) |
| 29 | Smell 1: If-statements beyond error handling | In a coordinator the only acceptable `if` is `if err != nil`. | **coord-logic** (wider: a unit whose job is handling a failure may branch on its identity, as its Differs says) |
| 30 | Smell 2: Collaborating with passed-in objects | A coordinator that calls methods on an argument has a hidden collaborator; extract the behaviour into an injected function type. | **coord-logic** (narrower: a method counts only if it needs test cases of its own) |
| 31 | Smell 2: Collaborating with passed-in objects | The extracted behaviour is a standalone function tested on its own; in the coordinator test its double is an inline function returning a distinctive value, checked through the output. | **coord-logic**, **coord-doubles** (the output check is Strategies rows 20-21; see Go row 35) |
| 32 | Smell 3: Global/package-level collaborators | A global dependency is a hidden collaborator; inject it. | **coord-globals** |
| 33 | Smell 3: Global/package-level collaborators | Logging and metrics, and only those, may stay global; a small scope is no reason to keep another. | **coord-globals** (narrower: the logger lives in ctx, not in a global, as its Differs says) |
| 34 | Mock style | A single-method dependency is a function type, and its double an inline function. | **coord-doubles** |
| 35 | Mock style | A `testify/mock` calls `.Test(t)`, so an unexpected call fails instead of panicking. | **coord-doubles** (goes further: it pins counts with `.Once()` or `.Times(n)` and allows `m.AssertExpectations(t)` beside the output comparison, as testing__unit#compare-output does, never in place of it) |
| 36 | Mock style | When raw `.On()` calls hide what a test checks, set the mocks up with a builder; inline mocks do for one or two simple collaborators. | **coord-doubles** |
| 37 | Mock style | The mock builder's `Build(t)` calls `.Test(t)` on every mock. | **coord-doubles** |
| 38 | Mock style | The mock builder reads as a sequence of events: one method per call, named for it, carrying the data the call receives or returns. | **coord-doubles-story** (added) |

### builders.md

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 39 | The `test/a/` package convention | Shared builders live in package `test/a`, so a call reads `a.Review()`. | **builders-a** |
| 40 | Struct and constructor | A builder is a `Builder<Type>` struct holding the value. | not carried: tests call `a.Review()` and never name the struct, so its name changes nothing a test reads |
| 41 | Struct and constructor | The constructor applies the common states, so `a.Review().Build()` is usable as it stands. | **builders-a** |
| 42 | Concern methods | Methods set groups of related fields into a meaningful state, and compose. | **builders-states** (named for the domain state, `Persisted()` rather than `IsSaved()`, as its Differs says) |
| 43 | Concern methods | `IsValid()` sets the validated fields but not the persistence ones; `IsSaved()` sets a static id and timestamps; `IsNotSaved()` clears them. | not carried: which fields a state sets belongs to the domain type; **builders-states** keeps the named states and **builders-ids** the static id |
| 44 | Concern methods | `IsInvalid()` returns a value that fails validation, typically zeroed. | not carried: **builders-states** declares named edge-case variants instead, as its Differs says |
| 45 | Concern methods | A state not written yet starts as a panicking stub. | **builders-a** |
| 46 | `With*` field modifiers | Each field tests customise gets a `With*` method; a raw literal written because one is missing means adding it. | **builders-a**, **test-whole-value** |
| 47 | `Modify()` escape hatch | `Modify(fns ...func(*T))` covers one-off changes. | **builders-a** |
| 48 | `Modify()` escape hatch | `Modify()` used for the same field across several tests becomes a `With*` method. | **builders-modify** (added) |
| 49 | `Build()` | `Build()` takes no `*testing.T` and returns the value. | **builders-a** |
| 50 | No comments on builder methods | Builder methods have no doc comments. | **builders-a**, **doc-comments** |
| 51 | Composing nested builders | A value holding other domain values is built with their builders, and the parent's `With*` method takes built children, `WithContributingCause(a.BoundCause().Build())`. | **builders-a** (the built children: Strategies row 42, test-data-builders#delegate-to-related-builders, "a test that changes one of its fields passes an instance from that builder", which go.md does not restate) |
| 52 | Static UUIDs | Each builder sets its own static UUID. | **builders-ids** |
| 53 | Static UUIDs | A random UUID, when a test needs one, comes from a helper, `a.UUID()`. | **builders-ids** (narrower: a random id is only a test's scope identity on shared infrastructure, never a field default, as its Differs says) |
| 54 | Smell: raw struct literals | A raw struct literal for a type with a builder is a smell; use the builder, adding the `With*` method it lacks. | **test-whole-value**, **builders-a** |
| 55 | Creating a new builder | Steps 1-3 and 7-9: a file `test/a/<entityname>.go`, the struct, a constructor applying the common states, `With*` methods, `Modify()` and `Build()`. | **builders-a** (the struct's name is Go row 40) |
| 56 | Creating a new builder | Steps 4-6 and 10: `IsValid()`, `IsSaved()`, `IsNotSaved()` and, where needed, `IsInvalid()`. | Steps 4-6: **builders-states** (named for the domain state, `Persisted()` rather than `IsSaved()`, as its Differs says; which fields each sets is not carried, as Go row 43 says). Step 10: not carried: **builders-states** declares named edge-case variants instead, as Go row 44 says |

### compliance-tests.md

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 57 | (preamble) | A compliance suite states once that implementations behave the same, and runs against every one. | **compliance-suite** |
| 58 | The pattern | An exported test function takes a factory returning a fresh instance per call, and covers every operation and error case through the interface only. | **compliance-suite** |
| 59 | The pattern | The suite takes a ctx from its caller. | not carried: **compliance-suite** takes no ctx; each scenario uses its own `t.Context()` (**test-ctx**) |
| 60 | Wiring concrete implementations | Each implementation plugs its constructor into the suite in a thin test. | **compliance-suite** |
| 61 | Wiring concrete implementations | An implementation needing infrastructure starts it in its test, with a timeout and cleanup through `t.Cleanup`. | **compliance-suite**, **test-ctx** |
| 62 | Why a factory, not a shared instance | Each scenario calls the factory for a fresh instance, for isolation, parallel safety and a known start. | **compliance-suite** |
| 63 | Standard scenarios to cover | A storage suite covers each declared operation's success and error cases: missing fields, not found, empty, many, ordering, update and removal. | **compliance-suite** (by kind rather than per CRUD operation: success, the contract's errors, returned values not sharing stored state, and the builders' edge cases) |
| 64 | When to use this pattern | Use it for an interface with two or more interchangeable implementations at a boundary; with one, test it directly and extract the suite when the second arrives. | **compliance-suite** (wider: one implementation plus a stateful test double also counts, as its Differs says) |
| 65 | Structure conventions | The suite lives in a `_test.go` file in the interface's package. | not carried: **compliance-suite** puts it in an ordinary file of package `<pkg>test`, since other packages cannot import a `_test.go` file |
| 66 | Structure conventions | The suite is named `<Interface>Test` and groups `t.Run` by operation, then scenario. | **compliance-suite** |
| 67 | Structure conventions | The suite follows the core naming, assertion and builder rules. | **test-names**, **test-whole-value**, **builders-a** |

## Protocols

Source files: `workflow/skills/test-design/SKILL.md` (Procedure,
Self-check), mapped by bs-5rnf.3 in its own subsection, and
`references/review.md`, mapped below. A destination here is a step
of a protocol in `plugin/skills/`, cited as
`<protocol>, "<section>" step N`.

### SKILL.md Procedure and Self-check (bs-5rnf.3)

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 1 | Procedure | Step 1: classify the code under test as a pure function, a coordinator or a wired system; code that is none of these cleanly mixes concerns and is split first. | go-red, "When you start a unit test file" step 2, whose rule has code that does not classify cleanly refactored first; a wired system is go-red's "When you write a black-box test" |
| 2 | Procedure | Step 2: name the state noun, list its fields as inputs and results, and decide flat versus nested groups. | not carried: the state is the compared value, built from builders (go-red, "When you start a unit test file" step 3), and its shape is Strategies rows 41-42 |
| 3 | Procedure | Step 3: write the factories, and an observer or driver only where the layer needs one. | go-red, "When you start a unit test file" step 3; observers and drivers are not carried for Go, as Strategies rows 38 and 40 say |
| 4 | Procedure | Step 4: write the invariant test and make it pass. | go-red, "When a test file's compared value is built from builders" step 1 |
| 5 | Procedure | Step 5: every further test builds from the default with overrides, drives, observes and makes one comparison. | go-red, "When a test file's compared value is built from builders" step 2, and "When you write any test" step 9 |
| 6 | Self-check after writing | Is every solitary unit a pure function with no mock? | go-red, "When the code under test is a computation" step 1 |
| 7 | Self-check after writing | Can every `if` in a coordinator be explained as error handling? | go-red, "When the code under test is a coordinator" step 6, whose rule reads conditionals beyond error checks as computation to extract |
| 8 | Self-check after writing | Could a reader reconstruct the coordinator from its sociable test alone? | go-red, "When the code under test is a coordinator" step 6 |
| 9 | Self-check after writing | Does every mock response come from the test, with no library default? | go-red, "When the code under test is a coordinator" step 1 |
| 10 | Self-check after writing | Is any mock read for its calls, and is the reason written beside it? | go-red, "When the code under test is a coordinator" step 5, whose rule has the reason written beside a read of recorded calls |
| 11 | Self-check after writing | Does the file start with the invariant test? | go-red, "When a test file's compared value is built from builders" step 1 |
| 12 | Self-check after writing | Does any override restate a default? | go-red, "When a test file's compared value is built from builders" step 2: an override that restates a default is not the intended effect |
| 13 | Self-check after writing | Is any expected value computed rather than written? | go-red, "When you write any test" step 3 |
| 14 | Self-check after writing | Does any test need more than one comparison? | go-red, "When you write any test" step 9 |
| 15 | Self-check after writing | Does a factory used from two files still live in one of them? | go-red, "When you start a unit test file" step 3 |

### references/review.md (bs-5rnf.5)

| # | Source heading | Rule | Destination |
|---|---|---|---|
| 1 | Scope | Review a given file, every test file under a given directory, or with no argument the test files the latest diff changed. | not carried: the reviewer is handed one story's diff, so there is no argument to interpret |
| 2 | Scope | For each test file, read the implementation it tests, so the layer classification is checked against the real code. | quality-review, "When you read a unit test the diff adds or changes" step 1 |
| 3 | Scope | Review only changed or added lines; read unchanged code for context and flag a violation only if one stands out. | not carried: quality-review's section headings limit its steps to what the diff adds, changes or removes, so no step repeats it |
| 4 | Evaluate | Classify each test as solitary, sociable or black-box; a solitary test of impure code, or a sociable test with a real collaborator, is a layer violation and the most important finding. | quality-review, "When you read a unit test the diff adds or changes" steps 1-3; the ranking of a layer violation as the most important finding is not carried: the report's form belongs to the reviewer-quality agent (bs-5rnf.8) |
| 5 | Evaluate | Check the state-object rules and the writing rules. | quality-review, "When you read any test the diff adds or changes" steps 1-3; the other state-object and writing rules are not carried here: go-red applies them as it writes the tests (bs-5rnf.3) |
| 6 | Evaluate | Check the language-specific rules from the conventions file. | quality-review, "When you read any test the diff adds or changes" step 2 and "When you read a unit test the diff adds or changes" step 7, which cite the strategy steps behind the go.md rules; the go.md test rules with no such step are not carried here: go-red applies them (bs-5rnf.3), and bs-5rnf.6 places each go.md rule |
| 7 | Evaluate | Report only violations; not every pattern is a violation in every situation. | not carried: the report's form belongs to the reviewer-quality agent that loads quality-review (bs-5rnf.8) |
| 8 | Output | Keep it short: every sentence names a problem or shows the fix. | not carried: the report's form belongs to the reviewer-quality agent (bs-5rnf.8) |
| 9 | Output | List the files reviewed; group violations as Layer, State and Style, each with its rule, `file:line` and the fix; with none, say "No violations found." | not carried: the report's form belongs to the reviewer-quality agent (bs-5rnf.8) |
