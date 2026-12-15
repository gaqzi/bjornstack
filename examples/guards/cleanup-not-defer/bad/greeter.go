// Package bad serves a greeting; its test helper breaks languages/go.md
// test-helper (catalog row b-cleanup-not-defer,
// docs/guards/go-catalog.md).
package bad

import (
	"fmt"
	"net/http"
)

// Greeter answers every request with a greeting for the name query
// parameter.
func Greeter() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("name"))
	})
}
