# Boundary Communication, step remove-back-doors
TENET: No Shared Fate

4. Remove every back door — any path that bypasses the public contract is
   shared fate waiting to happen. Importing another package's internal
   types, querying another service's database, reading shared mutable
   globals — all the same pattern. Replace each with a call through the
   contract. If the back door accesses data the contract doesn't expose,
   either extend the contract or determine the consumer doesn't need it.
   "Just reading" another unit's internals is still a back door: an
   internal change in the owner will break the reader.
   - Good: the consumer's need is met through the contract or dropped;
     such as the owner adding the missing data to its contract, or
     finding the consumer doesn't need the data and removing the access.
   - Bad: a reporting service that "just reads" another service's
     database tables because it only queries and never writes.
