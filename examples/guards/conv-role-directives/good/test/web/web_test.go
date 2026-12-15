// Black-box test of the web package: under a test/ path, serving the
// real handler on a port is what the rule asks for.
package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/guards/conv-role-directives/good/web"
)

func TestServer(t *testing.T) {
	srv := httptest.NewServer(web.Handler{})
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Get(srv.URL + "/abc")

	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %v", err)
	}
}
