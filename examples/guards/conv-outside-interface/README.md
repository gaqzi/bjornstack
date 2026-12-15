# conv-outside-interface

Guards for the convention **v-outside-interface**: an exported
interface that is one of iface-consumer's exceptions (the product, a
run-time choice, an import-cycle break) carries `//bs:implemented-outside`
in its doc comment, and every other interface is a consumer's. One
go/analysis analyzer checks c-iface-consumer; a small command compares
marked interfaces against a baseline tree for c-iface-grow.

Convention: `docs/guards/go-catalog.md`, section "Conventions that
unlock guards", subsection "v-outside-interface" (rank 11). It is a
proposal the owner has not decided.

## Rules enforced

| Tool | Catalog row | Rule (path, heading) |
|---|---|---|
| `ifaceconsumer` analyzer (`cmd/outside-interface`) | c-iface-consumer | `languages/go.md` iface-consumer, "Interfaces" |
| `cmd/ifacegrow` | c-iface-grow | `languages/go.md` iface-grow, "Go pitfalls"; `strategies/grow-dont-break.md` |

## What each reports

`ifaceconsumer`, in non-test files:

- an exported, unmarked interface with methods that a type declared in
  the same package implements (value or pointer receiver);
- an exported function or method with a result whose type is an
  unmarked named interface declared in this package or, when the
  driver reports the module, another package of the same module.
  `error`, the standard library's and other modules' interfaces pass:
  they cannot carry the marker. Whether an interface from another
  package is marked arrives as an object fact;
- a method declared in an unexported, unmarked interface that no
  selector in the package's non-test files reaches (a call or a method
  value through the interface, or through one that embeds it);
- a marker on a type that is not an interface, and a marker in no type
  doc comment (a blank line before the declaration detaches it).

`ifacegrow -baseline <dir> -current <dir> [packages]` loads the
packages in both trees, pairs them by directory relative to each root,
and reports every method of a marked interface in the current tree
that the same-named interface in the baseline lacks. A marked interface
or package new since the baseline passes. In CI the baseline is a
checkout of the last release tag (`git worktree add <dir> <tag>`); here
it is `bad/testdata/release` and `good/testdata/release`, which `./...`
skips because they are under `testdata`.

## Protocol handoff

- **Convention:** Mark an exported interface that other code implements
  (the product, a run-time choice, an import-cycle break) with
  `//bs:implemented-outside` in its doc comment. Every unmarked
  interface belongs to its consumer: the implementing package returns
  its concrete type, and a consumer interface lists only the methods its
  package calls.

  ```go
  // Sink receives exported records. Exporters in other modules
  // implement it.
  //
  //bs:implemented-outside
  type Sink interface {
  	Write(ctx context.Context, r Record) error
  }
  ```

- **Rule ids:**
  - c-iface-consumer: `languages/go.md` iface-consumer § Pattern
    mappings > Interfaces.
  - c-iface-grow: `languages/go.md` iface-grow § Go pitfalls;
    `strategies/grow-dont-break.md` add-new-alongside-old § Grow Don't
    Break.
- **Guard covers:**
  - c-iface-consumer: an unmarked exported interface its own package
    implements; an exported function returning an unmarked interface of
    this module; an unexported interface method its package never calls.
  - c-iface-grow: a method added to a marked interface since the
    baseline (the last release), by name.
- **Protocol keeps:**
  - c-iface-consumer: placing the marker (whether the interface really
    is the product, a run-time choice or a cycle break); declaring the
    interface when the coordinator test first needs it; looking for
    smaller interfaces past three methods. Unguarded: returning a
    standard-library or other module's interface, an unexported
    function returning an interface, and an interface value in an
    exported struct field.
  - c-iface-grow: placing the marker; changed signatures and renames,
    left to a-apidiff. Unguarded: a moved or renamed package or
    interface, and a marker removed in the same change that grows the
    interface.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/outside-interface ./bad/...
go run ./cmd/outside-interface ./good/...
go run ./cmd/ifacegrow -baseline bad/testdata/release -current bad ./...
go run ./cmd/ifacegrow -baseline good/testdata/release -current good ./...
```

Output of `outside-interface` on `bad/` (verbatim; `go run` exits 1,
the checker exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-outside-interface/bad/export/export.go:21:6: exported interface Sink is implemented by fileSink in its own package: return the concrete type and let consumers declare the interface, or mark it //bs:implemented-outside (ifaceconsumer)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-outside-interface/bad/export/export.go:37:30: NewFileSink returns interface Sink, which is not marked //bs:implemented-outside: return the concrete type (ifaceconsumer)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483995cfd45d0f98/examples/guards/conv-outside-interface/bad/export/export.go:45:2: method Sleep of consumer interface clock is never called through it in this package: drop it from the interface (ifaceconsumer)
exit status 3
```

Output of `ifacegrow` on `bad/` (verbatim; exit 1):

```
bad/plugin: interface Exporter gained method Flush; it is marked //bs:implemented-outside, so add a new interface instead (ifacegrow)
exit status 1
```

On `good/` both print nothing and exit 0. `good/export` returns
`*FileSink` and keeps `clock` to the one method it calls; `good/plugin`
leaves the marked `Exporter` as released and adds a marked `Flusher`
that embeds it.

`go test ./analyzer/...` prints
`ok  	example.com/guards/conv-outside-interface/analyzer`. The analyzer
test runs on `analyzer/testdata/mod`, a module (`example.com/m`), so
`pass.Module` is set and the same-module case is exercised; it also
pins the facts (`// want Sink:"implemented-outside"`). In that module
`user.Pick` returns `sink.Picker`, marked in another package: if the
fact did not cross, it would be an unexpected diagnostic. Removing the
`// want` on `testdata/mod/user/user.go:7` made the test fail with
"unexpected diagnostic: Wrap returns interface sink.Store". `TestGrown`
is a table test of the pure comparison behind `ifacegrow`.

## Known false positives and negatives

- False negative: the return check skips interfaces from other modules
  and the standard library (`func Open() io.Reader` passes), because
  they cannot be marked; `ireturn` would report them. When the driver
  gives no module (`pass.Module` is nil, which go/analysis allows),
  only the package's own interfaces are checked.
- False negative: unexported functions returning an interface are not
  checked, nor are interface values in exported struct fields.
- False positive: a type in the package that implements an exported
  interface by accident (a `Name() string` method meeting `Namer`)
  reports the interface. Marking it, or moving it to its consumer, is
  the fix the rule asks for anyway.
- `checkUncalled` counts only the package's non-test files: a method
  called only from tests is reported, which is the rule (an interface
  lists the methods the package calls). A method reached only through
  reflection or a generic type parameter's constraint is reported too.
- `ifacegrow` pairs packages by directory, so a moved or renamed
  package, or a renamed interface, reads as new and passes; a method
  whose signature changed but whose name stayed is not reported
  (`apidiff`, a-apidiff, catches that break). It reads the marker from
  the current tree only, so removing the marker in the same change lets
  the interface grow.
- The catalog names `apidiff` for c-iface-grow; `ifacegrow` compares
  method names directly instead, which needs no `golang.org/x/exp`
  dependency and needs no exported-API filter.

## Tried / didn't work

- The first `markers` match compared the whole comment text with the
  marker, so `//bs:implemented-outside // want ...` in the testdata did
  not count as a marker and was reported as detached instead of "not an
  interface". It now accepts the marker followed by a space and any
  text.
- A first draft of the return report qualified other packages by import
  path (`example.com/m/sink.Store`); it now uses the package name.
- Not tried here, carried over from `../conv-role-directives/README.md`:
  the analyzer exports and imports only its own fact type, which is the
  case go/analysis supports, so no result-copying was needed; and in
  golangci-lint this analyzer would be its own module plugin, named
  `ifaceconsumer`, which is also its nolint id. `ifacegrow` is not an
  analyzer and runs as its own CI step.
