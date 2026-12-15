# ctx-keys: unexported ctx key types, context.Background only at the roots

Catalog build-order entry 25 (`docs/guards/go-catalog.md`, list b,
b-ctx-key-unexported and b-ctx-background, "add `contextcheck`"): one
go/analysis analyzer run through `singlechecker`, plus golangci-lint's
`contextcheck` for the half of ctx-sources it already covers.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-ctx-key-unexported | the key passed to `context.WithValue` has an unexported type declared in the calling package | `languages/go.md` ctx-scope, under "Context" |
| b-ctx-background | `context.Background()` only in `main` of package main, `init`, `TestMain`, and a function whose doc has a `Deprecated:` paragraph (the old form kept by an `XxxContext` retrofit) | `languages/go.md` ctx-sources and ctx-retrofit, under "Context" |
| contextcheck | a function that has a ctx does not pass a fresh one on | same, ctx-sources ("takes ctx from its caller") |

Files:

- `ctxkeys/ctxkeys.go`: the analyzer; calls are resolved through
  `types.Info`, so an aliased `context` import is seen too.
- `cmd/ctxkeys/main.go`, `check.sh`: run it with `go run`.
- `.golangci.yml`: v2, only `contextcheck` enabled.
- `bad/auth`: an exported key type, and a key type from `bad/keys`.
- `bad/store`: `context.Background()` in a function with a ctx, and in
  a package-level var a ctx-less function uses.
- `good/`: an unexported `principalKey` with `WithPrincipal` and
  `Principal`; `LoadContext` plus a deprecated `Load` shim; `main` and
  `TestMain` starting from `context.Background()`.

## Protocol handoff

- **Rule ids:**
  - b-ctx-key-unexported: `languages/go.md` ctx-scope § Pattern
    mappings > Context.
  - b-ctx-background: `languages/go.md` ctx-sources and ctx-retrofit §
    Pattern mappings > Context.
- **Guard covers:**
  - b-ctx-key-unexported: a `context.WithValue` key whose type is
    exported or declared in another package.
  - b-ctx-background: `context.Background()` anywhere but `main` of
    package main, `init`, `TestMain` and a function with a `Deprecated:`
    paragraph; with `contextcheck`, a function that has a ctx and passes
    a fresh one on, followed through calls.
- **Protocol keeps:**
  - b-ctx-key-unexported: keys of a basic type (left to staticcheck
    SA1029, a-ctx-key-type), of an unnamed struct type, or held in an
    `any`; callers that type-assert `ctx.Value` themselves instead of
    using the exported getter, and whether that getter exists.
  - b-ctx-background: whether a `Deprecated:` function is really an
    `XxxContext` shim; an entry point or goroutine root that is handed
    no ctx (a CLI library's entry, a server's `Serve` loop), raised in
    review and taken by nolint.

## Command

Run from this directory:

```sh
sh check.sh ./bad/...
sh check.sh ./good/...
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/ (go 1.27.5, golang.org/x/tools v0.54.0, golangci-lint 2.16.0)

`sh check.sh ./bad/...`:

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/ctx-keys/bad/auth/auth.go:16:32: b-ctx-key-unexported: ctx key type PrincipalKey is exported; use an unexported key type (go.md ctx-scope)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/ctx-keys/bad/auth/auth.go:22:32: b-ctx-key-unexported: ctx key type keys.Principal is declared in another package; declare an unexported key type beside the setter and getter (go.md ctx-scope)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/ctx-keys/bad/store/store.go:11:15: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/ctx-keys/bad/store/store.go:15:38: b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)
exit status 3
exit=1
```

`golangci-lint run ./bad/...` (contextcheck):

```
bad/store/store.go:17:14: Non-inherited new context, use function like `context.WithXXX` instead (contextcheck)
	return fetch(ctx2, id)
	            ^
1 issues:
* contextcheck: 1
exit=1
```

## Output on good/

`sh check.sh ./good/...`:

```
exit=0
```

`golangci-lint run ./good/...`:

```
0 issues.
exit=0
```

## False positives and negatives

- Overlap, seen above: contextcheck reports `Load` (it has a ctx and
  passes a new one on) at the `fetch` call; it does not report `Save`,
  which has no ctx parameter and uses a package-level
  `context.Background()`. The analyzer reports both `Background` calls
  at the call site. Keep both: contextcheck is documented to follow a
  fresh ctx through calls into other functions (not run here), which
  the analyzer does not.
- False positive: a CLI library's entry point that is not `main` but
  has no ctx handed to it, and a goroutine root such as a server's
  `Serve` loop. ctx-sources raises them in review rather than
  forbidding them; they take a nolint once the analyzer runs as a
  golangci-lint plugin (`singlechecker` has no nolint).
- False positive: a test function calling `context.Background()` is
  flagged; ctx-sources wants `t.Context()` there, and a-test-ctx
  (usetesting, not run here) targets the same call, so a project running
  both sees it twice.
- False negative, b-ctx-background: the `Deprecated:` test trusts the
  doc comment; any function so marked may call `Background`, whether
  or not it is an `XxxContext` shim. `context.TODO()` is not checked
  here (a-ctx-todo, forbidigo).
- False negative, b-ctx-key-unexported: a key built from a basic type
  (`"user"`, `int(1)`) is skipped and left to staticcheck SA1029; an
  unnamed struct type (`struct{}{}`) is skipped too. A key held in an
  `any` variable is checked by its static type `any` and skipped.
- Not checked: callers type-asserting `ctx.Value` themselves (the other
  half of ctx-scope's sentence) and an exported getter's existence.

## Tried / didn't work

- No approach failed. As with the other analyzers, loading it as a
  golangci-lint module plugin was not tried; `singlechecker` shows the
  reports without building a custom golangci-lint.
