# Black Box Integration Testing, step enter-through-public-interface
TENET: Don't Fly Blind

1. Enter through the public interface. Identify how consumers interact with
   the system — HTTP endpoints, browser interactions, CLI commands. The test
   sends a request through that interface and asserts on what comes back. No
   calling internal functions or importing internal packages.
   - Good: the test reaches the system only as a consumer does; such
     as an HTTP request to the orders endpoint, or a CLI command run
     and its output read.
   - Bad: seeding an order through the repository package before
     calling the endpoint.
