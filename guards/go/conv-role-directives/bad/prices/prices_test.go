// Rule: languages/go.md test-http; catalog row c-test-http. The edge is
// tested against a hand-written imitation of its HTTP client, and no
// test starts a server.
package prices_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices"
)

type fakeDoer struct{ price string }

func (f fakeDoer) Do(*http.Request) (*http.Response, error) {
	h := http.Header{}
	h.Set("X-Price", f.price)
	return &http.Response{Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func TestClient_Price(t *testing.T) {
	c := prices.New(fakeDoer{price: "120"}, "http://prices")

	got, err := c.Price(context.Background(), "apple")

	if err != nil || got != 120 {
		t.Fatalf("expected 120, got %d, %v", got, err)
	}
}
