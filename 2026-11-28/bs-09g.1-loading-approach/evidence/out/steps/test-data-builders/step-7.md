# Test Data Builders, step step-7
TENET: Highlight the Difference

7. Use builders for both test input and expected values. The same
   builder that creates setup data constructs the expected object
   for assertions. When a test overrides one field, the expected
   value uses the same builder with the same overrides — making the
   assertion highlight exactly what the operation should have
   changed.
