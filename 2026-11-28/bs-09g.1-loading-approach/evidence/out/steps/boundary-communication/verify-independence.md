# Boundary Communication, step verify-independence
TENET: No Shared Fate

5. Verify independence — change something behind the contract: a private
   function, an internal data structure, how data is stored. If any
   consumer would notice, the boundary leaks — something private is being
   depended on directly. The contract types themselves (exported structs,
   API schemas) are meant to be depended on; changes to those are
   additive, not breaking — Grow Don't Break governs how contracts evolve.
