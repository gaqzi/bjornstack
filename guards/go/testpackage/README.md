# testpackage

Kind: lint
Status: works
Summary: tests are in `package foo_test`, `export_test.go` included

testpackage reports a test file that declares the package under test
instead of `package foo_test`, `export_test.go` included (catalog build
order 8, row a-test-pkg in `guards/go/catalog.md`).

## Rule it enforces

- `languages/go.md`, heading "Packages and layout", rule **test-pkg**:
  tests are in `package foo_test`; no test file declares `package foo`,
  not even `export_test.go`.
- `strategies/public-api-surface-testing.md`, step
  **tests-outside-package**.

## Protocol handoff

- **Rule ids:**
  - a-test-pkg: `languages/go.md` test-pkg § Pattern mappings >
    Packages and layout; `strategies/public-api-surface-testing.md`
    tests-outside-package § Public API Surface Testing.
- **Guard covers:**
  - a-test-pkg: every test file not in `package foo_test`,
    `export_test.go` and `internal_test.go` included.
- **Protocol keeps:**
  - a-test-pkg: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-test-pkg](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/export_test.go:4:9: package should be `bad_test` instead of `bad` (testpackage)
package bad
        ^
bad/sum_test.go:5:9: package should be `bad_test` instead of `bad` (testpackage)
package bad
        ^
2 issues:
* testpackage: 2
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

### bad/export_test.go

```go
// Rule: testpackage with skip-regexp '^$'. Catalog a-test-pkg (go.md
// test-pkg:184): export_test.go is no exception.

package bad

// SumForTest exports a detail for tests.
var SumForTest = Sum
```

### bad/sum.go

```go
// Package bad has a function under test.
package bad

// Sum adds a and b.
func Sum(a, b int) int { return a + b }
```

### bad/sum_test.go

```go
// Rule: testpackage. Catalog a-test-pkg (go.md test-pkg:184; S:
// public-api-surface-testing.md tests-outside-package): tests are in
// package foo_test.

package bad

import "testing"

func TestSum(t *testing.T) {
	t.Parallel()
	if Sum(1, 2) != 3 {
		t.Fatal("wrong sum")
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/sum.go

```go
// Package good has a function under test.
package good

// Sum adds a and b.
func Sum(a, b int) int { return a + b }
```

### good/sum_test.go

```go
// Rule: testpackage. Catalog a-test-pkg (go.md test-pkg:184).

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/testpackage/good"
)

func TestSum(t *testing.T) {
	t.Parallel()
	require.Equal(t, 3, good.Sum(1, 2), "expected 1 + 2")
}
```
<!-- /generated:code-good -->

## Tried / didn't work

- The option name `skip-regexp` (marked "from memory" in the catalog)
  exists in golangci-lint 2.16.0; `golangci-lint config verify` accepts
  it and it takes effect.
- With testpackage's default settings only `bad/sum_test.go` is
  reported; `bad/export_test.go` is skipped by the default skip pattern,
  which covers `export_test.go` and `internal_test.go`. Setting `skip-regexp: '^$'`
  (a pattern no file name matches) is what makes it reported.
- `good/` has no `export_test.go` at all: under test-pkg it would have
  to be `package good_test`, where it can export nothing, so the
  compliant fix is to test through the real exports (or move the
  algorithm to an `internal/` package).
