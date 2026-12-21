// Command require-in-tests runs the require-in-tests analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/require-in-tests/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
