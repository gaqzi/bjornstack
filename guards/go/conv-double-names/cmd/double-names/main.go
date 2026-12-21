// Command double-names runs the double-names analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
