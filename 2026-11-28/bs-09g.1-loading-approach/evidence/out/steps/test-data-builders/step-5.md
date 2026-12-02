# Test Data Builders, step step-5
TENET: Highlight the Difference

5. Extract named state methods for recurring multi-field overrides.
   When multiple tests need the same cluster of field changes,
   extract a method that applies all related fields together.
   Common categories include lifecycle states ("Persisted",
   "Expired") and business-case states ("Grandfathered",
   "OverLimit") — but name the state for what it represents in the
   domain, not for which category it falls into. State methods
   compose with each other and with single-field modifiers.
