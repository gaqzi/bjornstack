# conv-test-scope

Kind: script
Status: works
Summary: each black-box test takes its identity from `newScope(t)`; no literal ids

The guard that convention **v-test-scope** unlocks: a script over the
black-box `internal/test/` directory that fails a test that never takes a scope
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
	order := testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
}
```

The helper is `internal/test/scope_test.go`; it is not in `internal/testsetup/a`, which holds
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

`check.sh <test dir>` reads every `_test.go` file under the directory:

- a top-level `func TestXxx(t *testing.T) {` whose body, up to the
  first line that is a lone `}`, never contains `newScope(t)` (with the
  test's own parameter name);
- a line with `WithID(` followed by a string or raw string literal.

Exit 0 when clean, 1 when a test is reported, 2 with no directory.

## Protocol handoff

- **Convention:** Start each black-box test with `s := newScope(t)`,
  the one scope helper in the black-box package (not in `internal/testsetup/a`), and
  derive every id a request carries from it; never pass a literal to a
  builder's `WithID`.

  ```go
  func TestOrders_Create(t *testing.T) {
  	t.Parallel()
  	s := newScope(t) // fresh tenant
  	order := testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
  }
  ```

- **Rule ids:**
  - c-test-isolation-identity: `languages/go.md` test-isolation §
    Pattern mappings > Unit tests and coordinators, and builders-ids §
    Pattern mappings > Test data builders;
    `strategies/isolated-test-execution.md` unique-identity-per-test,
    factories-not-fixtures § Isolated Test Execution.
- **Guard covers:**
  - c-test-isolation-identity: a top-level `TestXxx` under `internal/test/`
    whose body never calls `newScope(t)`, and any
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
$ sh check.sh bad/internal/test
$ sh check.sh good/internal/test
$ sh names-test.sh
$ go test -count=2 ./bad/...
$ go test -count=2 ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh bad/internal/test
bad/internal/test/orders_test.go:14: TestOrders_Create never calls newScope(t): take the test identity from the scope helper (c-test-isolation-identity)
bad/internal/test/orders_test.go:16: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
bad/internal/test/orders_test.go:27: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
bad/internal/test/orders_test.go:38: TestOrders_Refuse never calls newScope(t): take the test identity from the scope helper (c-test-isolation-identity)
(exit status 1)
```

```
$ go test -count=2 ./bad/...
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/cmd/orders	[no test files]
--- FAIL: TestOrders_Create
    orders_test.go:18: 
        	Error Trace:	./bad/internal/test/orders_test.go:18
        	Error:      	Received unexpected error:
        	            	orders create: order exists
        	            	: exit status 1
        	Test:       	TestOrders_Create
        	Messages:   	expected the order to be created
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/internal/test
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/internal/testsetup	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh good/internal/test
(exit status 0)
```

```
$ sh names-test.sh
ok an unscoped test in a file with a space is flagged
ok a scoped test in a file with a space passes
ok an unreadable test file exits 2
(exit status 0)
```

```
$ go test -count=2 ./good/...
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/cmd/orders	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/test
?   	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/testsetup	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cmd/orders/main.go

```go
// Command orders creates and counts orders.
//
// Usage: orders <dir> create <tenant> <id> <cents>
//
//	orders <dir> count <tenant>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 5 && args[1] == "create":
		cents, err := strconv.ParseInt(args[4], 10, 64)
		if err != nil {
			return fmt.Errorf("parse cents: %w", err)
		}
		return orders.Store{Dir: args[0]}.Create(orders.Order{Tenant: args[2], ID: args[3], Cents: cents})
	case len(args) == 3 && args[1] == "count":
		n, err := orders.Store{Dir: args[0]}.Count(args[2])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, n)
		return err
	default:
		return errors.New("usage: orders <dir> create <tenant> <id> <cents> | count <tenant>")
	}
}
```

### bad/internal/test/main_test.go

```go
// Holds no cases: TestMain starts the system once for the package
// (go.md bb-infra).

package test_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/internal/testsetup"
)

var shop *testsetup.Shop

func TestMain(m *testing.M) {
	started, stop, err := testsetup.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	shop = started
	code := m.Run()
	if err := stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}
```

### bad/internal/test/orders_test.go

```go
package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/internal/testsetup"
)

// Breaks v-test-scope (guards/go/catalog.md, "Conventions that
// unlock guards"; row c-test-isolation-identity): no newScope(t), so
// the order lands in the builder's static tenant, shared by every test.
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	order := testsetup.Order().WithID("order-1").Build()

	require.NoError(t, shop.Create(t.Context(), order), "expected the order to be created")
}

// Breaks v-test-scope (row c-test-isolation-identity): it calls
// newScope(t) but passes a literal id to WithID, so two runs of the
// suite against one database collide.
func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID("first").Build()), "expected the first order to be created")

	got, err := shop.Count(t.Context(), s.Tenant())

	require.NoError(t, err, "expected the orders to be counted")
	require.Equal(t, 1, got, "expected only this test's order in its tenant")
}

// Breaks v-test-scope (row c-test-isolation-identity): no newScope(t),
// so its tenant and id are the same on every run; it stays repeatable
// only because a refused create stores no order.
func TestOrders_Refuse(t *testing.T) {
	t.Parallel()
	escaped := "escaped-order"
	climbing := "../" + escaped

	err := shop.Create(t.Context(), testsetup.Order().WithTenant("tenant-0b5c").WithID(climbing).Build())

	require.Error(t, err, "expected an id that climbs out of its tenant to be refused")
	got, err := shop.Count(t.Context(), escaped)
	require.NoError(t, err, "expected the tenant of the escaped name to be counted")
	require.Equal(t, 0, got, "expected nothing written outside the tenant")
}
```

### bad/internal/test/scope_test.go

```go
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

### bad/internal/testsetup/request.go

```go
package testsetup

// Request is what a test sends to create an order.
type Request struct {
	Tenant string
	ID     string
	Cents  int64
}

// RequestBuilder builds a Request.
type RequestBuilder struct{ r Request }

// Order starts from a valid order with a static id.
func Order() *RequestBuilder {
	return &RequestBuilder{r: Request{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

// WithID sets the id.
func (b *RequestBuilder) WithID(id string) *RequestBuilder { b.r.ID = id; return b }

// WithTenant sets the tenant.
func (b *RequestBuilder) WithTenant(t string) *RequestBuilder { b.r.Tenant = t; return b }

// Build returns the request.
func (b *RequestBuilder) Build() Request { return b.r }
```

### bad/internal/testsetup/shop.go

```go
// Package testsetup starts the system the black-box tests drive, the
// orders command over one state directory, and builds what they send
// it. It imports no other package of the module.
package testsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Shop is the built orders command and the state its runs share.
type Shop struct{ binary, state string }

// Start builds the orders command once, for TestMain; stop removes it
// and its state. It is called from a package in internal/test.
func Start(ctx context.Context) (shop *Shop, stop func() error, err error) {
	dir, err := os.MkdirTemp("", "orders")
	if err != nil {
		return nil, nil, fmt.Errorf("make the shop's directory: %w", err)
	}
	stop = func() error { return os.RemoveAll(dir) }
	shop = &Shop{binary: filepath.Join(dir, "orders"), state: filepath.Join(dir, "state")}
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", shop.binary, "../../cmd/orders").CombinedOutput(); err != nil {
		return nil, nil, errors.Join(fmt.Errorf("build orders: %s: %w", out, err), stop())
	}
	return shop, stop, nil
}

// Create runs orders create.
func (s *Shop) Create(ctx context.Context, r Request) error {
	_, err := s.run(ctx, "create", r.Tenant, r.ID, strconv.FormatInt(r.Cents, 10))
	return err
}

// Count runs orders count.
func (s *Shop) Count(ctx context.Context, tenant string) (int, error) {
	out, err := s.run(ctx, "count", tenant)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("read the count: %w", err)
	}
	return n, nil
}

func (s *Shop) run(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, s.binary, append([]string{s.state}, args...)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("orders %s: %s: %w", args[0], out, err)
	}
	return string(out), nil
}
```

### bad/orders/orders.go

```go
// Package orders stores orders per tenant in a directory, which stands
// in for the shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant, one file per order. It is safe
// for concurrent use, also by several processes.
type Store struct{ Dir string }

// Create stores o, or returns ErrExists when its id is taken.
func (s Store) Create(o Order) error {
	dir, err := s.tenantDir(o.Tenant)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	// The id is not trusted: a root refuses one that leads out of the
	// tenant's directory, which joining the paths would follow.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(o.ID, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	_, err = f.WriteString(strconv.FormatInt(o.Cents, 10))
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("write order: %w", err)
	}
	return nil
}

// Count returns the number of orders in tenant.
func (s Store) Count(tenant string) (int, error) {
	dir, err := s.tenantDir(tenant)
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return 0, fmt.Errorf("count orders of %q: %w", tenant, err)
	}
	return len(entries), nil
}

// tenantDir returns the directory of tenant. The tenant is not trusted
// and names the root itself, so it must be one path element: "..", "." or
// "a/b" would put the root somewhere else.
func (s Store) tenantDir(tenant string) (string, error) {
	if tenant == "." || tenant != filepath.Base(tenant) || !filepath.IsLocal(tenant) {
		return "", fmt.Errorf("tenant %q is not a single path element", tenant)
	}
	return filepath.Join(s.Dir, tenant), nil
}
```

### bad/orders/orders_test.go

```go
package orders_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"
)

func TestStore_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		tenant string
		quoted string
	}{
		{name: "a tenant of two path elements is refused", tenant: "acme/nested", quoted: `"acme/nested"`},
		{name: "a tenant naming the parent directory is refused", tenant: "..", quoted: `".."`},
		{name: "a tenant naming the current directory is refused", tenant: ".", quoted: `"."`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := orders.Store{Dir: t.TempDir()}

			err := store.Create(orders.Order{Tenant: tt.tenant, ID: "order-1", Cents: 100})

			require.ErrorContains(t, err, tt.quoted, "expected create to refuse the tenant")
		})
	}
}

func TestStore_Count(t *testing.T) {
	t.Parallel()
	store := orders.Store{Dir: t.TempDir()}

	_, err := store.Count("acme/nested")

	require.ErrorContains(t, err, `"acme/nested"`, "expected count to refuse the tenant")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cmd/orders/main.go

```go
// Command orders creates and counts orders.
//
// Usage: orders <dir> create <tenant> <id> <cents>
//
//	orders <dir> count <tenant>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 5 && args[1] == "create":
		cents, err := strconv.ParseInt(args[4], 10, 64)
		if err != nil {
			return fmt.Errorf("parse cents: %w", err)
		}
		return orders.Store{Dir: args[0]}.Create(orders.Order{Tenant: args[2], ID: args[3], Cents: cents})
	case len(args) == 3 && args[1] == "count":
		n, err := orders.Store{Dir: args[0]}.Count(args[2])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, n)
		return err
	default:
		return errors.New("usage: orders <dir> create <tenant> <id> <cents> | count <tenant>")
	}
}
```

### good/internal/test/main_test.go

```go
// Holds no cases: TestMain starts the system once for the package
// (go.md bb-infra).

package test_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/testsetup"
)

var shop *testsetup.Shop

func TestMain(m *testing.M) {
	started, stop, err := testsetup.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	shop = started
	code := m.Run()
	if err := stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		code = 1
	}
	os.Exit(code)
}
```

### good/internal/test/orders_test.go

```go
// The tenant rule's cases are unit tests in orders/. These three are the
// black-box path, two happy and one unhappy, an id that climbs out of its
// tenant; each takes its tenant and ids from newScope so a second run on
// the shared store does not collide with the first.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/testsetup"
)

func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	order := testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()

	require.NoError(t, shop.Create(t.Context(), order), "expected the order to be created")
}

func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("first")).Build()), "expected the first order to be created")
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("second")).Build()), "expected the second order to be created")

	got, err := shop.Count(t.Context(), s.Tenant())

	require.NoError(t, err, "expected the orders to be counted")
	require.Equal(t, 2, got, "expected only this test's orders in its tenant")
}

func TestOrders_Refuse(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	escaped := s.ID("escaped")
	climbing := "../" + escaped

	err := shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(climbing).Build())

	require.Error(t, err, "expected an id that climbs out of its tenant to be refused")
	got, err := shop.Count(t.Context(), escaped)
	require.NoError(t, err, "expected the tenant of the escaped name to be counted")
	require.Equal(t, 0, got, "expected nothing written outside the tenant")
}
```

### good/internal/test/scope_test.go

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

### good/internal/testsetup/request.go

```go
package testsetup

// Request is what a test sends to create an order.
type Request struct {
	Tenant string
	ID     string
	Cents  int64
}

// RequestBuilder builds a Request.
type RequestBuilder struct{ r Request }

// Order starts from a valid order with a static id.
func Order() *RequestBuilder {
	return &RequestBuilder{r: Request{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

// WithID sets the id.
func (b *RequestBuilder) WithID(id string) *RequestBuilder { b.r.ID = id; return b }

// WithTenant sets the tenant.
func (b *RequestBuilder) WithTenant(t string) *RequestBuilder { b.r.Tenant = t; return b }

// Build returns the request.
func (b *RequestBuilder) Build() Request { return b.r }
```

### good/internal/testsetup/shop.go

```go
// Package testsetup starts the system the black-box tests drive, the
// orders command over one state directory, and builds what they send
// it. It imports no other package of the module.
package testsetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Shop is the built orders command and the state its runs share.
type Shop struct{ binary, state string }

// Start builds the orders command once, for TestMain; stop removes it
// and its state. It is called from a package in internal/test.
func Start(ctx context.Context) (shop *Shop, stop func() error, err error) {
	dir, err := os.MkdirTemp("", "orders")
	if err != nil {
		return nil, nil, fmt.Errorf("make the shop's directory: %w", err)
	}
	stop = func() error { return os.RemoveAll(dir) }
	shop = &Shop{binary: filepath.Join(dir, "orders"), state: filepath.Join(dir, "state")}
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", shop.binary, "../../cmd/orders").CombinedOutput(); err != nil {
		return nil, nil, errors.Join(fmt.Errorf("build orders: %s: %w", out, err), stop())
	}
	return shop, stop, nil
}

// Create runs orders create.
func (s *Shop) Create(ctx context.Context, r Request) error {
	_, err := s.run(ctx, "create", r.Tenant, r.ID, strconv.FormatInt(r.Cents, 10))
	return err
}

// Count runs orders count.
func (s *Shop) Count(ctx context.Context, tenant string) (int, error) {
	out, err := s.run(ctx, "count", tenant)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("read the count: %w", err)
	}
	return n, nil
}

func (s *Shop) run(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, s.binary, append([]string{s.state}, args...)...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("orders %s: %s: %w", args[0], out, err)
	}
	return string(out), nil
}
```

### good/orders/orders.go

```go
// Package orders stores orders per tenant in a directory, which stands
// in for the shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant, one file per order. It is safe
// for concurrent use, also by several processes.
type Store struct{ Dir string }

// Create stores o, or returns ErrExists when its id is taken.
func (s Store) Create(o Order) error {
	dir, err := s.tenantDir(o.Tenant)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	// The id is not trusted: a root refuses one that leads out of the
	// tenant's directory, which joining the paths would follow.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(o.ID, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}
	_, err = f.WriteString(strconv.FormatInt(o.Cents, 10))
	if err := errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("write order: %w", err)
	}
	return nil
}

// Count returns the number of orders in tenant.
func (s Store) Count(tenant string) (int, error) {
	dir, err := s.tenantDir(tenant)
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return 0, fmt.Errorf("count orders of %q: %w", tenant, err)
	}
	return len(entries), nil
}

// tenantDir returns the directory of tenant. The tenant is not trusted
// and names the root itself, so it must be one path element: "..", "." or
// "a/b" would put the root somewhere else.
func (s Store) tenantDir(tenant string) (string, error) {
	if tenant == "." || tenant != filepath.Base(tenant) || !filepath.IsLocal(tenant) {
		return "", fmt.Errorf("tenant %q is not a single path element", tenant)
	}
	return filepath.Join(s.Dir, tenant), nil
}
```

### good/orders/orders_test.go

```go
package orders_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
)

func TestStore_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		tenant string
		quoted string
	}{
		{name: "a tenant of two path elements is refused", tenant: "acme/nested", quoted: `"acme/nested"`},
		{name: "a tenant naming the parent directory is refused", tenant: "..", quoted: `".."`},
		{name: "a tenant naming the current directory is refused", tenant: ".", quoted: `"."`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := orders.Store{Dir: t.TempDir()}

			err := store.Create(orders.Order{Tenant: tt.tenant, ID: "order-1", Cents: 100})

			require.ErrorContains(t, err, tt.quoted, "expected create to refuse the tenant")
		})
	}
}

func TestStore_Count(t *testing.T) {
	t.Parallel()
	store := orders.Store{Dir: t.TempDir()}

	_, err := store.Count("acme/nested")

	require.ErrorContains(t, err, `"acme/nested"`, "expected count to refuse the tenant")
}
```
<!-- /generated:code-good -->

## Run notes

What the rule prevents, shown by `go test`: each package's `TestMain`
starts one orders command over one state directory, which stands in for
a shared database. `go test -count=1 ./bad/...` passes, but
`go test -count=2 ./bad/...`, a second run against the same store,
fails with `order exists`, while `go test -count=2 ./good/...` passes.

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
