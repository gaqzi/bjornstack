# revive

Five revive rules: deep-exit, dot-imports, context-as-argument,
context-keys-type and exported (doc comments and stutter) (catalog build
order 7, rows a-deep-exit, a-dot-import, a-ctx-first, a-ctx-key-type,
a-doc-exported, a-stutter in `docs/guards/go-catalog.md`).

## Rules it enforces

| bad/ file | revive rule | Rule (path, heading, id) |
|---|---|---|
| `deep_exit.go` | deep-exit | `languages/go.md`, "Packages and layout", **layout-cmd**; "Unit tests and coordinators", **fail-loud** |
| `dot_imports_test.go` | dot-imports | `languages/go.md`, "Go style", **no-dot-import** |
| `context_as_argument.go` | context-as-argument | `languages/go.md`, "Context", **ctx-per-call** |
| `context_keys_type.go` | context-keys-type | `languages/go.md`, "Context", **ctx-scope** |
| `exported_doc.go` | exported | `languages/go.md`, "Unit tests and coordinators", **doc-comments**; `strategies/say-it-once.md` **leave-documented-names** |
| `exported_stutter.go` | exported (stutter) | `languages/go.md`, "Packages and layout", **pkg-naming**; `strategies/domain-first-packaging.md` **exports-extend-package-name** |

## Protocol handoff

- **Rule ids:**
  - a-deep-exit: `languages/go.md` layout-cmd § Pattern mappings >
    Packages and layout; fail-loud § Pattern mappings > Unit tests and
    coordinators.
  - a-dot-import: `languages/go.md` no-dot-import § Go style.
  - a-ctx-first: `languages/go.md` ctx-per-call § Pattern mappings >
    Context.
  - a-ctx-key-type: `languages/go.md` ctx-scope § Pattern mappings >
    Context.
  - a-doc-exported: `languages/go.md` doc-comments § Pattern mappings >
    Unit tests and coordinators; `strategies/say-it-once.md`
    leave-documented-names § Say It Once.
  - a-stutter: `languages/go.md` pkg-naming § Pattern mappings >
    Packages and layout; `strategies/domain-first-packaging.md`
    exports-extend-package-name § Domain-First Packaging.
- **Guard covers:**
  - a-deep-exit: `os.Exit` and `log.Fatal` outside `main`, `init` and
    `TestMain`.
  - a-dot-import: every `import .`, test files included.
  - a-ctx-first: a ctx that is not the first parameter, after a
    `*testing.T`, `*testing.B` or `testing.TB`.
  - a-ctx-key-type: a built-in type used as a ctx key.
  - a-doc-exported: an exported name with no doc comment.
  - a-stutter: an export that repeats its package name.
- **Protocol keeps:**
  - a-deep-exit: nothing.
  - a-dot-import: nothing.
  - a-ctx-first: nothing.
  - a-ctx-key-type: nothing; the unexported-key half is
    b-ctx-key-unexported.
  - a-doc-exported: nothing for presence; what the doc says is
    c-doc-content.
  - a-stutter: nothing.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/context_as_argument.go:9:23: context-as-argument: context.Context should be the first parameter of a function (revive)
func Fetch(id string, ctx context.Context) error {
                      ^
bad/context_keys_type.go:10:9: context-keys-type: should not use basic type string as key in context.WithValue (revive)
	return context.WithValue(ctx, "user", user)
	       ^
bad/deep_exit.go:15:3: deep-exit: calls to log.Fatal only in main() or init() functions (revive)
		log.Fatal(err)
		^
bad/dot_imports_test.go:7:2: dot-imports: should not use dot imports (revive)
	. "strings"
	^
bad/exported_doc.go:7:1: exported: exported function Undocumented should have comment or be unexported (revive)
func Undocumented() {}
^
bad/exported_stutter.go:8:6: exported: type name will be used as bad.BadMessage by other packages, and that stutters; consider calling this Message (revive)
type BadMessage struct{}
     ^
6 issues:
* revive: 6
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- context-as-argument with no arguments reports a test helper
  `func seed(t *testing.T, ctx context.Context)`: "context.Context
  should be the first parameter of a function". The config therefore sets
  `allow-types-before: "*testing.T,*testing.B,testing.TB"`;
  `good/context_helper_test.go` shows the accepted form. This is an
  addition to the catalog row.
- deep-exit allows `os.Exit` in `TestMain`, but reports it in any other
  function, test files included (a helper in `_test.go` calling
  `os.Exit(2)` was reported).
- revive `flag-parameter` (catalog a-mode-flags, not enabled here) was
  tried against the go.md **func-options** form
  `func WithFailFast(enable bool) Option { return func(c *Config) { c.failFast = enable } }`:
  it is *not* reported, because the bool is assigned, not branched on.
  It only reported `func Mode(verbose bool)` whose body does
  `if verbose`. The catalog's worry that options need nolint did not
  show for this form.
- Each example file has a blank line between its header comment and
  `package`, and `doc.go` holds the package comment; otherwise the header
  comment becomes the package comment and revive's package-comments
  check fires (it is not enabled here, but is in revive's defaults).
- staticcheck's ST1001 and SA1029 cover dot-imports and string ctx keys
  as well (catalog rows a-dot-import, a-ctx-key-type); revive alone was
  run here.
