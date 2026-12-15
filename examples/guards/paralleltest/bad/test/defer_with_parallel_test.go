// Breaks a-paralleltest-bb: a parallel test tears down with defer (paralleltest check-cleanup).
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md), source go.md test-isolation, test-helper.

package test_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_FromFile(t *testing.T) {
	t.Parallel()
	f, err := os.CreateTemp("", "names")
	require.NoError(t, err, "expected a temp file")
	defer os.Remove(f.Name())

	got := greet(t, f.Name())

	require.Equal(t, "hello, "+f.Name()+"\n", got, "expected the file name greeted")
}
