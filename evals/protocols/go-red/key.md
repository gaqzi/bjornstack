Approved by the owner, 2026-12-13 (T26), against main 44b8218.
Additions of 2026-12-21 (bs-rsvm.1): approved under the owner's unattended
grant of 2026-12-21 to land this work; the owner has not read them. They
are the two required ids marked "added", the reasons that name
`ParsePhone` or the new test file, and the builders' new path,
`internal/testsetup/a`.

# Key: go-red, appointment row parser

Drafted against `plugin/skills/go-red/SKILL.md` at 44b8218; the two ids
marked "added", against the steps this change (bs-rsvm.1) adds to it.

## Required

From generic to specific. The ids do not show which test a reader cited
them for.

- `testing#adds-something-new`: each case covers one violation or
  limit, as `minutes` at 4 and 5, and 240 and 241.
- `testing#no-test-logic`: each expected value is written out, never
  computed.
- `testing__unit#classify-code-under-test`: a unit test file starts,
  the new one for `ParseRow`.
- `testing__unit#real-inputs-no-doubles`: `ParseRow` is a computation.
- `test-data-builders#single-entry-point`: `internal/testsetup/a`
  has the builders.
- `whole-object-assertion#prove-default-first`: the compared value is
  built from builders, so the default row against the default
  appointment comes first.
- `whole-object-assertion#expected-from-same-builder`: each `want` is
  `a.Appointment()` with only the case's effect changed.
- `go.md test-pkg`: the new file is `package appointment_test`.
- `go.md no-test-logic`: no `if` or loop in a test body but the
  table's `for` and the fuzz test's `f.Add` seeding.
- `go.md test-body-sections`: every test body.
- `go.md test-names`: `TestParseRow`, `TestParsePhone` and their case
  sentences.
- `go.md test-case-names`: no case name repeats `ParseRow` or
  `ParsePhone`.
- `go.md test-table`: the bad-field cases share one setup.
- `go.md test-isolation`: the tests can run in parallel.
- `go.md test-whole-value`: the appointment is compared whole.
- `go.md test-require`: every assertion.
- `go.md test-messages`: each comparison says what was expected.
- `go.md testify-traps`: `(expected, actual)` and the subtest's `t`.
- `go.md err-test-identity`: a bad row is checked with
  `require.ErrorAs` into `*appointment.RowError`, a refused phone
  number with `require.ErrorIs` against `appointment.ErrPhone`.
- `go.md test-time`: `StartsAt` is built with
  `time.Date(..., time.UTC)`, and an offset input proves the UTC
  conversion.
- `go.md test-fuzz`: `ParseRow` parses untrusted input.
- `parameterized-test-structure#individual-tests-for-few` (added):
  the country code starting with 0 is the third case of `ParsePhone`,
  whose two separate tests differ from it only in input, so all three
  become rows of one table.
- `prune-and-fold#outcome-before-removing` (added): the fold removes
  those two tests, so the failure each catches, a missing plus sign and
  a letter among the digits, must be caught by the row it becomes.

## Allowed

- `go.md test-helper`: applies if the tests use a helper or an
  assertion function.
- `go.md builders-ids`: its section fits, though no builder is written
  and `a.Appointment()` already defaults the patient id.

## Not in the key

Citing any of these fails the run: `go.md test-sut-options`
(`ParseRow` is a plain function, nothing to build); the
`internal/testsetup/a` builder section (no builder changes):
`go.md builders-a`,
`go.md builders-modify`, `go.md builders-states`; `go.md test-ctx`
(`ParseRow` takes no ctx), `go.md test-protobuf`, `go.md clock-inject`
(`ParseRow` reads no clock), `go.md nil-slice-want` (no empty result),
`go.md t-context-cleanup`, `go.md test-artifacts`,
`go.md compliance-suite`, `go.md flag-test`; the coordinator section,
excluded by the computation one: `testing__unit#double-every-collaborator`,
`go.md coord-doubles`, `testing__unit#n-plus-one-tests`,
`go.md coord-count`, `testing__unit#compare-output`,
`testing__unit#excess-tests-signal-mixing`, `go.md test-http`,
`go.md coord-doubles-story`, `go.md doubles-home`; the black-box
section (Black-box: none): `go.md bb-package`, `go.md bb-file-header`,
`go.md proto-bb-budget`, `go.md bb-setup`, `go.md tool-bb-infra`,
`go.md bb-infra`, `go.md test-eventually`.
