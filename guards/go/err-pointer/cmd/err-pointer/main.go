// Command err-pointer runs the err-pointer analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/err-pointer/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
