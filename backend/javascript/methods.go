package javascript

import (
	"go/ast"
	"go/token"
	gotypes "go/types"
)

func (e *emitter) selectorMethod(sel *ast.SelectorExpr) (*gotypes.Func, *gotypes.Signature, gotypes.SelectionKind, bool) {
	if e.analysis == nil || sel == nil {
		return nil, nil, 0, false
	}

	selection := e.selectionOf(sel)
	if selection == nil {
		return nil, nil, 0, false
	}

	method, ok := selection.Obj().(*gotypes.Func)
	if !ok {
		return nil, nil, selection.Kind(), false
	}

	signature, ok := method.Type().(*gotypes.Signature)
	if !ok {
		return nil, nil, selection.Kind(), false
	}

	return method, signature, selection.Kind(), true
}

func (e *emitter) methodValueCopiesReceiver(signature *gotypes.Signature) bool {
	if signature == nil || signature.Recv() == nil {
		return false
	}

	_, pointer := signature.Recv().Type().(*gotypes.Pointer)
	return !pointer
}

// emitMethodValueOperand writes the receiver a method value captures. A method
// with a pointer receiver borrows the address of a value it is asked of, while a
// value receiver reads through a pointer it is asked of. An interface keeps its
// own box because the call has to choose the method from what it holds.
func (e *emitter) emitMethodValueOperand(sel *ast.SelectorExpr, signature *gotypes.Signature) error {
	operandType := e.analyzedType(sel.X)

	if operandType != nil {
		if _, isInterface := gotypes.Unalias(operandType).Underlying().(*gotypes.Interface); isInterface {
			return e.emitExpr(sel.X)
		}
	}

	pointerMethod := false

	if signature != nil && signature.Recv() != nil {
		_, pointerMethod = gotypes.Unalias(signature.Recv().Type()).(*gotypes.Pointer)
	}

	_, pointerOperand := gotypes.Unalias(operandType).(*gotypes.Pointer)

	if pointerMethod && !pointerOperand {
		return e.emitExpr(&ast.UnaryExpr{Op: token.AND, X: sel.X})
	}

	// A pointer receiver already reads its own value through the dereference
	// the emitter gives a scalar receiver name, so it must not be unwrapped a
	// second time here.
	receiverName := false

	if ident, ok := sel.X.(*ast.Ident); ok {
		receiverName = ident.Name == e.scalarReceiver && !e.isShadowed(ident.Name)
	}

	if !pointerMethod && pointerOperand && !receiverName {
		e.write("go2jsDeref(")

		if err := e.emitExpr(sel.X); err != nil {
			return err
		}

		e.write(")")
		return nil
	}

	return e.emitExpr(sel.X)
}

func (e *emitter) methodSetHas(t gotypes.Type, name string) bool {
	if t == nil || name == "" {
		return false
	}

	set := gotypes.NewMethodSet(t)

	for i := 0; i < set.Len(); i++ {
		if set.At(i).Obj().Name() == name {
			return true
		}
	}

	return false
}

func (e *emitter) isDirectMethodCall(sel *ast.SelectorExpr) bool {
	_, _, kind, ok := e.selectorMethod(sel)
	return ok && kind == gotypes.MethodVal
}
