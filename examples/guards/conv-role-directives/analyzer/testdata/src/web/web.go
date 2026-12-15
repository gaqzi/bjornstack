// Package web serves HTTP.
package web

import "net/http"

// Handler serves orders.
type Handler struct{}

func (Handler) ServeHTTP(http.ResponseWriter, *http.Request) {}

// New returns the handler.
func New() http.Handler { return Handler{} }

// Health answers health checks.
func Health(http.ResponseWriter, *http.Request) {}
