package validator

import (
	"fmt"
	"regexp"

	"jdp-go/ast"
)

var declarativeRE = regexp.MustCompile(`pipeline\s*\{`)

// Validate applies the same rules as upstream jdp (declarative probe on src,
// exactly one top-level agent and one stages block, and every stage must
// contain steps, parallel, or nested stages, including inside parallel/nested).
func Validate(src string, p *ast.Pipeline) error {
	if p == nil {
		return fmt.Errorf("nil pipeline")
	}
	if !declarativeRE.MatchString(src) {
		return fmt.Errorf("not a declarative pipeline")
	}
	var agents, stages int
	for _, d := range p.Directives {
		switch d.(type) {
		case *ast.DirAgent:
			agents++
		case *ast.DirStages:
			stages++
		}
	}
	if agents > 1 {
		return fmt.Errorf("cannot have two top-level agent directives")
	}
	if stages > 1 {
		return fmt.Errorf("cannot have two top-level stages directives")
	}
	if agents == 0 || stages == 0 {
		return fmt.Errorf("pipeline requires agent and stages")
	}
	for _, d := range p.Directives {
		if ds, ok := d.(*ast.DirStages); ok {
			for i := range ds.Stages {
				if err := validateStage(&ds.Stages[i]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateStage(s *ast.Stage) error {
	if !stageHasRunnable(s) {
		return fmt.Errorf("stage %q must have steps, parallel, or nested stages", s.Name)
	}
	for _, item := range s.Body {
		switch v := item.(type) {
		case *ast.SBNestedStages:
			if v.Stages != nil {
				for i := range v.Stages.Stages {
					if err := validateStage(&v.Stages.Stages[i]); err != nil {
						return err
					}
				}
			}
		case *ast.SBParallel:
			if v.Parallel != nil {
				for i := range v.Parallel.Stages {
					if err := validateStage(&v.Parallel.Stages[i]); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func stageHasRunnable(s *ast.Stage) bool {
	for _, item := range s.Body {
		switch item.(type) {
		case *ast.SBSteps:
			return true
		case *ast.SBParallel:
			return true
		case *ast.SBNestedStages:
			return true
		}
	}
	return false
}
