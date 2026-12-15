package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/guards/conv-role-directives/good/web"
)

func TestHandler_ServeHTTP(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/abc", nil)

	web.Handler{}.ServeHTTP(rec, req)

	if rec.Body.String() != "4" {
		t.Fatalf("expected 4, got %q", rec.Body.String())
	}
}
