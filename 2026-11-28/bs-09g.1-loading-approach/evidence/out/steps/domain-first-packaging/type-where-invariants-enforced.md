# Domain-First Packaging, step type-where-invariants-enforced
TENET: Structure Is Intent

3. Place types where their invariants are enforced — ask: which package validates, constrains, or transforms this type? That package owns it. When ownership is unclear, analyze the usage and mutation patterns, group the collaborating types, propose a domain concept that names the grouping, and present the options to a human. "These three types are always used together around pricing logic — I'd call this a `pricing` boundary" is actionable; "where should this type go?" is not.
   - Good: the type lives with what enforces its invariants; such as one domain that owns it while others import it, a small contract package scoped to one boundary for an event no single domain owns, or a separate type per domain, translated at the boundary, when each domain has its own rules.
   - Bad: a `models` or `types` package that collects every shared type without asking which of these cases applies.
