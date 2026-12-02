package parser

import "go/ast"

// ParseResult contains the parsed AST and any diagnostics.
type ParseResult struct {
	File        *ast.File
	Diagnostics []Diagnostic
}

// Parser parses Go source files into ASTs.
type Parser interface {
	Parse(file SourceFile) (ParseResult, error)
}
