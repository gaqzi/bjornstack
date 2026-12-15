# conv-xxx-context

A go/analysis analyzer that reports an exported `Xxx` beside an
exported `XxxContext` when `Xxx` is not a deprecated one-line call of
`XxxContext(context.Background(), ...)`. Catalog row
`c-ctx-retrofit`, unlocked by convention `v-xxx-context`
("Conventions that unlock guards", rank 9), in
`docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **ctx-retrofit**, under "Context": a
retrofit adds `XxxContext(ctx, ...)` beside the old `Xxx`. The
naming is already in go.md; no other guard branch checks it. The name
pair marks where a retrofit happened.

## Rule enforced

`languages/go.md`, rule **ctx-retrofit**, under "Context": "keep the
old function working by calling the new one with
`context.Background()`, and mark the old one deprecated"
(`strategies/grow-dont-break.md` steps 3 and 5).

## What it reports

For every exported function, and every exported method keyed by its
receiver's base type, named `Xxx` where the same package (or the same
receiver type) has an exported `XxxContext`:

- a doc comment with no paragraph starting `Deprecated: `;
- a body that is not exactly one statement, a call or a `return` of a
  call, to that `XxxContext` with `context.Background()` as its
  first argument.

## Protocol handoff

- **Convention:** Retrofit ctx onto an exported `Xxx` by adding
  `XxxContext(ctx, ...)` beside it, under exactly that name, and turn
  `Xxx` into a deprecated one-statement call of
  `XxxContext(context.Background(), ...)`.

  ```go
  // Fetch gets url.
  //
  // Deprecated: Use FetchContext.
  func Fetch(url string) ([]byte, error) {
  	return FetchContext(context.Background(), url)
  }
  ```

- **Rule ids:**
  - c-ctx-retrofit: `languages/go.md` ctx-retrofit § Pattern mappings >
    Context.
- **Guard covers:**
  - c-ctx-retrofit: for every exported `Xxx` (function, or method on
    the same receiver type) with an exported `XxxContext`, a doc with
    no `Deprecated: ` paragraph, or a body that is not one call of
    `XxxContext` with `context.Background()` first.
- **Protocol keeps:**
  - c-ctx-retrofit: whether to retrofit or change in place (every
    caller yours, or no outside callers); the arguments after
    `context.Background()`; retrofits under other names (`FetchCtx`);
    an unrelated pair that shares the names, by
    `//nolint:ctxretrofit // <why>`.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/conv-xxx-context ./bad/...
go run ./cmd/conv-xxx-context ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-xxx-context/bad/fetch.go:30:6: Get has GetContext beside it but no Deprecated: paragraph in its doc (ctx-retrofit)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-xxx-context/bad/fetch.go:30:6: Get must be one statement calling GetContext(context.Background(), ...) (ctx-retrofit)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-xxx-context/bad/fetch.go:51:17: Head must be one statement calling HeadContext(context.Background(), ...) (ctx-retrofit)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/conv-xxx-context/analyzer`.

## Known false positives and negatives

- False positive: an unrelated pair that happens to share the names
  (`Watch` and a `WatchContext` that watches a context) is reported.
  Rename one, or `//nolint:ctxretrofit // <why>`.
- False negative: the arguments after `context.Background()` are not
  checked; `Fetch(url)` calling `FetchContext(context.Background(),
  "other")` passes.
- False negative: a retrofit under another name (`FetchCtx`,
  `FetchWithContext`) is not paired. The convention's name is what
  makes the pair findable.
- False negative: the second case of ctx-retrofit, every caller yours
  (add the new form, move every caller, remove the old), and the skip
  for functions with no outside callers, are not checked. Whether to
  retrofit or change in place stays judgment, as the catalog row says.
- A method pairs only with a method of the same receiver base type,
  so `Server.Do` and `Client.DoContext` are not a pair.

## Tried / didn't work

- The first version looped over a map of functions, so the reports
  came out in map order (`Head` before `Get` in the first run on
  `bad/`). It now sorts them by source position.
- `Deprecated:` inside a paragraph (`// Load loads. Deprecated: Use
  LoadContext.`) is not recognised by go doc or gopls as a
  deprecation, so the analyzer does not accept it either; the testdata
  pins that case.
- The analyzer's `Name` is `ctxretrofit`, also the `//nolint` id.
