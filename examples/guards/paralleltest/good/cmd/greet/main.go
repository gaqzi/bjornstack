// Command greet prints the greeting for each name given.
package main

import (
	"fmt"
	"os"

	"example.com/guards/paralleltest/good"
)

func main() {
	for _, name := range os.Args[1:] {
		if _, err := fmt.Fprintln(os.Stdout, good.Greet(name)); err != nil {
			os.Exit(1)
		}
	}
}
