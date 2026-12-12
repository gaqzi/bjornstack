---
name: go-green
description: Makes failing Go tests pass. Loaded only by the green agent.
disable-model-invocation: true
---
## When you start a change
1. Use only what the `go` directive in `go.mod` offers (go.md go-version).
2. Follow an old form `.bjornstack/conventions.md` records (go.md old-forms).
3. Commit a restructuring alone, first, with no test changed (go.md proto-tidy).
4. Never `import .` (go.md no-dot-import).
5. Give a rollout flag a dated expiry marker (go.md proto-flag-expiry).
## When you add a package or a binary
1. Name a package with a short noun for its domain (go.md pkg-naming).
2. No package named for a technical role, such as utils (go.md proto-packages).
3. Start under `internal/`; export nothing for a test (go.md pkg-internal).
4. Put a binary in `cmd/<name>/`; only `main` exits (go.md layout-cmd).
5. Name command-line flags in kebab-case (go.md flag-names).
## When you add a type or a function
1. Use a type parameter only for three or more cases over several types, not
   for a DSL or error framework; prefer it to `any` (go.md generics).
2. Make a type with no invariant work as its zero value; a domain type or one
   with collaborators or settings has a constructor (go.md zero-value).
3. Take optional settings as variadic `Option`s, an interface with an
   unexported `apply`, defaults set; no option struct; ctx and collaborators
   are never options (go.md func-options).
## When code calls a collaborator or runs work
1. Declare an interface or func type where it is used, with only the methods
   called (go.md iface-consumer).
2. Grow an interface others implement with a new one (go.md iface-grow).
3. Take ctx as the first parameter; never store it (go.md ctx-per-call).
4. Put almost nothing but cancellation and logger in ctx (go.md ctx-scope).
5. Take ctx from the caller, never a stray `Background()` (go.md ctx-sources).
6. Add `XxxContext` beside an exported function others call; if every caller
   is yours, move them and drop the old one (go.md ctx-retrofit).
7. Give each goroutine a way to stop it and to wait for it (go.md goroutines).
8. Make a channel unbuffered or size one, or say why (go.md chan-size).
9. Classify the code: a coordinator calls collaborators and passes data
   between them; a computation calls none, though it may call pure functions
   (testing__unit#classify-code-under-test).
10. Give a coordinator its collaborators, set up, through its constructor,
    which sets every field (go.md coord-inject).
11. Extract from a coordinator a branch beyond `err != nil` or a closed queue's
    `ok`, or a transform with tests of its own; a unit whose job is handling a
    failure, as a retry or status mapper, may branch on it (go.md coord-logic).
12. A coordinator reads no mutable global but metrics; it gets the logger from
    ctx, and configuration and flags as arguments (go.md coord-globals).
## When code returns or handles an error
1. Give a failure an identity only if a caller acts on it (go.md err-identity).
2. Wrap another unit's error with the action and values (go.md err-wrap-where).
3. Wrap with one `%w`; at the edge, `%v` for the outside error, but `%w` for
   ctx errors and errors from an argument (go.md err-wrap-verb).
4. `Unwrap` only above the edge; ctx errors stay reachable (go.md err-unwrap).
5. Match an error with `errors.Is`, a type with `errors.As` (go.md err-compare).
6. Pass `errors.As` a target of the returned type (go.md err-as-pointer).
7. Check every error; close a written file explicitly (go.md err-check).
8. Retry a timeout only when `ctx.Err()` is nil (go.md err-timeout-ctx).
9. Log with slog, once, where the error is handled (go.md log-style).
10. Return an error for any failure a caller can expect; panic only for an
    unrecoverable broken invariant, misuse tests or review catch, or
    unreachable code (go.md fail-loud).
11. Recover only a package's own unwinding panic, re-panicking any other, or
    a handler's panic in a server's outermost middleware (go.md fail-loud).
12. In that middleware, re-panic `http.ErrAbortHandler`; log any other panic
    with its stack, signal `main` once per process, and answer 500, or panic
    `http.ErrAbortHandler` if the response started (go.md fail-loud).
13. On it, `main` waits for `Shutdown` until its deadline, not `ListenAndServe`,
    closes the server if the deadline passes, then exits 2 (go.md fail-loud).
## When code takes input from outside
1. Keep wire types in the boundary adapter; scrub them (go.md scrub-boundary).
2. List every violation with field, value, constraint (go.md scrub-validate).
3. At the boundary, or where a caller branches on the result, return typed
   errors, not a Join (go.md scrub-collect).
4. Tag every exported field of a marshalled struct (go.md wire-tags).
5. Hold instants as UTC `time.Time`, spans as `Duration` (go.md time-external).
6. Use `encoding/json/v2` and the stdlib `uuid` on Go 1.27 (go.md new-stdlib).
## When code computes with time, slices, maps or enums
1. `AddDate` for a calendar day, `Add` for 24 hours (go.md time-add).
2. A computation takes the current time as an argument; a coordinator reads its
   clock once per piece of work (time-in-tests#clock-in-coordination-only).
3. Measure elapsed time and in-process timeouts as `clk.Since(m)` from a mark
   `m := clk.Start()`, never converted, or by a ctx deadline; never from
   `Now()` results (utc-computation#convert-to-utc-on-entry).
4. Copy a slice or map you keep or hand out (go.md share-backing).
5. Use the current standard-library form (go.md modern-forms).
6. Check the traps before you switch to a modern form (go.md modern-traps).
7. Start an `iota` enum at one unless zero is the default (go.md enum-start).
## When the tests pass
1. Write a doc comment on each exported name you add or change: what it does,
   takes and returns, how it fails, its error identities, pointer or not, and
   cleanup owed; add nothing obvious, keep what exists (go.md doc-comments).
2. Say on a type unsafe for concurrent use that it is (go.md doc-comments).
3. Finish with gofmt, vet and tests clean, no test weakened (go.md tool-finish).
## Guard list
- none
## Not a step
- go.md go-conventions: standard Go, which every role already follows
- go.md tool-guards: candidates for guards, none of which runs yet
- go.md tool-coverage: a coverage run; green writes no coverage step
- go.md err-join-match: the scrub-collect step keeps a Join off the boundary
- go.md err-is-fresh-pointer: the err-compare step matches types with As
