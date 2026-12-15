// Package shop holds the domain types the builders build.
package shop

// Order is an order.
type Order struct {
	ID     string
	Total  int
	Weight float64
	Note   string
	Lines  []Line
	Hook   func()
	Buyer  Buyer
}

// Line is one order line.
type Line struct {
	SKU string
	Qty int
}

// Buyer places orders.
type Buyer struct{ Name string }

// Receipt has no builder.
type Receipt struct{ Total int }
