// Breaks a-no-os-chdir: a test changes directory with os.Chdir (forbidigo).
// Catalog row a-no-os-chdir (guards/go/catalog.md), source go.md test-isolation.

package bad_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestReadName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "name.txt"), []byte("ada"), 0o600), "expected the file to be written")
	require.NoError(t, os.Chdir(dir), "expected to enter the directory")

	got, err := bad.ReadName()

	require.NoError(t, err, "expected the name to be read")
	require.Equal(t, "ada", got, "expected the name")
}
