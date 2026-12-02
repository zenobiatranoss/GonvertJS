package typechecker

import "go/ast"

// CheckInput is the input to semantic checking.
type CheckInput struct {
	Files []*ast.File
}

// CheckResult is the output of semantic checking.
type CheckResult struct {
	Diagnostics []Diagnostic
}

// Checker performs semantic analysis.
type Checker interface {
	Check(input CheckInput) (CheckResult, error)
}
