# Failure Identity, step step-2
TENET: Fail Early and Loud

2. Make the identity something the caller compares, never text it
   searches. Put the values the caller needs in it as data, and
   document it with the operation that reports it.
   - Good: the caller compares the identity and reads the values as
     data, such as a `NotFound` failure carrying order ID `order-42`,
     or a result whose status field, separate from its message, is
     `not_found` and whose `orderId` field is `order-42`.
   - Bad: the caller checks whether the message contains "not found",
     or reads the order ID back out of the text.
