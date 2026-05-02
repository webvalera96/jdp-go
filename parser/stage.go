package parser

import "jdp-go/ast"

func parseStagesDecl(l *Lexer) ([]ast.Stage, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var stages []ast.Stage
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		if !l.consumeKeyword("stage") {
			return nil, errAt(l, "expected stage")
		}
		if err := l.must('('); err != nil {
			return nil, err
		}
		name, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		if err := l.must(')'); err != nil {
			return nil, err
		}
		if err := l.must('{'); err != nil {
			return nil, err
		}
		body, err := parseStageBody(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		stages = append(stages, ast.Stage{Name: name, Body: body})
	}
	if len(stages) == 0 {
		return nil, errAt(l, "expected at least one stage")
	}
	return stages, nil
}

func parseParallelDecl(l *Lexer) ([]ast.Stage, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var stages []ast.Stage
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		if !l.consumeKeyword("stage") {
			return nil, errAt(l, "expected stage in parallel")
		}
		if err := l.must('('); err != nil {
			return nil, err
		}
		name, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		if err := l.must(')'); err != nil {
			return nil, err
		}
		if err := l.must('{'); err != nil {
			return nil, err
		}
		body, err := parseStageBody(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		stages = append(stages, ast.Stage{Name: name, Body: body})
	}
	if len(stages) == 0 {
		return nil, errAt(l, "parallel requires stages")
	}
	return stages, nil
}

func parseStageBody(l *Lexer) ([]ast.StageBodyItem, error) {
	var items []ast.StageBodyItem
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			break
		}
		if l.consumeKeyword("when") {
			w, err := parseWhen(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBWhen{When: w})
			continue
		}
		if l.consumeKeyword("failFast") {
			b, err := parseBoolLit(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBFailFast{Value: b})
			continue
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
			items = append(items, &ast.SBOptions{Options: &ast.OptionsBlock{Funcs: funcs}})
			continue
		}
		if l.consumeKeyword("agent") {
			a, err := parseAgentDecl(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBAgent{Agent: a})
			continue
		}
		if l.consumeKeyword("environment") {
			env, err := parseEnvironmentInner(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBEnvironment{Environment: env})
			continue
		}
		if l.consumeKeyword("input") {
			inp, err := parseInputDecl(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBInput{Input: inp})
			continue
		}
		if l.consumeKeyword("tools") {
			tools, err := parseToolsInner(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBTools{Tools: tools})
			continue
		}
		if l.consumeKeyword("steps") {
			if err := l.must('{'); err != nil {
				return nil, err
			}
			steps, err := parseStepsListRequired(l)
			if err != nil {
				return nil, err
			}
			if err := l.must('}'); err != nil {
				return nil, err
			}
			items = append(items, &ast.SBSteps{Steps: &ast.StepsBlk{Steps: steps}})
			continue
		}
		if l.consumeKeyword("parallel") {
			st, err := parseParallelDecl(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBParallel{Parallel: &ast.ParallelBlk{Stages: st}})
			continue
		}
		if l.consumeKeyword("stages") {
			st, err := parseStagesDecl(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBNestedStages{Stages: &ast.NestedStages{Stages: st}})
			continue
		}
		if l.consumeKeyword("post") {
			pb, err := parsePostInner(l)
			if err != nil {
				return nil, err
			}
			items = append(items, &ast.SBPost{Post: pb})
			continue
		}
		return nil, errAt(l, "unknown stage body directive")
	}
	return items, nil
}

func parseEnvironmentInner(l *Lexer) (*ast.EnvironmentBlk, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var props []ast.EnvProperty
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		key, err := l.readIdent()
		if err != nil {
			return nil, err
		}
		l.skipWSComments()
		if err := l.must('='); err != nil {
			return nil, err
		}
		l.skipWSComments()
		if l.consumeKeyword("credentials") {
			if err := l.must('('); err != nil {
				return nil, err
			}
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			if err := l.must(')'); err != nil {
				return nil, err
			}
			props = append(props, ast.EnvProperty{Key: key, CredentialID: s})
			continue
		}
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		props = append(props, ast.EnvProperty{Key: key, Value: s})
	}
	return &ast.EnvironmentBlk{Properties: props}, nil
}

func parseInputDecl(l *Lexer) (*ast.InputBlk, error) {
	in := &ast.InputBlk{}
	if err := l.must('{'); err != nil {
		return nil, err
	}
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		if l.consumeKeyword("message") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			in.Message = s
			continue
		}
		if l.consumeKeyword("submitter") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			in.Submitter = s
			continue
		}
		if l.consumeKeyword("id") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			in.ID = s
			continue
		}
		return nil, errAt(l, "unknown input field")
	}
	return in, nil
}

func parseToolsInner(l *Lexer) (*ast.ToolsBlk, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var entries []ast.ToolEntry
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		name, err := l.readIdent()
		if err != nil {
			return nil, err
		}
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		entries = append(entries, ast.ToolEntry{Name: name, Ver: s})
	}
	return &ast.ToolsBlk{Entries: entries}, nil
}

func parsePostInner(l *Lexer) (*ast.PostBlk, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var blocks []ast.PostBlock
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		cond, err := l.readIdent()
		if err != nil {
			return nil, err
		}
		if err := l.must('{'); err != nil {
			return nil, err
		}
		steps, err := parseStepsListRequired(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		blocks = append(blocks, ast.PostBlock{Condition: cond, Steps: steps})
	}
	if len(blocks) == 0 {
		return nil, errAt(l, "post needs blocks")
	}
	return &ast.PostBlk{Blocks: blocks}, nil
}
