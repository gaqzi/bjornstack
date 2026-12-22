// Package web serves a handler of its own.
package web

import "net/http"

// New returns the handler.
func New() http.Handler { return http.NotFoundHandler() }
