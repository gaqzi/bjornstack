// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230): check every returned error; _ only with a stated
// reason.

package bad

import "os"

// Clean drops one error silently and blanks another with no reason.
func Clean(a, b string) {
	os.Remove(a)
	_ = os.Remove(b)
}

// ReadFirstByte reads one byte and drops the read-side Close error with
// a bare defer.
func ReadFirstByte(path string) (byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	b := make([]byte, 1)
	if _, err := f.Read(b); err != nil {
		return 0, err
	}
	return b[0], nil
}
