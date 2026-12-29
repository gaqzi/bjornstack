package infracheck_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

// writeFile creates the file name under dir with the content.
func writeFile(t *testing.T, dir, name string, content []byte) {
	t.Helper()

	path := filepath.Join(dir, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755), "expected to make the directory of %s", name)
	require.NoError(t, os.WriteFile(path, content, 0o644), "expected to write %s", name)
}

func TestCheckDir_skips_vendor_and_testdata_below_the_root_only(t *testing.T) {
	const noTestMain = "black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)"
	tests := []struct {
		name     string
		root     string
		testFile string
		want     []string
	}{
		{
			name:     "a module in a directory named testdata is checked",
			root:     "testdata",
			testFile: "internal/test/orders_test.go",
			want:     []string{"internal/test/orders_test.go: " + noTestMain},
		},
		{
			name:     "a module in a directory named vendor is checked",
			root:     "vendor",
			testFile: "internal/test/orders_test.go",
			want:     []string{"internal/test/orders_test.go: " + noTestMain},
		},
		{
			name:     "a testdata directory below the root is skipped",
			root:     "shop",
			testFile: "internal/test/testdata/orders_test.go",
			want:     nil,
		},
		{
			name:     "a vendor directory below the root is skipped",
			root:     "shop",
			testFile: "internal/test/vendor/orders_test.go",
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, tt.root)
			writeFile(t, root, "go.mod", goMod("require github.com/lib/pq v1.10.9"))
			writeFile(t, root, tt.testFile, []byte("package orders_test\n"))

			got, err := infracheck.CheckDir(root)

			require.NoError(t, err, "expected CheckDir(%q) to read the module", root)
			require.Equal(t, tt.want, fromRoot(root, got), "expected these problems, their paths from the root")
		})
	}
}

// fromRoot is each problem's line with the root cut from its file.
func fromRoot(root string, problems []infracheck.Problem) []string {
	var lines []string
	for _, p := range problems {
		line := strings.TrimPrefix(p.String(), root+string(filepath.Separator))
		lines = append(lines, filepath.ToSlash(line))
	}
	return lines
}
