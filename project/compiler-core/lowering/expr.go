package lowering

import "go/ast"

// ExprPass transforms expressions.
type ExprPass interface {
	RewriteExpr(ast.Expr) (ast.Expr, bool)
}
