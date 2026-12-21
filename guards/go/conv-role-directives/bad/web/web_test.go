package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/web"
)

func TestHandler_ServeHTTP(t *testing.T) {
	// Rule: languages/go.md test-http; catalog row c-test-http. A
	// handler's unit test serves it on a real port instead of calling
	// ServeHTTP.
	srv := httptest.NewServer(web.Handler{})
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/abc")

	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %v", err)
	}
}
