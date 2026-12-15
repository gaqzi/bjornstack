// Package good serves a greeting; its test helper follows languages/go.md
// test-helper (catalog row b-cleanup-not-defer,
// docs/guards/go-catalog.md).
package good

import (
	"fmt"
	"net/http"
)

// Greeter answers every request with a greeting for the name query
// parameter.
func Greeter() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//nolint:errcheck // a failed write means the client went away; no one is left to tell
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("name"))
	})
}
