package a

import "testing"

// helperOutsideTestFile is in a non-test file and not judged.
func helperOutsideTestFile(t *testing.T) {
	t.Helper()
	defer func() {}()
}
