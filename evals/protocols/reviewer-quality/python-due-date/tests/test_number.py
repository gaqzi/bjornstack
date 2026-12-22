import unittest

from billing.number import invoice_number


class InvoiceNumberTest(unittest.TestCase):
    def test_sequence_is_padded_to_four_digits(self):
        self.assertEqual("INV-2020-0042", invoice_number(2020, 42))
