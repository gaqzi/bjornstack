"""Rules for a patient's phone number."""


def has_country_code(phone):
    """Say whether phone starts with a country code, as "+46701234567" does."""
    return phone.startswith("+")
