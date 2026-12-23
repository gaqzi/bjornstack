# conv-goroutine-groups

Kind: analyzer
Status: works
Summary: no bare `go`; every goroutine group is waited for

The guard that convention **v-goroutine-groups** unlocks: a
go/analysis analyzer that reports every bare `go` statement, and every
goroutine started on a group that nobody waits for. A `go` statement
counted on a waited-for `sync.WaitGroup` is not bare. Convention rank 25
in "Conventions that unlock guards", `guards/go/catalog.md`; it
unlocks row `c-goroutines-lifetime`, the wait half.

## The convention

No bare `go` statement: a goroutine starts from a `sync.WaitGroup`
(`wg.Go`, Go 1.25) or an `errgroup.Group`, whose `Wait` the starting
function or the owning type's `Close` calls.

Also accepted: a `go` statement counted on a `sync.WaitGroup`. It calls
a func literal that itself defers `wg.Done()`, `wg.Add` is called
earlier in a function that contains the `go` statement, and `wg.Wait` is
called where it would have to be for `wg.Go`.

```go
wg.Add(len(tasks))
for _, task := range tasks {
	go func() {
		defer wg.Done()
		task()
	}()
}
wg.Wait()
```

## Rule enforced

- `languages/go.md`, rule **goroutines**, under "Go style": code that
  starts a goroutine has a way to wait for it to exit, and a package
  that needs a background goroutine has an owning object whose `Close`
  stops it and waits for it. The analyzer checks the way to wait; the
  signal that stops the goroutine stays judgment.

## What it reports

- Every `go` statement in a function body, unless all of these hold for
  one `sync.WaitGroup`, a variable or a struct field:
  - the statement calls a func literal, and that literal itself defers
    `Done` on the group (not inside a func literal of its own);
  - `Add` is called on the group earlier, and the function around that
    call (a func literal or the function declaration) also contains the
    `go` statement;
  - `Wait` is called on the group as described for `Go` below.
- A call to `Go` on a `*sync.WaitGroup`, or `Go` or `TryGo` on an
  `*errgroup.Group`, unless one of these calls `Wait` on the same group
  (the same variable, or the same struct field):
  - the function declaration holding the call, func literals inside it
    included;
  - for a field (`d.wg.Go`), a method named `Close` on the type that
    holds the field.
- `Go` on a group the function cannot name (`newGroup().Go(f)`).

## Protocol handoff

- **Convention:** Start no goroutine with a bare `go` statement: start
  it from a `sync.WaitGroup` (`wg.Go`) or an `errgroup.Group`, and call
  that group's `Wait` in the starting function or in the owning type's
  `Close`. A `go` statement that calls a func literal deferring
  `wg.Done()`, after `wg.Add` in a function that contains the `go`
  statement, is accepted when `wg` is waited for the same way.

  ```go
  func (d *Drainer) Start(ctx context.Context) {
  	d.wg.Go(func() { d.drain(ctx) })
  }

  func (d *Drainer) Close() { d.cancel(); d.wg.Wait() }
  ```

- **Rule ids:**
  - c-goroutines-lifetime: `languages/go.md` goroutines § Go style.
- **Guard covers:**
  - c-goroutines-lifetime: the wait half: every bare `go` statement,
    where one counted with `Add` and a deferred `Done` on a waited-for
    `sync.WaitGroup` is not bare, and a `Go` or `TryGo` on a group with
    no `Wait` on the same group in the function or in its owner's
    `Close`.
- **Protocol keeps:**
  - c-goroutines-lifetime: the signal that stops the goroutine, and
    cancelling before waiting; that `Close` is called (goleak's
    question); a `Wait` on a path that returns first, or before the
    `Go`; goroutines in package-level func literals and groups embedded
    in a struct, which the guard does not follow.

<!-- generated:run -->
## Run

Catalog rows: [c-goroutines-lifetime](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/goroutine-groups ./cmd/goroutine-groups
$ bin/goroutine-groups ./bad/...
$ bin/goroutine-groups ./good/...
$ go test ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/goroutine-groups ./bad/...
./bad/drain.go:25:2: bare go statement: start the goroutine with a sync.WaitGroup or errgroup.Group Go and Wait for it (v-goroutine-groups)
./bad/drain.go:35:2: goroutine started on wg with no wg.Wait in this function or in its owner's Close (v-goroutine-groups)
./bad/drain.go:61:2: goroutine started on wg with no wg.Wait in this function or in its owner's Close (v-goroutine-groups)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/analyzer
(exit status 0)
```

```
$ bin/goroutine-groups ./good/...
(exit status 0)
```

```
$ go test ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/drain.go

```go
// Package bad breaks v-goroutine-groups (guards/go/catalog.md,
// "Conventions that unlock guards"; row c-goroutines-lifetime, the wait
// half).
package bad

import (
	"context"
	"sync"
	"time"
)

// Drainer empties a queue in the background.
type Drainer struct {
	queue chan string
	wg    sync.WaitGroup
	done  chan struct{}
}

// NewDrainer starts the drain loop. Breaks v-goroutine-groups: a bare
// go statement. It follows languages/go.md goroutines, which accepts a
// done channel the goroutine closes for one goroutine; the convention
// drops that option, so this compliant code is flagged.
func NewDrainer(ctx context.Context) *Drainer {
	d := &Drainer{queue: make(chan string), done: make(chan struct{})}
	go func() {
		defer close(d.done)
		d.drain(ctx)
	}()
	return d
}

// Flush starts a second drain on the group. Breaks v-goroutine-groups:
// no Wait on d.wg in Flush, and Close does not wait for it.
func (d *Drainer) Flush(ctx context.Context) {
	d.wg.Go(func() { d.drain(ctx) })
}

// Close waits for the drain loop through its done channel only.
func (d *Drainer) Close() {
	close(d.queue)
	<-d.done
}

func (d *Drainer) drain(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-d.queue:
			if !ok {
				return
			}
		}
	}
}

// Warm fires a request and forgets it. Breaks v-goroutine-groups: a
// group with no Wait, so the goroutine outlives the call.
func Warm(fetch func()) {
	var wg sync.WaitGroup
	wg.Go(func() {
		time.Sleep(time.Millisecond)
		fetch()
	})
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/drain.go

```go
// Package good follows v-goroutine-groups: every goroutine starts from
// a group, and the starting function or the owner's Close waits for it.
package good

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Drainer empties a queue in the background.
type Drainer struct {
	queue  chan string
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewDrainer starts the drain loop; Close stops it and waits.
func NewDrainer(ctx context.Context) *Drainer {
	ctx, cancel := context.WithCancel(ctx)
	d := &Drainer{queue: make(chan string), cancel: cancel}
	d.wg.Go(func() { d.drain(ctx) })
	return d
}

// Close stops the drain loop and waits for it to exit.
func (d *Drainer) Close() {
	d.cancel()
	d.wg.Wait()
}

func (d *Drainer) drain(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.queue:
		}
	}
}

// RunAll runs every task in its own goroutine and returns when all of
// them have. A task that panics crashes the program.
func RunAll(tasks []func()) {
	var wg sync.WaitGroup
	wg.Add(len(tasks))
	for _, task := range tasks {
		go func() {
			defer wg.Done()
			task()
		}()
	}
	wg.Wait()
}

// FetchAll runs every fetch and returns the first error; the group
// cancels the others' context on that error.
func FetchAll(ctx context.Context, fetches []func(context.Context) error) error {
	g, ctx := errgroup.WithContext(ctx)
	for _, fetch := range fetches {
		g.Go(func() error { return fetch(ctx) })
	}
	return g.Wait()
}
```

### good/drain_test.go

```go
package good_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/good"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestDrainer_Close(t *testing.T) {
	d := good.NewDrainer(t.Context())

	d.Close()
}

var errFetch = errors.New("fetch failed")

func TestFetchAll(t *testing.T) {
	fetches := []func(context.Context) error{
		func(context.Context) error { return errFetch },
		func(ctx context.Context) error { <-ctx.Done(); return nil },
	}

	err := good.FetchAll(t.Context(), fetches)

	require.ErrorIs(t, err, errFetch, "expected the first fetch's error, with the second cancelled")
}

func TestRunAll(t *testing.T) {
	t.Run("returns once tasks that need each other have finished", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			met := make(chan struct{})
			var finished atomic.Int32
			tasks := []func(){
				func() { <-met; <-time.After(time.Second); finished.Add(1) },
				func() { close(met); <-time.After(time.Second); finished.Add(1) },
			}

			good.RunAll(tasks)

			require.Equal(t, int32(2), finished.Load(), "expected RunAll to return after both tasks finished")
		})
	})
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/analyzer`. Adding
`l.wg.Wait()` to `Leaky.Close` in `analyzer/testdata/src/a/a.go` made it
fail with "no diagnostic was reported matching `goroutine started on wg
with no wg.Wait`", so the test pins the `Close` rule.

`go test -count=1 ./good/...`
prints `ok  	github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/good`: `Close`
returns once the drain loop has exited, and `FetchAll` returns the first
error after the group has cancelled the other fetch.

## Facts checked by a real run (go 1.27.5, golang.org/x/sync v0.25.0)

- `wg.Go(f)` adds one task and runs `f` in a new goroutine; `Wait`
  returned after all three of three `Go` calls had run. `go doc` says
  `f` must not panic: a panic in `f` is re-panicked and crashes the
  program (`panic: boom [recovered, repanicked]`); a `recover` in the
  caller does not catch it. `Go` must happen before `Wait` when the
  group is empty, so `wg.Go` after `Wait` on a reused group is a race
  the analyzer does not see.
- `errgroup.WithContext`: `Wait` returned the first error (`first`),
  and the second goroutine, blocked on `<-ctx.Done()`, was released
  because the first error cancelled the context; the context stays
  cancelled after `Wait`. With `SetLimit(1)` a second `Go` blocked until
  the first finished (50ms), and `TryGo` on a full group returned
  `false` without starting anything.

## False positives and negatives

- The standard library does not follow the convention:
  `./goroutine-groups -test=false std` (after `go build -o
  goroutine-groups ./cmd/goroutine-groups`) reports 118 bare `go`
  statements, exit 3.
- False negative: the number given to `Add` is not matched against the
  number of goroutines.
- False negative: a `defer wg.Done()` inside an `if` or a loop in the
  goroutine's literal counts, even on a path that never reaches it.
- False positive: a literal that takes the group as its own parameter
  (`go func(wg *sync.WaitGroup) { defer wg.Done() }(&wg)`) is reported.
- False positive: an `Add` made in a helper closure that is called before
  the `go` statement (`add := func() { wg.Add(1) }; add()`) is not seen,
  so the statement is reported.
- `go fix`'s waitgroupgo rewrite still asks for `wg.Go` where
  `wg.Add(1)` sits directly before the `go` statement, although this
  guard accepts it.
- False positive: a function that takes the group as a parameter
  (`func start(wg *sync.WaitGroup)`) and calls `wg.Go` is reported,
  even when its caller waits; the group must be waited for where it is
  started.
- False positive: an owner that waits in a method not named `Close`
  (`Stop`, `Shutdown`) is reported.
- False negative: `Wait` anywhere in the function counts, even on a
  path that returns before it, or before the `Go` call.
- False negative: a `Close` that waits is assumed to be called;
  whether a caller calls it is a goleak question (a-goleak,
  b-goleak-present on `guards/goleak-present`).
- False negative: func literals outside a function declaration (a
  package-level `var f = func() { go work() }`) are not walked, and a
  group embedded in a struct (`s.Go(f)` through an embedded
  `sync.WaitGroup`) is read as a call on `s`, the holder, so its wait is
  matched by `s` rather than the field.
- Not covered: the signal that stops the goroutine. `Close` that waits
  without cancelling first (good/'s `Close` calls `d.cancel()` first)
  hangs, which only a test or goleak shows.

## Cost and conflict

Cost: medium; every `go` statement changes, and a lone goroutine with a
`done` channel becomes a group of one. Conflict, left for the owner:
`languages/go.md` **goroutines** ("Go style") says "Code that starts a
goroutine has a way to wait for it to exit, a `sync.WaitGroup` for
several or a `done` channel the goroutine closes for one". The
convention removes the `done` channel option, and `bad/drain.go`'s
`NewDrainer`, which follows go.md today, is flagged. It also departs
from Go idiom, where a bare `go` statement is normal (118 in the
standard library).

## Tried / didn't work

- No approach failed outright. Reusing `guards/goleak-present`'s grep
  for `go` at the start of a line was not taken: its README records two
  false results (a one-line func literal, a raw string starting with
  `go `) that walking the AST for `*ast.GoStmt` removes, and the group
  half needs type information anyway.
- The false negatives for a `Wait` before the `Go`, package-level func
  literals and embedded groups come from reading the analyzer, not from
  a run.
