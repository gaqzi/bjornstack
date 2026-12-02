# Flag Your Changes, step step-5
TENET: Many More Much Smaller Steps

5. For rollout flags: remove the flag and its dead code path once fully
   rolled out. The removal is its own changeset — ideally mechanical,
   driven by tooling that strips the OFF path from production code
   and tests.
