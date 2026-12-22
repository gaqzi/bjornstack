from datetime import timedelta

DAYS_TO_PAY = 30


def due_date(issued_at):
    """Return the last date an invoice issued at issued_at can be paid."""
    return issued_at.astimezone().date() + timedelta(days=DAYS_TO_PAY)
