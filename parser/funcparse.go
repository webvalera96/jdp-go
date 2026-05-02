package parser

import "jdp-go/ast"

func parseFuncCall(l *Lexer) (*ast.FuncCall, error) {
	name, err := l.readIdent()
	if err != nil {
		return nil, err
	}
	fc := &ast.FuncCall{Name: name}
	l.skipWSComments()
	if l.consumeIf('(') {
		inner, err := parseParenArgsContent(l, ')')
		if err != nil {
			return nil, err
		}
		fc.Paren = inner
		if err := l.must(')'); err != nil {
			return nil, err
		}
	}
	l.skipWSComments()
	if l.byteIdentStart() {
		tail, err := parseFuncCall(l)
		if err != nil {
			return nil, err
		}
		fc.Tail = tail
	}
	return fc, nil
}

func parseFuncListUntilClose(l *Lexer) ([]ast.FuncCall, error) {
	var out []ast.FuncCall
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			break
		}
		fc, err := parseFuncCall(l)
		if err != nil {
			return nil, err
		}
		out = append(out, *fc)
	}
	return out, nil
}
