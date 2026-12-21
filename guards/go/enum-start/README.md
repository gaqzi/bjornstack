# enum-start

Kind: analyzer
Status: works
Summary: an `iota` enum does not start at zero

A go/analysis analyzer that reports an `iota` enum of a named integer
type whose first member is zero. Catalog row `b-enum-start`, build
order 29, in `guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **enum-start**, under "Go style": an `iota`
enum starts at one, `Add Operation = iota + 1`, so an unset value is
not a valid member and is caught (`tenets/fail-early-and-loud.md`).
Start at zero only where the zero value is the right default.

## What it reports

A `const` declaration whose first spec has the single value `iota`
(parentheses allowed) and whose first name is a constant of a named
type with an integer underlying type. Not reported: `iota + 1`,
`1 << iota`, a first name `_` (the skip-zero idiom), untyped
constants, and named non-integer types.

## Protocol handoff

- **Rule ids:**
  - b-enum-start: `languages/go.md` enum-start § Go style.
- **Guard covers:**
  - b-enum-start: a const block of a named integer type whose first
    member is a bare `iota`.
- **Protocol keeps:**
  - b-enum-start: whether zero is the right default, or a zero member
    that names the unset state (`Invalid`, `Unknown`), each taken by
    `//nolint:enumstart // <why>`; enums offset another way
    (`iota + 2`, `iota * 10`).

<!-- generated:run -->
## Run

Catalog rows: [b-enum-start](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/enum-start ./cmd/enum-start
$ bin/enum-start ./bad/...
$ bin/enum-start ./good/...
$ go test ./bad/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/enum-start ./bad/...
./bad/order.go:14:2: enum Status starts at zero, so an unset Status reads as Pending: start at iota + 1, or add //nolint:enumstart // <why zero is the right default> (enum-start)
(exit status 3)
```

```
$ go test ./bad/...
--- FAIL: TestOrder_Validate
    order_test.go:14: 
        	Error Trace:	./bad/order_test.go:14
        	Error:      	An error is expected but got nil.
        	Test:       	TestOrder_Validate
        	Messages:   	expected an order with no status to be invalid
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/enum-start/bad
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/enum-start/analyzer
(exit status 0)
```

```
$ bin/enum-start ./good/...
(exit status 0)
```

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/enum-start/good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/order.go

```go
// Package bad breaks languages/go.md enum-start (catalog row
// b-enum-start, guards/go/catalog.md): Status starts at zero, so
// an Order built without a status, or decoded from a message that
// left it out, is silently Pending and passes Validate.
package bad

import "errors"

// Status is where an order is in its life.
type Status int

// The statuses an order moves through.
const (
	Pending Status = iota
	Paid
	Shipped
)

// Order is one customer order.
type Order struct {
	ID     string
	Status Status
}

var errUnknownStatus = errors.New("unknown order status")

// Validate reports an order whose status is not one of the enum's.
func (o Order) Validate() error {
	if o.Status < Pending || o.Status > Shipped {
		return errUnknownStatus
	}
	return nil
}
```

### bad/order_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/enum-start/bad"
)

func TestOrder_Validate(t *testing.T) {
	err := bad.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/order.go

```go
// Package good follows languages/go.md enum-start (catalog row
// b-enum-start, guards/go/catalog.md): Status starts at one, so an
// Order whose status was never set fails Validate.
package good

import "errors"

// Status is where an order is in its life.
type Status int

// The statuses an order moves through. Zero is no status.
const (
	Pending Status = iota + 1
	Paid
	Shipped
)

// Order is one customer order.
type Order struct {
	ID     string
	Status Status
}

var errUnknownStatus = errors.New("unknown order status")

// Validate reports an order whose status is not one of the enum's.
func (o Order) Validate() error {
	if o.Status < Pending || o.Status > Shipped {
		return errUnknownStatus
	}
	return nil
}
```

### good/order_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/enum-start/good"
)

func TestOrder_Validate(t *testing.T) {
	err := good.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/enum-start/analyzer`.

## What the flagged code does

`bad/` and `good/` differ only in `iota` versus `iota + 1`. The same
test, an order built without a status must fail `Validate`, fails on
`bad/` (`go test ./bad/`):

```
--- FAIL: TestOrder_Validate (0.00s)
    order_test.go:14: 
        	Error Trace:	.../bad/order_test.go:14
        	Error:      	An error is expected but got nil.
```

(path shortened) and passes on `good/`.

## Known false positives and negatives

- False positive, the largest class: a zero member that names the
  unset state, `Invalid Kind = iota` as in `reflect`. The rule's intent
  (an unset value is caught) holds there, but the text asks for
  `iota + 1`. On the standard library (`go build -o enumstart
  ./cmd/enum-start && ./enumstart -test=false std`) the analyzer
  reports 124 enums; in 49 the first member's name contains `Invalid`,
  `Unknown`, `None`, `Zero`, `Nil`, `Undef`, `Unset`, `No`, `Illegal`
  or `Bad`. Such enums take `//nolint:enumstart // <why>` once plugged
  into golangci-lint; the standalone command has no escape hatch.
- False positive: an enum whose zero is the right default, which the
  rule allows; the analyzer cannot tell, so it needs the same nolint.
- False negative: an enum whose iota is offset another way
  (`iota + 2`, `iota - 1`) or starts at zero through an expression
  (`0 << iota`, `iota * 10`) is not judged.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("enumstart", New)`, list the module in
`.custom-gcl.yml`, enable `enumstart` under `linters.settings.custom`.
Not run for this analyzer.

## Tried / didn't work

- Skipping first members named like a sentinel (`Invalid`, `Unknown`,
  `None`) would cut the standard library's reports by about 40%, but
  turns the name into the escape hatch with no reason written down;
  not done, so the nolint reason carries the "why zero" the rule asks
  for. Not decided by the owner.
