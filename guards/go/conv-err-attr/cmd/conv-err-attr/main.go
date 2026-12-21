// Command conv-err-attr runs the errattr analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-err-attr/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
