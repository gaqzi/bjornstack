# conv-pointer-identity

Kind: analyzer + lint
Status: works
Summary: an exported error type's `Error()` is on a pointer receiver

The guard that convention **v-pointer-identity** unlocks: a go/analysis
analyzer that reports an exported error type whose `Error()` is on a
value receiver, plus two checks golangci-lint already has for the
`errors.As` half. Convention rank 21 in "Conventions that unlock
guards", `guards/go/catalog.md`; it unlocks row
`c-err-pitfalls-facts`, the err-as-pointer half only.

## The convention

Error types implement `Error()` on a pointer receiver and are always
returned as a pointer, so the `errors.As` target is always `*T`.

## Rule enforced

- `languages/go.md`, rule **err-as-pointer**, under "Go pitfalls":
  `errors.As` into a value type silently misses an error returned as a
  pointer.
- Serves `languages/go.md` **err-identity** ("Errors") and
  `strategies/failure-identity.md`.

## What it reports

- `pointer-identity` (the analyzer in `analyzer/`): a method
  `Error() string` on a value receiver of an exported named type. An
  unexported type is left alone, since no caller outside its package can
  name it as an `errors.As` target.
- `.golangci.yml`: `govet`'s `errorsas` and testifylint's `error-is-as`.
  Under the convention a value `T` has no `Error` method, so it does not
  implement `error`, and both reject `errors.As(err, &v)` and
  `require.ErrorAs(t, err, &v)` with `v` of type `T`. The catalog asked
  the analyzer to do this half too; these existing checks already do it
  once the receiver half holds, so the analyzer does not repeat it.

## Protocol handoff

- **Convention:** Declare `Error()` on a pointer receiver for every
  exported error type, and return it as a pointer, so the `errors.As`
  target is always `*T`.

  ```go
  type NotFoundError struct{ ID string }

  func (e *NotFoundError) Error() string { ... }

  var nf *NotFoundError
  errors.As(err, &nf)
  ```

- **Rule ids:**
  - c-err-pitfalls-facts (err-as-pointer only): `languages/go.md`
    err-as-pointer § Go pitfalls. The row's other sources,
    err-join-match, err-equate-errors and err-timeout-ctx § Go pitfalls,
    are facts this guard does not touch.
- **Guard covers:**
  - c-err-pitfalls-facts: an `Error()` on a value receiver of an
    exported named type (the analyzer), and with that `errors.As` or
    `require.ErrorAs` into a value of such a type (govet `errorsas`,
    testifylint `error-is-as`).
- **Protocol keeps:**
  - c-err-pitfalls-facts: imported error types that break the
    convention, and `errors.As` into a value of one, which pass; the
    err-join-match, err-equate-errors and err-timeout-ctx facts. The
    doc-comments line on "whether it comes as a pointer" says nothing
    new under the convention.

<!-- generated:run -->
## Run

Catalog rows: [c-err-pitfalls-facts](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/pointer-identity ./cmd/pointer-identity
$ bin/pointer-identity ./bad/...
$ bin/pointer-identity ./good/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/pointer-identity ./bad/...
./bad/store.go:14:6: Error() on value receiver ConflictError: declare it on *ConflictError so the errors.As target is always *ConflictError (v-pointer-identity)
(exit status 3)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/store.go:29:9: errorsas: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type (govet)
	return errors.As(err, &nf)
	       ^
bad/store_test.go:15:2: error-is-as: second argument to require.ErrorAs must be a non-nil pointer to either a type that implements error, or to any interface type (testifylint)
	require.ErrorAs(t, bad.Get("a"), &nf, "expected a NotFoundError")
	^
2 issues:
* govet: 1
* testifylint: 1
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/store.go:29:9: errorsas: second argument to errors.As must be a non-nil pointer to either a type that implements error, or to any interface type (govet)
	return errors.As(err, &nf)
	       ^
bad/store_test.go:15:2: error-is-as: second argument to require.ErrorAs must be a non-nil pointer to either a type that implements error, or to any interface type (testifylint)
	require.ErrorAs(t, bad.Get("a"), &nf, "expected a NotFoundError")
	^
2 issues:
* govet: 1
* testifylint: 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/analyzer
(exit status 0)
```

```
$ bin/pointer-identity ./good/...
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

### bad/store.go

```go
// Package bad breaks v-pointer-identity (guards/go/catalog.md,
// "Conventions that unlock guards"; row c-err-pitfalls-facts,
// err-as-pointer).
package bad

import "errors"

// ConflictError reports a write that lost a race. Breaks
// v-pointer-identity: Error is on a value receiver, so the type is
// returned as a value and a caller's errors.As target is
// ConflictError, not *ConflictError. Flagged by pointer-identity.
type ConflictError struct{ Key string }

func (e ConflictError) Error() string { return "conflict on " + e.Key }

// NotFoundError reports a missing key. It follows the convention.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Get returns *NotFoundError for any key.
func Get(key string) error { return &NotFoundError{Key: key} }

// IsNotFound breaks err-as-pointer: the target is a NotFoundError
// value, which does not implement error, so errors.As panics. Flagged
// by go vet's errorsas.
func IsNotFound(err error) bool {
	var nf NotFoundError
	return errors.As(err, &nf)
}
```

### bad/store_test.go

```go
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/bad"
)

// Breaks err-as-pointer in a test: require.ErrorAs into a value.
// Flagged by testifylint's error-is-as (go vet does not know testify).
func TestGet(t *testing.T) {
	var nf bad.NotFoundError
	require.ErrorAs(t, bad.Get("a"), &nf, "expected a NotFoundError")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/store.go

```go
// Package good follows v-pointer-identity: every error type declares
// Error on a pointer receiver, so the errors.As target is always *T.
package good

import "errors"

// ConflictError reports a write that lost a race. It comes as
// *ConflictError.
type ConflictError struct{ Key string }

func (e *ConflictError) Error() string { return "conflict on " + e.Key }

// NotFoundError reports a missing key. It comes as *NotFoundError.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Get returns *NotFoundError for any key.
func Get(key string) error { return &NotFoundError{Key: key} }

// Put returns *ConflictError for any key.
func Put(key string) error { return &ConflictError{Key: key} }

// IsNotFound reports whether err holds a *NotFoundError.
func IsNotFound(err error) bool {
	var nf *NotFoundError
	return errors.As(err, &nf)
}
```

### good/store_test.go

```go
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/good"
)

func TestGet(t *testing.T) {
	var nf *good.NotFoundError
	require.ErrorAs(t, good.Get("a"), &nf, "expected a *NotFoundError")
}

func TestPut(t *testing.T) {
	var ce *good.ConflictError
	require.ErrorAs(t, good.Put("a"), &ce, "expected a *ConflictError")
}

func TestIsNotFound(t *testing.T) {
	require.True(t, good.IsNotFound(good.Get("a")), "expected Get's error to be a not-found")
}
```
<!-- /generated:code-good -->

## Run notes

`errorsas` is in the vet set `go test` runs, so `go test ./bad/...`
also fails: `FAIL github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/bad [build
failed]`, with the same errorsas line.

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/analyzer`. Removing the
`// want` on `Errno` in `analyzer/testdata/src/a/a.go` made it fail with
"unexpected diagnostic", so the test pins the reports.

On `good/`: the analyzer prints nothing, exit 0;
`golangci-lint run ./good/...` prints `0 issues.`, exit 0;
`go test -count=1 ./good/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/good`.

## False positives and negatives

- The standard library does not follow the convention:
  `./pointer-identity -test=false std` (after `go build -o
  pointer-identity ./cmd/pointer-identity`) reports 53 exported types,
  exit 3, among them `syscall.Errno`, `base64.CorruptInputError`,
  `x509.HostnameError` and `url.EscapeError`. Run it on the project's
  own module only; a project wrapping such a type still has to know
  that type's own form.
- By design, a scalar error type such as `type Errno int` with a value
  receiver is reported. Go idiom accepts it; the convention does not.
- False negative: an imported type that breaks the convention (the
  standard library's, a dependency's) is not checked, and `errors.As`
  into a value of it passes errorsas, since the value implements
  `error`. Converting such a type at the edge is the caller's job.
- Not covered: the "always returned as a pointer" half for values
  built in code, `return ConflictError{}` on a pointer-receiver type,
  does not compile when the result is `error`, so the compiler holds
  it.

## Cost and conflict

Cost: low, a receiver change per value-receiver error type. Conflict:
it narrows `languages/go.md` **doc-comments** ("Pattern mappings"),
which has a doc say "the type and whether it comes as a pointer, which
decides the `errors.As` target": under the convention the answer is
always pointer, so that part of the doc says nothing new.

## Tried / didn't work

- Reporting unexported types as well gave 93 reports on the standard
  library, 40 of them unexported types (`runtime.errorString`,
  `context.deadlineExceededError`) that no caller can name; the
  analyzer now skips them.
- Reimplementing the `errors.As` target check in the analyzer was
  dropped before it was built: a scratch run showed `go vet`'s errorsas
  and testifylint's error-is-as both already reject a value target whose
  type has only a pointer-receiver `Error`.
