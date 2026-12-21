# conv-scrub-shape

Kind: analyzer + lint
Status: works
Summary: wire input is validated, `scrub*` returns plain errors, G115 at the boundary

The guard that convention **v-scrub-shape** unlocks: a go/analysis
analyzer that reports wire input fields nothing validates and `scrub*`
functions that hand a caller an `errors.Join` or a wrapped sentinel,
plus gosec G115 run at the boundary only. Convention rank 19 in
"Conventions that unlock guards", `guards/go/catalog.md`; it
unlocks rows `c-scrub-validate` and `c-scrub-collect`.

## The convention

The function that turns a wire value into a domain value is named
`scrub<Type>`, and the wire input type validates every field, by tag
or in a `Validate` method; a field not acted on says so with
`validate:"-"`.

## Rules enforced

- `languages/go.md`, rule **scrub-validate**, under "Validation": check
  each acted-on field of the input struct with validation tags or plain
  Go; the boundary checks include an integer that must fit a narrower
  type.
- `languages/go.md`, rule **scrub-collect**, under "Validation": at the
  boundary, return one error type for each distinct thing the caller
  acts on, not a Join of sentinels.
- Both serve `strategies/scrub-on-entry.md`.

## What it reports

`scrub-shape` (the analyzer in `analyzer/`), for each function named
`scrub` or `Scrub` followed by an upper-case letter:

- c-scrub-validate: each field of its first parameter's struct type
  (through one pointer, declared in the same package) that has no
  `validate` tag key and that the type's `Validate` method never reads
  (`in.Field`). Any tag value counts, `validate:"-"` included; the
  constraint itself stays judgment.
- c-scrub-collect: a `return` of `errors.Join(...)`, or of
  `fmt.Errorf` with a constant format holding `%w` and an argument that
  is a package-level variable of type `error`.

`.golangci.yml`: gosec G115 (integer narrowing) only in files named
`scrub*.go`.

## Protocol handoff

- **Convention:** Name the function that turns a wire value into a
  domain value `scrub<Type>`, in a file named `scrub*.go`, and validate
  every field of its wire input type by a `validate` tag or in the
  type's `Validate` method; mark a field not acted on `validate:"-"`.
  A `scrub*` function returns the package's rejection type, never an
  `errors.Join` or a `%w` wrap of a sentinel.

  ```go
  type orderIn struct {
  	ID   string `json:"id" validate:"required,uuid"`
  	Qty  int    `json:"qty"`
  	Note string `json:"note" validate:"-"`
  }

  func (in orderIn) Validate() []Violation { /* checks in.Qty */ }

  // scrubOrder returns a *RejectionError, never a Join.
  func scrubOrder(in orderIn) (order.Order, error)
  ```

- **Rule ids:**
  - c-scrub-validate: `languages/go.md` scrub-validate § Pattern
    mappings > Validation; `strategies/scrub-on-entry.md` (all steps)
    § Scrub on Entry.
  - c-scrub-collect: `languages/go.md` scrub-collect § Pattern mappings
    > Validation.
- **Guard covers:**
  - c-scrub-validate: a field of a `scrub*` function's first-parameter
    struct (same package) with no `validate` tag that `Validate` never
    reads; integer narrowing (gosec G115) in `scrub*.go` files only.
  - c-scrub-collect: a `scrub*` function returning `errors.Join(...)`
    or `fmt.Errorf` wrapping a package-level error variable with `%w`.
- **Protocol keeps:**
  - c-scrub-validate: each constraint and each `validate:"-"`; that
    `Validate` really constrains a field it reads; wire types no
    `scrub*` function takes as its first parameter, from another
    package, or maps; narrowing in helpers in other files; division by
    a scrubbed integer, which is not built.
  - c-scrub-collect: a Join or wrapped sentinel returned through a
    variable or a helper; other places a caller branches on the result.

<!-- generated:run -->
## Run

Catalog rows: [c-scrub-validate](../catalog.md#c-not-mechanically-checkable), [c-scrub-collect](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/scrub-shape ./cmd/scrub-shape
$ bin/scrub-shape ./bad/...
$ bin/scrub-shape ./good/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/scrub-shape ./bad/...
./bad/scrub.go:25:2: field Qty of wire input orderIn has no validate tag and orderIn.Validate never reads it: tag it, check it in Validate, or mark it validate:"-" (v-scrub-shape)
./bad/scrub.go:26:2: field Note of wire input orderIn has no validate tag and orderIn.Validate never reads it: tag it, check it in Validate, or mark it validate:"-" (v-scrub-shape)
./bad/scrub.go:37:19: scrubOrder returns a sentinel wrapped with %w: at the boundary return the package's rejection type (v-scrub-shape)
./bad/scrub.go:44:19: scrubOrder returns errors.Join: at the boundary return the package's rejection type, which holds the violations as data (v-scrub-shape)
(exit status 3)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/scrub.go:46:36: G115: integer overflow conversion int -> int32 (gosec)
	return Order{ID: in.ID, Qty: int32(in.Qty)}, nil
	                                  ^
1 issues:
* gosec: 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-scrub-shape/analyzer
(exit status 0)
```

```
$ bin/scrub-shape ./good/...
(exit status 0)
```

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/scrub.go

```go
// Package bad breaks v-scrub-shape (guards/go/catalog.md,
// "Conventions that unlock guards"; rows c-scrub-validate and
// c-scrub-collect).
package bad

import (
	"errors"
	"fmt"
)

// Order is the domain value.
type Order struct {
	ID  string
	Qty int32
}

// ErrNoID is a sentinel for a missing id.
var ErrNoID = errors.New("missing id")

// orderIn is the wire input. Breaks c-scrub-validate: Qty has no
// validate tag and Validate never reads it, and Note is neither tagged
// nor marked validate:"-".
type orderIn struct {
	ID   string `json:"id" validate:"required"`
	Qty  int    `json:"qty"`
	Note string `json:"note"`
}

// Validate checks the fields the tags do not.
func (in orderIn) Validate() []string { return nil }

// scrubOrder breaks c-scrub-collect: it returns a sentinel wrapped with
// %w and a Join, so a caller branching on the result sees one cause
// stand for all. It also narrows Qty with no range check (gosec G115).
func scrubOrder(in orderIn) (Order, error) {
	if in.ID == "" {
		return Order{}, fmt.Errorf("order: %w", ErrNoID)
	}
	if v := in.Validate(); v != nil {
		errs := make([]error, 0, len(v))
		for _, m := range v {
			errs = append(errs, errors.New(m))
		}
		return Order{}, errors.Join(errs...)
	}
	return Order{ID: in.ID, Qty: int32(in.Qty)}, nil
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/order.go

```go
package good

// Batches splits an order into batches of size. Past the boundary, so
// G115 does not run here: Qty was range-checked in scrubOrder, and
// size is a positive constant at every call site.
func Batches(o Order, size int) int32 {
	return int32(int(o.Qty) / size)
}
```

### good/scrub.go

```go
// Package good follows v-scrub-shape: every wire input field is
// tagged, read in Validate, or marked validate:"-", and scrubOrder
// returns the package's rejection type.
package good

import (
	"math"
	"strconv"
)

// Order is the domain value.
type Order struct {
	ID  string
	Qty int32
}

// Violation is one failed constraint: field, value and constraint.
type Violation struct {
	Field, Value, Constraint string
}

// RejectionError lists every violation in one record. It comes as
// *RejectionError.
type RejectionError struct {
	Violations []Violation
}

func (r *RejectionError) Error() string {
	return "order rejected: " + strconv.Itoa(len(r.Violations)) + " violations"
}

// orderIn is the wire input. ID is checked by its tag, Qty in
// Validate, and Note is not acted on.
type orderIn struct {
	ID   string `json:"id" validate:"required"`
	Qty  int    `json:"qty"`
	Note string `json:"note" validate:"-"`
}

// Validate checks Qty: positive and within int32.
func (in orderIn) Validate() []Violation {
	if in.Qty <= 0 || in.Qty > math.MaxInt32 {
		return []Violation{{Field: "qty", Value: strconv.Itoa(in.Qty), Constraint: "1..MaxInt32"}}
	}
	return nil
}

// scrubOrder turns the wire input into an Order, or returns a
// *RejectionError holding every violation.
func scrubOrder(in orderIn) (Order, error) {
	var violations []Violation
	if in.ID == "" {
		violations = append(violations, Violation{Field: "id", Value: "", Constraint: "required"})
	}
	violations = append(violations, in.Validate()...)
	if len(violations) > 0 {
		return Order{}, &RejectionError{Violations: violations}
	}
	// Validate checked this range already; G115 sees only a check in
	// the same function, so the conversion repeats it.
	if in.Qty <= 0 || in.Qty > math.MaxInt32 {
		return Order{}, &RejectionError{Violations: []Violation{{Field: "qty", Value: strconv.Itoa(in.Qty), Constraint: "1..MaxInt32"}}}
	}
	return Order{ID: in.ID, Qty: int32(in.Qty)}, nil
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-scrub-shape/analyzer`. Removing the
`// want` on `Notes` in `analyzer/testdata/src/a/a.go` made it fail with
"unexpected diagnostic", so the test pins the reports.

On `good/`: the analyzer prints nothing, exit 0;
`golangci-lint run ./good/...` prints `0 issues.`, exit 0. Without the
`exclusions` block, `good/order.go:7:14` (`int32(int(o.Qty) / size)`,
past the boundary) is reported by G115 as well, so the path scope is
what keeps it quiet.

## False positives and negatives

- G115 is range-aware only inside one function. A scratch run showed it
  accepts `int32(qty)` after `if qty < math.MinInt32 || qty >
  math.MaxInt32 { return }` in the same function, and reports it after
  `if !fits(qty) { return }`. So in `good/` the range check `Validate`
  already made is repeated next to the conversion in `scrubOrder`.
- False negative: G115 runs per file, not per function and not in "the
  code they call" the catalog names; a narrowing in a helper in another
  file that a scrub function calls is not checked.
- Not built: the catalog's check for division by a scrubbed integer.
  It needs data flow from a scrubbed field to a `/` past the boundary;
  no existing linter for it was looked for, and it was left out of this
  example.
- False negative: a scrub function whose input is not its first
  parameter, or is a type from another package, or a map, is not
  checked. A wire type that no `scrub*` function takes is not checked at
  all.
- False negative: `Validate` reading a field counts even when it never
  constrains it (`_ = in.Qty`).
- False negative: a Join or wrapped sentinel built in a variable and
  returned (`err := errors.Join(...); return err`), or returned from a
  helper, passes; only the returned call expression is read. A sentinel
  wrapped with `%w` from a local variable passes by design.
- False positive: a field acted on only by a library validator through
  a struct-level rule (no field tag) is reported; it needs
  `validate:"-"` or a tag.

## Cost and conflict

Cost: medium, a `Validate` method or tags on every wire input type,
and the naming. The G115 half adds one more rule to the convention:
scrub functions live in files named `scrub*.go`. Conflict: none;
scrub-validate allows "validation tags (from a library or our own) or
... plain Go", and the shape keeps both.

## Tried / didn't work

- Scoping G115 to scrub functions in golangci-lint: v2 exclusion rules
  match by path, linter, text and source line, not by enclosing
  function, so the scope had to be a file name. Built with
  `path-except` above.
- The first `good/scrubOrder` checked only `in.Qty > math.MaxInt32`
  before converting and G115 still reported it
  (`good/scrub.go:62:36: G115: integer overflow conversion int ->
  int32`): it wants both bounds checked in the same function.
