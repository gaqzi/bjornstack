package gomagi

import (
	"errors"
	"os"
	"path/filepath"
)

// ModuleRoot returns the nearest folder that holds a go.mod, at or above
// dir, which is absolute. It fails when there is none.
func ModuleRoot(dir string) (string, error) {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return "", errors.New("no Go module holds this folder")
		}
		dir = filepath.Dir(dir)
	}
}
