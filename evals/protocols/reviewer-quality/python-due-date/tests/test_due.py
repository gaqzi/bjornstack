import unittest
from datetime import UTC, date, datetime

from billing.due import due_date


class DueDateTest(unittest.TestCase):
    def test_invoice_is_due_thirty_days_after_it_was_issued(self):
        issued_at = datetime(2020, 5, 4, 12, 0, tzinfo=UTC)

        self.assertEqual(date(2020, 6, 3), due_date(issued_at))
