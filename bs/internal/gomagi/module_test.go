package gomagi_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
)

func TestModuleRoot(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "svc", "calc", "deep"), 0o750), "setup: make the folders")
	require.NoError(t, os.WriteFile(filepath.Join(root, "svc", "go.mod"), nil, 0o600), "setup: write go.mod")
	cases := []struct {
		name  string
		from  string
		want  string
		fails bool
	}{
		{name: "is the folder that holds go.mod", from: "svc", want: "svc"},
		{name: "is the nearest one above a folder", from: "svc/calc/deep", want: "svc"},
		{name: "is missing above a module", from: ".", fails: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := gomagi.ModuleRoot(filepath.Join(root, c.from))

			require.Equal(t, c.fails, err != nil, "expected an error: %v", err)
			require.Equal(t, rooted(root, c.want), got, "expected the module's root from %s", c.from)
		})
	}
}

// rooted returns name below root, and nothing for no name.
func rooted(root, name string) string {
	if name == "" {
		return ""
	}

	return filepath.Join(root, name)
}
