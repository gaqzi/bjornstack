// Package web serves the checkout over HTTP.
package web

import (
	"net/http"
	"strconv"
)

// Handler answers price checks.
type Handler struct{}

func (Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	//nolint:errcheck // a failed write means the client went away; no one is left to tell
	w.Write([]byte(strconv.Itoa(len(r.URL.Path))))
}
