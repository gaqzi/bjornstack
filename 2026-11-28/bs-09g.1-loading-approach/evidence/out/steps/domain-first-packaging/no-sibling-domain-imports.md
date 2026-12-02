# Domain-First Packaging, step no-sibling-domain-imports
TENET: Structure Is Intent

5. **no-sibling-domain-imports.** Point imports inward, not sideways — domain packages depend on foundational or shared-contract packages, never on sibling domains directly. When two domains need to communicate, they share an interface or a coordinating layer mediates.
   - Good: sibling domains never import each other; such as a coordinating service that imports both and orchestrates between them, or a shared interface both domains implement against.
   - Bad: the cart package importing the pricing package directly to compute a total.
