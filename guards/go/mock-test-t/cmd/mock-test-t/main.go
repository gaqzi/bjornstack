// Command mock-test-t runs the mock-test-t analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/mock-test-t/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
