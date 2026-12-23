# conv-test-type-method

Kind: analyzer
Status: works
Summary: a case name does not repeat what the test name starts with

A go/analysis analyzer that reports a test case name repeating the
type, function or feature, or the method, that its outer test's name
starts with. Catalog
row `c-test-case-names`, unlocked by convention `v-test-type-method`
("Conventions that unlock guards", rank 6), in
`guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **test-names**, under "Unit tests and
coordinators": the outer test's name starts with what it tests,
`Test<Type>_<Method>`, `Test<Type>`, `Test<Func>` or `Test<Feature>`,
and may go on with a sentence. Its character rules (the form of the
outer name, no `/` or non-printing runes in a case name) are row
`b-test-names`, built in `test-names/`. This directory checks only the
words of a case name.

## Rule enforced

`languages/go.md`, rule **test-case-names**, under "Unit tests and
coordinators": "A case name leaves out the type and method, the function
or the feature that the outer test's name starts with."

## How a name is read

After `Test`, the part before the first `_` is the type, function or
feature. The next part is the method when it starts with a capital; when
it starts with a lower-case letter or a digit there is no method, and it
is the first word of the sentence. Every later part is a word of the
sentence. A sentence that starts with a capitalised name
(`TestRun_Tailscale_is_missing`) has that name read as the method.

## What it reports

In `_test.go` files, inside each top-level `func TestXxx(t
*testing.T)` (`TestMain` left out), a constant string passed as the
first argument to `t.Run` or set as a composite literal's `name`
field, that holds the type, function or feature, or the method, as whole
words, case ignored. A word of the sentence is never reported. Each of
the two is split at camel case and must appear as consecutive words: in
`TestLineItem_Total`, "a line item with no quantity" is reported, "a
line with no quantity" is not. Under
`TestLog_Append_a_failed_write_leaves_the_file_as_it_was`, "a failed
sync" passes and "an append after a failed sync" is reported.

## Protocol handoff

- **Convention:** Start the outer test's name with what it tests, as
  `Test<Type>_<Method>`, and leave that out of every case name, which
  says the situation and the outcome.

  ```go
  func TestLineItem_Total(t *testing.T) {
  	t.Run("a line with no quantity is zero", func(t *testing.T) { ... })
  }
  ```

- **Rule ids:**
  - c-test-case-names: `languages/go.md` test-names and
    test-case-names § Pattern mappings > Unit tests and coordinators;
    `tenets/be-your-name.md` vague-test-names § Be Your Name;
    `strategies/parameterized-test-structure.md`
    every-test-named-branch-free § Parameterized Test Structure.
- **Guard covers:**
  - c-test-case-names: a constant `t.Run` name or table `name` field,
    inside a top-level `TestXxx`, holding the outer test's type,
    function or feature, or its method, as whole consecutive words, case
    ignored. The character
    rules are b-test-names.
- **Protocol keeps:**
  - c-test-case-names: sentence quality (situation and outcome);
    inflected forms ("totals") and part of a multi-word type; tables
    declared outside the test and names built at run time; a method
    named with a common word used in its own sense, by
    `//nolint:casenames // <why>`.

<!-- generated:run -->
## Run

Catalog rows: [c-test-case-names](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/conv-test-type-method ./cmd/conv-test-type-method
$ bin/conv-test-type-method ./bad/...
$ bin/conv-test-type-method ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/conv-test-type-method ./bad/...
./bad/cart_test.go:22:10: case name "total of an empty cart is zero" repeats "cart", which TestCart_Total already says (test-case-names)
./bad/cart_test.go:23:10: case name "a cart with two lines sums both" repeats "cart", which TestCart_Total already says (test-case-names)
./bad/cart_test.go:24:10: case name "Total_counts_a_single_line" repeats "total", which TestCart_Total already says (test-case-names)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/analyzer
(exit status 0)
```

```
$ bin/conv-test-type-method ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cart.go

```go
// Package bad sums a shopping cart.
package bad

// Cart holds line totals in cents.
type Cart struct{ Lines []int }

// Total returns the sum of the lines in cents.
func (c Cart) Total() int {
	sum := 0
	for _, l := range c.Lines {
		sum += l
	}
	return sum
}
```

### bad/cart_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/bad"
)

// Flagged: test-case-names ("A case name leaves out the type and
// method, the function or the feature that the outer test's name
// starts with."), catalog row c-test-case-names (convention
// v-test-type-method). The first name repeats the type and the method
// (the report names the first), the second the type, the third the method.
func TestCart_Total(t *testing.T) {
	tests := []struct {
		name string
		cart bad.Cart
		want int
	}{
		{name: "total of an empty cart is zero", cart: bad.Cart{}, want: 0},
		{name: "a cart with two lines sums both", cart: bad.Cart{Lines: []int{100, 250}}, want: 350},
		{name: "Total_counts_a_single_line", cart: bad.Cart{Lines: []int{100}}, want: 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the lines")
		})
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cart.go

```go
// Package good sums a shopping cart.
package good

// Cart holds line totals in cents.
type Cart struct{ Lines []int }

// Total returns the sum of the lines in cents.
func (c Cart) Total() int {
	sum := 0
	for _, l := range c.Lines {
		sum += l
	}
	return sum
}
```

### good/cart_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/good"
)

func TestCart_Total(t *testing.T) {
	tests := []struct {
		name string
		cart good.Cart
		want int
	}{
		{name: "no lines sum to zero", cart: good.Cart{}, want: 0},
		{name: "two lines sum to both prices", cart: good.Cart{Lines: []int{100, 250}}, want: 350},
		{name: "one line sums to its price", cart: good.Cart{Lines: []int{100}}, want: 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the lines")
		})
	}
}

// A case name may repeat a word of the sentence, as "lines" here.
func TestCart_Total_of_equal_lines(t *testing.T) {
	tests := []struct {
		name string
		cart good.Cart
		want int
	}{
		{name: "two lines of 100 sum to 200", cart: good.Cart{Lines: []int{100, 100}}, want: 200},
		{name: "three lines of 100 sum to 300", cart: good.Cart{Lines: []int{100, 100, 100}}, want: 300},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the equal lines")
		})
	}
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/analyzer`.
Renaming a phrase match in the testdata (`"http client"`) made it fail
with "no diagnostic was reported matching", so the reports are pinned.

## Known false positives and negatives

- False positive: a method named with a common word (`Add`, `Get`,
  `Is`, `Run`) fails every case that uses that word in its own
  sense: under `TestCart_Add`, "add two items" is the rule's target,
  but under `TestSet_Is`, "a set is empty" is reported too. Reword or
  `//nolint:casenames // <why>`.
- False positive: a sentence starting with a capitalised name,
  `TestRun_Tailscale_is_missing`, has that name read as the method, so a
  case name under it may not say "tailscale".
- False negative: a method spelled in lower case, `TestCart_total`, is
  read as a sentence, so a case name may say "total"; the testnames
  guard reports the outer name.
- False negative: inflected forms pass: "totals", "ordering",
  "carts". Matching stems would trade these for more false positives.
- False negative: part of a multi-word type passes ("a line" under
  `TestLineItem_Total`).
- False negative: a case table declared outside the test function,
  or a name built at run time, is not judged.
- Whether the rest is a good sentence (situation and outcome) stays
  judgment, as the catalog row says.

## Tried / didn't work

- The testdata first expected "an http error is returned" to be
  reported under `TestHTTPClient_Do`, as if each word of the type
  counted on its own. It was not: the analyzer matches the type's
  words together ("http client"). Matching each word alone would also
  fail "an item with no quantity" under `TestLineItem_Total`, which
  names the situation, so the phrase match stayed and the case now
  pins it.
- The analyzer's `Name` is `casenames`, also the `//nolint` id;
  go/analysis wants an identifier.
