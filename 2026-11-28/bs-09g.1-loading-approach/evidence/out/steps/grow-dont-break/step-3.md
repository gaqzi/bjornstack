# Grow Don't Break, step step-3
TENET: No Shared Fate

3. When a change appears subtractive, add the new version alongside the
   old. The old version continues to work — for now.
   - A rename becomes a new field plus deprecation of the old.
   - A behavior change becomes a new endpoint with the new behavior.
   - A type narrowing becomes a new stricter type alongside the original.
   - A member every implementer must supply goes on a new contract that
     extends the old; existing implementers keep satisfying the old one.
   - Good: consumers of the old version notice nothing while the new one
     exists; such as a renamed field added beside the old one, or a v1
     endpoint kept as a thin wrapper that calls v2 and maps the response
     back to v1's shape.
