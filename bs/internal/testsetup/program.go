package testsetup

import (
	"os"
	"path/filepath"
	"testing"
)

// Program writes a shell script that does script and returns where it is, to
// stand for a program the code under test runs.
func Program(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program")
	// It is run as a program, so it is made one.
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatalf("write the program %s: %s", path, err)
	}

	return path
}
