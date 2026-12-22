# builders-a: internal/testsetup/a builder shape and static ids

Kind: analyzer + lint
Status: works
Summary: `internal/testsetup/a` builders: named `*Builder`, no method docs, `Build()` takes nothing and returns a value, static ids

Catalog build-order entry 22 (`guards/go/catalog.md`, list b,
b-builders-a and b-builders-static-ids): a go/analysis analyzer scoped
to packages whose path ends in `/testsetup/a`, plus a forbidigo rule scoped
to `internal/testsetup/a/` by path.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-builders-a | in `internal/testsetup/a`, `Build()` takes no parameters (no `*testing.T`) and returns one value, not a pointer; no method of a type with a `Build` method (its own or promoted) has a doc comment, and the name of such a type ends in `Builder` | `languages/go.md` builders-a, under "Test data builders" |
| b-builders-static-ids | in `internal/testsetup/a`, no `uuid.New`, `uuid.NewV4`, `uuid.NewV7` (the standard library's `uuid`, go ≥1.27) | `languages/go.md` builders-ids, under "Test data builders"; `strategies/isolated-test-execution.md` realistic-deterministic-defaults |

Files:

- `builders/builders.go`: the analyzer; `cmd/builders/main.go` runs it
  through `singlechecker`.
- `.golangci.yml`: v2, forbidigo with `analyze-types: true` and a
  `pkg: '^uuid$'` filter, excluded everywhere except `(^|/)testsetup/a/` by a
  `path-except` exclusion rule.
- `check.sh`: runs the analyzer, then `golangci-lint run`; exits 1 if
  either reports.
- `bad/internal/testsetup/a/review.go`: a random `uuid.NewV7()` default, doc comments
  on `WithStars` and `Build`, and `Build(t *testing.T) *review.Review`.
- `bad/internal/testsetup/a/reviews.go`: a builder type named `Reviews`.
- `good/internal/testsetup/a/review.go`: `uuid.MustParse` default, no method docs,
  `Build() review.Review`. `good/review/review_test.go` calls
  `uuid.NewV7()` outside `internal/testsetup/a` as a test's scope identity, which
  builders-ids allows and the path scope leaves alone.

## Protocol handoff

- **Rule ids:**
  - b-builders-a: `languages/go.md` builders-a § Pattern mappings >
    Test data builders.
  - b-builders-static-ids: `languages/go.md` builders-ids § Pattern
    mappings > Test data builders;
    `strategies/isolated-test-execution.md`
    realistic-deterministic-defaults § Isolated Test Execution.
- **Guard covers:**
  - b-builders-a: in a package whose path ends in `/testsetup/a`, a `Build`
    method with parameters or a pointer (or more than one) result, and
    a doc comment on any method of a type that has a `Build` method, its
    own or promoted from an embedded type, and such a type whose name
    does not end in `Builder` (interfaces and aliases are not checked).
  - b-builders-static-ids: `uuid.New`, `uuid.NewV4` and `uuid.NewV7`
    of the standard library's `uuid` in `internal/testsetup/a/` files.
- **Protocol keeps:**
  - b-builders-a: builders outside a `internal/testsetup/a` path; the parts of
    builders-a not checked (one file per type, `With*` per field,
    `Modify`, delegating to other builders, panics for unwritten
    states); a `Build` on a non-builder type in `internal/testsetup/a`, by nolint.
  - b-builders-static-ids: random ids from a helper in another package
    or `crypto/rand`; `github.com/google/uuid` and
    `github.com/gofrs/uuid`, which need their own forbid entries.

<!-- generated:run -->
## Run

Catalog rows: [b-builders-a](../catalog.md#b-implementable-ourselves), [b-builders-static-ids](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./builders/...
$ sh check.sh ./bad/...
$ sh check.sh ./bad/...
$ sh check.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh ./bad/...
== builders analyzer (b-builders-a)
./bad/internal/testsetup/a/review.go:26:1: b-builders-a: builder method WithStars has a doc comment; builder methods carry none (go.md builders-a)
./bad/internal/testsetup/a/review.go:32:1: b-builders-a: builder method Build has a doc comment; builder methods carry none (go.md builders-a)
./bad/internal/testsetup/a/review.go:34:30: b-builders-a: Build takes parameters; it takes no *testing.T or anything else (go.md builders-a)
./bad/internal/testsetup/a/review.go:34:45: b-builders-a: Build returns a pointer; return a value so each build is independent (go.md builders-a)
./bad/internal/testsetup/a/reviews.go:7:6: b-builders-a: a builder type's name ends in Builder; rename Reviews (go.md builders-a)
exit status 3
== golangci-lint forbidigo (b-builders-static-ids)
bad/internal/testsetup/a/review.go:20:14: use of `uuid.NewV7` forbidden because "b-builders-static-ids: a builder sets a static UUID with uuid.MustParse, never a random one (go.md builders-ids)" (forbidigo)
		ID:        uuid.NewV7(), // b-builders-static-ids: a random default id
		           ^
1 issues:
* forbidigo: 1
(exit status 1)
```

```
$ sh check.sh ./bad/...
== builders analyzer (b-builders-a)
./bad/internal/testsetup/a/review.go:26:1: b-builders-a: builder method WithStars has a doc comment; builder methods carry none (go.md builders-a)
./bad/internal/testsetup/a/review.go:32:1: b-builders-a: builder method Build has a doc comment; builder methods carry none (go.md builders-a)
./bad/internal/testsetup/a/review.go:34:30: b-builders-a: Build takes parameters; it takes no *testing.T or anything else (go.md builders-a)
./bad/internal/testsetup/a/review.go:34:45: b-builders-a: Build returns a pointer; return a value so each build is independent (go.md builders-a)
./bad/internal/testsetup/a/reviews.go:7:6: b-builders-a: a builder type's name ends in Builder; rename Reviews (go.md builders-a)
exit status 3
== golangci-lint forbidigo (b-builders-static-ids)
bad/internal/testsetup/a/review.go:20:14: use of `uuid.NewV7` forbidden because "b-builders-static-ids: a builder sets a static UUID with uuid.MustParse, never a random one (go.md builders-ids)" (forbidigo)
		ID:        uuid.NewV7(), // b-builders-static-ids: a random default id
		           ^
1 issues:
* forbidigo: 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./builders/...
ok  	github.com/gaqzi/bjornstack/guards/go/builders-a/builders
(exit status 0)
```

```
$ sh check.sh ./good/...
== builders analyzer (b-builders-a)
== golangci-lint forbidigo (b-builders-static-ids)
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/internal/testsetup/a/review.go

```go
// Package a holds the shared test data builders. This one breaks
// b-builders-a and b-builders-static-ids (guards/go/catalog.md;
// languages/go.md builders-a, builders-ids).
package a

import (
	"testing"
	"time"
	"uuid"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/bad/review"
)

// ReviewBuilder builds a review.Review.
type ReviewBuilder struct{ r review.Review }

// Review returns a builder for a five-star review.
func Review() *ReviewBuilder {
	return &ReviewBuilder{r: review.Review{
		ID:        uuid.NewV7(), // b-builders-static-ids: a random default id
		Stars:     5,
		CreatedAt: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
	}}
}

// WithStars sets the rating. b-builders-a: a doc comment on a method.
func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder {
	b.r.Stars = n
	return b
}

// Build returns the review. b-builders-a: takes *testing.T, returns a
// pointer, and has a doc comment.
func (b *ReviewBuilder) Build(t *testing.T) *review.Review {
	t.Helper()
	r := b.r
	return &r
}
```

### bad/internal/testsetup/a/reviews.go

```go
package a

import "github.com/gaqzi/bjornstack/guards/go/builders-a/bad/review"

// Reviews builds a list of review.Review. b-builders-a: a builder type's
// name ends in Builder.
type Reviews struct{ reviews []review.Review }

func (r *Reviews) Build() []review.Review {
	return r.reviews
}
```

### bad/review/review.go

```go
// Package review owns product reviews.
package review

import (
	"time"
	"uuid"
)

// Review is one customer's rating of a product.
type Review struct {
	ID        uuid.UUID
	Stars     int
	CreatedAt time.Time
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/internal/testsetup/a/review.go

```go
// Package a holds the shared test data builders (languages/go.md
// builders-a, builders-ids).
package a

import (
	"time"
	"uuid"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/good/review"
)

// ReviewBuilder builds a review.Review.
type ReviewBuilder struct{ r review.Review }

// Review returns a builder for a five-star review with a static id.
func Review() *ReviewBuilder {
	return &ReviewBuilder{r: review.Review{
		ID:        uuid.MustParse("0193c1a2-7b00-7000-8000-000000000001"),
		Stars:     5,
		CreatedAt: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC),
	}}
}

func (b *ReviewBuilder) WithStars(n int) *ReviewBuilder {
	b.r.Stars = n
	return b
}

func (b *ReviewBuilder) Build() review.Review {
	return b.r
}
```

### good/review/review.go

```go
// Package review owns product reviews.
package review

import (
	"time"
	"uuid"
)

// Review is one customer's rating of a product.
type Review struct {
	ID        uuid.UUID
	Stars     int
	CreatedAt time.Time
}
```

### good/review/review_test.go

```go
package review_test

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/good/internal/testsetup/a"
)

// A random id outside testsetup/a, as a test's scope identity, is not
// flagged: b-builders-static-ids covers the builders only.
func TestReview_BuildsAreIndependent(t *testing.T) {
	scope := uuid.NewV7()
	builder := a.Review()
	first := builder.Build()

	second := builder.WithStars(1).Build()

	require.NotEqual(t, scope, first.ID)
	require.Equal(t, 5, first.Stars, "second build changed the first: %v", second)
}
```
<!-- /generated:code-good -->

## Run notes

`exit status 3` is `singlechecker` reporting findings.

Recorded with go 1.27.5, golang.org/x/tools v0.54.0, golangci-lint 2.16.0.

## False positives and negatives

- The path scope matters: with the `exclusions` block removed,
  forbidigo also reports `good/review/review_test.go:15:11` (the scope
  identity in a test), which builders-ids allows. Checked by running
  without the block.
- False negative: a random id from a helper (`a.newID()` calling
  `uuid.NewV7()` in another package, or `crypto/rand` bytes) is not
  seen. `github.com/google/uuid` and `github.com/gofrs/uuid` need a
  second forbid entry with their package path (not added or run here;
  a-new-stdlib's depguard keeps new code off them).
- False negative: a builder outside a `internal/testsetup/a` package path (a
  `testutil` package of builders) is not checked by either rule.
- False negative: a doc comment on a method of a type with no `Build`
  method is not reported, including one a builder gets by embedding
  that type.
- False positive: a `Build` method on a non-builder helper type in
  `internal/testsetup/a` (a `Build` that compiles a fixture and needs `t`) is
  flagged, for its method docs and, unless its name ends in `Builder`,
  for its name; the analyzer cannot tell builders from other types.
- revive's `exported` rule (a-doc-exported) wants a doc comment on every
  exported method, and builders-a forbids them on builders. The shipped
  golangci-core and revive configs exclude
  `exported method .*Builder\.` in `internal/testsetup/a/` paths, which is why the
  analyzer holds every builder to that name. Types, constructors and
  other types' methods there still need their comments.
- Known limit: a method declared through an alias of a builder
  (`type RB = ReviewBuilder`, then `func (b *RB) WithStars`) stays in
  conflict: revive asks for a comment on `RB.WithStars`, builders-a
  reports the comment, and nothing says to rename the alias.
- Not checked: one file per type, `With*` per field, `Modify`, a
  builder using another object's builder, panics for unwritten states.

## Tried / didn't work

- `path-except: '/test/a/'` first: it matched `bad/test/a/review.go`
  here but missed a `test/a/` at the module root, since golangci-lint
  matches against the path relative to the module root, which has no
  leading slash there. Checked on a scratch module with
  `test/a/a.go` calling `uuid.New()`: `0 issues` with `'/test/a/'`,
  one forbidigo report with `'(^|/)test/a/'`.
