// Passes c-test-artifacts (v-test-writes): the page for a person goes in
// t.ArtifactDir(), scratch files in t.TempDir().
// Source: languages/go.md test-artifacts.
package good_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/good"
)

func TestRender_WritesPageForInspection(t *testing.T) {
	out := good.Render(12500)

	require.NoError(t, os.WriteFile(filepath.Join(t.ArtifactDir(), "render.html"), out, 0o600), "expected to write the page")
}

func TestRender_RoundTripsThroughAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "render.html")
	require.NoError(t, os.WriteFile(path, good.Render(12500), 0o600), "expected to write the page")

	got, err := os.ReadFile(path)

	require.NoError(t, err, "expected to read the page back")
	require.Equal(t, "<p>total 125.00</p>\n", string(got), "expected the page to survive the round trip")
}
