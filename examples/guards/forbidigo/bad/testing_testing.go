// Breaks a-no-testing-testing: production code branches on testing.Testing (forbidigo).
// Catalog row a-no-testing-testing (docs/guards/go-catalog.md), source go.md bb-setup.

package bad

import "testing"

// DataDir is where the store keeps its files.
func DataDir() string {
	if testing.Testing() {
		return "testdata"
	}
	return "/var/lib/app"
}
