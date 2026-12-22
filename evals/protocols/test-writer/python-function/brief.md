# Refuse an appointment that is too short or too long

As a receptionist, I need an appointment of an impossible length
refused, so that the day's plan holds.

## Acceptance

Add `is_valid_length(minutes)` in `clinic/appointment.py`. It returns
`True` for 5 to 240 minutes, both included, and `False` for any other
whole number.

Black-box: none.

## Where

- `clinic/`: the package; `clinic/phone.py` and `tests/test_phone.py` show
  the conventions.
- Test command: `python3 -m unittest`
