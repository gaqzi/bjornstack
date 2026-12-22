package web_test

import (
	"net/http/httptest"
	"testing"

	"handlers/legacy/test/web"
)

func TestServer(t *testing.T) {
	srv := httptest.NewServer(web.New()) // want `unit test serves web's own handler with httptest`
	defer srv.Close()
}
