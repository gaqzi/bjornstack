// Command conv-xxx-context runs the ctxretrofit analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-xxx-context/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
