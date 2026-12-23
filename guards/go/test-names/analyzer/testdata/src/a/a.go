package a

// Cart is the type under test.
type Cart struct{}

// Total is the method under test.
func (Cart) Total() int { return 0 }

// Reset has a pointer receiver.
func (*Cart) Reset() {}

// Add shares its name, but for case, with add.
func (Cart) Add() {}

func (Cart) add() {}

func (Cart) clearAll() {}

// Basket gets Total by embedding Cart.
type Basket struct{ Cart }

// Pricer is an interface type.
type Pricer interface{ Price() int }

// Stack is a generic type.
type Stack[T any] struct{}

// Push is a method of a generic type.
func (Stack[T]) Push(T) {}

// Box has an exported field and no method.
type Box struct{ Size int }

// Shelf has a field spelled as its method, but for case.
type Shelf struct{ width int }

// Width is the method beside the field.
func (s Shelf) Width() int { return s.width }

// Default is a variable whose type has methods.
var Default Cart

// NewCart is a function, not a type.
func NewCart() Cart { return Cart{} }
