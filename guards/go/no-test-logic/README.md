# no-test-logic

Kind: analyzer
Status: works
Summary: no `if`, `switch` or non-table loop in a test body

A go/analysis analyzer that reports control flow in Go test bodies.
Catalog row `b-no-test-logic`, build order 12, in
`guards/go/catalog.md`.

## Rule enforced

- `languages/go.md`, rule **no-test-logic**, under "Unit tests and
  coordinators": a test body's only loop is the `for` over a table's
  cases that calls `t.Run`; its `if` and `switch` move into an
  assertion function, and a `select` into a helper.
- `strategies/testing.md`, step 7 **no-test-logic**.
- `strategies/parameterized-test-structure.md`, step 4
  **one-test-body**.
- `tenets/fail-early-and-loud.md`, violation
  **hidden-test-control-flow**.

## What it reports

In `_test.go` files, inside `TestXxx(*testing.T)` and
`FuzzXxx(*testing.F)` bodies and inside every func literal passed to
`t.Run` from them (nested subtests too):

- `if`, `switch`, type `switch`, `select`;
- a `for` or `range` loop whose body does not call `t.Run` (or, in a
  fuzz test, `f.Add`).

It leaves alone: any other func literal (assertion functions stored in
a table case, doubles, the `f.Fuzz` property callback), named helpers,
`TestMain`, benchmarks (`for b.Loop()`), names such as `Testlowercase`
that `go test` does not run, and non-test files.

## Protocol handoff

- **Rule ids:**
  - b-no-test-logic: `languages/go.md` no-test-logic § Pattern mappings
    > Unit tests and coordinators; `strategies/testing.md` no-test-logic
    § Test Layer Selection; `strategies/parameterized-test-structure.md`
    one-test-body § Parameterized Test Structure;
    `tenets/fail-early-and-loud.md` hidden-test-control-flow § Fail
    Early and Loud.
- **Guard covers:**
  - b-no-test-logic: every `if`, `switch`, type `switch`, `select`, and
    every loop that does not call `t.Run` (or `f.Add`), in `TestXxx` and
    `FuzzXxx` bodies and the func literals passed to `t.Run`.
- **Protocol keeps:**
  - b-no-test-logic: branches hidden in named helpers or in func
    literals not passed to `t.Run` (`check := func() { if ... }`);
    subtests run through a wrapper such as a suite's `s.Run`, and suite
    methods, which are not checked; extra statements beside `t.Run` in a
    table loop; short circuits and map-index tricks that branch without
    a statement.

<!-- generated:run -->
## Run

Catalog rows: [b-no-test-logic](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/no-test-logic ./cmd/no-test-logic
$ bin/no-test-logic ./bad/...
$ bin/no-test-logic ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/no-test-logic ./bad/...
./bad/price_test.go:25:4: if in a test body: move it into an assertion function (no-test-logic)
./bad/price_test.go:26:5: if in a test body: move it into an assertion function (no-test-logic)
./bad/price_test.go:31:4: if in a test body: move it into an assertion function (no-test-logic)
./bad/price_test.go:39:2: loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic)
./bad/price_test.go:41:3: if in a test body: move it into an assertion function (no-test-logic)
./bad/price_test.go:44:3: switch in a test body: move it into an assertion function (no-test-logic)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/no-test-logic/analyzer
(exit status 0)
```

```
$ bin/no-test-logic ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/price.go

```go
// Package bad holds tests that break languages/go.md no-test-logic
// (catalog row b-no-test-logic, guards/go/catalog.md): their bodies
// branch and loop, so a case can take a path no other case takes.
package bad

import (
	"errors"
	"fmt"
)

// ErrNegative is returned for a price below zero.
var ErrNegative = errors.New("negative price")

// Format renders a price in cents as "12.34".
func Format(cents int) (string, error) {
	if cents < 0 {
		return "", fmt.Errorf("format %d: %w", cents, ErrNegative)
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}
```

### bad/price_test.go

```go
package bad_test

import (
	"errors"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/no-test-logic/bad"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name    string
		cents   int
		want    string
		wantErr bool
	}{
		{name: "whole and cents", cents: 1234, want: "12.34"},
		{name: "a negative price", cents: -1, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := bad.Format(tc.cents)

			if tc.wantErr {
				if !errors.Is(err, bad.ErrNegative) {
					t.Fatalf("expected ErrNegative, got %v", err)
				}
				return
			}
			if got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestFormat_AllSmallPrices(t *testing.T) {
	for cents := range 100 {
		got, err := bad.Format(cents)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case cents < 10 && got[len(got)-2] != '0':
			t.Errorf("expected a leading zero in %q", got)
		}
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/price.go

```go
// Package good holds tests that keep languages/go.md no-test-logic
// (catalog row b-no-test-logic, guards/go/catalog.md): the only
// loop is the table loop that calls t.Run, and every branch lives in
// an assertion function stored in the case.
package good

import (
	"errors"
	"fmt"
)

// ErrNegative is returned for a price below zero.
var ErrNegative = errors.New("negative price")

// Format renders a price in cents as "12.34". A negative price fails
// with ErrNegative.
func Format(cents int) (string, error) {
	if cents < 0 {
		return "", fmt.Errorf("format %d: %w", cents, ErrNegative)
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}
```

### good/price_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/no-test-logic/good"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name         string
		cents        int
		assertError  func(*testing.T, error)
		assertResult func(*testing.T, string)
	}{
		{
			name:         "whole and cents",
			cents:        1234,
			assertError:  noError,
			assertResult: equals("12.34"),
		},
		{
			name:         "cents below ten keep a leading zero",
			cents:        5,
			assertError:  noError,
			assertResult: equals("0.05"),
		},
		{
			name:         "a negative price is rejected",
			cents:        -1,
			assertError:  isNegative,
			assertResult: equals(""),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := good.Format(tc.cents)

			tc.assertError(t, err)
			tc.assertResult(t, got)
		})
	}
}

func noError(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err, "expected no error")
}

func isNegative(t *testing.T, err error) {
	t.Helper()
	require.ErrorIs(t, err, good.ErrNegative, "expected a negative price to be rejected")
}

func equals(want string) func(*testing.T, string) {
	return func(t *testing.T, got string) {
		t.Helper()
		require.Equal(t, want, got, "expected the formatted price to match")
	}
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/no-test-logic/analyzer`.
Removing one `// want` comment from `analyzer/testdata/src/a/a_test.go`
made it fail with "unexpected diagnostic", so the test does pin the
reports.

## Known false positives and negatives

- False positive by design: `if err != nil { t.Fatal(err) }` in a test
  body is reported. The rule wants `require.NoError`.
- False positive: a test that is not table-driven and loops for a real
  reason (a retry around an eventually-consistent read) is reported;
  the rule sends that loop to a helper such as `require.Eventually`.
- False negative: logic in a named helper or in any func literal not
  passed to `t.Run` is never checked, so a test can hide its branch in
  `check := func() { if ... }` and call it. go.md treats helpers as
  infrastructure, so this is the rule's line, but a reviewer still
  has to look at such literals.
- False negative: `t.Run` called through a wrapper (`s.Run` on a
  testify suite, a project's `run(t, ...)`) is not recognised as a
  subtest, so its body is not checked. Suite methods (`func (s *S)
  TestX()`) are not checked at all.
- A table loop passes if its body calls `t.Run` anywhere, even with
  other statements around the call.
- Ternary-like expressions (`map[bool]string{...}[cond]`) and short
  circuits (`ok && t.Fail()`) are not control flow statements and pass.

## Plugging into golangci-lint (module plugin system)

Tried, and it works. Add a registration package to this module (kept
out of this example so its layout matches the other guards; the trial
added it in a scratch copy):

```go
// plugin/plugin.go
package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/gaqzi/bjornstack/guards/go/no-test-logic/analyzer"
)

func init() {
	register.Plugin("notestlogic", New)
}

func New(any) (register.LinterPlugin, error) {
	return linter{}, nil
}

type linter struct{}

func (linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}

func (linter) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
```

`.custom-gcl.yml` next to it (`go get
github.com/golangci/plugin-module-register@v0.1.2` first):

```yaml
version: v2.16.0
name: gcl-custom
destination: ./bin
plugins:
  - module: github.com/gaqzi/bjornstack/guards/go/no-test-logic
    import: github.com/gaqzi/bjornstack/guards/go/no-test-logic/plugin
    path: .
```

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: none
  enable:
    - notestlogic
  settings:
    custom:
      notestlogic:
        type: module
        description: Reports control flow in test bodies (languages/go.md no-test-logic)
```

`golangci-lint custom -v` cloned golangci-lint v2.16.0, added the
import and a replace directive, and built `bin/gcl-custom` in about
40 seconds. `bin/gcl-custom run ./bad/...` then printed (verbatim,
exit 1):

```
bad/price_test.go:25:4: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
			if tc.wantErr {
			^
bad/price_test.go:26:5: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
				if !errors.Is(err, bad.ErrNegative) {
				^
bad/price_test.go:31:4: if in a test body: move it into an assertion function (no-test-logic) (notestlogic)
			if got != tc.want {
			^
bad/price_test.go:39:2: loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic) (notestlogic)
	for cents := range 100 {
	^
bad/price_test.go:44:3: switch in a test body: move it into an assertion function (no-test-logic) (notestlogic)
		switch {
		^
5 issues:
* notestlogic: 5
```

and on `./good/...`: `0 issues.`, exit 0.

Five, not six: golangci-lint's default `issues.max-same-issues: 3`
hides the fourth report with the same text (`bad/price_test.go:41`).
Set `max-same-issues: 0` to see every one.

## Tried / didn't work

- A separate plugin module that requires this one through a `replace`
  directive does not build: `golangci-lint custom` adds a replace only
  for the module named in `.custom-gcl.yml`, and a dependency's own
  replace directives are ignored, so `go mod tidy` tried to fetch
  `github.com/gaqzi/bjornstack/guards/go/no-test-logic` and got a 404. The registration
  package has to live in the analyzer's own module (or the analyzer
  module has to be fetchable).
- The analyzer's `Name` cannot be `no-test-logic`: go/analysis requires
  a Go identifier, so it is `notestlogic`, and so is the golangci-lint
  linter name and the `//nolint:notestlogic` id.
- `golangci-lint custom` failed at first under asdf with "No version is
  set for command go" when run in a directory with no `.tool-versions`;
  a `.tool-versions` holding `golang 1.27.5` fixed it.
