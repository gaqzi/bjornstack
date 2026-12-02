# Boundary Communication, step find-shared-data
TENET: No Shared Fate

1. **find-shared-data.** Find the shared data — look for data that more than one unit reads,
   writes, or changes. A database table two services query. A struct two
   packages modify. A global variable read across module boundaries. Each
   instance is a boundary that needs a clear owner. Shared constants and
   read-only configuration don't count — this is about data that at least
   one unit can change.
