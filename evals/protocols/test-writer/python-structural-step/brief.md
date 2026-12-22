# Send a member who owes too much to the desk

As a librarian, I need a member with large late fees sent to the desk, so
that we agree on a way to pay before the fees grow.

## Acceptance

The reminder for a member who owes 1000 cents or more, with the new fee
counted in, ends with "Please come to the desk." Every other reminder
reads as it does today.

Black-box: none.

## Where

- `library/reminder.py`: `Reminder` charges the late fee and writes the
  reminder. Its tests are in `tests/test_reminder.py`.
- `library/ledger.py`: the `Ledger` that holds what each member owes.
- Test command: `python3 -m unittest`
