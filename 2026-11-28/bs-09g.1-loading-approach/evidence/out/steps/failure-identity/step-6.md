# Failure Identity, step step-6
TENET: Fail Early and Loud

6. Test the identity where there is one, and the facts in the message
   always, never its wording.
   - Good: the test compares the identity, if any, and checks facts,
     not wording, such as the failure being `NotFound` for order ID
     `order-42` with a message that mentions `order-42`, or a corrupt
     order file failing and not being `NotFound`.
   - Bad: the message contains "could not be found".
