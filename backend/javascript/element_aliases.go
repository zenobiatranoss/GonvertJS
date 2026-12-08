package javascript

import (
	"go/ast"
	"go/token"
	gotypesstd "go/types"

	gotypes "github.com/zenobiatranoss/GonvertJS/types"
)

// a pointer to a struct is just the struct object. but &s[i] is a proxy that
// re-reads the slot every time, so s[i] = v or an append that regrows the slice
// shows through the pointer like in go. nice, except the proxy traps on every
// field read and write, and a loop over structs is nothing but field reads and
// writes. so it's slow. very slow.
//
// the common shape:
//
//	b := &s[i]
//	... b.x ... b.y += ...
//
// no proxy needed there as long as nothing after it can put a different object
// in the slot or hand the turn to another goroutine. we decide that up front and
// only when we can actually see it's true: b is only ever the base of a field
// selector, and the rest of the block has no calls except conversions, builtins
// that don't touch the slice and math funcs. no stores into elements or through
// pointers, no closures, no channel ops, no go or defer, no goto, and no loop
// that might sit waiting on another goroutine. anything else keeps the proxy
func markDirectElementAliases(file *ast.File, analysis *gotypes.Result) map[*ast.UnaryExpr]bool {
	if analysis == nil {
		return nil
	}

	marked := map[*ast.UnaryExpr]bool{}

	scan := func(list []ast.Stmt) {
		for position, stmt := range list {
			assign, ok := stmt.(*ast.AssignStmt)

			if !ok || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				continue
			}

			name, ok := assign.Lhs[0].(*ast.Ident)

			if !ok || name.Name == "_" {
				continue
			}

			address, ok := ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr)

			if !ok || address.Op != token.AND {
				continue
			}

			index, ok := ast.Unparen(address.X).(*ast.IndexExpr)

			if !ok || !isStructElementAddress(analysis, address, index) {
				continue
			}

			variable, ok := analysis.Defs[name].(*gotypesstd.Var)

			if !ok {
				continue
			}

			if aliasRegionIsSafe(analysis, list[position+1:], variable) {
				marked[address] = true
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.BlockStmt:
			scan(n.List)
		case *ast.CaseClause:
			scan(n.Body)
		case *ast.CommClause:
			scan(n.Body)
		}

		return true
	})

	return marked
}

func isStructElementAddress(analysis *gotypes.Result, address *ast.UnaryExpr, index *ast.IndexExpr) bool {
	info, ok := analysis.Types[address]

	if !ok || info.Type == nil {
		return false
	}

	pointer, ok := gotypesstd.Unalias(info.Type).Underlying().(*gotypesstd.Pointer)

	if !ok {
		return false
	}

	if _, ok := pointer.Elem().Underlying().(*gotypesstd.Struct); !ok {
		return false
	}

	owner, ok := analysis.Types[index.X]

	if !ok || owner.Type == nil {
		return false
	}

	switch gotypesstd.Unalias(owner.Type).Underlying().(type) {
	case *gotypesstd.Slice, *gotypesstd.Array:
		return true
	}

	return false
}

var aliasSafeBuiltins = map[string]bool{
	"len": true, "cap": true, "min": true, "max": true,
	"real": true, "imag": true, "complex": true,
}

func aliasRegionIsSafe(analysis *gotypes.Result, region []ast.Stmt, variable *gotypesstd.Var) bool {
	safe := true

	for _, stmt := range region {
		var stack []ast.Node

		ast.Inspect(stmt, func(node ast.Node) bool {
			if !safe {
				return false
			}

			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}

			if !aliasNodeIsSafe(analysis, node, stack, variable) {
				safe = false
				return false
			}

			stack = append(stack, node)

			return true
		})

		if !safe {
			return false
		}
	}

	return true
}

func aliasNodeIsSafe(analysis *gotypes.Result, node ast.Node, stack []ast.Node, variable *gotypesstd.Var) bool {
	switch n := node.(type) {
	case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt, *ast.LabeledStmt:
		return false

	case *ast.BranchStmt:
		return n.Tok != token.GOTO

	case *ast.UnaryExpr:
		return n.Op != token.ARROW

	case *ast.ForStmt:
		// a loop with no init and no post might be waiting on another goroutine,
		// so it gets preempted
		return n.Init != nil || n.Post != nil

	case *ast.RangeStmt:
		if info, ok := analysis.Types[n.X]; ok && info.Type != nil {
			switch gotypesstd.Unalias(info.Type).Underlying().(type) {
			case *gotypesstd.Chan, *gotypesstd.Signature:
				return false
			}
		}

		if n.Tok == token.ASSIGN {
			return isPlainAssignTarget(analysis, n.Key) && isPlainAssignTarget(analysis, n.Value)
		}

	case *ast.AssignStmt:
		for _, target := range n.Lhs {
			if !isPlainAssignTarget(analysis, target) {
				return false
			}
		}

	case *ast.IncDecStmt:
		return isPlainAssignTarget(analysis, n.X)

	case *ast.CallExpr:
		return aliasCallIsSafe(analysis, n)

	case *ast.Ident:
		if analysis.Uses[n] != gotypesstd.Object(variable) {
			return true
		}

		if len(stack) == 0 {
			return false
		}

		selector, ok := stack[len(stack)-1].(*ast.SelectorExpr)

		if !ok || selector.X != ast.Expr(n) {
			return false
		}

		selection := analysis.Selections[selector]

		return selection != nil && selection.Kind() == gotypesstd.FieldVal
	}

	return true
}

// a variable, a field, or an element holding a plain number, string or bool.
// those change what a variable or field holds, never which object a slot holds
func isPlainAssignTarget(analysis *gotypes.Result, target ast.Expr) bool {
	if target == nil {
		return true
	}

	switch t := ast.Unparen(target).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return true

	case *ast.IndexExpr:
		info, ok := analysis.Types[t]

		if !ok || info.Type == nil {
			return false
		}

		_, basic := gotypesstd.Unalias(info.Type).Underlying().(*gotypesstd.Basic)

		return basic
	}

	return false
}

func aliasCallIsSafe(analysis *gotypes.Result, call *ast.CallExpr) bool {
	if info, ok := analysis.Types[call.Fun]; ok && info.IsType() {
		return true
	}

	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		builtin, ok := analysis.Uses[fun].(*gotypesstd.Builtin)

		return ok && aliasSafeBuiltins[builtin.Name()]

	case *ast.SelectorExpr:
		function, ok := analysis.Uses[fun.Sel].(*gotypesstd.Func)

		if !ok || function.Pkg() == nil {
			return false
		}

		if signature, ok := function.Type().(*gotypesstd.Signature); ok && signature.Recv() != nil {
			return false
		}

		return function.Pkg().Path() == "math"
	}

	return false
}
