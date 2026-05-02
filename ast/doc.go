// Package ast is the syntax tree for Jenkins Declarative Pipeline, aligned with
// https://github.com/rtyler/jdp — not a full Groovy AST.
//
// Top-level structure is [Pipeline]: optional text before `pipeline {`,
// an ordered list of directives, then any trailing source after the closing `}`.
//
// JSON struct tags are stable for serialization; several fields intentionally
// hold raw Groovy fragments (for example [Step.Script], [WhenExpression.Body])
// where the parser does not interpret the inner language.
package ast
