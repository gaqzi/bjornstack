# Failure Identity, step step-3
TENET: Fail Early and Loud

3. Translate where a failure enters your code from outside. The unit
   that reads the file, queries the database or calls the service
   reports its own identities and never passes the outside one on.
   Every unit above it adds what it was doing to the message and
   passes the failure on unchanged, unless handling that failure is
   the unit's whole job, like a retry wrapper or a handler choosing a
   status.
   - Good: the unit that calls outside keeps the outside message but
     not its identity, and reports its own identity if it has one,
     such as the order store turning "file does not exist" into
     `NotFound`, or the client for a shipping service turning its
     HTTP 404 into `NotFound`.
   - Good: a unit above adds what it was doing and passes the failure
     on unchanged, or handles it as its whole job, such as the
     coordinator returning `fulfil order "order-42": ` followed by the
     store's failure, or the handler answering 404 for `NotFound`.
   - Bad: the store wraps "file does not exist" so its callers can
     match it, and moving the store to a database breaks them.
   - Bad: a coordinator switches on its collaborators' failures to
     retry one and rename another. Retrying belongs in a unit that
     wraps the collaborator.
