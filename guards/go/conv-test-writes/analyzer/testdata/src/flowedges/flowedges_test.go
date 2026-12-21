package flowedges

import (
	"os"
	"path/filepath"
	"testing"
)

// A composite-literal key counts as an assignment to the field.
type cfg struct{ dir string }

func TestFieldCompositeLiteralKeyUnscoped(t *testing.T) {
	scoped := cfg{dir: t.TempDir()}
	other := cfg{dir: "testdata"}
	_ = other
	_ = os.MkdirAll(scoped.dir, 0o700) // want `os.MkdirAll in a test writes`
}

// A helper used as a value leaves its parameter unscoped, though the
// one direct call passes t.TempDir().
func viaValue(dir string) {
	_ = os.WriteFile(dir, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestHelperUsedAsValue(t *testing.T) {
	f := viaValue
	f(t.TempDir())
}

func run(f func(string)) { f("x") }

func TestHelperPassedAsFuncValue(t *testing.T) {
	viaValue(t.TempDir())
	run(viaValue)
}

// A bare return of a named result is unscoped.
func named(t *testing.T) (p string) {
	p = t.TempDir()
	return
}

func TestBareReturnNamedResult(t *testing.T) {
	_ = os.WriteFile(named(t), nil, 0o600) // want `os.WriteFile in a test writes`
}

// A chain is unscoped when its outer call site is.
func inner(p string) {
	_ = os.WriteFile(p, nil, 0o600) // want `os.WriteFile in a test writes`
}

func outer(q string) {
	inner(q)
}

func TestChainUnscopedOuterCallSite(t *testing.T) {
	outer(t.TempDir())
	outer("testdata")
}

// Recursion with an unscoped source terminates and is reported.
func countdown(n int) string {
	if n > 0 {
		return countdown(n - 1)
	}
	return "testdata"
}

func TestRecursiveResultUnscoped(t *testing.T) {
	_ = os.WriteFile(countdown(2), nil, 0o600) // want `os.WriteFile in a test writes`
}

func recurse(p string, n int) {
	if n > 0 {
		recurse(p, n-1)
	}
	_ = os.WriteFile(filepath.Join(p, "x"), nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestRecursiveParameterUnscoped(t *testing.T) {
	recurse("testdata", 2)
	recurse(t.TempDir(), 2)
}

// A method reached through an interface leaves its parameters unscoped,
// though a direct call passes t.TempDir().
type viaIface interface{ Write(p string) }

type ifaceWriter struct{}

func (ifaceWriter) Write(p string) {
	_ = os.WriteFile(p, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestMethodThroughInterfaceUnscoped(t *testing.T) {
	ifaceWriter{}.Write(t.TempDir())
	var i viaIface = ifaceWriter{}
	i.Write("testdata")
}

// A method value leaves the method's parameters unscoped.
type valueWriter struct{}

func (valueWriter) Write(p string) {
	_ = os.WriteFile(p, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestMethodValueUnscoped(t *testing.T) {
	f := valueWriter{}.Write
	f(t.TempDir())
}
