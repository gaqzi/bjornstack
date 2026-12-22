"""Reminding a member of a book that is late."""

CENTS_PER_DAY = 25


class Reminder:
    def __init__(self, ledger):
        self._ledger = ledger

    def remind(self, member, days_late):
        """Charge the member for the days late and return the reminder."""
        self._ledger.charge(member, days_late * CENTS_PER_DAY)
        owed = self._ledger.owed_cents(member)
        return f"{member}, your book is {days_late} days late. You owe {owed} cents."
