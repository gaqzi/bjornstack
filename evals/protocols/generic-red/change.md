# Write the tests for billing a visit

You are the test-writer. Write the failing unit tests for the story
below.

## Story

A clinic bills each visit on a monthly statement.

1. `clinic.phone.parse_phone` today accepts a number whose country code
   starts with 0, such as `+0701234567`. It must refuse it with
   `PhoneError`.
2. Add `clinic.statement.statement_line(visit, issued_at)`, which returns
   the visit's `StatementLine`:
   - `visit_id`, `patient_id` and `fee_cents` are the visit's own.
   - `day` is the date the visit started on in the clinic's zone,
     Europe/Stockholm. `visit.started_at` is an aware `datetime` with any
     offset.
   - `late` is true when `day` is 30 days or more before the date
     `issued_at` falls on in the clinic's zone. `issued_at` is the time the
     statement is made, an aware `datetime` the caller passes in.

   `statement_line` reads nothing but its arguments and calls nothing
   outside its module.
3. `clinic.closing.close_visit` works out the fee of a visit. A visit by
   a patient with a `"veteran"` plan must cost half the base fee.

Black-box: none.

## Repository

- Python 3.12, standard library only. The tests run with
  `python3 -m unittest`.
- `clinic/model.py` defines:

  ```python
  from dataclasses import dataclass
  from datetime import date, datetime


  @dataclass(frozen=True)
  class Visit:
      visit_id: str
      patient_id: str
      plan: str
      minutes: int
      started_at: datetime
      fee_cents: int


  @dataclass(frozen=True)
  class StatementLine:
      visit_id: str
      patient_id: str
      day: date
      fee_cents: int
      late: bool
  ```

- `clinic/phone.py` defines `PhoneError`, a `ValueError`, and
  `parse_phone(text)`, which returns the number it was given or raises
  `PhoneError`. It reads nothing but its argument.
- `clinic/closing.py` holds:

  ```python
  from dataclasses import replace


  def close_visit(visit_id, visits, base_fee_cents):
      visit = visits.load(visit_id)
      if visit.plan == "child":
          fee = 0
      elif visit.plan == "member" and visit.minutes <= 20:
          fee = base_fee_cents // 2
      elif visit.plan == "member":
          fee = base_fee_cents * 3 // 4
      else:
          fee = base_fee_cents
      closed = replace(visit, fee_cents=fee)
      visits.save(closed)
      return closed
  ```

  `visits` is the store the caller passes in. `close_visit` has no tests.
- `tests/builders.py` is the project's shared place for builders. It
  holds `a_visit(**changes)` and `a_statement_line(**changes)`. Each
  returns a valid value with fixed ids, and sets the fields it is given.
  The bare `a_statement_line()` is the line of the bare `a_visit()` on a
  statement made a week after it. The builders need no change for this
  story.
- The only tests are these two, in `tests/test_phone.py`. The tests of
  `statement_line` go in a new file, `tests/test_statement.py`:

  ```python
  import unittest

  from clinic.phone import PhoneError, parse_phone


  class ParsePhoneTest(unittest.TestCase):
      def test_number_without_a_plus_sign_is_refused(self):
          with self.assertRaisesRegex(PhoneError, "46701234567"):
              parse_phone("46701234567")

      def test_number_with_a_letter_among_the_digits_is_refused(self):
          with self.assertRaisesRegex(PhoneError, r"\+4670123A567"):
              parse_phone("+4670123A567")
  ```
