package parser

import "jdp-go/ast"

func parseWhen(l *Lexer) (*ast.When, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	w := &ast.When{}
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		it, err := parseWhenItem(l)
		if err != nil {
			return nil, err
		}
		w.Items = append(w.Items, it)
	}
	return w, nil
}

func parseWhenItem(l *Lexer) (ast.WhenItem, error) {
	if l.consumeKeyword("beforeInput") {
		b, err := parseBoolLit(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenQualifier{BeforeInput: &b}, nil
	}
	if l.consumeKeyword("beforeAgent") {
		b, err := parseBoolLit(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenQualifier{BeforeAgent: &b}, nil
	}
	if l.consumeKeyword("beforeOptions") {
		b, err := parseBoolLit(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenQualifier{BeforeOptions: &b}, nil
	}
	if l.consumeKeyword("not") {
		if err := l.must('{'); err != nil {
			return nil, err
		}
		var conds []ast.WhenItem
		for {
			l.skipWSComments()
			if l.peek() == '}' {
				l.i++
				break
			}
			c, err := parseWhenItem(l)
			if err != nil {
				return nil, err
			}
			conds = append(conds, c)
		}
		return &ast.WhenNot{Conditions: conds}, nil
	}
	if l.consumeKeyword("allOf") {
		return parseWhenPredicateBlock(l, func(conds []ast.WhenItem) ast.WhenItem {
			return &ast.WhenAllOf{Conditions: conds}
		})
	}
	if l.consumeKeyword("anyOf") {
		return parseWhenPredicateBlock(l, func(conds []ast.WhenItem) ast.WhenItem {
			return &ast.WhenAnyOf{Conditions: conds}
		})
	}
	if l.consumeKeyword("expression") {
		body, err := parseWhenExpressionBody(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenExpression{Body: body}, nil
	}
	if l.consumeKeyword("branch") {
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenBranch{Pattern: s}, nil
	}
	if l.consumeKeyword("tag") {
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenTag{Tag: s}, nil
	}
	if l.consumeKeyword("triggeredBy") {
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenTriggered{By: s}, nil
	}
	if l.consumeKeyword("environment") {
		kws, err := parseKwargsSequence(l)
		if err != nil {
			return nil, err
		}
		return &ast.WhenEnvironment{Kwargs: kws}, nil
	}
	return nil, errAt(l, "unknown when item")
}

func parseBoolLit(l *Lexer) (bool, error) {
	l.skipWSComments()
	if l.consumeKeyword("true") {
		return true, nil
	}
	if l.consumeKeyword("false") {
		return false, nil
	}
	return false, errAt(l, "expected bool")
}

func parseKwargsSequence(l *Lexer) ([]*ast.KwArg, error) {
	var kws []*ast.KwArg
	for {
		l.skipWSComments()
		if !l.byteIdentStart() {
			break
		}
		save := l.i
		_, err := l.readIdent()
		if err != nil {
			return nil, err
		}
		l.skipWSComments()
		if l.eof() || l.peek() != ':' {
			l.i = save
			break
		}
		l.i = save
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
		// trailing comma then end (caller checks closing brace)
		if !l.byteIdentStart() {
			break
		}
	}
	if len(kws) == 0 {
		return nil, errAt(l, "expected kwargs")
	}
	return kws, nil
}

func parseWhenPredicateBlock(l *Lexer, wrap func([]ast.WhenItem) ast.WhenItem) (ast.WhenItem, error) {
	if err := l.must('{'); err != nil {
		return nil, err
	}
	var conds []ast.WhenItem
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		c, err := parseWhenItem(l)
		if err != nil {
			return nil, err
		}
		conds = append(conds, c)
	}
	return wrap(conds), nil
}
