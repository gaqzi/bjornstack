# err-pointer

Kind: analyzer
Status: works
Summary: no `errors.Is` against a fresh pointer; return `error`, not `*XxxError`

A type-aware go/analysis analyzer for two pointer traps with error
types: `errors.Is` against a fresh pointer, and a function that
returns `*XxxError` instead of `error`. Catalog rows
`b-err-is-fresh-pointer` and `b-err-return-pointer`, build order 20, in
`guards/go/catalog.md`.

## Rules enforced

- `languages/go.md`, rule **err-is-fresh-pointer**, under "Go
  pitfalls": `errors.Is(err, &T{})` compares pointers and matches only
  if `T` defines an `Is` method; check a typed failure with
  `errors.As`, in tests `require.ErrorAs`.
- `languages/go.md`, rule **err-identity**, under "Errors": a function
  returns an error identity as `error`, never as `*NotFoundError`,
  since a nil pointer of that type stored in an `error` is not nil.
- Both serve `strategies/failure-identity.md` and
  `tenets/fail-early-and-loud.md`.

## What it reports

- A call to `errors.Is`, or testify's `require`/`assert` `ErrorIs` and
  `NotErrorIs`, whose target is `&T{...}` or `new(T)` where `*T` has
  no `Is(error) bool` method. A variable (a sentinel pointer) or a
  value `T{...}` is left alone.
- An exported function or method with a result of pointer type that
  implements `error`.

## Protocol handoff

- **Rule ids:**
  - b-err-is-fresh-pointer: `languages/go.md` err-is-fresh-pointer § Go
    pitfalls.
  - b-err-return-pointer: `languages/go.md` err-identity § Pattern
    mappings > Errors.
- **Guard covers:**
  - b-err-is-fresh-pointer: `errors.Is` and testify's `ErrorIs` and
    `NotErrorIs` whose target is `&T{...}` or `new(T)` and `*T` has no
    `Is` method.
  - b-err-return-pointer: an exported function or method with a result
    of a pointer type that implements `error`.
- **Protocol keeps:**
  - b-err-is-fresh-pointer: a fresh pointer passed in a variable, and
    `errors.Is` reached through a project's own wrapper.
  - b-err-return-pointer: unexported functions, whose nil pointer can
    still escape through an exported caller; an exported constructor
    of an error type, taken by nolint.

<!-- generated:run -->
## Run

Catalog rows: [b-err-is-fresh-pointer](../catalog.md#b-implementable-ourselves), [b-err-return-pointer](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/err-pointer ./cmd/err-pointer
$ bin/err-pointer ./bad/...
$ bin/err-pointer ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/err-pointer ./bad/...
./bad/store.go:20:42: Get returns *NotFoundError: return it as error, a nil *NotFoundError in an error is not nil (err-identity)
./bad/store.go:36:24: Is with a fresh *NotFoundError never matches: *NotFoundError has no Is method; use errors.As (err-is-fresh-pointer)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/err-pointer/analyzer
(exit status 0)
```

```
$ bin/err-pointer ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/store.go

```go
// Package bad breaks languages/go.md err-identity and
// err-is-fresh-pointer (catalog rows b-err-return-pointer and
// b-err-is-fresh-pointer, guards/go/catalog.md): Get returns its
// error type as a pointer, so a nil *NotFoundError reaches the caller as
// a non-nil error, and IsNotFound compares against a fresh pointer that
// no error ever equals.
package bad

import "errors"

// NotFoundError says which key was missing.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Store holds values by key.
type Store struct{ values map[string]string }

// Get returns the value for key.
func (s *Store) Get(key string) (string, *NotFoundError) {
	v, ok := s.values[key]
	if !ok {
		return "", &NotFoundError{Key: key}
	}
	return v, nil
}

// Value returns the value for key as an error-returning call, the way
// most callers want it.
func (s *Store) Value(key string) (string, error) {
	return s.Get(key)
}

// IsNotFound reports whether err is a NotFoundError.
func IsNotFound(err error) bool {
	return errors.Is(err, &NotFoundError{})
}

// NewStore builds a store over values.
func NewStore(values map[string]string) *Store {
	return &Store{values: values}
}
```

### bad/store_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/err-pointer/bad"
)

// Shows both traps at run time: Value returns a non-nil error for a key
// that exists, and IsNotFound is false for a real NotFoundError.
func TestStore_Value(t *testing.T) {
	_, err := bad.NewStore(map[string]string{"a": "1"}).Value("a")

	require.Error(t, err, "expected the nil *NotFoundError to arrive as a non-nil error")
	require.False(t, bad.IsNotFound(&bad.NotFoundError{Key: "b"}), "expected the fresh pointer never to match")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/store.go

```go
// Package good keeps languages/go.md err-identity and
// err-is-fresh-pointer (catalog rows b-err-return-pointer and
// b-err-is-fresh-pointer, guards/go/catalog.md): Get returns its
// error type as error, and callers match it with errors.As.
package good

import "errors"

// NotFoundError says which key was missing.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Store holds values by key.
type Store struct{ values map[string]string }

// NewStore builds a store over values.
func NewStore(values map[string]string) *Store {
	return &Store{values: values}
}

// Get returns the value for key, or a *NotFoundError as error.
func (s *Store) Get(key string) (string, error) {
	v, ok := s.values[key]
	if !ok {
		return "", &NotFoundError{Key: key}
	}
	return v, nil
}

// IsNotFound reports whether err is a NotFoundError.
func IsNotFound(err error) bool {
	var target *NotFoundError
	return errors.As(err, &target)
}
```

### good/store_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/err-pointer/good"
)

func TestStore_Get(t *testing.T) {
	_, err := good.NewStore(map[string]string{}).Get("b")

	var target *good.NotFoundError
	require.ErrorAs(t, err, &target, "expected a NotFoundError")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/err-pointer/analyzer`.
`bad/store_test.go` passes because it pins both traps at run time:
`Value("a")` returns a non-nil error for a key that exists (the nil
`*NotFoundError` from `Get` became a non-nil `error`), and `IsNotFound`
is false for a real `*NotFoundError`.

On the standard library (`go build -o errpointer ./cmd/err-pointer &&
./errpointer -test=false std`) it reports nothing, exit 0. The
standard library returns `*NumError` and `*ParseError` only from
unexported helpers (`strconv.syntaxError`, `time.newParseError`),
which this analyzer leaves alone by design.

## Known false positives and negatives

- False positive: an exported constructor of an error type,
  `func NewNotFoundError(key string) *NotFoundError`, never returns
  nil, so the trap cannot fire, but it is reported; the rule says
  "never", and `//nolint:errpointer // <why>` is the escape.
- False negative: unexported functions are not checked (the catalog
  row's scope). `strconv.syntaxError` shows the pattern is common
  there, and a nil from one can still escape through an exported
  caller that returns it as `error` (`bad/store.go` `Value` does that
  through `Get`; here `Get` is exported and reported).
- False negative: a fresh pointer built elsewhere and passed in a
  variable (`target := &T{}; errors.Is(err, target)`) is not seen; only
  the literal at the call is.
- False negative: `errors.Is` reached through a wrapper the analyzer
  does not list (a project's `isErr(err, target)`).
- Interface results that embed `error` are fine; only pointer results
  are checked.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("errpointer", New)` with `BuildAnalyzers` returning
`analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo` (the checks need types); list
`github.com/gaqzi/bjornstack/guards/go/err-pointer/plugin` in `.custom-gcl.yml`; enable
`errpointer` under `linters.settings.custom` with `type: module`. Not
run for this analyzer. golangci-lint's `errorlint` and `errname`
(catalog rows a-errorlint, a-errname) do not cover either check.

## Tried / didn't work

- A target of value type, `errors.Is(err, ValueError{Code: 1})`, is
  comparable and matches an equal value, so it is not reported; only
  pointer literals are.
- The analyzer's `Name` is `errpointer`: go/analysis needs a Go
  identifier.
