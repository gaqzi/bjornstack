# Contract Testing, step step-1
TENET: No Shared Fate

1. Classify the direction: are you consuming an external party's service,
   or providing a service that others consume? Both directions can apply
   to the same boundary.
   - Consuming: continue at step 2.
   - Providing: continue at step 3.
   - Bad: one suite that mixes your assumptions about a service you
     consume with another service's assumptions about you.
