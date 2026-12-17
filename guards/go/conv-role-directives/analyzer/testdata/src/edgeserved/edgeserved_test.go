package edgeserved_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"edgeserved"
)

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, _ = edgeserved.Fetch(srv.Client(), srv.URL)
}
