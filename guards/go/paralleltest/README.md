# paralleltest for black-box tests, and -shuffle=on

Catalog build order 26 (`a-paralleltest-bb` and `a-shuffle`) in
`guards/go/catalog.md` on branch `guards/catalog`. Result:
**works**. `paralleltest` and `tparallel` run only on files under a
`test/` directory (black-box tests, bs-o3yj); `shuffle.sh` runs every
test in random order, twice, under the race detector.

CI only: the shuffle run cannot use the test cache, since it reruns the
tests (`-race -shuffle=on -count=2`), so it is not part of
`guards/go/check`.

## What it enforces

- **test-isolation** (`languages/go.md`, `### Unit tests and
  coordinators`): every test is safe in parallel; a black-box test and
  its subtests call `t.Parallel()`; a unit or coordinator test does not
  by default; a test that calls `t.Setenv` or `t.Chdir` stays serial; a
  testify suite's methods do not.
- **validate-parallel-safety** (`strategies/isolated-test-execution.md`)
  and **shared-state-between-tests** (`tenets/no-shared-fate.md`): tests
  pass in any order and in parallel.

| File in bad/ and good/ | Catalog row | Checked by |
|---|---|---|
| `test/missing_parallel_test.go` | a-paralleltest-bb | paralleltest: top-level test |
| `test/missing_parallel_subtest_test.go` | a-paralleltest-bb | paralleltest and tparallel: table subtests |
| `test/top_level_not_parallel_test.go` | a-paralleltest-bb | tparallel: subtest parallel, test not |
| `test/defer_with_parallel_test.go` | a-paralleltest-bb | paralleltest `check-cleanup`: `defer` in a parallel test |
| `order_dependent_test.go` | a-shuffle | `go test -shuffle=on` |
| `good/test/setenv_serial_test.go` | a-paralleltest-bb | exemption: `t.Setenv` keeps a test serial |
| `good/test/suite_launcher_test.go` | a-paralleltest-bb | a suite launcher calls `t.Parallel`, its methods do not |

`test/main_test.go` builds the `cmd/greet` binary once in `TestMain`;
the black-box tests run it. `order_dependent_test.go` is a unit test
outside `test/`: it has no `t.Parallel` and the linters leave it alone.

## Protocol handoff

- **Rule ids:**
  - a-paralleltest-bb: `languages/go.md` test-isolation § Pattern
    mappings > Unit tests and coordinators;
    `strategies/isolated-test-execution.md` validate-parallel-safety §
    Isolated Test Execution.
  - a-shuffle: `strategies/isolated-test-execution.md`
    validate-parallel-safety § Isolated Test Execution;
    `tenets/no-shared-fate.md` shared-state-between-tests § No Shared
    Fate.
- **Guard covers:**
  - a-paralleltest-bb: a test or subtest under a `test/` directory that
    does not call `t.Parallel()`, a parallel subtest under a serial
    test, and `defer` in a parallel test; `t.Setenv` and `t.Chdir`
    keep a test serial without a nolint.
  - a-shuffle: tests that fail in some order, found by running every
    test shuffled, twice, under `-race`.
- **Protocol keeps:**
  - a-paralleltest-bb: nothing for black-box tests; the scope is any
    `test/` directory, so `test/a` and unit tests placed under such a
    directory are treated as black-box tests (C3).
  - a-shuffle: keeping tests free of shared state; shuffle finds a
    dependency only in the orders it happens to run, and does not see
    tests that collide only when run in parallel.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
./shuffle.sh ./bad/...
./shuffle.sh ./good/...
```

`shuffle.sh` is `go test -race -shuffle=on -count=2 "$@"`, the CI step
the catalog row names.

### golangci-lint on bad/ (exit 1)

```text
bad/test/defer_with_parallel_test.go:17:2: Function TestGreet_FromFile uses defer with t.Parallel, use t.Cleanup instead to ensure cleanup runs after parallel subtests complete (paralleltest)
	defer os.Remove(f.Name())
	^
bad/test/missing_parallel_subtest_test.go:23:2: Range statement for test TestGreet_Names missing the call to method parallel in test Run (paralleltest)
	for _, tc := range tests {
	^
bad/test/missing_parallel_test.go:12:1: Function TestGreet missing the call to method parallel (paralleltest)
func TestGreet(t *testing.T) {
^
bad/test/missing_parallel_subtest_test.go:12:6: TestGreet_Names's subtests should call t.Parallel (tparallel)
func TestGreet_Names(t *testing.T) {
     ^
bad/test/top_level_not_parallel_test.go:12:6: TestGreet_Empty should call t.Parallel on the top level as well as its subtests (tparallel)
func TestGreet_Empty(t *testing.T) {
     ^
5 issues:
* paralleltest: 3
* tparallel: 2
```

### golangci-lint on good/ (exit 0)

```text
0 issues.
```

### shuffle.sh on bad/ (exit 1)

The four tests share a package variable and pass only in source order
(`go test ./bad/` alone passes). Shuffled, they fail in 23 of the 24
orders (only source order passes); `-count=2` runs them twice. The seed in the first line
replays the run: `go test -shuffle=1797343072854370891 ./bad/`.

<details><summary>Full output</summary>

```text
-test.shuffle 1797343072854370891
--- FAIL: TestGreet_Second (0.00s)
    order_dependent_test.go:26: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:26
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo"}
        	            	actual  : []string{"hello, bo"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1,3 +1,2 @@
        	            	-([]string) (len=2) {
        	            	- (string) (len=10) "hello, ada",
        	            	+([]string) (len=1) {
        	            	  (string) (len=9) "hello, bo"
        	Test:       	TestGreet_Second
        	Messages:   	expected two greetings
--- FAIL: TestGreet_Fourth (0.00s)
    order_dependent_test.go:38: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:38
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo", "hello, cy", "hello, di"}
        	            	actual  : []string{"hello, ada", "hello, di"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1,5 +1,3 @@
        	            	-([]string) (len=4) {
        	            	+([]string) (len=2) {
        	            	  (string) (len=10) "hello, ada",
        	            	- (string) (len=9) "hello, bo",
        	            	- (string) (len=9) "hello, cy",
        	            	  (string) (len=9) "hello, di"
        	Test:       	TestGreet_Fourth
        	Messages:   	expected four greetings
--- FAIL: TestGreet_Third (0.00s)
    order_dependent_test.go:32: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:32
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo", "hello, cy"}
        	            	actual  : []string{"hello, ada", "hello, di", "hello, cy"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -2,3 +2,3 @@
        	            	  (string) (len=10) "hello, ada",
        	            	- (string) (len=9) "hello, bo",
        	            	+ (string) (len=9) "hello, di",
        	            	  (string) (len=9) "hello, cy"
        	Test:       	TestGreet_Third
        	Messages:   	expected three greetings
--- FAIL: TestGreet_Second (0.00s)
    order_dependent_test.go:26: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:26
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo"}
        	            	actual  : []string{"hello, ada", "hello, di", "hello, cy", "hello, bo"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1,3 +1,5 @@
        	            	-([]string) (len=2) {
        	            	+([]string) (len=4) {
        	            	  (string) (len=10) "hello, ada",
        	            	+ (string) (len=9) "hello, di",
        	            	+ (string) (len=9) "hello, cy",
        	            	  (string) (len=9) "hello, bo"
        	Test:       	TestGreet_Second
        	Messages:   	expected two greetings
--- FAIL: TestGreet_Fourth (0.00s)
    order_dependent_test.go:38: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:38
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo", "hello, cy", "hello, di"}
        	            	actual  : []string{"hello, ada", "hello, di"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -1,5 +1,3 @@
        	            	-([]string) (len=4) {
        	            	+([]string) (len=2) {
        	            	  (string) (len=10) "hello, ada",
        	            	- (string) (len=9) "hello, bo",
        	            	- (string) (len=9) "hello, cy",
        	            	  (string) (len=9) "hello, di"
        	Test:       	TestGreet_Fourth
        	Messages:   	expected four greetings
--- FAIL: TestGreet_Third (0.00s)
    order_dependent_test.go:32: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-ac144c0e1ebcd9951/guards/go/paralleltest/bad/order_dependent_test.go:32
        	Error:      	Not equal: 
        	            	expected: []string{"hello, ada", "hello, bo", "hello, cy"}
        	            	actual  : []string{"hello, ada", "hello, di", "hello, cy"}
        	            	
        	            	Diff:
        	            	--- Expected
        	            	+++ Actual
        	            	@@ -2,3 +2,3 @@
        	            	  (string) (len=10) "hello, ada",
        	            	- (string) (len=9) "hello, bo",
        	            	+ (string) (len=9) "hello, di",
        	            	  (string) (len=9) "hello, cy"
        	Test:       	TestGreet_Third
        	Messages:   	expected three greetings
FAIL
FAIL	example.com/guards/paralleltest/bad	0.022s
?   	example.com/guards/paralleltest/bad/cmd/greet	[no test files]
ok  	example.com/guards/paralleltest/bad/test	1.299s
FAIL
```

</details>

### shuffle.sh on good/ (exit 0)

```text
ok  	example.com/guards/paralleltest/good	1.020s
?   	example.com/guards/paralleltest/good/cmd/greet	[no test files]
ok  	example.com/guards/paralleltest/good/test	1.239s
```

### The exclusion does work

The same config with the `exclusions:` block removed, on `good/`: the
unit tests outside `test/` are flagged, which go.md test-isolation
does not want.

```text
good/order_dependent_test.go:15:1: Function TestGreet missing the call to method parallel (paralleltest)
func TestGreet(t *testing.T) {
^
good/order_dependent_test.go:21:1: Function TestGreet_EmptyName missing the call to method parallel (paralleltest)
func TestGreet_EmptyName(t *testing.T) {
^
2 issues:
* paralleltest: 2
```

## Tried / didn't work

- **A testify suite launcher without `t.Parallel` is flagged**
  ("Function TestGreetSuite missing the call to method parallel"). The
  launcher may call `t.Parallel()`: paralleltest is satisfied and
  testifylint `suite-broken-parallel` does not object (it checks
  `s.T().Parallel()` inside suite methods), so the suite runs beside
  other tests while its methods stay serial. Checked on a scratch module
  with both linters enabled; `good/test/suite_launcher_test.go` is that
  form.
- **paralleltest exempts `t.Setenv` and `t.Chdir`** (it treats them as
  blocking `t.Parallel`), which is what test-isolation wants; no
  `//nolint` is needed (`good/test/setenv_serial_test.go`).
- **paralleltest and tparallel overlap.** A table whose subtests skip
  `t.Parallel` is reported by both (`bad/test/missing_parallel_subtest_test.go`).
  Only tparallel catches a test whose subtests are parallel and whose
  top level is not; paralleltest counts the subtest's `t.Parallel` as
  the test's. Keep both.
- **`check-cleanup` is not in the catalog row.** It is a paralleltest
  option that catches `defer` in a parallel test, where the deferred
  teardown runs before the parallel subtests do; enabled here as it
  costs nothing and guards the same rule.
- **The scope is a path regexp** (`(^|/)test/`), matching any `test`
  directory, nested ones included. Unit tests inside such a directory
  would be pushed to `t.Parallel`.
- **Shuffle is probabilistic.** Two tests that depend on each other fail
  in half the orders; a single run can pass. `-count=2` doubles the
  chance per CI run; the printed seed replays a failure. Shuffle does
  not catch tests that only collide in parallel; `-race` and the
  black-box tests' `t.Parallel` do.
- `go test -shuffle=on` prints the seed only for a failing package (or
  with `-v`), so a passing run shows no seed.
