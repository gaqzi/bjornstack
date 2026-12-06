# Epic: order taking

## Design

- Packages: orders and catalog.
- Pricing and tax are pure functions kept apart from the payment call
  (compute-or-coordinate#logic-apart-from-collaborators).

## Stories

1. A customer places one order and sees it on the report page for its day.

## Open decisions for the user

1. Which time zone decides the date an order falls on?
   Recommendation: UTC.
2. Which package owns the orders data that the report page also reads?
