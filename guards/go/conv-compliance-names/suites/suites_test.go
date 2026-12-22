package suites_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites"
)

func TestMissing(t *testing.T) {
	dir, err := filepath.Abs("testdata/fixture")
	require.NoError(t, err)
	pkgs, err := suites.Load(dir, "./...")
	require.NoError(t, err)

	found := suites.Missing(pkgs)

	require.Equal(t, []string{
		"disk/disk.go:5: disk.Store implements store.Store, but no test of package disk calls storetest.StoreTest (compliance-suite)",
		"store/sealed.go:22: store.Shape has 2 implementations (store.circle, store.square) but no storetest.ShapeTest (compliance-suite)",
		"store/sealed.go:28: store.Labelled has 2 implementations (store.circle, store.square) but no storetest.LabelledTest (compliance-suite)",
		"store/store.go:9: store.Clock has 2 implementations (latest.Version, mem.Ticker) but no storetest.ClockTest (compliance-suite)",
		"store/store.go:12: store.Lonely has 2 implementations (a.Lonely, mem.Ticker) but no storetest.LonelyTest (compliance-suite)",
		"store/store.go:21: store.Older has 2 implementations (a.Older, a.Elder) but no storetest.OlderTest (compliance-suite)",
	}, relative(t, dir, found), "expected the missing suites and the implementation that skips one")
}

func relative(t *testing.T, dir string, found []suites.Finding) []string {
	t.Helper()
	var lines []string
	for _, f := range found {
		rel, err := filepath.Rel(dir, f.Pos.Filename)
		require.NoError(t, err)
		lines = append(lines, fmt.Sprintf("%s:%d: %s", rel, f.Pos.Line, f.Message))
	}
	return lines
}
