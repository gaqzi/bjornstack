# paralleltest for black-box tests, and -shuffle=on

Kind: lint + script
Status: works
Summary: black-box tests call `t.Parallel`; tests pass shuffled under `-race`

Catalog build order 26 (`a-paralleltest-bb` and `a-shuffle`) in
`guards/go/catalog.md` on branch `guards/catalog`. Result:
**works**. `paralleltest` and `tparallel` run only on files under an
`internal/test/` directory (black-box tests); `shuffle.sh` runs every
test in random order, twice, under the race detector.

CI only: the shuffle run cannot use the test cache, since it reruns the
tests (`-race -shuffle=on -count=2`), so it is not part of
`bs-guards-go check`.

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
| `internal/test/missing_parallel_test.go` | a-paralleltest-bb | paralleltest: top-level test |
| `internal/test/missing_parallel_subtest_test.go` | a-paralleltest-bb | paralleltest and tparallel: table subtests |
| `internal/test/top_level_not_parallel_test.go` | a-paralleltest-bb | tparallel: subtest parallel, test not |
| `internal/test/defer_with_parallel_test.go` | a-paralleltest-bb | paralleltest `check-cleanup`: `defer` in a parallel test |
| `order_dependent_test.go` | a-shuffle | `go test -shuffle=on` |
| `good/internal/test/setenv_serial_test.go` | a-paralleltest-bb | exemption: `t.Setenv` keeps a test serial |
| `good/internal/test/suite_launcher_test.go` | a-paralleltest-bb | a suite launcher calls `t.Parallel`, its methods do not |

`internal/test/main_test.go` builds the `cmd/greet` binary once in `TestMain`;
the black-box tests run it. `order_dependent_test.go` is a unit test
outside `internal/test/`: it has no `t.Parallel` and the linters leave it alone.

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
  - a-paralleltest-bb: a test or subtest under an `internal/test/` directory that
    does not call `t.Parallel()`, a parallel subtest under a serial
    test, and `defer` in a parallel test; `t.Setenv` and `t.Chdir`
    keep a test serial without a nolint.
  - a-shuffle: tests that fail in some order, found by running every
    test shuffled, twice, under `-race`.
- **Protocol keeps:**
  - a-paralleltest-bb: nothing for black-box tests; the scope is any
    `internal/test/` directory, so unit tests placed under one are
    treated as black-box tests.
  - a-shuffle: keeping tests free of shared state; shuffle finds a
    dependency only in the orders it happens to run, and does not see
    tests that collide only when run in parallel.

<!-- generated:run -->
## Run

Catalog rows: [a-paralleltest-bb](../catalog.md#a-installable-today), [a-shuffle](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
$ go test -count=1 -shuffle=1797343072854370891 ./bad/
$ ./shuffle.sh ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/internal/test/defer_with_parallel_test.go:17:2: Function TestGreet_FromFile uses defer with t.Parallel, use t.Cleanup instead to ensure cleanup runs after parallel subtests complete (paralleltest)
	defer os.Remove(f.Name())
	^
bad/internal/test/missing_parallel_subtest_test.go:23:2: Range statement for test TestGreet_Names missing the call to method parallel in test Run (paralleltest)
	for _, tc := range tests {
	^
bad/internal/test/missing_parallel_test.go:12:1: Function TestGreet missing the call to method parallel (paralleltest)
func TestGreet(t *testing.T) {
^
bad/internal/test/missing_parallel_subtest_test.go:12:6: TestGreet_Names's subtests should call t.Parallel (tparallel)
func TestGreet_Names(t *testing.T) {
     ^
bad/internal/test/top_level_not_parallel_test.go:12:6: TestGreet_Empty should call t.Parallel on the top level as well as its subtests (tparallel)
func TestGreet_Empty(t *testing.T) {
     ^
5 issues:
* paralleltest: 3
* tparallel: 2
(exit status 1)
```

```
$ go test -count=1 -shuffle=1797343072854370891 ./bad/
-test.shuffle N
--- FAIL: TestGreet_Second
    order_dependent_test.go:26: 
        	Error Trace:	./bad/order_dependent_test.go:26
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
--- FAIL: TestGreet_Fourth
    order_dependent_test.go:38: 
        	Error Trace:	./bad/order_dependent_test.go:38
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
--- FAIL: TestGreet_Third
    order_dependent_test.go:32: 
        	Error Trace:	./bad/order_dependent_test.go:32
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
FAIL	github.com/gaqzi/bjornstack/guards/go/paralleltest/bad
FAIL
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```

```
$ ./shuffle.sh ./good/...
ok  	github.com/gaqzi/bjornstack/guards/go/paralleltest/good
?   	github.com/gaqzi/bjornstack/guards/go/paralleltest/good/cmd/greet	[no test files]
ok  	github.com/gaqzi/bjornstack/guards/go/paralleltest/good/internal/test
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/cmd/greet/main.go

```go
// Command greet prints the greeting for each name given.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/bad"
)

func main() {
	for _, name := range os.Args[1:] {
		fmt.Fprintln(os.Stdout, bad.Greet(name))
	}
}
```

### bad/greet.go

```go
// Package bad greets people.
package bad

// Greet is the greeting for name.
func Greet(name string) string { return "hello, " + name }
```

### bad/internal/test/defer_with_parallel_test.go

```go
// Breaks a-paralleltest-bb: a parallel test tears down with defer (paralleltest check-cleanup).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation, test-helper.

package test_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_FromFile(t *testing.T) {
	t.Parallel()
	f, err := os.CreateTemp("", "names")
	require.NoError(t, err, "expected a temp file")
	defer os.Remove(f.Name())

	got := greet(t, f.Name())

	require.Equal(t, "hello, "+f.Name()+"\n", got, "expected the file name greeted")
}
```

### bad/internal/test/main_test.go

```go
// Black-box tests for the greet command. TestMain builds the binary
// once (go.md bb-infra); each test runs it as a user would.

package test_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "greet")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "greet")
	if out, err := exec.Command("go", "build", "-o", binary, "../../cmd/greet").CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, string(out))
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func greet(t *testing.T, names ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), binary, names...).Output()
	if err != nil {
		t.Fatalf("expected greet to succeed: %v", err)
	}
	return string(out)
}
```

### bad/internal/test/missing_parallel_subtest_test.go

```go
// Breaks a-paralleltest-bb: a black-box table's subtests do not call t.Parallel (paralleltest, tparallel).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Names(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		names []string
		want  string
	}{
		{name: "one name gets one greeting", names: []string{"ada"}, want: "hello, ada\n"},
		{name: "two names get two greetings", names: []string{"ada", "bo"}, want: "hello, ada\nhello, bo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := greet(t, tc.names...)

			require.Equal(t, tc.want, got, "expected the greetings")
		})
	}
}
```

### bad/internal/test/missing_parallel_test.go

```go
// Breaks a-paralleltest-bb: a black-box test does not call t.Parallel (paralleltest).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet(t *testing.T) {
	got := greet(t, "ada")

	require.Equal(t, "hello, ada\n", got, "expected a greeting")
}
```

### bad/internal/test/top_level_not_parallel_test.go

```go
// Breaks a-paralleltest-bb: subtests run in parallel but the test does not (tparallel).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Empty(t *testing.T) {
	t.Run("no names get no greeting", func(t *testing.T) {
		t.Parallel()

		got := greet(t)

		require.Empty(t, got, "expected no greeting")
	})
}
```

### bad/order_dependent_test.go

```go
// Breaks a-shuffle: unit tests depend on the order they run in (go test -shuffle=on).
// Catalog row a-shuffle (guards/go/catalog.md), source go.md test-isolation; strategies/isolated-test-execution.md validate-parallel-safety.

package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/bad"
	"github.com/stretchr/testify/require"
)

// greeted is shared between tests: each test expects the ones above it
// to have run first. Passes in source order, fails in most others.
var greeted []string

func TestGreet_First(t *testing.T) {
	greeted = []string{bad.Greet("ada")}

	require.Len(t, greeted, 1, "expected one greeting")
}

func TestGreet_Second(t *testing.T) {
	greeted = append(greeted, bad.Greet("bo"))

	require.Equal(t, []string{"hello, ada", "hello, bo"}, greeted, "expected two greetings")
}

func TestGreet_Third(t *testing.T) {
	greeted = append(greeted, bad.Greet("cy"))

	require.Equal(t, []string{"hello, ada", "hello, bo", "hello, cy"}, greeted, "expected three greetings")
}

func TestGreet_Fourth(t *testing.T) {
	greeted = append(greeted, bad.Greet("di"))

	require.Equal(t, []string{"hello, ada", "hello, bo", "hello, cy", "hello, di"}, greeted, "expected four greetings")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/cmd/greet/main.go

```go
// Command greet prints the greeting for each name given.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/good"
)

func main() {
	for _, name := range os.Args[1:] {
		if _, err := fmt.Fprintln(os.Stdout, good.Greet(name)); err != nil {
			os.Exit(1)
		}
	}
}
```

### good/greet.go

```go
// Package good greets people.
package good

// Greet is the greeting for name.
func Greet(name string) string { return "hello, " + name }
```

### good/internal/test/defer_with_parallel_test.go

```go
// Passes a-paralleltest-bb: a parallel test tears down with t.Cleanup (paralleltest check-cleanup).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation, test-helper.

package test_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_FromFile(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), "names")
	require.NoError(t, os.WriteFile(name, nil, 0o600), "expected a temp file")

	got := greet(t, name)

	require.Equal(t, "hello, "+name+"\n", got, "expected the file name greeted")
}
```

### good/internal/test/main_test.go

```go
// Black-box tests for the greet command. TestMain builds the binary
// once (go.md bb-infra); each test runs it as a user would.

package test_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "greet")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "greet")
	if out, err := exec.Command("go", "build", "-o", binary, "../../cmd/greet").CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, string(out))
		os.Exit(1)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func greet(t *testing.T, names ...string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), binary, names...).Output()
	if err != nil {
		t.Fatalf("expected greet to succeed: %v", err)
	}
	return string(out)
}
```

### good/internal/test/missing_parallel_subtest_test.go

```go
// Passes a-paralleltest-bb: the test and its subtests call t.Parallel (paralleltest, tparallel).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Names(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		names []string
		want  string
	}{
		{name: "one person gets one greeting", names: []string{"ada"}, want: "hello, ada\n"},
		{name: "two people get two greetings", names: []string{"ada", "bo"}, want: "hello, ada\nhello, bo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := greet(t, tc.names...)

			require.Equal(t, tc.want, got, "expected the greetings")
		})
	}
}
```

### good/internal/test/missing_parallel_test.go

```go
// Passes a-paralleltest-bb: the black-box test calls t.Parallel (paralleltest).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet(t *testing.T) {
	t.Parallel()

	got := greet(t, "ada")

	require.Equal(t, "hello, ada\n", got, "expected a greeting")
}
```

### good/internal/test/setenv_serial_test.go

```go
// Passes a-paralleltest-bb: a black-box test that calls t.Setenv stays
// serial, as go.md test-isolation says; paralleltest exempts it.
// Catalog row a-paralleltest-bb (guards/go/catalog.md).

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_WithEnv(t *testing.T) {
	t.Setenv("LANG", "C")

	got := greet(t, "ada")

	require.Equal(t, "hello, ada\n", got, "expected a greeting")
}
```

### good/internal/test/suite_launcher_test.go

```go
// Passes a-paralleltest-bb for a testify suite: the launcher calls
// t.Parallel, so the suite runs beside other black-box tests, and its
// methods do not, as testify runs them serially (go.md test-isolation,
// bb-infra). Without the launcher's t.Parallel paralleltest reports
// "Function TestGreetSuite missing the call to method parallel".
// Catalog row a-paralleltest-bb (guards/go/catalog.md).

package test_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type greetSuite struct{ suite.Suite }

func TestGreetSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(greetSuite))
}

func (s *greetSuite) TestGreet() {
	got := greet(s.T(), "ada")

	s.Require().Equal("hello, ada\n", got, "expected a greeting")
}
```

### good/internal/test/top_level_not_parallel_test.go

```go
// Passes a-paralleltest-bb: the test runs in parallel as well as its subtests (tparallel).
// Catalog row a-paralleltest-bb (guards/go/catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Empty(t *testing.T) {
	t.Parallel()

	t.Run("no names get no greeting", func(t *testing.T) {
		t.Parallel()

		got := greet(t)

		require.Empty(t, got, "expected no greeting")
	})
}
```

### good/order_dependent_test.go

```go
// Passes a-shuffle: each unit test builds its own state, so any order passes.
// Catalog row a-shuffle (guards/go/catalog.md), source go.md test-isolation; strategies/isolated-test-execution.md validate-parallel-safety.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/good"
	"github.com/stretchr/testify/require"
)

// Unit tests outside internal/test/ do not call t.Parallel by default (go.md
// test-isolation); the exclusion rule keeps paralleltest off them.
func TestGreet(t *testing.T) {
	got := good.Greet("ada")

	require.Equal(t, "hello, ada", got, "expected a greeting")
}

func TestGreet_EmptyName(t *testing.T) {
	got := good.Greet("")

	require.Equal(t, "hello, ", got, "expected a bare greeting")
}
```
<!-- /generated:code-good -->

## Run notes

`shuffle.sh` is `go test -race -shuffle=on -count=2 "$@"`, the CI step
the catalog row names.

The four tests share a package variable and pass only in source order
(`go test ./bad/` alone passes). Shuffled, they fail in 23 of the 24
orders (only source order passes); `-count=2` runs them twice. The seed in the first line
of a shuffled run's output replays it: `go test -shuffle=1797343072854370891 ./bad/`.

### The exclusion does work

The same config with the `exclusions:` block removed, on `good/`: the
unit tests outside `internal/test/` are flagged, which go.md test-isolation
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
  with both linters enabled; `good/internal/test/suite_launcher_test.go` is that
  form.
- **paralleltest exempts `t.Setenv` and `t.Chdir`** (it treats them as
  blocking `t.Parallel`), which is what test-isolation wants; no
  `//nolint` is needed (`good/internal/test/setenv_serial_test.go`).
- **paralleltest and tparallel overlap.** A table whose subtests skip
  `t.Parallel` is reported by both (`bad/internal/test/missing_parallel_subtest_test.go`).
  Only tparallel catches a test whose subtests are parallel and whose
  top level is not; paralleltest counts the subtest's `t.Parallel` as
  the test's. Keep both.
- **`check-cleanup` is not in the catalog row.** It is a paralleltest
  option that catches `defer` in a parallel test, where the deferred
  teardown runs before the parallel subtests do; enabled here as it
  costs nothing and guards the same rule.
- **The scope is a path regexp** (`(^|/)internal/test/`), matching any
  `internal/test` directory, nested ones included. Unit tests inside such a directory
  would be pushed to `t.Parallel`.
- **Shuffle is probabilistic.** Two tests that depend on each other fail
  in half the orders; a single run can pass. `-count=2` doubles the
  chance per CI run; the printed seed replays a failure. Shuffle does
  not catch tests that only collide in parallel; `-race` and the
  black-box tests' `t.Parallel` do.
- `go test -shuffle=on` prints the seed only for a failing package (or
  with `-v`), so a passing run shows no seed.
