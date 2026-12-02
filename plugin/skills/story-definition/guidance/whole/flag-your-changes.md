# Flag Your Changes
TENET: Many More Much Smaller Steps

1. **decide-what-needs-flag.** Decide during design what — if anything — needs a flag.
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
2. **name-and-classify-flag.** Name and classify the flag before creating it.
   - The name describes what `true` activates — readable by an operator
     during an incident without additional context.
     - Good: `true` means the named action is happening; such as
       `payments_swish` (swish payments are active), or
       `disable_online_payments` (online payments are off).
   - Track the flag's lifecycle in the flag system's config, not in
     the name — flags can legitimately change lifecycle. Each flag
     entry carries its state (active, deprecated, retired) and
     retirement metadata (when, why, owner). Retired names cannot be
     reused — lingering config from a previous flag with the same
     name can cause unintended activation.
     - Bad: a name like `payments_swish_rollout` — the flag may become
       a targeting flag, and the name would then be wrong.
   - Rollout flag: temporary. Will this flag still be meaningful after
     100% activation? If no, it's a rollout flag. Capture the removal
     condition in code alongside the flag — a dated annotation, expiry
     marker, or metadata that tooling can discover and escalate when
     the deadline passes. The commitment lives with the code too, not
     only in the flag system.
   - Targeting flag: long-lived. Different behavior for different deploy
     targets or customer segments. Treat as first-class configuration.
3. **wire-behind-flag-off.** Wire the code behind the flag, defaulting to OFF. The new path is
   deployed but inert — integrated on main, buildable by the team,
   but no behavior changes until explicitly enabled. Both flag states
   need coverage: the same test exercised with the flag on and off,
   with assertions appropriate to each state — the OFF path proves
   prod safety, the ON path proves the new behavior is correct.
4. **activate-progressively.** Activate progressively — start with the narrowest useful scope
   (specific users, single environment, canary percentage), widen as
   signals confirm the new path is healthy.
5. **remove-rollout-flags.** For rollout flags: remove the flag and its dead code path once fully
   rolled out. The removal is its own changeset — ideally mechanical,
   driven by tooling that strips the OFF path from production code
   and tests.

OUTCOMES:
- Code integrates to main before behavior is active — the team builds
  on new domain design immediately without waiting for feature completion.
- Each activation widening (off → canary → full) is an independently
  reversible step — rollback is a flag flip, not a redeployment.
- Rollout flags have a defined end-of-life captured in code — tooling
  can discover and surface overdue flags without human memory.

MISAPPLICATIONS:
- Flagging what could be grown — a code-level flag for behavior that
  could have been a new endpoint, version, or UI-gated feature.
  Adding conditional paths when the design could provide isolation.
- Wrapping structure alongside behavior — a flag that covers
  structural foundation and behavioral change together, making
  removal require restructuring instead of just deleting the dead
  path.
- Immortal rollout flags — rollout flags that never get removed
  because "done" was never defined or no one committed to full
  rollout. If both paths must exist permanently, reclassify as
  targeting and engineer accordingly.
SKIP WHEN: The change is trivially small and low-risk — a one-line fix
doesn't need progressive rollout. Also: purely structural changes (Tidy
or Change) — structural changes don't alter behavior and don't need a
flag to be safe.
