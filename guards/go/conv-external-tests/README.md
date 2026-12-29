# conv-external-tests

Kind: script
Status: works
Summary: no exported function that only tests reach (application modules)

A script that reports an exported function only tests reach. Catalog
row `c-export-for-test`, unlocked by convention `v-external-tests`
("Conventions that unlock guards", rank 4), in
`guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **test-pkg**, under "Packages and layout":
tests are in `package foo_test`, `export_test.go` included. That rule
is already in go.md and already enforced by `testpackage` (row
`a-test-pkg`, branch `guards/testpackage`). This directory builds only
the row the convention unlocks: with no test inside the package, a
test can call only exports, so an export that only tests call was
exported for them.

## Rule enforced

- `languages/go.md`, rule **pkg-internal**, under "Packages and
  layout": "When a caller or a test needs an unexported detail,
  reshape the boundary or move the detail into an `internal/`
  sub-package; never export it for the test."
- `strategies/intentionally-public.md`, step
  **unexported-need-is-signal**.

## What it reports

`check.sh` builds `deadcode` (golang.org/x/tools v0.53.0, a `tool`
directive in `go.mod`) and runs it twice over the packages given:
once from the module's `main` packages, once with `-test` so tests are
roots too. A function in the first list but not the second is reached
only by a test; it is reported when its name, after the last dot, is
exported (`Discount`, `Cart.Lines`).
Functions in `internal/testsetup` and the packages below it are not
reported: they are there for tests to reach.

`bs-guards-go check` and `ci` hand `check.sh` a `deadcode` they build from a
copy of the guards module's `go.mod` and `go.sum`, so the project needs
no requirement or `go.sum` line for it.

## Protocol handoff

- **Convention:** Put every test in `package foo_test`, `export_test.go`
  included, so a test can call only exports, and an export that only
  tests reach was exported for them.

  ```go
  // cart_test.go
  package cart_test
  ```

- **Rule ids:**
  - c-export-for-test: `languages/go.md` pkg-internal § Pattern
    mappings > Packages and layout; `strategies/intentionally-public.md`
    unexported-need-is-signal § Intentionally Public.
- **Guard covers:**
  - c-export-for-test: in an application module, an exported function
    or method that tests reach and the module's `main` packages do not.
- **Protocol keeps:**
  - c-export-for-test: libraries, whose callers are in other modules;
    exported types, variables, constants and fields; an export `main`
    reaches by any path, or through an interface; an export reached
    only by a `<pkg>test` suite or a `internal/testsetup/a` builder before its
    production caller ships.

<!-- generated:run -->
## Run

Catalog rows: [c-export-for-test](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./...
$ ./check.sh ./bad/...
$ ./check.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ ./check.sh ./bad/...
bad/cart/cart.go:29:16: Cart.Lines is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)
bad/cart/cart.go:35:6: Discount is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-external-tests
ok  	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cart
?   	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cmd/shop	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart
?   	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cmd/shop	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup/a	[no test files]
(exit status 0)
```

```
$ ./check.sh ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cart/cart.go

```go
// Package cart sums a shopping cart.
package cart

// Cart holds line totals in cents.
type Cart struct {
	lines []int
}

// New returns an empty cart.
func New() *Cart { return &Cart{} }

// Add adds a line of qty items at price cents each.
func (c *Cart) Add(price, qty int) { c.lines = append(c.lines, price*qty) }

// Total returns the sum of the lines in cents.
func (c *Cart) Total() int {
	sum := 0
	for _, l := range c.lines {
		sum += l
	}
	return sum
}

// Lines returns the number of lines.
//
// Flagged: pkg-internal ("never export it for the test"), catalog row
// c-export-for-test (convention v-external-tests). The shop never
// calls it; it was exported so cart_test could count lines.
func (c *Cart) Lines() int { return len(c.lines) }

// Discount returns the cents taken off a total.
//
// Flagged: pkg-internal, catalog row c-export-for-test. Exported so
// the test could check the rule directly; Total does not use it yet.
func Discount(total int) int { return total / 10 }
```

### bad/cart/cart_test.go

```go
package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cart"
)

func TestCart_Add(t *testing.T) {
	c := cart.New()

	c.Add(100, 2)

	require.Equal(t, 1, c.Lines(), "expected one line")
}

func TestDiscount(t *testing.T) {
	require.Equal(t, 10, cart.Discount(100), "expected a tenth off")
}
```

### bad/cmd/shop/main.go

```go
// Command shop prints a cart's total.
package main

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cart"
)

func main() {
	c := cart.New()
	c.Add(250, 2)
	fmt.Println(c.Total())
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cart/cart.go

```go
// Package cart sums a shopping cart.
package cart

// Cart holds line totals in cents.
type Cart struct {
	lines []int
}

// New returns an empty cart.
func New() *Cart { return &Cart{} }

// Add adds a line of qty items at price cents each.
func (c *Cart) Add(price, qty int) { c.lines = append(c.lines, price*qty) }

// Total returns the sum of the lines in cents, less a tenth.
func (c *Cart) Total() int {
	sum := 0
	for _, l := range c.lines {
		sum += l
	}
	return sum - discount(sum)
}

// discount stays unexported: the test reaches it through Total.
func discount(total int) int { return total / 10 }
```

### good/cart/cart_test.go

```go
package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart"
	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup"
	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup/a"
)

func TestCart_Total(t *testing.T) {
	c := cart.New()
	c.Add(a.Price(), testsetup.Quantity())

	total := c.Total()

	require.Equal(t, 180, total, "expected the lines less a tenth")
}
```

### good/cmd/shop/main.go

```go
// Command shop prints a cart's total.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart"
)

func main() {
	c := cart.New()
	c.Add(250, 2)
	if _, err := fmt.Fprintln(os.Stdout, c.Total()); err != nil {
		os.Exit(1)
	}
}
```

### good/internal/testsetup/a/a.go

```go
// Package a builds the tests' data. Only tests reach its exports,
// which is what it is for.
package a

// Price is the price in cents the tests give a line.
func Price() int { return 100 }
```

### good/internal/testsetup/testsetup.go

```go
// Package testsetup holds the helpers the tests share. Only tests
// reach its exports, which is what it is for.
package testsetup

// Quantity is the number of items the tests add to a line.
func Quantity() int { return 2 }
```
<!-- /generated:code-good -->

## Run notes

`go test ./...` runs `check_test.go`, which runs the script on both
directories and compares its output and exit code:
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-external-tests	63.572s`. The script is
slow: one run of `deadcode -test` on `bad/` took 18 s of wall time,
most of it loading the standard library from source.

## Known false positives and negatives

- Application modules only, as the catalog says: a library's exports
  are for callers in other modules, so every one its own `main` (if
  any) does not reach is reported. With no `main` package at all,
  deadcode reports nothing.
- Functions and methods only. An exported type, variable, constant or
  struct field exported for a test is not seen: deadcode reports
  functions.
- False negative: an export that `main` reaches through any path,
  even one a test exercises in a way production never does, passes.
- False negative: an exported function that neither `main` nor a test
  reaches is dead code, in both lists, and passes here.
- False positive: an export called only from a test of another package
  that legitimately builds on it (a `<pkg>test` compliance suite or a
  `internal/testsetup/a` builder) while `main` does not reach it yet. Ship the
  caller first, or move the export.
- An exported method on an unexported type counts as exported.
- deadcode uses Rapid Type Analysis, which (by its documentation)
  over-approximates calls through interfaces: a method reachable only through an interface
  `main` uses is reachable, not reported.

## Tried / didn't work

- The first `deadcode -test` run failed with "missing go.sum entry for
  module providing package go.yaml.in/yaml/v3 (imported by
  github.com/stretchr/testify/assert/yaml)": `-test` loads the test
  files, and so their dependencies, which the run without it never
  needs. `go mod tidy` fixed it; a target module needs a tidy go.sum.
- Not tried: `go run golang.org/x/tools/cmd/deadcode@v0.53.0` from the
  target module. The script builds the tool from this module's `tool`
  directive to a temp dir instead, so it needs no network once this
  module's dependencies are in the cache, and runs it where it was
  called so the patterns stay the caller's.
