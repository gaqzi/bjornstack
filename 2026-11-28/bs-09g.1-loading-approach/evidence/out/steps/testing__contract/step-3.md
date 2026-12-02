# Contract Testing, step step-3
TENET: No Shared Fate

3. Provider-side (they depend on us):
   1. Collect contracts from consumers — the expectations they've
      encoded about your service's behavior.
   2. Run those contracts against your actual implementation as part
      of your test suite.
   3. A failing consumer contract blocks the change — you're about
      to break a consumer.
