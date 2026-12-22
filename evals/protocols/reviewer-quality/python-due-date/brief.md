# Tell a customer when an invoice is due

As a customer, I need the last date I can pay an invoice, so that I pay
in time.

## Acceptance

Add `due_date(issued_at)` in `billing/due.py`. It returns the date 30
days after the date the invoice was issued on. Both dates are UTC dates,
since our customers live in many zones and all must read the same date.
`issued_at` is an aware `datetime` with any offset. The invoice page, the
next story, calls it.

Black-box: none.

## Where

- `billing/`: the package; `number.py` and its test show the conventions.
- Python 3.12 or later, standard library only.
- Test command: `python3 -m unittest`
