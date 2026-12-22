# golangci-core

Kind: lint
Status: works
Summary: the base set: errcheck, forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest, testifylint, revive, goimports

The base golangci-lint v2 configuration every other golangci guard adds to
(catalog build order 1, row a-golangci-core in `guards/go/catalog.md`).

## Rule it enforces

`languages/go.md`, heading "Tooling", rule **tool-guards**: golangci-lint
in a `.golangci.yml` at the module root with at least errcheck,
forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest,
testifylint, revive and goimports.

`bad/` has one file per linter; `good/` is the same code made compliant.
paralleltest and testifylint are enabled here because the rule lists
them, but their examples live on the branches that own them
(`guards/paralleltest`, `guards/testifylint`), so `bad/` has no file for
them.

## Protocol handoff

- **Rule ids:**
  - a-golangci-core: `languages/go.md` tool-guards § Tooling.
  - a-forcetypeassert: `languages/go.md` tool-guards § Tooling;
    `tenets/fail-early-and-loud.md` § Fail Early and Loud.
  - a-nilerr: `tenets/fail-early-and-loud.md`
    silent-default-substitution § Fail Early and Loud.
- **Guard covers:**
  - a-golangci-core: one `.golangci.yml` enabling errcheck,
    forcetypeassert, nilerr, govet, staticcheck, thelper, paralleltest,
    testifylint, revive and goimports, at their defaults except
    paralleltest, which with tparallel is scoped to files under an
    `internal/test/` directory (black-box tests). revive's `exported` does not
    ask for a doc comment on a method of a `*Builder` type in `internal/testsetup/a/`,
    which builders-a forbids.
  - a-forcetypeassert: every unchecked type assertion.
  - a-nilerr: returning nil while holding a non-nil error.
- **Protocol keeps:**
  - a-golangci-core: nothing; each linter's other tuned settings are
    their own guards' (errcheck `check-blank` in one-line-enables,
    revive, testifylint).
  - a-forcetypeassert: nothing.
  - a-nilerr: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-golangci-core](../catalog.md#a-installable-today), [a-forcetypeassert](../catalog.md#a-installable-today), [a-nilerr](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/errcheck.go:10:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
bad/forcetypeassert.go:8:9: type assertion must be checked (forcetypeassert)
	return v.(string)
	       ^
bad/goimports.go:7:1: File is not properly formatted (goimports)
	"strings"
^
bad/govet.go:10:28: printf: fmt.Sprintf format %d has arg name of wrong type string (govet)
	return fmt.Sprintf("hello %d", name)
	                          ^
bad/nilerr.go:13:3: error is not nil (line 11) but it returns nil (nilerr)
		return 0, nil
		^
bad/revive.go:7:5: var-naming: var UserId should be UserID (revive)
var UserId = 1
    ^
bad/staticcheck.go:10:2: SA4006: this value of out is never used (staticcheck)
	out := strings.TrimSpace(s)
	^
bad/thelper_test.go:8:6: test helper function should start from t.Helper() (thelper)
func mustPositive(t *testing.T, n int) {
     ^
8 issues:
* errcheck: 1
* forcetypeassert: 1
* goimports: 1
* govet: 1
* nilerr: 1
* revive: 1
* staticcheck: 1
* thelper: 1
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

### bad/doc.go

```go
// Package bad holds code each core linter flags, one file per linter.
package bad
```

### bad/errcheck.go

```go
// Rule: errcheck. Catalog a-golangci-core (go.md tool-guards:68): every
// returned error is checked.

package bad

import "os"

// Remove deletes path and drops the error.
func Remove(path string) {
	os.Remove(path)
}
```

### bad/forcetypeassert.go

```go
// Rule: forcetypeassert. Catalog a-golangci-core (go.md tool-guards:68;
// T: fail-early-and-loud.md): no unchecked type assertion.

package bad

// Name returns v as a string, panicking when it is not one.
func Name(v any) string {
	return v.(string)
}
```

### bad/goimports.go

```go
// Rule: goimports (formatter). Catalog a-golangci-core (go.md
// tool-guards:68): imports grouped and sorted, code gofmt-clean.

package bad

import (
	"strings"
	"fmt"
)

// Join is badly formatted and its imports are out of order.
func Join(a, b string) string {
	return fmt.Sprint(strings.TrimSpace(a),   b)
}
```

### bad/govet.go

```go
// Rule: govet (printf analyzer). Catalog a-golangci-core (go.md
// tool-guards:68).

package bad

import "fmt"

// Greet formats name with a verb that does not match its type.
func Greet(name string) string {
	return fmt.Sprintf("hello %d", name)
}
```

### bad/nilerr.go

```go
// Rule: nilerr. Catalog a-golangci-core (go.md tool-guards:68; T:
// fail-early-and-loud.md silent-default-substitution): never return nil
// while holding a non-nil error.

package bad

import "strconv"

// Port parses s and hides a parse failure as success.
func Port(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, nil
	}
	return n, nil
}
```

### bad/revive.go

```go
// Rule: revive (default rules; here var-naming). Catalog a-golangci-core
// (go.md tool-guards:68).

package bad

// UserId is spelled against Go initialism style.
var UserId = 1
```

### bad/staticcheck.go

```go
// Rule: staticcheck (SA4006, a value assigned and never used). Catalog
// a-golangci-core (go.md tool-guards:68).

package bad

import "strings"

// Upper overwrites its first result before reading it.
func Upper(s string) string {
	out := strings.TrimSpace(s)
	out = strings.ToUpper(s)
	return out
}
```

### bad/thelper_test.go

```go
// Rule: thelper. Catalog a-golangci-core (go.md tool-guards:68,
// test-helper:568): a test helper calls t.Helper() first.

package bad_test

import "testing"

func mustPositive(t *testing.T, n int) {
	if n <= 0 {
		t.Fatalf("got %d, want positive", n)
	}
}

func TestMustPositive(t *testing.T) {
	t.Parallel()
	mustPositive(t, 1)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/doc.go

```go
// Package good holds the compliant versions of the code in bad.
package good
```

### good/errcheck.go

```go
// Rule: errcheck. Catalog a-golangci-core (go.md tool-guards:68).

package good

import "os"

// Remove deletes path and returns the error.
func Remove(path string) error {
	return os.Remove(path)
}
```

### good/forcetypeassert.go

```go
// Rule: forcetypeassert. Catalog a-golangci-core (go.md tool-guards:68).

package good

import "fmt"

// Name returns v as a string, or an error when it is not one.
func Name(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("name: want string, got %T", v)
	}
	return s, nil
}
```

### good/goimports.go

```go
// Rule: goimports (formatter). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import (
	"fmt"
	"strings"
)

// Join trims a and prints it beside b.
func Join(a, b string) string {
	return fmt.Sprint(strings.TrimSpace(a), b)
}
```

### good/govet.go

```go
// Rule: govet (printf analyzer). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import "fmt"

// Greet formats name with the verb for a string.
func Greet(name string) string {
	return fmt.Sprintf("hello %s", name)
}
```

### good/nilerr.go

```go
// Rule: nilerr. Catalog a-golangci-core (go.md tool-guards:68).

package good

import (
	"fmt"
	"strconv"
)

// Port parses s and returns the parse failure.
func Port(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	return n, nil
}
```

### good/revive.go

```go
// Rule: revive (var-naming). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

// UserID follows Go initialism style.
var UserID = 1
```

### good/staticcheck.go

```go
// Rule: staticcheck (SA4006). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import "strings"

// Upper trims s and upper-cases the result.
func Upper(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}
```

### good/thelper_test.go

```go
// Rule: thelper. Catalog a-golangci-core (go.md tool-guards:68,
// test-helper:568).

package good_test

import "testing"

func mustPositive(t *testing.T, n int) {
	t.Helper()
	if n <= 0 {
		t.Fatalf("got %d, want positive", n)
	}
}

func TestMustPositive(t *testing.T) {
	t.Parallel()
	mustPositive(t, 1)
}
```
<!-- /generated:code-good -->

## Tried / didn't work

- A rule comment placed directly above `package` becomes the package
  doc comment, and revive's default `package-comments` rule then reports
  "package comment should be of the form "Package bad ..."" on every
  file. Each example file therefore has a blank line between its header
  comment and `package`, and `doc.go` carries the real package comment.
- With no `rules:` block revive runs its default rule set (var-naming,
  package-comments, exported and others); the tuned set is on
  `guards/revive`.
- goimports is a formatter in v2: it goes under `formatters.enable`, not
  `linters.enable`, and reports "File is not properly formatted" without
  saying what is wrong; `golangci-lint fmt` or `golangci-lint run --fix`
  shows or applies the change.
- staticcheck in v2 includes the former gosimple and stylecheck checks;
  there is no separate `gosimple` or `stylecheck` linter to enable.
