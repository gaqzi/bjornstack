# conv-test-scope

The guard that convention **v-test-scope** unlocks: a script over the
black-box `test/` directory that fails a test that never takes a scope
identity, and an id written as a literal. Convention rank 23 in
"Conventions that unlock guards", `docs/guards/go-catalog.md`; it
unlocks row `c-test-isolation-identity`.

## The convention

Each black-box test takes its identity from one helper in the
black-box package, and ids in requests come from it:

```go
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t) // fresh tenant
	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
}
```

The helper is `test/scope_test.go`; it is not in `test/a`, which holds
only builders and shared doubles.

## Rules enforced

- `languages/go.md`, rule **test-isolation**, under "Unit tests and
  coordinators": every test must be safe to run in parallel, and a
  black-box test does run in parallel.
- `languages/go.md`, rule **builders-ids**, under "Test data builders":
  on shared infrastructure a test overrides ids with values derived from
  its scope identity.
- Both serve `strategies/isolated-test-execution.md`
  (unique-identity-per-test, factories-not-fixtures).

## What it reports

`check.sh <test dir>` reads every `_test.go` file under the directory,
`test/a` excluded:

- a top-level `func TestXxx(t *testing.T) {` whose body, up to the
  first line that is a lone `}`, never contains `newScope(t)` (with the
  test's own parameter name);
- a line with `WithID(` followed by a string or raw string literal.

Exit 0 when clean, 1 when a test is reported, 2 with no directory.

## Protocol handoff

- **Convention:** Start each black-box test with `s := newScope(t)`,
  the one scope helper in the black-box package (not in `test/a`), and
  derive every id a request carries from it; never pass a literal to a
  builder's `WithID`.

  ```go
  func TestOrders_Create(t *testing.T) {
  	t.Parallel()
  	s := newScope(t) // fresh tenant
  	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()
  }
  ```

- **Rule ids:**
  - c-test-isolation-identity: `languages/go.md` test-isolation §
    Pattern mappings > Unit tests and coordinators, and builders-ids §
    Pattern mappings > Test data builders;
    `strategies/isolated-test-execution.md` unique-identity-per-test,
    factories-not-fixtures § Isolated Test Execution.
- **Guard covers:**
  - c-test-isolation-identity: a top-level `TestXxx` under `test/`
    (`test/a` excluded) whose body never calls `newScope(t)`, and any
    `WithID(` given a string literal.
- **Protocol keeps:**
  - c-test-isolation-identity: whether all state the test writes is
    under the scope, and that the scope's result is used for the
    request; literal ids held in a variable or passed to other setters
    (`WithEmail`, `WithSlug`); testify suite methods and bodies that
    are not gofmt'd, which the script does not read.

## Commands

Run from this directory:

```sh
sh check.sh bad/test
sh check.sh good/test
go test -count=2 ./bad/... ./good/...
```

Output on `bad/test` (verbatim, exit 1):

```
bad/test/orders_test.go:15: TestOrders_Create never calls newScope(t): take the test identity from the scope helper (c-test-isolation-identity)
bad/test/orders_test.go:17: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
bad/test/orders_test.go:28: string literal passed to WithID: derive the id from the scope, s.ID(...) (c-test-isolation-identity)
```

Output on `good/test`: nothing, exit 0.

What the rule prevents, shown by `go test`: `orders.Shared` stands in
for a shared database. `go test -count=1` passes both packages, but
`go test -count=2 ./bad/...`, a second run against the same store,
fails (verbatim, trimmed to the error):

```
--- FAIL: TestOrders_Create (0.00s)
    orders_test.go:19: 
        	Error Trace:	/home/ba/workspace/bjornstack/.claude/worktrees/agent-af9cff42238e9da21/examples/guards/conv-test-scope/bad/test/orders_test.go:19
        	Error:      	Received unexpected error:
        	            	order exists
        	Test:       	TestOrders_Create
        	Messages:   	expected the order to be created
FAIL
FAIL	example.com/guards/conv-test-scope/bad/test	0.012s
```

and `go test -count=2 ./good/...` prints
`ok  	example.com/guards/conv-test-scope/good/test`.

## False positives and negatives

From reading the script, not from runs:

- False positive: a test that gets its scope through another helper
  (`s := setup(t)`, which calls `newScope`) is reported; the convention
  names the one helper.
- False negative: an id held in a variable (`id := "order-1";
  WithID(id)`), or a literal passed to another setter (`WithEmail`,
  `WithSlug`, which builders-ids also names), passes.
- False negative: `newScope(t)` anywhere in the body counts, even when
  its result is never used for the request.
- False negative: a test whose body is not gofmt'd (its closing brace
  not alone on a line) is read to the next lone `}`; a test method on a
  testify suite is not read at all.
- Stays judgment: whether all state the test writes is under the scope.

## Cost and conflict

Cost: low to medium; the helper, and its call in each black-box test.
Conflict: none; builders-ids already has ids "derived from its scope
identity".

## Tried / didn't work

- The first version printed each missing-scope report when it reached
  the end of the test body, so it came after that body's literal-id
  lines; the script now sorts its output by file and line.
- No approach failed outright. The catalog names a script, and this one
  is awk over gofmt'd source; an analyzer would remove the brace and
  parameter-name limits above.
