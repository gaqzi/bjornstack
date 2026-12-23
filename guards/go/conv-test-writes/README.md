# conv-test-writes

Kind: analyzer
Status: works
Summary: tests write only under `t.TempDir()` or `t.ArtifactDir()` (false positives on the standard library, per its README)

The guard that convention **v-test-writes** unlocks: rank 15 under
"Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-test-artifacts`.
Result: **works** on its examples; on the standard library most
reports are false positives where the path's origin is out of the
analyzer's reach (see the measurement). Mechanism: a go/analysis
analyzer, as the catalog names, with analysistest tests and a
singlechecker, laid out as `guards/no-test-logic`.

## The convention

A test writes files only under `t.TempDir()` or `t.ArtifactDir()`:

```go
dir := t.ArtifactDir()
os.WriteFile(filepath.Join(dir, "render.html"), out, 0o600)
```

## Rule enforced

- `languages/go.md`, rule **test-artifacts**, under `## Tooling`: a
  file a test writes for a person to inspect after the run goes in
  `t.ArtifactDir()` (Go 1.26), not an ad-hoc path or the repository.
  The convention widens it to every file a test writes, so that
  whether a file is "for a person" stops being the question; which of
  the two directories it goes in stays judgment.

## What it reports

In `_test.go` files, a call of `os.WriteFile`, `os.Create`,
`os.MkdirAll`, or `os.OpenFile` with a flag that can write (a constant
with `O_WRONLY`, `O_RDWR`, `O_CREATE`, `O_APPEND` or `O_TRUNC`, or any
flag that is not a constant), whose path is not scoped. A path is
scoped when the analyzer can show that it is at or below the test's own
directory. It follows, alone or combined:

- `t.TempDir()` or `t.ArtifactDir()` on any `testing` type (`T`, `B`,
  `F`, `TB`);
- `filepath.Join` or `path.Join` of a scoped first argument. A constant
  `..` climbs; an element that is not a constant counts as one level
  down;
- a string concatenation that starts with a scoped value;
- `filepath.Dir` or `path.Dir` of a path at least one level below the
  test's directory. A `Dir` that climbs above it, as
  `filepath.Dir(t.TempDir())`, is reported;
- the path result of `filepath.EvalSymlinks` of a scoped path;
- a variable or a struct or suite field, when every assignment in the
  package's test files is scoped (a composite-literal key counts as
  one). A table case's field is a field: a table whose every entry is
  scoped passes. Fields declared outside the test files are not
  followed;
- each result of a helper in the test files, judged by itself, when
  every `return` gives a scoped path for it;
- a parameter of a helper, when every call passes a scoped argument,
  also in a call that ends in `args...` (the variadic parameter itself
  is not followed). A helper with no call site, one used as a value,
  and a method of an interface its receiver type implements (an
  interface the package names or takes as a parameter type) leave
  their parameters unscoped; the type's other methods are followed;
- a parameter of a func literal kept in a variable or a struct field
  declared in a test file, or written in a map or slice literal that a
  `range` statement goes over, when that variable or field is only ever
  called and every call passes a scoped argument. A literal that is
  passed on or returned is not followed;
- values that feed each other, such as a field that a call passes back
  into the parameter that set it, when every source from outside the
  loop is scoped. A value with no source but itself is not scoped.

So a captured `dir` in a `t.Run` closure, `s.dir = s.T().TempDir()` in
`SetupSuite`, `writeFile(t, path, text)` called only with temp paths
and `logPath(t)` pass, and one reassigned, called or returned with
`"testdata"` does not. A value whose origin the analyzer cannot see is
reported.

The analyzer does not read nolint comments itself. A golden helper's
`-update` write (the catalog's allowed case) takes
`//nolint:testwrites`, which `check` and the multichecker
`bin/bs-guards-go` honour, as golangci-lint does when the analyzer runs
as a plugin; `bin/test-writes` on its own still reports the line.

## Protocol handoff

- **Convention:** Write files from a test only under `t.TempDir()`, or
  under `t.ArtifactDir()` when a person is to inspect them after the
  run; a golden helper's `-update` write takes
  `//nolint:testwrites // <why>`.

  ```go
  dir := t.ArtifactDir()
  os.WriteFile(filepath.Join(dir, "render.html"), out, 0o600)
  ```

- **Rule ids:**
  - c-test-artifacts: `languages/go.md` test-artifacts § Tooling.
- **Guard covers:**
  - c-test-artifacts: in `_test.go` files, `os.WriteFile`, `os.Create`,
    `os.MkdirAll` and a writing `os.OpenFile` whose path does not come,
    through variables, fields, helpers, `Join`, `Dir`, `EvalSymlinks`
    or `+`, from `TempDir()` or `ArtifactDir()`.
- **Protocol keeps:**
  - c-test-artifacts: which of the two directories a file belongs in;
    other writers (`os.Mkdir`, `os.CreateTemp("", ...)`, `os.Rename`,
    `exec.Command`) and writes by production code a test calls; paths
    held in a slice or used after `t.Chdir(t.TempDir())`, which are
    reported and take nolint when scoped.

<!-- generated:run -->
## Run

Catalog rows: [c-test-artifacts](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./analyzer/...
$ go build -o bin/test-writes ./cmd/test-writes
$ bin/test-writes ./bad/...
$ bin/test-writes ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/test-writes ./bad/...
./bad/render_test.go:21:21: os.WriteFile in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)
./bad/render_test.go:26:21: os.MkdirAll in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)
./bad/render_test.go:28:12: os.Create in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)
./bad/render_test.go:44:21: os.WriteFile in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)
(exit status 3)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./analyzer/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-writes/analyzer
(exit status 0)
```

```
$ bin/test-writes ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/render.go

```go
// Package bad renders a report; its tests write where they should not.
package bad

import "fmt"

// Render returns the report page for a total in cents.
func Render(totalCents int) []byte {
	return fmt.Appendf(nil, "<p>total %d.%02d</p>\n", totalCents/100, totalCents%100)
}
```

### bad/render_test.go

```go
// Breaks c-test-artifacts (guards/go/catalog.md, v-test-writes):
// the tests write files to the repository, to an ad-hoc /tmp path, and
// through a helper that returns a relative path on one branch, not
// under t.TempDir() or t.ArtifactDir().
// Source: languages/go.md test-artifacts.
package bad_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/bad"
)

func TestRender_WritesPageForInspection(t *testing.T) {
	out := bad.Render(12500)

	require.NoError(t, os.WriteFile("render.html", out, 0o600), "expected to write the page")
}

func TestRender_KeepsRunsUnderTmp(t *testing.T) {
	dir := filepath.Join(os.TempDir(), "render-runs")
	require.NoError(t, os.MkdirAll(dir, 0o700), "expected to create the run dir")

	f, err := os.Create(filepath.Join(dir, t.Name()+".html"))

	require.NoError(t, err, "expected to create the page file")
	require.NoError(t, f.Close(), "expected to close the page file")
}

func logPath(t *testing.T, scoped bool) string {
	t.Helper()

	if scoped {
		return filepath.Join(t.TempDir(), "log.jsonl")
	}
	return "log.jsonl"
}

func TestRender_WritesThroughAHelperWithAnUnscopedBranch(t *testing.T) {
	require.NoError(t, os.WriteFile(logPath(t, true), bad.Render(12500), 0o600), "expected to write the page")
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/render.go

```go
// Package good renders a report; its tests write only under the test's
// own directories.
package good

import "fmt"

// Render returns the report page for a total in cents.
func Render(totalCents int) []byte {
	return fmt.Appendf(nil, "<p>total %d.%02d</p>\n", totalCents/100, totalCents%100)
}
```

### good/render_test.go

```go
// Passes c-test-artifacts (v-test-writes): the page for a person goes in
// t.ArtifactDir(), scratch files in t.TempDir(), also through a helper
// that returns a path under it.
// Source: languages/go.md test-artifacts.
package good_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/good"
)

func TestRender_WritesPageForInspection(t *testing.T) {
	out := good.Render(12500)

	require.NoError(t, os.WriteFile(filepath.Join(t.ArtifactDir(), "render.html"), out, 0o600), "expected to write the page")
}

func TestRender_RoundTripsThroughAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "render.html")
	require.NoError(t, os.WriteFile(path, good.Render(12500), 0o600), "expected to write the page")

	got, err := os.ReadFile(path)

	require.NoError(t, err, "expected to read the page back")
	require.Equal(t, "<p>total 125.00</p>\n", string(got), "expected the page to survive the round trip")
}

func TestRender_a_page_is_written_into_a_new_directory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pages", "render.html")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700), "expected to create the page's directory")

	require.NoError(t, os.WriteFile(path, good.Render(12500), 0o600), "expected to write the page")
}

func TestRender_a_page_is_written_under_the_resolved_directory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err, "expected to resolve the test's directory")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "render.html"), good.Render(12500), 0o600), "expected to write the page")
}

func logPath(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "log.jsonl")
}

func TestRender_WritesThroughAScopedHelper(t *testing.T) {
	require.NoError(t, os.WriteFile(logPath(t), good.Render(12500), 0o600), "expected to write the page")
}
```
<!-- /generated:code-good -->

## Run notes

`go test ./analyzer/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-test-writes/analyzer`.

Running `go test ./bad/...` once, while building the example, left
`bad/render.html` in the source tree and `/tmp/render-runs/` behind,
which is the failure the rule exists for; both were deleted.

`go test ./good/...` passes.

## Measured on the standard library

This was measured before the guard followed `filepath.Dir`,
`EvalSymlinks`, several results, `args...`, func literals and values
that feed each other. The same trees on Go 1.27.4 now give 82 reports;
they are not sorted anew.

`test-writes` over `archive/...`, `compress/...`, `encoding/...`,
`go/...`, `image/...`, `os/...`, `path/...`, `text/...`, `html/...`,
`io/...` (Go 1.27.5, 14 s): 90 reports (46 `WriteFile`, 18 `OpenFile`,
16 `Create`, 10 `MkdirAll`). Sorted by the enclosing function, by grep
on its text:

- 11 in a function with an `-update` flag (golden rewrites, as in
  `go/printer/printer_test.go:114`): true hits, each takes the nolint.
- 13 in `Example` functions that write to the working directory (such
  as `image/png/example_test.go:64`, `os.Create("image.png")`): true
  hits.
- 11 after `t.Chdir(t.TempDir())`, writing to a relative path (such as
  `path/filepath/path_test.go:1812`): false positives.
- 13 in helpers that take the directory as a parameter: false
  positives when the caller passes a temp dir, which is how the
  standard library writes them.
- 42 in tests whose path comes through a value the analyzer does not
  follow: a table field, a loop variable, `f.Name()` of a file made in
  a temp dir (`os/root_test.go:419`, `os/error_test.go:167`). The six
  spot-checked were all false positives.

## Known false positives and negatives

- False positive: a relative path after `t.Chdir(t.TempDir())` (11 in
  the sample). Following `t.Chdir` would remove these.
- False positive: a path held in a slice, or cut out of a string.
- False negative: a Join element that is not a constant counts as one
  level down, though it can be empty or `..`.
- False negative: a concatenation that extends the last name
  (`dir + ".bak"`) passes, though the file is beside `dir` and not in
  it.
- False negative: a variable that a `range` statement assigns records
  no source from it, so one that starts scoped stays scoped.
- False negative: other writers (`os.Mkdir`, `os.CreateTemp("", ...)`,
  `os.MkdirTemp`, `os.Rename`, `os.Symlink`, `io/ioutil.WriteFile`,
  `exec.Command` that writes) are not checked; the catalog lists four.
- False negative: a file written by production code a test calls is
  not seen; only calls in `_test.go` files are.
- `os.OpenFile` flags are compared against the `os.O_*` values of the
  machine the analyzer was built on. `O_WRONLY` and `O_RDWR` agree
  across platforms, `O_CREATE`, `O_APPEND` and `O_TRUNC` do not
  (darwin differs from linux), so a flag with only those bits can be
  misjudged when the analyzer is built for another OS than the code.

## Tried / didn't work

- Running the analyzer over the whole standard library with its tests
  (`test-writes std`) was killed after 5.5 minutes; the measurement
  uses the ten trees above instead.
