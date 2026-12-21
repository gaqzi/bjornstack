# flag-names: kebab-case flags, defined only in package main

Kind: analyzer
Status: works
Summary: flag names are kebab-case; flags are defined only in package main

Catalog build-order entry 24 (`guards/go/catalog.md`, list b,
b-flag-names and b-flags-in-main): one go/analysis analyzer, run here
through `singlechecker`.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-flag-names | a flag's name matches `^[a-z0-9]+(-[a-z0-9]+)*$` | `languages/go.md` flag-names, under "Go style" |
| b-flags-in-main | only `package main` calls the `flag` package's flag-defining functions or touches `flag.CommandLine` | `languages/go.md` coord-globals, under "Unit tests and coordinators" |

Files:

- `flagnames/flagnames.go`: the analyzer. It resolves each call through
  `types.Info`, so `flag.Int`, `fs.Bool` on a `*flag.FlagSet`, and an
  aliased import of `flag` are all seen; the name argument (first for
  `Int`, second for `IntVar`) is read as a constant, so a named
  constant is checked by its value.
- `cmd/flagnames/main.go`: `singlechecker.Main(flagnames.Analyzer)`.
- `check.sh`: `go run ./cmd/flagnames "$@"`.
- `bad/cmd/serve`: `maxRetries`, `request_timeout`, and `DryRun` on a
  FlagSet (b-flag-names).
- `bad/internal/retry`: a global `flag.Int` and `flag.CommandLine`
  outside `main` (b-flags-in-main).
- `good/`: the same command with kebab-case names, and `retry` taking a
  `Policy` value instead of reading a flag.

## Protocol handoff

- **Rule ids:**
  - b-flag-names: `languages/go.md` flag-names § Go style.
  - b-flags-in-main: `languages/go.md` coord-globals § Pattern mappings
    > Unit tests and coordinators.
- **Guard covers:**
  - b-flag-names: a constant flag name that is not kebab-case, on the
    standard `flag` package's functions and `*flag.FlagSet` methods.
  - b-flags-in-main: a `flag` package flag-defining call or
    `flag.CommandLine` outside `package main`.
- **Protocol keeps:**
  - b-flag-names: names that are not constants; `pflag` and cobra
    flags, which the catalog row names and the guard does not cover;
    names passed through a project's wrapper of `flag`.
  - b-flags-in-main: the rare library flag coord-globals allows with a
    stated reason, taken by nolint.

<!-- generated:run -->
## Run

Catalog rows: [b-flag-names](../catalog.md#b-implementable-ourselves), [b-flags-in-main](../catalog.md#b-implementable-ourselves)

```sh
$ sh check.sh ./bad/...
$ sh check.sh ./bad/...
$ sh check.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh ./bad/...
./bad/cmd/serve/main.go:13:25: b-flag-names: flag name "maxRetries" is not kebab-case, such as max-retries (go.md flag-names)
./bad/cmd/serve/main.go:15:29: b-flag-names: flag name "request_timeout" is not kebab-case, such as max-retries (go.md flag-names)
./bad/cmd/serve/main.go:18:20: b-flag-names: flag name "DryRun" is not kebab-case, such as max-retries (go.md flag-names)
./bad/internal/retry/retry.go:8:16: b-flags-in-main: flag.Int defines a global flag outside package main; take the value as an argument (go.md coord-globals)
./bad/internal/retry/retry.go:12:6: b-flags-in-main: flag.CommandLine used outside package main; take the value as an argument (go.md coord-globals)
exit status 3
(exit status 1)
```

```
$ sh check.sh ./bad/...
./bad/cmd/serve/main.go:13:25: b-flag-names: flag name "maxRetries" is not kebab-case, such as max-retries (go.md flag-names)
./bad/cmd/serve/main.go:15:29: b-flag-names: flag name "request_timeout" is not kebab-case, such as max-retries (go.md flag-names)
./bad/cmd/serve/main.go:18:20: b-flag-names: flag name "DryRun" is not kebab-case, such as max-retries (go.md flag-names)
./bad/internal/retry/retry.go:8:16: b-flags-in-main: flag.Int defines a global flag outside package main; take the value as an argument (go.md coord-globals)
./bad/internal/retry/retry.go:12:6: b-flags-in-main: flag.CommandLine used outside package main; take the value as an argument (go.md coord-globals)
exit status 3
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cmd/serve/main.go

```go
// Command serve defines flags whose names are not kebab-case:
// b-flag-names (guards/go/catalog.md; languages/go.md flag-names).
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	maxRetries := flag.Int("maxRetries", 3, "retries before giving up")
	var timeout time.Duration
	flag.DurationVar(&timeout, "request_timeout", time.Second, "per-request timeout")

	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	dryRun := fs.Bool("DryRun", false, "print the plan only")

	flag.Parse()
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(*maxRetries, timeout, *dryRun)
}
```

### bad/internal/retry/retry.go

```go
// Package retry defines a global flag and reads flag.CommandLine:
// b-flags-in-main (guards/go/catalog.md; languages/go.md
// coord-globals).
package retry

import "flag"

var attempts = flag.Int("retry-attempts", 3, "attempts per call")

// Attempts returns the configured number of attempts.
func Attempts() int {
	if !flag.CommandLine.Parsed() {
		return 1
	}
	return *attempts
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cmd/serve/main.go

```go
// Command serve defines kebab-case flags in package main and passes the
// values on as arguments.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/flag-names/good/internal/retry"
)

func main() {
	maxRetries := flag.Int("max-retries", 3, "retries before giving up")
	var timeout time.Duration
	flag.DurationVar(&timeout, "request-timeout", time.Second, "per-request timeout")

	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	dryRun := fs.Bool("dry-run", false, "print the plan only")

	flag.Parse()
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if _, err := fmt.Fprintln(os.Stdout, retry.Policy{Attempts: *maxRetries, Timeout: timeout}, *dryRun); err != nil {
		os.Exit(1)
	}
}
```

### good/internal/retry/retry.go

```go
// Package retry takes its settings as arguments; it defines no flags.
package retry

import "time"

// Policy says how often and how long to retry a call.
type Policy struct {
	Attempts int
	Timeout  time.Duration
}
```
<!-- /generated:code-good -->

## Run notes

`exit status 3` is `singlechecker` reporting findings; `go run` then
exits 1.

Recorded with go 1.27.5, golang.org/x/tools v0.54.0.

## False positives and negatives

From the analyzer's logic (not each run separately):

- False negative: a name that is not a constant (`flag.Int(prefix+"-x",
  ...)`, a name read from a table) is not checked.
- False negative: `github.com/spf13/pflag` and cobra's
  `cmd.Flags().StringP(...)` are not covered; the analyzer matches only
  the standard `flag` package. Adding pflag is one more package path
  and the `P` variants' argument positions.
- False negative: a library wrapper (`config.Int(name, ...)` that calls
  `flag.Int` inside) is flagged once, inside the wrapper, for
  b-flags-in-main, but its callers' names are not checked.
- False positive: Google's rare library flag named for its package,
  which coord-globals allows with a stated reason. `singlechecker` has
  no nolint support; run as a golangci-lint module plugin, the
  exception is `//nolint:flagnames // <why>`.
- By design: methods on a `*flag.FlagSet` outside `main` are checked
  for names only. A FlagSet a library builds and returns is not global
  state, which is what coord-globals forbids.

## Tried / didn't work

- No approach failed. Loading the analyzer as a golangci-lint module
  plugin (`golangci-lint custom`, the catalog's ground rule) was not
  tried here: it builds a custom golangci-lint binary and needs a
  `.custom-gcl.yml` and a plugin registration package; `singlechecker`
  shows the same reports without that build.
