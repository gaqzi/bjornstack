package unimported_test

import (
	"testing"

	"a"
)

var _ a.Cart

// Cart is declared here, outside the package under test.
type Cart struct{}

// Total is a method of the local Cart.
func (Cart) Total() int { return 0 }

// Neither the local Cart nor the imported a.Basket is in the package
// under test.

func TestCart_total(t *testing.T) {}

func TestBasket_total(t *testing.T) {}
