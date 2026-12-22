# revive

Kind: lint
Status: works
Summary: deep-exit, dot-imports, context-as-argument, context-keys-type, exported

Five revive rules: deep-exit, dot-imports, context-as-argument,
context-keys-type and exported (doc comments and stutter) (catalog build
order 7, rows a-deep-exit, a-dot-import, a-ctx-first, a-ctx-key-type,
a-doc-exported, a-stutter in `guards/go/catalog.md`).

## Rules it enforces

| bad/ file | revive rule | Rule (path, heading, id) |
|---|---|---|
| `deep_exit.go` | deep-exit | `languages/go.md`, "Packages and layout", **layout-cmd**; "Unit tests and coordinators", **fail-loud** |
| `dot_imports_test.go` | dot-imports | `languages/go.md`, "Go style", **no-dot-import** |
| `context_as_argument.go` | context-as-argument | `languages/go.md`, "Context", **ctx-per-call** |
| `context_keys_type.go` | context-keys-type | `languages/go.md`, "Context", **ctx-scope** |
| `exported_doc.go` | exported | `languages/go.md`, "Unit tests and coordinators", **doc-comments**; `strategies/say-it-once.md` **leave-documented-names** |
| `exported_stutter.go` | exported (stutter) | `languages/go.md`, "Packages and layout", **pkg-naming**; `strategies/domain-first-packaging.md` **exports-extend-package-name** |

## Protocol handoff

- **Rule ids:**
  - a-deep-exit: `languages/go.md` layout-cmd § Pattern mappings >
    Packages and layout; fail-loud § Pattern mappings > Unit tests and
    coordinators.
  - a-dot-import: `languages/go.md` no-dot-import § Go style.
  - a-ctx-first: `languages/go.md` ctx-per-call § Pattern mappings >
    Context.
  - a-ctx-key-type: `languages/go.md` ctx-scope § Pattern mappings >
    Context.
  - a-doc-exported: `languages/go.md` doc-comments § Pattern mappings >
    Unit tests and coordinators; `strategies/say-it-once.md`
    leave-documented-names § Say It Once.
  - a-stutter: `languages/go.md` pkg-naming § Pattern mappings >
    Packages and layout; `strategies/domain-first-packaging.md`
    exports-extend-package-name § Domain-First Packaging.
- **Guard covers:**
  - a-deep-exit: `os.Exit` and `log.Fatal` outside `main`, `init` and
    `TestMain`.
  - a-dot-import: every `import .`, test files included.
  - a-ctx-first: a ctx that is not the first parameter, after a
    `*testing.T`, `*testing.B` or `testing.TB`.
  - a-ctx-key-type: a built-in type used as a ctx key.
  - a-doc-exported: an exported name with no doc comment, except a
    method of a `*Builder` type in `internal/testsetup/a/`, which go.md builders-a
    says has none.
  - a-stutter: an export that repeats its package name.
- **Protocol keeps:**
  - a-deep-exit: nothing.
  - a-dot-import: nothing.
  - a-ctx-first: nothing.
  - a-ctx-key-type: nothing; the unexported-key half is
    b-ctx-key-unexported.
  - a-doc-exported: nothing for presence; what the doc says is
    c-doc-content.
  - a-stutter: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-deep-exit](../catalog.md#a-installable-today), [a-dot-import](../catalog.md#a-installable-today), [a-ctx-first](../catalog.md#a-installable-today), [a-ctx-key-type](../catalog.md#a-installable-today), [a-doc-exported](../catalog.md#a-installable-today), [a-stutter](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/context_as_argument.go:9:23: context-as-argument: context.Context should be the first parameter of a function (revive)
func Fetch(id string, ctx context.Context) error {
                      ^
bad/context_keys_type.go:10:9: context-keys-type: should not use basic type string as key in context.WithValue (revive)
	return context.WithValue(ctx, "user", user)
	       ^
bad/deep_exit.go:15:3: deep-exit: calls to log.Fatal only in main() or init() functions (revive)
		log.Fatal(err)
		^
bad/dot_imports_test.go:7:2: dot-imports: should not use dot imports (revive)
	. "strings"
	^
bad/exported_doc.go:7:1: exported: exported function Undocumented should have comment or be unexported (revive)
func Undocumented() {}
^
bad/exported_stutter.go:8:6: exported: type name will be used as bad.BadMessage by other packages, and that stutters; consider calling this Message (revive)
type BadMessage struct{}
     ^
6 issues:
* revive: 6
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

### bad/context_as_argument.go

```go
// Rule: revive context-as-argument. Catalog a-ctx-first (go.md
// ctx-per-call:229): ctx is the first parameter.

package bad

import "context"

// Fetch takes ctx second.
func Fetch(id string, ctx context.Context) error {
	return ctx.Err()
}
```

### bad/context_keys_type.go

```go
// Rule: revive context-keys-type. Catalog a-ctx-key-type (go.md
// ctx-scope:246): a ctx value's key is not a built-in type.

package bad

import "context"

// WithUser keys the value with a plain string.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, "user", user)
}
```

### bad/deep_exit.go

```go
// Rule: revive deep-exit. Catalog a-deep-exit (go.md layout-cmd:162,
// fail-loud:853): only main ends the program.

package bad

import (
	"log"
	"os"
)

// MustOpen ends the program from library code.
func MustOpen(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	return f
}
```

### bad/doc.go

```go
// Package bad holds code each revive rule flags, one file per rule.
package bad
```

### bad/dot_imports_test.go

```go
// Rule: revive dot-imports. Catalog a-dot-import (go.md
// no-dot-import:1387): no import ., test files included.

package bad_test

import (
	. "strings"
	"testing"
)

func TestUpper(t *testing.T) {
	t.Parallel()
	if ToUpper("a") != "A" {
		t.Fatal("not upper-cased")
	}
}
```

### bad/exported_doc.go

```go
// Rule: revive exported (doc comment). Catalog a-doc-exported (go.md
// doc-comments:919; S: say-it-once.md leave-documented-names): every
// exported name has a doc comment.

package bad

func Undocumented() {}
```

### bad/exported_stutter.go

```go
// Rule: revive exported (stutter). Catalog a-stutter (go.md
// pkg-naming:143; S: domain-first-packaging.md
// exports-extend-package-name): bad.Message, not bad.BadMessage.

package bad

// BadMessage repeats the package name.
type BadMessage struct{}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/context_as_argument.go

```go
// Rule: revive context-as-argument. Catalog a-ctx-first.

package good

import "context"

// Fetch takes ctx first.
func Fetch(ctx context.Context, _ string) error {
	return ctx.Err()
}
```

### good/context_helper_test.go

```go
// Rule: revive context-as-argument with allow-types-before. Catalog
// a-ctx-first: a test helper takes t first, then ctx.

package good_test

import (
	"context"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/revive/good"
)

func fetch(t *testing.T, ctx context.Context, id string) {
	t.Helper()
	if err := good.Fetch(ctx, id); err != nil {
		t.Fatalf("fetch %s: %v", id, err)
	}
}

func TestFetch(t *testing.T) {
	t.Parallel()
	fetch(t, t.Context(), "a")
}
```

### good/context_keys_type.go

```go
// Rule: revive context-keys-type. Catalog a-ctx-key-type.

package good

import "context"

type userKey struct{}

// WithUser keys the value with an unexported type.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}
```

### good/deep_exit.go

```go
// Rule: revive deep-exit. Catalog a-deep-exit.

package good

import (
	"fmt"
	"os"
)

// Open returns the failure for main to handle.
func Open(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return f, nil
}
```

### good/doc.go

```go
// Package good holds the compliant versions of the code in bad.
package good
```

### good/dot_imports_test.go

```go
// Rule: revive dot-imports. Catalog a-dot-import.

package good_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpper(t *testing.T) {
	t.Parallel()
	require.Equal(t, "A", strings.ToUpper("a"), "expected the letter upper-cased")
}
```

### good/exported.go

```go
// Rule: revive exported (doc comment and stutter). Catalog
// a-doc-exported, a-stutter.

package good

// Documented has a doc comment.
func Documented() {}

// Message extends the package name instead of repeating it.
type Message struct{}
```
<!-- /generated:code-good -->

## Tried / didn't work

- context-as-argument with no arguments reports a test helper
  `func seed(t *testing.T, ctx context.Context)`: "context.Context
  should be the first parameter of a function". The config therefore sets
  `allow-types-before: "*testing.T,*testing.B,testing.TB"`;
  `good/context_helper_test.go` shows the accepted form. This is an
  addition to the catalog row.
- deep-exit allows `os.Exit` in `TestMain`, but reports it in any other
  function, test files included (a helper in `_test.go` calling
  `os.Exit(2)` was reported).
- revive `flag-parameter` (catalog a-mode-flags, not enabled here) was
  tried against the go.md **func-options** form
  `func WithFailFast(enable bool) Option { return func(c *Config) { c.failFast = enable } }`:
  it is *not* reported, because the bool is assigned, not branched on.
  It only reported `func Mode(verbose bool)` whose body does
  `if verbose`. The catalog's worry that options need nolint did not
  show for this form.
- Each example file has a blank line between its header comment and
  `package`, and `doc.go` holds the package comment; otherwise the header
  comment becomes the package comment and revive's package-comments
  check fires (it is not enabled here, but is in revive's defaults).
- staticcheck's ST1001 and SA1029 cover dot-imports and string ctx keys
  as well (catalog rows a-dot-import, a-ctx-key-type); revive alone was
  run here.
