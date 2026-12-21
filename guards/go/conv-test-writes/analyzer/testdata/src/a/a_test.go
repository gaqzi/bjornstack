package a

import (
	"os"
	"path"
	"path/filepath"
	"testing"
)

func TestTempDirDirect(t *testing.T) {
	_ = os.MkdirAll(t.TempDir(), 0o700)
}

func TestTempDirJoined(t *testing.T) {
	_ = os.WriteFile(filepath.Join(t.TempDir(), "out.json"), nil, 0o600)
}

func TestArtifactDirVariable(t *testing.T) {
	dir := t.ArtifactDir()
	_ = os.WriteFile(filepath.Join(dir, "render.html"), nil, 0o600)
}

func TestVariableOfJoin(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "nested")
	_ = os.MkdirAll(sub, 0o700)
	f, _ := os.Create(path.Join(sub, "x"))
	_ = f
}

func TestConcatenation(t *testing.T) {
	dir := t.TempDir()
	_, _ = os.Create(dir + "/x")
}

func TestVarDecl(t *testing.T) {
	var dir = t.TempDir()
	_, _ = os.Create(filepath.Join(dir, "x"))
}

func TestCapturedInSubtest(t *testing.T) {
	dir := t.TempDir()
	t.Run("writes", func(t *testing.T) {
		_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600)
	})
}

func TestTB(t *testing.T) {
	var tb testing.TB = t
	_ = os.WriteFile(filepath.Join(tb.TempDir(), "x"), nil, 0o600)
}

func TestOpenFileReadOnly(t *testing.T) {
	_, _ = os.OpenFile("testdata/in.txt", os.O_RDONLY, 0)
}

func TestReadsAreFine(t *testing.T) {
	_, _ = os.ReadFile("testdata/in.txt")
	_, _ = os.Open("testdata/in.txt")
}

func TestRepositoryPath(t *testing.T) {
	_ = os.WriteFile("testdata/out.golden", nil, 0o600) // want `os.WriteFile in a test writes to a path not under t.TempDir\(\) or t.ArtifactDir\(\)`
}

func TestAdHocTmp(t *testing.T) {
	_, _ = os.Create("/tmp/render.html") // want `os.Create in a test writes`
}

func TestOSTempDir(t *testing.T) {
	_ = os.MkdirAll(filepath.Join(os.TempDir(), "run"), 0o700) // want `os.MkdirAll in a test writes`
}

func TestOpenFileWrite(t *testing.T) {
	_, _ = os.OpenFile("out.log", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600) // want `os.OpenFile in a test writes`
}

func TestOpenFileFlagVariable(t *testing.T) {
	flag := os.O_RDONLY
	_, _ = os.OpenFile("out.log", flag, 0o600) // want `os.OpenFile in a test writes`
}

func TestJoinStartingElsewhere(t *testing.T) {
	_ = os.WriteFile(filepath.Join("testdata", t.Name()), nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestReassignedVariable(t *testing.T) {
	dir := t.TempDir()
	dir = "testdata"
	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestWorkingDirectory(t *testing.T) {
	wd, _ := os.Getwd()
	_ = os.WriteFile(filepath.Join(wd, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}

// A helper with no call site leaves its parameter unscoped, so the write
// is reported.
func writeTo(dir string) {
	_ = os.WriteFile(filepath.Join(dir, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestGoldenUpdate(t *testing.T) {
	_ = os.WriteFile("testdata/out.golden", nil, 0o600) //nolint:testwrites // want `os.WriteFile in a test writes`
}
