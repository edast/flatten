package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/edast/flatten/flatten"
)

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		if err := flatten.Flatten(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "flatten: %v\n", err)
			os.Exit(1)
		}
		return
	}
	for _, name := range args {
		if err := flattenFile(name); err != nil {
			fmt.Fprintf(os.Stderr, "flatten: %s: %v\n", name, err)
			os.Exit(1)
		}
	}
}

func flattenFile(name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	return flatten.Flatten(f, os.Stdout)
}
