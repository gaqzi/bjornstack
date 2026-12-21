// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230).

package good_test

import (
	"os"
	"testing"
)

// openForTest opens a file only for reading and discards the Close in
// so many words when the test ends.
func openForTest(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}
