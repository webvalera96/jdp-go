// Jdp is a small CLI: `jdp check <Jenkinsfile>` parses the file as declarative
// pipeline and runs the same validation rules as package jdp-go/validator.
package main

import (
	"flag"
	"fmt"
	"os"

	"jdp-go/parser"
	"jdp-go/validator"
)

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprintln(os.Stderr, "usage: jdp check <Jenkinsfile>")
		os.Exit(2)
	}
	path := args[1]
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src := string(b)
	tree, err := parser.Parse(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse: %v\n", err)
		os.Exit(1)
	}
	if err := validator.Validate(src, tree); err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Looks valid! Great work!")
}
