# Save an order with its discount

As a customer, I need my order saved with the discount I have earned, so
that I pay the right price.

## Acceptance

Add `order.Place(ctx, save, o)` in `internal/order`. It sets the order's
discount, saves the order and returns it as saved. Amounts are in cents,
and part of a cent is dropped.

| Customer | Total | Discount |
|---|---|---|
| member | 100 000 or more | 15 percent |
| member | less | 5 percent |
| anyone else | 100 000 or more | 10 percent |
| anyone else | less | none |

A failure to save is returned with the order's id. The checkout page,
the next story, calls it.

Black-box: none.

## Where

- `internal/order/`: the package; `number.go` and its test show the
  conventions.
- Go 1.26 or later, standard library only.
- Test command: `go test ./...`
