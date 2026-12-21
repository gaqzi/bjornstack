// Command conv-xxx-context runs the ctxretrofit analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-xxx-context/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
