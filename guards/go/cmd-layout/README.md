# cmd-layout: binaries in cmd/, no pkg/, no grab-bag package names

Kind: script
Status: works
Summary: `package main` only under `cmd/<name>/`, no `pkg/`, no grab-bag package names

Catalog build-order entry 23 (`guards/go/catalog.md`, list b,
b-cmd-layout and b-grab-bag-pkg): one CI script over
`go list -f '{{.Name}} {{.Dir}}' ./...`.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-cmd-layout | each `package main` is in `cmd/<name>/`; a root `main` only with the exception recorded in `.bjornstack/conventions.md` | `languages/go.md` layout-cmd, under "Packages and layout" |
| b-cmd-layout | no `pkg/` directory | `languages/go.md` pkg-internal, under "Packages and layout" |
| b-grab-bag-pkg | no package named `utils`, `util`, `helpers`, `helper`, `common`, `misc`, `shared`, `models`, `types`, `base`, `lib` | `languages/go.md` proto-packages, under "For the protocols"; `tenets/structure-is-intent.md` no-grab-bag-packages; `strategies/domain-first-packaging.md` name-for-domain |

Files:

- `check.sh`: POSIX sh. Takes a layout root (the module root in a real
  repo; `bad` or `good` here, so both trees share one `go.mod`), lists
  its packages with `go list`, checks each `package main`'s directory
  relative to the root and each package's name, then looks for `pkg`
  directories with `find`.
- `bad/`: a root `main.go`, a `main` in `tools/gen/`, `pkg/billing/`,
  `internal/utils/` and `internal/models/`, each with a comment naming
  its rule and source; plus `cmd/api/`, which passes.
- `good/`: `cmd/api/`, `cmd/gen/`, `internal/billing/`,
  `internal/invoice/`.

## Protocol handoff

- **Rule ids:**
  - b-cmd-layout: `languages/go.md` layout-cmd and pkg-internal §
    Pattern mappings > Packages and layout.
  - b-grab-bag-pkg: `languages/go.md` proto-packages § For the
    protocols; `tenets/structure-is-intent.md` no-grab-bag-packages §
    Structure Is Intent; `tenets/be-your-name.md` overloaded-names § Be
    Your Name; `strategies/domain-first-packaging.md` name-for-domain §
    Domain-First Packaging.
- **Guard covers:**
  - b-cmd-layout: a `package main` outside `cmd/<name>/`, a root `main`
    with no `layout-cmd` mention in `.bjornstack/conventions.md`, and
    any `pkg/` directory.
  - b-grab-bag-pkg: a package named `utils`, `util`, `helpers`,
    `helper`, `common`, `misc`, `shared`, `models`, `types`, `base` or
    `lib`.
- **Protocol keeps:**
  - b-cmd-layout: whether a root `main` exception is really recorded,
    since any mention of `layout-cmd` lifts the check (no entry format
    exists yet); packages `go list ./...` skips and nested modules.
  - b-grab-bag-pkg: naming the package for the domain it owns
    (c-pkg-naming); technical-role names outside the list (`utilities`,
    `apputil`); a directory named for a role whose package clause is
    not; `types` or `base` as a real domain noun, by editing the list.

<!-- generated:run -->
## Run

Catalog rows: [b-cmd-layout](../catalog.md#b-implementable-ourselves), [b-grab-bag-pkg](../catalog.md#b-implementable-ourselves)

```sh
$ sh check.sh bad
$ sh check.sh bad
$ sh check.sh good
$ sh names-test.sh
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh bad
.: package main at the root, and .bjornstack/conventions.md records no layout-cmd exception (b-cmd-layout, languages/go.md layout-cmd)
internal/models: package models is named for a technical role; name it for the domain it owns (b-grab-bag-pkg, languages/go.md proto-packages)
internal/utils: package utils is named for a technical role; name it for the domain it owns (b-grab-bag-pkg, languages/go.md proto-packages)
tools/gen: package main outside cmd/<name>/ (b-cmd-layout, languages/go.md layout-cmd)
pkg: a pkg/ directory; supporting packages go under internal/ (b-cmd-layout, languages/go.md pkg-internal)
(exit status 1)
```

```
$ sh check.sh bad
.: package main at the root, and .bjornstack/conventions.md records no layout-cmd exception (b-cmd-layout, languages/go.md layout-cmd)
internal/models: package models is named for a technical role; name it for the domain it owns (b-grab-bag-pkg, languages/go.md proto-packages)
internal/utils: package utils is named for a technical role; name it for the domain it owns (b-grab-bag-pkg, languages/go.md proto-packages)
tools/gen: package main outside cmd/<name>/ (b-cmd-layout, languages/go.md layout-cmd)
pkg: a pkg/ directory; supporting packages go under internal/ (b-cmd-layout, languages/go.md pkg-internal)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh good
(exit status 0)
```

```
$ sh names-test.sh
ok a pkg directory under a directory with a space is named whole
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cmd/api/main.go

```go
// Command api is laid out the way layout-cmd wants; check.sh does not
// flag it.
package main

func main() {}
```

### bad/internal/models/models.go

```go
// Package models is named for a technical role: b-grab-bag-pkg
// (guards/go/catalog.md; languages/go.md proto-packages).
package models

// Invoice is a bill sent to a customer.
type Invoice struct{ Total int }
```

### bad/internal/utils/utils.go

```go
// Package utils is named for a technical role: b-grab-bag-pkg
// (guards/go/catalog.md; languages/go.md proto-packages).
package utils

// Max returns the larger of a and b.
func Max(a, b int) int { return max(a, b) }
```

### bad/main.go

```go
// b-cmd-layout (guards/go/catalog.md; languages/go.md layout-cmd):
// a package main at the root, with no exception recorded in
// .bjornstack/conventions.md.
package main

func main() {}
```

### bad/pkg/billing/billing.go

```go
// Package billing sits under pkg/: b-cmd-layout
// (guards/go/catalog.md; languages/go.md pkg-internal).
package billing

// Cents is an amount of money in cents.
type Cents int
```

### bad/tools/gen/main.go

```go
// b-cmd-layout (guards/go/catalog.md; languages/go.md layout-cmd):
// a package main outside cmd/<name>/.
package main

func main() {}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cmd/api/main.go

```go
// Command api serves the billing API.
package main

func main() {}
```

### good/cmd/gen/main.go

```go
// Command gen generates invoices.
package main

func main() {}
```

### good/internal/billing/billing.go

```go
// Package billing owns charging customers.
package billing

// Cents is an amount of money in cents.
type Cents int
```

### good/internal/invoice/invoice.go

```go
// Package invoice owns the bills sent to customers.
package invoice

// Invoice is a bill sent to a customer.
type Invoice struct{ Total int }
```
<!-- /generated:code-good -->

## Run notes

Recorded with go 1.27.5.

## False positives and negatives

Checked on a scratch copy of `bad/`:

- The root exception: with `bad/.bjornstack/conventions.md` holding a
  line that mentions `layout-cmd`, the root `main` is no longer
  flagged. The entry's format is not defined anywhere yet (layout-cmd
  says only that the exception is "recorded"), so the script takes any
  mention of the rule id. A conventions file that mentions
  `layout-cmd` for some other reason also lifts the check (false
  negative).
- `cmd/api/sub/main.go` (a `main` nested below `cmd/<name>/`) is
  flagged.

Not run, from the script's logic:

- False negative: grab-bag names outside the list (`utilities`,
  `apputil`, `stuff`), and a directory named `utils` whose package
  clause says something else (the script checks the package name, not
  the directory).
- False positive: `types` or `base` as a real domain noun (a package
  owning a type system, a database's base tables). That takes a
  documented exception; the script has no nolint, so the list itself is
  edited, which the reviewer sees.
- False positive: a `pkg` directory that holds no Go code (a Debian
  `pkg/` for packaging) is flagged, since `find` does not look inside.
- Not seen: directories `go list ./...` skips (`testdata`, names
  starting with `_` or `.`), and nested modules, which `go list` from
  the root does not enter.

## Tried / didn't work

- Nothing failed outright. The catalog row offers "CI script or
  analyzer"; a go/analysis analyzer sees one package at a time and not
  its place in the tree, so the layout half fits a script better, and
  both halves share one `go list`.
