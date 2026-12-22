// Black-box test of the shop binary: under internal/test/, running it,
// and calling it on its port, is what the rule asks for. The handler's
// cases are in web's own tests, and the rules of a total are those of the
// order and checkout packages, whose cases belong in their own tests;
// this file keeps one path over HTTP and one through `shop total`.

package web_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestServer(t *testing.T) {
	t.Parallel()
	binary := buildShop(t)

	t.Run("serve", func(t *testing.T) {
		t.Parallel()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, startShop(t, binary)+"/abc", nil)
		require.NoError(t, err, "expected the request to build")

		resp, err := http.DefaultClient.Do(req)

		require.NoError(t, err, "expected the server to answer")
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err, "expected the body to read")
		require.NoError(t, resp.Body.Close(), "expected the body to close")
		require.Equal(t, http.StatusOK, resp.StatusCode, "expected 200")
		require.Equal(t, "4", string(body), "expected the path's length")
	})

	t.Run("total", func(t *testing.T) {
		t.Parallel()
		orders := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(orders, "o1"), []byte("apple\npear\n"), 0o600),
			"expected the order file to write")
		mux := http.NewServeMux()
		mux.Handle("GET /prices/apple", priced("8000"))
		mux.Handle("GET /prices/pear", priced("4000"))
		prices := httptest.NewServer(mux)
		t.Cleanup(prices.Close)

		out, err := exec.CommandContext(t.Context(), binary, "total", orders, "o1", prices.URL).CombinedOutput()

		require.NoError(t, err, "expected shop to total the order, output:\n%s", out)
		require.Equal(t, "10800\n", string(out), "expected a tenth off 120.00")
	})
}

// buildShop builds the shop command and returns the binary's path. The
// test needs -count=1: Go's test cache does not see the sources of a
// binary built in a subprocess, so it would replay a stale pass after
// they change.
func buildShop(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "shop")
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "../../../cmd/shop").CombinedOutput()
	require.NoError(t, err, "expected shop to build, output:\n%s", out)
	return binary
}

// startShop serves the shop binary on a free port until the test ends and
// returns the server's URL.
func startShop(t *testing.T, binary string) string {
	t.Helper()
	// The deadline kills a server that never says where it listens.
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	shop := exec.CommandContext(ctx, binary, "serve", "127.0.0.1:0")
	shop.Stderr = t.Output()
	stdout, err := shop.StdoutPipe()
	require.NoError(t, err, "expected a pipe for shop's output")
	require.NoError(t, shop.Start(), "expected shop to start")
	t.Cleanup(func() {
		cancel()
		require.Error(t, shop.Wait(), "expected shop to serve until it is killed")
	})

	address, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err, "expected shop to print the address it listens on")
	return "http://" + strings.TrimSpace(address)
}

// priced answers as the price service does for a SKU that costs cents.
func priced(cents string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Price", cents)
	}
}
