# goleak-present: goleak in every package that starts goroutines

Kind: script
Status: works
Summary: a package that starts a goroutine runs goleak in its tests

Catalog build-order entry 17 (`guards/go/catalog.md`, list b,
b-goleak-present, with a-goleak): a CI script over `go list` that fails
a package whose code starts a goroutine and whose tests never run
goleak. goleak itself (a-goleak) then fails the test run on a leak.

## Rule enforced

- `languages/go.md` tool-guards, under "Tooling":
  `go.uber.org/goleak` in every package whose code starts goroutines,
  as `goleak.VerifyTestMain(m)` or `defer goleak.VerifyNone(t)`.
- `languages/go.md` goroutines, under "Go style": code that starts a
  goroutine has a way to wait for it to exit, which goleak checks.

Files:

- `check.sh`: POSIX sh. `go list -f` gives each package's non-test
  files (`GoFiles`) and test files (`TestGoFiles`, `XTestGoFiles`); a
  package is flagged when a non-test file has a line starting with the
  `go` keyword and no test file calls `goleak.VerifyTestMain(` or
  `goleak.VerifyNone(`.
- `bad/worker`: starts a goroutine that never exits; its tests have no
  goleak. Flagged by `check.sh`.
- `bad/leaky`: the same leak, with `goleak.VerifyTestMain`. `check.sh`
  passes it (goleak is present) and `go test` fails it (a-goleak).
- `good/worker`: the goroutine stops on `Close`, the test registers
  `t.Cleanup(w.Close)`, and `VerifyTestMain` passes.
- `good/pricing`: no goroutine, no goleak, not flagged.

## Protocol handoff

- **Rule ids:**
  - b-goleak-present: `languages/go.md` tool-guards § Tooling;
    goroutines § Go style.
  - a-goleak: `languages/go.md` tool-guards § Tooling; goroutines § Go
    style.
- **Guard covers:**
  - b-goleak-present: a package whose non-test code has a line starting
    with `go` and whose test files never call `goleak.VerifyTestMain`
    or `goleak.VerifyNone`.
  - a-goleak: at run time, a goroutine still running when the
    package's tests end, where goleak is present.
- **Protocol keeps:**
  - b-goleak-present: a `go` statement not at the start of a line (in a
    one-line func literal); goleak called through a shared helper,
    which is flagged; goroutines started only in test files.
  - a-goleak: `VerifyNone` in some tests but not others, which leaves
    the rest unchecked (prefer `VerifyTestMain`); the signal that stops
    a goroutine (c-goroutines-lifetime).

<!-- generated:run -->
## Run

Catalog rows: [b-goleak-present](../catalog.md#b-implementable-ourselves), [a-goleak](../catalog.md#a-installable-today)

```sh
$ sh check.sh ./bad/...
$ sh check.sh ./good/...
$ sh names-test.sh
$ go test ./bad/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh ./bad/...
github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/worker: starts a goroutine (worker.go:15) but no test calls goleak.VerifyTestMain or goleak.VerifyNone (b-goleak-present, languages/go.md tool-guards)
(exit status 1)
```

```
$ go test ./bad/...
PASS
goleak: Errors on successful test run: found unexpected goroutines:
[Goroutine N in state select, with github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky.(*Worker).run on top of the stack:
github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky.(*Worker).run(...)
	./bad/leaky/leaky.go:28
created by github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky.Start in goroutine N
	./bad/leaky/leaky.go:15
]
FAIL	github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky
ok  	github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/worker
FAIL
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
$ sh names-test.sh
ok a goroutine in a file with a space is flagged
ok goleak in a test file with a space counts
ok a newline in a Go file name exits 2
ok a file go list cannot read exits 2
(exit status 0)
```

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/goleak-present/good/pricing
ok  	github.com/gaqzi/bjornstack/guards/go/goleak-present/good/worker
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/leaky/leaky.go

```go
// Package leaky starts a goroutine and its tests run goleak, so check.sh
// passes it; goleak itself then fails the test run on the leak
// (a-goleak, guards/go/catalog.md; languages/go.md goroutines).
package leaky

// Worker sums the numbers sent to it.
type Worker struct {
	in    chan int
	total chan int
}

// Start starts the summing goroutine. Nothing stops it.
func Start() *Worker {
	w := &Worker{in: make(chan int), total: make(chan int)}
	go w.run()
	return w
}

// Add sends n to the goroutine.
func (w *Worker) Add(n int) { w.in <- n }

// Total returns the sum so far.
func (w *Worker) Total() int { return <-w.total }

func (w *Worker) run() {
	sum := 0
	for {
		select {
		case n := <-w.in:
			sum += n
		case w.total <- sum:
		}
	}
}
```

### bad/leaky/leaky_test.go

```go
package leaky_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/leaky"
)

// a-goleak: goleak is present, so check.sh passes this package, and
// VerifyTestMain fails the run because Start's goroutine never exits.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestWorker_Total(t *testing.T) {
	w := leaky.Start()
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
```

### bad/worker/worker.go

```go
// Package worker starts a goroutine, but its tests never run goleak, so
// check.sh flags it (b-goleak-present, guards/go/catalog.md;
// languages/go.md tool-guards and goroutines).
package worker

// Worker sums the numbers sent to it.
type Worker struct {
	in    chan int
	total chan int
}

// Start starts the summing goroutine. Nothing stops it.
func Start() *Worker {
	w := &Worker{in: make(chan int), total: make(chan int)}
	go w.run()
	return w
}

// Add sends n to the goroutine.
func (w *Worker) Add(n int) { w.in <- n }

// Total returns the sum so far.
func (w *Worker) Total() int { return <-w.total }

func (w *Worker) run() {
	sum := 0
	for {
		select {
		case n := <-w.in:
			sum += n
		case w.total <- sum:
		}
	}
}
```

### bad/worker/worker_test.go

```go
package worker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/bad/worker"
)

// b-goleak-present: no goleak.VerifyTestMain or goleak.VerifyNone in
// this package's tests, so the goroutine Start leaks goes unseen.
func TestWorker_Total(t *testing.T) {
	w := worker.Start()
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/pricing/pricing.go

```go
// Package pricing starts no goroutine, so check.sh asks nothing of its
// tests.
package pricing

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
```

### good/pricing/pricing_test.go

```go
package pricing_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/good/pricing"
)

func TestTotal_TwoPrices(t *testing.T) {
	got := pricing.Total([]int{3, 4})

	require.Equal(t, 7, got)
}
```

### good/worker/worker.go

```go
// Package worker starts a goroutine that Close stops and waits for, and
// its tests run goleak (languages/go.md goroutines, tool-guards).
package worker

import "sync"

// Worker sums the numbers sent to it.
type Worker struct {
	in    chan int
	total chan int
	stop  chan struct{}
	wg    sync.WaitGroup
}

// Start starts the summing goroutine; Close stops it.
func Start() *Worker {
	w := &Worker{
		in:    make(chan int),
		total: make(chan int),
		stop:  make(chan struct{}),
	}
	w.wg.Go(w.run)
	return w
}

// Add sends n to the goroutine.
func (w *Worker) Add(n int) { w.in <- n }

// Total returns the sum so far.
func (w *Worker) Total() int { return <-w.total }

// Close stops the goroutine and waits for it to exit.
func (w *Worker) Close() {
	close(w.stop)
	w.wg.Wait()
}

func (w *Worker) run() {
	sum := 0
	for {
		select {
		case n := <-w.in:
			sum += n
		case w.total <- sum:
		case <-w.stop:
			return
		}
	}
}
```

### good/worker/worker_test.go

```go
package worker_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/good/worker"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestWorker_Total(t *testing.T) {
	w := worker.Start()
	t.Cleanup(w.Close)
	w.Add(3)
	w.Add(4)

	got := w.Total()

	require.Equal(t, 7, got)
}
```
<!-- /generated:code-good -->

## Run notes

Recorded with go 1.27.5, goleak v1.3.0.

The `go test -count=1 ./bad/...` run shows a-goleak catching the leak in `bad/leaky`; `bad/worker` leaks the same goroutine and passes.

## False positives and negatives

Both checked on a scratch module:

- False negative: a go statement inside a one-line func literal,
  `func Run() { defer func() { go f() }() }`, which gofmt leaves on one
  line. The line does not start with `go`, so the package is not
  flagged.
- False positive: a raw string whose line starts with `go `, such as a
  usage text holding `go build ./...`, is read as a go statement.
  A line in a `/* */` comment starting with `go ` is the same.
- False positive: a package whose tests call goleak through a shared
  helper (`leakcheck.VerifyNone(t)` wrapping goleak) is flagged; the
  script looks for the `goleak.` call in the package's own test files.
- Not covered: goroutines started only in test files (a double that
  runs a server) are not counted; the rule names "code that starts
  goroutines", and `go list`'s `GoFiles` excludes tests. A package with
  no test files at all is flagged when it starts a goroutine, as it
  should be.
- Presence is not use: `goleak.VerifyNone(t)` in one test of ten
  satisfies the script, while the other nine may leak. That is why
  `VerifyTestMain` is the form to prefer.

An analyzer walking the AST for `*ast.GoStmt` would remove the first
two; the script stays a script because the catalog row names one and it
needs no build step.

## Tried / didn't work

- No approach failed outright; the limits above come from reading Go
  with grep. A pattern for `go func` alone, the form most examples
  show, finds nothing in `bad/worker` (its goroutine is `go w.run()`),
  so the script matches the keyword followed by any whitespace.
