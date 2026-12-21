// Breaks c-test-artifacts (guards/go/catalog.md, v-test-writes):
// the tests write files to the repository and to an ad-hoc /tmp path,
// not under t.TempDir() or t.ArtifactDir().
// Source: languages/go.md test-artifacts.
package bad_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/bad"
)

func TestRender_WritesPageForInspection(t *testing.T) {
	out := bad.Render(12500)

	require.NoError(t, os.WriteFile("render.html", out, 0o600), "expected to write the page")
}

func TestRender_KeepsRunsUnderTmp(t *testing.T) {
	dir := filepath.Join(os.TempDir(), "render-runs")
	require.NoError(t, os.MkdirAll(dir, 0o700), "expected to create the run dir")

	f, err := os.Create(filepath.Join(dir, t.Name()+".html"))

	require.NoError(t, err, "expected to create the page file")
	require.NoError(t, f.Close(), "expected to close the page file")
}
