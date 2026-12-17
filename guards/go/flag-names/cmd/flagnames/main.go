// Command flagnames runs the flagnames analyzer as a standalone vet-style
// checker: go run ./cmd/flagnames ./...
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/flag-names/flagnames"
)

func main() { singlechecker.Main(flagnames.Analyzer) }
