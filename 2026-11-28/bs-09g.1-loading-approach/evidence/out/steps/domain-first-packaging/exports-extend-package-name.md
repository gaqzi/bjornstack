# Domain-First Packaging, step exports-extend-package-name
TENET: Structure Is Intent

4. Name exports to extend the package name, not echo it — the qualified path already provides context, so the export adds what's new. `mail.Message` over `mail.Mail`; `cart.Item` over `cart.CartItem`. Repetition in the qualified name is a signal the export isn't pulling its weight.
