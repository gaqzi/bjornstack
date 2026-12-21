// Command pointer-identity runs the pointer-identity analyzer on its
// own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
