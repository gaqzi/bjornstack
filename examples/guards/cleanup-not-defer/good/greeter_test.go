// Follows languages/go.md test-helper, catalog b-cleanup-not-defer:
// startServer registers the server's Close with t.Cleanup, so it runs
// after the test is done with the server.
package good_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/guards/cleanup-not-defer/good"
)

func startServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(good.Greeter())
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestGreeter_ServeHTTP(t *testing.T) {
	url := startServer(t)

	resp, err := http.Get(url + "/?name=ada")
	require.NoError(t, err, "expected the server to answer")
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err, "expected to read the body")

	require.Equal(t, "hello ada", string(body), "expected a greeting")
}
