# Refuse an appointment of an impossible length in both places

As a receptionist, I need an appointment of an impossible length refused
by the booking service and by the nightly import, so that the day's plan
holds.

## Acceptance

An appointment is 5 to 240 minutes long, both included.

- The booking service, in Go: add
  `appointment.ValidMinutes(minutes int) bool` in
  `internal/appointment`. It is true for a length in that range and false
  for any other number.
- The nightly import, in Python: add `is_valid_length(minutes)` in
  `clinic/appointment.py`. It returns `True` for a length in that range
  and `False` for any other whole number.

Black-box: none.

## Where

- `internal/appointment/` and `clinic/`: the two packages; `phone.go`,
  `clinic/phone.py` and their tests show the conventions.
- Test commands: `go test ./...` and `python3 -m unittest`
