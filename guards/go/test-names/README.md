# test-names

Kind: analyzer
Status: works
Summary: test names start with what they test, case names hold no `/`

A go/analysis analyzer that reports an outer test not named
`Test<Subject>` or `Test<Type>_<Method>`, alone or followed by a
sentence, and a case name holding `/` or a non-printing character.
Catalog row `b-test-names`, build order 27, in `guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **test-names**, under "Unit tests and
coordinators": "Start a `Test` function's name with what it tests:
`Test<Type>_<Method>`, `Test<Type>` when no single method is the
subject, `Test<Func>` for a plain function, or `Test<Feature>` when the
subject is a feature, as in a black-box test." What follows is nothing
for a suite runner, nothing or what all the cases share for a test with
cases, and otherwise the situation and the outcome as a sentence, "in
lower case with `_` between the words; a proper name or a name from the
code keeps its capitals". Keep `/`, which splits a `-run` filter, and
non-printing characters out of case names.

## How a name is read

After `Test`, the part before the first `_` is the type, function or
feature. The next part is the method when it starts with a capital; when
it starts with a lower-case letter or a digit there is no method, and it
is the first word of the sentence. Every later part is a word of the
sentence. A sentence that starts with a capitalised name
(`TestRun_Tailscale_is_missing`) has that name read as the method.

## What it reports

In `_test.go` files only:

- A top-level `func TestXxx(t *testing.T)` whose type, function or
  feature does not start with a capital, as `Test_Total`.
- One with a sentence that holds an empty part (`TestCart__total`,
  `TestCart_`) or no word starting with a lower-case letter
  (`TestCart_Total_Empty`, `TestServer_204`).
- A method in lower case: `TestCart_total`, one word after the type,
  where the type in the package under test has an exported method equal
  to the word but for case and no method of exactly that name. Promoted
  methods, pointer receivers, interface and generic types count; fields
  do not. An external test package looks in its import of the package it
  is named after; a type not found there gives no finding.
- A constant string passed as the first argument to `Run` on a
  `*testing.T`, or set as the `name` field of a composite literal (the
  table-case convention), that holds `/` or a rune for which
  `unicode.IsPrint` is false. Named constants count; a name built at
  run time is not judged.

`TestMain`, benchmarks and fuzz tests are not judged.

## Protocol handoff

- **Rule ids:**
  - b-test-names: `languages/go.md` test-names § Pattern mappings > Unit
    tests and coordinators.
- **Guard covers:**
  - b-test-names: an outer test name whose subject does not start with a
    capital, or whose sentence holds an empty part or no lower-case
    word; a `Test<Type>_<method>` spelling an exported method of the
    package under test in lower case; a constant `t.Run` name or table
    `name` field holding `/` or a non-printing character.
- **Protocol keeps:**
  - b-test-names: whether a `TestTotal` tests a plain function or a
    method whose type was left out; whether a test without cases has a
    sentence, and whether the sentence states the situation and the
    outcome; a method in lower case followed by more words; case names
    built at run time and `b.Run` names; whether a case name is a
    sentence.

<!-- generated:run -->
## Run

Catalog rows: [b-test-names](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/test-names ./cmd/test-names
$ bin/test-names ./bad/...
$ bin/test-names ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/test-names ./bad/...
./bad/cart_test.go:35:6: test TestCart_total is not named Test<Type>_<Method> (test-names)
./bad/cart_test.go:22:10: case name "one item/no discount" holds '/', which splits a -run filter (test-names)
./bad/cart_test.go:36:8: case name "sum 1+1/2" holds '/', which splits a -run filter (test-names)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/test-names/analyzer
(exit status 0)
```

```
$ bin/test-names ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cart.go

```go
// Package bad breaks languages/go.md test-names (catalog row
// b-test-names, guards/go/catalog.md) in its test file.
package bad

// Cart holds line item prices in cents.
type Cart struct{ Prices []int }

// Total sums the prices.
func (c Cart) Total() int {
	sum := 0
	for _, p := range c.Prices {
		sum += p
	}
	return sum
}
```

### bad/cart_test.go

```go
// Rule: languages/go.md test-names, catalog b-test-names. TestCart_total
// spells the method in lower case, and two case names hold '/', which
// -run reads as a nesting level: `-run 'TestTotal/^one_item$'` selects
// "one item/no discount" as if it were a case named "one item".
// TestTotal names no type, yet passes: the analyzer cannot tell it
// from a test of a plain function Total (see README).
package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/test-names/bad"
)

func TestTotal(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "empty cart is 0", prices: nil, want: 0},
		{name: "one item/no discount", prices: []int{500}, want: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := bad.Cart{Prices: tc.prices}.Total()

			if got != tc.want {
				t.Errorf("expected total %d, got %d", tc.want, got)
			}
		})
	}
}

func TestCart_total(t *testing.T) {
	t.Run("sum 1+1/2", func(t *testing.T) {
		got := bad.Cart{Prices: []int{1, 1}}.Total()

		if got != 2 {
			t.Errorf("expected total 2, got %d", got)
		}
	})
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cart.go

```go
// Package good follows languages/go.md test-names (catalog row
// b-test-names, guards/go/catalog.md) in its test file.
package good

// Cart holds line item prices in cents.
type Cart struct{ Prices []int }

// Total sums the prices.
func (c Cart) Total() int {
	sum := 0
	for _, p := range c.Prices {
		sum += p
	}
	return sum
}
```

### good/cart_test.go

```go
// Follows languages/go.md test-names, catalog b-test-names: the outer
// test is Test<Type>_<Method>, alone or followed by a sentence in
// lower case, and each case name is a sentence with no
// '/', so `go test -run 'TestCart_Total/one_item'` selects a case.
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-names/good"
)

func TestCart_Total(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "no items sum to zero", prices: nil, want: 0},
		{name: "one item sums to its price", prices: []int{500}, want: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := good.Cart{Prices: tc.prices}.Total()

			require.Equal(t, tc.want, got, "expected the cart's total")
		})
	}
}

func TestCart_Total_leaves_the_prices_as_they_were(t *testing.T) {
	cart := good.Cart{Prices: []int{500, 250}}

	cart.Total()

	require.Equal(t, []int{500, 250}, cart.Prices, "expected Total to keep the prices")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/test-names/analyzer`.

Why `/` matters, seen on `bad/`: `go test -run 'TestTotal/^one_item$' -v`
runs `TestTotal/one_item/no_discount`, because `-run` reads the `/` in
the case name as a nesting level.

## Known false positives and negatives

- False negative: `TestTotal` passes. The name alone cannot tell a test
  of a type's method left unnamed from a test of a plain function
  `Total`. `bad/cart_test.go` keeps such a test to show it.
- False negative: a method in lower case followed by more words,
  `TestCart_total_is_zero`, reads as a sentence.
- False positive: a one-word sentence that is, but for case, an exported
  method of the type, meant as a word, is reported; add a second word.
- False positive: a `name` field in any composite literal in a test
  file is judged, not only a table case, so test data such as
  `User{name: "a/b"}` is reported.
- Not seen: case names built at run time (`fmt.Sprintf`), and
  `b.Run`/`f.Fuzz` names.
- The analyzer does not judge whether a sentence or a case name says the
  situation and the outcome; that half stays with review.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("testnames", New)`, list the module in
`.custom-gcl.yml`, enable `testnames` under `linters.settings.custom`.
Not run for this analyzer.

## Tried / didn't work

- A `TestHelperNotATest(t *testing.T, n int)` in the analysistest data
  to prove the signature check: the package then fails to type-check
  as a test (`wrong signature for TestHelperNotATest`), so analysistest
  skips it. Such a function cannot exist in a test file at all; the
  case was dropped.
- Resolving every `TestX_Y` against the package (X a type, Y its
  method) would catch `TestTotal` and misnamed types, but reports
  scenario tests such as `TestCheckout_EndToEnd`; only a method spelled
  in lower case is looked up.
