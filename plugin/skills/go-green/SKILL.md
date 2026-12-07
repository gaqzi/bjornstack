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
## When code calls a collaborator or runs work
1. Declare an interface or func type where it is used, with only the methods
   called (go.md iface-consumer).
2. Grow an interface others implement with a new one (go.md iface-grow).
3. Take ctx as the first parameter; never store it (go.md ctx-per-call).
4. Put almost nothing but cancellation and logger in ctx (go.md ctx-scope).
5. Take ctx from the caller, never a stray `Background()` (go.md ctx-sources).
6. Add `XxxContext` beside an exported function others call; if every caller
   is yours, move them and drop the old one (go.md ctx-retrofit).
7. Read time from an injected clock, never `time.Now()` (go.md clock-inject).
8. Give each goroutine a way to stop it and to wait for it (go.md goroutines).
9. Make a channel unbuffered or size one, or say why (go.md chan-size).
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
2. Copy a slice or map you keep or hand out (go.md share-backing).
3. Return nil for an empty result, unless `[]` is due (go.md nil-slice-want).
4. Use the current standard-library form (go.md modern-forms).
5. Check the traps before you switch to a modern form (go.md modern-traps).
6. Start an `iota` enum at one unless zero is the default (go.md enum-start).
## When the tests pass
1. Finish with gofmt, vet and tests clean, no test weakened (go.md tool-finish).
## Guard list
- none
## Not a step
- go.md go-conventions: standard Go, which every role already follows
- go.md tool-guards: candidates for guards, none of which runs yet
- go.md tool-coverage: a coverage run; green writes no coverage step
- go.md test-require: in go-red
- go.md test-protobuf: in go-red
- go.md tool-bb-infra: in go-red
- go.md test-artifacts: in go-red
- go.md test-pkg: in go-red
- go.md err-test-identity: in go-red
- go.md err-join-match: the scrub-collect step keeps a Join off the boundary
- go.md err-is-fresh-pointer: the err-compare step matches types with As
- go.md err-equate-errors: in go-red
- go.md compliance-suite: in go-red
- go.md flag-test: in go-red
- go.md test-time: in go-red
- go.md t-context-cleanup: in go-red
- go.md testify-traps: in go-red
- go.md proto-bb-budget: in go-red
- go.md proto-mutants: in go-review
- go.md proto-break-claims: in go-review
