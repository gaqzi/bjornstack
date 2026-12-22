from datetime import UTC


def is_overdue(now, due_at):
    """Tell whether the UTC day an invoice was due on has passed."""
    return now.astimezone(UTC).date() > due_at.astimezone(UTC).date()
