// Passes a-paralleltest-bb: a parallel test tears down with t.Cleanup (paralleltest check-cleanup).
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md), source go.md test-isolation, test-helper.

package test_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_FromFile(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), "names")
	require.NoError(t, os.WriteFile(name, nil, 0o600), "expected a temp file")

	got := greet(t, name)

	require.Equal(t, "hello, "+name+"\n", got, "expected the file name greeted")
}
