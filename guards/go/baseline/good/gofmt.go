// Rule: gofmt clean. Catalog a-baseline (go.md tool-finish:61).

// Package good passes every baseline step: gofmt, vet, test and race.
package good

// Sum is gofmt-formatted.
func Sum(a, b int) int {
	return a + b
}
