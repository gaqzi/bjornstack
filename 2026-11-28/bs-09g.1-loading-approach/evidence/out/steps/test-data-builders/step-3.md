# Test Data Builders, step step-3
TENET: Highlight the Difference

3. When a builder constructs a related domain object, delegate to
   that object's builder. An order builder that needs a user uses
   the user builder, not inline construction. Defaults stay
   consistent across the dependency chain, and a change to the
   user's defaults propagates automatically.
   - Tests customize composed objects by passing pre-built instances
     as overrides (step 4): "an order, with user (a user, with
     email X)."
   - At build time, the builder resolves relationships between
     composed objects — cross-references, identifiers, and any
     mechanical wiring the domain requires. Tests don't manually
     wire foreign keys.
