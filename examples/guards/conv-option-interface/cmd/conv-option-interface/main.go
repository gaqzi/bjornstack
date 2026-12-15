// Command conv-option-interface runs the optioniface analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-option-interface/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
