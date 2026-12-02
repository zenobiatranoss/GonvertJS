package lowering

import "go/ast"

// StmtPass transforms statements.
type StmtPass interface {
	RewriteStmt(ast.Stmt) (ast.Stmt, bool)
}
