"""What each member owes the library."""


class Ledger:
    def __init__(self):
        self._owed_cents = {}

    def charge(self, member, cents):
        """Add cents to what the member owes."""
        self._owed_cents[member] = self.owed_cents(member) + cents

    def owed_cents(self, member):
        """Return what the member owes, 0 for a member never charged."""
        return self._owed_cents.get(member, 0)
