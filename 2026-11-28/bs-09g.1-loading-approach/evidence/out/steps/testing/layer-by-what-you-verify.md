# Test Layer Selection, step layer-by-what-you-verify
TENET: Don't Fly Blind

3. Select the layer by what you're verifying. Unit tests and black box
   integration tests apply to nearly every project. Contract and
   end-to-end tests are adopted per-project based on need; decide at
   setup which ones the project adopts, and record that choice in
   `.bjornstack/conventions.md`.
   - Logic and computation → unit test (per Unit Testing strategy).
   - Behavior as consumers see it → black box integration test. Test
     through the public interface (HTTP for an API, browser for a UI,
     commands for a CLI). Everything outside the service boundary is stubbed —
     this verifies our behavior, not theirs.
   - Agreements with external parties → contract test. Either validate
     a contract provided by an external party, or provide consumer-driven
     contract tests for what we depend on. If we provide something for
     others, validate our integration per their contracts as well.
   - Full flows with all real dependencies → end-to-end test. Nothing
     stubbed — the system talks to real services, real databases, real
     third-party APIs. Runs against production or a non-prod environment
     that mirrors production's dependency graph.
