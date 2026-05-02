package parser

import (
	"testing"

	"jdp-go/validator"
)

func TestParseOptionsNestedFunc(t *testing.T) {
	src := `pipeline { agent any stages { stage('x') { steps { sh 'x' } } } options { buildDiscarder(logRotator(daysToKeepStr: '10')) } }`
	_, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
}

func TestParseScriptNested(t *testing.T) {
	src := `pipeline { agent any stages { stage('x') { steps { script { if (x) { sh 'y' } } } } } }`
	_, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
}

func TestParseStringConcat(t *testing.T) {
	src := `pipeline { agent any stages { stage('x') { steps { echo 'Hello ' + WORKSPACE } } } }`
	tree, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := validator.Validate(src, tree); err != nil {
		t.Fatal(err)
	}
}

func TestParseStepsTripleQuoted(t *testing.T) {
	src := "pipeline { agent any stages { stage('x') { steps { sh '''\nenv\n''' } } } }"
	_, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNotDeclarative(t *testing.T) {
	_, err := Parse(`node { sh 'env' }`)
	if err == nil {
		t.Fatal("expected error")
	}
}
