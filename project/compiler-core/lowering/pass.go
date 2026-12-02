package lowering

import "go/ast"

// Pass transforms an AST while preserving Go semantics.
type Pass interface {
	Name() string
	Run(file *ast.File) error
}
