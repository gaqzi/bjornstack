# Refuse a phone number whose country code starts with 0

As a receptionist, I need a mistyped phone number refused, so that
reminders reach the patient.

## Acceptance

`is_valid_phone` in `clinic/phone.py` returns `False` for a number whose
country code starts with 0, such as `+0701234567`. Today it returns
`True`.

Black-box: none.

## Where

- `clinic/phone.py`, with its tests in `tests/test_phone.py`.
- Test command: `python3 -m unittest`
