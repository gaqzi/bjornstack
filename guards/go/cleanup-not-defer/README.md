# cleanup-not-defer

Kind: analyzer
Status: works
Summary: a test helper registers teardown with `t.Cleanup`, not `defer`

A go/analysis analyzer that reports a `defer` in a test setup helper,
which should register its teardown with `t.Cleanup`. Catalog row
`b-cleanup-not-defer`, build order 29, in `guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **test-helper**, under "Unit tests and
coordinators": a setup helper "registers its teardown with
`t.Cleanup`, not `defer`". A deferred call runs when the helper
returns, so the test gets something already torn down.

## What it reports

In `_test.go` files, a top-level function that is not a `Test`,
`Benchmark`, `Fuzz` or `Example` function, takes a `*testing.T`,
`*testing.B` or `testing.TB`, and calls `Helper()` on it: every
`defer` in its own body (not inside a function literal, such as the
one passed to `t.Cleanup`), except a deferred `Unlock` or `RUnlock`.

## Protocol handoff

- **Rule ids:**
  - b-cleanup-not-defer: `languages/go.md` test-helper § Pattern
    mappings > Unit tests and coordinators.
- **Guard covers:**
  - b-cleanup-not-defer: a `defer` in the body of a test-file helper
    that takes a `*testing.T`, `*testing.B` or `testing.TB` and calls
    `Helper()` on it, except a deferred `Unlock` or `RUnlock`.
- **Protocol keeps:**
  - b-cleanup-not-defer: helpers that do not call `t.Helper()` or take
    no testing value (`func newDB() (*DB, func())`), which the guard
    does not judge; a `defer` that is right when the helper returns,
    such as closing a response body it read, taken by nolint.

<!-- generated:run -->
## Run

Catalog rows: [b-cleanup-not-defer](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/cleanup-not-defer ./cmd/cleanup-not-defer
$ bin/cleanup-not-defer ./bad/...
$ bin/cleanup-not-defer ./good/...
$ go test ./bad/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/cleanup-not-defer ./bad/...
./bad/greeter_test.go:20:2: defer in test helper startServer runs when the helper returns, before the test uses what it set up: register teardown with t.Cleanup (test-helper)
(exit status 3)
```

```
$ go test ./bad/...
--- FAIL: TestGreeter_ServeHTTP
    greeter_test.go:28: 
        	Error Trace:	./bad/greeter_test.go:28
        	Error:      	Received unexpected error:
        	            	Get "http://127.0.0.1:PORT/?name=ada": dial tcp 127.0.0.1:PORT: connect: connection refused
        	Test:       	TestGreeter_ServeHTTP
        	Messages:   	expected the server to answer
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/bad
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/analyzer
(exit status 0)
```

```
$ bin/cleanup-not-defer ./good/...
(exit status 0)
```

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/greeter.go

```go
// Package bad serves a greeting; its test helper breaks languages/go.md
// test-helper (catalog row b-cleanup-not-defer,
// guards/go/catalog.md).
package bad

import (
	"fmt"
	"net/http"
)

// Greeter answers every request with a greeting for the name query
// parameter.
func Greeter() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("name"))
	})
}
```

### bad/greeter_test.go

```go
// Rule: languages/go.md test-helper, catalog b-cleanup-not-defer.
// startServer closes the server with defer, so it is closed by the
// time startServer returns and the test's request is refused.
package bad_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/bad"
)

func startServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(bad.Greeter())
	defer srv.Close()
	return srv.URL
}

func TestGreeter_ServeHTTP(t *testing.T) {
	url := startServer(t)

	resp, err := http.Get(url + "/?name=ada")
	require.NoError(t, err, "expected the server to answer")
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "expected to read the body")

	require.Equal(t, "hello ada", string(body), "expected a greeting")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/greeter.go

```go
// Package good asks the greeting service for a greeting; its test
// helper follows languages/go.md test-helper (catalog row
// b-cleanup-not-defer, guards/go/catalog.md).
package good

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Greeting asks the greeting service at baseURL to greet name.
func Greeting(ctx context.Context, client *http.Client, baseURL, name string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/?name="+url.QueryEscape(name), nil)
	if err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	body, err := io.ReadAll(resp.Body)
	if err := errors.Join(err, resp.Body.Close()); err != nil {
		return "", fmt.Errorf("greet %s: %w", name, err)
	}
	return string(body), nil
}
```

### good/greeter_test.go

```go
// Follows languages/go.md test-helper, catalog b-cleanup-not-defer:
// startGreetingService registers the stub service's Close with
// t.Cleanup, so it runs after the test is done with the service.
package good_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/good"
)

// startGreetingService stubs the greeting service across the boundary
// (languages/go.md test-http).
func startGreetingService(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//nolint:errcheck // a failed write fails the test's request, which reports it
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("name"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestGreeting(t *testing.T) {
	url := startGreetingService(t)

	got, err := good.Greeting(t.Context(), http.DefaultClient, url, "ada")

	require.NoError(t, err, "expected the service to answer")
	require.Equal(t, "hello ada", got, "expected a greeting")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/analyzer`.

In `good/` the code under
test is a client of a greeting service, and the helper stubs that
service with `httptest.NewServer` (languages/go.md test-http) and
registers its `Close` with `t.Cleanup`.

## What the flagged code does

`go test ./bad/` fails: the helper's deferred `srv.Close()` has
already run when the test sends its request.

```
--- FAIL: TestGreeter_ServeHTTP (0.00s)
    greeter_test.go:28: 
        	Error Trace:	.../bad/greeter_test.go:28
        	Error:      	Received unexpected error:
        	            	Get "http://127.0.0.1:29429/?name=ada": dial tcp 127.0.0.1:29429: connect: connection refused
```

(path shortened; the port changes per run). `go test ./good/`, whose
helper registers `srv.Close` with `t.Cleanup`, passes.

## Known false positives and negatives

- False negative: a helper that does not call `t.Helper()` is not
  judged, so a helper that breaks both halves of test-helper passes
  this check.
- False negative: a helper that takes no testing value (a plain
  `func newDB() (*DB, func())`) is out of scope.
- False positive: a `defer` that is correct when the helper returns,
  other than `Unlock`/`RUnlock`, such as `defer resp.Body.Close()` in a
  helper that reads a response and returns its body, or a deferred
  `recover`. Those take `//nolint:cleanupnotdefer // <why>` once
  plugged into golangci-lint.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("cleanupnotdefer", New)`, list the module in
`.custom-gcl.yml`, enable `cleanupnotdefer` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- The catalog row reports any `DeferStmt` in the helper and lists a
  deferred unlock as the known false positive. `Unlock` and `RUnlock`
  are skipped by name instead, since releasing a lock when the helper
  returns is the right thing; other correct defers stay reported.
- Defers inside function literals are not counted: the analysistest
  case `cleanedUp` defers inside the `t.Cleanup` callback, which runs
  at the right time.
