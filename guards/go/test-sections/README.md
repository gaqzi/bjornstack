# test-sections: no Arrange/Act/Assert comments in tests

Kind: script
Status: works
Summary: no Arrange/Act/Assert or Given/When/Then comments in tests

Catalog build-order entry 13 (`guards/go/catalog.md`, list b,
b-test-sections): a grep-style CI check over `_test.go` files.

## Rule enforced

`languages/go.md` test-body-sections, under "Unit tests and
coordinators": a test body runs setup, action and assertion with a
blank line between each, and no comment names a section (`// Arrange`,
`// Act`, `// Assert`, `// Given`, `// When`, `// Then`).

Files:

- `check.sh`: POSIX sh; `find` plus `grep -E -i` over every
  `*_test.go` under the directories given (default `.`). Exits 1 and
  prints `file:line: text` for each flagged line, 2 on a missing
  directory.
- `bad/`: Arrange/Act/Assert comments, a `Given:` comment with text,
  and a joined `When/Then`. Each test carries a comment naming the rule.
- `good/`: the same tests with blank lines only, plus a prose comment
  starting with "When" that the check leaves alone.

## Protocol handoff

- **Rule ids:**
  - b-test-sections: `languages/go.md` test-body-sections § Pattern
    mappings > Unit tests and coordinators.
- **Guard covers:**
  - b-test-sections: a `//` comment in a `_test.go` file that is a
    section word alone, a section word and a colon, or section words
    joined by `&`, `/`, `,`, `+` or `and`.
- **Protocol keeps:**
  - b-test-sections: a section word followed by prose (`// Given a
    user`), a trailing period (`// Act.`), block comments, and helpers
    outside `_test.go` files (`internal/testsetup/a`).

<!-- generated:run -->
## Run

Catalog rows: [b-test-sections](../catalog.md#b-implementable-ourselves)

```sh
$ sh check.sh bad
$ sh check.sh good
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh bad
bad/total_test.go:13:	// Arrange  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:16:	// Act  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:19:	// Assert  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:26:	// Given: no prices  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:29:	// When/Then  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/total.go

```go
// Package bad has tests whose comments name test sections, which
// check.sh flags (b-test-sections, guards/go/catalog.md;
// languages/go.md test-body-sections).
package bad

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
```

### bad/total_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-sections/bad"
)

// b-test-sections: Arrange/Act/Assert comments name the sections.
func TestTotal_TwoPrices(t *testing.T) {
	// Arrange
	prices := []int{3, 4}

	// Act
	got := bad.Total(prices)

	// Assert
	require.Equal(t, 7, got)
}

// b-test-sections: Given/When/Then comments, with text after a colon,
// and a joined "When/Then".
func TestTotal_Empty(t *testing.T) {
	// Given: no prices
	var prices []int

	// When/Then
	require.Equal(t, 0, bad.Total(prices))
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/total.go

```go
// Package good has tests that separate setup, action and assertion
// with blank lines only, which check.sh accepts.
package good

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
```

### good/total_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-sections/good"
)

func TestTotal_TwoPrices(t *testing.T) {
	prices := []int{3, 4}

	got := good.Total(prices)

	require.Equal(t, 7, got)
}

func TestTotal_Empty(t *testing.T) {
	// When the list is empty, Total must not index into it.
	var prices []int

	got := good.Total(prices)

	require.Equal(t, 0, got)
}
```
<!-- /generated:code-good -->

## Run notes

In CI: `sh guards/go/test-sections/check.sh .` from the module
root, or copy the script to `script/`.

## False positives and negatives

The pattern flags a `//` comment that is a section word alone, a
section word followed by a colon and anything (`// Given: a user`), or
section words joined by `&`, `/`, `,`, `+` or `and` (`// Arrange & Act`,
`// When/Then`). Case and leading whitespace do not matter, nor does a
missing space after `//`. Checked on a scratch file:

- Flagged: `// arrange & act`, `// Then:`, `//Assert`.
- Not flagged (false negatives): `// Act.` (trailing period),
  `/* Arrange */` (block comment), `// Given a user` (a section word
  followed by prose with no colon). The last is deliberate: the
  catalog's suggested pattern `^\s*//\s*(arrange|...|then)\b` also
  matches prose such as `// When the cache misses, Load reads the file.`,
  a legitimate comment, and that false positive would be common in
  test files. Telling `// Given a user` from `// When the cache misses`
  needs judgment, so the check takes the narrower pattern.
- Not scanned: non-test `.go` files, and test helpers in `internal/testsetup/a` or
  other non-`_test.go` files.
- False positive: a line inside a raw string literal in a test that
  looks like `// Act` is flagged; grep does not know Go syntax. An
  analyzer walking `ast.File.Comments` would not have this, at the
  cost of a build step.

## Tried / didn't work

- The catalog's pattern as written (`\b` after the word): it flags any
  comment that starts with "When", "Then" or "Given" as prose; dropped
  for the narrower pattern above.
- `grep -P` for `\s` and `\b`: not POSIX and missing from BSD grep;
  the script uses `[[:space:]]` with `-E`, and runs under dash as well
  as bash.
