# Intentionally Public, step step-4
TENET: Structure Is Intent

4. When a caller needs an unexported detail, treat it as a design signal — restructure the boundary or introduce an internal package rather than promoting the detail to the public contract.
   - Good: the caller gets what it needs while the detail stays out of the public contract; such as an internal sub-package your own code and tests can import, or a reshaped boundary where the caller uses a public operation instead of the detail.
   - Bad: exporting an internal helper as-is because one caller asked for it, without asking whether it belongs in the contract.
