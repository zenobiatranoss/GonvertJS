package javascript

import (
	"go/ast"
	"go/constant"
	"go/token"
	gotypesstd "go/types"
)

// a loop like `for i := 0; i < n; i++` is by far the most common thing in
// any program, and without this every single turn of it went through the wide
// int helper just to add one. that's a function call to bump a counter.
//
// it's safe to use a plain ++ when we can see the counter never gets anywhere
// near 2^53: it starts at a small constant, only ever steps by one, and the
// loop stops when it passes some bound. getting past 2^53 would take about
// a century of iterations, so i'm not worried. but nothing in the body may
// assign to it, take its address or reuse it as a range key, because then all
// bets are off and it takes the slow path like before.
func (e *emitter) isPlainCounterLoop(stmt *ast.ForStmt) bool {
	if e.analysis == nil || stmt.Init == nil || stmt.Cond == nil || stmt.Post == nil {
		return false
	}

	init, ok := stmt.Init.(*ast.AssignStmt)

	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return false
	}

	name, ok := init.Lhs[0].(*ast.Ident)

	if !ok || name.Name == "_" {
		return false
	}

	counter := e.analysis.Defs[name]

	if counter == nil || !isWideIntType(counter.Type()) {
		return false
	}

	start, ok := e.analysis.Types[init.Rhs[0]]

	if !ok || start.Value == nil || start.Value.Kind() != constant.Int {
		return false
	}

	if value, exact := constant.Int64Val(start.Value); !exact || value < 0 || value > 1<<31 {
		return false
	}

	post, ok := stmt.Post.(*ast.IncDecStmt)

	if !ok || post.Tok != token.INC || e.analysis.Uses[identOf(post.X)] != counter {
		return false
	}

	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)

	if !ok || (cond.Op != token.LSS && cond.Op != token.LEQ) || e.analysis.Uses[identOf(cond.X)] != counter {
		return false
	}

	return !e.counterIsTouched(stmt.Body, counter)
}

func identOf(expr ast.Expr) *ast.Ident {
	ident, _ := ast.Unparen(expr).(*ast.Ident)

	return ident
}

// does anything in the body write to the counter, or hand out its address?
func (e *emitter) counterIsTouched(body *ast.BlockStmt, counter gotypesstd.Object) bool {
	is := func(expr ast.Expr) bool {
		ident := identOf(expr)

		return ident != nil && e.analysis.Uses[ident] == counter
	}

	touched := false

	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if is(lhs) {
					touched = true
				}
			}

		case *ast.IncDecStmt:
			if is(n.X) {
				touched = true
			}

		case *ast.UnaryExpr:
			if n.Op == token.AND && is(n.X) {
				touched = true
			}

		case *ast.RangeStmt:
			if is(n.Key) || (n.Value != nil && is(n.Value)) {
				touched = true
			}
		}

		return !touched
	})

	return touched
}
