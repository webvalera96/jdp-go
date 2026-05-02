// Example: encode the parsed pipeline as JSON (handy for debugging).
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"jdp-go/parser"
	"jdp-go/validator"
)

func main() {
	src := `pipeline {
		agent any
		stages {
			stage('Build') {
				steps {
					echo 'hello'
				}
			}
		}
	}`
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
