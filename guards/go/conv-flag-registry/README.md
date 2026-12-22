# conv-flag-registry

Kind: script
Status: works
Summary: each rollout flag is tested off and on and carries an unexpired marker

The guard that convention **v-flag-registry** unlocks: a CI script
over the module that fails a rollout flag no test runs off and on, and
a flag with no expiry or a past one. Convention rank 20 in "Conventions
that unlock guards", `guards/go/catalog.md`; it unlocks row
`c-flag-test` and gives `b-flag-expiry` the registration shape it was
waiting for.

## The convention

Rollout flags are constants in one package, read only through it, each
with its expiry, and each tested off and on through one helper:

```go
//bs:flag expires=2027-03-01
const VATIncluded Flag = "vat-included"

if flags.On(ctx, flags.VATIncluded) { ... }

flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
	Act: total(10000, 0), Off: is(10000), On: is(12500),
})
```

`flags/registry.go` (`Flag`, `With`, `On`) and `flagtest/flagtest.go`
(`Case`, `OffOn`) in `good/` are the package and helper a project
writes once. `Case` keeps the off and on assertions apart, so the test
body needs no `if` (b-no-test-logic).

## Rules enforced

- `languages/go.md`, rule **flag-test**, under "Flags": a helper runs
  one test body with the flag off and on, each with its own assertions.
- `languages/go.md`, rule **proto-flag-expiry**, under "For the
  protocols": a rollout flag carries a dated expiry marker that tooling
  can find and escalate when the date passes.
- Both serve `strategies/flag-your-changes.md`.

## What it reports

`check.sh [dir]` reads every non-test `.go` file under a directory
named `flags`. A flag constant is a line `Name Flag =` or `const Name
Flag =`. For each one:

- b-flag-expiry: no `//bs:flag expires=YYYY-MM-DD` on the line above
  fails, and so does a date before today (`TODAY=YYYY-MM-DD` overrides
  today).
- c-flag-test: no `_test.go` file under `dir` holding
  `flagtest.OffOn(<t>, flags.Name,` (or `OffOn[T](`) fails.

Exit 0 when clean, 1 when a flag is reported, 2 when `dir` is missing
or holds no `flags` package.

## Protocol handoff

- **Convention:** Declare each rollout flag as a constant of type
  `Flag` in the one `flags` package, with `//bs:flag expires=YYYY-MM-DD`
  on the line above, and read it only through that package. Test every
  flag off and on through `flagtest.OffOn`, with its own assertions per
  run.

  ```go
  //bs:flag expires=2027-03-01
  const VATIncluded Flag = "vat-included"

  flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
  	Act: total(10000, 0), Off: is(10000), On: is(12500),
  })
  ```

- **Rule ids:**
  - c-flag-test: `languages/go.md` flag-test § Pattern mappings >
    Flags; `strategies/flag-your-changes.md` wire-behind-flag-off §
    Flag Your Changes.
  - b-flag-expiry: `languages/go.md` proto-flag-expiry § For the
    protocols; `strategies/flag-your-changes.md` name-and-classify-flag,
    remove-rollout-flags § Flag Your Changes.
- **Guard covers:**
  - c-flag-test: a flag constant in `flags` that no test under the
    directory passes to `flagtest.OffOn`.
  - b-flag-expiry: a flag constant with no expiry marker on the line
    above, or a malformed one, and a marker past its date.
- **Protocol keeps:**
  - c-flag-test: what each run asserts; reading flags only through the
    package (a flag read by its string or a flag service called
    directly passes).
  - b-flag-expiry: removing the flag, or moving the date with a reason,
    once CI escalates.

<!-- generated:run -->
## Run

Catalog rows: [c-flag-test](../catalog.md#c-not-mechanically-checkable), [b-flag-expiry](../catalog.md#b-implementable-ourselves)

```sh
$ env TODAY=2026-12-15 sh check.sh bad
$ env TODAY=2026-12-15 sh check.sh bad
$ env TODAY=2026-12-15 sh check.sh good
$ sh names-test.sh
$ go test ./...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ env TODAY=2026-12-15 sh check.sh bad
bad/flags/flags.go:16: flag FreeShipping is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:19: flag NewBanner has no //bs:flag expires=YYYY-MM-DD marker on the line above (b-flag-expiry)
bad/flags/flags.go:19: flag NewBanner is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:25: flag OldRounding expired on 2026-06-01: remove the flag or move the date with a reason (b-flag-expiry)
bad/flags/flags.go:25: flag OldRounding is never passed to flagtest.OffOn in a test (c-flag-test)
(exit status 1)
```

```
$ env TODAY=2026-12-15 sh check.sh bad
bad/flags/flags.go:16: flag FreeShipping is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:19: flag NewBanner has no //bs:flag expires=YYYY-MM-DD marker on the line above (b-flag-expiry)
bad/flags/flags.go:19: flag NewBanner is never passed to flagtest.OffOn in a test (c-flag-test)
bad/flags/flags.go:25: flag OldRounding expired on 2026-06-01: remove the flag or move the date with a reason (b-flag-expiry)
bad/flags/flags.go:25: flag OldRounding is never passed to flagtest.OffOn in a test (c-flag-test)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ env TODAY=2026-12-15 sh check.sh good
(exit status 0)
```

```
$ sh names-test.sh
ok a flag in a file with a space is checked
ok a flag tested in a file with a space passes
ok an unreadable flag file exits 2
ok an unreadable test file exits 2
(exit status 0)
```

```
$ go test ./...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/checkout
?   	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flagtest	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/checkout
?   	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flagtest	[no test files]
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/checkout/checkout.go

```go
// Package checkout prices an order.
package checkout

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags"
)

// Total returns the order total in öre: with VAT when VATIncluded is
// on, and without shipping over 50000 öre when FreeShipping is on.
func Total(ctx context.Context, cents, shipping int64) int64 {
	if flags.On(ctx, flags.VATIncluded) {
		cents = cents * 125 / 100
	}
	if flags.On(ctx, flags.FreeShipping) && cents > 50000 {
		shipping = 0
	}
	return cents + shipping
}
```

### bad/checkout/checkout_test.go

```go
package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flagtest"
)

func total(cents, shipping int64) func(context.Context) int64 {
	return func(ctx context.Context) int64 { return checkout.Total(ctx, cents, shipping) }
}

func is(want int64) func(*testing.T, int64) {
	return func(t *testing.T, got int64) {
		t.Helper()
		require.Equal(t, want, got, "expected the total to match")
	}
}

func TestTotal_VATIncluded(t *testing.T) {
	flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
		Act: total(10000, 0),
		Off: is(10000),
		On:  is(12500),
	})
}

// FreeShipping is tested only with the flag on, by hand: c-flag-test
// wants it through flagtest.OffOn.
func TestTotal_FreeShipping(t *testing.T) {
	got := checkout.Total(flags.With(context.Background(), flags.FreeShipping), 60000, 4900)

	require.Equal(t, int64(60000), got, "expected shipping waived")
}
```

### bad/flags/flags.go

```go
package flags

// The flags below break v-flag-registry (guards/go/catalog.md,
// "Conventions that unlock guards"; rows c-flag-test and
// b-flag-expiry).

// VATIncluded shows prices with VAT. It follows the convention.
//
//bs:flag expires=2027-03-01
const VATIncluded Flag = "vat-included"

// FreeShipping waives shipping over 500 SEK. Breaks c-flag-test: no
// test runs it through flagtest.OffOn.
//
//bs:flag expires=2027-06-01
const FreeShipping Flag = "free-shipping"

// Breaks b-flag-expiry: no expiry marker.
const NewBanner Flag = "new-banner"

// OldRounding rounds to whole kronor. Breaks b-flag-expiry: its
// expiry date has passed.
//
//bs:flag expires=2026-06-01
const OldRounding Flag = "old-rounding"
```

### bad/flags/registry.go

```go
// Package flags holds every rollout flag and is the only way to read
// one (v-flag-registry, guards/go/catalog.md).
package flags

import "context"

// Flag names a rollout flag.
type Flag string

type ctxKey struct{}

// With returns ctx with the given flags on; every other flag is off.
func With(ctx context.Context, on ...Flag) context.Context {
	set := map[Flag]bool{}
	for _, f := range on {
		set[f] = true
	}
	return context.WithValue(ctx, ctxKey{}, set)
}

// On reports whether f is on in ctx.
func On(ctx context.Context, f Flag) bool {
	set, _ := ctx.Value(ctxKey{}).(map[Flag]bool)
	return set[f]
}
```

### bad/flagtest/flagtest.go

```go
// Package flagtest runs one test body with a flag off and on.
package flagtest

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags"
)

// Case is one flagged change: Act runs the code under test, Off
// asserts nothing changed, On asserts the new behaviour.
type Case[T any] struct {
	Act func(ctx context.Context) T
	Off func(t *testing.T, got T)
	On  func(t *testing.T, got T)
}

// OffOn runs c.Act with f off, then on, each with its own assertion.
func OffOn[T any](t *testing.T, f flags.Flag, c Case[T]) {
	t.Helper()
	t.Run("off", func(t *testing.T) {
		c.Off(t, c.Act(context.Background()))
	})
	t.Run("on", func(t *testing.T) {
		c.On(t, c.Act(flags.With(context.Background(), f)))
	})
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/checkout/checkout.go

```go
// Package checkout prices an order.
package checkout

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags"
)

// Total returns the order total in öre: with VAT when VATIncluded is
// on, and without shipping over 50000 öre when FreeShipping is on.
func Total(ctx context.Context, cents, shipping int64) int64 {
	if flags.On(ctx, flags.VATIncluded) {
		cents = cents * 125 / 100
	}
	if flags.On(ctx, flags.FreeShipping) && cents > 50000 {
		shipping = 0
	}
	return cents + shipping
}
```

### good/checkout/checkout_test.go

```go
package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flagtest"
)

func total(cents, shipping int64) func(context.Context) int64 {
	return func(ctx context.Context) int64 { return checkout.Total(ctx, cents, shipping) }
}

func is(want int64) func(*testing.T, int64) {
	return func(t *testing.T, got int64) {
		t.Helper()
		require.Equal(t, want, got, "expected the total to match")
	}
}

func TestTotal_VATIncluded(t *testing.T) {
	flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
		Act: total(10000, 0),
		Off: is(10000),
		On:  is(12500),
	})
}

func TestTotal_FreeShipping(t *testing.T) {
	flagtest.OffOn(t, flags.FreeShipping, flagtest.Case[int64]{
		Act: total(60000, 4900),
		Off: is(64900),
		On:  is(60000),
	})
}
```

### good/flags/flags.go

```go
package flags

// VATIncluded shows prices with VAT.
//
//bs:flag expires=2027-03-01
const VATIncluded Flag = "vat-included"

// FreeShipping waives shipping over 500 SEK.
//
//bs:flag expires=2027-06-01
const FreeShipping Flag = "free-shipping"
```

### good/flags/registry.go

```go
// Package flags holds every rollout flag and is the only way to read
// one (v-flag-registry, guards/go/catalog.md).
package flags

import "context"

// Flag names a rollout flag.
type Flag string

type ctxKey struct{}

// With returns ctx with the given flags on; every other flag is off.
func With(ctx context.Context, on ...Flag) context.Context {
	set := map[Flag]bool{}
	for _, f := range on {
		set[f] = true
	}
	return context.WithValue(ctx, ctxKey{}, set)
}

// On reports whether f is on in ctx.
func On(ctx context.Context, f Flag) bool {
	set, _ := ctx.Value(ctxKey{}).(map[Flag]bool)
	return set[f]
}
```

### good/flagtest/flagtest.go

```go
// Package flagtest runs one test body with a flag off and on.
package flagtest

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags"
)

// Case is one flagged change: Act runs the code under test, Off
// asserts nothing changed, On asserts the new behaviour.
type Case[T any] struct {
	Act func(ctx context.Context) T
	Off func(t *testing.T, got T)
	On  func(t *testing.T, got T)
}

// OffOn runs c.Act with f off, then on, each with its own assertion.
func OffOn[T any](t *testing.T, f flags.Flag, c Case[T]) {
	t.Helper()
	t.Run("off", func(t *testing.T) {
		c.Off(t, c.Act(t.Context()))
	})
	t.Run("on", func(t *testing.T) {
		c.On(t, c.Act(flags.With(t.Context(), f)))
	})
}
```
<!-- /generated:code-good -->

## Run notes

`go test -count=1 ./...` passes both `checkout` packages: in `good/`
each flag's off and on runs assert their own totals; in `bad/`
`FreeShipping` is tested by hand with the flag on only, which passes
`go test` and is what the script catches.

On `good/`, also with no `TODAY` (run on 2026-12-15), the script prints nothing and exits 0. With `TODAY=2027-04-01` it prints
`good/flags/flags.go:6: flag VATIncluded expired on 2027-03-01: remove
the flag or move the date with a reason (b-flag-expiry)`, exit 1, so
the date check escalates as the clock moves.

## False positives and negatives

- False negative: the script does not check "read only through it". A
  flag read through a string (`flags.On(ctx, "free-shipping")`) or a
  flag service called directly passes. A `forbidigo` or `depguard` rule
  on the flag client outside `flags` would cover that; not built here.
- False negative: a test that passes the flag to `OffOn` with
  assertions that prove nothing passes; what each run asserts stays
  judgment.
- False negative: `OffOn` in a test outside `dir`, or a call split over
  lines with the flag on the next line, is not found (a false positive
  for that flag, which is reported untested).
- False positive: any constant of a type named `Flag` under a `flags`
  directory is read as a rollout flag, a command-line flag type
  included.
- A malformed marker (`expires=2027-3-1`) counts as no marker.

## Cost and conflict

Cost: medium; one flags package and one test helper per project, and a
project on a flag service wraps its client in `flags`. Conflict: none.

## Tried / didn't work

- The first version used an awk variable named `exp`, which is awk's
  built-in exponent function: awk failed with a syntax error, and the
  script still exited 0 on `bad/` because the loop read no flags. The
  variable is now `expiry`, a failing awk exits 2, and a directory with
  no `flags` package exits 2 instead of passing.
