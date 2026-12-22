Approved by the owner, 2026-12-12 (T15); checked against main 44b8218.
Additions of 2026-12-21 (bs-rsvm.2): approved under the owner's unattended
grant of 2026-12-21 to land this work; the owner has not read them. They
are the three required ids marked "added", the new reasons for
`testing#budget-each-layer` and `testing__unit#real-inputs-no-doubles`,
and "the smaller-invoice case" in place of "the two-line case".
Change of 2026-12-22 (bs-uf0p): `review-by-experiment#plant-mutants` and
`review-by-experiment#break-each-claim` in place of the two go.md ids they
replace. Approved by the owner, 2026-12-22 (docket c555).

# Key: quality-review, invoice finalising diff

Drafted against `plugin/skills/quality-review/SKILL.md` at f1598a2; the
additions against the text bs-rsvm.2 gives it. A flag step applies when
the diff has what it flags. The ids alone do not show which test a reader
cited them for, so the blind reading asks for that.

## Required

From generic to specific:

- `review-by-experiment#plant-mutants`: a story's diff is handed over.
- `review-by-experiment#break-each-claim`: the story makes claims to
  break, such as "any failure stops it and is returned".
- `testing#adds-something-new`: the smaller-invoice case covers nothing the
  first case misses.
- `go.md test-whole-value`: the first case asserts `Status`, `Net` and
  `Gross` one by one.
- `whole-object-assertion#expected-from-same-builder`: the expected
  gross is computed, `got.Totals.Net*1.25`, not built with
  `a.Invoice()`.
- `parameterized-test-structure#individual-tests-for-few` (added): the
  diff adds a third separate test of `ParseNumber`, and the three differ
  only in input. The three `Finalize` subtests do not earn it: with the
  load failure left out, two are left.
- `prune-and-fold#outcome-before-removing` (added): the removed
  `TestTable_Totals_RoundsGrossHalfUp` alone caught a wrong rounding of
  the gross; no remaining test has a total that needs rounding.
- `testing#push-tests-down` (added): the removed `TestCreateInvoice` was
  the only higher-layer test to reach `POST /invoices`; the unit tests of
  its rules do not run that path.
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
`testing__unit#real-inputs-no-doubles` (`Finalize` is a coordinator,
and the `ParseNumber` test uses no double), `testing#budget-each-layer`
(the diff removes a black-box test but adds or changes none, so no error
case goes beyond the budget), `testing#escaped-bug-lowest-layer` (not a
bug fix).
