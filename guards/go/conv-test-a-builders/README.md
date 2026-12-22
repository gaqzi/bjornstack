# conv-test-a-builders

Kind: analyzer
Status: works
Summary: `internal/testsetup/a` builders have `With*`, `Modify` and `EdgeCases()`

Guards for the convention **v-test-a-builders**: shared builders live in
package `internal/testsetup/a`, each with `With*` methods and a `Modify` escape hatch,
and every builder declares its edge cases in one method named
`EdgeCases()`. Three go/analysis analyzers check the two catalog rows
it unlocks, on top of a `builders` analyzer that finds the builders of
a `internal/testsetup/a` package and exports them as a package fact.

Convention: `guards/go/catalog.md`, section "Conventions that
unlock guards", subsection "Conventions already in go.md", entry
**v-test-a-builders** (rank 2). The only new part is the name
`EdgeCases()`. It is a proposal the owner has not decided.

## Rules enforced

| Analyzer | Catalog row | Rule (path, heading) |
|---|---|---|
| `wholevalue` | c-test-whole-value | `languages/go.md` test-whole-value, "Unit tests and coordinators"; `strategies/whole-object-assertion.md` step 2 for the float and func exception |
| `modifyfields` | c-builders-states (the `Modify` half) | `languages/go.md` builders-modify, "Test data builders" |
| `edgecases` | c-builders-states (the edge-case half) | `languages/go.md` builders-states, "Test data builders"; `strategies/test-data-builders.md` step 6 declare-edge-cases |

## What each reports

- `testabuilders` (no reports): in a package whose path is `internal/testsetup/a` or ends
  in `/testsetup/a`, a builder is a named type with a `Build()` method that
  takes nothing and returns one named type. It exports
  `builders(OrderBuilder->example.com/.../order.Order,...)` as a
  package fact, with each builder's method names.
- `edgecases`: a builder in a `internal/testsetup/a` package with no method named
  `EdgeCases`. The method's signature is not checked.
- `wholevalue`, in `_test.go` files: a composite literal, elided ones
  inside a slice included, of a type some imported `internal/testsetup/a` builder
  builds; and `require.Equal` or `assert.Equal` whose expected and
  actual arguments select the same field (`want.Total, got.Total`)
  unless the field is a func or a float.
- `modifyfields`, in `_test.go` files: an assignment `x.F = ...` (or
  `x.F.G = ...`) inside a func literal passed to a builder's `Modify`,
  where `F` is set that way in two or more `Test*` functions of the
  package and the builder has no `WithF` method. Every such assignment
  is reported.

## Protocol handoff

- **Convention:** Build test data only through the builders in package
  `internal/testsetup/a`, and compare whole values built from them. Give every
  builder an `EdgeCases()` method returning each edge case by name, and
  give a field a `With*` method once a second test sets it through
  `Modify`.

  ```go
  // internal/testsetup/a/order.go
  func Order() *OrderBuilder                                  { ... }
  func (b *OrderBuilder) WithNote(note string) *OrderBuilder   { ... }
  func (b *OrderBuilder) Modify(fns ...func(*order.Order)) *OrderBuilder { ... }
  func (b *OrderBuilder) NoLines() *OrderBuilder               { ... }
  func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
  	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
  }
  func (b *OrderBuilder) Build() order.Order { return b.o }
  ```

- **Rule ids:**
  - c-test-whole-value: `languages/go.md` test-whole-value § Pattern
    mappings > Unit tests and coordinators;
    `strategies/whole-object-assertion.md` (all steps; step 2
    deterministic-fields for the fallback) § Whole-Object Assertion;
    `strategies/test-data-builders.md` builders-for-input-and-expected
    § Test Data Builders.
  - c-builders-states: `languages/go.md` builders-modify and
    builders-states § Pattern mappings > Test data builders;
    `strategies/test-data-builders.md` named-modifiers,
    named-state-methods, declare-edge-cases § Test Data Builders.
- **Guard covers:**
  - c-test-whole-value: struct literals of any type `internal/testsetup/a` builds, in
    test files; `require.Equal`/`assert.Equal` on one field of two
    values, minus func and float fields.
  - c-builders-states: a builder without `EdgeCases()`; a field set
    through `Modify` in two tests of one package with no `With*`.
- **Protocol keeps:**
  - c-test-whole-value: the step 2 fallback (a field `Equal` cannot
    compare is checked alone, then copied into `want`), taken by nolint;
    comparing through locals, other testify functions (`EqualValues`,
    `Exactly`) or suite methods, which the guard does not see; building
    `want` from the same builder as the input (step 3); proving the
    default first (step 4).
  - c-builders-states: which multi-field states recur and get a named
    state method; what the edge cases are and that `EdgeCases()`
    returns them; a field set through `Modify` in tests of two
    different packages, through a named modifier function, or in a
    helper outside `Test*`.

<!-- generated:run -->
## Run

Catalog rows: [c-test-whole-value](../catalog.md#c-not-mechanically-checkable), [c-builders-states](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/test-a-builders ./cmd/test-a-builders
$ bin/test-a-builders ./bad/...
$ bin/test-a-builders ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/test-a-builders ./bad/...
./bad/internal/testsetup/a/line.go:8:6: builder LineBuilder has no EdgeCases() method: declare what is not the happy path (edgecases)
./bad/order/order_test.go:15:7: struct literal of order.Order, which testsetup/a builds: use a.Order() or add the With* method it lacks (wholevalue)
./bad/order/order_test.go:15:54: struct literal of order.Line, which testsetup/a builds: use a.Line() or add the With* method it lacks (wholevalue)
./bad/order/order_test.go:20:2: Equal compares one field, Cents: compare the whole value built from the same builder (wholevalue)
./bad/order/order_test.go:32:2: Equal compares one field, Gift: compare the whole value built from the same builder (wholevalue)
./bad/order/order_test.go:27:47: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
./bad/order/order_test.go:28:66: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
./bad/order/order_test.go:36:47: field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder (modifyfields)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/analyzer
(exit status 0)
```

```
$ bin/test-a-builders ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/internal/testsetup/a/line.go

```go
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"

// Rule: languages/go.md builders-states, strategies/test-data-builders.md
// declare-edge-cases; catalog row c-builders-states. LineBuilder
// declares no EdgeCases().
type LineBuilder struct{ l order.Line }

func Line() *LineBuilder { return &LineBuilder{l: order.Line{SKU: "apple", Qty: 1, Cents: 120}} }

func (b *LineBuilder) Build() order.Line { return b.l }
```

### bad/internal/testsetup/a/order.go

```go
// Package a holds the shared test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"

type OrderBuilder struct{ o order.Order }

func Order() *OrderBuilder {
	return &OrderBuilder{o: order.Order{ID: "order-1", Lines: []order.Line{Line().Build()}}}
}

func (b *OrderBuilder) Modify(fns ...func(*order.Order)) *OrderBuilder {
	for _, fn := range fns {
		fn(&b.o)
	}
	return b
}

func (b *OrderBuilder) NoLines() *OrderBuilder { b.o.Lines = nil; return b }

func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
}

func (b *OrderBuilder) Build() order.Order { return b.o }
```

### bad/order/order.go

```go
// Package order holds orders and their totals.
package order

// Order is a customer's order.
type Order struct {
	ID       string
	Lines    []Line
	Note     string
	Discount float64
}

// Line is one SKU, its quantity and its unit price in cents.
type Line struct {
	SKU   string
	Qty   int
	Cents int
}

// Summary is what Summarise returns.
type Summary struct {
	ID    string
	Cents int
	Gift  bool
}

// Summarise totals o and marks a gift note.
func Summarise(o Order) Summary {
	cents := 0
	for _, l := range o.Lines {
		cents += l.Qty * l.Cents
	}
	return Summary{ID: o.ID, Cents: cents, Gift: o.Note == "gift"}
}
```

### bad/order/order_test.go

```go
package order_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"
)

func TestSummarise_Cents(t *testing.T) {
	// Rule: languages/go.md test-whole-value; catalog row
	// c-test-whole-value. A struct literal of a type testsetup/a builds.
	o := order.Order{ID: "order-1", Lines: []order.Line{{SKU: "apple", Qty: 2, Cents: 120}}}

	got := order.Summarise(o)

	// Same rule: comparing one field instead of the whole value.
	require.Equal(t, order.Summary{Cents: 240}.Cents, got.Cents, "expected the total in cents")
}

func TestSummarise_Gift(t *testing.T) {
	// Rule: languages/go.md builders-modify; catalog row
	// c-builders-states. Note is set through Modify here and in the
	// next test, and OrderBuilder has no WithNote.
	o := a.Order().Modify(func(o *order.Order) { o.Note = "gift" }).Build()
	want := order.Summarise(a.Order().Modify(func(o *order.Order) { o.Note = "gift" }).Build())

	got := order.Summarise(o)

	require.Equal(t, want.Gift, got.Gift, "expected a gift")
}

func TestSummarise_NoGift(t *testing.T) {
	o := a.Order().Modify(func(o *order.Order) { o.Note = "rush" }).Build()

	got := order.Summarise(o)

	require.Equal(t, order.Summary{ID: "order-1", Cents: 120}, got, "expected no gift")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/internal/testsetup/a/line.go

```go
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"

// LineBuilder builds an order.Line.
type LineBuilder struct{ l order.Line }

// Line starts from one apple at 1.20.
func Line() *LineBuilder { return &LineBuilder{l: order.Line{SKU: "apple", Qty: 1, Cents: 120}} }

func (b *LineBuilder) WithQty(qty int) *LineBuilder { b.l.Qty = qty; return b }

func (b *LineBuilder) NoQty() *LineBuilder { b.l.Qty = 0; return b }

func (b *LineBuilder) EdgeCases() map[string]*LineBuilder {
	return map[string]*LineBuilder{"NoQty": Line().NoQty()}
}

func (b *LineBuilder) Build() order.Line { return b.l }
```

### good/internal/testsetup/a/order.go

```go
// Package a holds the shared test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"

// OrderBuilder builds an order.Order.
type OrderBuilder struct{ o order.Order }

// Order starts from an order of one Line.
func Order() *OrderBuilder {
	return &OrderBuilder{o: order.Order{ID: "order-1", Lines: []order.Line{Line().Build()}}}
}

func (b *OrderBuilder) WithNote(note string) *OrderBuilder { b.o.Note = note; return b }

func (b *OrderBuilder) WithLines(lines ...order.Line) *OrderBuilder { b.o.Lines = lines; return b }

func (b *OrderBuilder) Modify(fns ...func(*order.Order)) *OrderBuilder {
	for _, fn := range fns {
		fn(&b.o)
	}
	return b
}

func (b *OrderBuilder) NoLines() *OrderBuilder { b.o.Lines = nil; return b }

func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
}

func (b *OrderBuilder) Build() order.Order { return b.o }
```

### good/internal/testsetup/a/summary.go

```go
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"

// SummaryBuilder builds an order.Summary.
type SummaryBuilder struct{ s order.Summary }

// Summary starts from a summary of 1.20.
func Summary() *SummaryBuilder { return &SummaryBuilder{s: order.Summary{ID: "order-1", Cents: 120}} }

func (b *SummaryBuilder) WithCents(cents int) *SummaryBuilder { b.s.Cents = cents; return b }

func (b *SummaryBuilder) Gift() *SummaryBuilder { b.s.Gift = true; return b }

func (b *SummaryBuilder) EdgeCases() map[string]*SummaryBuilder {
	return map[string]*SummaryBuilder{"Free": Summary().WithCents(0)}
}

func (b *SummaryBuilder) Build() order.Summary { return b.s }
```

### good/order/order.go

```go
// Package order holds orders and their totals.
package order

// Order is a customer's order.
type Order struct {
	ID       string
	Lines    []Line
	Note     string
	Discount float64
}

// Line is one SKU, its quantity and its unit price in cents.
type Line struct {
	SKU   string
	Qty   int
	Cents int
}

// Summary is what Summarise returns.
type Summary struct {
	ID    string
	Cents int
	Gift  bool
}

// Summarise totals o and marks a gift note.
func Summarise(o Order) Summary {
	cents := 0
	for _, l := range o.Lines {
		cents += l.Qty * l.Cents
	}
	return Summary{ID: o.ID, Cents: cents, Gift: o.Note == "gift"}
}
```

### good/order/order_test.go

```go
package order_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"
)

func TestSummarise_Cents(t *testing.T) {
	o := a.Order().WithLines(a.Line().WithQty(2).Build()).Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().WithCents(240).Build(), got, "expected the total in cents")
}

func TestSummarise_Gift(t *testing.T) {
	o := a.Order().WithNote("gift").Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().Gift().Build(), got, "expected a gift")
}

func TestSummarise_NoGift(t *testing.T) {
	o := a.Order().WithNote("rush").Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().Build(), got, "expected no gift")
}

func TestSummarise_Discount(t *testing.T) {
	o := a.Order().Modify(func(o *order.Order) { o.Discount = 0.1 }).Build()

	require.InDelta(t, 0.1, o.Discount, 0.001, "expected the discount kept")
}
```
<!-- /generated:code-good -->

## Run notes

`cmd/test-a-builders` is a multichecker over the four analyzers, so each
row keeps its own analyzer name and, in golangci-lint, its own nolint id
(`../conv-role-directives/README.md` found that nolint matches the
plugin's name, so each analyzer is registered as its own plugin).

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/analyzer`. Removing the
`// want` on `testdata/src/shop/modify/modify_test.go:19` made it fail with
"unexpected diagnostic: field Note is set through OrderBuilder.Modify
in 2 tests", so the tests pin the reports; the `builders` test pins the
exported fact.

`go vet -vettool=<binary from cmd/test-a-builders> ./bad/...` printed
the same eight reports, and on `./bad/order/` alone the four
`wholevalue` ones, so the builder fact reaches the test package from
`internal/testsetup/a` without `internal/testsetup/a` being in the run. The golangci-lint module
plugin was not rebuilt for this module; the conv-role-directives trial
showed facts crossing packages inside it.

`good/` builds every value
through `internal/testsetup/a`, adds `WithNote`, compares whole values, and keeps one
`Modify` for a field set in one test only (`Discount`, a float checked
with `require.InDelta`).

## Known false positives and negatives

- False negative: `modifyfields` counts tests within one package only.
  go/analysis facts flow from a package to its importers, never between
  sibling test packages, so the same field set through `Modify` in one
  test in each of two packages passes. The catalog's "a script" over
  the whole module would catch it; an analyzer cannot.
- False negative: `modifyfields` sees only func literals passed straight
  to `Modify`; a named modifier function (`Modify(gift)`) is not read.
  Assignments in helpers outside `Test*` functions are not counted
  (`t.Run` callbacks sit inside their `Test*` and do count).
- False positive: `wholevalue` reports every literal of a built type in
  a test, the empty literal included, and a literal a double returns.
  The rule calls such a literal a smell; nolint is the escape where the
  builder really does not fit.
- `wholevalue` judges the field compare by syntax: `want.Total,
  got.Total` is reported, `want.Total, total` (a local holding the
  field) is not. Other testify functions (`EqualValues`, `Exactly`)
  and suite methods (`s.Equal`) are not checked.
- A builder is found by shape: any type in `internal/testsetup/a` with `Build()`
  returning a named type, so a helper there with such a method counts.
  A builder whose `Build` takes `*testing.T` (which b-builders-a
  rejects) is not seen at all.
- `edgecases` asks only for the method's presence; an `EdgeCases()`
  that returns nothing useful passes.

## Tried / didn't work

- Testdata packages shared between analyzers failed on each other's
  `// want` lines (analysistest checks only the analyzer under test),
  so each analyzer has its own testdata package (`facts/internal/testsetup/a`,
  `shop/internal/testsetup/a`, `shop`, `shop/modify`).
- analysistest expects a package fact at the start of the package's
  first file in name order: with the want on `order.go` the test
  reported "unexpected fact" on `line.go:1:1`. The fact's testdata
  package therefore has one file.
- Not tried, ruled out by the go/analysis docs: an object fact on the
  built type. `ExportObjectFact` "panics ... if obj does not belong to
  the package being analyzed" (`go/analysis/analysis.go:149`, x/tools
  v0.53.0), and the built type lives in the domain package, not
  `internal/testsetup/a`. The fact is a package fact on `internal/testsetup/a` keyed by the built
  type's import path and name.
