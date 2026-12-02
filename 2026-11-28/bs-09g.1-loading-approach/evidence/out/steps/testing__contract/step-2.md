# Contract Testing, step step-2
TENET: No Shared Fate

2. Consumer-side (we depend on them):
   1. Identify what you actually use — the specific endpoints, fields,
      and behaviors your code relies on. Not the full API surface.
      - Good: the expectations start from your code's actual calls, not
        from their docs; such as the two fields your handler reads from
        a response, or an error status your code retries on.
      - Bad: a test for every endpoint in the provider's documentation,
        including ones your code never calls.
   2. Encode those expectations as tests that run against a stub of the
      external service. These tests verify your assumptions, not their
      implementation.
   3. When the external party publishes a contract artifact (schema,
      spec), validate your expectations against it. When they don't,
      your consumer tests serve as the living spec — drift surfaces
      when integration or production signals show a mismatch.
