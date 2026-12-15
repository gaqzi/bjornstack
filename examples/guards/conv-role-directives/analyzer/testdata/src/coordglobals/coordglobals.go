// Package coordglobals holds a coordinator that reads globals.
package coordglobals

import (
	"errors"
	"expvar"
	"os"
)

// ErrEmpty is a sentinel coordinators may read.
var ErrEmpty = errors.New("empty")

var errQuiet = errors.New("quiet")

var checkouts = expvar.NewInt("checkouts")

var defaultCurrency = "EUR"

// Checkout coordinates a checkout.
//
//bs:coordinator
type Checkout struct{ currency string }

// Run reads globals.
func (c Checkout) Run() (string, error) {
	checkouts.Add(1)
	_ = errQuiet
	_ = os.Args // want `coordinator method Run reads package-level var os.Args`
	if c.currency == "" {
		return defaultCurrency, ErrEmpty // want `reads package-level var coordglobals.defaultCurrency`
	}
	return c.currency, nil
}

func notACoordinator() string { return defaultCurrency }
