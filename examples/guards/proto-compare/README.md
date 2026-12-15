# proto-compare

A go/analysis analyzer that reports protobuf messages compared with
testify's equality assertions, and `cmp.Diff` or `cmp.Equal` called
without `protocmp.Transform()`. Catalog row `b-proto-compare`, build
order 28, in `docs/guards/go-catalog.md`. Only modules that use
protobuf need it.

## Rule enforced

`languages/go.md`, rule **test-protobuf**, under "Tooling": compare
protobuf messages with `cmp.Diff(want, got, protocmp.Transform())`,
because `require.Equal` misreports on messages; nothing else uses
go-cmp.

## What it reports

- A call to `Equal`, `NotEqual`, `EqualValues` or `Exactly` (and their
  `f` forms) from testify `assert` or `require`, as a function or as an
  `*Assertions` method, when an argument is a `proto.Message` (has a
  `ProtoReflect` method) or a slice, array, map or pointer of one.
- A call to `cmp.Diff` or `cmp.Equal` with no `protocmp.Transform()`
  call among its options, whatever it compares, since the rule allows
  go-cmp only for protobuf.

## Protocol handoff

- **Rule ids:**
  - b-proto-compare: `languages/go.md` test-protobuf § Tooling.
- **Guard covers:**
  - b-proto-compare: testify `Equal`, `NotEqual`, `EqualValues` and
    `Exactly` on a protobuf message or a slice, array, map or pointer of
    one; `cmp.Diff` and `cmp.Equal` without `protocmp.Transform()`.
- **Protocol keeps:**
  - b-proto-compare: options spread from a variable (`opts...`); a
    message passed as `any` or inside a field of an ordinary struct.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/proto-compare ./bad/...
go run ./cmd/proto-compare ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/proto-compare/bad/event_test.go:25:2: require.Equal compares protobuf messages field by field, internal state included: use cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a483e042216e36fd9/examples/guards/proto-compare/bad/event_test.go:33:13: cmp.Diff without protocmp.Transform(): go-cmp is used only for protobuf messages, with cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/proto-compare/analyzer`.

## What the flagged code does

`bad.Stamp` is correct, yet both `bad/` tests fail (`go test ./bad/`):

- `require.Equal` on two equal `*timestamppb.Timestamp` reports "Not
  equal" with about 1540 lines of output: `proto.Size` filled the message's
  `sizeCache` and `atomicMessageInfo`, which `require.Equal` compares.
- `cmp.Diff` without the transform panics: `cannot handle unexported
  field at {*timestamppb.Timestamp}.state: ... consider using
  "google.golang.org/protobuf/testing/protocmp".Transform`.

`good/` makes the same comparison with `protocmp.Transform()` and
passes.

## Known false positives and negatives

- False negative: options spread from a variable, `cmp.Diff(want,
  got, opts...)`, are not judged, since the analyzer cannot see what
  the slice holds.
- False negative: a message passed as `any` or held in a struct field
  of an ordinary struct (`require.Equal(t, wantResp, gotResp)` where
  `resp` wraps a message) is not seen; only the argument's own type
  and its slice, array, map and pointer element types are checked.
- False positive: a type with a `ProtoReflect` method that is not a
  generated message is treated as one.
- `cmp.Diff` on plain structs is reported, as the rule means; a
  project that allows go-cmp elsewhere would need that half removed.

## Plugging into golangci-lint (module plugin system)

Same as the trial recorded on branch `guards/no-test-logic`
(`examples/guards/no-test-logic/README.md`): add `plugin/plugin.go`
calling `register.Plugin("protocompare", New)`, list the module in
`.custom-gcl.yml`, enable `protocompare` under
`linters.settings.custom`. Not run for this analyzer.

## Tried / didn't work

- The analysistest data uses stub packages for testify, go-cmp,
  protocmp and a generated message (`analyzer/testdata/src/...`), as
  GOPATH-mode test data cannot import the module's real dependencies.
  The real packages are exercised by `bad/` and `good/` only.
- Not tried, chosen against: matching the `proto.Message` interface by
  identity (`types.Implements` against
  `google.golang.org/protobuf/proto`). It needs the proto package loaded in the analysed package,
  and the stubs above could not provide it without copying protoreflect.
  The analyzer looks up a `ProtoReflect` method instead, at the cost of
  the false positive above.
