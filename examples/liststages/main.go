// Example: walk the AST and print top-level stage names.
package main

import (
	"fmt"
	"os"

	"jdp-go/ast"
	"jdp-go/parser"
	"jdp-go/validator"
)

func main() {
	src := `pipeline {
		agent any
		stages {
			stage('Build') { steps { sh 'make' } }
			stage('Test') { steps { sh 'make test' } }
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
	for _, d := range tree.Directives {
		ds, ok := d.(*ast.DirStages)
		if !ok {
			continue
		}
		for _, st := range ds.Stages {
			fmt.Println(st.Name)
		}
	}
}
