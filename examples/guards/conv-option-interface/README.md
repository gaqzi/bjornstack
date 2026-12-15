# conv-option-interface

A go/analysis analyzer that reports an `Option` type that is not an
interface with an `apply(*options)` method, and an exported function
whose last parameter is an option struct. Catalog row
`c-func-options`, unlocked by convention `v-option-interface`
("Conventions that unlock guards", rank 10), in
`docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **func-options**, under "Go style":
"Implement them as an `Option` interface with an unexported
`apply(*options)` method, so options can be compared in tests."
Already in go.md, plus the catalog's name list for option structs
(`Options`, `Opts`, `Config`, `Params`, `Args`). No other guard
branch checks it.

## Rule enforced

`languages/go.md`, rule **func-options**, under "Go style":
optional settings are variadic options with sane defaults; "There are
no option structs".

## What it reports

- A package-level type named `Option` that is not an interface with a
  method `apply` taking one pointer and returning nothing. `Apply` is
  accepted too: go.md exports "the settings struct and the method that
  changes it" where other packages are meant to define options.
- An exported function or method, outside `_test.go` files, whose
  last parameter is a named struct, or a pointer to one, whose name
  ends in `Options`, `Opts`, `Config`, `Params` or `Args`
  (`ServerOptions`, `*StartParams`).

## Protocol handoff

- **Convention:** Give optional settings as variadic `Option` values,
  where `Option` is an interface with an unexported `apply(*options)`
  method. Never take an option struct (a type named `*Options`,
  `*Opts`, `*Config`, `*Params` or `*Args`) as an exported function's
  last parameter.

  ```go
  type Option interface{ apply(*options) }

  func Start(ctx context.Context, addr string, opts ...Option) error
  ```

- **Rule ids:**
  - c-func-options: `languages/go.md` func-options § Pattern mappings >
    Unit tests and coordinators.
- **Guard covers:**
  - c-func-options: a type named `Option` that is not an interface with
    an `apply` (or exported `Apply`) method taking one pointer; an
    exported non-test function or method whose last parameter is a
    struct, or pointer to one, whose name ends in `Options`, `Opts`,
    `Config`, `Params` or `Args`.
- **Protocol keeps:**
  - c-func-options: a domain struct with such a name passed last, by
    `//nolint:optioniface // <why>`; option structs with other names or
    not in last place; option func types not named `Option`; that
    `apply` points at the package's own settings struct; no ctx or
    collaborators as options, and `WithX(bool)` over `EnableX()`. C11:
    conv-outside-interface and conv-compliance-names report the
    `Option` interface this convention asks for.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/conv-option-interface ./bad/...
go run ./cmd/conv-option-interface ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-option-interface/bad/server.go:12:6: Option must be an interface with an unexported apply(*options) method (func-options)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-option-interface/bad/server.go:33:30: Start takes its settings as *ServerOptions: use variadic Option values with defaults (func-options)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/conv-option-interface/analyzer`.

## Known false positives and negatives

- False positive: a domain struct with such a name passed last
  (`Deploy(ctx, cfg ClusterConfig)` where the config is the thing
  deployed) is reported. The catalog row leaves this to
  `//nolint:optioniface // <why>`.
- False negative: an option struct with another name
  (`ServerSettings`, `StartRequest`), or not in last place, passes.
- False negative: a func type named anything but `Option`
  (`ServerOption func(*server)`) passes; the convention fixes the name
  `Option`, so a package with two option families is not checked.
- False negative: the `apply` method's pointer may point at any type,
  not only the package's unexported settings struct.
- ctx or collaborators passed as options, and `EnableX()` instead of
  `WithX(bool)`, are other parts of func-options not checked here.

## Tried / didn't work

- The catalog's wording reads as exact names (`*Options`, `*Config`).
  The analyzer matches name endings instead, so `ServerOptions` and
  `StartParams` count, and pointer and value both; the ending is
  case-sensitive, so `Reconfig` does not. The testdata pins those
  cases. This widens the check and its false positives.
- The catalog's first check, read strictly, fails an exported
  `Apply(*Settings)` method; go.md allows that form, so the analyzer
  accepts it (testdata package `c`).
- The analyzer's `Name` is `optioniface`, also the `//nolint` id.
