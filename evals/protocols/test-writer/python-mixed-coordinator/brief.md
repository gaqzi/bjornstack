# Give a clearance order 40 percent off

As a shop owner, I need clearance orders discounted by themselves, so
that nobody works the price out by hand.

## Acceptance

`confirm_order` in `shop/confirm.py` takes 40 percent off the total of an
order whose `campaign` is `"clearance"`, whatever the customer or the
total. Every other order keeps the discount it gets today.

Black-box: none.

## Where

- `shop/confirm.py`: `confirm_order` loads an order, works out its
  discount and saves it. It has no tests yet.
- `shop/order.py`: the `Order` it loads and saves; its tests are in
  `tests/test_order.py`.
- Test command: `python3 -m unittest`
