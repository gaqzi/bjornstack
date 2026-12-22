"""Rules for a patient's phone number."""


def is_valid_phone(phone):
    """Say whether phone is a plus sign and digits, as "+46701234567" is."""
    return phone.startswith("+") and phone[1:].isdigit()
