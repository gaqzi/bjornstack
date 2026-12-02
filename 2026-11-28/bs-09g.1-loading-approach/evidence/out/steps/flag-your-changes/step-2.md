# Flag Your Changes, step step-2
TENET: Many More Much Smaller Steps

2. Name and classify the flag before creating it.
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
