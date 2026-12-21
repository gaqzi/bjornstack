package identities_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities"
)

func TestUnhandled(t *testing.T) {
	dir, err := filepath.Abs("testdata/fixture")
	require.NoError(t, err)
	pkgs, err := identities.Load(dir, "./...")
	require.NoError(t, err)

	found := identities.Unhandled(pkgs)

	require.Equal(t, []string{
		"store/store.go:10: store.ErrConflict is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)",
		"store/store.go:13: store.ErrClosed is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)",
		"store/store.go:31: store.RateError is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)",
	}, relative(t, dir, found), "expected only the identities no non-test call names")
}

func relative(t *testing.T, dir string, found []identities.Finding) []string {
	t.Helper()
	var lines []string
	for _, f := range found {
		rel, err := filepath.Rel(dir, f.Pos.Filename)
		require.NoError(t, err)
		lines = append(lines, fmt.Sprintf("%s:%d: %s", rel, f.Pos.Line, f.Message))
	}
	return lines
}
