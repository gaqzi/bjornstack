// Command scrub-shape runs the scrub-shape analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-scrub-shape/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
