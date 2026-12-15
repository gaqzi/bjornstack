// Package edgeserved is an edge tested against a test server.
//
//bs:edge
package edgeserved

import "net/http"

// Fetch calls the outside system.
func Fetch(c *http.Client, url string) (*http.Response, error) {
	return c.Get(url)
}
