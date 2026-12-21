# usetesting-containedctx

Kind: lint
Status: works
Summary: tests use `t.Context()`; no struct stores a `context.Context`

usetesting reports `context.Background()` and `context.TODO()` in tests,
where `t.Context()` belongs; containedctx reports a struct that stores a
`context.Context` (catalog build order 9, rows a-test-ctx and
a-ctx-not-stored in `guards/go/catalog.md`).

## Rules it enforces

- `languages/go.md`, heading "Unit tests and coordinators", rule
  **test-ctx**, and heading "Context", rule **ctx-sources**: tests take
  ctx from `t.Context()`, not `Background`/`TODO`.
- `languages/go.md`, heading "Context", rule **ctx-per-call**: ctx is
  the first parameter of each call and is never stored in a struct,
  except a value built inside one call to fit an interface that cannot
  take a ctx. `good/containedctx.go` shows that exception with
  `//nolint:containedctx // <why> (agreed <name>)`; nolintlint (as on
  `guards/nolint-reason`) is enabled so the escape hatch must name the
  linter and a reason. The adapter's nolint also needs an agreement:
  another person agrees to it, the project records it in
  `.bjornstack/conventions.md` as `- deviation: <name>` (here
  `ctx-adapter`), and the nolint's reason names it. The check in
  [conv-agreed-deviation](../conv-agreed-deviation/README.md) fails a
  nolint without one.

## Protocol handoff

- **Rule ids:**
  - a-test-ctx: `languages/go.md` test-ctx § Pattern mappings > Unit
    tests and coordinators; ctx-sources § Pattern mappings > Context.
  - a-ctx-not-stored: `languages/go.md` ctx-per-call § Pattern mappings
    > Context.
- **Guard covers:**
  - a-test-ctx: `context.Background()` and `context.TODO()` in a test
    function or a func literal inside one.
  - a-ctx-not-stored: every struct with a `context.Context` field.
- **Protocol keeps:**
  - a-test-ctx: a `_test.go` helper with no `t` in scope that returns
    `context.Background()`.
  - a-ctx-not-stored: whether a stored ctx is the one allowed per-call
    adapter, taken by a nolint that names a recorded agreement.

<!-- generated:run -->
## Run

Catalog rows: [a-test-ctx](../catalog.md#a-installable-today), [a-ctx-not-stored](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/containedctx.go:10:2: found a struct that contains a context.Context field (containedctx)
	ctx  context.Context
	^
bad/context_background_test.go:15:22: context.Background() could be replaced by t.Context() in TestFetchBackground (usetesting)
	if err := bad.Fetch(context.Background()); err != nil {
	                    ^
bad/context_todo_test.go:15:22: context.TODO() could be replaced by t.Context() in TestFetchTODO (usetesting)
	if err := bad.Fetch(context.TODO()); err != nil {
	                    ^
3 issues:
* containedctx: 1
* usetesting: 2
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/containedctx.go:10:2: found a struct that contains a context.Context field (containedctx)
	ctx  context.Context
	^
bad/context_background_test.go:15:22: context.Background() could be replaced by t.Context() in TestFetchBackground (usetesting)
	if err := bad.Fetch(context.Background()); err != nil {
	                    ^
bad/context_todo_test.go:15:22: context.TODO() could be replaced by t.Context() in TestFetchTODO (usetesting)
	if err := bad.Fetch(context.TODO()); err != nil {
	                    ^
3 issues:
* containedctx: 1
* usetesting: 2
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/containedctx.go

```go
// Rule: containedctx. Catalog a-ctx-not-stored (go.md ctx-per-call:229):
// ctx is never stored in a struct.

package bad

import "context"

// Client keeps a ctx that outlives the call that made it.
type Client struct {
	ctx  context.Context
	addr string
}

// Get uses the stored ctx instead of one passed per call.
func (c *Client) Get() error { return c.ctx.Err() }
```

### bad/context_background_test.go

```go
// Rule: usetesting context-background. Catalog a-test-ctx (go.md
// test-ctx:614, ctx-sources:266): tests take ctx from t.Context().

package bad_test

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/usetesting-containedctx/bad"
)

func TestFetchBackground(t *testing.T) {
	t.Parallel()
	if err := bad.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
}
```

### bad/context_todo_test.go

```go
// Rule: usetesting context-todo. Catalog a-test-ctx (go.md test-ctx:614,
// ctx-sources:266): tests take ctx from t.Context().

package bad_test

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/usetesting-containedctx/bad"
)

func TestFetchTODO(t *testing.T) {
	t.Parallel()
	if err := bad.Fetch(context.TODO()); err != nil {
		t.Fatal(err)
	}
}
```

### bad/doc.go

```go
// Package bad holds the examples for usetesting and containedctx.
package bad
```

### bad/fetch.go

```go
// Shared code under test for the usetesting examples.

package bad

import "context"

// Fetch fails when ctx is done.
func Fetch(ctx context.Context) error { return ctx.Err() }
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/.bjornstack/conventions.md

```md
# Conventions

Passes c-pbp-review (v-agreed-deviation): the deviation that
containedctx.go's nolint names is recorded here.

- deviation: ctx-adapter
  packages: .
  why: io.Reader takes no ctx, so the adapter holds it for one call
  trigger: a way to stop io.Copy on ctx that stores no ctx
  review-by: 2099-01-01
```

### good/containedctx.go

```go
// Rule: containedctx. Catalog a-ctx-not-stored (go.md ctx-per-call:229).

package good

import (
	"context"
	"io"
)

// Client takes ctx per call.
type Client struct {
	addr string
}

// Get uses the ctx of this call.
func (c *Client) Get(ctx context.Context) error { return ctx.Err() }

// ctxReader is the one allowed case: a value built inside one call to fit
// an io.Reader, which cannot take a ctx, and never outliving the call.
type ctxReader struct {
	ctx context.Context //nolint:containedctx // per-call adapter for io.Reader (agreed ctx-adapter)
	r   io.Reader
}

func (cr ctxReader) Read(p []byte) (int, error) {
	if err := cr.ctx.Err(); err != nil {
		return 0, err
	}
	return cr.r.Read(p)
}

// Copy stops copying when ctx is cancelled.
func Copy(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, ctxReader{ctx: ctx, r: src})
}
```

### good/context_test.go

```go
// Rule: usetesting context-background and context-todo. Catalog
// a-test-ctx (go.md test-ctx:614).

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/usetesting-containedctx/good"
)

func TestFetch(t *testing.T) {
	t.Parallel()
	err := good.Fetch(t.Context())

	require.NoError(t, err, "expected the fetch to succeed")
}
```

### good/doc.go

```go
// Package good holds the examples for usetesting and containedctx.
package good
```

### good/fetch.go

```go
// Shared code under test for the usetesting examples.

package good

import "context"

// Fetch fails when ctx is done.
func Fetch(ctx context.Context) error { return ctx.Err() }
```
<!-- /generated:code-good -->

## Tried / didn't work

- With usetesting enabled and no settings, golangci-lint 2.16.0 reports
  nothing on `bad/` ("0 issues."): `context-background` and
  `context-todo` are off by default, so the settings must be explicit,
  as the catalog row says.
- usetesting reported `context.Background()` inside a func literal in a
  test, but not in a `_test.go` helper with no `t` in scope, such as
  `func newCtx() context.Context { return context.Background() }`.
- usetesting's `os-chdir` and `os-setenv` options belong to the
  catalog's a-no-os-chdir row, which is part of the forbidigo pack built
  on another branch; they are not enabled here.
- containedctx has no settings; the per-call adapter exception takes a
  nolint comment each time, and each nolint an agreement.
