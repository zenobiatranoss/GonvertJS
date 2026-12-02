package lowering

import "go/ast"

// RewriteFunc rewrites a node and reports whether it changed.
type RewriteFunc func(ast.Node) (ast.Node, bool)

// RewriteResult captures a rewrite pass outcome.
type RewriteResult struct {
	Changed bool
}
