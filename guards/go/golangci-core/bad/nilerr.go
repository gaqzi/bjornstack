// Rule: nilerr. Catalog a-golangci-core (go.md tool-guards:68; T:
// fail-early-and-loud.md silent-default-substitution): never return nil
// while holding a non-nil error.

package bad

import "strconv"

// Port parses s and hides a parse failure as success.
func Port(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, nil
	}
	return n, nil
}
