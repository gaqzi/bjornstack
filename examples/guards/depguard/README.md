# depguard block

Catalog build order 19 (`a-depguard pack`) in `docs/guards/go-catalog.md`
on branch `guards/catalog`. Result: **works**. Four depguard rules cover
the three catalog rows; black-box tests are taken to live in a `test/`
directory (bs-o3yj; here `bad/test/` and `good/test/`).

## What it enforces

| depguard rule | Catalog row | Source (`languages/go.md` unless named) |
|---|---|---|
| `no-gocmp-in-production` | a-no-gocmp-prod | test-protobuf (`## Tooling`), err-equate-errors (`## Go pitfalls`) |
| `no-cmpopts-in-tests` | a-no-gocmp-prod | same: tests use go-cmp only for protobuf |
| `new-stdlib` | a-new-stdlib | new-stdlib (`## Tooling`), old-forms (`### Old forms`); `strategies/recorded-old-forms.md` old-form-follows-record |
| `black-box-no-production-import` | a-bb-no-prod-import | bb-package (`### Black-box tests`); `strategies/testing__black-box-integration.md` enter-through-public-interface |

One file per rule in `bad/` and `good/`, named after the rule; each
file's first comment names it and the catalog row. `validate.go` is
shared production code. In `good/`:

- `billing/` stays on `encoding/json` v1 as a recorded old form; the
  `new-stdlib` rule leaves `**/billing/**` out by path. In a project
  that path list comes from `.bjornstack/conventions.md`
  (b-old-forms-sync would generate it).
- `test/order_test.go` runs the real binary (`cmd/order`) and imports
  only `test/a`, the test tree's builders. `go test ./good/...` passes.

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
    any file under a `test/` directory, other than the black-box
    helper package.
- **Protocol keeps:**
  - a-no-gocmp-prod: whether a test's `cmp` use compares protobuf
    (b-proto-compare checks the `cmp.Diff` side).
  - a-new-stdlib: keeping the old-form path list in step with
    `.bjornstack/conventions.md` by hand (b-old-forms-sync is not
    built).
  - a-bb-no-prod-import: writing the deny entry per module; nested
    `test` directories, which `**/test/**` also matches; whether
    `test/a` builders may import production types for black-box tests
    (C3) and whether a module with no binary or API may import its
    packages from `test/` (C9), both the owner's to decide.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

### Output on bad/ (exit 1)

```text
bad/cmpopts_in_tests_test.go:11:2: import 'github.com/google/go-cmp/cmp/cmpopts' is not allowed from list 'no-cmpopts-in-tests': compare with require.Equal; errors with require.ErrorIs (go.md test-protobuf, err-equate-errors) (depguard)
	"github.com/google/go-cmp/cmp/cmpopts"
	^
bad/gocmp_in_production.go:7:8: import 'github.com/google/go-cmp/cmp' is not allowed from list 'no-gocmp-in-production': production code compares with == or its own Equal (go.md test-protobuf, err-equate-errors) (depguard)
import "github.com/google/go-cmp/cmp"
       ^
bad/new_stdlib.go:7:2: import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib) (depguard)
	"encoding/json"
	^
bad/new_stdlib.go:9:2: import 'github.com/gofrs/uuid/v5' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	gofrs "github.com/gofrs/uuid/v5"
	^
bad/new_stdlib.go:10:2: import 'github.com/google/uuid' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib) (depguard)
	"github.com/google/uuid"
	^
bad/test/order_test.go:9:2: import 'example.com/guards/depguard/bad' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"example.com/guards/depguard/bad"
	^
6 issues:
* depguard: 6
```

### Output on good/ (exit 0)

```text
0 issues.
```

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
good/test/order_test.go:10:2: import 'os/exec' is not allowed from list 'black-box-no-production-import' (depguard)
	"os/exec"
	^
good/test/order_test.go:11:2: import 'testing' is not allowed from list 'black-box-no-production-import' (depguard)
	"testing"
	^
good/test/order_test.go:13:2: import 'example.com/guards/depguard/good/test/a' is not allowed from list 'black-box-no-production-import': drive the system through its binary or API (go.md bb-package) (depguard)
	"example.com/guards/depguard/good/test/a"
	^
good/test/order_test.go:14:2: import 'github.com/stretchr/testify/require' is not allowed from list 'black-box-no-production-import' (depguard)
	"github.com/stretchr/testify/require"
	^
4 issues:
* depguard: 4
  ```

  `lax` allows anything not denied, and a denied import whose allow entry
  is longer (`.../good/test` beats `example.com/guards/depguard`).
- **The file glob must be `**/test/**`.** A relative `test/**` matched
  nothing (0 black-box findings on `bad/`): depguard matches the glob
  against the file's full path. `**/test/**` also matches any nested
  `test` directory, such as `internal/foo/test/`; a project that has
  one needs `${base-path}/test/**` (not tried here).
- **The allow list names the helper packages by module path.** Here it
  lists two (`bad/test` and `good/test`) because the example holds two
  trees; a project lists `<module>/test`.
- The deny list holds the module path itself, so the black-box rule
  must be written per module; depguard has no "this module" variable.
- `$test` and `!$test` split test files from production files; a
  production file in `test/a` is still under the black-box rule, which
  is what we want.
