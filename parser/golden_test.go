package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jdp-go/validator"
)

func TestGoldenValidJenkinsfiles(t *testing.T) {
	root := filepath.Join("..", "testdata", "jdp", "valid")
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(d.Name(), "Jenkinsfile") {
			return nil
		}
		t.Run(strings.TrimPrefix(path, root), func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			src := string(b)
			tree, err := Parse(src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if err := validator.Validate(src, tree); err != nil {
				t.Fatalf("validate: %v", err)
			}
		})
		return nil
	})
}

func TestGoldenInvalidJenkinsfiles(t *testing.T) {
	root := filepath.Join("..", "testdata", "jdp", "invalid")
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(d.Name(), "Jenkinsfile") {
			return nil
		}
		t.Run(strings.TrimPrefix(path, root), func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			src := string(b)
			tree, perr := Parse(src)
			if perr != nil {
				return
			}
			if verr := validator.Validate(src, tree); verr == nil {
				t.Fatalf("expected invalid pipeline to fail validation")
			}
		})
		return nil
	})
}
