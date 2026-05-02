package parser

import (
	"regexp"

	"jdp-go/ast"
)

var pipelineRE = regexp.MustCompile(`pipeline\s*\{`)

// Parse reads Jenkinsfile source and returns the declarative [ast.Pipeline] block.
// It does not enforce semantic rules; use validator.Validate with the same src string.
func Parse(src string) (*ast.Pipeline, error) {
	if !pipelineRE.MatchString(src) {
		return nil, &Error{Offset: 0, Message: "not a declarative pipeline: missing pipeline {}"}
	}
	idx := pipelineRE.FindStringIndex(src)[0]
	pre := src[:idx]
	lx := newLexer(src)
	lx.i = idx
	if !lx.consumeKeyword("pipeline") {
		return nil, errAt(lx, "expected pipeline")
	}
	lx.skipWSComments()
	if err := lx.must('{'); err != nil {
		return nil, err
	}
	p := &ast.Pipeline{Preceding: pre}
	for {
		lx.skipWSComments()
		if lx.eof() {
			return nil, errAt(lx, "unexpected EOF in pipeline")
		}
		if lx.peek() == '}' {
			lx.i++
			break
		}
		d, err := parseTopLevelDirective(lx)
		if err != nil {
			return nil, err
		}
		p.Directives = append(p.Directives, d)
	}
	lx.skipWSComments()
	p.Trailing = string(lx.rest())
	return p, nil
}
