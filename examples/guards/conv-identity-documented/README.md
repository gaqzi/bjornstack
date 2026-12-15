# conv-identity-documented

A go/analysis analyzer that reports an exported function returning one
of its package's error identities without naming it in its doc
comment. Catalog row `c-doc-content` (its error-identity half),
unlocked by convention `v-identity-documented` ("Conventions that
unlock guards", rank 7), in `docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **err-identity**, under "Errors": "An
exported identity is part of the package's contract: document it with
the operation that returns it." Already in go.md; no other guard
branch checks it. Presence of a doc comment at all is row
`a-doc-exported` (revive `exported`, branch `guards/revive`).

## Rule enforced

`languages/go.md`, rule **doc-comments**, under "Pattern mappings":
every exported name's doc says how it fails, "including the error
identities a caller may branch on: the sentinel, or the type and
whether it comes as a pointer".

## What it reports

For each exported function and method outside `_test.go` files,
each exported identity of the same package that one of its own
`return` statements hands back, when the doc comment does not hold
its name as a word:

- a package-level variable whose type implements `error`;
- a composite literal, or its address, of a named type that implements
  `error` itself or through its pointer;
- a `fmt.Errorf` call with `%w` in a constant format wrapping such a
  variable.

A func literal's returns are its own and are not counted.

## Protocol handoff

- **Convention:** Name in an exported function's doc comment every
  exported error identity of its package that it returns.

  ```go
  // Get returns the order with the id, or ErrNotFound when there is
  // none.
  func (s *Store) Get(id string) (Order, error)
  ```

- **Rule ids:**
  - c-doc-content: `languages/go.md` doc-comments § Pattern mappings >
    Unit tests and coordinators; `strategies/say-it-once.md` (steps
    1-5) § Say It Once.
- **Guard covers:**
  - c-doc-content: the error-identity half: an exported function or
    method that returns its own package's exported sentinel, error
    type, or a `%w` wrap of a sentinel, without the name in its doc.
- **Protocol keeps:**
  - c-doc-content: the rest of the content (what it takes and returns,
    nothing obvious); whether the doc says when the identity comes and
    whether as a pointer; identities returned through another call, an
    earlier variable or from another package, which the guard does not
    see.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/conv-identity-documented ./bad/...
go run ./cmd/conv-identity-documented ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-identity-documented/bad/store.go:23:6: Get returns ErrNotFound, but its doc comment does not name it (doc-comments)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-identity-documented/bad/store.go:31:6: Reserve returns LimitError, but its doc comment does not name it (doc-comments)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/conv-identity-documented/analyzer`.

## Known false positives and negatives

- False negative: an identity returned through another call
  (`return lookup(id)` where `lookup` returns `ErrNotFound`), a
  variable assigned earlier, or another package's identity passed
  through, is not seen; only a function's own returns of its own
  package's identities count.
- False negative: naming the identity anywhere in the doc passes,
  including "never returns ErrNotFound". Whether the doc says when it
  comes, and whether it comes as a pointer, stays judgment.
- False negative: `%v` instead of `%w` hides the identity from the
  caller and from this check alike.
- False positive: a function that returns an identity only on a path
  the caller cannot reach (a can't-happen branch) is still reported.
- The rest of doc content (what it takes and returns, nothing
  obvious) stays judgment, as the catalog row says.

## Tried / didn't work

- The first testdata expected an unexported sentinel (`errClosed`) to
  pass, and the first analyzer reported it. err-identity says an
  identity matched only inside the package stays unexported, so no
  caller branches on it: the analyzer now counts exported identities
  only.
- The first `bad/` put its "Flagged:" note in `Reserve`'s doc
  comment, which named `*LimitError`, so the analyzer counted the type
  as documented and reported only `Get`. The note moved into the
  function body. The same thing happens in real code: a doc that names
  the identity for any reason passes.
- The analyzer's `Name` is `docidentity`, also the `//nolint` id.
