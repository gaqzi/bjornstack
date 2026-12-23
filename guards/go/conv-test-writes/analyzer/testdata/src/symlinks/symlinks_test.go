package symlinks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvedDirectory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600)
	_ = os.MkdirAll(filepath.Dir(dir), 0o700) // want `os.MkdirAll in a test writes`
}

func TestResolvedPathBelow(t *testing.T) {
	var path, err = filepath.EvalSymlinks(filepath.Join(t.ArtifactDir(), "a"))
	if err != nil {
		t.Fatal(err)
	}

	_ = os.WriteFile(path, nil, 0o600)
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
}

func TestResolvedUnscopedPath(t *testing.T) {
	dir, err := filepath.EvalSymlinks("testdata")
	if err != nil {
		t.Fatal(err)
	}

	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}
