// Rule: govet (printf analyzer). Catalog a-golangci-core (go.md
// tool-guards:68).

package bad

import "fmt"

// Greet formats name with a verb that does not match its type.
func Greet(name string) string {
	return fmt.Sprintf("hello %d", name)
}
