package drift_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/drift"
)

// uberAPI is a GitHub API that answers the comparison of uber-go/guide's pin
// with HEAD with body.
func uberAPI(t *testing.T, body string) *drift.GitHub {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/repos/uber-go/guide/compare/1d60a91aa5e8...HEAD", r.URL.RequestURI(),
			"expected the comparison of the pin with HEAD to be requested")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return drift.NewGitHub(srv.Client(), srv.URL, "")
}

func TestGitHub_Compare_a_file_that_left_its_path_is_gone(t *testing.T) {
	cases := []struct {
		name string
		file string
	}{
		{name: "removed", file: `{"filename":"style.md","status":"removed"}`},
		{name: "renamed", file: `{"filename":"guide.md","status":"renamed","previous_filename":"style.md"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			github := uberAPI(t, `{"status":"ahead","files":[`+tc.file+`]}`)
			comparison, err := github.Compare(t.Context(), uberRepo, uberPin)
			require.NoError(t, err, "expected Compare to give a comparison")

			change, changed, err := comparison.Change(t.Context(), "style.md")

			require.NoError(t, err, "expected Change to read style.md's change")
			require.True(t, changed, "expected Change to report style.md changed")
			require.Equal(t, drift.Change{Gone: true, Patch: ""}, change, "expected Change to report style.md gone")
		})
	}
}

func TestGitHub_Compare_a_comparison_that_cannot_be_trusted_is_an_error(t *testing.T) {
	full := strings.TrimSuffix(strings.Repeat(`{"filename":"other.md","status":"modified"},`, 300), ",")
	cases := []struct {
		name string
		body string
	}{
		{name: "the pin has diverged from HEAD", body: `{"status":"diverged","files":[]}`},
		{name: "the list is cut off at 300 files", body: `{"status":"ahead","files":[` + full + `]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			github := uberAPI(t, tc.body)

			_, err := github.Compare(t.Context(), uberRepo, uberPin)

			require.Error(t, err, "expected Compare to refuse the comparison")
		})
	}
}

func TestGitHub_Compare_owner_and_name_are_escaped_in_every_request(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.RequestURI())
		_, _ = io.WriteString(w, `{"status":"ahead","files":[]}`)
	}))
	t.Cleanup(srv.Close)
	github := drift.NewGitHub(srv.Client(), srv.URL, "")

	comparison, err := github.Compare(t.Context(), "github.com/o?y/r#x", "abc1234")
	require.NoError(t, err, "expected Compare to give a comparison")
	_, err = comparison.File(t.Context(), "style.md")

	want := []string{"/repos/o%3Fy/r%23x/compare/abc1234...HEAD", "/repos/o%3Fy/r%23x/contents/style.md?ref=abc1234"}
	require.NoError(t, err, "expected File to read style.md")
	require.Equal(t, want, got, "expected Compare and File to request escaped paths")
}
