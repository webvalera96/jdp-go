package parser

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

// parseStringValue parses the pest `string` rule: quoted literal then optional (+ (magic|string))*.
func parseStringValue(l *Lexer) (string, error) {
	s, err := parseQuotedString(l)
	if err != nil {
		return "", err
	}
	for {
		l.skipWSComments()
		if !l.consumeIf('+') {
			break
		}
		l.skipWSComments()
		if lit, err2 := tryParseQuotedString(l); err2 == nil && lit != "" {
			s += lit
			continue
		}
		m, err3 := parseMagicVars(l)
		if err3 != nil {
			return "", err3
		}
		s += m
	}
	return s, nil
}

func tryParseQuotedString(l *Lexer) (string, error) {
	l.skipWSComments()
	if l.eof() {
		return "", errAt(l, "expected string")
	}
	switch l.peek() {
	case '\'', '"':
		return parseQuotedString(l)
	default:
		return "", errAt(l, "expected quoted string")
	}
}

func parseQuotedString(l *Lexer) (string, error) {
	l.skipWSComments()
	if l.eof() {
		return "", errAt(l, "expected string")
	}
	if l.i+2 < len(l.src) && l.src[l.i] == '\'' && l.src[l.i+1] == '\'' && l.src[l.i+2] == '\'' {
		return parseTripleQuoted(l, '\'', "'''")
	}
	if l.i+2 < len(l.src) && l.src[l.i] == '"' && l.src[l.i+1] == '"' && l.src[l.i+2] == '"' {
		return parseTripleQuoted(l, '"', `"""`)
	}
	if l.peek() == '\'' {
		return parseSingleQuoted(l)
	}
	if l.peek() == '"' {
		return parseDoubleQuoted(l)
	}
	return "", errAt(l, "expected quoted string")
}

func parseSingleQuoted(l *Lexer) (string, error) {
	l.i++ // '
	var sb []byte
	for l.i < len(l.src) {
		c := l.src[l.i]
		if c == '\'' {
			l.i++
			return string(sb), nil
		}
		if c == '\\' {
			ch, err := parseEscape(l)
			if err != nil {
				return "", err
			}
			sb = append(sb, ch...)
			continue
		}
		sb = append(sb, c)
		l.i++
	}
	return "", errAt(l, "unterminated single-quoted string")
}

func parseDoubleQuoted(l *Lexer) (string, error) {
	l.i++ // "
	var sb []byte
	for l.i < len(l.src) {
		c := l.src[l.i]
		if c == '"' {
			l.i++
			return string(sb), nil
		}
		if c == '\\' {
			ch, err := parseEscape(l)
			if err != nil {
				return "", err
			}
			sb = append(sb, ch...)
			continue
		}
		sb = append(sb, c)
		l.i++
	}
	return "", errAt(l, "unterminated double-quoted string")
}

func parseTripleQuoted(l *Lexer, q byte, marker string) (string, error) {
	l.i += len(marker)
	var sb []byte
	end := []byte{q, q, q}
	for l.i < len(l.src) {
		if l.i+2 < len(l.src) && l.src[l.i] == end[0] && l.src[l.i+1] == end[1] && l.src[l.i+2] == end[2] {
			// check escape before closing
			if len(sb) > 0 && sb[len(sb)-1] == '\\' {
				// pest: (!("'''" | "\\") ~ ANY)* — closing ''' not preceded by escape logic is complex; strip one backslash if triple end
			}
			l.i += 3
			return string(sb), nil
		}
		if l.src[l.i] == '\\' {
			ch, err := parseEscape(l)
			if err != nil {
				return "", err
			}
			sb = append(sb, ch...)
			continue
		}
		sb = append(sb, l.src[l.i])
		l.i++
	}
	return "", errAt(l, "unterminated triple-quoted string")
}

func parseEscape(l *Lexer) ([]byte, error) {
	if l.eof() || l.src[l.i] != '\\' {
		return nil, errAt(l, "bad escape")
	}
	l.i++
	if l.eof() {
		return nil, errAt(l, "bad escape")
	}
	c := l.src[l.i]
	l.i++
	switch c {
	case '"', '\\', '\'', '/':
		return []byte{c}, nil
	case 'r':
		return []byte{'\r'}, nil
	case 'n':
		return []byte{'\n'}, nil
	case 't':
		return []byte{'\t'}, nil
	case '0':
		return []byte{0}, nil
	case 'x':
		if l.i+1 >= len(l.src) {
			return nil, errAt(l, "bad hex escape")
		}
		b, err := strconv.ParseUint(string(l.src[l.i:l.i+2]), 16, 8)
		if err != nil {
			return nil, err
		}
		l.i += 2
		return []byte{byte(b)}, nil
	case 'u':
		if l.eof() || l.src[l.i] != '{' {
			return nil, errAt(l, "bad unicode escape")
		}
		l.i++
		start := l.i
		for l.i < len(l.src) && l.src[l.i] != '}' {
			l.i++
		}
		if l.eof() {
			return nil, errAt(l, "bad unicode escape")
		}
		cp, err := strconv.ParseUint(string(l.src[start:l.i]), 16, 32)
		if err != nil {
			return nil, err
		}
		l.i++ // }
		var buf [4]byte
		n := utf8.EncodeRune(buf[:], rune(cp))
		return buf[:n], nil
	default:
		return []byte{c}, nil
	}
}

func parseMagicVars(l *Lexer) (string, error) {
	l.skipWSComments()
	if l.consumeKeyword("WORKSPACE") {
		return "WORKSPACE", nil
	}
	if l.consumeKeyword("env") {
		if !l.consumeIf('.') {
			return "", errAt(l, "expected . after env")
		}
		n, err := readNestedRefString(l)
		if err != nil {
			return "", err
		}
		return "env." + n, nil
	}
	if l.consumeKeyword("scm") {
		if !l.consumeIf('.') {
			return "", errAt(l, "expected . after scm")
		}
		n, err := readNestedRefString(l)
		if err != nil {
			return "", err
		}
		return "scm." + n, nil
	}
	if l.consumeKeyword("params") {
		if !l.consumeIf('.') {
			return "", errAt(l, "expected . after params")
		}
		n, err := readNestedRefString(l)
		if err != nil {
			return "", err
		}
		return "params." + n, nil
	}
	if l.consumeKeyword("hudson") {
		if !l.consumeIf('.') {
			return "", errAt(l, "expected . after hudson")
		}
		n, err := readNestedRefString(l)
		if err != nil {
			return "", err
		}
		return "hudson." + n, nil
	}
	return "", errAt(l, "expected magic variable")
}

func readNestedRefString(l *Lexer) (string, error) {
	var parts []string
	for {
		id, err := l.readIdent()
		if err != nil {
			return "", err
		}
		parts = append(parts, id)
		if l.consumeIf('[') {
			num, err := l.readNumberDigits()
			if err != nil {
				return "", err
			}
			if err := l.must(']'); err != nil {
				return "", err
			}
			parts[len(parts)-1] = fmt.Sprintf("%s[%s]", id, num)
		}
		if l.consumeIf('.') {
			continue
		}
		break
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += "." + parts[i]
	}
	return out, nil
}

// readNumberLiteral reads digits for array index in nestedRef (pest uses number rule).
func (l *Lexer) readNumberDigits() (string, error) {
	l.skipWSComments()
	start := l.i
	for l.i < len(l.src) && l.src[l.i] >= '0' && l.src[l.i] <= '9' {
		l.i++
	}
	if start == l.i {
		return "", errAt(l, "expected number")
	}
	return string(l.src[start:l.i]), nil
}
