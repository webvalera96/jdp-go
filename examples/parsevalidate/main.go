// Example: parse a Jenkinsfile string and run declarative validation.
package main

import (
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
					sh 'echo ok'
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
	fmt.Println("parse + validate OK")
}
