# conv-errors-is-as

Kind: script
Status: works
Summary: an exported error identity is handled by some `errors.Is` or `errors.As`

A whole-module script that reports an exported error identity no
caller handles. Catalog row `c-err-identity`, unlocked by convention
`v-errors-is-as` ("Conventions that unlock guards", rank 3), in
`guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **err-compare**, under "Go pitfalls": errors
are compared only through `errors.Is`, `errors.As` and
`errors.AsType`. That rule is already in go.md and already enforced
by `errorlint` (row `a-errorlint`, branch `guards/errorlint`), which
fails `==`, type assertions and type switches on errors. This
directory builds only the row the convention unlocks.

## Rule enforced

- `languages/go.md`, rule **err-identity**, under "Errors": a failure
  gets an identity (a sentinel or an `...Error` type) only when a
  caller handles it differently; "a test wanting to tell failures
  apart is not a reason", so test files do not count.
- `strategies/failure-identity.md`, step **give-failure-identity**.

## What it reports

Over every package the run loads, test files left out:

- an exported package-level `var Err...` whose type implements
  `error`, that no `errors.Is(err, X)` names as its target;
- an exported type named `...Error` that implements `error` (itself or
  through its pointer), that no `errors.As` target (`&v`, any depth of
  pointer) or `errors.AsType[T]` type argument names.

It is a script, not an analyzer: the callers live in packages that
import the one declaring the identity, and go/analysis facts flow only
from a package to its importers, never back. So `check.sh` runs a
go/packages program over the whole module at once.

## Protocol handoff

- **Convention:** Compare errors only through `errors.Is`, `errors.As`
  and `errors.AsType`, and name identities `Err...` and `...Error`, so
  that an exported identity no non-test caller names is one no caller
  handles.

  ```go
  var ErrNotFound = errors.New("not found") // in store

  if errors.Is(err, store.ErrNotFound) { ... } // in app, not a test
  ```

- **Rule ids:**
  - c-err-identity: `languages/go.md` err-identity § Pattern mappings >
    Errors; `strategies/failure-identity.md` give-failure-identity §
    Failure Identity.
- **Guard covers:**
  - c-err-identity: in an application module, an exported `Err...`
    sentinel or `...Error` type that no non-test `errors.Is`,
    `errors.As` or `errors.AsType` names.
- **Protocol keeps:**
  - c-err-identity: whether the caller that names an identity really
    handles it differently (one `errors.Is` anywhere clears it);
    libraries, whose callers are in other modules; identities named
    outside the `Err...`/`...Error` pattern; running it over the whole
    module, since it judges only what it loads.

<!-- generated:run -->
## Run

Catalog rows: [c-err-identity](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./...
$ ./check.sh ./bad/...
$ ./check.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ ./check.sh ./bad/...
./bad/store/store.go:18:5: store.ErrOutOfStock is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)
./bad/store/store.go:25:6: store.LimitError is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)
exit status 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./...
?   	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/bad/app	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/bad/store
?   	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/cmd/conv-errors-is-as	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/good/app	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/good/store
ok  	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities
(exit status 0)
```

```
$ ./check.sh ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/app/app.go

```go
// Package app answers order requests.
package app

import (
	"errors"
	"net/http"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/bad/store"
)

// Status returns the HTTP status for reading order id and reserving
// qty of item.
func Status(id, item, qty int) int {
	if _, err := store.Get(id); errors.Is(err, store.ErrNotFound) {
		return http.StatusNotFound
	}
	if err := store.Reserve(item, qty); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
```

### bad/store/store.go

```go
// Package store keeps orders.
package store

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned by Get when no order has the id. The app
// answers it with 404, so it earns its identity.
var ErrNotFound = errors.New("order not found")

// ErrOutOfStock is returned by Reserve when the item has no stock.
//
// Flagged: err-identity, catalog row c-err-identity (convention
// v-errors-is-as). Only the test below tells it apart; no caller
// handles it differently, so it should be an inline error.
var ErrOutOfStock = errors.New("out of stock")

// LimitError is returned by Reserve when the quantity is over the
// limit.
//
// Flagged: err-identity, catalog row c-err-identity. No errors.As or
// errors.AsType names it.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns ErrNotFound for any id but 1.
func Get(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "order 1", nil
}

// Reserve returns ErrOutOfStock for item 0 and a *LimitError for a
// quantity over 10.
func Reserve(item, qty int) error {
	if item == 0 {
		return ErrOutOfStock
	}
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
```

### bad/store/store_test.go

```go
package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/bad/store"
)

func TestStore_Reserve(t *testing.T) {
	err := store.Reserve(0, 1)

	require.ErrorIs(t, err, store.ErrOutOfStock)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/app/app.go

```go
// Package app answers order requests.
package app

import (
	"errors"
	"net/http"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/good/store"
)

// Status returns the HTTP status for reading order id and reserving
// qty of item.
func Status(id, item, qty int) int {
	if _, err := store.Get(id); errors.Is(err, store.ErrNotFound) {
		return http.StatusNotFound
	}
	err := store.Reserve(item, qty)
	if _, ok := errors.AsType[*store.LimitError](err); ok {
		return http.StatusUnprocessableEntity
	}
	if err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
```

### good/store/store.go

```go
// Package store keeps orders.
package store

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned by Get when no order has the id.
var ErrNotFound = errors.New("order not found")

// LimitError is returned by Reserve when the quantity is over the
// limit; the app tells the caller the limit.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns ErrNotFound for any id but 1.
func Get(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "order 1", nil
}

// Reserve fails for item 0 with an inline error, since no caller
// handles it differently, and with a *LimitError for a quantity over
// 10.
func Reserve(item, qty int) error {
	if item == 0 {
		return fmt.Errorf("item %d is out of stock", item)
	}
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
```

### good/store/store_test.go

```go
package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/good/store"
)

func TestStore_Reserve(t *testing.T) {
	err := store.Reserve(0, 1)

	require.ErrorContains(t, err, "item 0 is out of stock", "expected the facts of the failure")
}
```
<!-- /generated:code-good -->

## Run notes

`bad/store.ErrNotFound` passes: `bad/app` handles it with
`errors.Is`. `ErrOutOfStock` is named only by `require.ErrorIs` in a
test, which does not count.

`go test ./...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities`.
Renaming the `"AsType"` case in `identities/identities.go` made the
test fail with `store.QuotaError` as an extra finding, so the fixture
pins each of the three calls.

## Known false positives and negatives

- Application modules only, as the catalog says. A library's callers
  are in other modules, so every identity they handle is reported.
- The run judges only what it loads: `./check.sh ./store/...` without
  the callers reports every identity. Run it on `./...`.
- False positive: an identity handled only by a `==` comparison or a
  type switch is reported. errorlint fails those calls anyway, so the
  two guards together point at the same fix.
- False positive: an identity handled through a helper that wraps
  `errors.Is` (`isNotFound(err)` passing a variable, not the
  sentinel) is reported unless the sentinel itself is the argument
  somewhere.
- False negative: one `errors.Is` anywhere in non-test code clears the
  identity, even in the package that declares it, and even when that
  code does nothing different. Whether the caller really handles it
  differently stays judgment.
- False negative: an exported identity with another name
  (`var NotFound = errors.New(...)`, `type Failure struct`) is not
  seen. go.md's naming (`Err...`, `...Error`) is what makes the set
  findable.

## Tried / didn't work

- A go/analysis analyzer: it sees one package and its dependencies,
  but the uses of `store.ErrNotFound` are in `app`, which imports
  `store`. Facts cannot carry them back, so no analyzer can decide
  this; the check needs the whole module in one run.
- Matching objects by pointer across packages was avoided: the tool
  keys an identity by `pkgpath.Name`, so it does not depend on
  go/packages sharing one `types.Object` between a package and its
  importers.
