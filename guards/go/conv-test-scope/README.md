# conv-test-scope

Kind: script
Status: works
Summary: each black-box test takes its identity from `newScope(t)`; no literal ids

The guard that convention **v-test-scope** unlocks: a script over the
black-box `test/` directory that fails a test that never takes a scope
identity, and an id written as a literal. Convention rank 23 in
"Conventions that unlock guards", `guards/go/catalog.md`; it
unlocks row `c-test-isolation-identity`.

## The convention

Each black-box test takes its identity from one helper in the
black-box package, and ids in requests come from it:

```go
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t) // fresh tenant
	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
}
```

The helper is `test/scope_test.go`; it is not in `test/a`, which holds
only builders and shared doubles.

## Rules enforced

- `languages/go.md`, rule **test-isolation**, under "Unit tests and
  coordinators": every test must be safe to run in parallel, and a
  black-box test does run in parallel.
- `languages/go.md`, rule **builders-ids**, under "Test data builders":
  on shared infrastructure a test overrides ids with values derived from
  its scope identity.
- Both serve `strategies/isolated-test-execution.md`
  (unique-identity-per-test, factories-not-fixtures).

## What it reports

`check.sh <test dir>` reads every `_test.go` file under the directory,
`test/a` excluded:

- a top-level `func TestXxx(t *testing.T) {` whose body, up to the
  first line that is a lone `}`, never contains `newScope(t)` (with the
  test's own parameter name);
- a line with `WithID(` followed by a string or raw string literal.

Exit 0 when clean, 1 when a test is reported, 2 with no directory.

## Protocol handoff

- **Convention:** Start each black-box test with `s := newScope(t)`,
  the one scope helper in the black-box package (not in `test/a`), and
  derive every id a request carries from it; never pass a literal to a
  builder's `WithID`.

  ```go
  func TestOrders_Create(t *testing.T) {
  	t.Parallel()
  	s := newScope(t) // fresh tenant
  	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
  }
  ```

- **Rule ids:**
  - c-test-isolation-identity: `languages/go.md` test-isolation §
    Pattern mappings > Unit tests and coordinators, and builders-ids §
    Pattern mappings > Test data builders;
    `strategies/isolated-test-execution.md` unique-identity-per-test,
    factories-not-fixtures § Isolated Test Execution.
- **Guard covers:**
  - c-test-isolation-identity: a top-level `TestXxx` under `test/`
    (`test/a` excluded) whose body never calls `newScope(t)`, and any
    `WithID(` given a string literal.
- **Protocol keeps:**
  - c-test-isolation-identity: whether all state the test writes is
    under the scope, and that the scope's result is used for the
    request; literal ids held in a variable or passed to other setters
    (`WithEmail`, `WithSlug`); testify suite methods and bodies that
    are not gofmt'd, which the script does not read.

<!-- generated:run -->
## Run

Catalog rows: [c-test-isolation-identity](../catalog.md#c-not-mechanically-checkable)

```sh
$ sh check.sh bad/test
$ sh check.sh good/test
$ go test -count=2 ./bad/...
$ go test -count=2 ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh bad/test
bad/test/orders_test.go:15: TestOrders_Create never calls newScope(t): take the test identity from the scope helper (c-test-isolation-identity)
bad/test/orders_test.go:17: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
bad/test/orders_test.go:28: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
(exit status 1)
```

```
$ go test -count=2 ./bad/...
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders	[no test files]
--- FAIL: TestOrders_Create
    orders_test.go:19: 
        	Error Trace:	./bad/test/orders_test.go:19
        	Error:      	Received unexpected error:
        	            	order exists
        	Test:       	TestOrders_Create
        	Messages:   	expected the order to be created
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/test
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/test/a	[no test files]
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh good/test
(exit status 0)
```

```
$ go test -count=2 ./good/...
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/test
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/test/a	[no test files]
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/orders/orders.go

```go
// Package orders stores orders per tenant. Its Store stands in for the
// shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"sync"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	orders map[[2]string]Order
}

// Shared is the one store every test talks to, as a shared database
// would be.
var Shared = &Store{orders: map[[2]string]Order{}}

// Create stores o, or returns ErrExists when its id is taken.
func (s *Store) Create(o Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := [2]string{o.Tenant, o.ID}
	if _, ok := s.orders[key]; ok {
		return ErrExists
	}
	s.orders[key] = o
	return nil
}

// Count returns the number of orders in tenant.
func (s *Store) Count(tenant string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k := range s.orders {
		if k[0] == tenant {
			n++
		}
	}
	return n
}
```

### bad/test/a/order.go

```go
// Package a holds the test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"

// OrderBuilder builds an orders.Order.
type OrderBuilder struct{ o orders.Order }

// Order starts from a valid order with a static id.
func Order() *OrderBuilder {
	return &OrderBuilder{o: orders.Order{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

// WithID sets the id.
func (b *OrderBuilder) WithID(id string) *OrderBuilder { b.o.ID = id; return b }

// WithTenant sets the tenant.
func (b *OrderBuilder) WithTenant(t string) *OrderBuilder { b.o.Tenant = t; return b }

// Build returns the order.
func (b *OrderBuilder) Build() orders.Order { return b.o }
```

### bad/test/orders_test.go

```go
package test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/test/a"
)

// Breaks v-test-scope (guards/go/catalog.md, "Conventions that
// unlock guards"; row c-test-isolation-identity): no newScope(t), so
// the order lands in the builder's static tenant, shared by every test.
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	order := a.Order().WithID("order-1").Build()

	require.NoError(t, orders.Shared.Create(order), "expected the order to be created")
}

// Breaks v-test-scope (row c-test-isolation-identity): it calls
// newScope(t) but passes a literal id to WithID, so two runs of the
// suite against one database collide.
func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID("first").Build()), "expected the first order to be created")

	got := orders.Shared.Count(s.Tenant())

	require.Equal(t, 1, got, "expected only this test's order in its tenant")
}
```

### bad/test/scope_test.go

```go
package test

import (
	"crypto/rand"
	"testing"
)

// scope is one test's identity on the shared infrastructure.
type scope struct{ tenant string }

// newScope gives the test a fresh tenant.
func newScope(t *testing.T) scope {
	t.Helper()
	return scope{tenant: "tenant-" + rand.Text()}
}

// ID derives an id under the scope, unique to this test.
func (s scope) ID(name string) string { return s.tenant + "-" + name }

// Tenant returns the scope's tenant.
func (s scope) Tenant() string { return s.tenant }
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/orders/orders.go

```go
// Package orders stores orders per tenant. Its Store stands in for the
// shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"sync"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	orders map[[2]string]Order
}

// Shared is the one store every test talks to, as a shared database
// would be.
var Shared = &Store{orders: map[[2]string]Order{}}

// Create stores o, or returns ErrExists when its id is taken.
func (s *Store) Create(o Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := [2]string{o.Tenant, o.ID}
	if _, ok := s.orders[key]; ok {
		return ErrExists
	}
	s.orders[key] = o
	return nil
}

// Count returns the number of orders in tenant.
func (s *Store) Count(tenant string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k := range s.orders {
		if k[0] == tenant {
			n++
		}
	}
	return n
}
```

### good/test/a/order.go

```go
// Package a holds the test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"

// OrderBuilder builds an orders.Order.
type OrderBuilder struct{ o orders.Order }

// Order starts from a valid order with a static id.
func Order() *OrderBuilder {
	return &OrderBuilder{o: orders.Order{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

func (b *OrderBuilder) WithID(id string) *OrderBuilder { b.o.ID = id; return b }

func (b *OrderBuilder) WithTenant(t string) *OrderBuilder { b.o.Tenant = t; return b }

func (b *OrderBuilder) Build() orders.Order { return b.o }
```

### good/test/orders_test.go

```go
// The example has no unit tests; these two cases are the black-box
// path, each taking its tenant and ids from newScope so a second run on
// the shared store does not collide with the first.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/test/a"
)

func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()

	require.NoError(t, orders.Shared.Create(order), "expected the order to be created")
}

func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID(s.ID("first")).Build()), "expected the first order to be created")
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID(s.ID("second")).Build()), "expected the second order to be created")

	got := orders.Shared.Count(s.Tenant())

	require.Equal(t, 2, got, "expected only this test's orders in its tenant")
}
```

### good/test/scope_test.go

```go
// Holds no cases: newScope, the one helper every black-box test takes
// its identity from (v-test-scope).

package test_test

import (
	"crypto/rand"
	"testing"
)

// scope is one test's identity on the shared infrastructure.
type scope struct{ tenant string }

// newScope gives the test a fresh tenant.
func newScope(t *testing.T) scope {
	t.Helper()
	return scope{tenant: "tenant-" + rand.Text()}
}

// ID derives an id under the scope, unique to this test.
func (s scope) ID(name string) string { return s.tenant + "-" + name }

// Tenant returns the scope's tenant.
func (s scope) Tenant() string { return s.tenant }
```
<!-- /generated:code-good -->

## Run notes

What the rule prevents, shown by `go test`: `orders.Shared` stands in
for a shared database. `go test -count=1` passes both packages, but
`go test -count=2 ./bad/...`, a second run against the same store,
fails with `order exists`, while `go test -count=2 ./good/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/test`.

## False positives and negatives

From reading the script, not from runs:

- False positive: a test that gets its scope through another helper
  (`s := setup(t)`, which calls `newScope`) is reported; the convention
  names the one helper.
- False negative: an id held in a variable (`id := "order-1";
  WithID(id)`), or a literal passed to another setter (`WithEmail`,
  `WithSlug`, which builders-ids also names), passes.
- False negative: `newScope(t)` anywhere in the body counts, even when
  its result is never used for the request.
- False negative: a test whose body is not gofmt'd (its closing brace
  not alone on a line) is read to the next lone `}`; a test method on a
  testify suite is not read at all.
- Stays judgment: whether all state the test writes is under the scope.

## Cost and conflict

Cost: low to medium; the helper, and its call in each black-box test.
Conflict: none; builders-ids already has ids "derived from its scope
identity".

## Tried / didn't work

- The first version printed each missing-scope report when it reached
  the end of the test body, so it came after that body's literal-id
  lines; the script now sorts its output by file and line.
- No approach failed outright. The catalog names a script, and this one
  is awk over gofmt'd source; an analyzer would remove the brace and
  parameter-name limits above.
