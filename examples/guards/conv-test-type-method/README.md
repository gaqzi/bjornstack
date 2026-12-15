# conv-test-type-method

A go/analysis analyzer that reports a test case name repeating the
type or method its outer `Test<Type>_<Method>` already names. Catalog
row `c-test-case-names`, unlocked by convention `v-test-type-method`
("Conventions that unlock guards", rank 6), in
`docs/guards/go-catalog.md`.

## Convention

`languages/go.md`, rule **test-names**, under "Unit tests and
coordinators": the outer test is `Test<Type>_<Method>`. Already in
go.md; its character rules (the outer name's pattern, no `/` or
non-printing runes in a case name) are row `b-test-names`, built on
branch `guards/test-names`. This directory builds only the part that
branch does not: the words.

## Rule enforced

`languages/go.md`, rule **test-case-names**, under "Unit tests and
coordinators": "A case name leaves out what the outer
`Test<Type>_<Method>` already says, its type and method."

## What it reports

In `_test.go` files, inside each top-level `func TestXxx(t
*testing.T)` (`TestMain` left out), a constant string passed as the
first argument to `t.Run` or set as a composite literal's `name`
field, that holds the type or the method as whole words, case
ignored. Each half of the outer name is split at camel case and must
appear as consecutive words: in `TestLineItem_Total`, "a line item
with no quantity" is reported, "a line with no quantity" is not. A
test with no underscore, `TestParse`, has one name to leave out.

## Protocol handoff

- **Convention:** Name the outer test `Test<Type>_<Method>` and leave
  its type and method out of every case name, which says the situation
  and the outcome.

  ```go
  func TestLineItem_Total(t *testing.T) {
  	t.Run("a line with no quantity is zero", func(t *testing.T) { ... })
  }
  ```

- **Rule ids:**
  - c-test-case-names: `languages/go.md` test-names and
    test-case-names § Pattern mappings > Unit tests and coordinators;
    `tenets/be-your-name.md` vague-test-names § Be Your Name;
    `strategies/parameterized-test-structure.md`
    every-test-named-branch-free § Parameterized Test Structure.
- **Guard covers:**
  - c-test-case-names: a constant `t.Run` name or table `name` field,
    inside a top-level `TestXxx`, holding the outer test's type or
    method as whole consecutive words, case ignored. The character
    rules are b-test-names.
- **Protocol keeps:**
  - c-test-case-names: sentence quality (situation and outcome);
    inflected forms ("totals") and part of a multi-word type; tables
    declared outside the test and names built at run time; a method
    named with a common word used in its own sense, by
    `//nolint:casenames // <why>`.

## Commands

```sh
go test ./analyzer/...
go run ./cmd/conv-test-type-method ./bad/...
go run ./cmd/conv-test-type-method ./good/...
```

Output on `bad/` (verbatim; exit code 1 from `go run`, the analyzer
exits 3):

```
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-test-type-method/bad/cart_test.go:22:10: case name "total of an empty cart is zero" repeats "cart", which TestCart_Total already says (test-case-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-test-type-method/bad/cart_test.go:23:10: case name "a cart with two lines sums both" repeats "cart", which TestCart_Total already says (test-case-names)
/home/ba/workspace/bjornstack/.claude/worktrees/agent-a289fac3d0e5bbf15/examples/guards/conv-test-type-method/bad/cart_test.go:24:10: case name "Total_counts_a_single_line" repeats "total", which TestCart_Total already says (test-case-names)
exit status 3
```

Output on `good/`: nothing, exit code 0.

`go test ./analyzer/...` prints `ok  	example.com/guards/conv-test-type-method/analyzer`.
Renaming a phrase match in the testdata (`"http client"`) made it fail
with "no diagnostic was reported matching", so the reports are pinned.

## Known false positives and negatives

- False positive: a method named with a common word (`Add`, `Get`,
  `Is`, `Run`) fails every case that uses that word in its own
  sense: under `TestCart_Add`, "add two items" is the rule's target,
  but under `TestSet_Is`, "a set is empty" is reported too. Reword or
  `//nolint:casenames // <why>`.
- False negative: inflected forms pass: "totals", "ordering",
  "carts". Matching stems would trade these for more false positives.
- False negative: part of a multi-word type passes ("a line" under
  `TestLineItem_Total`).
- False negative: a case table declared outside the test function,
  or a name built at run time, is not judged.
- Whether the rest is a good sentence (situation and outcome) stays
  judgment, as the catalog row says.

## Tried / didn't work

- The testdata first expected "an http error is returned" to be
  reported under `TestHTTPClient_Do`, as if each word of the type
  counted on its own. It was not: the analyzer matches the type's
  words together ("http client"). Matching each word alone would also
  fail "an item with no quantity" under `TestLineItem_Total`, which
  names the situation, so the phrase match stayed and the case now
  pins it.
- The analyzer's `Name` is `casenames`, also the `//nolint` id;
  go/analysis wants an identifier.
