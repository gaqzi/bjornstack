package scopedflow

import (
	"os"
	"path/filepath"
	"testing"
)

// A method that no interface names stays direct-call only, so its
// parameters are scoped when every call site is.
type nameStore interface{ Name() string }

type fakeStore struct{ dir string }

func (f *fakeStore) Name() string { return "fake" }

func (f *fakeStore) seed(path string) {
	_ = os.WriteFile(path, nil, 0o600)
}

func TestMethodNoInterfaceNames(t *testing.T) {
	f := &fakeStore{dir: t.TempDir()}
	f.seed(filepath.Join(f.dir, "x"))
	var _ nameStore = f
}
