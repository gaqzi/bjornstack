// Command conv-test-type-method runs the casenames analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
