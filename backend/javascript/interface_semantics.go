package javascript

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e *emitter) emitInterfaceComparison(expr *ast.BinaryExpr) (bool, error) {
	if expr == nil {
		return false, nil
	}

	if expr.Op != token.EQL && expr.Op != token.NEQ {
		return false, nil
	}

	if !e.isInterfaceExpr(expr.X) && !e.isInterfaceExpr(expr.Y) && !e.isAggregateComparison(expr) {
		// A type parameter that is only known to be comparable may turn out to be
		// a struct or an array, which == compares field by field and JavaScript's
		// == compares by identity. What it turns out to be is only known to the
		// descriptor the call gave it, so the runtime is asked with that.
		if descriptor, ok := e.typeParamComparisonDescriptor(expr); ok {
			e.needsRuntime = true
			e.write("go2jsEqualParam(" + descriptor + ", ")

			if err := e.emitExpr(expr.X); err != nil {
				return true, err
			}

			e.write(", ")

			if err := e.emitExpr(expr.Y); err != nil {
				return true, err
			}

			e.write(")")

			if expr.Op == token.NEQ {
				e.write(" === false")
			}

			return true, nil
		}

		return false, nil
	}

	e.needsRuntime = true
	e.write("go2jsEqual(")

	if err := e.emitComparisonOperand(expr.X, expr.Y); err != nil {
		return true, err
	}

	e.write(", ")

	if err := e.emitComparisonOperand(expr.Y, expr.X); err != nil {
		return true, err
	}

	e.write(")")

	if expr.Op == token.NEQ {
		e.write(" === false")
	}

	return true, nil
}

// typeParamComparisonDescriptor answers the descriptor of the type parameter
// both sides of a comparison are made of, when they are made of one.
func (e *emitter) typeParamComparisonDescriptor(expr *ast.BinaryExpr) (string, bool) {
	if e.analysis == nil {
		return "", false
	}

	left, leftOK := types.Unalias(e.analyzedType(expr.X)).(*types.TypeParam)
	right, rightOK := types.Unalias(e.analyzedType(expr.Y)).(*types.TypeParam)

	if !leftOK || !rightOK || left != right {
		return "", false
	}

	return e.currentGenericTypeDescriptor(left)
}

func (e *emitter) isAggregateComparison(expr *ast.BinaryExpr) bool {
	return e.isAggregateType(e.analyzedType(expr.X)) || e.isAggregateType(e.analyzedType(expr.Y))
}

// emitComparisonOperand boxes a concrete value when the other operand of an
// interface comparison is an interface, so both sides carry the same runtime
// type identity that Go's == operator compares. A nil pointer is the case that
// needs it most: once it stands in an interface it is no longer nil, and only
// the box says so.
func (e *emitter) emitComparisonOperand(expr, other ast.Expr) error {
	if e.analysis != nil && expr != nil && other != nil {
		otherType := e.analyzedType(other)

		if isInterfaceTarget(otherType) && !e.isInterfaceExpr(expr) {
			return e.emitInterfaceValue(expr, otherType)
		}
	}

	return e.emitExpr(expr)
}

// emitInterfaceFieldValue boxes a defined basic type stored in an interface
// typed struct field. Other field types keep their existing representation so
// error chains and struct comparisons stay unchanged.
func (e *emitter) emitInterfaceFieldValue(expr ast.Expr, fieldType types.Type) error {
	if e.analysis != nil && expr != nil && isInterfaceTarget(fieldType) {
		exprType := e.analyzedType(expr)

		if _, ok := namedBasicTypeName(exprType); ok {
			return e.emitInterfaceValue(expr, fieldType)
		}

		// A declared slice, map or array type carries methods of its own, which
		// live on the type rather than on a bare array or map. Stored without a
		// box it would reach the interface call as the bare value and have no
		// method to answer with, so it is boxed the way a declared basic type is.
		if exprType != nil && !isInterfaceGoType(exprType) {
			if named, ok := types.Unalias(exprType).(*types.Named); ok {
				switch named.Underlying().(type) {
				case *types.Slice, *types.Map, *types.Array:
					return e.emitInterfaceValue(expr, fieldType)
				}
			}
		}

		// a struct or array stored in an interface is a copy, same as when it's
		// assigned to a variable of that type. without this the interface kept
		// the very same object and saw later changes to the original
		if exprType != nil && !isInterfaceGoType(exprType) {
			switch exprType.Underlying().(type) {
			case *types.Struct, *types.Array:
				return e.emitStructFieldValue(expr, exprType)
			}
		}
	}

	return e.emitExpr(expr)
}

func (e *emitter) isAggregateType(t types.Type) bool {
	if t == nil {
		return false
	}

	if interfaceType, ok := t.Underlying().(*types.Interface); ok && interfaceType.Empty() {
		return true
	}

	switch t.Underlying().(type) {
	case *types.Struct, *types.Array:
		return true
	}

	return false
}
