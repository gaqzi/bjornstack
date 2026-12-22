import unittest

from shop.order import Order


class OrderToPayTest(unittest.TestCase):
    def test_discount_is_taken_off_the_total(self):
        order = Order(
            order_id="order-1",
            customer="member",
            campaign="",
            total_cents=20_000,
            discount_cents=1_000,
        )

        self.assertEqual(order.to_pay_cents(), 19_000)
