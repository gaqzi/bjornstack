# usetesting-containedctx

usetesting reports `context.Background()` and `context.TODO()` in tests,
where `t.Context()` belongs; containedctx reports a struct that stores a
`context.Context` (catalog build order 9, rows a-test-ctx and
a-ctx-not-stored in `docs/guards/go-catalog.md`).

## Rules it enforces

- `languages/go.md`, heading "Unit tests and coordinators", rule
  **test-ctx**, and heading "Context", rule **ctx-sources**: tests take
  ctx from `t.Context()`, not `Background`/`TODO`.
- `languages/go.md`, heading "Context", rule **ctx-per-call**: ctx is
  the first parameter of each call and is never stored in a struct,
  except a value built inside one call to fit an interface that cannot
  take a ctx. `good/containedctx.go` shows that exception with
  `//nolint:containedctx // <why>`; nolintlint (as on
  `guards/nolint-reason`) is enabled so the escape hatch must name the
  linter and a reason.

## Protocol handoff

- **Rule ids:**
  - a-test-ctx: `languages/go.md` test-ctx § Pattern mappings > Unit
    tests and coordinators; ctx-sources § Pattern mappings > Context.
  - a-ctx-not-stored: `languages/go.md` ctx-per-call § Pattern mappings
    > Context.
- **Guard covers:**
  - a-test-ctx: `context.Background()` and `context.TODO()` in a test
    function or a func literal inside one.
  - a-ctx-not-stored: every struct with a `context.Context` field.
- **Protocol keeps:**
  - a-test-ctx: a `_test.go` helper with no `t` in scope that returns
    `context.Background()`.
  - a-ctx-not-stored: whether a stored ctx is the one allowed per-call
    adapter, taken by nolint.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/containedctx.go:10:2: found a struct that contains a context.Context field (containedctx)
	ctx  context.Context
	^
bad/context_background_test.go:15:22: context.Background() could be replaced by t.Context() in TestFetchBackground (usetesting)
	if err := bad.Fetch(context.Background()); err != nil {
	                    ^
bad/context_todo_test.go:15:22: context.TODO() could be replaced by t.Context() in TestFetchTODO (usetesting)
	if err := bad.Fetch(context.TODO()); err != nil {
	                    ^
3 issues:
* containedctx: 1
* usetesting: 2
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- With usetesting enabled and no settings, golangci-lint 2.16.0 reports
  nothing on `bad/` ("0 issues."): `context-background` and
  `context-todo` are off by default, so the settings must be explicit,
  as the catalog row says.
- usetesting reported `context.Background()` inside a func literal in a
  test, but not in a `_test.go` helper with no `t` in scope, such as
  `func newCtx() context.Context { return context.Background() }`.
- usetesting's `os-chdir` and `os-setenv` options belong to the
  catalog's a-no-os-chdir row, which is part of the forbidigo pack built
  on another branch; they are not enabled here.
- containedctx has no settings; the per-call adapter exception takes a
  nolint comment each time.
