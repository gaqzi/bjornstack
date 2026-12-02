# Failure Identity, step step-5
TENET: Fail Early and Loud

5. Write the message for the human who must fix the problem: what
   failed, the values involved, and what was expected.
   - Good: the message names what failed, the values and what was
     expected, such as `read order "order-42": parse
     /data/order-42.json: line 3: want "}", got end of file`, or
     `set quantity of order "order-42": 250, want 1 to 100`.
   - Bad: `read failed`.
