# bb-file-header

Kind: analyzer
Status: works
Summary: a black-box test file starts with a header comment, not the package doc

A go/analysis analyzer that reports a black-box test file with no
header comment, or with a header that touches the `package` clause and
so becomes the package doc comment. Catalog row `b-bb-file-header`,
build order 27, in `guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **bb-file-header**, under "Black-box tests": a
black-box test file starts with a comment saying where its cases went
and why the file is small; a blank line separates the comment from the
`package` clause, so it is not the package's doc comment.

## What it reports

In `_test.go` files of a package whose import path (with a trailing
`_test` dropped) matches `-pkg`, by default `(^|/)internal/test(/|$)`, the
`internal/test/` directory:

- a comment group attached to the `package` clause (`ast.File.Doc`
  is set): "the header comment is the package doc comment";
- no comment group before `package` other than `//go:build` lines:
  "black-box test file has no header comment".

Files outside the black-box path, and non-test files inside it (such as
helpers), are not judged.

## Protocol handoff

- **Rule ids:**
  - b-bb-file-header: `languages/go.md` bb-file-header § Pattern
    mappings > Black-box tests.
- **Guard covers:**
  - b-bb-file-header: a `_test.go` file under the black-box path
    (`internal/test/` by default, `-pkg` to change it) with no header comment
    before `package`, or with one touching `package` so it becomes the
    package doc.
- **Protocol keeps:**
  - b-bb-file-header: what the header says (where the cases went and
    why the file is small), since any comment passes; a black-box path
    other than `internal/test/` unless `-pkg` is set.

<!-- generated:run -->
## Run

Catalog rows: [b-bb-file-header](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/bb-file-header ./cmd/bb-file-header
$ bin/bb-file-header ./bad/...
$ bin/bb-file-header ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/bb-file-header ./bad/...
./bad/internal/test/checkout_test.go:1:1: the header comment is the package doc comment: put a blank line between it and the package clause (bb-file-header)
./bad/internal/test/refund_test.go:1:1: black-box test file has no header comment saying where its cases went and why it is small (bb-file-header)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/bb-file-header/analyzer
(exit status 0)
```

```
$ bin/bb-file-header ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cart/cart.go

```go
// Package cart holds the checkout rules the black-box tests in
// bad/internal/test drive.
package cart

// Total sums prices in cents.
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
```

### bad/internal/test/checkout_test.go

```go
// Rule: languages/go.md bb-file-header, catalog b-bb-file-header. This
// comment touches the package clause, so Go parses it as the doc
// comment of package test rather than as a note on this file.
package test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/bad/cart"
)

func TestCheckout_Total(t *testing.T) {
	got := cart.Total(500, 250)

	if got != 750 {
		t.Errorf("expected total 750, got %d", got)
	}
}
```

### bad/internal/test/refund_test.go

```go
package test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/bad/cart"
)

// Rule: languages/go.md bb-file-header, catalog b-bb-file-header. This
// file has no header: a reader cannot tell where the refund cases went
// or why only one is here.
func TestRefund_Total(t *testing.T) {
	got := cart.Total(-500)

	if got != -500 {
		t.Errorf("expected total -500, got %d", got)
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cart/cart.go

```go
// Package cart holds the checkout rules the black-box tests in
// good/internal/test drive.
package cart

// Total sums prices in cents.
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
```

### good/cart/cart_test.go

```go
package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cart"
)

// Unit tests are outside the black-box path, so this file needs no
// header and the analyzer does not look at it.
func TestTotal(t *testing.T) {
	got := cart.Total()

	require.Equal(t, 0, got, "expected an empty cart to total 0")
}
```

### good/cmd/checkout/main.go

```go
// Command checkout prints the total, in cents, of the prices given as
// arguments.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cart"
)

func main() {
	prices := make([]int, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		price, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "checkout: price %q is not a whole number of cents\n", arg)
			os.Exit(2)
		}
		prices = append(prices, price)
	}
	if _, err := fmt.Fprintln(os.Stdout, cart.Total(prices...)); err != nil {
		os.Exit(1)
	}
}
```

### good/internal/test/checkout_test.go

```go
// The checkout rules (sums, discounts, rounding) are unit tested in
// package cart. This file keeps only the path through the real entry
// point, which no unit test can see.

package test_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckout_Total(t *testing.T) {
	t.Parallel()

	out, err := exec.CommandContext(t.Context(), "go", "run", "github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cmd/checkout", "500", "250").CombinedOutput()

	require.NoError(t, err, "expected checkout to run, output:\n%s", out)
	require.Equal(t, "750\n", string(out), "expected the total in cents")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/bb-file-header/analyzer`.

`good/cart/cart_test.go` has
no header and is not reported, since it is outside `internal/test/`.

## Known false positives and negatives

- False negative: any comment counts. Whether it says where the cases
  went and why the file is small stays with review.
- False negative: a black-box path other than `internal/test/` is not seen
  unless `-pkg` is set, such as `-pkg '(^|/)e2e(/|$)'`.
- False positive: a unit-test package that happens to be `internal/test`
  or to sit under an `internal/test/` directory is judged as black-box.
- `go doc` skips `_test.go` files, so a header that becomes the doc
  comment shows nowhere today; the rule still keeps it apart, and the
  analyzer reports it from `ast.File.Doc`.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("bbfileheader", New)`, list the module in
`.custom-gcl.yml`, enable `bbfileheader` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- Not tried, chosen against: scoping by the file's absolute path
  (`/test/` in the filename). A checkout under any directory named
  `test`, such as `~/test/repo`, would make every file black-box;
  scoping by import path avoids that.
- The catalog's "first comment group ends at least two lines before
  `package`" test is the same as `ast.File.Doc == nil` for gofmt'd
  code, and the parser already computes it; the analyzer uses that.
  A `//go:build` group alone is not a header (testdata
  `build_test.go`).
- Not tried, chosen against: a script (`grep` over
  `internal/test/**/*_test.go`), the catalog's other option. It needs
  its own parser for build lines and block comments; the analyzer gets
  both from `go/parser`.
