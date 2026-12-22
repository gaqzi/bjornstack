import unittest

from clinic.phone import has_country_code


class HasCountryCodeTest(unittest.TestCase):
    def test_number_without_a_plus_sign_has_no_country_code(self):
        self.assertFalse(has_country_code("0701234567"))
