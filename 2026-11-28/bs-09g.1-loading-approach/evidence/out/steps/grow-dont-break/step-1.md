# Grow Don't Break, step step-1
TENET: No Shared Fate

1. Classify the change to a public contract as additive or subtractive
   by how it behaves, not by how it looks. Consumers include code that
   implements the contract as well as code that calls it.
   - Additive: new fields, new endpoints, new enum values, new optional
     parameters — when every existing consumer that relies only on what
     the contract promises keeps working unchanged.
   - Subtractive: removing, renaming, narrowing types, changing the
     meaning of what exists — including adding a field that alters the
     behavior of existing ones, or adding something existing consumers
     must now supply: a required input for callers, or a member for
     implementers.
   - Bad: calling a new `priority` field additive when it changes how
     the existing `status` transitions work — no field was removed, but
     the meaning of an existing one changed.
