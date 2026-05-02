package parser

import "fmt"

// Error is a parse error with a byte offset into the source.
type Error struct {
	Offset  int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("parse error at %d: %s", e.Offset, e.Message)
}

func errAt(l *Lexer, msg string) *Error {
	return &Error{Offset: l.i, Message: msg}
}
