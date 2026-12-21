# Strategy index

A strategy's file is whole/<strategy>.md; its rationale is rationale/<strategy>.md; the tenets are in tenets/.

# Splitting and naming the code

## domain-first-packaging
Domain-First Packaging. Applies when: The design splits code into packages or modules, names them, or decides where a type or an export lives.

## intentionally-public
Intentionally Public. Applies when: The design decides what a package exports.

## earned-abstraction
Earned Abstraction. Applies when: The design adds an abstraction, shared helper, library or dependency that more than one consumer would use.

## say-it-once
Say It Once. Applies when: Comments or documentation are written next to code whose names may already say the same.

## recorded-old-forms
Recorded Old Forms. Applies when: The code keeps an old form on purpose while a better form exists elsewhere in the codebase.

# Data, outside systems and time

## boundary-communication
Boundary Communication. Applies when: More than one part reads, writes or changes the same data, such as a file, a table or a mark in an outside system.

## scrub-on-entry
Scrub on Entry. Applies when: Data from outside the service, such as a request, an API response or a file, enters it and the code acts on its fields.

## failure-identity
Failure Identity. Applies when: The design decides how a failure reaches callers, and some caller handles one failure differently from others.

## grow-dont-break
Grow Don't Break. Applies when: A change alters a contract a consumer already depends on: an API, a file format, a stored schema or an interface.

## utc-computation
UTC Computation. Applies when: The code turns a time into a date, a week or a time of day, keeps a time that arrived from elsewhere, shows a time to people, or measures elapsed time.

# Cutting the work

## thin-vertical-slice
Thin Vertical Slice. Applies when: A feature someone will use is being planned or cut into stories or slices.

## flag-your-changes
Flag Your Changes. Applies when: A change reaches users before it is finished, or must be released gradually or switched off.

## tidy-or-change
Tidy or Change. Applies when: A behaviour change needs structural preparation or cleanup around it.

# Testing

## testing
Test Layer Selection. Applies when: Tests are being planned for a feature: which layers to use, what each layer verifies, and what the first test is.

## testing__black-box-integration
Black Box Integration Testing. Applies when: Tests reach a service or program from outside, through its HTTP endpoints, its pages in a browser or its commands, with what lies outside it stood in for.

## testing__web-ui
Web Page Test Layers. Applies when: Tests are being planned for a web page: which run in a real browser and which are unit rows, and what a story adds to each.

## testing__unit
Unit Testing. Applies when: Code computes on data or calls collaborators, and its unit tests are planned.

## testing__contract
Contract Testing. Applies when: The service depends on, or provides, an API owned by another team or party.

## testing__outside-in-loop
Outside-In Development Loop. Applies when: New feature behaviour is built test-first.

## time-in-tests
Time in Tests. Applies when: Tests cover a decision or behaviour that depends on the current time or on the age of data.

## isolated-test-execution
Isolated Test Execution. Applies when: Tests share real infrastructure, such as a database, cache, queue or directory, and must not see each other's data.

## compliance-test-suites
Compliance Test Suites. Applies when: An interface at a boundary has two or more implementations, or a stateful test double, that must behave the same.

## test-data-builders
Test Data Builders. Applies when: Tests build domain objects with many fields, in more than one test file.

## parameterized-test-structure
Parameterized Test Structure. Applies when: Three or more test cases exercise the same operation with different inputs.

## public-api-surface-testing
Public API Surface Testing. Applies when: Tests are placed relative to a package: through its exported symbols or inside it.

## whole-object-assertion
Whole-Object Assertion. Applies when: A test checks the result of an operation that returns or changes a structured object.

# Tenets

- tenets/design-for-replay.md: Design for Replay
- tenets/compute-or-coordinate.md: Compute or Coordinate
