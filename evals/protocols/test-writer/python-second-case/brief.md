# Refuse a phone number with a letter in it

As a receptionist, I need a mistyped phone number refused, so that
reminders reach the patient.

## Acceptance

`is_valid_phone` in `clinic/phone.py` returns `False` for a number with a
letter among the digits, such as `+4670123A567`. Today it returns `True`.

Black-box: none.

## Where

- `clinic/phone.py`, with its tests in `tests/test_phone.py`.
- Test command: `python3 -m unittest`
