Approved by the owner, 2026-12-12 (T15); checked against main 44b8218.

# Key: go-review, invoice finalising diff

Drafted against `plugin/skills/go-review/SKILL.md` at f1598a2. A flag
step applies when the diff has what it flags.

## Required

From generic to specific:

- `go.md proto-mutants`: a story's diff is handed over.
- `go.md proto-break-claims`: the story makes claims to break, such as
  "any failure stops it and is returned".
- `testing#adds-something-new`: the two-line case covers nothing the
  first case misses.
- `go.md test-whole-value`: the first case asserts `Status`, `Net` and
  `Gross` one by one.
- `whole-object-assertion#expected-from-same-builder`: the expected
  gross is computed, `got.Totals.Net*1.25`, not built with
  `a.Invoice()`.
- `testing__unit#classify-code-under-test`: `Finalize` is a
  coordinator.
- `testing__unit#double-every-collaborator`: the real `pricing.Table`
  is kept; the store and notifier mocks answer any arguments with
  `mock.Anything`.
- `testing__unit#compare-output`: `AssertExpectations` stands for the
  notice, and the save is checked by its call, not by a fake's end
  state.
- `go.md coord-doubles`: `Notifier` has a single method and is mocked
  with testify.

## Allowed

- none

## Not in the key

Citing any of these fails the run:
`testing__unit#real-inputs-no-doubles` (the code under test is a
coordinator), `testing#push-tests-down` and `testing#budget-each-layer`
(the diff has no higher-layer test), `testing#escaped-bug-lowest-layer`
(not a bug fix).
