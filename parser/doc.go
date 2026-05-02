// Package parser turns Jenkins Declarative Pipeline source (a Jenkinsfile) into
// an [ast.Pipeline]. It matches the grammar and behavior of
// https://github.com/rtyler/jdp (Rust + Pest), not the full Groovy language.
//
// Parsing is structural only: for declarative rules (single agent/stages,
// each stage runnable, and a `pipeline {` probe on the source), also call
// validator.Validate from package jdp-go/validator with the original source
// string and the returned tree.
//
// Bodies inside `script { }` and `when { expression { } }` are kept as opaque
// strings, consistent with upstream jdp.
package parser
