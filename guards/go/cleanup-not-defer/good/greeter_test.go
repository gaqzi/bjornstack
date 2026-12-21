// Follows languages/go.md test-helper, catalog b-cleanup-not-defer:
// startGreetingService registers the stub service's Close with
// t.Cleanup, so it runs after the test is done with the service.
package good_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/good"
)

// startGreetingService stubs the greeting service across the boundary
// (languages/go.md test-http).
func startGreetingService(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//nolint:errcheck // a failed write fails the test's request, which reports it
		fmt.Fprintf(w, "hello %s", r.URL.Query().Get("name"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestGreeting(t *testing.T) {
	url := startGreetingService(t)

	got, err := good.Greeting(t.Context(), http.DefaultClient, url, "ada")

	require.NoError(t, err, "expected the service to answer")
	require.Equal(t, "hello ada", got, "expected a greeting")
}
