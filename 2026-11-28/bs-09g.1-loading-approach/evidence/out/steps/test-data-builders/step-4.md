# Test Data Builders, step step-4
TENET: Highlight the Difference

4. Provide named modifiers for single-field overrides and a
   general-purpose mutation mechanism for one-off adjustments.
   - Each named modifier sets one field to a caller-specified
     value. Tests compose modifiers to express their scenario —
     the combination of modifiers IS the test's intent.
   - When a test needs a field combination that doesn't recur, use
     a mutation function rather than a dedicated modifier. This
     prevents the builder API from growing unbounded with
     single-use methods.
   - Good: the overrides say what the test is about; such as
     `a.User(withEmail("x"))` composing named modifiers, or a mutation
     function for a one-off field combination.
