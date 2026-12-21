# ctx-keys: unexported ctx key types, context.Background only at the roots

Kind: analyzer + lint
Status: works
Summary: ctx key types are unexported; no `context.Background()` outside main, init and TestMain

Catalog build-order entry 25 (`guards/go/catalog.md`, list b,
b-ctx-key-unexported and b-ctx-background, "add `contextcheck`"): one
go/analysis analyzer run through `singlechecker`, plus golangci-lint's
`contextcheck` for the half of ctx-sources it already covers.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-ctx-key-unexported | the key passed to `context.WithValue` has an unexported type declared in the calling package | `languages/go.md` ctx-scope, under "Context" |
| b-ctx-background | `context.Background()` only in `main` of package main, `init`, `TestMain`, and a function whose doc has a `Deprecated:` paragraph (the old form kept by an `XxxContext` retrofit) | `languages/go.md` ctx-sources and ctx-retrofit, under "Context" |
| contextcheck | a function that has a ctx does not pass a fresh one on | same, ctx-sources ("takes ctx from its caller") |

Files:

- `ctxkeys/ctxkeys.go`: the analyzer; calls are resolved through
  `types.Info`, so an aliased `context` import is seen too.
- `cmd/ctxkeys/main.go`, `check.sh`: run it with `go run`.
- `.golangci.yml`: v2, only `contextcheck` enabled.
- `bad/auth`: an exported key type, and a key type from `bad/keys`.
- `bad/store`: `context.Background()` in a function with a ctx, and in
  a package-level var a ctx-less function uses.
- `good/`: an unexported `principalKey` with `WithPrincipal` and
  `Principal`; `LoadContext` plus a deprecated `Load` shim; `main` and
  `TestMain` starting from `context.Background()`.

## Protocol handoff

- **Rule ids:**
  - b-ctx-key-unexported: `languages/go.md` ctx-scope § Pattern
    mappings > Context.
  - b-ctx-background: `languages/go.md` ctx-sources and ctx-retrofit §
    Pattern mappings > Context.
- **Guard covers:**
  - b-ctx-key-unexported: a `context.WithValue` key whose type is
    exported or declared in another package.
  - b-ctx-background: `context.Background()` anywhere but `main` of
    package main, `init`, `TestMain` and a function with a `Deprecated:`
    paragraph; with `contextcheck`, a function that has a ctx and passes
    a fresh one on, followed through calls.
- **Protocol keeps:**
  - b-ctx-key-unexported: keys of a basic type (left to staticcheck
    SA1029, a-ctx-key-type), of an unnamed struct type, or held in an
    `any`; callers that type-assert `ctx.Value` themselves instead of
    using the exported getter, and whether that getter exists.
  - b-ctx-background: whether a `Deprecated:` function is really an
    `XxxContext` shim; an entry point or goroutine root that is handed
    no ctx (a CLI library's entry, a server's `Serve` loop), raised in
    review and taken by nolint.

<!-- generated:run -->
## Run

Catalog rows: [b-ctx-key-unexported](../catalog.md#b-implementable-ourselves), [b-ctx-background](../catalog.md#b-implementable-ourselves)

```sh
$ sh check.sh ./bad/...
$ sh check.sh ./bad/...
$ sh check.sh ./good/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh ./bad/...
./bad/auth/auth.go:16:32: b-ctx-key-unexported: ctx key type PrincipalKey is exported; use an unexported key type (go.md ctx-scope)
./bad/auth/auth.go:22:32: b-ctx-key-unexported: ctx key type keys.Principal is declared in another package; declare an unexported key type beside the setter and getter (go.md ctx-scope)
./bad/store/store.go:11:15: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
./bad/store/store.go:15:38: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
exit status 3
(exit status 1)
```

```
$ sh check.sh ./bad/...
./bad/auth/auth.go:16:32: b-ctx-key-unexported: ctx key type PrincipalKey is exported; use an unexported key type (go.md ctx-scope)
./bad/auth/auth.go:22:32: b-ctx-key-unexported: ctx key type keys.Principal is declared in another package; declare an unexported key type beside the setter and getter (go.md ctx-scope)
./bad/store/store.go:11:15: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
./bad/store/store.go:15:38: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
exit status 3
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/store/store.go:17:14: Non-inherited new context, use function like `context.WithXXX` instead (contextcheck)
	return fetch(ctx2, id)
	            ^
1 issues:
* contextcheck: 1
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh ./good/...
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

### bad/auth/auth.go

```go
// Package auth puts the principal in ctx with keys the analyzer flags.
package auth

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/bad/keys"
)

// PrincipalKey is an exported key type: b-ctx-key-unexported
// (guards/go/catalog.md; languages/go.md ctx-scope).
type PrincipalKey struct{}

// WithPrincipal stores the principal under an exported key type.
func WithPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, PrincipalKey{}, user)
}

// WithSharedPrincipal stores it under a key type from another package:
// b-ctx-key-unexported.
func WithSharedPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, keys.Principal{}, user)
}
```

### bad/keys/keys.go

```go
// Package keys holds ctx key types shared across packages, which
// b-ctx-key-unexported flags where they are used
// (guards/go/catalog.md; languages/go.md ctx-scope).
package keys

// Principal is a shared ctx key type.
type Principal struct{}
```

### bad/store/store.go

```go
// Package store makes its own ctx where it should take the caller's:
// b-ctx-background (guards/go/catalog.md; languages/go.md
// ctx-sources).
package store

import (
	"context"
	"time"
)

var rootCtx = context.Background()

// Load starts from context.Background() although it has a ctx to hand.
func Load(ctx context.Context, id string) (string, error) {
	ctx2, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return fetch(ctx2, id)
}

// Save has no ctx parameter and makes one up.
func Save(id string) error {
	_, err := fetch(rootCtx, id)
	return err
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/auth/auth.go

```go
// Package auth puts the principal in ctx under an unexported key type,
// with exported functions to set and get it (languages/go.md ctx-scope).
package auth

import "context"

type principalKey struct{}

// WithPrincipal returns a ctx that carries user as the principal.
func WithPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, principalKey{}, user)
}

// Principal returns the principal ctx carries, and whether it has one.
func Principal(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(principalKey{}).(string)
	return user, ok
}
```

### good/cmd/api/main.go

```go
// Command api starts from context.Background() in main, which
// ctx-sources allows.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/auth"
	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/store"
)

func main() {
	ctx := auth.WithPrincipal(context.Background(), "ada")
	user, _ := auth.Principal(ctx)
	name, err := store.LoadContext(ctx, user)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := fmt.Fprintln(os.Stdout, name); err != nil {
		os.Exit(1)
	}
}
```

### good/store/store.go

```go
// Package store takes ctx from its caller, and keeps a deprecated shim
// for callers that do not pass one yet (languages/go.md ctx-sources,
// ctx-retrofit).
package store

import (
	"context"
	"time"
)

// LoadContext loads id, giving up after a second or when ctx ends.
func LoadContext(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return fetch(ctx, id)
}

// Load loads id.
//
// Deprecated: use LoadContext, which takes the caller's ctx.
func Load(id string) (string, error) {
	return LoadContext(context.Background(), id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
```

### good/store/store_test.go

```go
package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/store"
)

// TestMain may start from context.Background() (ctx-sources).
func TestMain(m *testing.M) {
	if _, err := store.LoadContext(context.Background(), "warm-up"); err != nil {
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestLoadContext_ReturnsID(t *testing.T) {
	got, err := store.LoadContext(t.Context(), "a1")

	require.NoError(t, err)
	require.Equal(t, "a1", got)
}
```
<!-- /generated:code-good -->

## False positives and negatives

- Overlap, seen above: contextcheck reports `Load` (it has a ctx and
  passes a new one on) at the `fetch` call; it does not report `Save`,
  which has no ctx parameter and uses a package-level
  `context.Background()`. The analyzer reports both `Background` calls
  at the call site. Keep both: contextcheck is documented to follow a
  fresh ctx through calls into other functions (not run here), which
  the analyzer does not.
- False positive: a CLI library's entry point that is not `main` but
  has no ctx handed to it, and a goroutine root such as a server's
  `Serve` loop. ctx-sources raises them in review rather than
  forbidding them; they take a nolint once the analyzer runs as a
  golangci-lint plugin (`singlechecker` has no nolint).
- False positive: a test function calling `context.Background()` is
  flagged; ctx-sources wants `t.Context()` there, and a-test-ctx
  (usetesting, not run here) targets the same call, so a project running
  both sees it twice.
- False negative, b-ctx-background: the `Deprecated:` test trusts the
  doc comment; any function so marked may call `Background`, whether
  or not it is an `XxxContext` shim. `context.TODO()` is not checked
  here (a-ctx-todo, forbidigo).
- False negative, b-ctx-key-unexported: a key built from a basic type
  (`"user"`, `int(1)`) is skipped and left to staticcheck SA1029; an
  unnamed struct type (`struct{}{}`) is skipped too. A key held in an
  `any` variable is checked by its static type `any` and skipped.
- Not checked: callers type-asserting `ctx.Value` themselves (the other
  half of ctx-scope's sentence) and an exported getter's existence.

## Tried / didn't work

- No approach failed. As with the other analyzers, loading it as a
  golangci-lint module plugin was not tried; `singlechecker` shows the
  reports without building a custom golangci-lint.
