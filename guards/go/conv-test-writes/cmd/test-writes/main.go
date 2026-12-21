// Command test-writes runs the testwrites analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
