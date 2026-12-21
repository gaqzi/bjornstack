// Package app answers order requests.
package app

import (
	"errors"
	"net/http"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/bad/store"
)

// Status returns the HTTP status for reading order id and reserving
// qty of item.
func Status(id, item, qty int) int {
	if _, err := store.Get(id); errors.Is(err, store.ErrNotFound) {
		return http.StatusNotFound
	}
	if err := store.Reserve(item, qty); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
