# Flag Your Changes, step step-1
TENET: Many More Much Smaller Steps

1. Decide during design what — if anything — needs a flag.
   - Prefer designs that grow the system over designs that flag it.
     A new endpoint, a new API version (whether /v2 or content-type
     negotiation), a new capability — these are inherently opt-in.
     Consumers choose when to adopt. No flag needed. This is Grow
     Don't Break's "add alongside" applied at the feature level.
   - When access must be controlled, prefer gating at the UI layer —
     access controls, feature visibility — over code-level flags. UI
     gating keeps conditional paths out of the backend.
     - Good: when the design can isolate the change, no backend code
       path branches on a flag; such as a new endpoint consumers opt
       into, or a feature shown only to users that access controls let
       in.
     - Bad: a code-level flag around a new endpoint that nothing calls
       until a consumer opts in.
   - Code-level flags create optionality — the ability to verify
     progressively and reverse quickly — for changes to existing
     behavior that are uncertain or risky. When the change is a known
     fix (the old behavior was never correct), ship directly — there's
     nothing worth rolling back to. Either way, the decision is
     explicit in the design.
   - When flagging: each independent behavior change is its own flag;
     avoid nesting flags within flags.
   - When unsure: state what the change affects and whether existing
     users would notice, then recommend.
