package a

// Cart is the type under test.
type Cart struct{}

// Total is the method under test.
func (Cart) Total() int { return 0 }
