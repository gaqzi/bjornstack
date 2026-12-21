# conv-xxx-context

Kind: analyzer
Status: works
Summary: an `Xxx` beside `XxxContext` is a deprecated one-line shim

A go/analysis analyzer that reports an exported `Xxx` beside an
exported `XxxContext` when `Xxx` is not a deprecated one-line call of
`XxxContext(context.Background(), ...)`. Catalog row
`c-ctx-retrofit`, unlocked by convention `v-xxx-context`
("Conventions that unlock guards", rank 9), in
`guards/go/catalog.md`.

## Convention

`languages/go.md`, rule **ctx-retrofit**, under "Context": a
retrofit adds `XxxContext(ctx, ...)` beside the old `Xxx`. The
naming is already in go.md; no other guard branch checks it. The name
pair marks where a retrofit happened.

## Rule enforced

`languages/go.md`, rule **ctx-retrofit**, under "Context": "keep the
old function working by calling the new one with
`context.Background()`, and mark the old one deprecated"
(`strategies/grow-dont-break.md` steps 3 and 5).

## What it reports

For every exported function, and every exported method keyed by its
receiver's base type, named `Xxx` where the same package (or the same
receiver type) has an exported `XxxContext`:

- a doc comment with no paragraph starting `Deprecated: `;
- a body that is not exactly one statement, a call or a `return` of a
  call, to that `XxxContext` with `context.Background()` as its
  first argument.

## Protocol handoff

- **Convention:** Retrofit ctx onto an exported `Xxx` by adding
  `XxxContext(ctx, ...)` beside it, under exactly that name, and turn
  `Xxx` into a deprecated one-statement call of
  `XxxContext(context.Background(), ...)`.

  ```go
  // Fetch gets url.
  //
  // Deprecated: Use FetchContext.
  func Fetch(url string) ([]byte, error) {
  	return FetchContext(context.Background(), url)
  }
  ```

- **Rule ids:**
  - c-ctx-retrofit: `languages/go.md` ctx-retrofit § Pattern mappings >
    Context.
- **Guard covers:**
  - c-ctx-retrofit: for every exported `Xxx` (function, or method on
    the same receiver type) with an exported `XxxContext`, a doc with
    no `Deprecated: ` paragraph, or a body that is not one call of
    `XxxContext` with `context.Background()` first.
- **Protocol keeps:**
  - c-ctx-retrofit: whether to retrofit or change in place (every
    caller yours, or no outside callers); the arguments after
    `context.Background()`; retrofits under other names (`FetchCtx`);
    an unrelated pair that shares the names, by
    `//nolint:ctxretrofit // <why>`.

<!-- generated:run -->
## Run

Catalog rows: [c-ctx-retrofit](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/conv-xxx-context ./cmd/conv-xxx-context
$ bin/conv-xxx-context ./bad/...
$ bin/conv-xxx-context ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/conv-xxx-context ./bad/...
./bad/fetch.go:30:6: Get has GetContext beside it but no Deprecated: paragraph in its doc (ctx-retrofit)
./bad/fetch.go:30:6: Get must be one statement calling GetContext(context.Background(), ...) (ctx-retrofit)
./bad/fetch.go:51:17: Head must be one statement calling HeadContext(context.Background(), ...) (ctx-retrofit)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-xxx-context/analyzer
(exit status 0)
```

```
$ bin/conv-xxx-context ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/fetch.go

```go
// Package bad fetches pages and has retrofitted ctx badly.
package bad

import (
	"context"
	"net/http"
)

// GetContext fetches url and returns the status code.
func GetContext(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

// Get fetches url and returns the status code.
//
// Flagged: ctx-retrofit ("mark the old one deprecated" and "keep the
// old function working by calling the new one with
// context.Background()"), catalog row c-ctx-retrofit (convention
// v-xxx-context). It is not deprecated and keeps its own copy of the
// body, which drifts from the new form.
func Get(url string) (int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

// Client fetches pages from one host.
type Client struct{ Host string }

// HeadContext checks that path exists on the host.
func (c Client) HeadContext(ctx context.Context, path string) error {
	_, err := GetContext(ctx, c.Host+path)
	return err
}

// Head checks that path exists on the host.
//
// Deprecated: Use HeadContext.
func (c Client) Head(path string) error {
	// Flagged: ctx-retrofit, catalog row c-ctx-retrofit. context.TODO is
	// not context.Background, and the retrofit says which.
	return c.HeadContext(context.TODO(), path)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/fetch.go

```go
// Package good fetches pages and keeps its pre-ctx form as a shim.
package good

import (
	"context"
	"net/http"
)

// GetContext fetches url and returns the status code.
func GetContext(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

// Get fetches url and returns the status code.
//
// Deprecated: Use GetContext, which a caller can cancel.
func Get(url string) (int, error) {
	return GetContext(context.Background(), url)
}

// Client fetches pages from one host.
type Client struct{ Host string }

// HeadContext checks that path exists on the host.
func (c Client) HeadContext(ctx context.Context, path string) error {
	_, err := GetContext(ctx, c.Host+path)
	return err
}

// Head checks that path exists on the host.
//
// Deprecated: Use HeadContext.
func (c Client) Head(path string) error {
	return c.HeadContext(context.Background(), path)
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-xxx-context/analyzer`.

## Known false positives and negatives

- False positive: an unrelated pair that happens to share the names
  (`Watch` and a `WatchContext` that watches a context) is reported.
  Rename one, or `//nolint:ctxretrofit // <why>`.
- False negative: the arguments after `context.Background()` are not
  checked; `Fetch(url)` calling `FetchContext(context.Background(),
  "other")` passes.
- False negative: a retrofit under another name (`FetchCtx`,
  `FetchWithContext`) is not paired. The convention's name is what
  makes the pair findable.
- False negative: the second case of ctx-retrofit, every caller yours
  (add the new form, move every caller, remove the old), and the skip
  for functions with no outside callers, are not checked. Whether to
  retrofit or change in place stays judgment, as the catalog row says.
- A method pairs only with a method of the same receiver base type,
  so `Server.Do` and `Client.DoContext` are not a pair.

## Tried / didn't work

- The first version looped over a map of functions, so the reports
  came out in map order (`Head` before `Get` in the first run on
  `bad/`). It now sorts them by source position.
- `Deprecated:` inside a paragraph (`// Load loads. Deprecated: Use
  LoadContext.`) is not recognised by go doc or gopls as a
  deprecation, so the analyzer does not accept it either; the testdata
  pins that case.
- The analyzer's `Name` is `ctxretrofit`, also the `//nolint` id.
