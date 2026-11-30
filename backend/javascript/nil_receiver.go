package javascript

import (
	"go/ast"
	gotypes "go/types"
	"strconv"
)

// emitNilSafeMethodCall routes a pointer receiver call through the runtime so a
// nil receiver reaches the method body instead of raising a JavaScript
// TypeError. Go explicitly allows a nil receiver for pointer receiver methods,
// which is the basis of idioms such as linked lists and sentinel errors.
// emitNilSafeMethodValue keeps a pointer receiver method value callable when
// the pointer it was taken from is nil. Go binds the method to the nil pointer
// and lets the method body decide what nil means, so the binding must not look
// through the pointer before the call is made.
func (e *emitter) emitNilSafeMethodValue(sel *ast.SelectorExpr) (bool, error) {
	if e.analysis == nil || sel == nil {
		return false, nil
	}

	exprType := e.analysis.TypeOf(sel.X)
	if exprType == nil {
		return false, nil
	}

	if _, ok := gotypes.Unalias(exprType).(*gotypes.Pointer); !ok {
		return false, nil
	}

	_, signature, kind, ok := e.selectorMethod(sel)
	if !ok || kind != gotypes.MethodVal || signature == nil || signature.Recv() == nil {
		return false, nil
	}

	pointer, ok := gotypes.Unalias(signature.Recv().Type()).(*gotypes.Pointer)
	if !ok {
		return false, nil
	}

	named, ok := gotypes.Unalias(pointer.Elem()).(*gotypes.Named)
	if !ok {
		return false, nil
	}

	if _, ok := named.Underlying().(*gotypes.Struct); !ok {
		return false, nil
	}

	if obj := named.Obj(); !e.isLocalStructType(obj) {
		return false, nil
	}

	e.needsRuntime = true
	e.write("go2jsMethodValueOn(")

	if err := e.emitExpr(sel.X); err != nil {
		return true, err
	}

	e.write(", ")
	e.write(e.typeReference(named))
	e.write(", ")
	e.write(strconv.Quote(sel.Sel.Name))
	e.write(", ")
	e.write(strconv.FormatBool(e.methodValueCopiesReceiver(signature)))
	e.write(")")

	return true, nil
}

func (e *emitter) emitNilSafeMethodCall(call *ast.CallExpr, sel *ast.SelectorExpr) (bool, error) {
	if e.analysis == nil || sel == nil {
		return false, nil
	}

	// Only a receiver that is already a pointer can be nil. A value receiver is
	// addressable but never nil, so it keeps the ordinary call.
	exprType := e.analysis.TypeOf(sel.X)
	if exprType == nil {
		return false, nil
	}

	if _, ok := gotypes.Unalias(exprType).(*gotypes.Pointer); !ok {
		return false, nil
	}

	_, signature, _, ok := e.selectorMethod(sel)
	if !ok || signature == nil || signature.Recv() == nil {
		return false, nil
	}

	// Only pointer receiver methods may run with a nil receiver.
	pointer, ok := gotypes.Unalias(signature.Recv().Type()).(*gotypes.Pointer)
	if !ok {
		return false, nil
	}

	// A nil receiver only carries a prototype for class backed named types.
	named, ok := gotypes.Unalias(pointer.Elem()).(*gotypes.Named)
	if !ok {
		return false, nil
	}

	if _, ok := named.Underlying().(*gotypes.Struct); !ok {
		return false, nil
	}

	// Structs declared by the compiled program become classes. Types backed by
	// the runtime shim, such as strings.Builder or flag.Value, have no class to
	// reach through, so they keep the ordinary call.
	if obj := named.Obj(); !e.isLocalStructType(obj) {
		return false, nil
	}

	name := sel.Sel.Name
	waits := true

	if method, _, _, ok := e.selectorMethod(sel); ok && singleDirect(e.selectionOf(sel)) && e.plainFunction(method) {
		name += "$"
		waits = false
	}

	e.needsRuntime = true

	if waits {
		e.write("(yield* go2jsMethodOnYield(")
	} else {
		e.write("go2jsMethodOn(")
	}

	if err := e.emitExpr(sel.X); err != nil {
		return true, err
	}

	e.write(", ")
	e.write(e.typeReference(named))
	e.write(", ")
	e.write(strconv.Quote(name))
	e.write(", [")

	for i, arg := range call.Args {
		if i > 0 {
			e.write(", ")
		}

		if err := e.emitCallArgument(call, i, arg); err != nil {
			return true, err
		}
	}

	e.write("])")

	if waits {
		e.write(")")
	}

	return true, nil
}
