package variadic

import (
	"os"
	"path/filepath"
	"testing"
)

// A call that ends in args... still shows what the parameters before
// the variadic one get.
func writeBoth(first, second string, args ...string) {
	_ = os.WriteFile(first, nil, 0o600)
	_ = os.WriteFile(second, nil, 0o600)
}

func TestSpreadCall(t *testing.T) {
	dir := t.TempDir()
	args := []string{"-v"}

	writeBoth(filepath.Join(dir, "a"), filepath.Join(dir, "b"), args...)
}

func writeOne(path string, args ...string) {
	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestSpreadCallUnscoped(t *testing.T) {
	args := []string{"-v"}

	writeOne(filepath.Join(t.TempDir(), "a"), args...)
	writeOne("testdata/out", args...)
}
