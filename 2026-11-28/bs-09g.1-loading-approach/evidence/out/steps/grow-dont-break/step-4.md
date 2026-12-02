# Grow Don't Break, step step-4
TENET: No Shared Fate

4. For internal contracts (you control all consumers): grow then
   subtract — migrate every consumer to the new version, then remove
   the old.
   - Ordering matters: add new, migrate consumers, remove old — never
     remove before all consumers have moved. This is the Tidy or Change
     pattern: structural addition and behavioral migration as separate
     steps.
   - No deprecation period needed because you can change both sides.
   - When migration spans multiple PRs, track the phases explicitly so
     the old version isn't forgotten.
   - Good: the old version is removed only after its last consumer has
     moved; such as add, migrate, and remove within one PR, or the new
     version behind a flag, made the default once every consumer uses it,
     then the flag removed along with the old path.
