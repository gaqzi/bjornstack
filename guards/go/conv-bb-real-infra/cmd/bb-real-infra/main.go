// Command bb-real-infra reports black-box test packages (a directory
// with _test.go files under the root's internal/test/ directory, the black-box
// path of languages/go.md bb-package) whose TestMain starts no
// infrastructure through testcontainers-go (catalog row
// c-bb-infra-real).
//
// It reports only when the nearest go.mod at or above the root directly
// requires an infrastructure client (infracheck.RequiresClient); without
// such a client, or without a go.mod, there is nothing to start.
//
// Usage: bb-real-infra [root]   (default: .)
// Exit 0 when clean, 1 when anything is reported, 2 on a read error,
// including a go.mod that does not parse.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	problems, err := infracheck.CheckDir(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
}
