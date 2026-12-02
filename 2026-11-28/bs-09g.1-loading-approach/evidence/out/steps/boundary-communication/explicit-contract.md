# Boundary Communication, step explicit-contract
TENET: No Shared Fate

3. Make the contract explicit — the owner exposes data through a public
   interface: exported functions and types at the package level, API
   endpoints or event schemas at the service level. Everything behind the
   contract is private. The contract should describe what the owner
   provides, not how it works inside.
   - Good: the owner decides what crosses the boundary and nothing behind
     it is reachable; such as exported functions and types at the package
     level, or an API endpoint or event schema the owner publishes at the
     service level.
