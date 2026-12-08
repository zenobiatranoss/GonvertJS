package javascript

import (
	"go/ast"
	gotypesstd "go/types"
)

// p[i] on a pointer to an array really means (*p)[i], go just doesn't make you
// say it. here a pointer to an array is a wrapper around the array, so we spell
// out the deref before emitting. runs once on the ast, and the operand it leaves
// behind is the array itself so nothing derefs it twice
func derefArrayPointerOperands(file *ast.File, types map[ast.Expr]gotypesstd.TypeAndValue) {
	if types == nil {
		return
	}

	arrayOf := func(expr ast.Expr) (gotypesstd.Type, bool) {
		info, ok := types[expr]
		if !ok || info.Type == nil || !info.IsValue() {
			return nil, false
		}

		pointer, ok := gotypesstd.Unalias(info.Type).Underlying().(*gotypesstd.Pointer)
		if !ok {
			return nil, false
		}

		if _, ok := pointer.Elem().Underlying().(*gotypesstd.Array); !ok {
			return nil, false
		}

		return pointer.Elem(), true
	}

	deref := func(expr ast.Expr) ast.Expr {
		element, ok := arrayOf(expr)
		if !ok {
			return expr
		}

		star := &ast.StarExpr{Star: expr.Pos(), X: expr}
		types[star] = gotypesstd.TypeAndValue{Type: element, Value: nil}

		return star
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.IndexExpr:
			n.X = deref(n.X)
		case *ast.SliceExpr:
			n.X = deref(n.X)
		}

		return true
	})
}
