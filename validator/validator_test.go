package validator

import (
	"strings"
	"testing"

	"jdp-go/parser"
)

func TestValidateDuplicateAgent(t *testing.T) {
	src := `pipeline { agent any agent none stages { stage('x') { steps { sh 'x' } } } }`
	tree, err := parser.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(src, tree); err == nil || !strings.Contains(err.Error(), "two") {
		t.Fatalf("expected duplicate agent error, got %v", err)
	}
}

func TestValidateMissingStages(t *testing.T) {
	src := `pipeline { agent any }`
	tree, err := parser.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(src, tree); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateNilPipeline(t *testing.T) {
	if err := Validate("", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateOK(t *testing.T) {
	src := `pipeline { agent any stages { stage('B') { steps { sh 'x' } } } }`
	tree, err := parser.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate(src, tree); err != nil {
		t.Fatal(err)
	}
}
