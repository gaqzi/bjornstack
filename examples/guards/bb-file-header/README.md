# bb-file-header

A go/analysis analyzer that reports a black-box test file with no
header comment, or with a header that touches the `package` clause and
so becomes the package doc comment. Catalog row `b-bb-file-header`,
build order 27, in `docs/guards/go-catalog.md`.

## Rule enforced

`languages/go.md`, rule **bb-file-header**, under "Black-box tests": a
black-box test file starts with a comment saying where its cases went
and why the file is small; a blank line separates the comment from the
`package` clause, so it is not the package's doc comment.

## What it reports

In `_test.go` files of a package whose import path (with a trailing
`_test` dropped) matches `-pkg`, by default `(^|/)test(/|$)`, the root
`test/` directory of bs-o3yj:

- a comment group attached to the `package` clause (`ast.File.Doc`
  is set): "the header comment is the package doc comment";
- no comment group before `package` other than `//go:build` lines:
  "black-box test file has no header comment".

Files outside the black-box path, and non-test files inside it (such as
helpers), are not judged.

## Protocol handoff

- **Rule ids:**
  - b-bb-file-header: `languages/go.md` bb-file-header § Pattern
    mappings > Black-box tests.
- **Guard covers:**
  - b-bb-file-header: a `_test.go` file under the black-box path
    (`test/` by default, `-pkg` to change it) with no header comment
    before `package`, or with one touching `package` so it becomes the
    package doc.
- **Protocol keeps:**
  - b-bb-file-header: what the header says (where the cases went and
    why the file is small), since any comment passes; a black-box path
    other than `test/` unless `-pkg` is set.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/bb-file-header ./bad/...
go run ./cmd/bb-file-header ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/bb-file-header/bad/test/checkout_test.go:1:1: the header comment is the package doc comment: put a blank line between it and the package clause (bb-file-header)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/bb-file-header/bad/test/refund_test.go:1:1: black-box test file has no header comment saying where its cases went and why it is small (bb-file-header)
exit status 3
```

Output on `good/`: nothing, exit code 0. `good/cart/cart_test.go` has
no header and is not reported, since it is outside `test/`.

`go test ./analyzer/...` prints `ok  	example.com/guards/bb-file-header/analyzer`.

## Known false positives and negatives

- False negative: any comment counts. Whether it says where the cases
  went and why the file is small stays with review.
- False negative: a black-box path other than `test/` is not seen
  unless `-pkg` is set, such as `-pkg '(^|/)e2e(/|$)'`.
- False positive: a unit-test package that happens to be named `test`
  or to sit under a `test/` directory (such as `internal/test/...`) is
  judged as black-box.
- `go doc` skips `_test.go` files, so a header that becomes the doc
  comment shows nowhere today; the rule still keeps it apart, and the
  analyzer reports it from `ast.File.Doc`.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("bbfileheader", New)`, list the module in
`.custom-gcl.yml`, enable `bbfileheader` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- Not tried, chosen against: scoping by the file's absolute path
  (`/test/` in the filename). A checkout under any directory named
  `test`, such as `~/test/repo`, would make every file black-box;
  scoping by import path avoids that.
- The catalog's "first comment group ends at least two lines before
  `package`" test is the same as `ast.File.Doc == nil` for gofmt'd
  code, and the parser already computes it; the analyzer uses that.
  A `//go:build` group alone is not a header (testdata
  `build_test.go`).
- Not tried, chosen against: a script (`grep` over
  `test/**/*_test.go`), the catalog's other option. It needs
  its own parser for build lines and block comments; the analyzer gets
  both from `go/parser`.
