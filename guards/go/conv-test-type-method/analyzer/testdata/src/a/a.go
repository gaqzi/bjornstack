package a

// LineItem is the type under test.
type LineItem struct{ Price, Qty int }

// Total returns the price times the quantity.
func (l LineItem) Total() int { return l.Price * l.Qty }
