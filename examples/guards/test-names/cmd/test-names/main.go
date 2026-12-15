// Command test-names runs the test-names analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/test-names/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
