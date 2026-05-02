package parser

import "fmt"

// Error is a parse failure at a byte offset in the original Jenkinsfile source.
// Errors from [Parse] can be type-asserted to *Error for location details.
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
