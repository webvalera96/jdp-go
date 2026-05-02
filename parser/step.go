package parser

import "jdp-go/ast"

func parseStepsListRequired(l *Lexer) ([]ast.Step, error) {
	steps, err := parseStepsList(l, true)
	if err != nil {
		return nil, err
	}
	return steps, nil
}

func parseStepsListOptional(l *Lexer) ([]ast.Step, error) {
	return parseStepsList(l, false)
}

func parseStepsList(l *Lexer, requireOne bool) ([]ast.Step, error) {
	var steps []ast.Step
	for {
		l.skipWSComments()
		if l.eof() {
			return nil, errAt(l, "unexpected EOF in steps")
		}
		if l.peek() == '}' {
			break
		}
		st, err := parseStep(l)
		if err != nil {
			return nil, err
		}
		steps = append(steps, *st)
	}
	if requireOne && len(steps) == 0 {
		return nil, errAt(l, "expected at least one step")
	}
	return steps, nil
}

func parseStep(l *Lexer) (*ast.Step, error) {
	l.skipWSComments()
	if l.consumeKeyword("script") {
		if err := l.must('{'); err != nil {
			return nil, err
		}
		body, err := parseGroovyOpaque(l)
		if err != nil {
			return nil, err
		}
		return &ast.Step{Script: body}, nil
	}
	name, err := l.readIdent()
	if err != nil {
		return nil, err
	}
	l.skipWSComments()
	if name == "checkout" && l.consumeKeyword("scm") {
		return &ast.Step{CheckoutSCM: true}, nil
	}
	var paren *ast.ParenArgs
	if l.consumeIf('(') {
		pa, err := parseParenArgsContent(l, ')')
		if err != nil {
			return nil, err
		}
		if err := l.must(')'); err != nil {
			return nil, err
		}
		paren = pa
		l.skipWSComments()
	}
	if l.consumeIf('{') {
		inner, err := parseStepsListRequired(l)
		if err != nil {
			return nil, err
		}
		if err := l.must('}'); err != nil {
			return nil, err
		}
		return &ast.Step{Block: &ast.BlockStep{Name: name, Paren: paren, Steps: inner}}, nil
	}
	ss, err := parseSimpleStepTail(l, name, paren)
	if err != nil {
		return nil, err
	}
	return &ast.Step{Simple: ss}, nil
}

func parseBareStepArgsForSimple(l *Lexer) (*ast.ParenArgs, error) {
	l.skipWSComments()
	if isIdentStart(l.peek()) {
		save := l.i
		_, _ = l.readIdent()
		l.skipWSComments()
		if l.peek() == ':' {
			l.i = save
			var kws []*ast.KwArg
			for {
				l.skipWSComments()
				if !l.byteIdentStart() {
					break
				}
				kw, err := parseKwArg(l)
				if err != nil {
					return nil, err
				}
				kws = append(kws, kw)
				l.skipWSComments()
				if !l.consumeIf(',') {
					break
				}
				l.skipWSComments()
				if !l.byteIdentStart() {
					break
				}
			}
			return &ast.ParenArgs{Kwargs: kws}, nil
		}
		l.i = save
	}
	var args []*ast.Arg
	for {
		a, err := parseArg(l)
		if err != nil {
			return nil, err
		}
		args = append(args, a)
		l.skipWSComments()
		if !l.consumeIf(',') {
			break
		}
	}
	return &ast.ParenArgs{Args: args}, nil
}

func parseSimpleStepTail(l *Lexer, name string, paren *ast.ParenArgs) (*ast.SimpleStep, error) {
	root := &ast.SimpleStep{Name: name, Paren: paren}
	l.skipWSComments()
	if paren == nil && startsBareStepArgs(l) {
		pa, err := parseBareStepArgsForSimple(l)
		if err != nil {
			return nil, err
		}
		root.Args = pa
	}
	cur := root
	for l.consumeIf('.') {
		l.skipWSComments()
		nn, err := l.readIdent()
		if err != nil {
			return nil, err
		}
		var sp *ast.ParenArgs
		if l.consumeIf('(') {
			inner, err := parseParenArgsContent(l, ')')
			if err != nil {
				return nil, err
			}
			if err := l.must(')'); err != nil {
				return nil, err
			}
			sp = inner
			l.skipWSComments()
		}
		next := &ast.SimpleStep{Name: nn, Paren: sp}
		if sp == nil && startsBareStepArgs(l) {
			ba, err := parseBareStepArgsForSimple(l)
			if err != nil {
				return nil, err
			}
			next.Args = ba
		}
		cur.Chain = append(cur.Chain, next)
		cur = next
	}
	return root, nil
}
