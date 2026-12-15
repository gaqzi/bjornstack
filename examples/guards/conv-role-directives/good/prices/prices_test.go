package prices_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/guards/conv-role-directives/good/prices"
)

func TestClient_Price(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Price", "120")
	}))
	t.Cleanup(srv.Close)
	c := prices.New(srv.Client(), srv.URL)

	got, err := c.Price(t.Context(), "apple")

	if err != nil || got != 120 {
		t.Fatalf("expected 120, got %d, %v", got, err)
	}
}
