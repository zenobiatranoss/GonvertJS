package parser

import "go/ast"

// FileAST wraps a parsed Go file with metadata.
type FileAST struct {
	Path string
	AST  *ast.File
}
