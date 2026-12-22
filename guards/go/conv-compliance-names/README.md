# conv-compliance-names

Kind: script
Status: works
Summary: an interface with two implementations has a `<pkg>test` compliance suite that each runs

A whole-module script that reports an interface needing a compliance
suite that has none, and an implementation whose package tests never
run the suite. Catalog row `c-compliance-suite`, unlocked by
convention `v-compliance-names` ("Conventions that unlock guards",
rank 8), in `guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **compliance-suite**, under "Compliance
suites": the suite is `<Interface>Test(t, factory)` in the test-only
package `<pkg>test`; and rule **doubles-home**, under "Unit tests
and coordinators": a stateful double lives under `internal/testsetup/a`. Both are
already in go.md; no other guard branch checks them. The fixed names
make the suite and the doubles findable.

## Rule enforced

`languages/go.md`, rule **compliance-suite**: "When an interface has
two implementations, or one plus a stateful test double, write one
exported `<Interface>Test` ..." and "Each implementation wires its
factory in a thin test." (`strategies/compliance-test-suites.md`.)

## What it reports

Over every package the run loads, with tests:

- an exported interface with at least one method, declared outside a
  `<pkg>test` package and `internal/testsetup/a`, that has two implementations, or
  one and a type under `internal/testsetup/a`, when no package named
  `<pkg>test` (`<pkg>` being the interface's package name) declares
  `<Iface>Test`;
- when that suite exists, each implementation (the `internal/testsetup/a` double
  included) whose package's `_test.go` files, internal or external,
  never reference it.

An interface whose methods are all unexported (embedded ones included)
is skipped: no suite in another package could exercise it.

An implementation is a named non-interface type, in any loaded package
but a `<pkg>test` one, whose value or pointer has the interface's
method set. A package counts as `<pkg>test` only when a loaded
package is named `<pkg>`, so `latest` is not one (fixture package
`latest`).

It is a script, not an analyzer, for the reason
`conv-errors-is-as` gives: the implementations import the
interface's package, and go/analysis facts flow only towards
importers.

## Protocol handoff

- **Convention:** When an interface has two implementations, or one
  and a stateful double under `internal/testsetup/a`, write its suite as
  `<Iface>Test(t, factory)` in the test-only package `<pkg>test`, and
  call it from a test in each implementation's package. An interface
  whose methods are all unexported needs no suite.

  ```go
  // ordertest/repository.go
  func RepositoryTest(t *testing.T, newRepo func(*testing.T) order.Repository)

  // file/file_test.go
  func TestRepository(t *testing.T) {
  	ordertest.RepositoryTest(t, newFileRepo)
  }
  ```

- **Rule ids:**
  - c-compliance-suite: `languages/go.md` compliance-suite § Pattern
    mappings > Compliance suites; `strategies/compliance-test-suites.md`
    (all steps) § Compliance Test Suites.
- **Guard covers:**
  - c-compliance-suite: an exported interface of the module, with at
    least one exported method, that has two
    implementations, or one and a `internal/testsetup/a` type, and no
    `<pkg>test.<Iface>Test`; an implementation whose package's tests
    never reference the suite.
- **Protocol keeps:**
  - c-compliance-suite: the scenarios and whether they cover the
    contract; implementation-specific tests apart from the suite;
    whether a type that only happens to have the method set, or a thin
    adapter, is an implementation; that the suite is called with the
    implementation's own factory (any reference passes); a double still
    in a `_test.go` file; interfaces from outside the module, such as
    `slog.Handler` with `testing/slogtest`.

<!-- generated:run -->
## Run

Catalog rows: [c-compliance-suite](../catalog.md#c-not-mechanically-checkable)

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
./bad/file/file.go:16:6: file.Repository implements order.Repository, but no test of package file calls ordertest.RepositoryTest (compliance-suite)
./bad/order/order.go:29:6: order.Notifier has 2 implementations (file.Notifier, memory.Notifier) but no ordertest.NotifierTest (compliance-suite)
exit status 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/file
ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/memory
?   	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order/ordertest	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/cmd/conv-compliance-names	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/file
ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/memory
?   	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order/ordertest	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites
(exit status 0)
```

```
$ ./check.sh ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/file/file.go

```go
// Package file keeps orders as JSON files in a directory.
package file

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// Repository keeps each order in <dir>/<id>.json.
type Repository struct{ Dir string }

// Save stores o, replacing an order with the same ID.
func (r Repository) Save(o order.Order) error {
	b, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("save %s: %v", o.ID, err)
	}
	return os.WriteFile(filepath.Join(r.Dir, o.ID+".json"), b, 0o600)
}

// Get returns the order with the id, or order.ErrNotFound.
func (r Repository) Get(id string) (order.Order, error) {
	b, err := os.ReadFile(filepath.Join(r.Dir, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	if err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	var o order.Order
	if err := json.Unmarshal(b, &o); err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	return o, nil
}

// Notifier appends a line per order to a file.
type Notifier struct{ Path string }

// Notify appends o's ID to the file.
func (n Notifier) Notify(o order.Order) error {
	f, err := os.OpenFile(n.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("notify %s: %v", o.ID, err)
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, o.ID)
	return err
}
```

### bad/file/file_test.go

```go
package file_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/file"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// Flagged: compliance-suite ("Each implementation wires its factory in
// a thin test"), catalog row c-compliance-suite (convention
// v-compliance-names). This test checks one case by hand instead of
// running ordertest.RepositoryTest, so file.Repository is never held
// to the contract memory.Repository passes.
func TestRepository_Get(t *testing.T) {
	r := file.Repository{Dir: t.TempDir()}
	require.NoError(t, r.Save(order.Order{ID: "o1", Total: 250}))

	got, err := r.Get("o1")

	require.NoError(t, err)
	require.Equal(t, order.Order{ID: "o1", Total: 250}, got, "expected the saved order")
}
```

### bad/memory/memory.go

```go
// Package memory keeps orders in memory.
package memory

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// Repository keeps orders in a map. It is not safe for concurrent use.
type Repository struct{ orders map[string]order.Order }

// NewRepository returns an empty Repository.
func NewRepository() *Repository { return &Repository{orders: map[string]order.Order{}} }

// Save stores o, replacing an order with the same ID.
func (r *Repository) Save(o order.Order) error { r.orders[o.ID] = o; return nil }

// Get returns the order with the id, or order.ErrNotFound.
func (r *Repository) Get(id string) (order.Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	return o, nil
}

// Notifier records the orders it was told about.
type Notifier struct{ Sent []string }

// Notify records o's ID.
func (n *Notifier) Notify(o order.Order) error { n.Sent = append(n.Sent, o.ID); return nil }
```

### bad/memory/memory_test.go

```go
package memory_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/memory"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(t *testing.T) order.Repository { return memory.NewRepository() })
}
```

### bad/order/order.go

```go
// Package order places orders.
package order

import "errors"

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// Order is one customer order.
type Order struct {
	ID    string
	Total int
}

// Repository stores orders. memory and file implement it.
type Repository interface {
	// Save stores o, replacing an order with the same ID.
	Save(o Order) error
	// Get returns the order with the id, or ErrNotFound.
	Get(id string) (Order, error)
}

// Notifier tells the customer about an order. memory and file
// implement it.
//
// Flagged: compliance-suite ("When an interface has two
// implementations ... write one exported <Interface>Test"), catalog row
// c-compliance-suite. There is no ordertest.NotifierTest.
type Notifier interface {
	// Notify sends a message about o.
	Notify(o Order) error
}
```

### bad/order/ordertest/ordertest.go

```go
// Package ordertest holds the compliance suites for package order's
// interfaces.
package ordertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// RepositoryTest runs the Repository scenarios against a fresh
// instance from factory in each one.
func RepositoryTest(t *testing.T, factory func(t *testing.T) order.Repository) {
	t.Run("Get", func(t *testing.T) {
		t.Run("a saved order comes back", func(t *testing.T) {
			r := factory(t)
			require.NoError(t, r.Save(order.Order{ID: "o1", Total: 250}))

			got, err := r.Get("o1")

			require.NoError(t, err)
			require.Equal(t, order.Order{ID: "o1", Total: 250}, got, "expected the saved order")
		})
		t.Run("an unknown id is ErrNotFound", func(t *testing.T) {
			_, err := factory(t).Get("nope")

			require.ErrorIs(t, err, order.ErrNotFound)
		})
	})
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/file/file.go

```go
// Package file keeps orders as JSON files in a directory. It is the
// edge to the file system, so it formats file-system errors with %v
// (languages/go.md err-wrap-verb).
//
//bs:edge
package file

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// Repository keeps each order in <dir>/<id>.json.
type Repository struct{ Dir string }

// Save stores o, replacing an order with the same ID.
func (r Repository) Save(o order.Order) error {
	b, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("save %s: %v", o.ID, err)
	}
	return os.WriteFile(filepath.Join(r.Dir, o.ID+".json"), b, 0o600)
}

// Get returns the order with the id, or order.ErrNotFound.
func (r Repository) Get(id string) (order.Order, error) {
	b, err := os.ReadFile(filepath.Join(r.Dir, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	if err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	var o order.Order
	if err := json.Unmarshal(b, &o); err != nil {
		return order.Order{}, fmt.Errorf("get %s: %v", id, err)
	}
	return o, nil
}

// Notifier appends a line per order to a file.
type Notifier struct{ Path string }

// Notify appends o's ID to the file.
func (n Notifier) Notify(o order.Order) error {
	f, err := os.OpenFile(n.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("notify %s: %v", o.ID, err)
	}
	if _, err := fmt.Fprintln(f, o.ID); err != nil {
		return errors.Join(fmt.Errorf("notify %s: %v", o.ID, err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("notify %s: %v", o.ID, err)
	}
	return nil
}
```

### good/file/file_test.go

```go
package file_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/file"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(t *testing.T) order.Repository {
		t.Helper()
		return file.Repository{Dir: t.TempDir()}
	})
}

func TestNotifier(t *testing.T) {
	ordertest.NotifierTest(t, func(t *testing.T) order.Notifier {
		t.Helper()
		return file.Notifier{Path: t.TempDir() + "/sent.txt"}
	})
}
```

### good/memory/memory.go

```go
// Package memory keeps orders in memory.
package memory

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// Repository keeps orders in a map. It is not safe for concurrent use.
type Repository struct{ orders map[string]order.Order }

// NewRepository returns an empty Repository.
func NewRepository() *Repository { return &Repository{orders: map[string]order.Order{}} }

// Save stores o, replacing an order with the same ID.
func (r *Repository) Save(o order.Order) error { r.orders[o.ID] = o; return nil }

// Get returns the order with the id, or order.ErrNotFound.
func (r *Repository) Get(id string) (order.Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	return o, nil
}

// Notifier records the orders it was told about.
type Notifier struct{ Sent []string }

// Notify records o's ID.
func (n *Notifier) Notify(o order.Order) error { n.Sent = append(n.Sent, o.ID); return nil }
```

### good/memory/memory_test.go

```go
package memory_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/memory"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(_ *testing.T) order.Repository { return memory.NewRepository() })
}

func TestNotifier(t *testing.T) {
	ordertest.NotifierTest(t, func(_ *testing.T) order.Notifier { return &memory.Notifier{} })
}
```

### good/order/order.go

```go
// Package order places orders.
package order

import "errors"

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// Order is one customer order.
type Order struct {
	ID    string `json:"id"`
	Total int    `json:"total"`
}

// Repository stores orders. memory and file implement it.
type Repository interface {
	// Save stores o, replacing an order with the same ID.
	Save(o Order) error
	// Get returns the order with the id, or ErrNotFound.
	Get(id string) (Order, error)
}

// Notifier tells the customer about an order. memory and file
// implement it.
type Notifier interface {
	// Notify sends a message about o.
	Notify(o Order) error
}
```

### good/order/ordertest/ordertest.go

```go
// Package ordertest holds the compliance suites for package order's
// interfaces.
package ordertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// RepositoryTest runs the Repository scenarios against a fresh
// instance from factory in each one.
func RepositoryTest(t *testing.T, factory func(t *testing.T) order.Repository) {
	t.Helper()
	t.Run("Get", func(t *testing.T) {
		t.Run("a saved order comes back", func(t *testing.T) {
			r := factory(t)
			require.NoError(t, r.Save(order.Order{ID: "o1", Total: 250}))

			got, err := r.Get("o1")

			require.NoError(t, err)
			require.Equal(t, order.Order{ID: "o1", Total: 250}, got, "expected the saved order")
		})
		t.Run("an unknown id is ErrNotFound", func(t *testing.T) {
			_, err := factory(t).Get("nope")

			require.ErrorIs(t, err, order.ErrNotFound)
		})
	})
}

// NotifierTest runs the Notifier scenarios against a fresh instance
// from factory in each one.
func NotifierTest(t *testing.T, factory func(t *testing.T) order.Notifier) {
	t.Helper()
	t.Run("Notify", func(t *testing.T) {
		t.Run("an order is accepted", func(t *testing.T) {
			err := factory(t).Notify(order.Order{ID: "o1"})

			require.NoError(t, err)
		})
	})
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites`.
Emptying the fixture's `internal/testsetup/a/a_test.go` made it fail with an extra
"a.Store implements store.Store, but no test of package a calls
storetest.StoreTest", so the double half is pinned.

## Known false positives and negatives

- False positive: structural typing counts every type that happens to
  have the method set. A one-method interface (`Notify(Order) error`,
  `String() string`) picks up unrelated types; the more methods, the
  fewer accidents.
- False positive: an implementation that is a thin adapter (a
  middleware wrapping another implementation) is held to the suite
  too. go.md does not exempt it, but a reader might.
- False positive: a double whose package (`internal/testsetup/a`) runs the suite
  from a test elsewhere, say in `<pkg>test`'s own tests, is reported;
  the check wants the call in the double's package's tests. go.md
  says a double moves to `internal/testsetup/a` "only after it passes that
  interface's compliance suite" without saying where that test lives,
  so this is this guard's reading.
- False negative: any reference to the suite in a test file counts,
  even one that passes another type's factory.
- False negative: a stateful double kept in a `_test.go` file (before
  it moves to `internal/testsetup/a`) is not loaded as a declaration, so "one
  implementation plus a double" is not seen until the double moves.
- False negative: interfaces from outside the module (`io.Reader`,
  `slog.Handler`) are not judged; go.md's `testing/slogtest` rule is
  not checked.
- Whether a suite's scenarios cover the contract stays judgment, as
  the catalog row says.

## Tried / didn't work

- The first fixture run failed on order alone: the test expected
  `a.Lonely, mem.Ticker`, and the tool listed implementations in
  go/packages' load order, which is not promised. The tool now sorts
  packages by import path first, so the order is fixed, and the test
  expects it.
- The first draft, before any run, treated every package whose name
  ends in `test` as a suite package, which would drop `latest.Version`
  as an implementation. The check now asks for a loaded package named
  the prefix; the fixture's `latest` package pins it.
