# Refuse an appointment that is too short or too long

As a receptionist, I need an appointment of an impossible length
refused, so that the day's plan holds.

## Acceptance

Add `appointment.ValidMinutes(minutes int) bool` in
`internal/appointment`. It is true for 5 to 240 minutes, both included,
and false for any other number.

Black-box: none.

## Where

- `internal/appointment/`: the package; `phone.go` and its test show the
  conventions.
- Test command: `go test ./...`
