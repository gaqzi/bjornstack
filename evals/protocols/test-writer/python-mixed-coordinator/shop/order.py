"""An order in the shop."""

from dataclasses import dataclass


@dataclass(frozen=True)
class Order:
    order_id: str
    customer: str
    campaign: str
    total_cents: int
    discount_cents: int = 0

    def to_pay_cents(self):
        """Return what the customer pays once the discount is off."""
        return self.total_cents - self.discount_cents
