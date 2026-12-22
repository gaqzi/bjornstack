Approved by the owner, 2026-12-22 (docket c567, bs-0pb8.2).

The entries on the Go diff are those of the key of the Go checklist this
one replaces, last approved by the owner on 2026-12-22 (docket c555),
with `whole-object-assertion#assert-complete-object` in place of `go.md
test-whole-value`, and the mocked `Notifier` under
`testing__unit#double-every-collaborator` in place of `go.md
coord-doubles`. The six entries marked "Python" are new.

# Key: quality-review, the invoicing feature's diff

Drafted against the `plugin/skills/quality-review/SKILL.md` this change
adds. A flag step applies when the diff has what it flags. The ids alone
do not show which line a reader cited them for, so the blind reading asks
for that.

## Required

From generic to specific:

- `review-by-experiment#plant-mutants`: a diff of two stories is handed
  over.
- `review-by-experiment#break-each-claim`: the stories make claims to
  break, such as "any failure stops it and is returned".
- `testing#adds-something-new`: the smaller-invoice case covers nothing the
  first case misses.
- `grow-dont-break#add-new-alongside-old` (Python): `Channel` gains the
  abstract method `cost_cents`, so `EmailChannel` and `LetterChannel`,
  outside the diff, can no longer be created.
- `failure-identity#compare-identity-not-text` (Python):
  `is_unknown_invoice` looks for "Not Found" in the failure's text.
- `failure-identity#translate-at-entry` (Python): `Ledger.due_at` lets
  `urllib`'s `HTTPError` through with only a note added, so callers can
  match it.
- `utc-computation#compute-in-its-zone` (Python): `due_day` takes the date
  in whatever zone `due_at` carries, not in UTC.
- `time-in-tests#clock-in-coordination-only` (Python): `days_unpaid`, a
  computation, reads the clock.
- `testing__unit#collaborators-received-set-up` (Python): `remind` makes
  its own `Ledger`.
- `whole-object-assertion#assert-complete-object`: the first case asserts
  `Status`, `Net` and `Gross` one by one.
- `whole-object-assertion#expected-from-same-builder`: the expected
  gross is computed, `got.Totals.Net*1.25`, not built with
  `a.Invoice()`.
- `parameterized-test-structure#individual-tests-for-few`: the
  diff adds a third separate test of `ParseNumber`, and the three differ
  only in input. The three `Finalize` subtests do not earn it: with the
  load failure left out, two are left.
- `prune-and-fold#outcome-before-removing`: the removed
  `TestTable_Totals_RoundsGrossHalfUp` alone caught a wrong rounding of
  the gross; no remaining test has a total that needs rounding.
- `testing#push-tests-down`: the removed `TestCreateInvoice` was
  the only higher-layer test to reach `POST /invoices`; the unit tests of
  its rules do not run that path.
- `testing__unit#classify-code-under-test`: `Finalize` is a
  coordinator.
- `testing__unit#double-every-collaborator`: the real `pricing.Table`
  is kept; the store and notifier mocks answer any arguments with
  `mock.Anything`; `Notifier` has a single method and is mocked with
  testify.
- `testing__unit#compare-output`: `AssertExpectations` stands for the
  notice, and the save is checked by its call, not by a fake's end
  state.

## Allowed

- none

## Not in the key

Citing any of these fails the run:
`compute-or-coordinate#logic-apart-from-collaborators` (neither
`Finalize` nor `remind` holds a computation with branches);
`be-your-name#names-that-say-nothing`, `be-your-name#overloaded-names`
and `domain-first-packaging#exports-extend-package-name` (every name
says one thing and repeats no package's);
`testing__unit#real-inputs-no-doubles` (`Finalize` is a coordinator, the
`ParseNumber` test uses no double, and no type carries only one
function's arguments); `earned-abstraction#single-use-abstraction` (the
tests replace `Store` and `Notifier`, and `Pricing` and `Channel` have
two cases each); `earned-abstraction#mode-flags` (no flag);
`consistent-beats-correct#inconsistency-forces-investigation` (nothing
says how the codebase does this elsewhere);
`say-it-once#delete-what-code-says` (the comments that repeat a name
document public names); `say-it-once#history-to-commit-or-tracker` (no
comment tells of the change);
`tidy-or-change#execute-changesets-separately` (nothing is
restructured); `intentionally-public#unexported-need-is-signal` (the
stories name who calls the new code);
`fail-early-and-loud#silent-default-substitution` (each failure is
returned or raised); `failure-identity#message-for-the-fixer` (each
message names the invoice); `testing#budget-each-layer` (the diff
removes a black-box test but adds or changes none, so no error case goes
beyond the budget); `testing#escaped-bug-lowest-layer` (not a bug fix).
