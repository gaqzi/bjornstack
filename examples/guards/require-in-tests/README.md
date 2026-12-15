# require-in-tests

A go/analysis analyzer for where testify's two packages belong: it
reports `assert` in test code and `require`, `t.Fatal` or `t.FailNow`
in code that is not the test's own, such as a double. Catalog rows
`b-require-in-tests` and `b-testify-in-doubles`, build order 18, in
`docs/guards/go-catalog.md`.

## Rules enforced

- `languages/go.md`, rule **test-require**, under "Tooling": assert
  with `require`; use `assert` only when a test deliberately collects
  independent failures.
- `languages/go.md`, rule **coord-doubles**, under "Unit tests and
  coordinators": a double reports with `assert.Equal` or `t.Errorf`,
  never `require` or `t.Fatal`, since the code may call it on another
  goroutine.
- `languages/go.md`, rule **testify-traps**, under "Go pitfalls":
  `require.*`, `t.Fatal` and `t.FailNow` work only on the test's own
  goroutine.

## What it reports

Only in `_test.go` files. Each function body is one of two kinds:

- **Test code**: a function or func literal with a `*testing.T`, `B` or
  `F` parameter: a test, a `t.Run` callback, an assertion function in a
  table, a helper. A call into `github.com/stretchr/testify/assert`
  (functions, or methods of `assert.New(t)`) is reported.
- **Not the test's own code**: a func literal inside test code with no
  testing parameter (an inline double, a `go func()`, a
  `require.Eventually` condition, an `EventuallyWithT` callback), or a
  method declared in a test file (a struct double). A call into
  `github.com/stretchr/testify/require`, or `Fatal`, `Fatalf`,
  `FailNow` on a `testing` type, is reported, unless its first
  argument is the `*assert.CollectT` of an `EventuallyWithT` callback.

Left alone: methods on a type with a `T()` method (testify suites),
`TestMain`, functions in non-test files, `assert.New` and
`require.New` themselves.

## Protocol handoff

- **Rule ids:**
  - b-require-in-tests: `languages/go.md` test-require § Tooling.
  - b-testify-in-doubles: `languages/go.md` coord-doubles § Pattern
    mappings > Unit tests and coordinators; testify-traps § Go
    pitfalls.
- **Guard covers:**
  - b-require-in-tests: `assert` called in any function in a test file
    that takes a `*testing.T`, `B` or `F`: tests, `t.Run` callbacks,
    assertion functions and helpers.
  - b-testify-in-doubles: `require`, `Fatal`, `Fatalf` and `FailNow` in
    inline and struct doubles, goroutines, `Eventually` conditions and
    `EventuallyWithT` callbacks (except on the `*assert.CollectT`).
- **Protocol keeps:**
  - b-require-in-tests: a test that deliberately collects independent
    failures with `assert`, by nolint; suite methods, left to
    b-bb-suite-require.
  - b-testify-in-doubles: a named helper with no testing parameter that
    calls `require` on a package-level `t`; doubles declared in non-test
    files, such as a shared fake in a `testutil` package.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/require-in-tests ./bad/...
go run ./cmd/require-in-tests ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/require-in-tests/bad/signup_test.go:18:3: require.Equal outside the test's own code (a double, goroutine or Eventually condition): report with assert or t.Errorf (coord-doubles)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/require-in-tests/bad/signup_test.go:24:2: assert.NoError in test code: use require, or //nolint with the reason the failures are collected (test-require)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac354aefa6cb61250/examples/guards/require-in-tests/bad/signup_test.go:25:2: assert.Equal in test code: use require, or //nolint with the reason the failures are collected (test-require)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/require-in-tests/analyzer`.
The testdata uses stub `assert` and `require` packages under
`analyzer/testdata/src/github.com/stretchr/testify/`, since
analysistest loads testdata in GOPATH mode; `bad/` and `good/` use the
real testify v1.12.1.

## Known false positives and negatives

- False positive: a test that deliberately collects independent
  failures with `assert` is reported. That is the rule's one exception
  and needs `//nolint:requireintests // <why>`; no code shows the
  intent.
- False positive: a func literal with no testing parameter that the
  test itself calls on its own goroutine (`check := func() {
  require.NoError(t, ...) }; check()`) is reported as a double. Give it
  a `t *testing.T` parameter, as an assertion function has.
- False negative: a named helper in a test file with no testing
  parameter that calls `require` with a package-level `t` is not seen.
- False negative: suite methods are skipped entirely, so `s.Equal`
  versus `s.Require().Equal` is not checked here (catalog row
  `b-bb-suite-require` and testifylint `suite-extra-assert-call` own
  that).
- False negative: a double defined in a non-test file (a shared fake in
  a `testutil` package) is not checked.
- Overlap: testifylint's `go-require` also reports `require` in
  goroutines and HTTP handlers; this analyzer adds inline and struct
  doubles and `Eventually` conditions.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("requireintests", New)` with `BuildAnalyzers`
returning `analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo`; list
`example.com/guards/require-in-tests/plugin` in `.custom-gcl.yml`;
enable `requireintests` under `linters.settings.custom` with `type:
module`. Not run for this analyzer.

## Tried / didn't work

- The catalog row for `b-testify-in-doubles` exempts func literals
  passed to `require.Eventually`. testify v1.12.1 runs the condition in
  a new goroutine (`go checkCond()` in `assert.Eventually`), so a
  `require` there calls `t.FailNow` off the test's goroutine, the case
  testify-traps forbids. The analyzer reports it instead of exempting
  it.
- The catalog's `b-require-in-tests` checks only test bodies and
  `t.Run` callbacks. Taking every function with a testing parameter as
  test code also covers assertion functions and helpers, which go.md
  test-require covers too, and gives a simple line between test code
  and doubles: doubles capture `t`, assertion functions take it.
- One analyzer, not two: both checks need the same split of a test
  file into test code and doubles.
- The analyzer's `Name` is `requireintests`: go/analysis needs a Go
  identifier.
