// Command panic-shape runs the panicshape analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-panic-shape/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
