# baseline

Kind: script
Status: works
Summary: gofmt, `go vet`, tests and `-race` all pass

The finish checks as one CI script: gofmt clean, `go vet` clean, tests
pass, tests pass under `-race` (catalog build order 3, row a-baseline in
`guards/go/catalog.md`).

## Rule it enforces

`languages/go.md`, heading "Tooling", rule **tool-finish**: a change is
done when `gofmt -l .` prints nothing, `go vet ./...` is clean and
`go test ./... -count=1` passes; CI also runs `go test -race ./...`.

`bad/` has one file per check: `gofmt.go` (unformatted), `vet.go` (a
mutex copied by a value receiver, vet's copylocks) and `race_test.go` (a
test that passes without `-race` and fails with it). `good/` is the same
code fixed.

## Protocol handoff

- **Rule ids:**
  - a-baseline: `languages/go.md` tool-finish § Tooling.
- **Guard covers:**
  - a-baseline: all of it: `gofmt -l .` prints nothing, `go vet ./...`
    is clean, `go test ./... -count=1` passes, and
    `go test -race ./...` passes, in one script CI runs.
- **Protocol keeps:**
  - a-baseline: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-baseline](../catalog.md#a-installable-today)

```sh
$ ./check.sh ./bad
$ ./check.sh ./good
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ ./check.sh ./bad
== gofmt_clean
gofmt would reformat:
bad/gofmt.go
== go vet ./bad/...
bad/vet.go:15:9: Value passes lock by value: github.com/gaqzi/bjornstack/guards/go/baseline/bad.Counter contains sync.Mutex
== go test ./bad/...
ok  	github.com/gaqzi/bjornstack/guards/go/baseline/bad
== go test -race ./bad/...
==================
WARNING: DATA RACE
Access at 0xADDR by goroutine N:
  github.com/gaqzi/bjornstack/guards/go/baseline/bad_test.TestUnguardedCounter.func1()
      ./bad/race_test.go:16

Previous access at 0xADDR by goroutine N:
  github.com/gaqzi/bjornstack/guards/go/baseline/bad_test.TestUnguardedCounter.func1()
      ./bad/race_test.go:16

Goroutine N (STATE) created at:
  sync.(*WaitGroup).Go()
      $GOROOT/src/sync/waitgroup.go:238
  testing.tRunner()
      $GOROOT/src/testing/testing.go:2195
  testing.(*T).Run.gowrap1()
      $GOROOT/src/testing/testing.go:2260

Goroutine N (STATE) created at:
  sync.(*WaitGroup).Go()
      $GOROOT/src/sync/waitgroup.go:238
  testing.tRunner()
      $GOROOT/src/testing/testing.go:2195
  testing.(*T).Run.gowrap1()
      $GOROOT/src/testing/testing.go:2260
==================
--- FAIL: TestUnguardedCounter
    testing.go:1867: race detected during execution of test
FAIL
FAIL	github.com/gaqzi/bjornstack/guards/go/baseline/bad
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ ./check.sh ./good
== gofmt_clean
== go vet ./good/...
== go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/baseline/good
== go test -race ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/baseline/good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/gofmt.go

```go
// Rule: gofmt clean. Catalog a-baseline (go.md tool-finish:61).

package bad

// Sum is not gofmt-formatted.
func Sum(a,b int) int {
    return a+b
}
```

### bad/race_test.go

```go
// Rule: go test -race in CI. Catalog a-baseline (go.md tool-finish:61):
// this test passes without -race and fails with it.

package bad_test

import (
	"sync"
	"testing"
)

func TestUnguardedCounter(t *testing.T) {
	t.Parallel()
	n := 0
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() { n++ })
	}
	wg.Wait()
	if n == 0 {
		t.Fatal("no increments")
	}
}
```

### bad/vet.go

```go
// Rule: go vet clean (copylocks analyzer). Catalog a-baseline (go.md
// tool-finish:61).

package bad

import "sync"

// Counter guards n with a mutex.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Value takes the receiver by value, copying the mutex.
func (c Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/gofmt.go

```go
// Rule: gofmt clean. Catalog a-baseline (go.md tool-finish:61).

// Package good passes every baseline step: gofmt, vet, test and race.
package good

// Sum is gofmt-formatted.
func Sum(a, b int) int {
	return a + b
}
```

### good/race_test.go

```go
// Rule: go test -race in CI. Catalog a-baseline (go.md tool-finish:61).

package good_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardedCounter(t *testing.T) {
	t.Parallel()
	var n atomic.Int64
	var wg sync.WaitGroup
	wg.Go(func() { n.Add(1) })
	wg.Go(func() { n.Add(1) })
	wg.Wait()
	require.Equal(t, int64(2), n.Load(), "expected both goroutines to increment")
}
```

### good/vet.go

```go
// Rule: go vet clean (copylocks analyzer). Catalog a-baseline (go.md
// tool-finish:61).

package good

import "sync"

// Counter guards n with a mutex.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Value takes a pointer receiver, so the mutex is shared, not copied.
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
```
<!-- /generated:code-good -->

## Run notes

In a project, CI runs `./check.sh .`. The script runs every step and
exits non-zero if any failed, so one run shows every failure.

## Tried / didn't work

- The plain `go test -count=1` step passes on `bad/`: the data race only
  shows under `-race`, which is why tool-finish asks CI for both runs.
- `go test` runs a subset of vet's analyzers (printf among them) before
  the tests, so a printf mistake would fail the test step too and hide
  the race example. `bad/vet.go` uses copylocks, which only `go vet`
  runs, so each step's failure is its own.
- `gofmt -l` exits 0 even when it lists files; the script fails on any
  output instead of on the exit status.
