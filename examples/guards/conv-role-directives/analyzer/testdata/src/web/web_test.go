package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"web"
)

func TestHandler(t *testing.T) {
	_ = httptest.NewServer(web.New())                    // want `unit test serves web's own handler with httptest`
	_ = httptest.NewServer(web.Handler{})                // want `unit test serves web's own handler`
	_ = httptest.NewServer(http.HandlerFunc(web.Health)) // want `unit test serves web's own handler`
	_ = httptest.NewServer(http.NotFoundHandler())
	web.New().ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), "GET", "/", nil))
}
