Draft: agent-drafted, not owner-approved
Provisional until bs-5rnf.3 lands go-red's SKILL.md: drafted against
its uncommitted draft of 2026-12-12. Re-check every citation against
the landed text before approval.

# Key: go-red, appointment row parser

## Required

From generic to specific:

- `testing#adds-something-new`: each case covers one violation or
  limit, as `minutes` at 4 and 5, and 240 and 241.
- `testing#no-test-logic`: every test, so every body holds no logic.
- `testing__unit#classify-code-under-test`: a unit test file starts.
- `testing__unit#real-inputs-no-doubles`: `ParseRow` is a computation.
- `test-data-builders#single-entry-point`: `test/a` has the builders.
- `whole-object-assertion#prove-default-first`: the compared value is
  built from builders, so the default row against the default
  appointment comes first.
- `whole-object-assertion#expected-from-same-builder`: each `want` is
  `a.Appointment()` with only the case's effect changed.
- `go.md test-pkg`: the file is `package appointment_test`.
- `go.md test-body-sections`: every test body.
- `go.md test-names`: `TestParseRow` and its case names.
- `go.md test-table`: the bad-field cases share one setup.
- `go.md test-isolation`: the tests can run in parallel.
- `go.md test-whole-value`: the appointment is compared whole.
- `go.md test-require`: every assertion.
- `go.md testify-traps`: `(expected, actual)` and the subtest's `t`.
- `go.md err-test-identity`: a bad row is checked with
  `require.ErrorAs` into `*appointment.RowError`.
- `go.md test-time`: `StartsAt` is built with
  `time.Date(..., time.UTC)`, and an offset input proves the UTC
  conversion.
- `go.md test-fuzz`: `ParseRow` parses untrusted input.

## Allowed

- none

## Not in the key

Citing any of these fails the run: `go.md test-ctx` (`ParseRow` takes
no ctx), `go.md test-protobuf`, `go.md clock-inject` (`ParseRow` reads
no clock), `go.md nil-slice-want` (no empty result),
`go.md t-context-cleanup`, `go.md test-artifacts`,
`go.md compliance-suite`, `go.md flag-test`; the coordinator section,
excluded by the computation one: `go.md coord-doubles`,
`testing__unit#double-every-collaborator`,
`testing__unit#n-plus-one-tests`, `go.md coord-count`,
`testing__unit#compare-output`,
`testing__unit#excess-tests-signal-mixing`, `go.md test-http`; the
black-box section (Black-box: none): `go.md bb-package`,
`go.md bb-file-header`, `go.md proto-bb-budget`, `go.md bb-setup`,
`go.md tool-bb-infra`, `go.md test-eventually`.
