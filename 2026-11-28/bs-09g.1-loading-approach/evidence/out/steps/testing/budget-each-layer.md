# Test Layer Selection, step budget-each-layer
TENET: Don't Fly Blind

4. Budget each layer differently. Black box integration tests: one happy
   path and one unhappy path per boundary — they're slow, so each must
   earn its place. Contract tests: cover what we actually use and depend
   on. End-to-end tests: major flows and areas with the most risk. The
   balance requires judgment — when unclear, ask what failure would be
   most expensive to miss, and test that path.
