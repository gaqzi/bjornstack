# Failure Identity
TENET: Fail Early and Loud

1. **give-failure-identity.** Give a failure an identity, something a caller can compare rather
   than read, only when some caller handles it differently from other
   failures: retries it, creates the missing thing, asks the user to
   fix their input, answers with a specific status. Logging it doesn't
   count, whether or not the caller carries on.
   - Good: an identity where a caller handles it differently, such as
     "order not found", which the handler answers with 404, or "syntax
     error at line N" from a parsing library whose callers aren't
     known: the input is the caller's to fix.
   - Good: no identity where no caller handles it differently, such as
     "config file is not valid JSON", which the only caller prints
     before exiting, or a failed cache refresh that a background job
     logs before carrying on.
   - Bad: an identity for "not valid JSON" added only so a test can
     check it.
2. **compare-identity-not-text.** Make the identity something the caller compares, never text it
   searches. Put the values the caller needs in it as data, and
   document it with the operation that reports it.
   - Good: the caller compares the identity and reads the values as
     data, such as a `NotFound` failure carrying order ID `order-42`,
     or a result whose status field, separate from its message, is
     `not_found` and whose `orderId` field is `order-42`.
   - Bad: the caller checks whether the message contains "not found",
     or reads the order ID back out of the text.
3. **translate-at-entry.** Translate where a failure enters your code from outside. The unit
   that reads the file, queries the database or calls the service
   reports its own identities and never passes the outside one on.
   Every unit above it adds what it was doing to the message and
   passes the failure on unchanged, unless handling that failure is
   the unit's whole job, like a retry wrapper or the unit a handler
   calls to choose a status.
   - Good: the unit that calls outside keeps the outside message but
     not its identity, and reports its own identity if it has one,
     such as the order store turning "file does not exist" into
     `NotFound`, or the client for a shipping service turning its
     HTTP 404 into `NotFound`.
   - Good: a unit above adds what it was doing and passes the failure
     on unchanged, or handles it as its whole job, such as the
     coordinator returning `fulfil order "order-42": ` followed by the
     store's failure, or the unit a handler calls to choose a status
     answering 404 for `NotFound`.
   - Bad: the store wraps "file does not exist" so its callers can
     match it, and moving the store to a database breaks them.
   - Bad: a coordinator switches on its collaborators' failures to
     retry one and rename another. Retrying belongs in a unit that
     wraps the collaborator.
4. **split-by-what-caller-acts-on.** When one operation reports several problems at once, ask what the
   caller acts on. If it acts on the whole, report one failure. If it
   acts on each part, report one failure per part.
   - Good: the failures follow what the caller acts on, such as one
     "invalid input" failure listing every problem with a submitted
     form, which the caller rejects as a whole, or a batch of ten
     orders reporting each order's failure on its own, which the
     caller handles order by order.
   - Bad: ten orders' failures merged into one, so a caller checking
     for "not found" treats the whole batch as not found.
5. **message-for-the-fixer.** Write the message for the human who must fix the problem: what
   failed, the values involved, and what was expected.
   - Good: the message names what failed, the values and what was
     expected, such as `read order "order-42": parse
     /data/order-42.json: line 3: want "}", got end of file`, or
     `set quantity of order "order-42": 250, want 1 to 100`.
   - Bad: `read failed`.
6. **test-identity-and-facts.** Test the identity where there is one, and the facts in the message
   always, never its wording.
   - Good: the test compares the identity, if any, and checks facts,
     not wording, such as the failure being `NotFound` for order ID
     `order-42` with a message that mentions `order-42`, or a corrupt
     order file failing and not being `NotFound`.
   - Bad: the message contains "could not be found".

OUTCOMES:
- No caller reads message text to decide what to do.
- Every identity has a caller that branches on it, or documentation
  that promises it.
- No outside system's identity is visible above the unit that calls
  that system.
- Rewording a message, keeping its facts, breaks no caller and no
  test.
- Every message names the values involved, so a human can act on it
  without reading the code.

MISAPPLICATIONS:
- A full catalogue of identities for a boundary whose callers only log
  and stop. Every one is contract to maintain, and none is checked.
- A unit that talks to an outside system wrapping the outside failure
  so its identity survives.
  Examples:
  - A web handler answers 404 because the database driver reported
    "no rows", two layers down.
- Identity carried in the text: codes, prefixes or fixed phrases that
  callers or tests match on. It is still message parsing.
- A combined failure checked for one cause, so that one cause decides
  how the caller handles all the others.

SKIP WHEN: The failure never leaves the unit that reports it: it is
handled there, and nothing outside ever sees it.
