// Command conv-identity-documented runs the docidentity analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-identity-documented/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
