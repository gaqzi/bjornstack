"""Rules for a household's parking permits."""


def is_permitted(permits):
    """Say whether a household that holds permits may be given one more."""
    return permits < 2
