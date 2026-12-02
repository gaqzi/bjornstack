# Failure Identity, step step-4
TENET: Fail Early and Loud

4. When one operation reports several problems at once, ask what the
   caller acts on. If it acts on the whole, report one failure. If it
   acts on each part, report one failure per part.
   - Good: the failures follow what the caller acts on, such as one
     "invalid input" failure listing every problem with a submitted
     form, which the caller rejects as a whole, or a batch of ten
     orders reporting each order's failure on its own, which the
     caller handles order by order.
   - Bad: ten orders' failures merged into one, so a caller checking
     for "not found" treats the whole batch as not found.
