// Command conv-err-attr runs the errattr analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-err-attr/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
