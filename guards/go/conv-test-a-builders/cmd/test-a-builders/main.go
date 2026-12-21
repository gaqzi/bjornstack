// Command test-a-builders runs the v-test-a-builders analyzers on their
// own.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/analyzer"
)

func main() {
	multichecker.Main(analyzer.All...)
}
