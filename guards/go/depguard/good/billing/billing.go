// Package billing is a recorded old form: .bjornstack/conventions.md
// would record that it stays on encoding/json (v1), so the new-stdlib
// rule leaves paths under billing/ out (scope check for a-new-stdlib,
// go.md old-forms).
package billing

import "encoding/json"

// Invoice is what the billing service sends.
type Invoice struct {
	OrderID string `json:"order_id"`
	Cents   int    `json:"cents"`
}

// Encode writes an invoice as JSON.
func Encode(i Invoice) ([]byte, error) {
	return json.Marshal(i)
}
