# chan-size

Kind: analyzer
Status: works
Summary: a channel buffer is 0 or 1, or carries a comment on its size

A go/analysis analyzer that reports a buffered channel whose size is
neither 0 nor 1 and carries no comment. Catalog row `b-chan-size`,
build order 16, in `guards/go/catalog.md`.

## Rule enforced

`languages/go.md`, rule **chan-size**, under "Go style": a channel is
unbuffered or has a buffer of one; any other size carries a comment
saying how the size was chosen, what keeps the channel from filling
under load, and what its writers do when it is full. It serves
`tenets/fail-early-and-loud.md`: a large buffer hides backpressure
until load makes it stall far from its cause.

## What it reports

Every `make(C, n)` where `C`'s underlying type is a channel and `n` is
not the constant 0 or 1 (a named constant, an expression or a variable
counts as "not 0 or 1"), unless a comment ends on the line above the
call or sits on the call's first or last line. It runs on test files
too.

## Protocol handoff

- **Rule ids:**
  - b-chan-size: `languages/go.md` chan-size § Go style.
- **Guard covers:**
  - b-chan-size: every `make` of a channel whose size is not the
    constant 0 or 1 and has no comment above it or on its line, test
    files included.
- **Protocol keeps:**
  - b-chan-size: what the comment says (how the size was chosen, what
    keeps the channel from filling, what writers do when it is full),
    since any comment passes, even one about something else; sizes
    passed through a helper that wraps `make`, or `reflect.MakeChan`.

<!-- generated:run -->
## Run

Catalog rows: [b-chan-size](../catalog.md#b-implementable-ourselves)

```sh
$ go test ./analyzer/...
$ go build -o bin/chan-size ./cmd/chan-size
$ bin/chan-size ./bad/...
$ bin/chan-size ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/chan-size ./bad/...
./bad/pool.go:19:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
./bad/pool.go:20:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/chan-size/analyzer
(exit status 0)
```

```
$ bin/chan-size ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/pool.go

```go
// Package bad breaks languages/go.md chan-size (catalog row
// b-chan-size, guards/go/catalog.md): its channels have large
// buffers and nothing says why, so a slow consumer shows up as a stall
// under load instead of as backpressure on the first send.
package bad

// Job is one unit of work.
type Job struct{ ID int }

// Pool runs jobs on a fixed number of workers.
type Pool struct {
	jobs    chan Job
	results chan int
}

// NewPool starts n workers.
func NewPool(n int) *Pool {
	p := &Pool{
		jobs:    make(chan Job, 1000),
		results: make(chan int, n*10),
	}
	for range n {
		go p.work()
	}
	return p
}

func (p *Pool) work() {
	for job := range p.jobs {
		p.results <- job.ID
	}
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/main_test.go

```go
package good_test

import (
	"testing"

	"go.uber.org/goleak"
)

// The package starts goroutines, so its tests check that none is left
// running (languages/go.md tool-guards).
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
```

### good/pool.go

```go
// Package good keeps languages/go.md chan-size (catalog row b-chan-size,
// guards/go/catalog.md): the job channel is unbuffered, so a
// submitter waits for a free worker, and the one buffered channel says
// how its size was chosen and what its writers do when it is full.
package good

import "sync"

// Job is one unit of work.
type Job struct{ ID int }

// Pool runs jobs on a fixed number of workers.
type Pool struct {
	jobs    chan Job
	results chan int
	done    chan struct{}
	wg      sync.WaitGroup
}

// NewPool starts n workers.
func NewPool(n int) *Pool {
	p := &Pool{
		jobs: make(chan Job),
		// One slot per worker: a worker sends at most one result before
		// it takes the next job, so the buffer holds at most n values and
		// a send blocks only while every worker waits on a slow reader.
		results: make(chan int, n),
		done:    make(chan struct{}, 1),
	}
	for range n {
		p.wg.Go(p.work)
	}
	return p
}

func (p *Pool) work() {
	for job := range p.jobs {
		p.results <- job.ID
	}
}

// Close stops taking jobs and waits for the workers to finish theirs.
func (p *Pool) Close() {
	close(p.jobs)
	p.wg.Wait()
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints `ok  	github.com/gaqzi/bjornstack/guards/go/chan-size/analyzer`.

On the standard library (`go build -o chansize ./cmd/chan-size &&
./chansize -test=false std`) it reports 6 calls, among them
`net/http/transport.go:1792` (`errc := make(chan error, 2)`, one slot
per sending goroutine) and two `make(chan ..., 8)` in the bundled
http2 server; a grep for `make(chan T, <not 0 or 1>)` over the
non-test sources of `$GOROOT/src` finds 22, so most of the standard
library's large buffers already carry a comment.

## Known false positives and negatives

- False negative: any comment counts. The analyzer cannot tell whether
  the comment says how the size was chosen and what writers do when the
  channel is full; `// TODO` passes. That half stays with review.
- False negative: a comment on the line above that is about something
  else silences the report. A blank line between the comment and the
  call breaks the link, so a comment two lines up does not count.
- False negative: a comment whose text starts with `want ` is ignored,
  so `// want room for bursts` does not count as a size comment and
  the call is still reported (see Tried / didn't work).
- False positive under the rule's intent but true under its text:
  `make(chan error, 2)` for exactly two senders is reported; the rule
  asks for a one-line comment there too.
- Not seen: a channel built by reflection (`reflect.MakeChan`) or a
  size computed in a helper that wraps `make`.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`guards/go/no-test-logic/README.md`), which built a custom
golangci-lint v2.16.0 with `golangci-lint custom` and ran it. For this
analyzer: add `plugin/plugin.go` to this module calling
`register.Plugin("chansize", New)` with `BuildAnalyzers` returning
`analyzer.Analyzer` and `GetLoadMode` returning
`register.LoadModeTypesInfo`; list
`github.com/gaqzi/bjornstack/guards/go/chan-size/plugin` in `.custom-gcl.yml`; enable
`chansize` under `linters.settings.custom` with `type: module`. Not run
for this analyzer.

## Tried / didn't work

- First version accepted any comment on the call's line, as the
  catalog row says. Every `// want` expectation in the analysistest
  testdata then sat on the very line it expected a report for and
  silenced it: all six expected reports went missing. The analyzer now
  skips comments that start with `want `; the cost is the false
  negative listed above. Requiring the comment above the call only
  would also have fixed the test, but would report the trailing
  comments the catalog row accepts.
- The analyzer's `Name` is `chansize`: go/analysis needs a Go
  identifier, so `chan-size` is not allowed.
