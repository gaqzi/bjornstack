# conv-goroutine-groups

The guard that convention **v-goroutine-groups** unlocks: a
go/analysis analyzer that reports every bare `go` statement, and every
goroutine started on a group that nobody waits for. Convention rank 25
in "Conventions that unlock guards", `docs/guards/go-catalog.md`; it
unlocks row `c-goroutines-lifetime`, the wait half.

## The convention

No bare `go` statement: a goroutine starts from a `sync.WaitGroup`
(`wg.Go`, Go 1.25) or an `errgroup.Group`, whose `Wait` the starting
function or the owning type's `Close` calls.

## Rule enforced

- `languages/go.md`, rule **goroutines**, under "Go style": code that
  starts a goroutine has a way to wait for it to exit, and a package
  that needs a background goroutine has an owning object whose `Close`
  stops it and waits for it. The analyzer checks the way to wait; the
  signal that stops the goroutine stays judgment.

## What it reports

- Every `go` statement in a function body.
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
  `Close`.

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
    and a `Go` or `TryGo` on a group with no `Wait` on the same group in
    the function or in its owner's `Close`.
- **Protocol keeps:**
  - c-goroutines-lifetime: the signal that stops the goroutine, and
    cancelling before waiting; that `Close` is called (goleak's
    question); a `Wait` on a path that returns first, or before the
    `Go`; goroutines in package-level func literals and groups embedded
    in a struct, which the guard does not follow.

## Commands

Run from this directory:

```sh
go test ./analyzer/...
go run ./cmd/goroutine-groups ./bad/...
go run ./cmd/goroutine-groups ./good/...
go test -count=1 ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-goroutine-groups/bad/drain.go:25:2: bare go statement: start the goroutine with a sync.WaitGroup or errgroup.Group Go and Wait for it (v-goroutine-groups)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-goroutine-groups/bad/drain.go:35:2: goroutine started on wg with no wg.Wait in this function or in its owner's Close (v-goroutine-groups)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-goroutine-groups/bad/drain.go:61:2: goroutine started on wg with no wg.Wait in this function or in its owner's Close (v-goroutine-groups)
exit status 3
```

Output on `good/`: nothing, exit code 0. `go test -count=1 ./good/...`
prints `ok  	example.com/guards/conv-goroutine-groups/good`: `Close`
returns once the drain loop has exited, and `FetchAll` returns the first
error after the group has cancelled the other fetch.

`go test ./analyzer/...` prints
`ok  	example.com/guards/conv-goroutine-groups/analyzer`. Adding
`l.wg.Wait()` to `Leaky.Close` in `analyzer/testdata/src/a/a.go` made it
fail with "no diagnostic was reported matching `goroutine started on wg
with no wg.Wait`", so the test pins the `Close` rule.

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
  goroutine-groups ./cmd/goroutine-groups`) reports 138 bare `go`
  statements, exit 3. The older `wg.Add(1); go func() { defer
  wg.Done() }()` form is one of them by design.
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
from Go idiom, where a bare `go` statement is normal (138 in the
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
