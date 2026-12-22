# Tell an overdue invoice from one that can still be paid

As a bookkeeper, I need to know which invoices are overdue, so that I
remind only the customers who are late.

## Acceptance

Add `is_overdue(now, due_at)` in `billing/overdue.py`. An invoice can be
paid until the end of the UTC day it was due on, and is overdue from the
first moment of the next UTC day. It is UTC since our customers live in
many zones and all get the same limit. `now` is the current time, which
the caller passes in; `now` and `due_at` are aware `datetime`s with any
offset. The reminder job, which another team owns, calls it.

Black-box: none.

## Where

- `billing/`: the package; `number.py` and its test show the conventions.
- Python 3.12 or later, standard library only.
- Test command: `python3 -m unittest`
