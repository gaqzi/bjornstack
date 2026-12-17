package a

import "os"

// Production code is not checked.
func Save(path string, b []byte) error {
	return os.WriteFile(path, b, 0o600)
}
