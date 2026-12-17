# testifylint, every checker

Kind: lint
Status: partial: two parts of the catalog row are only partly covered
Summary: every testifylint checker, suite assertions through `s.Require()`

Catalog row `a-testifylint` (build order 4) in `guards/go/catalog.md`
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

<!-- generated:run -->
## Run

Catalog rows: [a-testifylint](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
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
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/blank_import_test.go

```go
// Breaks testifylint checker blank-import.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	_ "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlankImport(t *testing.T) {
	require.Equal(t, 1, 1+0, "expected sum to be one")
}
```

### bad/bool_compare_test.go

```go
// Breaks testifylint checker bool-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBoolCompare(t *testing.T) {
	got := len("ab") == 2

	require.Equal(t, true, got, "expected length check to hold")
}
```

### bad/compares_test.go

```go
// Breaks testifylint checker compares.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompares(t *testing.T) {
	got := len("abc")

	require.True(t, got == 3, "expected three bytes")
}
```

### bad/contains_test.go

```go
// Breaks testifylint checker contains.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContains(t *testing.T) {
	got := "hello world"

	require.True(t, strings.Contains(got, "world"), "expected greeting to name the world")
}
```

### bad/doc.go

```go
// Package bad holds tests that each break one testifylint checker.
package bad
```

### bad/empty_test.go

```go
// Breaks testifylint checker empty.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmpty(t *testing.T) {
	var got []string

	require.Len(t, got, 0, "expected no items")
}
```

### bad/encoded_compare_test.go

```go
// Breaks testifylint checker encoded-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncodedCompare(t *testing.T) {
	got, err := json.Marshal(map[string]string{"name": "ada"})
	require.NoError(t, err, "expected marshal to succeed")

	require.Equal(t, `{"name":"ada"}`, string(got), "expected encoded map")
}
```

### bad/equal_values_test.go

```go
// Breaks testifylint checker equal-values.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEqualValues(t *testing.T) {
	got := len("abc")

	require.EqualValues(t, 3, got, "expected three bytes")
}
```

### bad/error_is_as_test.go

```go
// Breaks testifylint checker error-is-as.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

var errNotFound = errors.New("not found")

func TestErrorIsAs(t *testing.T) {
	err := fmt.Errorf("load user: %w", errNotFound)

	require.True(t, errors.Is(err, errNotFound), "expected not found")
}
```

### bad/error_nil_test.go

```go
// Breaks testifylint checker error-nil.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorNil(t *testing.T) {
	_, err := strconv.Atoi("12")

	require.Nil(t, err, "expected a number")
}
```

### bad/expected_actual_test.go

```go
// Breaks testifylint checker expected-actual.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpectedActual(t *testing.T) {
	got := len("abc")

	require.Equal(t, got, 3, "expected three bytes")
}
```

### bad/float_compare_test.go

```go
// Breaks testifylint checker float-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFloatCompare(t *testing.T) {
	got := 0.1 + 0.2

	require.Equal(t, 0.3, got, "expected the sum")
}
```

### bad/formatter_test.go

```go
// Breaks testifylint checker formatter.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatter(t *testing.T) {
	in := "x"

	_, err := strconv.Atoi(in)

	require.Error(t, err, fmt.Sprintf("expected %q to be rejected", in))
}
```

### bad/go_require_test.go

```go
// Breaks testifylint checker go-require.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// require.* calls t.FailNow, which must run on the test goroutine.
func TestGoRequireInGoroutine(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		require.Equal(t, "abc", "ab"+"c", "expected the joined word")
	}()
	<-done
}

// An HTTP handler runs on the server goroutine, not the test one.
func TestGoRequireInHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method, "expected a GET")
	}))
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL)
	require.NoError(t, err, "expected the request to succeed")
	require.NoError(t, resp.Body.Close(), "expected the body to close")
}
```

### bad/len_test.go

```go
// Breaks testifylint checker len.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLen(t *testing.T) {
	got := []string{"a", "b"}

	require.Equal(t, 2, len(got), "expected two items")
}
```

### bad/negative_positive_test.go

```go
// Breaks testifylint checker negative-positive.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNegativePositive(t *testing.T) {
	got := len("abc")

	require.Greater(t, got, 0, "expected some bytes")
}
```

### bad/nil_compare_test.go

```go
// Breaks testifylint checker nil-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNilCompare(t *testing.T) {
	var got *int

	require.Equal(t, nil, got, "expected no value")
}
```

### bad/regexp_test.go

```go
// Breaks testifylint checker regexp.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegexp(t *testing.T) {
	got := "order-42"

	require.Regexp(t, regexp.MustCompile(`^order-\d+$`), got, "expected an order id")
}
```

### bad/require_error_test.go

```go
// Breaks testifylint checker require-error.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireError(t *testing.T) {
	got, err := strconv.Atoi("12")

	assert.NoError(t, err, "expected a number")
	require.Equal(t, 12, got, "expected twelve")
}
```

### bad/suite_broken_parallel_test.go

```go
// Breaks testifylint checker suite-broken-parallel.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type brokenParallelSuite struct{ suite.Suite }

func TestBrokenParallelSuite(t *testing.T) { suite.Run(t, new(brokenParallelSuite)) }

func (s *brokenParallelSuite) TestLength() {
	s.T().Parallel()

	s.Require().Len("abc", 3, "expected three bytes")
}
```

### bad/suite_dont_use_pkg_test.go

```go
// Breaks testifylint checker suite-dont-use-pkg.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type dontUsePkgSuite struct{ suite.Suite }

func TestDontUsePkgSuite(t *testing.T) { suite.Run(t, new(dontUsePkgSuite)) }

func (s *dontUsePkgSuite) TestLength() {
	require.Len(s.T(), "abc", 3, "expected three bytes")
}
```

### bad/suite_extra_assert_call_test.go

```go
// Breaks testifylint checker suite-extra-assert-call.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type extraAssertCallSuite struct{ suite.Suite }

func TestExtraAssertCallSuite(t *testing.T) { suite.Run(t, new(extraAssertCallSuite)) }

// mode: require, so s.Len (assert semantics) is flagged.
func (s *extraAssertCallSuite) TestLength() {
	s.Len("abc", 3, "expected three bytes")
}
```

### bad/suite_method_signature_test.go

```go
// Breaks testifylint checker suite-method-signature.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type methodSignatureSuite struct{ suite.Suite }

func TestMethodSignatureSuite(t *testing.T) { suite.Run(t, new(methodSignatureSuite)) }

// A suite hook name with the wrong signature: testify never calls it.
func (s *methodSignatureSuite) BeforeTest(testName string) {}

func (s *methodSignatureSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
```

### bad/suite_subtest_run_test.go

```go
// Breaks testifylint checker suite-subtest-run.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type subtestRunSuite struct{ suite.Suite }

func TestSubtestRunSuite(t *testing.T) { suite.Run(t, new(subtestRunSuite)) }

func (s *subtestRunSuite) TestLength() {
	s.T().Run("a short word", func(t *testing.T) {
		s.Require().Len("abc", 3, "expected three bytes")
	})
}
```

### bad/suite_thelper_test.go

```go
// Breaks testifylint checker suite-thelper.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type thelperSuite struct{ suite.Suite }

func TestTHelperSuite(t *testing.T) { suite.Run(t, new(thelperSuite)) }

func (s *thelperSuite) TestLength() {
	s.requireThreeBytes("abc")
}

func (s *thelperSuite) requireThreeBytes(in string) {
	s.Require().Len(in, 3, "expected three bytes")
}
```

### bad/useless_assert_test.go

```go
// Breaks testifylint checker useless-assert.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUselessAssert(t *testing.T) {
	got := len("abc")

	require.Equal(t, got, got, "expected the length")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/blank_import_test.go

```go
// Passes testifylint checker blank-import.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBlankImport(t *testing.T) {
	require.Equal(t, 1, 1+0, "expected sum to be one")
}
```

### good/bool_compare_test.go

```go
// Passes testifylint checker bool-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBoolCompare(t *testing.T) {
	got := len("ab") == 2

	require.True(t, got, "expected length check to hold")
}
```

### good/compares_test.go

```go
// Passes testifylint checker compares.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompares(t *testing.T) {
	got := len("abc")

	require.Equal(t, 3, got, "expected three bytes")
}
```

### good/contains_test.go

```go
// Passes testifylint checker contains.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContains(t *testing.T) {
	got := "hello world"

	require.Contains(t, got, "world", "expected greeting to name the world")
}
```

### good/doc.go

```go
// Package good holds the compliant form of each bad/ test.
package good
```

### good/empty_test.go

```go
// Passes testifylint checker empty.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmpty(t *testing.T) {
	var got []string

	require.Empty(t, got, "expected no items")
}
```

### good/encoded_compare_test.go

```go
// Passes testifylint checker encoded-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncodedCompare(t *testing.T) {
	got, err := json.Marshal(map[string]string{"name": "ada"})
	require.NoError(t, err, "expected marshal to succeed")

	require.JSONEq(t, `{"name":"ada"}`, string(got), "expected encoded map")
}
```

### good/equal_values_test.go

```go
// Passes testifylint checker equal-values.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEqualValues(t *testing.T) {
	got := len("abc")

	require.Equal(t, 3, got, "expected three bytes")
}
```

### good/error_is_as_test.go

```go
// Passes testifylint checker error-is-as.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

var errNotFound = errors.New("not found")

func TestErrorIsAs(t *testing.T) {
	err := fmt.Errorf("load user: %w", errNotFound)

	require.ErrorIs(t, err, errNotFound, "expected not found")
}
```

### good/error_nil_test.go

```go
// Passes testifylint checker error-nil.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorNil(t *testing.T) {
	_, err := strconv.Atoi("12")

	require.NoError(t, err, "expected a number")
}
```

### good/expected_actual_test.go

```go
// Passes testifylint checker expected-actual.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpectedActual(t *testing.T) {
	got := len("abc")

	require.Equal(t, 3, got, "expected three bytes")
}
```

### good/float_compare_test.go

```go
// Passes testifylint checker float-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFloatCompare(t *testing.T) {
	got := 0.1 + 0.2

	require.InDelta(t, 0.3, got, 1e-9, "expected the sum")
}
```

### good/formatter_test.go

```go
// Passes testifylint checker formatter.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatter(t *testing.T) {
	in := "x"

	_, err := strconv.Atoi(in)

	require.Errorf(t, err, "expected %q to be rejected", in)
}
```

### good/go_require_test.go

```go
// Passes testifylint checker go-require.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The goroutine hands its result back; the test goroutine asserts.
func TestGoRequireInGoroutine(t *testing.T) {
	got := make(chan string, 1)
	var wg sync.WaitGroup
	wg.Go(func() { got <- "ab" + "c" })
	wg.Wait()

	require.Equal(t, "abc", <-got, "expected the joined word")
}

// A handler reports with assert, which only marks the test failed.
func TestGoRequireInHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method, "expected a GET")
	}))
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL)
	require.NoError(t, err, "expected the request to succeed")
	require.NoError(t, resp.Body.Close(), "expected the body to close")
}
```

### good/len_test.go

```go
// Passes testifylint checker len.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLen(t *testing.T) {
	got := []string{"a", "b"}

	require.Len(t, got, 2, "expected two items")
}
```

### good/negative_positive_test.go

```go
// Passes testifylint checker negative-positive.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNegativePositive(t *testing.T) {
	got := len("abc")

	require.Positive(t, got, "expected some bytes")
}
```

### good/nil_compare_test.go

```go
// Passes testifylint checker nil-compare.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNilCompare(t *testing.T) {
	var got *int

	require.Nil(t, got, "expected no value")
}
```

### good/regexp_test.go

```go
// Passes testifylint checker regexp.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegexp(t *testing.T) {
	got := "order-42"

	require.Regexp(t, `^order-\d+$`, got, "expected an order id")
}
```

### good/require_error_test.go

```go
// Passes testifylint checker require-error.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequireError(t *testing.T) {
	got, err := strconv.Atoi("12")

	require.NoError(t, err, "expected a number")
	require.Equal(t, 12, got, "expected twelve")
}
```

### good/suite_broken_parallel_test.go

```go
// Passes testifylint checker suite-broken-parallel.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type brokenParallelSuite struct{ suite.Suite }

func TestBrokenParallelSuite(t *testing.T) { suite.Run(t, new(brokenParallelSuite)) }

func (s *brokenParallelSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
```

### good/suite_dont_use_pkg_test.go

```go
// Passes testifylint checker suite-dont-use-pkg.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type dontUsePkgSuite struct{ suite.Suite }

func TestDontUsePkgSuite(t *testing.T) { suite.Run(t, new(dontUsePkgSuite)) }

func (s *dontUsePkgSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
```

### good/suite_extra_assert_call_test.go

```go
// Passes testifylint checker suite-extra-assert-call.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type extraAssertCallSuite struct{ suite.Suite }

func TestExtraAssertCallSuite(t *testing.T) { suite.Run(t, new(extraAssertCallSuite)) }

func (s *extraAssertCallSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
```

### good/suite_method_signature_test.go

```go
// Passes testifylint checker suite-method-signature.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type methodSignatureSuite struct{ suite.Suite }

func TestMethodSignatureSuite(t *testing.T) { suite.Run(t, new(methodSignatureSuite)) }

func (s *methodSignatureSuite) BeforeTest(_, _ string) {}

func (s *methodSignatureSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
```

### good/suite_subtest_run_test.go

```go
// Passes testifylint checker suite-subtest-run.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type subtestRunSuite struct{ suite.Suite }

func TestSubtestRunSuite(t *testing.T) { suite.Run(t, new(subtestRunSuite)) }

func (s *subtestRunSuite) TestLength() {
	s.Run("a short word", func() {
		s.Require().Len("abc", 3, "expected three bytes")
	})
}
```

### good/suite_thelper_test.go

```go
// Passes testifylint checker suite-thelper.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type thelperSuite struct{ suite.Suite }

func TestTHelperSuite(t *testing.T) { suite.Run(t, new(thelperSuite)) }

func (s *thelperSuite) TestLength() {
	s.requireThreeBytes("abc")
}

func (s *thelperSuite) requireThreeBytes(in string) {
	s.T().Helper()
	s.Require().Len(in, 3, "expected three bytes")
}
```

### good/useless_assert_test.go

```go
// Passes testifylint checker useless-assert.
// Catalog row a-testifylint (guards/go/catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUselessAssert(t *testing.T) {
	got := len("abc")

	require.Equal(t, 3, got, "expected the length")
}
```
<!-- /generated:code-good -->

## Run notes

The asdf shim picks golangci-lint's version from the repo's
`.tool-versions`; outside the repo set `ASDF_GOLANG_VERSION=1.27.5`.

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
