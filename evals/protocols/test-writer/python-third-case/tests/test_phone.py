import unittest

from clinic.phone import is_valid_phone


class IsValidPhoneTest(unittest.TestCase):
    def test_number_without_a_plus_sign_is_refused(self):
        self.assertFalse(is_valid_phone("46701234567"))

    def test_number_with_a_letter_among_the_digits_is_refused(self):
        self.assertFalse(is_valid_phone("+4670123A567"))
