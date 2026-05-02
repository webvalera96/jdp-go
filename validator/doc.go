// Package validator checks a parsed [ast.Pipeline] against the same
// declarative semantics enforced by rtyler/jdp (see upstream lib.rs).
//
// It requires the original source string so it can verify that the file still
// contains a `pipeline {` block (declarative probe), in addition to counting
// top-level agent and stages directives and ensuring every stage has steps,
// parallel branches, or nested stages (including recursion into parallel and
// nested stages).
package validator
