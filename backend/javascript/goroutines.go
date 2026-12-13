package javascript

import (
	"go/ast"
	gotypesstd "go/types"
)

func (e *emitter) emitGoStmt(stmt *ast.GoStmt) error {
	if name, ok := e.builtinName(stmt.Call); ok && (name == "go2jsBuiltinPrintln" || name == "go2jsBuiltinPrint") {
		wrapped, err := e.wrapBuiltinPrintOperands(stmt.Call)

		defer func() {
			for _, arg := range wrapped {
				delete(e.exprOverride, arg)
			}
		}()

		if err != nil {
			return err
		}
	}

	e.needsRuntime = true

	// what the call is given is read when the go statement is met, not when
	// the goroutine gets to run, since the variables it came from move on.
	if e.goCallTakesValues(stmt.Call) {
		return e.emitDeferredCall(stmt.Call, "go2jsGo(function* () { ")
	}

	e.writeIndent()
	e.write("go2jsGo(function* () { ")

	e.enterBody()
	err := e.emitExpr(stmt.Call)
	e.leaveBody()

	if err != nil {
		return err
	}

	e.write(" })")
	e.write(";")
	e.newline()

	return nil
}

// goCallTakesValues says whether a go statement has anything to read before
// the goroutine starts: an argument, or the receiver of a method.
func (e *emitter) goCallTakesValues(call *ast.CallExpr) bool {
	if len(call.Args) > 0 {
		return true
	}

	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if _, _, kind, ok := e.selectorMethod(selector); ok && kind == gotypesstd.MethodVal {
			return true
		}
	}

	return false
}
