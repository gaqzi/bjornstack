// Command pointer-identity runs the pointer-identity analyzer on its
// own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"example.com/guards/conv-pointer-identity/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
