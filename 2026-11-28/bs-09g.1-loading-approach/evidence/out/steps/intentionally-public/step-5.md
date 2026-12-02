# Intentionally Public, step step-5
TENET: Structure Is Intent

5. Shape the exports into a coherent surface — the public API should read as a description of what the package does, not a grab-bag of what callers happened to need.
   - Bad: a package exporting `ParseHeader`, `ValidateChecksum`, and `WriteAuditLog` because three different callers each needed one function.
