# flag-names: kebab-case flags, defined only in package main

Catalog build-order entry 24 (`docs/guards/go-catalog.md`, list b,
b-flag-names and b-flags-in-main): one go/analysis analyzer, run here
through `singlechecker`.

## Rules enforced

| Rule | Enforces | Source |
|---|---|---|
| b-flag-names | a flag's name matches `^[a-z0-9]+(-[a-z0-9]+)*$` | `languages/go.md` flag-names, under "Go style" |
| b-flags-in-main | only `package main` calls the `flag` package's flag-defining functions or touches `flag.CommandLine` | `languages/go.md` coord-globals, under "Unit tests and coordinators" |

Files:

- `flagnames/flagnames.go`: the analyzer. It resolves each call through
  `types.Info`, so `flag.Int`, `fs.Bool` on a `*flag.FlagSet`, and an
  aliased import of `flag` are all seen; the name argument (first for
  `Int`, second for `IntVar`) is read as a constant, so a named
  constant is checked by its value.
- `cmd/flagnames/main.go`: `singlechecker.Main(flagnames.Analyzer)`.
- `check.sh`: `go run ./cmd/flagnames "$@"`.
- `bad/cmd/serve`: `maxRetries`, `request_timeout`, and `DryRun` on a
  FlagSet (b-flag-names).
- `bad/internal/retry`: a global `flag.Int` and `flag.CommandLine`
  outside `main` (b-flags-in-main).
- `good/`: the same command with kebab-case names, and `retry` taking a
  `Policy` value instead of reading a flag.

## Protocol handoff

- **Rule ids:**
  - b-flag-names: `languages/go.md` flag-names § Go style.
  - b-flags-in-main: `languages/go.md` coord-globals § Pattern mappings
    > Unit tests and coordinators.
- **Guard covers:**
  - b-flag-names: a constant flag name that is not kebab-case, on the
    standard `flag` package's functions and `*flag.FlagSet` methods.
  - b-flags-in-main: a `flag` package flag-defining call or
    `flag.CommandLine` outside `package main`.
- **Protocol keeps:**
  - b-flag-names: names that are not constants; `pflag` and cobra
    flags, which the catalog row names and the guard does not cover;
    names passed through a project's wrapper of `flag`.
  - b-flags-in-main: the rare library flag coord-globals allows with a
    stated reason, taken by nolint.

## Command

Run from this directory:

```sh
sh check.sh ./bad/...
sh check.sh ./good/...
```

## Output on bad/ (go 1.27.5, golang.org/x/tools v0.54.0)

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/flag-names/bad/cmd/serve/main.go:13:25: b-flag-names: flag name "maxRetries" is not kebab-case, such as max-retries (go.md flag-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/flag-names/bad/cmd/serve/main.go:15:29: b-flag-names: flag name "request_timeout" is not kebab-case, such as max-retries (go.md flag-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/flag-names/bad/cmd/serve/main.go:18:20: b-flag-names: flag name "DryRun" is not kebab-case, such as max-retries (go.md flag-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/flag-names/bad/internal/retry/retry.go:8:16: b-flags-in-main: flag.Int defines a global flag outside package main; take the value as an argument (go.md coord-globals)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-af444d917743b80cb/examples/guards/flag-names/bad/internal/retry/retry.go:12:6: b-flags-in-main: flag.CommandLine used outside package main; take the value as an argument (go.md coord-globals)
exit status 3
exit=1
```

`exit status 3` is `singlechecker` reporting findings; `go run` then
exits 1.

## Output on good/

```
exit=0
```

## False positives and negatives

From the analyzer's logic (not each run separately):

- False negative: a name that is not a constant (`flag.Int(prefix+"-x",
  ...)`, a name read from a table) is not checked.
- False negative: `github.com/spf13/pflag` and cobra's
  `cmd.Flags().StringP(...)` are not covered; the analyzer matches only
  the standard `flag` package. Adding pflag is one more package path
  and the `P` variants' argument positions.
- False negative: a library wrapper (`config.Int(name, ...)` that calls
  `flag.Int` inside) is flagged once, inside the wrapper, for
  b-flags-in-main, but its callers' names are not checked.
- False positive: Google's rare library flag named for its package,
  which coord-globals allows with a stated reason. `singlechecker` has
  no nolint support; run as a golangci-lint module plugin, the
  exception is `//nolint:flagnames // <why>`.
- By design: methods on a `*flag.FlagSet` outside `main` are checked
  for names only. A FlagSet a library builds and returns is not global
  state, which is what coord-globals forbids.

## Tried / didn't work

- No approach failed. Loading the analyzer as a golangci-lint module
  plugin (`golangci-lint custom`, the catalog's ground rule) was not
  tried here: it builds a custom golangci-lint binary and needs a
  `.custom-gcl.yml` and a plugin registration package; `singlechecker`
  shows the same reports without that build.
