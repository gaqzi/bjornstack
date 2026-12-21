package flowedges

import (
	"os"
	"testing"

	"other"
)

// A value converted to another package's interface in an argument
// leaves its methods' parameters unscoped, though a direct call passes
// t.TempDir().
type fake struct{}

func (fake) Put(p string) {
	_ = os.WriteFile(p, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestImplicitConversionToForeignInterface(t *testing.T) {
	fake{}.Put(t.TempDir())
	other.Run(fake{})
}

type fakeVariadic struct{}

func (fakeVariadic) Put(p string) {
	_ = os.WriteFile(p, nil, 0o600) // want `os.WriteFile in a test writes`
}

func TestImplicitConversionToVariadicInterface(t *testing.T) {
	fakeVariadic{}.Put(t.TempDir())
	other.RunAll(fakeVariadic{})
}
