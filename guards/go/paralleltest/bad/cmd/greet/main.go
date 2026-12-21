// Command greet prints the greeting for each name given.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/bad"
)

func main() {
	for _, name := range os.Args[1:] {
		fmt.Fprintln(os.Stdout, bad.Greet(name))
	}
}
