package climbs

import (
	"os"
	"path/filepath"
	"testing"
)

const (
	below = "a"
	up    = ".."
)

func TestDirOfAPathBelowTheTestsDirectory(t *testing.T) {
	dir := t.TempDir()
	full := filepath.Join(dir, "a", "b")

	_ = os.MkdirAll(filepath.Dir(full), 0o700)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, below)), 0o700)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(t.ArtifactDir(), "a")), 0o700)
	_ = os.MkdirAll(filepath.Dir(dir+"/a"), 0o700)
	_ = os.MkdirAll(filepath.Dir(filepath.Dir(full)), 0o700)
	_ = os.MkdirAll(filepath.Dir(filepath.Dir(filepath.Join(dir, "a/b"))), 0o700)
}

func TestDirAboveTheTestsDirectory(t *testing.T) {
	dir := t.TempDir()

	_ = os.MkdirAll(filepath.Dir(t.TempDir()), 0o700)                           // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(t.ArtifactDir()), 0o700)                       // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(dir), 0o700)                                   // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(filepath.Join(dir)), 0o700)                    // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, "a/..")), 0o700)            // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(dir+"-suffix"), 0o700)                         // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(filepath.Dir(filepath.Join(dir, "a"))), 0o700) // want `os.MkdirAll in a test writes`
}

func TestElementsThatClimb(t *testing.T) {
	dir := t.TempDir()

	_ = os.MkdirAll(filepath.Join(dir, ".."), 0o700)            // want `os.MkdirAll in a test writes`
	_ = os.WriteFile(filepath.Join(dir, "..", "x"), nil, 0o600) // want `os.WriteFile in a test writes`
	_ = os.WriteFile(filepath.Join(dir, up, "x"), nil, 0o600)   // want `os.WriteFile in a test writes`
	_ = os.MkdirAll(filepath.Join(dir, "a/../.."), 0o700)       // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(dir+"/..", 0o700)                           // want `os.MkdirAll in a test writes`
	_ = os.WriteFile(dir+"/../x", nil, 0o600)                   // want `os.WriteFile in a test writes`
}

// A Join element that is not a constant counts as one level down.
func TestNonConstantElement(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{"x"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700)
		_ = os.MkdirAll(filepath.Dir(filepath.Dir(filepath.Join(dir, name))), 0o700) // want `os.MkdirAll in a test writes`
	}
}

func TestVariableKeepsItsShallowestSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "b")
	_ = os.MkdirAll(filepath.Dir(filepath.Dir(path)), 0o700) // want `os.MkdirAll in a test writes`
	path = filepath.Join(dir, "c")
	_ = os.WriteFile(path, nil, 0o600)
}

// A variable that climbs from itself in a loop can end up anywhere.
func TestLoopThatClimbs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b")
	for range 5 {
		path = filepath.Dir(path)
	}

	_ = os.MkdirAll(path, 0o700) // want `os.MkdirAll in a test writes`
}

func TestLoopThatDescends(t *testing.T) {
	path := t.TempDir()
	for range 5 {
		path = filepath.Join(path, "a")
	}

	_ = os.MkdirAll(path, 0o700)
}

func belowDir(t *testing.T) string { return filepath.Join(t.TempDir(), "a") }

func theDir(t *testing.T) string { return t.TempDir() }

func TestDirOfAHelperResult(t *testing.T) {
	_ = os.MkdirAll(filepath.Dir(belowDir(t)), 0o700)
	_ = os.MkdirAll(filepath.Dir(theDir(t)), 0o700) // want `os.MkdirAll in a test writes`
}

func makeParent(path string) {
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
}

func makeShallowParent(path string) {
	_ = os.MkdirAll(filepath.Dir(path), 0o700) // want `os.MkdirAll in a test writes`
}

func TestDirOfAParameter(t *testing.T) {
	makeParent(filepath.Join(t.TempDir(), "a"))
	makeShallowParent(filepath.Join(t.TempDir(), "a"))
	makeShallowParent(t.TempDir())
}

func TestDirOfAnUnscopedPath(t *testing.T) {
	_ = os.MkdirAll(filepath.Dir("testdata/a"), 0o700)                        // want `os.MkdirAll in a test writes`
	_ = os.MkdirAll(filepath.Dir(filepath.Join("testdata", t.Name())), 0o700) // want `os.MkdirAll in a test writes`
}

// A name that is not constant adds a level only after a "/".
func TestDirOfAConcatenatedName(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{"x"} {
		_ = os.MkdirAll(filepath.Dir(dir+name), 0o700) // want `os.MkdirAll in a test writes`
		_ = os.MkdirAll(filepath.Dir(dir+"/"+name), 0o700)
	}
}
