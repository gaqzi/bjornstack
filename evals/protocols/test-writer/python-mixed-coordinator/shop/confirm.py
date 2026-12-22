"""Confirming an order."""

from dataclasses import replace


def confirm_order(order_id, orders):
    """Load the order, set its discount, save it and return it."""
    order = orders.load(order_id)
    if order.customer == "staff":
        discount = order.total_cents * 30 // 100
    elif order.customer == "member" and order.total_cents >= 100_000:
        discount = order.total_cents * 15 // 100
    elif order.customer == "member":
        discount = order.total_cents * 5 // 100
    else:
        discount = 0
    confirmed = replace(order, discount_cents=discount)
    orders.save(confirmed)
    return confirmed
