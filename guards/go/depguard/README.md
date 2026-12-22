# depguard block

Kind: lint
Status: works
Summary: no go-cmp in production, no cmpopts in tests, the new stdlib, black-box tests import no production code

Catalog build order 19 (`a-depguard pack`) in `guards/go/catalog.md`
on branch `guards/catalog`. Result: **works**. Six
depguard rules: four cover the three catalog rows and two keep the test
helpers apart. Black-box tests are taken to live in an `internal/test/`
directory (here `bad/internal/test/` and `good/internal/test/`), their
helpers in `internal/testsetup` and the builders in
`internal/testsetup/a`.

## What it enforces

| depguard rule | Catalog row | Source (`languages/go.md` unless named) |
|---|---|---|
| `no-gocmp-in-production` | a-no-gocmp-prod | test-protobuf (`## Tooling`), err-equate-errors (`## Go pitfalls`) |
| `no-cmpopts-in-tests` | a-no-gocmp-prod | same: tests use go-cmp only for protobuf |
| `new-stdlib` | a-new-stdlib | new-stdlib (`## Tooling`), old-forms (`### Old forms`); `strategies/recorded-old-forms.md` old-form-follows-record |
| `black-box-no-production-import` | a-bb-no-prod-import | bb-package (`### Black-box tests`); `strategies/testing__black-box-integration.md` enter-through-public-interface |
| `production-no-testsetup` | a-bb-no-prod-import | pkg-internal, builders-a |
| `testsetup-no-production-import` | a-bb-no-prod-import | bb-package, builders-a |

The last two sit beside the black-box rule, since Go lets any package of
the module import `internal/`. `production-no-testsetup`: production code
imports neither `internal/testsetup` nor anything below it; test files,
`internal/test`, `internal/testsetup` and a published `<pkg>test`
package's own files may. `testsetup-no-production-import`:
`internal/testsetup`, its `a/` excepted, imports no package of the module
outside `internal/testsetup`, and not `internal/testsetup/a`, so a
black-box test reaches no production package through it. The file globs
start with `${base-path}`, which `run.relative-path-mode: gomod` makes
the module root. `check` runs inside the module it checks: at a `go.work`
root without a `go.mod` it matches the globs below any directory and
leaves the module's path out, so only the rules that name no module path
apply. `check ../svc/...` from a sibling module is accepted, but the
rules for the test layout (`black-box-no-production-import`,
`production-no-testsetup`, `testsetup-no-production-import` and
`bb-real-infra`) do not cover `svc` there, and no warning says so. The
rules on go-cmp and the stdlib still apply.

`production-no-testsetup` takes any directory matching `?*test` for a
published `<pkg>test` package, so an `internal/latest` importing
`internal/testsetup` is not reported: a glob cannot tell the two apart.

One file per rule in `bad/` and `good/`, named after the rule; each
file's first comment names it and the catalog row. `validate.go` is
shared production code. In `good/`:

- `billing/` stays on `encoding/json` v1 as a recorded old form; the
  `new-stdlib` rule leaves `**/billing/**` out by path. In a project
  that path list comes from `.bjornstack/conventions.md`
  (b-old-forms-sync would generate it).
- `internal/test/order_test.go` runs the real binary (`cmd/order`) and imports
  only `internal/testsetup`, the black-box tests' helpers. `go test ./good/...` passes.

## Protocol handoff

- **Rule ids:**
  - a-no-gocmp-prod: `languages/go.md` test-protobuf § Tooling;
    err-equate-errors § Go pitfalls.
  - a-new-stdlib: `languages/go.md` new-stdlib § Tooling; old-forms §
    Pattern mappings > Old forms; `strategies/recorded-old-forms.md`
    old-form-follows-record § Recorded Old Forms.
  - a-bb-no-prod-import: `languages/go.md` bb-package § Pattern
    mappings > Black-box tests;
    `strategies/testing__black-box-integration.md`
    enter-through-public-interface § Black Box Integration Testing.
- **Guard covers:**
  - a-no-gocmp-prod: any go-cmp import in production code, and cmpopts
    in tests.
  - a-new-stdlib: imports of `encoding/json` v1,
    `github.com/google/uuid` and `github.com/gofrs/uuid` outside the
    paths listed as recorded old forms.
  - a-bb-no-prod-import: an import of the module's own packages from
    any file under an `internal/test/` directory, other than
    `internal/testsetup`; an import of `internal/testsetup` from
    production code; and a production import from `internal/testsetup`.
- **Protocol keeps:**
  - a-no-gocmp-prod: whether a test's `cmp` use compares protobuf
    (b-proto-compare checks the `cmp.Diff` side).
  - a-new-stdlib: keeping the old-form path list in step with
    `.bjornstack/conventions.md` by hand (b-old-forms-sync is not
    built).
  - a-bb-no-prod-import: writing the module's entries; whether a module
    with no binary or API may import its packages from `internal/test/`
    (C9), the owner's to decide.

<!-- generated:run -->
## Run

Catalog rows: [a-no-gocmp-prod](../catalog.md#a-installable-today), [a-new-stdlib](../catalog.md#a-installable-today), [a-bb-no-prod-import](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./bad/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
depguard/bad/cmd/order/main.go:11:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup' is not allowed from list 'production-no-testsetup': only tests import the test helpers (go.md pkg-internal) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup"
	^
depguard/bad/cmpopts_in_tests_test.go:11:2: import 'github.com/google/go-cmp/cmp/cmpopts' is not allowed from list 'no-cmpopts-in-tests': compare with require.Equal; errors with require.ErrorIs (go.md test-protobuf, err-equate-errors) (depguard)
	"github.com/google/go-cmp/cmp/cmpopts"
	^
depguard/bad/gocmp_in_production.go:7:8: import 'github.com/google/go-cmp/cmp' is not allowed from list 'no-gocmp-in-production': production code compares with == or its own Equal (go.md test-protobuf, err-equate-errors) (depguard)
import "github.com/google/go-cmp/cmp"
       ^
depguard/bad/internal/test/order_test.go:9:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
	^
depguard/bad/internal/testsetup/order.go:8:8: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'testsetup-no-production-import': internal/testsetup imports no production package; put what needs one in internal/testsetup/a (go.md builders-a) (depguard)
import "github.com/gaqzi/bjornstack/guards/go/depguard/bad"
       ^
depguard/bad/new_stdlib.go:7:2: import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
	"encoding/json"
	^
depguard/bad/new_stdlib.go:9:2: import 'github.com/gofrs/uuid/v5' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	gofrs "github.com/gofrs/uuid/v5"
	^
depguard/bad/new_stdlib.go:10:2: import 'github.com/google/uuid' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	"github.com/google/uuid"
	^
8 issues:
* depguard: 8
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
depguard/bad/cmd/order/main.go:11:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup' is not allowed from list 'production-no-testsetup': only tests import the test helpers (go.md pkg-internal) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup"
	^
depguard/bad/cmpopts_in_tests_test.go:11:2: import 'github.com/google/go-cmp/cmp/cmpopts' is not allowed from list 'no-cmpopts-in-tests': compare with require.Equal; errors with require.ErrorIs (go.md test-protobuf, err-equate-errors) (depguard)
	"github.com/google/go-cmp/cmp/cmpopts"
	^
depguard/bad/gocmp_in_production.go:7:8: import 'github.com/google/go-cmp/cmp' is not allowed from list 'no-gocmp-in-production': production code compares with == or its own Equal (go.md test-protobuf, err-equate-errors) (depguard)
import "github.com/google/go-cmp/cmp"
       ^
depguard/bad/internal/test/order_test.go:9:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
	^
depguard/bad/internal/testsetup/order.go:8:8: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'testsetup-no-production-import': internal/testsetup imports no production package; put what needs one in internal/testsetup/a (go.md builders-a) (depguard)
import "github.com/gaqzi/bjornstack/guards/go/depguard/bad"
       ^
depguard/bad/new_stdlib.go:7:2: import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
	"encoding/json"
	^
depguard/bad/new_stdlib.go:9:2: import 'github.com/gofrs/uuid/v5' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	gofrs "github.com/gofrs/uuid/v5"
	^
depguard/bad/new_stdlib.go:10:2: import 'github.com/google/uuid' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	"github.com/google/uuid"
	^
8 issues:
* depguard: 8
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
depguard/bad/cmd/order/main.go:11:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup' is not allowed from list 'production-no-testsetup': only tests import the test helpers (go.md pkg-internal) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup"
	^
depguard/bad/cmpopts_in_tests_test.go:11:2: import 'github.com/google/go-cmp/cmp/cmpopts' is not allowed from list 'no-cmpopts-in-tests': compare with require.Equal; errors with require.ErrorIs (go.md test-protobuf, err-equate-errors) (depguard)
	"github.com/google/go-cmp/cmp/cmpopts"
	^
depguard/bad/gocmp_in_production.go:7:8: import 'github.com/google/go-cmp/cmp' is not allowed from list 'no-gocmp-in-production': production code compares with == or its own Equal (go.md test-protobuf, err-equate-errors) (depguard)
import "github.com/google/go-cmp/cmp"
       ^
depguard/bad/internal/test/order_test.go:9:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
	^
depguard/bad/internal/testsetup/order.go:8:8: import 'github.com/gaqzi/bjornstack/guards/go/depguard/bad' is not allowed from list 'testsetup-no-production-import': internal/testsetup imports no production package; put what needs one in internal/testsetup/a (go.md builders-a) (depguard)
import "github.com/gaqzi/bjornstack/guards/go/depguard/bad"
       ^
depguard/bad/new_stdlib.go:7:2: import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
	"encoding/json"
	^
depguard/bad/new_stdlib.go:9:2: import 'github.com/gofrs/uuid/v5' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	gofrs "github.com/gofrs/uuid/v5"
	^
depguard/bad/new_stdlib.go:10:2: import 'github.com/google/uuid' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	"github.com/google/uuid"
	^
8 issues:
* depguard: 8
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

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/depguard/good
?   	github.com/gaqzi/bjornstack/guards/go/depguard/good/billing	[no test files]
?   	github.com/gaqzi/bjornstack/guards/go/depguard/good/cmd/order	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/test
?   	github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/testsetup	[no test files]
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cmd/order/main.go

```go
// Breaks pkg-internal: production code imports a test helper (depguard rule production-no-testsetup).
// Source go.md pkg-internal.

// Command order validates an order of the helper's items.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, testsetup.Order().Items); err != nil {
		os.Exit(1)
	}
}
```

### bad/cmpopts_in_tests_test.go

```go
// Breaks a-no-gocmp-prod: a test compares errors with cmpopts (depguard rule no-cmpopts-in-tests).
// Catalog row a-no-gocmp-prod (guards/go/catalog.md), source go.md test-protobuf, err-equate-errors.

package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestValidate(t *testing.T) {
	err := bad.Validate(bad.Order{})

	if diff := cmp.Diff(bad.ErrNoItems, err, cmpopts.EquateErrors()); diff != "" {
		t.Fatalf("expected no items (-want +got):\n%s", diff)
	}
}
```

### bad/gocmp_in_production.go

```go
// Breaks a-no-gocmp-prod: production code imports go-cmp (depguard rule no-gocmp-in-production).
// Catalog row a-no-gocmp-prod (guards/go/catalog.md), source go.md test-protobuf, err-equate-errors.

// Package bad breaks each depguard rule once.
package bad

import "github.com/google/go-cmp/cmp"

// Order is one customer order.
type Order struct {
	ID    string
	Items []string
}

// Changed reports whether an order differs from its last saved form.
func Changed(saved, current Order) bool {
	return !cmp.Equal(saved, current)
}
```

### bad/internal/test/order_test.go

```go
// Breaks a-bb-no-prod-import: a black-box test imports the production package (depguard rule black-box-no-production-import).
// Catalog row a-bb-no-prod-import (guards/go/catalog.md), source go.md bb-package.

package test_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/bad"
)

func TestOrder(t *testing.T) {
	t.Parallel()

	err := bad.Validate(bad.Order{ID: "o-1", Items: []string{"tea"}})

	if err != nil {
		t.Fatalf("expected a valid order, got %v", err)
	}
}
```

### bad/internal/testsetup/order.go

```go
// Breaks builders-a: a test helper outside a/ imports a production package (depguard rule testsetup-no-production-import).
// Source go.md builders-a.

// Package testsetup builds the inputs black-box tests send to the
// system.
package testsetup

import "github.com/gaqzi/bjornstack/guards/go/depguard/bad"

// Order is an order of one tea.
func Order() bad.Order { return bad.Order{ID: "o-1", Items: []string{"tea"}} }
```

### bad/new_stdlib.go

```go
// Breaks a-new-stdlib: new code on encoding/json v1, google/uuid, gofrs/uuid (depguard rule new-stdlib).
// Catalog row a-new-stdlib (guards/go/catalog.md), source go.md new-stdlib, old-forms.

package bad

import (
	"encoding/json"

	gofrs "github.com/gofrs/uuid/v5"
	"github.com/google/uuid"
)

// NewOrder starts an order with a fresh id.
func NewOrder() Order {
	return Order{ID: uuid.NewString()}
}

// NewOrderID is the same through gofrs/uuid.
func NewOrderID() string {
	return gofrs.Must(gofrs.NewV7()).String()
}

// Encode writes an order as JSON.
func Encode(o Order) ([]byte, error) {
	return json.Marshal(o)
}
```

### bad/validate.go

```go
package bad

import (
	"errors"
	"fmt"
)

// ErrNoItems is returned for an order with no items.
var ErrNoItems = errors.New("no items")

// Validate checks that an order can be placed.
func Validate(o Order) error {
	if len(o.Items) == 0 {
		return fmt.Errorf("validate order %q: %w", o.ID, ErrNoItems)
	}
	return nil
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/billing/billing.go

```go
// Package billing is a recorded old form: .bjornstack/conventions.md
// would record that it stays on encoding/json (v1), so the new-stdlib
// rule leaves paths under billing/ out (scope check for a-new-stdlib,
// go.md old-forms).
package billing

import "encoding/json"

// Invoice is what the billing service sends.
type Invoice struct {
	OrderID string `json:"order_id"`
	Cents   int    `json:"cents"`
}

// Encode writes an invoice as JSON.
func Encode(i Invoice) ([]byte, error) {
	return json.Marshal(i)
}
```

### good/cmd/order/main.go

```go
// Command order validates an order of the items given as arguments.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good"
)

func main() {
	o := good.NewOrder()
	o.Items = os.Args[1:]
	if err := good.Validate(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := fmt.Fprintf(os.Stdout, "valid order with %d items\n", len(o.Items)); err != nil {
		os.Exit(1)
	}
}
```

### good/cmpopts_in_tests_test.go

```go
// Passes a-no-gocmp-prod: the test compares with require (depguard rule no-cmpopts-in-tests).
// Catalog row a-no-gocmp-prod (guards/go/catalog.md), source go.md test-protobuf, err-equate-errors.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good"
	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	err := good.Validate(good.Order{})

	require.ErrorIs(t, err, good.ErrNoItems, "expected no items")
}
```

### good/gocmp_in_production.go

```go
// Passes a-no-gocmp-prod: production code compares with the stdlib (depguard rule no-gocmp-in-production).
// Catalog row a-no-gocmp-prod (guards/go/catalog.md), source go.md test-protobuf, err-equate-errors.

// Package good is the compliant form of each bad/ file.
package good

import "slices"

// Order is one customer order.
type Order struct {
	ID    string   `json:"id"`
	Items []string `json:"items"`
}

// Changed reports whether an order differs from its last saved form.
func Changed(saved, current Order) bool {
	return saved.ID != current.ID || !slices.Equal(saved.Items, current.Items)
}
```

### good/internal/test/order_test.go

```go
// Black-box tests for the order command: they run the real binary and
// import only the test tree's own helpers (internal/testsetup), never the
// production package. Passes a-bb-no-prod-import (depguard rule
// black-box-no-production-import), catalog row a-bb-no-prod-import,
// source go.md bb-package. Rules are unit-tested next to the code.

package test_test

import (
	"os/exec"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/testsetup"
	"github.com/stretchr/testify/require"
)

func TestOrder(t *testing.T) {
	t.Parallel()

	cmd := exec.CommandContext(t.Context(), "go", append([]string{"run", "../../cmd/order"}, testsetup.Order().WithItems("tea", "coffee").Args()...)...)
	out, err := cmd.Output()

	require.NoError(t, err, "expected the order command to succeed")
	require.Equal(t, "valid order with 2 items\n", string(out), "expected the order to be valid")
}
```

### good/internal/testsetup/order.go

```go
// Package testsetup builds the inputs black-box tests send to the
// system.
package testsetup

// OrderBuilder builds the arguments of an order command.
type OrderBuilder struct{ items []string }

// Order is an order of one tea.
func Order() *OrderBuilder { return &OrderBuilder{items: []string{"tea"}} }

// WithItems sets the items of the order.
func (b *OrderBuilder) WithItems(items ...string) *OrderBuilder {
	b.items = items
	return b
}

// Args returns the arguments of the order command.
func (b *OrderBuilder) Args() []string { return b.items }
```

### good/new_stdlib.go

```go
// Passes a-new-stdlib: new code on encoding/json/v2 and the stdlib uuid (depguard rule new-stdlib).
// Catalog row a-new-stdlib (guards/go/catalog.md), source go.md new-stdlib, old-forms.

package good

import (
	"encoding/json/v2"
	"uuid"
)

// NewOrder starts an order with a fresh id.
func NewOrder() Order {
	return Order{ID: uuid.New().String()}
}

// Encode writes an order as JSON.
func Encode(o Order) ([]byte, error) {
	return json.Marshal(o)
}
```

### good/validate.go

```go
package good

import (
	"errors"
	"fmt"
)

// ErrNoItems is returned for an order with no items.
var ErrNoItems = errors.New("no items")

// Validate checks that an order can be placed. An order with no items
// fails with ErrNoItems.
func Validate(o Order) error {
	if len(o.Items) == 0 {
		return fmt.Errorf("validate order %q: %w", o.ID, ErrNoItems)
	}
	return nil
}
```
<!-- /generated:code-good -->

## Tried / didn't work

- **`encoding/json` must be denied as `encoding/json$`.** A deny entry is
  a prefix, so plain `encoding/json` also forbids `encoding/json/v2`,
  the package the rule asks for. With the `$` and the `billing`
  exclusion both removed, `good/` gives:

  ```text
good/billing/billing.go:7:8: import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
import "encoding/json"
       ^
good/new_stdlib.go:7:2: import 'encoding/json/v2' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
	"encoding/json/v2"
	^
2 issues:
* depguard: 2
  ```

  (The first line also shows the `billing` exclusion doing its work.)
- **The black-box rule needs `list-mode: lax`.** In the default
  `original` mode a non-empty `allow` list means "only these", so the
  stdlib and testify are refused, and the helper package is refused too,
  as it matches both lists. Without `list-mode: lax`, `good/` gives:

  ```text
good/internal/test/order_test.go:10:2: import 'os/exec' is not allowed from list 'black-box-no-production-import' (depguard)
	"os/exec"
	^
good/internal/test/order_test.go:11:2: import 'testing' is not allowed from list 'black-box-no-production-import' (depguard)
	"testing"
	^
good/internal/test/order_test.go:13:2: import 'github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/testsetup' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/testsetup"
	^
good/internal/test/order_test.go:14:2: import 'github.com/stretchr/testify/require' is not allowed from list 'black-box-no-production-import' (depguard)
	"github.com/stretchr/testify/require"
	^
4 issues:
* depguard: 4
  ```

  `lax` allows anything not denied, and a denied import whose allow entry
  is longer (`.../good/internal/testsetup$` beats `github.com/gaqzi/bjornstack/guards/go/depguard`).
- **The file globs are anchored with `${base-path}`.** depguard matches a
  glob against the file's full path, so a relative `internal/test/**`
  matches nothing and `**/internal/test/**` also matches a directory above
  the checkout. `**/` does not match zero directories, so each tree is
  listed twice: `${base-path}/internal/test/**` and
  `${base-path}/**/internal/test/**`.
- **The allow list names the helper packages by module path.** Here it
  lists two (`bad/internal/testsetup$` and `good/internal/testsetup$`)
  because the example holds two trees; a project lists
  `<module>/internal/testsetup`, as `$` and `/` entries.
- The deny list holds the module path itself, so the black-box rule
  must be written per module; depguard has no "this module" variable.
- `$test` and `!$test` split test files from production files.
