# Test Data Builders, step step-6
TENET: Highlight the Difference

6. Declare the builder's edge cases: everything that isn't the happy
   path — invalid, unexpected, or merely quirky values a consumer has
   to handle, or at least be aware of. "Edge cases" is the one name
   for all of them.
   - Each edge case is a named variant built with the modifiers and
     state methods above. A test that needs one specific case calls
     the variant directly.
   - The builder also returns every edge case as a collection of name
     and fresh builder, for tests that must be robust to all of them:
     a `NoEmail` variant shows up as `NoEmail: <the builder NoEmail()
     returns>`. The collection is a convenience for iterating, not a
     second place to define cases. Returning builders lets the caller
     add its own overrides, such as a unique identifier, before
     building.
   - Find them by walking every field and asking what it can hold
     that the realistic default never does. A missing required
     field, empty and absent collections, timestamps in two different
     time zones, data as an older version stored it — these
     illustrate what the walk turns up, not a list to copy.
   - A type with no builder, such as a bare timestamp, still declares
     its edge cases under the entry point, as a collection of name
     and value, once an interface with a compliance suite takes or
     returns it.
