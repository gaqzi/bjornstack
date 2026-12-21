// Command ctxkeys runs the ctxkeys analyzer as a standalone vet-style
// checker: go run ./cmd/ctxkeys ./...
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/ctxkeys"
)

func main() { singlechecker.Main(ctxkeys.Analyzer) }
