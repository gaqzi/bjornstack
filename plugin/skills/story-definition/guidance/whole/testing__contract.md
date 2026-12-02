# Contract Testing
TENET: No Shared Fate

1. **classify-direction.** Classify the direction: are you consuming an external party's service,
   or providing a service that others consume? Both directions can apply
   to the same boundary.
   - Consuming: continue at step 2.
   - Providing: continue at step 3.
   - Bad: one suite that mixes your assumptions about a service you
     consume with another service's assumptions about you.
2. **step-2.** Consumer-side (we depend on them):
   1. **identify-what-you-use.** Identify what you actually use — the specific endpoints, fields,
      and behaviors your code relies on. Not the full API surface.
      - Good: the expectations start from your code's actual calls, not
        from their docs; such as the two fields your handler reads from
        a response, or an error status your code retries on.
      - Bad: a test for every endpoint in the provider's documentation,
        including ones your code never calls.
   2. **tests-against-stub.** Encode those expectations as tests that run against a stub of the
      external service. These tests verify your assumptions, not their
      implementation.
   3. **validate-against-artifact.** When the external party publishes a contract artifact (schema,
      spec), validate your expectations against it. When they don't,
      your consumer tests serve as the living spec — drift surfaces
      when integration or production signals show a mismatch.
3. **step-3.** Provider-side (they depend on us):
   1. **collect-consumer-contracts.** Collect contracts from consumers — the expectations they've
      encoded about your service's behavior.
   2. **run-contracts-against-implementation.** Run those contracts against your actual implementation as part
      of your test suite.
   3. **failing-contract-blocks-change.** A failing consumer contract blocks the change — you're about
      to break a consumer.

OUTCOMES:
- External dependencies are tested without requiring the external service
  to be running.
- Contract test failures identify which party's expectations changed,
  not just that "something is broken."
- Provider-side changes that would break consumers are caught before
  release.

MISAPPLICATIONS:
- Mirroring the external service's full API surface instead of
  covering only what you actually use — a maintenance burden that
  tracks their API evolution, not your needs.
- Treating contracts as a substitute for BB integration tests —
  contracts verify agreements hold, not that your code handles the
  responses correctly.
SKIP WHEN: The external dependency is fully under your control (same
team, same deploy pipeline) — a black box integration test covers the
boundary directly without needing a contract layer.
