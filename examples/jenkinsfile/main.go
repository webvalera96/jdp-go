// Example: read a Jenkinsfile from disk, parse it into *ast.Pipeline, validate, print JSON tree.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"jdp-go/parser"
	"jdp-go/validator"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: go run ./examples/jenkinsfile <path/to/Jenkinsfile>\n")
		os.Exit(2)
	}
	path := os.Args[1]
	srcBytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read: %v\n", err)
		os.Exit(1)
	}
	src := string(srcBytes)

	tree, err := parser.Parse(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse: %v\n", err)
		os.Exit(1)
	}
	if err := validator.Validate(src, tree); err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(tree, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "json: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
