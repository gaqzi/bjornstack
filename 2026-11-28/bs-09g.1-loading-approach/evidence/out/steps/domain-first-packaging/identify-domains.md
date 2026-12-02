# Domain-First Packaging, step identify-domains
TENET: Structure Is Intent

1. **identify-domains.** Identify the domains the system owns — each cohesive business concept or capability is a candidate package. The test: can you describe what this package *does* using a business noun, not a technical role?
   - Bad: top-level packages named `http`, `database`, and `cache` — they describe how the system is built, not what it does.
