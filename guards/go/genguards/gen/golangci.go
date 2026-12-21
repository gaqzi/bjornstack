package gen

import "strings"

// exampleOnlyMarker ends every line of .golangci.yml that only the
// guards' own examples need.
const exampleOnlyMarker = "# example-only"

// installedGolangci is the guards' .golangci.yml without every line
// that ends in the example-only marker.
func installedGolangci(source string) string {
	lines := strings.SplitAfter(source, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if strings.HasSuffix(strings.TrimRight(line, "\r\n"), exampleOnlyMarker) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "")
}
