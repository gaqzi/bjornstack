// Command scrub-shape runs the scrub-shape analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-scrub-shape/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
