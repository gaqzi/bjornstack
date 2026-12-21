// Follows languages/go.md test-helper, catalog b-cleanup-not-defer:
// startGreetingService registers the stub service's Close with
// t.Cleanup, so it runs after the test is done with the service.
package good_test

import (
	"fmt"
	"net"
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

// freePort keeps defer: l is closed to free the port, and nothing
// closed leaves the helper (only the port number does). t.Cleanup would
// keep the port bound while the test tries to listen on it.
func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err, "expected a free port to listen on")
	defer func() { _ = l.Close() }()
	addr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok, "expected a TCP address from the listener")
	return addr.Port
}

func TestFreePort_Rebind(t *testing.T) {
	port := freePort(t)

	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))

	require.NoError(t, err, "expected the freed port to be listenable again")
	require.NoError(t, l.Close(), "expected the listener to close")
}

func TestGreeting(t *testing.T) {
	url := startGreetingService(t)

	got, err := good.Greeting(t.Context(), http.DefaultClient, url, "ada")

	require.NoError(t, err, "expected the service to answer")
	require.Equal(t, "hello ada", got, "expected a greeting")
}
