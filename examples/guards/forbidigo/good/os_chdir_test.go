// Passes a-no-os-chdir: the test changes directory with t.Chdir (forbidigo).
// Catalog row a-no-os-chdir (docs/guards/go-catalog.md), source go.md test-isolation.

package good_test

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/guards/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestReadName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "name.txt"), []byte("ada"), 0o600), "expected the file to be written")
	t.Chdir(dir)

	got, err := good.ReadName()

	require.NoError(t, err, "expected the name to be read")
	require.Equal(t, "ada", got, "expected the name")
}
