# Grow Don't Break, step step-5
TENET: No Shared Fate

5. For external contracts (library consumers, API clients you don't
   control): deprecate rather than break. Mark the old version as
   deprecated, document its replacement, and let it continue to function.
   - When the deprecated field isn't load-bearing for consumers, the wire
     contract can hold — a field that returns empty data isn't broken at
     the protocol level, even though the business meaning changed.
   - When consumers depend on the field's value for display or logic,
     step 3 applies instead: add a new field with the new meaning, keep
     the old field returning its documented value.
   - Accumulate deprecations until the maintenance cost justifies a major
     version that batches the removals.
   - Security vulnerabilities require urgent action — contact affected
     consumers, coordinate a timeline, and prepare to break. Most
     security issues aren't immediate shutdowns but "fix as quickly as
     possible so we don't have to shut down." Act in conjunction with
     those who depend on you, not unilaterally.
