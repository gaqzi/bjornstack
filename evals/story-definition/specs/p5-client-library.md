Provisional: agent-drafted, not owner-approved

---

We publish a Go client library as a public module. Outside developers import it to call our public REST API for orders. I want to improve it without breaking the people who use it.

What exists today:

- The API now offers cursor pagination.
- The library has a method ListOrders(ctx) that returns every order at once. It times out for large accounts. Many outside callers use it.
- Errors reach callers as plain strings, and callers match on those strings.
- Callers ask for errors they can check in code. They want to tell apart not found, rate limited, and invalid input. Invalid input can have several fields wrong at once.
- The library has an HTTP transport and a recorded-response transport. Callers use the recorded one in their own tests.
- Some callers write their own transports against the library's transport interface.
- Callers have asked for a third transport, which needs one more method on that interface.
- A major version is planned for next year.

What I want:

1. List calls support the API's cursor pagination.
2. Large accounts can list all their orders without timing out.
3. I would like to stop maintaining ListOrders(ctx) one day.
4. Callers get what they asked for about errors.
5. Callers can see what was wrong with an invalid request.
6. The people who use the library today keep trusting it.
7. The third transport can be added, and callers' existing tests with the recorded-response transport keep passing.
