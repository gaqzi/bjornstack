# conv-cover-script

Kind: script
Status: works
Summary: coverage runs only through `script/cover`, with the flags tool-coverage asks for

The guard that convention **v-cover-script** unlocks: rank 13 under
"Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-tool-coverage`.
Result: **works**. Mechanism: a `check.sh` (the catalog's "grep in
CI"), in the shape of `guards/cmd-layout`'s.

## The convention

Coverage runs through one script, `script/cover`, that holds the
flags. Nothing else passes a coverage flag to `go test`.

## Rule enforced

- `languages/go.md`, rule **tool-coverage**, under `## Tooling`: code
  that only other packages' tests exercise, black-box tests among them,
  needs `-coverpkg=./...`; a coverage run of parallel tests without
  `-race` passes `-covermode=atomic`.

## What it reports

`check.sh <root>` reads CI config and scripts under the root
(`.github/workflows/*`, `.gitlab-ci.yml`, `.circleci/*`, `Makefile`,
`*.mk`, `justfile`, `Taskfile.y*ml`, `script/*`, `scripts/*`, `*.sh`),
joins backslash-continued lines, and finds each `go test` command:

- outside `script/cover`, one with `-cover`, `-coverprofile`,
  `-coverpkg` or `-covermode` fails, even when its flags are right:
  the convention is that the flags live in one place;
- in `script/cover`, one without `-coverpkg=./...`, or without
  `-covermode=atomic` when it has no `-race`, fails.

| File | Row | Shows |
|---|---|---|
| `bad/.github/workflows/ci.yml` | c-tool-coverage | `-coverprofile` in CI, no `-coverpkg` |
| `bad/Makefile` | c-tool-coverage | correct flags, but outside the script, split over two lines |
| `bad/script/cover` | c-tool-coverage | the script lacks `-coverpkg` and `-covermode=atomic` |
| `good/.github/workflows/ci.yml` | - | calls `script/cover`; the plain test run has no coverage flag |
| `good/script/cover` | - | the one script, with the flags, merging the binary's coverage data |
| `good/cmd/price` | - | the binary the black-box test runs |
| `good/price`, `good/internal/test` | - | a package only a black-box test reaches, through the binary |

## Why the script merges the binary's data in

`-coverpkg=./...` counts only code run in the test's own process.
A black-box test reaches code through the built binary, so the flag
alone reports that code at 0%. `good/script/cover` therefore builds the
binary with `-cover` and hands it to the test in `PRICE_BIN`. `go test`
sets a `GOCOVERDIR` of its own, so the script gives the binary another
directory in `PRICE_COVERDIR`, which the test passes on as the binary's
`GOCOVERDIR`. After the run it converts that data with
`go tool covdata textfmt` and appends it to `cover.out` without its
`mode:` line.

## Protocol handoff

- **Convention:** Run coverage only through `script/cover`, which holds
  the coverage flags; no other CI config, Makefile or script passes a
  coverage flag to `go test`.

  ```sh
  # script/cover
  go test -coverpkg=./... -covermode=atomic -coverprofile=cover.out ./...
  ```

- **Rule ids:**
  - c-tool-coverage: `languages/go.md` tool-coverage § Tooling.
- **Guard covers:**
  - c-tool-coverage: a `go test` with a coverage flag outside
    `script/cover`, in the CI config and script files it reads; in
    `script/cover`, a `go test` without `-coverpkg=./...`, or without
    `-covermode=atomic` when it has no `-race`.
- **Protocol keeps:**
  - c-tool-coverage: coverage runs the guard cannot see: through
    another runner (`gotestsum`), flags in a variable, or files outside
    its list (a `ci/` directory, a `magefile.go`).

<!-- generated:run -->
## Run

Catalog rows: [c-tool-coverage](../catalog.md#c-not-mechanically-checkable)

```sh
$ ./check.sh bad
$ ./check.sh good
$ sh names-test.sh
$ sh cover-test.sh
$ go test -count=1 ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ ./check.sh bad
.github/workflows/ci.yml:11: coverage flags outside script/cover; run script/cover instead (c-tool-coverage, languages/go.md tool-coverage)
Makefile:5: coverage flags outside script/cover; run script/cover instead (c-tool-coverage, languages/go.md tool-coverage)
script/cover:5: go test without -coverpkg=./...; code only other packages' tests reach shows as uncovered (c-tool-coverage, languages/go.md tool-coverage)
script/cover:5: go test without -covermode=atomic or -race; parallel tests race on the counters (c-tool-coverage, languages/go.md tool-coverage)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ ./check.sh good
(exit status 0)
```

```
$ sh names-test.sh
ok a coverage flag in a script with a space is flagged
ok a trailing backslash does not join two files
ok an unreadable script exits 2
ok an unreadable script/cover exits 2
(exit status 0)
```

```
$ sh cover-test.sh
ok script/cover exits 0
ok script/cover exits 0, and leaves only cover.out
ok script/cover exits 0 when run again
ok script/cover exits 0 when run again, and leaves only cover.out
ok price.Gross, reached only through the binary, is covered
ok a function of price that nothing calls is uncovered
ok a run without the black-box test exits 0
ok a run without the black-box test exits 0, and leaves only cover.out
ok a failing test run exits non-zero
ok a failing test run exits non-zero, and leaves only cover.out
ok the failure is the test run's
(exit status 0)
```

```
$ go test -count=1 ./good/...
?   	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/cmd/price	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/internal/test
?   	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price	[no test files]
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/.github/workflows/ci.yml

```yml
# Breaks c-tool-coverage (guards/go/catalog.md, v-cover-script):
# coverage flags outside script/cover, and no -coverpkg, so code only
# black-box tests reach shows as uncovered. Source: go.md tool-coverage.
name: ci
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: go test -race -coverprofile=cover.out ./...
```

### bad/Makefile

```
# Breaks c-tool-coverage (guards/go/catalog.md, v-cover-script):
# a second coverage run, split over two lines, outside script/cover.
# Source: go.md tool-coverage.
cover:
	go test -coverpkg=./... \
		-covermode=atomic -coverprofile=cover.out ./...
```

### bad/script/cover

```
#!/bin/sh
# Breaks c-tool-coverage (guards/go/catalog.md, v-cover-script):
# the one coverage script lacks -coverpkg=./... and, with no -race,
# -covermode=atomic. Source: go.md tool-coverage.
exec go test -cover -coverprofile=cover.out ./...
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/.github/workflows/ci.yml

```yml
# Passes c-tool-coverage (v-cover-script): coverage only through
# script/cover; the plain test run takes no coverage flag.
name: ci
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: go test -race ./...
      - run: script/cover
```

### good/cmd/price/main.go

```go
// Command price prints a net amount with VAT added.
//
// Usage: price <net-cents> <vat-basis-points>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: price <net-cents> <vat-basis-points>")
	}
	netCents, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("parse net cents %q: %w", args[0], err)
	}
	vatBasisPoints, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("parse VAT basis points %q: %w", args[1], err)
	}
	_, err = fmt.Fprintln(os.Stdout, price.Gross(netCents, vatBasisPoints))
	if err != nil {
		return fmt.Errorf("print the gross price: %w", err)
	}
	return nil
}
```

### good/internal/test/price_test.go

```go
// One case, kept small on purpose: the example has no unit tests, and
// this black-box case is the path through the price binary, which
// script/cover builds with coverage on and counts into cover.out.

package test_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrice_Gross(t *testing.T) {
	t.Parallel()
	price := exec.CommandContext(t.Context(), priceBinary(t), "10000", "2500")
	price.Env = append(os.Environ(), "GOCOVERDIR="+os.Getenv("PRICE_COVERDIR"))

	out, err := price.CombinedOutput()

	require.NoError(t, err, "expected price to run, output:\n%s", out)
	require.Equal(t, "12500\n", string(out), "expected 25% VAT on 100.00 to make 125.00")
}

// priceBinary returns the binary script/cover built, named by PRICE_BIN,
// and builds one when the test runs without the script. Such a run needs
// -count=1: Go's test cache does not see the sources of a binary built in
// a subprocess, so it would replay a stale pass after they change.
func priceBinary(t *testing.T) string {
	t.Helper()
	if built := os.Getenv("PRICE_BIN"); built != "" {
		return built
	}
	built := filepath.Join(t.TempDir(), "price")
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", built, "../../cmd/price").CombinedOutput()
	require.NoError(t, err, "expected price to build, output:\n%s", out)
	return built
}
```

### good/price/price.go

```go
// Package price is reached only by the black-box test in ../internal/test,
// and only through the price binary, so -coverpkg=./... alone reports it at
// 0%; script/cover merges the binary's coverage data in.
package price

// Gross adds VAT in basis points to a net amount in cents.
func Gross(netCents, vatBasisPoints int) int {
	return netCents + netCents*vatBasisPoints/10000
}

// Net removes VAT in basis points from a gross amount in cents, rounding
// towards zero. Nothing calls it: it is here so that the coverage report
// shows uncalled code at 0.0%.
func Net(grossCents, vatBasisPoints int) int {
	return grossCents * 10000 / (10000 + vatBasisPoints)
}
```

### good/script/cover

```
#!/bin/sh
# The one coverage script (v-cover-script): it holds the flags.
# -coverpkg counts code that only other packages' tests reach, and
# -covermode=atomic since the run has no -race. Black-box tests reach code
# in the built binary, which the flags do not count, so the script builds it
# with -cover, gives it a data directory and appends the data to cover.out.
set -eu
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/data"
go build -cover -covermode=atomic -coverpkg=./... -o "$tmp/price" ./cmd/price

PRICE_BIN="$tmp/price" PRICE_COVERDIR="$tmp/data" \
	go test -coverpkg=./... -covermode=atomic -coverprofile=cover.out "${@:-./...}"

go tool covdata textfmt -i="$tmp/data" -o="$tmp/binary.out"
# cover.out already has the mode line.
sed 1d "$tmp/binary.out" >>cover.out
```
<!-- /generated:code-good -->

## Run notes

Why the merge matters, on `good/` (verbatim): the flags alone report
the code reached through the binary as uncovered,

```
$ go test -coverpkg=./... -covermode=atomic ./good/...
	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/cmd/price		coverage: 0.0% of statements
ok  	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/internal/test	0.124s	coverage: 0.0% of statements in ./...
	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price		coverage: 0.0% of statements
```

and after the script, `cover.out` counts it. The percentages the script's
own `go test` prints are from before the merge.

```
$ good/script/cover
	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/cmd/price		coverage: 0.0% of statements
ok  	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/internal/test	0.004s	coverage: 0.0% of statements in ./...
	github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price		coverage: 0.0% of statements
$ go tool cover -func=good/cover.out
github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/cmd/price/main.go:15:	main		33.3%
github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/cmd/price/main.go:22:	run		66.7%
github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price/price.go:7:		Gross		100.0%
github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price/price.go:14:		Net		0.0%
total:											(statements)	58.8%
```

## Measured on real modules

`check.sh` over the 206 modules in the local module cache that have
`.github/workflows` or a `Makefile`: 112 lines in 84 modules flagged,
none of them a comment or a non-command mention. None has adopted the
convention, so every hit is a coverage run outside `script/cover`; 18
of the 112 already pass `-coverpkg`, and would be flagged only for
where they live.

## Known false positives and negatives

- False positive of the underlying rule, not of the convention: a
  one-package module needs no `-coverpkg`, but under the convention
  its coverage still goes through `script/cover`.
- False negative: a coverage run through another runner
  (`gotestsum -- -coverprofile=...`, `go tool test2json`), or through a
  variable (`go test $COVERFLAGS ./...`), is not seen.
- False negative: files outside the list (a `ci/` directory of YAML, a
  `magefile.go`) are not read.
- False negative: `script/cover` passing `-coverpkg` for a narrower
  pattern (`-coverpkg=./internal/...`) is flagged as missing
  `./...`, which is right under go.md; one passing `-coverpkg=./...`
  in a variable is flagged although it is correct (false positive).
- A missing `script/cover` is not reported: a project with no coverage
  run passes.

## Tried / didn't work

- A first idea, checking only for a missing `-coverpkg` anywhere (the
  catalog's convention text), leaves the Makefile in `bad/` passing:
  its flags are right, yet the convention's point, one place for the
  flags, is broken. The check flags any coverage flag outside the
  script instead, which is the row's wording ("outside the one
  coverage script").
