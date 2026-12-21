# conv-panic-shape

Kind: analyzer
Status: works
Summary: panics name an invariant or say unreachable

The guard that convention **v-panic-shape** unlocks: rank 14 under
"Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-fail-loud`.
Result: **works**. Mechanism: a go/analysis analyzer (the catalog's
first choice) with analysistest tests and a singlechecker, laid out as
`guards/no-test-logic`.

## The convention

A panic says which allowed case it is, and `recover` sits only in a
function marked as one of fail-loud's two recover places:

```go
panic("invariant: ledger total below zero")
panic("unreachable")
func MustParse(s string) Rule { ... panic(err) ... }

//bs:recover
func (p *parser) recoverErr(errp *error) { ... }
```

## Rule enforced

- `languages/go.md`, rule **fail-loud**, under `### Unit tests and
  coordinators`: panic only for a broken invariant, with a message
  naming it; for misuse such as a `Must` helper used at
  initialisation; or as `panic("unreachable")`. Outside a parser's
  exported functions and the outermost HTTP middleware or gRPC
  interceptors, nothing recovers a panic.

## What it reports

- A call of the builtin `panic` whose argument is not a string
  constant (a literal, a named constant or a constant expression)
  equal to `unreachable` or starting `invariant: ` with text after it.
  It passes anyway when the enclosing top-level function is named
  `Must*` (methods too), is marked `//bs:recover`, or is in a `test/a`
  package (a builder's panic for a state not written yet), or when the
  panic's value has a concrete type that a `//bs:recover` function of
  the package asserts the recovered value to (`r.(parseError)`, or a
  `case parseError:` in a type switch): a parser unwinding to its own
  recover.
- A call of the builtin `recover` outside a top-level function whose
  doc comment has a `//bs:recover` line (a func literal deferred inside
  a marked function counts as inside it).

A shadowing `panic := ...` is not the builtin and is left alone.

## Protocol handoff

- **Convention:** Panic only with a constant message starting
  `invariant: ` that names what broke, with `"unreachable"`, or inside
  a `Must*` function. Call `recover` only in a function whose doc
  comment carries `//bs:recover`: a parser's exported functions and the
  outermost HTTP middleware or gRPC interceptor.

  ```go
  panic("invariant: ledger total below zero")
  panic("unreachable")
  func MustParse(s string) Rule { ... panic(err) ... }

  //bs:recover
  func (p *parser) recoverErr(errp *error) { ... }
  ```

- **Rule ids:**
  - c-fail-loud: `languages/go.md` fail-loud § Pattern mappings > Unit
    tests and coordinators.
- **Guard covers:**
  - c-fail-loud: every builtin `panic` whose argument is not such a
    constant, outside `Must*`, `//bs:recover` functions and `test/a`
    builders (a parser's own unwinding panic passes when its
    `//bs:recover` function asserts that type); every `recover` outside
    a `//bs:recover` function. The `os.Exit` half is a-deep-exit.
- **Protocol keeps:**
  - c-fail-loud: whether the invariant is really broken and the message
    means something; placing `//bs:recover` only on a parser's or the
    outermost middleware's function; panics in helpers a `Must*`
    calls; the functions that call a helper wrapping `recover`. C10:
    conv-role-directives reports the `//bs:recover` directive.

<!-- generated:run -->
## Run

Catalog rows: [c-fail-loud](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/panic-shape ./cmd/panic-shape
$ bin/panic-shape ./bad/...
$ bin/panic-shape ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/panic-shape ./bad/...
./bad/ledger.go:20:3: panic message is not a constant "invariant: <what broke>" or "unreachable": return an error, or name the invariant (c-fail-loud, languages/go.md fail-loud)
./bad/ledger.go:28:3: panic message is not a constant "invariant: <what broke>" or "unreachable": return an error, or name the invariant (c-fail-loud, languages/go.md fail-loud)
./bad/ledger.go:40:2: panic message is not a constant "invariant: <what broke>" or "unreachable": return an error, or name the invariant (c-fail-loud, languages/go.md fail-loud)
./bad/ledger.go:46:11: recover outside a //bs:recover function: only a parser's exported functions and the outermost middleware recover (c-fail-loud, languages/go.md fail-loud)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-panic-shape/analyzer
(exit status 0)
```

```
$ bin/panic-shape ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/ledger.go

```go
// Breaks c-fail-loud (guards/go/catalog.md, v-panic-shape): panics
// that do not say which allowed case they are, and a recover outside a
// //bs:recover function. Source: languages/go.md fail-loud.
package bad

import (
	"errors"
	"fmt"
)

// ErrOverdrawn is a failure a caller can expect.
var ErrOverdrawn = errors.New("overdrawn")

// Ledger holds a running total in cents.
type Ledger struct{ totalCents int }

// Withdraw panics on an expected failure instead of returning it.
func (l *Ledger) Withdraw(cents int) {
	if cents > l.totalCents {
		panic(ErrOverdrawn)
	}
	l.totalCents -= cents
}

// Check names no invariant.
func (l *Ledger) Check() {
	if l.totalCents < 0 {
		panic(fmt.Sprintf("bad total %d", l.totalCents))
	}
}

// Kind has no default case to reach.
func Kind(n int) string {
	switch {
	case n < 0:
		return "debit"
	case n >= 0:
		return "credit"
	}
	panic("impossible")
}

// SafeApply swallows a panic in an unmarked function.
func SafeApply(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	f()
	return nil
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/ledger.go

```go
// Package good passes c-fail-loud (v-panic-shape): an expected failure
// is an error, each panic says which allowed case it is, and recover
// sits only in a //bs:recover function. Source: languages/go.md
// fail-loud.
package good

import (
	"errors"
	"strconv"
)

// ErrOverdrawn is a failure a caller can expect.
var ErrOverdrawn = errors.New("overdrawn")

// Ledger holds a running total in cents.
type Ledger struct{ totalCents int }

// Withdraw returns ErrOverdrawn, the expected failure, when cents is
// more than the total.
func (l *Ledger) Withdraw(cents int) error {
	if cents > l.totalCents {
		return ErrOverdrawn
	}
	l.totalCents -= cents
	return nil
}

// Check panics when state is unrecoverable, naming the invariant.
func (l *Ledger) Check() {
	if l.totalCents < 0 {
		panic("invariant: ledger total below zero")
	}
}

// Kind cannot fall through its switch.
func Kind(n int) string {
	switch {
	case n < 0:
		return "debit"
	case n >= 0:
		return "credit"
	}
	panic("unreachable")
}

// MustCents is for initialisation; a bad literal is misuse.
func MustCents(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type parseError struct{ msg string }

// Parse unwinds with parseError internally and returns it as an error.
func Parse(s string) (n int, err error) {
	defer recoverParse(&err)
	if s == "" {
		panic(parseError{"empty input"})
	}
	return len(s), nil
}

// recoverParse turns the parser's own panic into an error and
// re-panics anything else.
//
//bs:recover
func recoverParse(errp *error) {
	r := recover()
	if r == nil {
		return
	}
	if pe, ok := r.(parseError); ok {
		*errp = errors.New(pe.msg)
		return
	}
	panic(r)
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-panic-shape/analyzer`. Removing the
`// want` on `panic(otherError{})` in `analyzer/testdata/src/a/a.go`
made it fail with "unexpected diagnostic", so the test pins the
reports.

## Measured on the standard library

`panic-shape -test=false std` (Go 1.27.5, 11 s): 1688 panics and 53
recovers reported. The standard library has not adopted the
convention, so these are its cost of adoption, not false positives:
the most are in `crypto/internal` (162), `net/http` (101), vendored
`golang.org/x` (89), `math/big` (68) and `go/types` (65). For scale,
`GOROOT/src` holds 227 `panic("unreachable")` calls, which already
pass, and 48 `Must*` functions.

## Known false positives and negatives

- False positive: an invariant message that carries values,
  `panic(fmt.Sprintf("invariant: total %d below zero", n))`, is
  reported, since only a constant passes (pinned in the testdata). The
  catalog's convention asks for a constant; allowing `fmt.Sprintf` with
  a constant `invariant: ` format would be a small change.
- False positive: a panic in a helper that a `Must*` function calls
  (not in the `Must*` body itself) is reported.
- False negative: the message is not checked for meaning;
  `panic("invariant: x")` passes. Whether the invariant is really
  broken stays judgment.
- False negative: any panic inside a `//bs:recover` function passes,
  not only the re-panic of the recovered value; the middleware's
  `panic(http.ErrAbortHandler)` needs that, and the marker is visible
  in review.
- False negative: a `//bs:recover` marker can be put on any function;
  the analyzer does not check that it is a parser's or the outermost
  middleware's. Placing it is the judgment the convention leaves.
- False negative: a helper that wraps `recover` is reported only at
  its own `recover` call; the functions that call it are not.

## Tried / didn't work

- The catalog's case list (`Must*`, re-panic in a `//bs:recover`
  function, `test/a` builders) has no case for a parser's internal
  unwinding panic, which fail-loud's first recover case relies on:
  `good/ledger.go`'s `panic(parseError{"empty input"})` was reported at
  first. The analyzer now also passes a panic whose value's concrete
  type the package's `//bs:recover` function asserts to. An asserted
  interface (`recover().(error)`) does not count, or every error panic
  would pass (pinned in the testdata).
- The first standard-library run never finished: `go list` inside
  `GOROOT/src` failed under asdf with "No version is set for command
  go"; `ASDF_GOLANG_VERSION=1.27.5` fixed it.
