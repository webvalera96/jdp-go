package parser

import (
	"jdp-go/ast"
)

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func parseNumberString(l *Lexer) (string, error) {
	l.skipWSComments()
	start := l.i
	if l.consumeIf('-') {
		for l.i < len(l.src) && l.src[l.i] == '0' {
			l.i++
		}
	}
	for l.i < len(l.src) && isDigit(l.src[l.i]) {
		l.i++
	}
	if start == l.i || (l.src[start] == '-' && start+1 == l.i) {
		return "", errAt(l, "expected number")
	}
	return string(l.src[start:l.i]), nil
}

func parseValue(l *Lexer) (*ast.Value, error) {
	l.skipWSComments()
	if l.eof() {
		return nil, errAt(l, "expected value")
	}
	if l.consumeKeyword("true") {
		t := true
		return &ast.Value{Bool: &t}, nil
	}
	if l.consumeKeyword("false") {
		f := false
		return &ast.Value{Bool: &f}, nil
	}
	c := l.peek()
	if c == '\'' || c == '"' {
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.Value{String: s}, nil
	}
	if isDigit(c) || c == '-' {
		n, err := parseNumberString(l)
		if err != nil {
			return nil, err
		}
		return &ast.Value{Number: n}, nil
	}
	if m, ok, err := tryMagicVarChain(l); err != nil {
		return nil, err
	} else if ok {
		return &ast.Value{Magic: m}, nil
	}
	return nil, errAt(l, "expected value")
}

// tryMagicVarChain parses pest magic_vars: base magic then optional (+ (string|magic))*.
func tryMagicVarChain(l *Lexer) (string, bool, error) {
	save := l.i
	m, err := parseMagicVars(l)
	if err != nil {
		l.i = save
		return "", false, nil
	}
	s := m
	for {
		l.skipWSComments()
		if !l.consumeIf('+') {
			break
		}
		l.skipWSComments()
		if p := l.peek(); p == '\'' || p == '"' {
			part, err := parseQuotedString(l)
			if err != nil {
				return "", true, err
			}
			s += part
			continue
		}
		m2, err := parseMagicVars(l)
		if err != nil {
			return "", true, err
		}
		s += m2
	}
	return s, true, nil
}

func tryMagicValue(l *Lexer) (string, bool, error) {
	return tryMagicVarChain(l)
}

func startsBareStepArgs(l *Lexer) bool {
	l.skipWSComments()
	if l.eof() {
		return false
	}
	c := l.peek()
	if c == '[' || c == '\'' || c == '"' {
		return true
	}
	if isDigit(c) || c == '-' {
		return true
	}
	if isIdentStart(c) {
		save := l.i
		_, _ = l.readIdent()
		l.skipWSComments()
		ok := !l.eof() && l.peek() == ':'
		l.i = save
		return ok
	}
	return false
}

func parseKwArg(l *Lexer) (*ast.KwArg, error) {
	name, err := l.readIdent()
	if err != nil {
		return nil, err
	}
	if err := l.must(':'); err != nil {
		return nil, err
	}
	a, err := parseArg(l)
	if err != nil {
		return nil, err
	}
	return &ast.KwArg{Name: name, Arg: a}, nil
}

func parseArg(l *Lexer) (*ast.Arg, error) {
	l.skipWSComments()
	if l.eof() {
		return nil, errAt(l, "expected arg")
	}
	if l.peek() == '[' {
		return parseBracketArg(l)
	}
	if c := l.peek(); c == '\'' || c == '"' {
		v, err := parseValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.Arg{Value: v}, nil
	}
	if l.peek() == 't' || l.peek() == 'f' {
		v, err := parseValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.Arg{Value: v}, nil
	}
	if isDigit(l.peek()) || l.peek() == '-' {
		v, err := parseValue(l)
		if err != nil {
			return nil, err
		}
		return &ast.Arg{Value: v}, nil
	}
	if m, ok, err := tryMagicValue(l); err != nil {
		return nil, err
	} else if ok {
		return &ast.Arg{Value: &ast.Value{Magic: m}}, nil
	}
	if isIdentStart(l.peek()) {
		// could be nested step; try parseStep
		st, err := parseStep(l)
		if err == nil {
			return &ast.Arg{Step: st}, nil
		}
		// fall through value as ident? invalid
		return nil, err
	}
	return nil, errAt(l, "bad arg")
}

func parseBracketArg(l *Lexer) (*ast.Arg, error) {
	if err := l.must('['); err != nil {
		return nil, err
	}
	l.skipWSComments()
	if l.peek() == ']' {
		l.i++
		return &ast.Arg{Array: []*ast.Arg{}}, nil
	}
	// map vs array: if ident : -> kwargs map
	if isIdentStart(l.peek()) {
		save := l.i
		_, _ = l.readIdent()
		l.skipWSComments()
		if l.peek() == ':' {
			l.i = save
			kws, err := parseKwArgsList(l, ']')
			if err != nil {
				return nil, err
			}
			if err := l.must(']'); err != nil {
				return nil, err
			}
			return &ast.Arg{Map: kws}, nil
		}
		l.i = save
	}
	var arr []*ast.Arg
	for {
		l.skipWSComments()
		if l.peek() == ']' {
			l.i++
			return &ast.Arg{Array: arr}, nil
		}
		a, err := parseArg(l)
		if err != nil {
			return nil, err
		}
		arr = append(arr, a)
		l.skipWSComments()
		if l.consumeIf(']') {
			return &ast.Arg{Array: arr}, nil
		}
		if !l.consumeIf(',') {
			return nil, errAt(l, "expected , or ] in array")
		}
		l.skipWSComments()
		if l.peek() == ']' {
			l.i++
			return &ast.Arg{Array: arr}, nil // trailing comma
		}
	}
}

func parseKwArgsList(l *Lexer, until byte) ([]*ast.KwArg, error) {
	var kws []*ast.KwArg
	for {
		l.skipWSComments()
		if l.peek() == until {
			break
		}
		kw, err := parseKwArg(l)
		if err != nil {
			return nil, err
		}
		kws = append(kws, kw)
		l.skipWSComments()
		if l.peek() == until {
			break
		}
		if !l.consumeIf(',') {
			return nil, errAt(l, "expected , in kwargs")
		}
		l.skipWSComments()
		if l.peek() == until {
			break // trailing comma before closing
		}
	}
	return kws, nil
}

func parseParenArgsContent(l *Lexer, close byte) (*ast.ParenArgs, error) {
	l.skipWSComments()
	if l.peek() == close {
		return &ast.ParenArgs{}, nil
	}
	if fc, ok := tryParseFuncCallOnly(l, close); ok {
		return &ast.ParenArgs{Func: fc}, nil
	}
	// kwargs if ident :
	if isIdentStart(l.peek()) {
		save := l.i
		_, _ = l.readIdent()
		l.skipWSComments()
		if l.peek() == ':' {
			l.i = save
			kws, err := parseKwArgsList(l, close)
			if err != nil {
				return nil, err
			}
			return &ast.ParenArgs{Kwargs: kws}, nil
		}
		l.i = save
	}
	// args list
	var args []*ast.Arg
	for {
		l.skipWSComments()
		if l.peek() == close {
			return &ast.ParenArgs{Args: args}, nil
		}
		a, err := parseArg(l)
		if err != nil {
			return nil, err
		}
		args = append(args, a)
		l.skipWSComments()
		if l.peek() == close {
			return &ast.ParenArgs{Args: args}, nil
		}
		if !l.consumeIf(',') {
			return nil, errAt(l, "expected , or closing in paren args")
		}
		l.skipWSComments()
		if l.peek() == close {
			return &ast.ParenArgs{Args: args}, nil
		}
	}
}

// tryParseFuncCallOnly attempts one func call whose consumed input ends immediately before `close`.
func tryParseFuncCallOnly(l *Lexer, close byte) (*ast.FuncCall, bool) {
	save := l.i
	fc, err := parseFuncCall(l)
	if err != nil {
		l.i = save
		return nil, false
	}
	l.skipWSComments()
	if l.eof() || l.peek() != close {
		l.i = save
		return nil, false
	}
	return fc, true
}
