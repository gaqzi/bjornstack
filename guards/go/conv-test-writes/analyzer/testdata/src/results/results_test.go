package results

import (
	"os"
	"path/filepath"
	"testing"
)

// Each result is judged by itself.
func oneScoped(t *testing.T) (string, string) {
	return t.TempDir(), "testdata"
}

func TestOneScopedResult(t *testing.T) {
	dir, fixtures := oneScoped(t)

	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600)
	_ = os.WriteFile(filepath.Join(fixtures, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestOneScopedResultDeclared(t *testing.T) {
	var dir, fixtures = oneScoped(t)

	_ = os.MkdirAll(dir, 0o700)
	_ = os.MkdirAll(fixtures, 0o700) // want `os.MkdirAll in a test writes`
}

type env struct{ out, fixtures string }

func TestOneScopedResultIntoFields(t *testing.T) {
	e := &env{}
	e.out, e.fixtures = oneScoped(t)

	_ = os.MkdirAll(e.out, 0o700)
	_ = os.MkdirAll(e.fixtures, 0o700) // want `os.MkdirAll in a test writes`
}

func forwarded(t *testing.T) (string, string) {
	return oneScoped(t)
}

func TestForwardedResults(t *testing.T) {
	dir, fixtures := forwarded(t)

	_ = os.MkdirAll(dir, 0o700)
	_ = os.MkdirAll(fixtures, 0o700) // want `os.MkdirAll in a test writes`
}

func everyReturn(t *testing.T, deep bool) (int, string) {
	if deep {
		return 1, filepath.Join(t.TempDir(), "a")
	}
	return 0, t.TempDir()
}

func TestEveryReturnScoped(t *testing.T) {
	_, dir := everyReturn(t, true)

	_ = os.MkdirAll(dir, 0o700)
	_ = os.MkdirAll(filepath.Dir(dir), 0o700) // want `os.MkdirAll in a test writes`
}

func oneReturnUnscoped(t *testing.T, tmp bool) (string, error) {
	if tmp {
		return t.TempDir(), nil
	}
	return "testdata", nil
}

func TestOneReturnUnscoped(t *testing.T) {
	dir, _ := oneReturnUnscoped(t, true)

	_ = os.MkdirAll(dir, 0o700) // want `os.MkdirAll in a test writes`
}

func dirAndFile(t *testing.T) (string, string) {
	dir := t.TempDir()
	return dir, filepath.Join(dir, "a")
}

func TestDirOfOneResult(t *testing.T) {
	dir, file := dirAndFile(t)

	_ = os.MkdirAll(filepath.Dir(file), 0o700)
	_ = os.MkdirAll(filepath.Dir(dir), 0o700) // want `os.MkdirAll in a test writes`
}
