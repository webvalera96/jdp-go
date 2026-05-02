package parser

// parseGroovyOpaque consumes a brace-balanced region starting at the first byte *inside*
// `{` (caller must have consumed the opening `{`). Leaves `}` consumed, returns inner text.
func parseGroovyOpaque(l *Lexer) (string, error) {
	depth := 1
	start := l.i
	for depth > 0 && l.i < len(l.src) {
		// comments inside groovy (Jenkins allows // and /* */)
		if !l.eof() && l.i+1 < len(l.src) && l.src[l.i] == '/' && l.src[l.i+1] == '/' {
			l.i += 2
			for l.i < len(l.src) && l.src[l.i] != '\n' {
				l.i++
			}
			continue
		}
		if l.i+1 < len(l.src) && l.src[l.i] == '/' && l.src[l.i+1] == '*' {
			l.skipBlockComment()
			continue
		}

		c := l.src[l.i]
		switch c {
		case '\'':
			if l.i+2 < len(l.src) && l.src[l.i+1] == '\'' && l.src[l.i+2] == '\'' {
				if err := skipTripleQuoted(l, '\''); err != nil {
					return "", err
				}
			} else if err := skipSingleQuoted(l); err != nil {
				return "", err
			}
			continue
		case '"':
			if l.i+2 < len(l.src) && l.src[l.i+1] == '"' && l.src[l.i+2] == '"' {
				if err := skipTripleQuoted(l, '"'); err != nil {
					return "", err
				}
			} else if err := skipDoubleQuoted(l); err != nil {
				return "", err
			}
			continue
		case '{':
			l.i++
			depth++
			continue
		case '}':
			l.i++
			depth--
			if depth == 0 {
				return string(l.src[start : l.i-1]), nil
			}
			continue
		default:
			l.i++
		}
	}
	return "", errAt(l, "unterminated groovy block")
}

func skipSingleQuoted(l *Lexer) error {
	l.i++ // '
	for l.i < len(l.src) {
		c := l.src[l.i]
		if c == '\'' {
			l.i++
			return nil
		}
		if c == '\\' {
			l.i++
			if l.i < len(l.src) {
				l.i++
			}
			continue
		}
		l.i++
	}
	return errAt(l, "unterminated string in groovy scan")
}

func skipDoubleQuoted(l *Lexer) error {
	l.i++ // "
	for l.i < len(l.src) {
		c := l.src[l.i]
		if c == '"' {
			l.i++
			return nil
		}
		if c == '\\' {
			l.i++
			if l.i < len(l.src) {
				l.i++
			}
			continue
		}
		l.i++
	}
	return errAt(l, "unterminated string in groovy scan")
}

func skipTripleQuoted(l *Lexer, q byte) error {
	l.i += 3
	for l.i+2 < len(l.src) {
		if l.src[l.i] == q && l.src[l.i+1] == q && l.src[l.i+2] == q {
			l.i += 3
			return nil
		}
		if l.src[l.i] == '\\' {
			l.i++
			if l.i < len(l.src) {
				l.i++
			}
			continue
		}
		l.i++
	}
	return errAt(l, "unterminated triple-quoted string in groovy scan")
}

// parseWhenExpressionBody matches pest whenExpression: first closing `}` (no string awareness).
func parseWhenExpressionBody(l *Lexer) (string, error) {
	if err := l.must('{'); err != nil {
		return "", err
	}
	start := l.i
	for l.i < len(l.src) {
		if l.src[l.i] == '}' {
			body := string(l.src[start:l.i])
			l.i++
			return body, nil
		}
		l.i++
	}
	return "", errAt(l, "unterminated expression block")
}
