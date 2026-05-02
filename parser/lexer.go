package parser

type Lexer struct {
	src []byte
	i   int
}

func newLexer(src string) *Lexer {
	return &Lexer{src: []byte(src)}
}

func (l *Lexer) eof() bool { return l.i >= len(l.src) }

func (l *Lexer) peek() byte {
	if l.eof() {
		return 0
	}
	return l.src[l.i]
}

func (l *Lexer) pos() int { return l.i }

func (l *Lexer) rest() string {
	if l.i >= len(l.src) {
		return ""
	}
	return string(l.src[l.i:])
}

func isIdentStart(c byte) bool {
	return c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func (l *Lexer) skipWSComments() {
	for l.i < len(l.src) {
		c := l.src[l.i]
		switch c {
		case ' ', '\t', '\n', '\r':
			l.i++
			continue
		}
		if l.i+1 < len(l.src) && c == '/' && l.src[l.i+1] == '/' {
			l.i += 2
			for l.i < len(l.src) && l.src[l.i] != '\n' {
				l.i++
			}
			continue
		}
		if l.i+1 < len(l.src) && c == '/' && l.src[l.i+1] == '*' {
			l.skipBlockComment()
			continue
		}
		break
	}
}

func (l *Lexer) skipBlockComment() {
	l.i += 2
	depth := 1
	for l.i < len(l.src) && depth > 0 {
		if l.i+1 < len(l.src) && l.src[l.i] == '/' && l.src[l.i+1] == '*' {
			depth++
			l.i += 2
			continue
		}
		if l.i+1 < len(l.src) && l.src[l.i] == '*' && l.src[l.i+1] == '/' {
			depth--
			l.i += 2
			continue
		}
		l.i++
	}
}

// consumeKeyword consumes kw if it appears as a whole identifier token at l.i (after skip).
func (l *Lexer) consumeKeyword(kw string) bool {
	l.skipWSComments()
	if l.i+len(kw) > len(l.src) {
		return false
	}
	for j := 0; j < len(kw); j++ {
		if l.src[l.i+j] != kw[j] {
			return false
		}
	}
	end := l.i + len(kw)
	if end < len(l.src) && isIdentCont(l.src[end]) {
		return false
	}
	if l.i > 0 && isIdentCont(l.src[l.i-1]) {
		return false
	}
	l.i = end
	return true
}

func (l *Lexer) consumeIf(b byte) bool {
	l.skipWSComments()
	if !l.eof() && l.src[l.i] == b {
		l.i++
		return true
	}
	return false
}

func (l *Lexer) must(b byte) error {
	l.skipWSComments()
	if l.eof() || l.src[l.i] != b {
		return errAt(l, string(append([]byte("expected byte "), b)))
	}
	l.i++
	return nil
}

func (l *Lexer) readIdent() (string, error) {
	l.skipWSComments()
	if l.eof() {
		return "", errAt(l, "expected identifier")
	}
	if !isIdentStart(l.peek()) {
		return "", errAt(l, "expected identifier")
	}
	start := l.i
	l.i++
	for l.i < len(l.src) && isIdentCont(l.src[l.i]) {
		l.i++
	}
	return string(l.src[start:l.i]), nil
}

func (l *Lexer) byteIdentStart() bool {
	l.skipWSComments()
	return !l.eof() && isIdentStart(l.peek())
}
