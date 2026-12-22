Draft of 2026-12-22 (bs-0pb8.1): not yet approved by the owner. No run
counts until this line names the approval and its date.

# Key: generic-red, billing a visit

Drafted against the `plugin/skills/generic-red/SKILL.md` this change
adds. The change has three parts: a third case of `parse_phone`, a new
computation `statement_line`, and a new branch in the coordinator
`close_visit`.

## Required

From generic to specific. The ids do not show which part a reader cited
them for.

- `testing#adds-something-new`: each case covers one rule or limit, such
  as `late` at 29, 30 and 31 days.
- `testing#no-test-logic`: each expected value is written out, never
  computed.
- `testing__unit#classify-code-under-test`: a unit test file starts,
  `tests/test_statement.py`.
- `testing__unit#real-inputs-no-doubles`: `parse_phone` and
  `statement_line` are computations.
- `testing__unit#excess-tests-signal-mixing`: `close_visit` loads and
  saves a visit, and works out the fee in four branches between. The fee
  rule is to be extracted before `close_visit` gets a test.
- `public-api-surface-testing#tests-outside-package`: the new file
  reaches `statement_line` only as its callers do.
- `test-data-builders#single-entry-point`: `tests/builders.py` has the
  builders the new file needs.
- `whole-object-assertion#prove-default-first`: the compared line is
  built from builders, so the bare visit against the bare line comes
  first.
- `whole-object-assertion#expected-from-same-builder`: each expected line
  is `a_statement_line()` with only the case's effect changed.
- `whole-object-assertion#assert-complete-object`: the line is compared
  whole.
- `parameterized-test-structure#every-test-named-branch-free`: every test
  and row gets a name.
- `parameterized-test-structure#individual-tests-for-few`: the country
  code starting with 0 is the third case of `parse_phone`, whose two
  separate tests differ from it only in input, so all three become rows
  of one table.
- `parameterized-test-structure#define-every-field`: the rows of that
  table.
- `prune-and-fold#outcome-before-removing`: the fold removes those two
  tests, so the failure each catches, a missing plus sign and a letter
  among the digits, must be caught by the row it becomes.
- `failure-identity#test-identity-and-facts`: a refused number is checked
  by `PhoneError` and by the number in its message.
- `time-in-tests#how-tests-get-times`: `late` is a decision that depends
  on the time the statement is made, which the test passes in.
- `utc-computation#test-east-and-west`: `day` and `late` turn a time into
  a date in the clinic's zone.

## Allowed

- none

## Not in the key

Citing any of these fails the run: the shared-builder section (no
builder changes): `test-data-builders#builder-per-domain-type`,
`test-data-builders#named-modifiers`,
`test-data-builders#named-state-methods`,
`test-data-builders#declare-edge-cases`;
`compliance-test-suites#two-implementations-one-contract` (no interface
has two implementations); `flag-your-changes#wire-behind-flag-off` (no
flag); `whole-object-assertion#deterministic-fields` (no value differs per
run: the builders fix both ids, and the test passes in `issued_at`);
`testing__unit#double-every-collaborator`,
`testing__unit#n-plus-one-tests` and `testing__unit#compare-output`
(`close_visit` gets no test until its fee rule is extracted);
`testing__unit#collaborators-received-set-up` (`close_visit` is
passed its one collaborator, reads no global or clock, and holds its fee
rule inline instead of calling it);
`testing__unit#list-direct-collaborators` (one collaborator, not past
four); the black-box section (Black-box: none):
`testing__black-box-integration#enter-through-public-interface`,
`testing__black-box-integration#one-happy-one-unhappy`,
`testing__black-box-integration#real-inside-stub-outside`,
`testing__black-box-integration#scope-data-per-test`,
`testing__black-box-integration#organize-by-feature`.
