// Command chan-size runs the chan-size analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/chan-size/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
