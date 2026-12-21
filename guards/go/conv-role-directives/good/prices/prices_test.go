package prices_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/prices"
)

func TestClient_Price(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Price", "120")
	}))
	t.Cleanup(srv.Close)
	c := prices.New(srv.Client(), srv.URL)

	got, err := c.Price(t.Context(), "apple")

	require.NoError(t, err, "expected the service to price the SKU")
	require.Equal(t, 120, got, "expected the service's price")
}
