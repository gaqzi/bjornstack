// Package app is the fixture's caller.
package app

import (
	"errors"

	"example.com/fixture/store"
)

// Status maps store failures to a status code.
func Status(n int) int {
	err := store.Get(n)
	var verr *store.ValidationError
	if errors.Is(err, store.ErrNotFound) {
		return 404
	}
	if errors.As(err, &verr) {
		return 400
	}
	if _, ok := errors.AsType[store.QuotaError](err); ok {
		return 429
	}
	if err == store.ErrClosed {
		return 503
	}
	return 500
}
