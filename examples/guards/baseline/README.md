# baseline

The finish checks as one CI script: gofmt clean, `go vet` clean, tests
pass, tests pass under `-race` (catalog build order 3, row a-baseline in
`docs/guards/go-catalog.md`).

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

## Run

From this directory:

```sh
./check.sh ./bad
./check.sh ./good
```

In a project, CI runs `./check.sh .`. The script runs every step and
exits non-zero if any failed, so one run shows every failure.

## Output on bad/

```text
$ ./check.sh ./bad
== gofmt_clean
gofmt would reformat:
bad/gofmt.go
== go vet ./bad/...
== go test -count=1 ./bad/...
ok  	example.com/guards/baseline/bad	0.003s
== go test -count=1 -race ./bad/...
==================
WARNING: DATA RACE
Read at 0x00c000094168 by goroutine 9:
  example.com/guards/baseline/bad_test.TestUnguardedCounter.func1()
      /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/baseline/bad/race_test.go:16 +0x2e

Previous write at 0x00c000094168 by goroutine 10:
  example.com/guards/baseline/bad_test.TestUnguardedCounter.func1()
      /home/ba/workspace/bjornstack/.claude/worktrees/agent-abbda6b9cbc75ec4e/examples/guards/baseline/bad/race_test.go:16 +0x44

Goroutine 9 (running) created at:
  sync.(*WaitGroup).Go()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/sync/waitgroup.go:238 +0x72
  testing.tRunner()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/testing/testing.go:2260 +0x38

Goroutine 10 (finished) created at:
  sync.(*WaitGroup).Go()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/sync/waitgroup.go:238 +0x72
  testing.tRunner()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/testing/testing.go:2195 +0x21c
  testing.(*T).Run.gowrap1()
      /home/ba/.asdf/installs/golang/1.27.5/go/src/testing/testing.go:2260 +0x38
==================
--- FAIL: TestUnguardedCounter (0.01s)
    testing.go:1867: race detected during execution of test
FAIL
FAIL	example.com/guards/baseline/bad	0.034s
FAIL
bad/vet.go:15:9: Value passes lock by value: example.com/guards/baseline/bad.Counter contains sync.Mutex
(exit status 1)
```

## Output on good/

```text
$ ./check.sh ./good
== gofmt_clean
== go vet ./good/...
== go test -count=1 ./good/...
ok  	example.com/guards/baseline/good	0.005s
== go test -count=1 -race ./good/...
ok  	example.com/guards/baseline/good	1.014s
(exit status 0)
```

## Tried / didn't work

- The plain `go test -count=1` step passes on `bad/`: the data race only
  shows under `-race`, which is why tool-finish asks CI for both runs.
- `go test` runs a subset of vet's analyzers (printf among them) before
  the tests, so a printf mistake would fail the test step too and hide
  the race example. `bad/vet.go` uses copylocks, which only `go vet`
  runs, so each step's failure is its own.
- `gofmt -l` exits 0 even when it lists files; the script fails on any
  output instead of on the exit status.
