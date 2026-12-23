package a_test

import (
	"testing"

	"a"
)

// The package under test is a, not this one.
var _ a.Cart

// Cart shares its name with a.Cart and has another method.
type Cart struct{}

// Sum is a method a.Cart lacks.
func (Cart) Sum() int { return 0 }

// Till is a type the package under test lacks.
type Till struct{}

// Open is Till's method.
func (Till) Open() {}

func TestCart_total(t *testing.T) {} // want `test TestCart_total is not named`

func TestCart_reset(t *testing.T) {} // want `test TestCart_reset is not named`

func TestBasket_total(t *testing.T) {} // want `test TestBasket_total is not named`

func TestCart_sum(t *testing.T) {}

func TestCart_add(t *testing.T) {}

func TestTill_open(t *testing.T) {}
