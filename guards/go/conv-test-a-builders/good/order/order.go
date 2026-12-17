// Package order holds orders and their totals.
package order

// Order is a customer's order.
type Order struct {
	ID       string
	Lines    []Line
	Note     string
	Discount float64
}

// Line is one SKU, its quantity and its unit price in cents.
type Line struct {
	SKU   string
	Qty   int
	Cents int
}

// Summary is what Summarise returns.
type Summary struct {
	ID    string
	Cents int
	Gift  bool
}

// Summarise totals o and marks a gift note.
func Summarise(o Order) Summary {
	cents := 0
	for _, l := range o.Lines {
		cents += l.Qty * l.Cents
	}
	return Summary{ID: o.ID, Cents: cents, Gift: o.Note == "gift"}
}
