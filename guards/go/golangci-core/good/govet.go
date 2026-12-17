// Rule: govet (printf analyzer). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import "fmt"

// Greet formats name with the verb for a string.
func Greet(name string) string {
	return fmt.Sprintf("hello %s", name)
}
