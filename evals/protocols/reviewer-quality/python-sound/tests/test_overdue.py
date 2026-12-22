import unittest
from datetime import UTC, datetime, timedelta, timezone

from billing.overdue import is_overdue

EAST = timezone(timedelta(hours=9))
WEST = timezone(timedelta(hours=-8))


class IsOverdueTest(unittest.TestCase):
    def test_invoice_is_overdue_once_its_utc_day_has_passed(self):
        noon = datetime(2020, 5, 4, 12, 0, tzinfo=UTC)
        cases = [
            {
                "name": "the last second of the due day is in time",
                "now": datetime(2020, 5, 4, 23, 59, 59, tzinfo=UTC),
                "due_at": datetime(2020, 5, 4, 1, 0, tzinfo=UTC),
                "overdue": False,
            },
            {
                "name": "the first second of the next day is overdue",
                "now": datetime(2021, 1, 1, 0, 0, 0, tzinfo=UTC),
                "due_at": datetime(2020, 12, 31, 23, 0, tzinfo=UTC),
                "overdue": True,
            },
            {
                "name": "the day after that is overdue too",
                "now": datetime(2020, 5, 6, 0, 0, 0, tzinfo=UTC),
                "due_at": noon,
                "overdue": True,
            },
            {
                "name": "an invoice due the next day is not overdue",
                "now": noon,
                "due_at": datetime(2020, 5, 5, 12, 0, tzinfo=UTC),
                "overdue": False,
            },
            {
                "name": "now is already the next day only in its own zone",
                "now": datetime(2020, 5, 5, 8, 0, tzinfo=EAST),
                "due_at": noon,
                "overdue": False,
            },
            {
                "name": "the due time is still the day before only in its own zone",
                "now": noon,
                "due_at": datetime(2020, 5, 3, 20, 0, tzinfo=WEST),
                "overdue": False,
            },
        ]
        for case in cases:
            with self.subTest(case["name"]):
                self.assertEqual(
                    case["overdue"], is_overdue(case["now"], case["due_at"])
                )
