package parser

import "jdp-go/ast"

func parseTopLevelDirective(l *Lexer) (ast.Directive, error) {
	if l.consumeKeyword("agent") {
		a, err := parseAgentDecl(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirAgent{Agent: a}, nil
	}
	if l.consumeKeyword("stages") {
		st, err := parseStagesDecl(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirStages{Stages: st}, nil
	}
	if l.consumeKeyword("environment") {
		env, err := parseEnvironmentInner(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirEnvironment{Properties: env.Properties}, nil
	}
	if l.consumeKeyword("options") {
		if err := l.must('{'); err != nil {
			return nil, err
		}
		funcs, err := parseFuncListUntilClose(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		return &ast.DirOptions{Funcs: funcs}, nil
	}
	if l.consumeKeyword("parameters") {
		steps, err := parseParametersInner(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirParameters{Steps: steps}, nil
	}
	if l.consumeKeyword("post") {
		pb, err := parsePostInner(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirPost{Blocks: pb.Blocks}, nil
	}
	if l.consumeKeyword("tools") {
		tb, err := parseToolsInner(l)
		if err != nil {
			return nil, err
		}
		return &ast.DirTools{Entries: tb.Entries}, nil
	}
	if l.consumeKeyword("triggers") {
		if err := l.must('{'); err != nil {
			return nil, err
		}
		funcs, err := parseFuncListUntilClose(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		return &ast.DirTriggers{Funcs: funcs}, nil
	}
	return nil, errAt(l, "unknown top-level directive")
}

func parseParametersInner(l *Lexer) ([]ast.Step, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	steps, err := parseStepsListOptional(l)
	if err != nil {
		return nil, err
	}
	if err := l.must('}'); err != nil {
		return nil, err
	}
	return steps, nil
}
