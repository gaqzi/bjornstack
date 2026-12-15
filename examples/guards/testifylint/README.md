# testifylint, every checker

Catalog row `a-testifylint` (build order 4) in `docs/guards/go-catalog.md`
on branch `guards/catalog`. Result: **works**. All 25 testifylint
v1.6.4 checkers fire on `bad/` and `good/` is clean; two parts of the
catalog row are only partly covered (see Tried / didn't work).

## What it enforces

From `languages/go.md`:

- **testify-traps** (`## Go pitfalls`): `(expected, actual)` order,
  `ErrorIs(err, target)`, `require` only on the test's own goroutine,
  never in an `httptest` handler (checkers `expected-actual`,
  `error-is-as`, `go-require`).
- **err-test-identity** (`### Errors` under `## Pattern mappings`):
  check which failure came back with `ErrorIs`/`ErrorAs` (`error-is-as`,
  `error-nil`).
- **test-require** (`## Tooling`): assert with `require` (`require-error`
  for error assertions only).
- **bb-infra** (`### Black-box tests`): suite assertions go through
  `s.Require()` (`suite-extra-assert-call` with `mode: require`; partial,
  see below).

The other checkers (`bool-compare`, `compares`, `contains`, `empty`,
`len`, `float-compare`, `nil-compare`, `useless-assert`, ...) enforce
testify idiom with no go.md rule of their own; `enable-all` is what
bs-nz3 asks for.

## Layout

One file per checker in `bad/` and `good/`, named after the checker
(`bool_compare_test.go` is `bool-compare`). Each file's first comment
names the checker and the catalog row. `doc.go` in each directory holds
an empty package: golangci-lint 2.16 exits 2 with "0 issues." on a
directory that holds only `_test.go` files.

## Protocol handoff

- **Rule ids:**
  - a-testifylint: `languages/go.md` testify-traps § Go pitfalls;
    err-test-identity § Pattern mappings > Errors; test-require §
    Tooling.
- **Guard covers:**
  - a-testifylint: `(expected, actual)` order; `ErrorIs`/`ErrorAs` and
    `NoError` instead of hand-written checks; `require` for error
    assertions; `require` in a `go` statement's goroutine or an HTTP
    handler; a bare suite assertion such as `s.Len`.
- **Protocol keeps:**
  - a-testifylint: `require` in a goroutine started by `wg.Go`;
    `require` over `assert` beyond error assertions
    (b-require-in-tests); `s.Require()` in suites, since
    `suite-extra-assert-call` accepts `s.Assert()` (b-bb-suite-require);
    encoded values compared with `Equal` that do not look like JSON.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

The asdf shim picks golangci-lint's version from the repo's
`.tool-versions`; outside the repo set `ASDF_GOLANG_VERSION=1.27.5`.

### Output on bad/ (exit 1)

```text
bad/blank_import_test.go:10:2: blank-import: avoid blank import of github.com/stretchr/testify/assert as it does nothing (testifylint)
	_ "github.com/stretchr/testify/assert"
	^
bad/bool_compare_test.go:16:2: bool-compare: use require.True (testifylint)
	require.Equal(t, true, got, "expected length check to hold")
	^
bad/compares_test.go:16:2: compares: use require.Equal (testifylint)
	require.True(t, got == 3, "expected three bytes")
	^
bad/contains_test.go:17:2: contains: use require.Contains (testifylint)
	require.True(t, strings.Contains(got, "world"), "expected greeting to name the world")
	^
bad/empty_test.go:16:2: empty: use require.Empty (testifylint)
	require.Len(t, got, 0, "expected no items")
	^
bad/encoded_compare_test.go:18:2: encoded-compare: use require.JSONEq (testifylint)
	require.Equal(t, `{"name":"ada"}`, string(got), "expected encoded map")
	^
bad/equal_values_test.go:16:2: equal-values: use require.Equal (testifylint)
	require.EqualValues(t, 3, got, "expected three bytes")
	^
bad/error_is_as_test.go:20:2: error-is-as: use require.ErrorIs (testifylint)
	require.True(t, errors.Is(err, errNotFound), "expected not found")
	^
bad/error_nil_test.go:17:2: error-nil: use require.NoError (testifylint)
	require.Nil(t, err, "expected a number")
	^
bad/expected_actual_test.go:16:2: expected-actual: need to reverse actual and expected values (testifylint)
	require.Equal(t, got, 3, "expected three bytes")
	^
bad/float_compare_test.go:16:2: float-compare: use require.InEpsilon (or InDelta) (testifylint)
	require.Equal(t, 0.3, got, "expected the sum")
	^
bad/formatter_test.go:20:2: formatter: remove unnecessary fmt.Sprintf (testifylint)
	require.Error(t, err, fmt.Sprintf("expected %q to be rejected", in))
	^
bad/go_require_test.go:20:3: go-require: require must only be used in the goroutine running the test function (testifylint)
		require.Equal(t, "abc", "ab"+"c", "expected the joined word")
		^
bad/go_require_test.go:28:3: go-require: do not use require in http handlers (testifylint)
		require.Equal(t, http.MethodGet, r.Method, "expected a GET")
		^
bad/len_test.go:16:2: len: use require.Len (testifylint)
	require.Equal(t, 2, len(got), "expected two items")
	^
bad/negative_positive_test.go:16:2: negative-positive: use require.Positive (testifylint)
	require.Greater(t, got, 0, "expected some bytes")
	^
bad/nil_compare_test.go:16:2: nil-compare: use require.Nil (testifylint)
	require.Equal(t, nil, got, "expected no value")
	^
bad/regexp_test.go:17:2: regexp: remove unnecessary regexp.MustCompile (testifylint)
	require.Regexp(t, regexp.MustCompile(`^order-\d+$`), got, "expected an order id")
	^
bad/require_error_test.go:18:2: require-error: for error assertions use require (testifylint)
	assert.NoError(t, err, "expected a number")
	^
bad/suite_broken_parallel_test.go:18:2: suite-broken-parallel: testify v1 does not support suite's parallel tests and subtests (testifylint)
	s.T().Parallel()
	^
bad/suite_dont_use_pkg_test.go:19:2: suite-dont-use-pkg: use s.Require().Len (testifylint)
	require.Len(s.T(), "abc", 3, "expected three bytes")
	^
bad/suite_extra_assert_call_test.go:19:2: suite-extra-assert-call: use an explicit s.Assert().Len (testifylint)
	s.Len("abc", 3, "expected three bytes")
	^
bad/suite_method_signature_test.go:18:1: suite-method-signature: method conflicts with suite.BeforeTest interface (testifylint)
func (s *methodSignatureSuite) BeforeTest(testName string) {}
^
bad/suite_subtest_run_test.go:18:2: suite-subtest-run: use s.Run to run subtest (testifylint)
	s.T().Run("a short word", func(t *testing.T) {
	^
bad/suite_thelper_test.go:21:1: suite-thelper: suite helper method must start with s.T().Helper() (testifylint)
func (s *thelperSuite) requireThreeBytes(in string) {
^
bad/useless_assert_test.go:16:2: useless-assert: asserting of the same variable (testifylint)
	require.Equal(t, got, got, "expected the length")
	^
26 issues:
* testifylint: 26
```

### Output on good/ (exit 0)

```text
0 issues.
```

`go test ./bad/` also fails `TestNilCompare`: `require.Equal(t, nil, p)`
with a typed nil pointer is false, the bug `nil-compare` exists for.

## Tried / didn't work

- **`suite-extra-assert-call` `mode: require` does not mean
  `s.Require()`.** It means "require the explicit `s.Assert()` call": a
  bare `s.Len(...)` is flagged with "use an explicit s.Assert().Len", and
  `s.Assert().Len(...)` passes. It flags the bare form that bb-infra
  forbids, but its fix points at `assert` semantics. `s.Require().Len`
  passes under both modes. So this checker does not settle
  `b-bb-suite-require`; that row still needs its own rule.
- **`go-require` misses `sync.WaitGroup.Go`.** It looks for `go`
  statements only. This passes with 0 issues:

  ```go
  var wg sync.WaitGroup
  wg.Go(func() {
      require.Equal(t, "abc", "ab"+"c", "expected the joined word")
  })
  wg.Wait()
  ```

  `bad/go_require_test.go` uses `go func()` so the checker fires.
- **`require` over `assert` in general is not checked.** `require-error`
  covers only error assertions (`assert.NoError` is flagged);
  `assert.Equal(t, ...)` in a test body passes. That is catalog row
  `b-require-in-tests`.
- **`encoded-compare` is a heuristic.** ``require.Equal(t, `{"a":1}`, string(b))``
  is not flagged: the literal must look like JSON at both
  ends (`{"` ... `"}`) or an operand must be named `json`/`JSON`.
- **`go-require` in handlers** fires because `ignore-http-handlers` is
  left at its default `false`; setting it to `true` would drop the
  handler half of testify-traps.
- `suite-thelper` is the one checker off by default; `enable-all: true`
  turns it on, no separate `enable` needed.
