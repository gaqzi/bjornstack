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
