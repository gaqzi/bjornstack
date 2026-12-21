# forbidigo block

Kind: lint
Status: partial: package-level `slog.Info` and friends are left to sloglint
Summary: no real clock, sleep, `context.TODO`, `testing.Testing`, fmt or log printing, `slog.Default`, `errors.Unwrap`, `EqualError`, `httptest.NewRequest`, `os.Chdir` in tests

Catalog build order 5 (`a-forbidigo pack`) in `guards/go/catalog.md`
on branch `guards/catalog`. Result: **works**. One forbidigo config holds
all nine rows; the test-only and production-only rows are scoped with
three `linters.exclusions.rules` entries, so no second config is needed.

## What it enforces

All rules are in `languages/go.md`:

| File in bad/ and good/ | Catalog row | go.md rule (heading) |
|---|---|---|
| `real_clock.go` | a-no-real-clock | clock-inject (`### Time`); also `strategies/time-in-tests.md` clock-in-coordination-only |
| `sleep_in_tests_test.go` | a-no-sleep-in-tests | clock-inject (`### Time`), test-eventually (`### Unit tests and coordinators`) |
| `ctx_todo.go` | a-ctx-todo | ctx-sources (`### Context`) |
| `testing_testing.go` | a-no-testing-testing | bb-setup (`### Black-box tests`) |
| `slog_only.go` | a-slog-only | log-style (`## Go style`), ctx-scope (`### Context`) |
| `errors_unwrap.go` | a-no-errors-unwrap | err-compare (`## Go pitfalls`) |
| `equal_error_test.go` | a-no-equalerror | err-test-identity (`### Errors`) |
| `handler_req_ctx_test.go` | a-handler-req-ctx | test-ctx (`### Unit tests and coordinators`), test-http (`### Black-box tests`) |
| `os_chdir_test.go` | a-no-os-chdir | test-isolation (`### Unit tests and coordinators`) |

`worker.go`, `health.go` and `config.go` are the production code the
tests call. `good/clock/` is the one package allowed to read the real
clock. `good/config.go` `EnterWorkDir` calls `os.Chdir` in production
code, which the rule allows: it shows the test-only scope working.

## Scoping

`analyze-types: true` matches on the resolved package, so
`wall.Now()` through `import wall "time"` is caught
(`bad/real_clock.go:29`). Scoping is by exclusion rules on the message
text:

- path `(^|/)clock/`: `time.Now`/`Since`/`Until` allowed.
- path `_test\.go$`: `time.Now`/`Since`/`Until` allowed (clock-inject
  covers code under test, not the test; a polling loop's `time.Sleep`
  is still reported).
- path-except `_test\.go$`: `time.Sleep` and `os.Chdir` allowed (they are
  forbidden in tests only).
- path `_test\.go$`: `testing.Testing` allowed (forbidden in production
  code only).

## Protocol handoff

- **Rule ids:**
  - a-no-real-clock: `languages/go.md` clock-inject § Pattern mappings >
    Time; `strategies/time-in-tests.md` clock-in-coordination-only §
    Time in Tests.
  - a-no-sleep-in-tests: `languages/go.md` clock-inject § Pattern
    mappings > Time; test-eventually § Pattern mappings > Unit tests and
    coordinators.
  - a-ctx-todo: `languages/go.md` ctx-sources § Pattern mappings >
    Context.
  - a-no-testing-testing: `languages/go.md` bb-setup § Pattern mappings
    > Black-box tests.
  - a-slog-only: `languages/go.md` log-style § Go style; ctx-scope §
    Pattern mappings > Context.
  - a-no-errors-unwrap: `languages/go.md` err-compare § Go pitfalls.
  - a-no-equalerror: `languages/go.md` err-test-identity § Pattern
    mappings > Errors.
  - a-handler-req-ctx: `languages/go.md` test-ctx § Pattern mappings >
    Unit tests and coordinators; test-http § Pattern mappings >
    Black-box tests.
  - a-no-os-chdir: `languages/go.md` test-isolation § Pattern mappings
    > Unit tests and coordinators.
- **Guard covers:**
  - a-no-real-clock: `time.Now`, `Since` and `Until`, called or taken as
    a value, outside test files and the `clock` package.
  - a-no-sleep-in-tests: `time.Sleep` in test files.
  - a-ctx-todo: every `context.TODO`.
  - a-no-testing-testing: `testing.Testing` in production code.
  - a-slog-only: `fmt.Print*`, `log.Print*`, `log.Fatal*`,
    `log.Panic*` and `slog.Default`.
  - a-no-errors-unwrap: every `errors.Unwrap`.
  - a-no-equalerror: `require` and `assert` `EqualError` and
    `EqualErrorf`.
  - a-handler-req-ctx: every `httptest.NewRequest`.
  - a-no-os-chdir: `os.Chdir` in test files.
- **Protocol keeps:**
  - a-no-real-clock: placing the clock package (one path exclusion per
    project).
  - a-no-sleep-in-tests: nothing.
  - a-ctx-todo: nothing.
  - a-no-testing-testing: nothing.
  - a-slog-only: the package-level `slog.Info` and friends, left to
    sloglint `no-global`, which this block does not run; printing with
    `fmt.Fprint*` to `os.Stderr`.
  - a-no-errors-unwrap: nothing.
  - a-no-equalerror: the `require.Equal(t, ..., err.Error())` form,
    which is b-err-text-compare.
  - a-handler-req-ctx: nothing.
  - a-no-os-chdir: `os.Setenv` in tests, left to usetesting.

<!-- generated:run -->
## Run

Catalog rows: [a-no-real-clock](../catalog.md#a-installable-today), [a-no-sleep-in-tests](../catalog.md#a-installable-today), [a-ctx-todo](../catalog.md#a-installable-today), [a-no-testing-testing](../catalog.md#a-installable-today), [a-slog-only](../catalog.md#a-installable-today), [a-no-errors-unwrap](../catalog.md#a-installable-today), [a-no-equalerror](../catalog.md#a-installable-today), [a-handler-req-ctx](../catalog.md#a-installable-today), [a-no-os-chdir](../catalog.md#a-installable-today)

```sh
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/ctx_todo.go:10:15: use of `context.TODO` forbidden because "pass the caller's ctx (go.md ctx-sources)" (forbidigo)
	return fetch(context.TODO(), id)
	             ^
bad/equal_error_test.go:16:2: use of `require.EqualError` forbidden because "use require.ErrorIs, or ErrorContains for the facts (go.md err-test-identity)" (forbidigo)
	require.EqualError(t, err, "load user ada: not found", "expected not found")
	^
bad/errors_unwrap.go:21:9: use of `errors.Unwrap` forbidden because "use errors.Is or errors.As (go.md err-compare)" (forbidigo)
	return errors.Unwrap(err) == ErrNotFound
	       ^
bad/handler_req_ctx_test.go:17:9: use of `httptest.NewRequest` forbidden because "use httptest.NewRequestWithContext(t.Context(), ...) (go.md test-ctx)" (forbidigo)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	       ^
bad/os_chdir_test.go:18:21: use of `os.Chdir` forbidden because "use t.Chdir (go.md test-isolation)" (forbidigo)
	require.NoError(t, os.Chdir(dir), "expected to enter the directory")
	                   ^
bad/real_clock.go:14:9: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Now().After(deadline)
	       ^
bad/real_clock.go:19:9: use of `time.Since` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Since(start)
	       ^
bad/real_clock.go:24:9: use of `time.Until` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return time.Until(deadline)
	       ^
bad/real_clock.go:29:9: use of `wall.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	return wall.Now().Unix()
	       ^
bad/sleep_in_tests_test.go:20:3: use of `time.Sleep` forbidden because "tests never sleep (go.md clock-inject, test-eventually)" (forbidigo)
		time.Sleep(10 * time.Millisecond)
		^
bad/slog_only.go:14:2: use of `fmt.Println` forbidden because "log with the slog logger from ctx (go.md log-style)" (forbidigo)
	fmt.Println("processed", n)
	^
bad/slog_only.go:15:2: use of `log.Printf` forbidden because "log with the slog logger from ctx (go.md log-style)" (forbidigo)
	log.Printf("processed %d", n)
	^
bad/slog_only.go:16:2: use of `slog.Default` forbidden because "take the logger from ctx (go.md log-style, ctx-scope)" (forbidigo)
	slog.Default().Info("processed", "count", n)
	^
bad/testing_testing.go:10:5: use of `testing.Testing` forbidden because "production code never branches on testing.Testing (go.md bb-setup)" (forbidigo)
	if testing.Testing() {
	   ^
14 issues:
* forbidigo: 14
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
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/config.go

```go
package bad

import "os"

// ReadName reads the name file in the working directory.
func ReadName() (string, error) {
	b, err := os.ReadFile("name.txt")
	return string(b), err
}
```

### bad/ctx_todo.go

```go
// Breaks a-ctx-todo: context.TODO ships (forbidigo).
// Catalog row a-ctx-todo (guards/go/catalog.md), source go.md ctx-sources.

package bad

import "context"

// Load fetches the user with id.
func Load(id string) (string, error) {
	return fetch(context.TODO(), id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
```

### bad/equal_error_test.go

```go
// Breaks a-no-equalerror: a test compares an error's whole text (forbidigo).
// Catalog row a-no-equalerror (guards/go/catalog.md), source go.md err-test-identity.

package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := bad.Find("ada")

	require.EqualError(t, err, "load user ada: not found", "expected not found")
}
```

### bad/errors_unwrap.go

```go
// Breaks a-no-errors-unwrap: inspecting a chain with errors.Unwrap (forbidigo).
// Catalog row a-no-errors-unwrap (guards/go/catalog.md), source go.md err-compare.

package bad

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned when no user has the id.
var ErrNotFound = errors.New("not found")

// Find looks up a user; every id is unknown.
func Find(id string) error {
	return fmt.Errorf("load user %s: %w", id, ErrNotFound)
}

// IsNotFound misses ErrNotFound once it is wrapped twice or joined.
func IsNotFound(err error) bool {
	return errors.Unwrap(err) == ErrNotFound
}
```

### bad/handler_req_ctx_test.go

```go
// Breaks a-handler-req-ctx: a handler test builds a request without the test's ctx (forbidigo).
// Catalog row a-handler-req-ctx (guards/go/catalog.md), source go.md test-ctx, test-http.

package bad_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	bad.Health(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code, "expected no content")
}
```

### bad/health.go

```go
package bad

import "net/http"

// Health answers that the service is up.
func Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
```

### bad/os_chdir_test.go

```go
// Breaks a-no-os-chdir: a test changes directory with os.Chdir (forbidigo).
// Catalog row a-no-os-chdir (guards/go/catalog.md), source go.md test-isolation.

package bad_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestReadName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "name.txt"), []byte("ada"), 0o600), "expected the file to be written")
	require.NoError(t, os.Chdir(dir), "expected to enter the directory")

	got, err := bad.ReadName()

	require.NoError(t, err, "expected the name to be read")
	require.Equal(t, "ada", got, "expected the name")
}
```

### bad/real_clock.go

```go
// Breaks a-no-real-clock: code under test reads the real clock (forbidigo).
// Catalog row a-no-real-clock (guards/go/catalog.md), source go.md clock-inject.

// Package bad breaks each rule of the forbidigo block once.
package bad

import (
	"time"
	wall "time"
)

// IsExpired reports whether deadline has passed.
func IsExpired(deadline time.Time) bool {
	return time.Now().After(deadline)
}

// Age is how long ago start was.
func Age(start time.Time) time.Duration {
	return time.Since(start)
}

// Remaining is how long until deadline.
func Remaining(deadline time.Time) time.Duration {
	return time.Until(deadline)
}

// Stamp reads the clock through an aliased import; analyze-types sees it.
func Stamp() int64 {
	return wall.Now().Unix()
}
```

### bad/sleep_in_tests_test.go

```go
// Breaks a-no-sleep-in-tests: a test polls with time.Sleep (forbidigo).
// Its time.Now deadline passes: clock-inject covers code under test, not the test.
// Catalog row a-no-sleep-in-tests (guards/go/catalog.md), source go.md clock-inject, test-eventually.

package bad_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestWorker_Start(t *testing.T) {
	w := bad.Start()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !w.Done() {
		time.Sleep(10 * time.Millisecond)
	}

	require.True(t, w.Done(), "expected the worker to finish")
}
```

### bad/slog_only.go

```go
// Breaks a-slog-only: logging with fmt, log or the global slog logger (forbidigo).
// Catalog row a-slog-only (guards/go/catalog.md), source go.md log-style, ctx-scope.

package bad

import (
	"fmt"
	"log"
	"log/slog"
)

// Report logs how many items were processed.
func Report(n int) {
	fmt.Println("processed", n)
	log.Printf("processed %d", n)
	slog.Default().Info("processed", "count", n)
}
```

### bad/testing_testing.go

```go
// Breaks a-no-testing-testing: production code branches on testing.Testing (forbidigo).
// Catalog row a-no-testing-testing (guards/go/catalog.md), source go.md bb-setup.

package bad

import "testing"

// DataDir is where the store keeps its files.
func DataDir() string {
	if testing.Testing() {
		return "testdata"
	}
	return "/var/lib/app"
}
```

### bad/worker.go

```go
package bad

import "sync/atomic"

// Worker runs one job in the background.
type Worker struct{ done atomic.Bool }

// Start runs the job on its own goroutine.
func Start() *Worker {
	w := &Worker{}
	go w.done.Store(true)
	return w
}

// Done reports whether the job has finished.
func (w *Worker) Done() bool { return w.done.Load() }
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/clock/clock.go

```go
// Package clock is the one place that reads the real clock; the
// exclusion rule for paths under clock/ allows time.Now here only.
// Catalog row a-no-real-clock, source go.md clock-inject.
package clock

import "time"

// Clock tells the current instant.
type Clock interface {
	Now() time.Time
}

// System is the real clock.
type System struct{}

// Now returns the current instant in UTC.
func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is a clock stopped at one instant, for tests.
type Fixed time.Time

// Now returns the fixed instant.
func (f Fixed) Now() time.Time { return time.Time(f) }
```

### good/config.go

```go
package good

import "os"

// ReadName reads the name file in the working directory.
func ReadName() (string, error) {
	b, err := os.ReadFile("name.txt")
	return string(b), err
}

// EnterWorkDir is a CLI's -C flag. os.Chdir is forbidden in tests only,
// so production code may call it (scope check for a-no-os-chdir).
func EnterWorkDir(dir string) error {
	return os.Chdir(dir)
}
```

### good/ctx_todo.go

```go
// Passes a-ctx-todo: the caller passes ctx (forbidigo).
// Catalog row a-ctx-todo (guards/go/catalog.md), source go.md ctx-sources.

package good

import "context"

// Load fetches the user with id.
func Load(ctx context.Context, id string) (string, error) {
	return fetch(ctx, id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
```

### good/equal_error_test.go

```go
// Passes a-no-equalerror: the test checks the identity (forbidigo).
// Catalog row a-no-equalerror (guards/go/catalog.md), source go.md err-test-identity.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := good.Find("ada")

	require.ErrorIs(t, err, good.ErrNotFound, "expected not found")
}
```

### good/errors_unwrap.go

```go
// Passes a-no-errors-unwrap: compare with errors.Is (forbidigo).
// Catalog row a-no-errors-unwrap (guards/go/catalog.md), source go.md err-compare.

package good

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned when no user has the id.
var ErrNotFound = errors.New("not found")

// Find looks up a user; every id is unknown, so it always fails with
// ErrNotFound.
func Find(id string) error {
	return fmt.Errorf("load user %s: %w", id, ErrNotFound)
}

// IsNotFound matches ErrNotFound anywhere in the chain.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}
```

### good/handler_req_ctx_test.go

```go
// Passes a-handler-req-ctx: the request carries t.Context() (forbidigo).
// Catalog row a-handler-req-ctx (guards/go/catalog.md), source go.md test-ctx, test-http.

package good_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)

	good.Health(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code, "expected no content")
}
```

### good/health.go

```go
package good

import "net/http"

// Health answers that the service is up.
func Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
```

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

### good/os_chdir_test.go

```go
// Passes a-no-os-chdir: the test changes directory with t.Chdir (forbidigo).
// Catalog row a-no-os-chdir (guards/go/catalog.md), source go.md test-isolation.

package good_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestReadName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "name.txt"), []byte("ada"), 0o600), "expected the file to be written")
	t.Chdir(dir)

	got, err := good.ReadName()

	require.NoError(t, err, "expected the name to be read")
	require.Equal(t, "ada", got, "expected the name")
}
```

### good/real_clock.go

```go
// Passes a-no-real-clock: code takes a clock (forbidigo).
// Catalog row a-no-real-clock (guards/go/catalog.md), source go.md clock-inject.

// Package good is the compliant form of each bad/ file.
package good

import (
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good/clock"
)

// IsExpired reports whether deadline has passed.
func IsExpired(c clock.Clock, deadline time.Time) bool {
	return c.Now().After(deadline)
}

// Age is how long ago start was.
func Age(c clock.Clock, start time.Time) time.Duration {
	return c.Now().Sub(start)
}

// Remaining is how long until deadline.
func Remaining(c clock.Clock, deadline time.Time) time.Duration {
	return deadline.Sub(c.Now())
}
```

### good/real_clock_test.go

```go
package good_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good/clock"
	"github.com/stretchr/testify/require"
)

func TestIsExpired(t *testing.T) {
	now := clock.Fixed(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))

	got := good.IsExpired(now, time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC))

	require.True(t, got, "expected an hour-old deadline to have passed")
}
```

### good/sleep_in_tests_test.go

```go
// Passes a-no-sleep-in-tests: the test waits with require.Eventually (forbidigo).
// Its time.Now and time.Since measurement passes: clock-inject covers code under test, not the test.
// Catalog row a-no-sleep-in-tests (guards/go/catalog.md), source go.md clock-inject, test-eventually.

package good_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestWorker_Start(t *testing.T) {
	w := good.Start()
	t.Cleanup(w.Close)

	require.Eventually(t, w.Done, time.Second, time.Millisecond, "expected the worker to finish")
}

func TestWorker_Close(t *testing.T) {
	start := time.Now()
	w := good.Start()

	w.Close()

	require.Less(t, time.Since(start), time.Second, "expected the worker to close within a second")
}
```

### good/slog_only.go

```go
// Passes a-slog-only: log through the logger the caller hands over (forbidigo).
// Catalog row a-slog-only (guards/go/catalog.md), source go.md log-style, ctx-scope.

package good

import "log/slog"

// Report logs how many items were processed.
func Report(logger *slog.Logger, n int) {
	logger.Info("processed", "count", n)
}
```

### good/testing_testing.go

```go
// Passes a-no-testing-testing: the caller chooses the directory (forbidigo).
// Catalog row a-no-testing-testing (guards/go/catalog.md), source go.md bb-setup.

package good

// Store keeps its files in one directory.
type Store struct{ dir string }

// NewStore keeps files in dir; a test passes t.TempDir().
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir is where the store keeps its files.
func (s *Store) Dir() string { return s.dir }
```

### good/worker.go

```go
package good

import (
	"sync"
	"sync/atomic"
)

// Worker runs one job in the background.
type Worker struct {
	wg   sync.WaitGroup
	done atomic.Bool
}

// Start runs the job on its own goroutine.
func Start() *Worker {
	w := &Worker{}
	w.wg.Go(func() { w.done.Store(true) })
	return w
}

// Done reports whether the job has finished.
func (w *Worker) Done() bool { return w.done.Load() }

// Close waits for the job to finish.
func (w *Worker) Close() { w.wg.Wait() }
```
<!-- /generated:code-good -->

## Run notes

Both packages' tests pass (`go test ./...`): the guard is about form,
`bad/` works by luck (the sleep, the shared working directory).

### The exclusions do work

The same config with the `exclusions:` block removed, run on a copy of
`good/` plus a file `p/p.go` of known gaps (see below):

```text
good/clock/clock.go:17:40: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
func (System) Now() time.Time { return time.Now().UTC() }
                                       ^
good/config.go:14:9: use of `os.Chdir` forbidden because "use t.Chdir (go.md test-isolation)" (forbidigo)
	return os.Chdir(dir)
	       ^
p/p.go:13:9: use of `time.Now` forbidden because "take a clock (go.md clock-inject)" (forbidigo)
	now := time.Now
	       ^
3 issues:
* forbidigo: 3
```

So without the rules, the clock package and the production `os.Chdir`
are flagged; with them, `good/` is clean.

## Tried / didn't work

- **`slog.Info(...)` and the other package-level slog functions are not
  caught.** They log through the global logger without naming
  `slog.Default`; `p/p.go` above calls `slog.Info` and it is not in the
  output. The catalog row pairs this with `sloglint` `no-global: all`,
  which is not part of this block; adding `^slog\.(Debug|Info|Warn|Error|Log)(Context|Attrs)?$`
  to forbidigo works: on the same copy it reports
  ``p/p.go:11:2: use of `slog.Info` forbidden`` (not added here, as the
  catalog row names sloglint for it).
- **`fmt.Fprintln(os.Stderr, ...)` is not caught** by `^fmt\.Print`;
  forbidding `Fprint` would also flag a CLI writing its real output to
  `os.Stdout`, so it is left out.
- A function value (`now := time.Now`) is caught, not only a call.
- Exclusions match the message text, which holds both the forbidden
  name and the `msg`. A `msg` that named a function another exclusion
  matches (say "use time.Sleep" on the `time.Now` pattern) would be
  excluded by the wrong rule, so no `msg` here names `time.Now`,
  `time.Sleep`, `os.Chdir` or `testing.Testing`.
