// Command errwrap runs the errwrap analyzer on its own.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/errwrap"
)

func main() {
	singlechecker.Main(errwrap.Analyzer)
}
