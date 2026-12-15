// Command builders runs the builders analyzer as a standalone vet-style
// checker: go run ./cmd/builders ./...
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/builders-a/builders"
)

func main() { singlechecker.Main(builders.Analyzer) }
