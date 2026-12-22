import unittest

from parking.permit import is_permitted


class IsPermittedTest(unittest.TestCase):
    def test_household_without_a_permit_is_given_one(self):
        self.assertTrue(is_permitted(0))

    def test_household_with_three_permits_is_refused(self):
        self.assertFalse(is_permitted(3))
