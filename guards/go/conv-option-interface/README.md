# conv-option-interface

Kind: analyzer
Status: works
Summary: `Option` is an interface with `apply(*options)`; no option struct as last parameter

A go/analysis analyzer that reports an `Option` type that is not an
interface with an `apply(*options)` method, and an exported function
whose last parameter is an option struct. Catalog row
`c-func-options`, unlocked by convention `v-option-interface`
("Conventions that unlock guards", rank 10), in
`guards/go/catalog.md`.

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

<!-- generated:run -->
## Run

Catalog rows: [c-func-options](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/conv-option-interface ./cmd/conv-option-interface
$ bin/conv-option-interface ./bad/...
$ bin/conv-option-interface ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/conv-option-interface ./bad/...
./bad/server.go:12:6: Option must be an interface with an unexported apply(*options) method (func-options)
./bad/server.go:33:30: Start takes its settings as *ServerOptions: use variadic Option values with defaults (func-options)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-option-interface/analyzer
(exit status 0)
```

```
$ bin/conv-option-interface ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/server.go

```go
// Package bad starts a server with an option struct and func options.
package bad

import "time"

// Option changes one of the server's settings.
//
// Flagged: func-options ("an Option interface with an unexported
// apply(*options) method, so options can be compared in tests"),
// catalog row c-func-options (convention v-option-interface). A func
// type cannot be compared.
type Option func(*settings)

type settings struct {
	timeout time.Duration
	retries int
}

// WithRetries sets how often a failed request is retried.
func WithRetries(n int) Option { return func(s *settings) { s.retries = n } }

// ServerOptions holds Start's settings.
type ServerOptions struct {
	Timeout time.Duration
	Retries int
}

// Start listens on addr.
//
// Flagged: func-options ("There are no option structs"), catalog row
// c-func-options. A caller must name every setting's zero value or
// know which ones Start replaces with a default.
func Start(addr string, opts *ServerOptions) error { return nil }
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/server.go

```go
// Package good starts a server with variadic options.
package good

import "time"

type options struct {
	timeout time.Duration
	retries int
}

// Option changes one of the server's settings.
type Option interface{ apply(*options) }

type retriesOption int

func (o retriesOption) apply(s *options) { s.retries = int(o) }

// WithRetries sets how often a failed request is retried; the default
// is 3.
func WithRetries(n int) Option { return retriesOption(n) }

type timeoutOption time.Duration

func (o timeoutOption) apply(s *options) { s.timeout = time.Duration(o) }

// WithTimeout sets the request timeout; the default is 5s.
func WithTimeout(d time.Duration) Option { return timeoutOption(d) }

// Start listens on addr with the options applied in order over the
// defaults.
func Start(_ string, opts ...Option) error {
	s := options{timeout: 5 * time.Second, retries: 3}
	for _, o := range opts {
		o.apply(&s)
	}
	return nil
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-option-interface/analyzer`.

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
