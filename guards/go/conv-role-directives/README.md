# conv-role-directives

Kind: analyzer
Status: works
Summary: `//bs:edge`, `//bs:domain` and `//bs:coordinator` roles keep their rules

Guards for the convention **v-role-directives**: a package says it is
an edge or a domain with `//bs:edge` or `//bs:domain` in its package doc
comment, and a type says it is a coordinator with `//bs:coordinator` (or
`//bs:coordinator handles-failure`) on its declaration. Six go/analysis
analyzers read the directives, one per catalog row the convention
unlocks, plus a `roles` analyzer that reads them and exports them as
facts.

Convention: `guards/go/catalog.md`, section "Conventions that
unlock guards", subsection "v-role-directives" (rank 1). It is a
proposal the owner has not decided.

## Rules enforced

| Analyzer | Catalog row | Rule (path, heading) |
|---|---|---|
| `edgeverb` | c-err-edge-verb | `languages/go.md` err-wrap-verb and err-unwrap, "Go pitfalls" |
| `coordlogic` | c-coord-logic | `languages/go.md` coord-logic, "Unit tests and coordinators"; `tenets/compute-or-coordinate.md` |
| `coorddoubles` | c-coord-doubles (the doubled half) | `languages/go.md` coord-doubles and iface-consumer, "Unit tests and coordinators" / "Interfaces" |
| `coordglobals` | c-coord-globals | `languages/go.md` coord-globals, "Unit tests and coordinators" |
| `testhttp` | c-test-http | `languages/go.md` test-http, "Black-box tests"; `strategies/testing__contract.md` |
| `siblingdomains` | a-sibling-domains, with `//bs:domain` in place of its hand-kept list | `strategies/domain-first-packaging.md` no-sibling-domain-imports |

## What each reports

- `roles`: a `//bs:` name that is not on its list of every bjornstack
  directive, one on the list that is out of place, and a `//bs:coordinator`
  argument other than `handles-failure`. The list, with the doc comment
  each goes in:

  | Directive | Goes on |
  |---|---|
  | `//bs:edge`, `//bs:domain`, `//bs:projector` | a package |
  | `//bs:coordinator`, `//bs:implemented-outside` | a type |
  | `//bs:flag` | a const, also one spec in a const block |
  | `//bs:recover` | a function or method |

  A blank line between the directive and the declaration detaches it;
  this catches that. A block's own doc comment counts only when the
  block has one spec. Other arguments are not checked, and test files
  are skipped. A convention that adds a directive adds it to the list in
  `analyzer/roles.go`.
- `edgeverb`: outside a `//bs:edge` package, `fmt.Errorf` passing an
  `error` to `%v` or `%s`. Inside one, an error passed to `%w` unless it
  is `ctx.Err()`, `context.Canceled`, `context.DeadlineExceeded` or an
  error identity of this module (a package-level error variable it
  declares, or a value whose static type, or the type it points to, it
  declares), and an `Unwrap` method on a type that implements `error`.
  "This module" is the one in `go.mod`, not another module whose path
  is below it (another major version, or a directory with its own
  `go.mod`); where the analysis driver gives no module path, only the
  package being checked. Under `go vet`, an identity of a nested module
  reached through another package is missed and passes as this module's;
  this is accepted. Test files are skipped.
- `coordlogic`: in methods of a coordinator type, an `if` whose
  condition is not `<error> != nil`, `<error> == nil`, `ok` or `!ok`
  (with `handles-failure`: also `errors.Is`, `errors.As` and their
  negation), and every `switch`, type switch, `for` and `range`.
- `coordglobals`: in methods of a coordinator type, a reference to any
  package-level `var`, in any package, except names starting `Err` or
  `err` and values whose type comes from a metrics package (flag
  `-coordglobals.metrics`, default
  `expvar,github.com/prometheus/client_golang/prometheus`).
- `coorddoubles`: a coordinator's field whose type is not an interface,
  a func type or a basic type (a setting such as `string` or
  `time.Duration`). In test files, an argument to a coordinator's
  constructor (a `New*` function whose first result is a coordinator
  type, from this package or an imported one) that is not a func value,
  a value of a type declared in a `_test.go` file or an `internal/testsetup/a` package,
  `t.Context()`, or a basic-typed setting. `nil` is not a setting.
- `testhttp`: in a test package whose path has no `internal/test` elements, a call to
  `httptest.NewServer`/`NewTLSServer`/`NewUnstartedServer` whose handler
  comes from the package under test. For the tests of a `//bs:edge`
  package that calls a network service: no httptest server or
  testcontainers call in any of that test package's files, and a test
  type that implements a non-empty interface the edge package declares
  (a hand-written imitation of the client it wraps). An edge calls a
  network service when one of its non-test files directly imports
  `net`, `net/http`, `database/sql`, gRPC (`google.golang.org/grpc` or
  below it), an infrastructure client
  ([conv-bb-real-infra's list](../conv-bb-real-infra/README.md)) or one
  of these cloud storage clients, or a package below it:
  - `github.com/aws/aws-sdk-go-v2/service/s3`
  - `github.com/aws/aws-sdk-go/service/s3`
  - `cloud.google.com/go/storage`
  - `github.com/Azure/azure-sdk-for-go/sdk/storage/azblob`
  - `github.com/minio/minio-go`

  Other edges, such as one to the file system, are left alone.
- `siblingdomains`: a `//bs:domain` package importing another
  `//bs:domain` package.

## Protocol handoff

- **Convention:** Mark a package that talks to an outside system and
  translates its errors with `//bs:edge` in its package doc comment,
  and a domain package with `//bs:domain`. Mark a coordinator type with
  `//bs:coordinator` on its declaration, or
  `//bs:coordinator handles-failure` for a unit whose job is handling a
  failure; no blank line between the directive and the declaration.

  ```go
  // Package prices fetches prices from the outside price service.
  //
  //bs:edge
  package prices

  // Checkout prices an order.
  //
  //bs:coordinator
  type Checkout struct {
  	prices pricer                                // interface or func type
  	total  func(order.Order, map[string]int) int
  }
  ```

- **Rule ids:**
  - c-err-edge-verb: `languages/go.md` err-wrap-verb and err-unwrap §
    Go pitfalls; `strategies/failure-identity.md` translate-at-entry §
    Failure Identity.
  - c-coord-logic: `languages/go.md` coord-logic § Pattern mappings >
    Unit tests and coordinators; `tenets/compute-or-coordinate.md`
    logic-apart-from-collaborators and mapping-holds-no-business-rules §
    Compute or Coordinate; `strategies/testing__unit.md`
    classify-code-under-test § Unit Testing.
  - c-coord-doubles: `languages/go.md` coord-doubles and coord-inject §
    Pattern mappings > Unit tests and coordinators; iface-consumer §
    Pattern mappings > Interfaces; `strategies/testing__unit.md`
    double-every-collaborator, real-inputs-no-doubles and compare-output
    § Unit Testing.
  - c-coord-globals: `languages/go.md` coord-globals § Pattern mappings
    > Unit tests and coordinators.
  - c-test-http: `languages/go.md` test-http § Pattern mappings >
    Black-box tests; `strategies/testing__contract.md` (all steps) §
    Contract Testing.
  - a-sibling-domains: `languages/go.md` proto-packages § For the
    protocols; `strategies/domain-first-packaging.md`
    no-sibling-domain-imports § Domain-First Packaging (step 5); with
    `//bs:domain` the hand-kept domain list goes away.
- **Guard covers:**
  - c-err-edge-verb: the verb on every `fmt.Errorf` that passes an
    error, on both sides of the edge, the ctx-error and own-identity
    exceptions, and `Unwrap` on error types at the edge.
  - c-coord-logic: every branch and loop in a coordinator's methods
    other than `err`/`ok` checks (and `errors.Is`/`As` for
    `handles-failure`).
  - c-coord-doubles: that a coordinator's fields are interfaces, func
    types or settings, and that its tests construct it only with
    doubles.
  - c-coord-globals: every package-level var a coordinator reads, minus
    sentinels and the configured metrics packages.
  - c-test-http: a unit test serving its own package's handler on a
    port; an edge calling a network service whose tests start no test
    server or container; a test type imitating an interface such an edge
    declares.
  - a-sibling-domains: all of it, for packages carrying the directive.
- **Protocol keeps:**
  - c-err-edge-verb: deciding which package is an edge (placing
    `//bs:edge`), and wrapping a caller-supplied collaborator's error
    with `%w` under a nolint that says why. Unguarded: format strings
    with explicit argument indexes, `*` widths or a non-constant format,
    `errors.Join` and custom wrapper types. An edge is a package: move a
    function that talks to an outside system into an edge package.
  - c-coord-logic: deciding which type is a coordinator (placing the
    directive), whether it handles failures, and spotting a branch-free
    transform that still needs tests of its own.
  - c-coord-doubles: whether each double checks its arguments, and the
    fake-or-mock choice. Unguarded: a coordinator built in a test with
    a composite literal instead of `New*`.
  - c-coord-globals: placing the directive; nothing else.
  - c-test-http: placing `//bs:edge`; preferring a test server the
    service's authors provide. Unguarded: imitations of third-party
    clients, an edge that reaches the network only through a library
    not listed above, and an edge whose `foo_test` package does not import
    `foo`.
  - a-sibling-domains: placing `//bs:domain`; how two domains talk
    instead (shared interface or coordinating layer).

<!-- generated:run -->
## Run

Catalog rows: [c-err-edge-verb](../catalog.md#c-not-mechanically-checkable), [c-coord-logic](../catalog.md#c-not-mechanically-checkable), [c-coord-doubles](../catalog.md#c-not-mechanically-checkable), [c-coord-globals](../catalog.md#c-not-mechanically-checkable), [c-test-http](../catalog.md#c-not-mechanically-checkable), [a-sibling-domains](../catalog.md#a-installable-today)

```sh
$ go test ./analyzer/...
$ go build -o bin/role-directives ./cmd/role-directives
$ bin/role-directives ./bad/...
$ bin/role-directives ./good/...
$ go test -count=1 ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/role-directives ./bad/...
./bad/order/order.go:31:43: error passed with %v outside a //bs:edge package: wrap it with %w (edgeverb)
./bad/prices/prices.go:36:45: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator's (edgeverb)
./bad/prices/prices.go:52:22: error type *PriceError has an Unwrap method in a //bs:edge package: keep the outside message in Error() instead (edgeverb)
./bad/orderfile/orderfile.go:24:51: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator's (edgeverb)
./bad/checkout/checkout.go:41:2: loop in coordinator method Total: extract the transform into a collaborator (coordlogic)
./bad/checkout/checkout.go:48:2: if in coordinator method Total branches on more than err or ok: extract the decision into a collaborator (coordlogic)
./bad/checkout/checkout.go:49:20: coordinator method Total reads package-level var checkout.discountPercent: inject it as a collaborator or argument (coordglobals)
./bad/checkout/checkout.go:27:2: coordinator Checkout field prices has concrete type *github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices.Client: declare an interface or func type so tests can double it (coorddoubles)
./bad/checkout/checkout_test.go:15:20: argument to coordinator constructor New is not a double: pass a func literal, a type declared in a _test.go file or testsetup/a, or t.Context() (coorddoubles)
./bad/prices/prices_test.go:4:9: tests of //bs:edge package prices start no httptest server or container: test it through the real client against a test server (testhttp)
./bad/prices/prices_test.go:16:6: test type fakeDoer imitates prices.doer, the client the edge wraps: test through the real client against a test server (testhttp)
./bad/web/web_test.go:15:9: unit test serves web's own handler with httptest: call ServeHTTP with httptest.NewRecorder (testhttp)
./bad/checkout/checkout.go:12:2: domain package checkout imports domain package order: siblings never import each other (siblingdomains)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer
(exit status 0)
```

```
$ bin/role-directives ./good/...
(exit status 0)
```

```
$ go test -count=1 ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/checkout
?   	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/cmd/shop	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/internal/test/web
?   	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/orderfile
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/prices
ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/checkout/checkout.go

```go
// Package checkout prices and places orders.
//
//bs:domain
package checkout

import (
	"context"

	// Rule: strategies/domain-first-packaging.md
	// no-sibling-domain-imports; catalog row a-sibling-domains, fed by
	// //bs:domain. checkout and order are both domains.
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices"
)

// discountPercent is a hidden collaborator: a package-level var a
// coordinator reads (languages/go.md coord-globals; catalog row
// c-coord-globals).
var discountPercent = 10

// Checkout prices an order.
//
//bs:coordinator
type Checkout struct {
	// Rule: languages/go.md coord-doubles; catalog row c-coord-doubles.
	// A concrete client cannot be replaced by a double.
	prices *prices.Client
}

// New returns a Checkout.
func New(p *prices.Client) *Checkout { return &Checkout{prices: p} }

// Total prices every line of o.
func (c *Checkout) Total(ctx context.Context, o order.Order) (int, error) {
	if err := order.Validate(o); err != nil {
		return 0, err
	}
	total := 0
	// Rule: languages/go.md coord-logic; catalog row c-coord-logic. The
	// loop and the discount branch are computation inside a coordinator.
	for _, l := range o.Lines {
		p, err := c.prices.Price(ctx, l.SKU)
		if err != nil {
			return 0, err
		}
		total += p * l.Qty
	}
	if total > 10000 {
		total -= total * discountPercent / 100
	}
	return total, nil
}
```

### bad/checkout/checkout_test.go

```go
package checkout_test

import (
	"net/http"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices"
)

func TestCheckout_Total(t *testing.T) {
	// Rule: languages/go.md coord-doubles; catalog row c-coord-doubles.
	// The coordinator gets the production client, not a double.
	c := checkout.New(prices.New(http.DefaultClient, "http://localhost:1"))

	_, err := c.Total(t.Context(), order.Order{ID: "o1"})

	if err == nil {
		t.Fatal("expected an error for an empty order")
	}
}
```

### bad/order/order.go

```go
// Package order holds orders and their totals.
//
//bs:domain
package order

import (
	"errors"
	"fmt"
)

// ErrEmpty means the order has no lines.
var ErrEmpty = errors.New("empty order")

// Order is a customer's order.
type Order struct {
	ID    string
	Lines []Line
}

// Line is one SKU and its quantity.
type Line struct {
	SKU string
	Qty int
}

// Validate returns ErrEmpty for an order with no lines.
func Validate(o Order) error {
	if len(o.Lines) == 0 {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// Above the edge, %v drops the identity callers match on.
		return fmt.Errorf("order %s: %v", o.ID, ErrEmpty)
	}
	return nil
}
```

### bad/orderfile/orderfile.go

```go
// Package orderfile reads orders from disk.
//
//bs:edge
package orderfile

import (
	"fmt"
	"os"
)

// Read returns the order file with the id.
func Read(dir, id string) ([]byte, error) {
	// The id is not trusted: a root refuses one that leads out of dir,
	// which joining the paths would follow.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(id)
	if err != nil {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// %w at the edge passes the file system's identity on.
		return nil, fmt.Errorf("read order %s: %w", id, err)
	}
	return b, nil
}
```

### bad/prices/prices.go

```go
// Package prices fetches prices from the outside price service.
//
//bs:edge
package prices

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client calls the price service.
type Client struct {
	http doer
	base string
}

// New returns a client for the service at base.
func New(http doer, base string) *Client { return &Client{http: http, base: base} }

// Price returns the price of sku in cents.
func (c *Client) Price(ctx context.Context, sku string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/prices/"+sku, nil)
	if err != nil {
		return 0, &PriceError{SKU: sku, cause: err}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// %w at the edge passes the transport's identity on.
		return 0, fmt.Errorf("price %s: %w", sku, err)
	}
	defer resp.Body.Close()
	return strconv.Atoi(resp.Header.Get("X-Price"))
}

// PriceError says which SKU the service could not price.
type PriceError struct {
	SKU   string
	cause error
}

func (e *PriceError) Error() string { return "price " + e.SKU + ": " + e.cause.Error() }

// Unwrap breaks err-unwrap (catalog row c-err-edge-verb): at the edge an
// error type keeps the outside message and has no Unwrap.
func (e *PriceError) Unwrap() error { return e.cause }
```

### bad/prices/prices_test.go

```go
// Rule: languages/go.md test-http; catalog row c-test-http. The edge is
// tested against a hand-written imitation of its HTTP client, and no
// test starts a server.
package prices_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices"
)

type fakeDoer struct{ price string }

func (f fakeDoer) Do(*http.Request) (*http.Response, error) {
	h := http.Header{}
	h.Set("X-Price", f.price)
	return &http.Response{Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func TestClient_Price(t *testing.T) {
	c := prices.New(fakeDoer{price: "120"}, "http://prices")

	got, err := c.Price(context.Background(), "apple")

	if err != nil || got != 120 {
		t.Fatalf("expected 120, got %d, %v", got, err)
	}
}
```

### bad/web/web.go

```go
// Package web serves the checkout over HTTP.
package web

import (
	"net/http"
	"strconv"
)

// Handler answers price checks.
type Handler struct{}

func (Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte(strconv.Itoa(len(r.URL.Path))))
}
```

### bad/web/web_test.go

```go
package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/web"
)

func TestHandler_ServeHTTP(t *testing.T) {
	// Rule: languages/go.md test-http; catalog row c-test-http. A
	// handler's unit test serves it on a real port instead of calling
	// ServeHTTP.
	srv := httptest.NewServer(web.Handler{})
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/abc")

	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %v", err)
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/checkout/checkout.go

```go
// Package checkout prices and places orders. It is not a domain of its
// own: it coordinates order and prices.
package checkout

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

type pricer func(ctx context.Context, o order.Order) (map[string]int, error)

// Checkout prices an order.
//
//bs:coordinator
type Checkout struct {
	prices pricer
	total  func(order.Order, map[string]int) int
}

// New returns a Checkout.
func New(prices pricer, total func(order.Order, map[string]int) int) *Checkout {
	return &Checkout{prices: prices, total: total}
}

// Total prices every line of o.
func (c *Checkout) Total(ctx context.Context, o order.Order) (int, error) {
	if err := order.Validate(o); err != nil {
		return 0, err
	}
	prices, err := c.prices(ctx, o)
	if err != nil {
		return 0, err
	}
	return c.total(o, prices), nil
}
```

### good/checkout/checkout_test.go

```go
package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

func TestCheckout_Total(t *testing.T) {
	o := order.Order{ID: "o1", Lines: []order.Line{{SKU: "apple", Qty: 2}}}
	prices := func(context.Context, order.Order) (map[string]int, error) {
		return map[string]int{"apple": 120}, nil
	}
	total := func(order.Order, map[string]int) int { return 240 }
	c := checkout.New(prices, total)

	got, err := c.Total(t.Context(), o)

	require.NoError(t, err, "expected the checkout to price the order")
	require.Equal(t, 240, got, "expected the total")
}
```

### good/cmd/shop/main.go

```go
// Command shop serves price checks and totals orders.
//
// Usage: shop serve <addr>
//
//	shop total <order-dir> <order-id> <prices-url>
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/orderfile"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/prices"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web"
)

const timeout = 10 * time.Second

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 2 && args[0] == "serve":
		return serve(ctx, args[1])
	case len(args) == 4 && args[0] == "total":
		return total(ctx, args[1], args[2], args[3])
	default:
		return errors.New("usage: shop serve <addr> | total <order-dir> <order-id> <prices-url>")
	}
}

// serve prints the address it listens on, then serves until it fails.
func serve(ctx context.Context, addr string) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	if _, err := fmt.Fprintln(os.Stdout, listener.Addr()); err != nil {
		return fmt.Errorf("print the address %s: %w", listener.Addr(), err)
	}
	server := &http.Server{Handler: web.Handler{}, ReadHeaderTimeout: timeout}
	if err := server.Serve(listener); err != nil {
		return fmt.Errorf("serve on %s: %w", listener.Addr(), err)
	}
	return nil
}

// total prints what the order costs at the price service's prices.
func total(ctx context.Context, dir, id, pricesURL string) error {
	skus, err := orderfile.Repository{Dir: dir}.SKUs(id)
	if err != nil {
		return fmt.Errorf("load order %s from %s: %w", id, dir, err)
	}
	client := prices.New(&http.Client{Timeout: timeout}, pricesURL)
	cents, err := checkout.New(pricesFrom(client), order.Total).Total(ctx, orderOf(id, skus))
	if err != nil {
		return fmt.Errorf("total order %s at %s: %w", id, pricesURL, err)
	}
	if _, err := fmt.Fprintln(os.Stdout, cents); err != nil {
		return fmt.Errorf("print the total of order %s: %w", id, err)
	}
	return nil
}

// orderOf makes an order with one of each SKU listed.
func orderOf(id string, skus []string) order.Order {
	o := order.Order{ID: id}
	for _, sku := range skus {
		o.Lines = append(o.Lines, order.Line{SKU: sku, Qty: 1})
	}
	return o
}

// pricesFrom asks the client for the price of each of an order's SKUs.
func pricesFrom(client *prices.Client) func(context.Context, order.Order) (map[string]int, error) {
	return func(ctx context.Context, o order.Order) (map[string]int, error) {
		found := make(map[string]int, len(o.Lines))
		for _, line := range o.Lines {
			cents, err := client.Price(ctx, line.SKU)
			if err != nil {
				return nil, fmt.Errorf("price order %s: %w", o.ID, err)
			}
			found[line.SKU] = cents
		}
		return found, nil
	}
}
```

### good/internal/test/web/web_test.go

```go
// Black-box test of the shop binary: under internal/test/, running it,
// and calling it on its port, is what the rule asks for. The handler's
// cases are in web's own tests, and the rules of a total are those of the
// order and checkout packages, whose cases belong in their own tests;
// this file keeps one path over HTTP and one through `shop total`.

package web_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestServer(t *testing.T) {
	t.Parallel()
	binary := buildShop(t)

	t.Run("serve", func(t *testing.T) {
		t.Parallel()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, startShop(t, binary)+"/abc", nil)
		require.NoError(t, err, "expected the request to build")

		resp, err := http.DefaultClient.Do(req)

		require.NoError(t, err, "expected the server to answer")
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "expected the body to read")
		require.NoError(t, resp.Body.Close(), "expected the body to close")
		require.Equal(t, http.StatusOK, resp.StatusCode, "expected 200")
		require.Equal(t, "4", string(body), "expected the path's length")
	})

	t.Run("total", func(t *testing.T) {
		t.Parallel()
		orders := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(orders, "o1"), []byte("apple\npear\n"), 0o600),
			"expected the order file to write")
		mux := http.NewServeMux()
		mux.Handle("GET /prices/apple", priced("8000"))
		mux.Handle("GET /prices/pear", priced("4000"))
		prices := httptest.NewServer(mux)
		t.Cleanup(prices.Close)

		out, err := exec.CommandContext(t.Context(), binary, "total", orders, "o1", prices.URL).CombinedOutput()

		require.NoError(t, err, "expected shop to total the order, output:\n%s", out)
		require.Equal(t, "10800\n", string(out), "expected a tenth off 120.00")
	})
}

// buildShop builds the shop command and returns the binary's path. The
// test needs -count=1: Go's test cache does not see the sources of a
// binary built in a subprocess, so it would replay a stale pass after
// they change.
func buildShop(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "shop")
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "../../../cmd/shop").CombinedOutput()
	require.NoError(t, err, "expected shop to build, output:\n%s", out)
	return binary
}

// startShop serves the shop binary on a free port until the test ends and
// returns the server's URL.
func startShop(t *testing.T, binary string) string {
	t.Helper()
	// The deadline kills a server that never says where it listens.
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	shop := exec.CommandContext(ctx, binary, "serve", "127.0.0.1:0")
	shop.Stderr = t.Output()
	stdout, err := shop.StdoutPipe()
	require.NoError(t, err, "expected a pipe for shop's output")
	require.NoError(t, shop.Start(), "expected shop to start")
	t.Cleanup(func() {
		cancel()
		require.Error(t, shop.Wait(), "expected shop to serve until it is killed")
	})

	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err, "expected shop to print the address it listens on")
	return "http://" + strings.TrimSpace(address)
}

// priced answers as the price service does for a SKU that costs cents.
func priced(cents string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Price", cents)
	}
}
```

### good/order/order.go

```go
// Package order holds orders and their totals.
//
//bs:domain
package order

import (
	"errors"
	"fmt"
)

// ErrEmpty means the order has no lines.
var ErrEmpty = errors.New("empty order")

// Order is a customer's order.
type Order struct {
	ID    string
	Lines []Line
}

// Line is one SKU and its quantity.
type Line struct {
	SKU string
	Qty int
}

// Validate returns ErrEmpty for an order with no lines.
func Validate(o Order) error {
	if len(o.Lines) == 0 {
		return fmt.Errorf("order %s: %w", o.ID, ErrEmpty)
	}
	return nil
}

// Total sums the priced lines, with a tenth off above 100.00.
func Total(o Order, price map[string]int) int {
	total := 0
	for _, l := range o.Lines {
		total += price[l.SKU] * l.Qty
	}
	if total > 10000 {
		total -= total / 10
	}
	return total
}
```

### good/orderfile/orderfile.go

```go
// Package orderfile reads orders kept as one file of SKUs each. It is
// the edge to the file system.
//
//bs:edge
package orderfile

import (
	"fmt"
	"os"
	"strings"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

// Repository reads <dir>/<id>.
type Repository struct{ Dir string }

// SKUs returns the SKUs of the order with the id. A file with none fails
// with order.ErrEmpty; a file-system failure is text only.
func (r Repository) SKUs(id string) ([]string, error) {
	// The id is not trusted: a root refuses one that leads out of Dir,
	// which joining the paths would follow.
	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(id)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	skus := strings.Fields(string(b))
	if len(skus) == 0 {
		return nil, fmt.Errorf("read order %s: %w", id, order.ErrEmpty)
	}
	return skus, nil
}
```

### good/orderfile/orderfile_test.go

```go
package orderfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/orderfile"
)

func TestRepository_SKUs(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	dir := filepath.Join(parent, "orders")
	require.NoError(t, os.Mkdir(dir, 0o700), "expected to make the orders directory")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "o1"), nil, 0o600), "expected to write an empty order")
	require.NoError(t, os.WriteFile(filepath.Join(parent, "outside"), []byte("sku-1"), 0o600), "expected to write a file outside the directory")

	tests := []struct {
		name   string
		id     string
		assert func(t *testing.T, got []string, err error)
	}{
		{
			name: "an empty file is an empty order",
			id:   "o1",
			assert: func(t *testing.T, _ []string, err error) {
				t.Helper()
				require.ErrorIs(t, err, order.ErrEmpty, "expected an empty file to be an empty order")
			},
		},
		{
			name: "an id that climbs out of the directory is refused",
			id:   "../outside",
			assert: func(t *testing.T, _ []string, err error) {
				t.Helper()
				require.Error(t, err, "expected the file outside the directory to be refused")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orderfile.Repository{Dir: dir}.SKUs(tt.id)

			tt.assert(t, got, err)
		})
	}
}
```

### good/prices/prices.go

```go
// Package prices fetches prices from the outside price service.
//
//bs:edge
package prices

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

// Client calls the price service.
type Client struct {
	http *http.Client
	base string
}

// New returns a client for the service at base.
func New(c *http.Client, base string) *Client { return &Client{http: c, base: base} }

// Price returns the price of sku in cents. A failure is a *PriceError,
// except that a cancelled or expired ctx stays reachable with
// errors.Is.
func (c *Client) Price(ctx context.Context, sku string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/prices/"+sku, nil)
	if err != nil {
		return 0, &PriceError{SKU: sku, Reason: err.Error()}
	}
	resp, err := c.http.Do(req)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return 0, fmt.Errorf("price %s: %w", sku, ctx.Err())
	}
	if err != nil {
		return 0, &PriceError{SKU: sku, Reason: fmt.Errorf("call: %v", err).Error()}
	}
	defer func() { _ = resp.Body.Close() }()
	return strconv.Atoi(resp.Header.Get("X-Price"))
}

// PriceError says which SKU the service could not price, keeping the
// outside message as text.
type PriceError struct {
	SKU    string
	Reason string
}

func (e *PriceError) Error() string { return "price " + e.SKU + ": " + e.Reason }
```

### good/prices/prices_test.go

```go
package prices_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/prices"
)

func TestClient_Price(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Price", "120")
	}))
	t.Cleanup(srv.Close)
	c := prices.New(srv.Client(), srv.URL)

	got, err := c.Price(t.Context(), "apple")

	require.NoError(t, err, "expected the service to price the SKU")
	require.Equal(t, 120, got, "expected the service's price")
}
```

### good/web/web.go

```go
// Package web serves the checkout over HTTP.
package web

import (
	"net/http"
	"strconv"
)

// Handler answers price checks.
type Handler struct{}

func (Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//nolint:errcheck // a failed write means the client went away; no one is left to tell
	w.Write([]byte(strconv.Itoa(len(r.URL.Path))))
}
```

### good/web/web_test.go

```go
package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web"
)

func TestHandler_ServeHTTP(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/abc", nil)

	web.Handler{}.ServeHTTP(rec, req)

	require.Equal(t, "4", rec.Body.String(), "expected the path's length")
}
```
<!-- /generated:code-good -->

## Run notes

`cmd/role-directives` is a multichecker over all seven analyzers, not a
singlechecker: the rows are separate analyzers so each has its own
`//nolint` id in golangci-lint (below).

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer`. Removing the
`// want` on `testdata/src/shop/shop.go:8` made it fail with
"unexpected diagnostic: domain package shop imports domain package
order", so the tests pin the reports. The `roles` test also pins the
facts it exports (`// want Checkout:"coordinator"`,
`// want package:"role\\(edge,domain\\)"`).

`go vet -vettool=$(pwd)/role-directives ./bad/...` (the binary built
from `cmd/role-directives`) printed the same twelve reports with
relative paths, exit 1. That driver runs each package in its own
process and passes facts between them as files.

## Two facts settled by running them

- **The parser keeps `//bs:` lines in `ast.File.Doc`.** A scratch
  program parsing a file with `parser.ParseComments` printed
  `file.Doc.List=["// Package pgstore stores orders." "//" "//bs:edge"]`
  and `file.Doc.Text()="Package pgstore stores orders.\n"`: the
  directive is in `List`, and `Text()` drops it as it drops `//go:`
  lines. The same holds for `GenDecl.Doc` on a type
  (`["// Checkout does things." "//" "//bs:coordinator handles-failure"]`).
  Two traps: a directive followed by a blank line is in no `Doc` at all
  (`Detached: GenDecl.Doc=[]`), and inside a `type ( ... )` group it is
  on `TypeSpec.Doc`, not `GenDecl.Doc`. `roles` reads both and reports
  the detached case.
- **Package and object facts cross packages, standalone and in
  golangci-lint.** `siblingdomains` on `bad/checkout` needs `order`'s
  package fact, and `coorddoubles` on `checkout_test` needs the
  coordinator fact on `checkout.Checkout`. Both reports appear from
  `go run ./cmd/role-directives`, from `go vet -vettool`, and from the
  golangci-lint custom binary, including when it is run on
  `./bad/checkout/` alone (6 issues, the two cross-package ones among
  them), so the facts come from analysing the dependencies, not from
  both packages being in the run. One limit: a pass imports only facts
  of its own analyzer's `FactTypes` (see Tried / didn't work).

## Known false positives and negatives

- False negative, by the rule's own exception: a caller-supplied
  collaborator's error (an `io.Reader` passed in) is wrapped with `%w`
  at the edge; that needs `//nolint:edgeverb // <why>`, which only
  golangci-lint honours. The standalone checker has no suppression.
- False negative: `edgeverb` gives up on format strings with explicit
  argument indexes (`%[1]v`) or `*` widths, and on non-constant
  formats. `errors.Join` and custom wrapper types are not checked.
- False positive: `coordlogic` allows `ok` only under that name; a bool
  from a comma-ok read named `found` is reported. A transform with no
  branch that still needs tests of its own passes (stays judgment).
- False positive: `coordglobals` reports `os.Args`, `os.Stdout` and
  every other package-level var outside the metrics list, the logger in
  `slog.Default` included. A metrics library whose values are not of a
  named type from its own package is not recognised.
- `coorddoubles` treats any interface, func or basic-typed field as
  fine, so a `[]string` setting is reported (false positive) and an
  interface field filled with a production type at construction passes
  unless that happens in a test. A coordinator built with a composite
  literal instead of `New*` is not checked in tests.
- `coorddoubles` judges an argument by its static type: a variable of
  an interface type declared in production code is reported even when
  it holds a test double.
- `testhttp` finds the package under test of `foo_test` only when
  `foo_test` imports `foo`; otherwise neither edge check runs. The
  "starts a server" check is per test package: an edge whose external
  tests start a server but whose in-package tests do not is reported on
  the in-package ones. The imitation check covers only interfaces the
  edge package declares; an imitation of a third-party client
  interface, or of a concrete client by embedding, passes.
- The black-box path is any package path with an `internal` element
  followed by `test`, not only the module's own `internal/test/`,
  because an analyzer does not know the module root.
- `siblingdomains` does not see a domain import reached through a
  non-domain package (that is allowed by the strategy too).

## Plugging into golangci-lint (module plugin system)

Tried, and it works, with one plugin per analyzer. The registration
package was added in a scratch copy (as on `guards/no-test-logic`) so
this example's layout matches the others:

```go
// Package plugin registers each v-role-directives analyzer as its own
// golangci-lint module plugin, so each has its own //nolint id.
package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer"
)

func init() {
	for _, a := range analyzer.All[1:] {
		register.Plugin(a.Name, func(any) (register.LinterPlugin, error) {
			return linter{a}, nil
		})
	}
}

type linter struct{ a *analysis.Analyzer }

func (l linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{l.a}, nil
}

func (linter) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
```

`.custom-gcl.yml` (after `go get github.com/golangci/plugin-module-register@v0.1.2`):

```yaml
version: v2.16.0
name: gcl-custom
destination: ./bin
plugins:
  - module: github.com/gaqzi/bjornstack/guards/go/conv-role-directives
    import: github.com/gaqzi/bjornstack/guards/go/conv-role-directives/plugin
    path: .
```

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: none
  enable: [edgeverb, coordlogic, coordglobals, coorddoubles, testhttp, siblingdomains]
  settings:
    custom:
      edgeverb: {type: module, description: c-err-edge-verb}
      coordlogic: {type: module, description: c-coord-logic}
      coordglobals: {type: module, description: c-coord-globals}
      coorddoubles: {type: module, description: c-coord-doubles}
      testhttp: {type: module, description: c-test-http}
      siblingdomains: {type: module, description: a-sibling-domains}
issues:
  max-same-issues: 0
  max-issues-per-linter: 0
```

`golangci-lint custom -v` built `bin/gcl-custom` in 53 seconds.
`bin/gcl-custom run --allow-parallel-runners ./bad/...` printed
(verbatim, exit 1):

```
bad/checkout/checkout.go:27:2: coordinator Checkout field prices has concrete type *github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices.Client: declare an interface or func type so tests can double it (coorddoubles) (coorddoubles)
	prices *prices.Client
	^
bad/checkout/checkout_test.go:15:20: argument to coordinator constructor New is not a double: pass a func literal, a type declared in a _test.go file or testsetup/a, or t.Context() (coorddoubles) (coorddoubles)
	c := checkout.New(prices.New(http.DefaultClient, "http://localhost:1"))
	                  ^
bad/checkout/checkout.go:49:20: coordinator method Total reads package-level var checkout.discountPercent: inject it as a collaborator or argument (coordglobals) (coordglobals)
		total -= total * discountPercent / 100
		                 ^
bad/checkout/checkout.go:41:2: loop in coordinator method Total: extract the transform into a collaborator (coordlogic) (coordlogic)
	for _, l := range o.Lines {
	^
bad/checkout/checkout.go:48:2: if in coordinator method Total branches on more than err or ok: extract the decision into a collaborator (coordlogic) (coordlogic)
	if total > 10000 {
	^
bad/order/order.go:31:43: error passed with %v outside a //bs:edge package: wrap it with %w (edgeverb) (edgeverb)
		return fmt.Errorf("order %s: %v", o.ID, ErrEmpty)
		                                        ^
bad/orderfile/orderfile.go:18:51: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator's (edgeverb) (edgeverb)
		return nil, fmt.Errorf("read order %s: %w", id, err)
		                                                ^
bad/prices/prices.go:36:45: error wrapped with %w in a //bs:edge package: translate it with %v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator's (edgeverb) (edgeverb)
		return 0, fmt.Errorf("price %s: %w", sku, err)
		                                          ^
bad/prices/prices.go:52:22: error type *PriceError has an Unwrap method in a //bs:edge package: keep the outside message in Error() instead (edgeverb) (edgeverb)
func (e *PriceError) Unwrap() error { return e.cause }
                     ^
bad/checkout/checkout.go:12:2: domain package checkout imports domain package order: siblings never import each other (siblingdomains) (siblingdomains)
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/order"
	^
bad/prices/prices_test.go:4:9: tests of //bs:edge package prices start no httptest server or container: test it through the real client against a test server (testhttp) (testhttp)
package prices_test
        ^
bad/prices/prices_test.go:16:6: test type fakeDoer imitates prices.doer, the client the edge wraps: test through the real client against a test server (testhttp) (testhttp)
type fakeDoer struct{ price string }
     ^
bad/web/web_test.go:15:9: unit test serves web's own handler with httptest: call ServeHTTP with httptest.NewRecorder (testhttp) (testhttp)
	srv := httptest.NewServer(web.Handler{})
	       ^
13 issues:
* coorddoubles: 2
* coordglobals: 1
* coordlogic: 2
* edgeverb: 4
* siblingdomains: 1
* testhttp: 3
```

and on `./good/...`: `0 issues.`, exit 0. `--allow-parallel-runners`
was needed only because another golangci-lint run held the lock on this
machine at the time.

Adding `//nolint:edgeverb // trial` to `bad/order/order.go:31` dropped
that report (12 issues). Required analyzers (`roles`) need no
registration: golangci-lint runs them from `Requires`.

## Tried / didn't work

- Importing `roles`' facts from the check analyzers with
  `pass.ImportPackageFact` returned nothing: the first analysistest run
  reported every same-package diagnostic but neither cross-package one
  (`checkout.go:12` and `checkout_test.go:19` of the testdata as it was then missing). A pass only sees
  facts of its own analyzer's `FactTypes`. Fixed by having `roles` copy
  `pass.AllPackageFacts()` and `pass.AllObjectFacts()` into its result,
  which the other analyzers read through `ResultOf`.
- One plugin returning all seven analyzers (`register.Plugin("roledirectives", ...)`)
  also printed the twelve reports, but `//nolint:edgeverb` did not
  suppress anything: golangci-lint matches nolint ids against the
  plugin's linter name, so only `//nolint:roledirectives` worked, which
  silences every row at once. Registering each analyzer as its own
  plugin gives each its own id.
- The catalog's nolint id `edge-verb` cannot be used: an analyzer name
  must be a Go identifier, so it is `edgeverb`.
- analysistest checks each analyzer's `// want` lines against that
  analyzer only, so testdata packages shared between analyzers failed
  on the other analyzers' expectations; each analyzer has its own
  testdata packages.
