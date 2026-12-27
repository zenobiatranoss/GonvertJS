package javascript

import (
	"fmt"
	"go/ast"
	gotypes "go/types"
	"strconv"
	"strings"
)

func (e *emitter) isInterfaceExpr(expr ast.Expr) bool {
	if e.analysis == nil || expr == nil {
		return false
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Type == nil {
		return false
	}

	return isInterfaceGoType(info.Type)
}

func isInterfaceGoType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	switch value := t.(type) {
	case *gotypes.Interface:
		return true
	case *gotypes.Named:
		_, ok := value.Underlying().(*gotypes.Interface)
		return ok
	default:
		return false
	}
}

// An alias such as any keeps its own name in the type, so it has to be looked
// through before the type behind it can be recognised.
func isInterfaceLikeType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	return isInterfaceGoType(gotypes.Unalias(t))
}

func interfaceTypeName(t gotypes.Type) string {
	if t == nil {
		return ""
	}

	switch value := t.(type) {
	case *gotypes.Named:
		return value.Obj().Name()
	case *gotypes.Interface:
		return "interface{}"
	default:
		return ""
	}
}

func concreteTypeName(t gotypes.Type) string {
	if t == nil {
		return ""
	}

	switch value := t.(type) {
	case *gotypes.Named:
		return value.Obj().Name()
	case *gotypes.Pointer:
		return "*" + concreteTypeName(value.Elem())
	case *gotypes.Signature, *gotypes.Struct:
		// These are spelled with the names of their parameters and fields,
		// which a type switch and an assertion do not ask about, so they are
		// given the spelling every other place that names the type uses.
		return goTypeName(t)
	default:
		return t.String()
	}
}

func (e *emitter) emitInterfaceValue(expr ast.Expr, target gotypes.Type) error {
	if expr == nil {
		e.write("null")
		return nil
	}

	if ident, ok := expr.(*ast.Ident); ok && ident.Name == "nil" {
		e.write("null")
		return nil
	}

	// A call that yields more than one result is spread into the arguments of
	// the call it sits in, so its tuple must not be boxed as a single value.
	if e.isMultiValueCall(expr) {
		return e.emitExpr(expr)
	}

	// A byte order is a value with methods of its own. Calling the helper here
	// keeps that value, instead of copying the function that builds it as if it
	// were an ordinary fieldless struct.
	if helper, typeName, displayName, ok := e.binaryOrderValueExpression(expr); ok {
		e.needsRuntime = true

		if isInterfaceLikeType(target) {
			e.write("go2jsInterface(")
			e.write(helper)
			e.write(", ")
			e.write(strconv.Quote(typeName))
			e.write(", ")
			e.write(strconv.Quote(displayName))
			e.write(")")
		} else {
			e.write(helper)
		}

		return nil
	}

	// A value going into a float32 place is rounded down to the digits a
	// float32 keeps. Rounding a number that is already float32 is the same
	// number, so every value crossing a float32 store is rounded here without
	// a source having to be told apart from the shape it was written as. A
	// literal constant names itself float32 as much as an arithmetic result
	// does, but only one of them has been rounded.
	if target != nil && isFloat32Type(target) {
		e.needsRuntime = true
		e.write("go2jsFloat32(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(")")

		return nil
	}

	// An interface carries the type of what it holds, so a nil slice or a nil
	// map is given a name of its own on the way in and prints as the empty
	// literal rather than as <nil>. A type that is already boxed below keeps its
	// own name, and only an alias such as any is left to answer for itself.
	if isInterfaceLikeType(target) && (!isInterfaceGoType(target) || isEmptyInterfaceType(target)) && e.analysis != nil {
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil && isSliceOrMapType(info.Type) {
			if name, ok := e.goTypeNameOfExpr(expr); ok {
				if shape := goTypeUnderlyingShape(info.Type); shape != "" {
					e.needsRuntime = true
					e.write("go2jsNilInterface(")

					if err := e.emitExpr(expr); err != nil {
						return err
					}

					e.write(", ")
					e.write(e.runtimeTypeNameExpression(info.Type, name))
					e.write(", ")
					e.write(strconv.Quote(shape))
					e.write(`, true)`)

					return nil
				}
			}
		}
	}

	// A pointer that is nil still has a type once an interface holds it, so the
	// interface is not empty even though the pointer is. JavaScript has one
	// value for both, so the two are told apart here and a pointer with nothing
	// behind it is given a box of its own.
	if isInterfaceLikeType(target) && !isInterfaceGoType(target) && e.analysis != nil {
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
			if _, isPointer := info.Type.Underlying().(*gotypes.Pointer); isPointer {
				if name, ok := e.goTypeNameOfExpr(expr); ok {
					e.needsRuntime = true
					e.write("go2jsTypedNilGuard(")

					if err := e.emitExpr(expr); err != nil {
						return err
					}

					e.write(", ")
					e.write(strconv.Quote(name))
					e.write(")")

					return nil
				}
			}
		}
	}

	if target != nil && isArrayType(target) && e.analysis != nil {
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil && isArrayType(info.Type) {
			e.needsRuntime = true
			e.write("go2jsArrayCopy(")
			if err := e.emitExpr(expr); err != nil {
				return err
			}
			e.write(")")
			return nil
		}
	}

	if target != nil && e.analysis != nil {
		if _, isStruct := target.Underlying().(*gotypes.Struct); isStruct {
			if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
				if _, sourceIsStruct := info.Type.Underlying().(*gotypes.Struct); sourceIsStruct {
					if _, isComposite := expr.(*ast.CompositeLit); !isComposite {
						e.needsRuntime = true
						e.write("go2jsStructCopy(")
						if err := e.emitExpr(expr); err != nil {
							return err
						}
						e.write(")")
						return nil
					}
				}
			}
		}
	}

	// A pointer that is written as a conversion of the nil identifier goes into
	// an interface as a pointer to nothing rather than as nothing, because an
	// interface holding a nil pointer is not itself nil and only the type tells
	// the two apart.
	if isInterfaceLikeType(target) && e.analysis != nil {
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil && isTypedNilPointer(expr, info.Type) {
			name := goTypeName(info.Type)
			e.needsRuntime = true
			e.write("go2jsInterface(go2jsNew(null, " + strconv.Quote(name) + "), " + strconv.Quote(name) + ", " + strconv.Quote(name) + ")")
			return nil
		}
	}

	// An interface holding a struct or an array holds a copy of it, so a later
	// change to the variable it came from is not seen through the interface.
	if isInterfaceLikeType(target) && !isInterfaceGoType(target) && e.analysis != nil && mayAliasStructValue(expr) {
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil && gotypes.Comparable(info.Type) {
			copyName := ""

			switch info.Type.Underlying().(type) {
			case *gotypes.Struct:
				copyName = "go2jsStructCopy("
			case *gotypes.Array:
				copyName = "go2jsArrayCopy("
			}

			if copyName != "" {
				e.needsRuntime = true
				e.write(copyName)

				if err := e.emitExpr(expr); err != nil {
					return err
				}

				e.write(")")

				return nil
			}
		}
	}

	// a value whose type is a type parameter is boxed under the type its call
	// gave the parameter, not under the name T.
	if target != nil && e.analysis != nil {
		if _, targetParam := target.(*gotypes.TypeParam); !targetParam && isInterfaceLikeType(target) && !e.isInterfaceExpr(expr) {
			if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
				if param, ok := info.Type.(*gotypes.TypeParam); ok {
					if descriptor, found := e.currentGenericTypeDescriptor(param); found {
						e.needsRuntime = true
						e.write("go2jsBoxTyped(")

						if err := e.emitExpr(expr); err != nil {
							return err
						}

						e.write(", " + descriptor + ")")

						return nil
					}
				}
			}
		}
	}

	if isInterfaceGoType(target) {
		if e.isInterfaceExpr(expr) {
			return e.emitExpr(expr)
		}

		e.needsRuntime = true
		e.write("go2jsInterface(")

		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
			if _, isStruct := info.Type.Underlying().(*gotypes.Struct); isStruct {
				if _, isComposite := expr.(*ast.CompositeLit); !isComposite {
					e.write("go2jsStructCopy(")
					if err := e.emitExpr(expr); err != nil {
						return err
					}
					e.write(")")
					goto interfaceName
				}
			}
		}

		if err := e.emitExpr(expr); err != nil {
			return err
		}

	interfaceName:
		name := ""
		display := ""

		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
			name = concreteTypeName(info.Type)
			display = goTypeName(info.Type)
		}

		uncomparable := false

		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil {
			if _, isStruct := info.Type.Underlying().(*gotypes.Struct); isStruct && !gotypes.Comparable(info.Type) {
				uncomparable = true
				name = display
			}
		}

		e.write(", " + strconv.Quote(name) + ", " + strconv.Quote(display))

		if uncomparable {
			e.write(", true")
		}

		e.write(")")
		return nil
	}

	if isInterfaceTarget(target) && e.analysis != nil {
		// A float64 that is written as a conversion is pressed into a box of
		// its own, because a number that starts out as a whole number would
		// otherwise be no different from one that was asked for as a float64,
		// and an interface is meant to keep the two apart.
		if call, ok := expr.(*ast.CallExpr); ok && e.isExplicitFloat64Conversion(call) {
			e.needsRuntime = true
			e.write("go2jsInterface(")

			if err := e.emitExpr(expr); err != nil {
				return err
			}

			e.write(`, "float64", "float64")`)
			return nil
		}

		if name, ok := interfaceDynamicTypeName(e.analysis.Types[expr].Type); ok {
			e.needsRuntime = true
			e.write("go2jsInterface(")

			if err := e.emitExpr(expr); err != nil {
				return err
			}

			e.write(", " + strconv.Quote(name) + ", " + strconv.Quote(goTypeName(e.analysis.Types[expr].Type)))

			// A defined basic type keeps its underlying kind in the box so fmt
			// can tell which verbs the value takes while still naming the type
			// the program wrote down in any bad verb diagnostic.
			if kind := goTypeUnderlyingKind(e.analysis.Types[expr].Type); kind != "" {
				e.write(", " + strconv.Quote(kind))
			}

			e.write(")")
			return nil
		}

		// A value that holds something uncomparable cannot compare itself or
		// hash itself, so it is given a box that says so, and the equal and the
		// map key stop to ask it. A declared type that holds one keeps its own
		// name in front so an assertion still knows it, and the box says all the
		// same that it cannot be weighed.
		if info, ok := e.analysis.Types[expr]; ok && info.Type != nil && !gotypes.Comparable(info.Type) {
			e.needsRuntime = true
			e.write("go2jsInterface(")

			if err := e.emitStructFieldValue(expr, info.Type); err != nil {
				return err
			}

			name := goTypeName(info.Type)
			e.write(", " + strconv.Quote(name) + ", " + strconv.Quote(name) + ", true)")
			return nil
		}

	}

	return e.emitExpr(expr)
}

// isInterfaceTarget reports whether t is an interface type, including the
// predeclared any alias that go/types represents as *types.Alias.
func isInterfaceTarget(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	if alias, ok := t.(*gotypes.Alias); ok {
		t = gotypes.Unalias(alias)
	}

	return isInterfaceGoType(t)
}

// isTypedNilPointer reports whether an expression writes a nil pointer, which is
// a conversion of the nil identifier to a pointer type. The nil on its own is not
// one, because it fills whatever type it is given.
func isTypedNilPointer(expr ast.Expr, t gotypes.Type) bool {
	if _, ok := t.Underlying().(*gotypes.Pointer); !ok {
		return false
	}

	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}

	ident, ok := call.Args[0].(*ast.Ident)

	return ok && ident.Name == "nil"
}

// isExplicitFloat64Conversion reports whether an expression is a conversion of
// a value to the float64 type, written out as one. A float64 that falls out of
// arithmetic already reads back as a number, but a conversion has to be set
// apart from the whole numbers it may happen to equal, because an interface
// keeps track of the type it holds.
func (e *emitter) isExplicitFloat64Conversion(call *ast.CallExpr) bool {
	if !e.isTypeConversion(call) || len(call.Args) != 1 {
		return false
	}

	ident, ok := call.Fun.(*ast.Ident)
	if !ok || ident.Name != "float64" {
		return false
	}

	info, ok := e.analysis.Types[call]

	return ok && info.Type != nil && isFloat64Type(info.Type)
}

// interfaceDynamicTypeName reports the name a value of type t has to be known by
// once it sits in an interface. A value keeps its identity there, because an
// interface holds a value together with the type it has rather than the type it
// was declared with.
//
// JavaScript has types of its own for the four that everyday code is written in,
// and a value of one of them already reads back as itself. Every other type has
// to be told apart by its name, so it is boxed on the way in. A defined type
// whose underlying type is a basic one counts as one of its own, because
// JavaScript cannot see that it is anything but the basic type underneath.
func interfaceDynamicTypeName(t gotypes.Type) (string, bool) {
	if t == nil {
		return "", false
	}

	t = gotypes.Unalias(t)

	if named, ok := t.(*gotypes.Named); ok {
		name, ok := namedBasicTypeName(named)
		return name, ok
	}

	basic, ok := t.(*gotypes.Basic)
	if !ok {
		return "", false
	}

	// A float64 is not among the types JavaScript has one of, because a whole
	// number and a float64 that equals it are the same JavaScript number. It is
	// given a name of its own so an interface can tell `3 + 0.0` from `3`.
	switch basic.Kind() {
	case gotypes.Bool, gotypes.String, gotypes.Int, gotypes.UnsafePointer:
		return "", false
	}

	name := basic.Name()
	if name == "byte" {
		name = "uint8"
	}

	return name, name != ""
}

// namedBasicTypeName reports the name of a defined (non-alias) type whose
// underlying type is a basic type. JavaScript erases that identity, so such
// values must be boxed before they are stored in an interface to keep type
// assertions and type switches faithful to Go.
func namedBasicTypeName(t gotypes.Type) (string, bool) {
	if t == nil {
		return "", false
	}

	named, ok := t.(*gotypes.Named)
	if !ok {
		return "", false
	}

	if _, ok := named.Underlying().(*gotypes.Basic); !ok {
		return "", false
	}

	object := named.Obj()
	if object == nil || object.Pkg() == nil {
		return "", false
	}

	return object.Name(), true
}

func (e *emitter) emitReturnExpr(expr ast.Expr, index int) error {
	if e.currentSignature != nil && index < e.currentSignature.Results().Len() {
		return e.emitInterfaceValue(expr, e.currentSignature.Results().At(index).Type())
	}

	return e.emitExpr(expr)
}

func (e *emitter) callSignature(call *ast.CallExpr) *gotypes.Signature {
	if e.analysis == nil || call == nil {
		return nil
	}

	var object gotypes.Object

	switch fn := call.Fun.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		// f[T](args) with the type arguments written out
		if signature, ok := e.analysis.TypeOf(fn).(*gotypes.Signature); ok {
			return signature
		}
	case *ast.FuncLit:
		if signature, ok := e.analysis.TypeOf(fn).(*gotypes.Signature); ok {
			return signature
		}
	case *ast.Ident:
		object = e.analysis.Uses[fn]
		if object == nil {
			object = e.analysis.Defs[fn]
		}
	case *ast.SelectorExpr:
		if selection := e.analysis.Selections[fn]; selection != nil {
			// T.m, asked of a type, is a function whose first parameter is the
			// receiver, so its arguments line up with that signature.
			if selection.Kind() == gotypes.MethodExpr {
				if signature, ok := e.analysis.TypeOf(fn).(*gotypes.Signature); ok {
					return signature
				}
			}

			object = selection.Obj()
		}

		if object == nil {
			object = e.analysis.Uses[fn.Sel]
		}
	}

	if function, ok := object.(*gotypes.Func); ok {
		signature, _ := function.Type().(*gotypes.Signature)
		return signature
	}

	if variable, ok := object.(*gotypes.Var); ok {
		signature, _ := variable.Type().Underlying().(*gotypes.Signature)
		return signature
	}

	// What is called may be no name at all but the result of another call, as
	// in mk()(), or an element of a slice; the type of the callee says what it
	// takes and gives all the same.
	if object == nil {
		if calleeType := e.analysis.TypeOf(call.Fun); calleeType != nil {
			if signature, ok := calleeType.Underlying().(*gotypes.Signature); ok {
				return signature
			}
		}
	}

	return nil
}

// isMultiValueCall reports whether expr is a call that yields more than one result.
func (e *emitter) isMultiValueCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}

	// A function written where it is called has no object in the analysis to
	// look its signature up under, but its own result list says how many values
	// it answers with.
	if literal, ok := unparen(call.Fun).(*ast.FuncLit); ok {
		return funcTypeResultCount(literal.Type) > 1
	}

	signature := e.callSignature(call)
	if signature == nil {
		// A callee that is not a name (an element of a map, a call's result, a
		// function held in a field) is known by the type of the call itself.
		if e.analysis != nil {
			if tuple, ok := e.analysis.TypeOf(call).(*gotypes.Tuple); ok {
				return tuple.Len() > 1
			}
		}

		return false
	}

	return signature.Results().Len() > 1
}

// isVariadicCall reports whether the callee accepts a variadic parameter list.
func (e *emitter) isVariadicCall(call *ast.CallExpr) bool {
	signature := e.callSignature(call)
	if signature == nil {
		return false
	}

	return signature.Variadic()
}

// hasStringMethod reports whether a value of this named type prints through a
// String method of its own. The method is looked up in the whole program rather
// than in the file being written, because a type named by an import brings its
// method along with it.
func (e *emitter) hasStringMethod(t gotypes.Type) bool {
	named, ok := t.(*gotypes.Named)
	if !ok {
		return false
	}

	if !isScalarNamedType(named) {
		return false
	}

	method, ok := lookupNamedMethod(named, "String")
	if !ok {
		return false
	}

	if !e.emitsNamedMethod(method) {
		return false
	}

	signature, ok := method.Type().(*gotypes.Signature)
	if !ok || signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return false
	}

	basic, ok := signature.Results().At(0).Type().(*gotypes.Basic)
	if !ok {
		return false
	}

	return basic.Kind() == gotypes.String
}

// namedMethodRegisteredName is the name a method of a named type registers
// itself under, which carries the bare name of the type rather than a qualified
// one so that a call from another package can find it.
func namedMethodRegisteredName(named *gotypes.Named) string {
	if named == nil || named.Obj() == nil {
		return ""
	}

	return typeJavaScriptName(named.Obj().Name())
}

// emitsNamedMethod reports whether a method of a named type is part of the
// program being written. A method the file being written declares is, and so is
// a method of a type that arrived with an import, because the package that
// declares it is compiled alongside.
func (e *emitter) emitsNamedMethod(fn *gotypes.Func) bool {
	if fn == nil {
		return false
	}

	if e.declaresInSource(fn) {
		return true
	}

	if fn.Pkg() == nil {
		return false
	}

	if fn.Pkg().Path() == e.selfPackagePath {
		return true
	}

	// A file compiled on its own names no package of its own, and the one being
	// written is the one the analysis checked.
	if e.selfPackagePath == "" && e.analysis != nil && fn.Pkg() == e.analysis.Package {
		return true
	}

	_, imported := e.qualifiers[fn.Pkg().Path()]

	return imported
}

func (e *emitter) emitStringerValue(expr ast.Expr) (bool, error) {
	if e.analysis == nil {
		return false, nil
	}

	info, ok := e.analysis.Types[expr]
	if !ok || info.Type == nil {
		return false, nil
	}

	typeName, ok := info.Type.(*gotypes.Named)
	if !ok || !e.hasStringMethod(typeName) {
		return false, nil
	}

	return true, e.emitNamedMethodCall(expr, typeName, "String")
}

// emitNamedMethodCall writes a call to a method of a named type. A method the
// file being written declares is called by name. A method that came in with an
// import lives in the module of the package that declares it, so it is reached
// through the table it registered itself in, which the whole program shares.
func (e *emitter) emitNamedMethodCall(expr ast.Expr, named *gotypes.Named, name string) error {
	local, ok := lookupNamedMethod(named, name)

	if ok && e.declaresInSource(local) {
		// The method was written as a generator, so the call hands the turn to
		// it, in parentheses so that it can stand wherever a value is expected.
		e.write("(yield* ")

		// The methods of a named slice, map or array are written under a name of
		// their own, apart from the ones of a named number or string.
		if e.isNamedAggregateType(named.Obj().Name()) {
			e.write(e.qualifiedFunction(local.Pkg(), namedAggregateMethodName(namedMethodRegisteredName(named), name)))
		} else {
			e.write(e.qualifiedFunction(local.Pkg(), scalarNamedMethodName(namedMethodRegisteredName(named), name)))
		}

		e.write("(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		if !e.isNamedAggregateType(named.Obj().Name()) {
			e.write(e.genericNamedArgList(named))
		}

		e.write("))")

		return nil
	}

	// A method that came in with an import lives in the module of the package
	// that declares it, so it is reached through the table it registered itself
	// in, which the whole program shares.
	e.needsRuntime = true
	e.write("go2jsNamedMethodCall(")

	if err := e.emitExpr(expr); err != nil {
		return err
	}

	e.write(", ")
	e.write(strconv.Quote(namedMethodRegisteredName(named)))
	e.write(", ")
	e.write(strconv.Quote(name))
	e.write(")")

	return nil
}

func (e *emitter) emitCallArgument(call *ast.CallExpr, index int, expr ast.Expr) error {
	ellipsis := call != nil && call.Ellipsis.IsValid() && index == len(call.Args)-1

	if ellipsis {
		e.needsRuntime = true
		e.write("...go2jsSliceArgs(")

		defer func() {
			e.write(")")
		}()
	}

	signature := e.callSignature(call)
	if signature == nil {
		return e.emitExpr(expr)
	}

	params := signature.Params()
	if params.Len() == 0 {
		return e.emitExpr(expr)
	}

	paramIndex := index
	if signature.Variadic() && index >= params.Len()-1 {
		paramIndex = params.Len() - 1
	}

	if paramIndex >= params.Len() {
		return e.emitExpr(expr)
	}

	target := params.At(paramIndex).Type()

	if signature.Variadic() && index >= params.Len()-1 && !ellipsis {
		if slice, ok := target.(*gotypes.Slice); ok {
			target = slice.Elem()
		}
	}

	return e.emitInterfaceValue(expr, target)
}

func (e *emitter) isInterfaceMethod(sel *ast.SelectorExpr) bool {
	if e.analysis == nil || sel == nil {
		return false
	}

	selection := e.analysis.Selections[sel]
	if selection == nil {
		return false
	}

	// I.m, asked of a type, is a function of its own that takes the receiver
	// first, and not a call of the method on something that holds a value.
	if selection.Kind() == gotypes.MethodExpr {
		return false
	}

	object := selection.Obj()
	function, ok := object.(*gotypes.Func)
	if !ok {
		return false
	}

	signature, ok := function.Type().(*gotypes.Signature)
	if !ok || signature.Recv() == nil {
		return false
	}

	return isInterfaceGoType(signature.Recv().Type())
}

func (e *emitter) emitInterfaceCall(call *ast.CallExpr, sel *ast.SelectorExpr) error {
	e.needsRuntime = true
	e.write("(yield* go2jsInterfaceCall(")

	// a value whose type is a type parameter can be a bare number or string,
	// so it is boxed under its real type before the method is looked up.
	if param, ok := e.analyzedType(sel.X).(*gotypes.TypeParam); ok {
		if descriptor, found := e.currentGenericTypeDescriptor(param); found {
			e.write("go2jsBoxTyped(")
			if err := e.emitExpr(sel.X); err != nil {
				return err
			}
			e.write(", " + descriptor + ")")
			goto boxed
		}
	}

	if err := e.emitExpr(sel.X); err != nil {
		return err
	}

boxed:

	e.write(`, "`)
	e.write(sel.Sel.Name)
	e.write(`"`)

	var signature *gotypes.Signature
	if selection := e.analysis.Selections[sel]; selection != nil {
		if method, ok := selection.Obj().(*gotypes.Func); ok {
			signature, _ = method.Type().(*gotypes.Signature)
		}
	}

	if signature == nil {
		signature = e.callSignature(call)
	}

	for i, arg := range call.Args {
		e.write(", ")

		ellipsis := call.Ellipsis.IsValid() && i == len(call.Args)-1
		if ellipsis {
			e.needsRuntime = true
			e.write("...go2jsSliceArgs(")
		}

		if signature != nil && signature.Params().Len() > 0 {
			params := signature.Params()
			targetIndex := i

			if signature.Variadic() && i >= params.Len()-1 {
				targetIndex = params.Len() - 1
			}

			if targetIndex < params.Len() {
				target := params.At(targetIndex).Type()

				if signature.Variadic() && i >= params.Len()-1 && !ellipsis {
					if slice, ok := target.(*gotypes.Slice); ok {
						target = slice.Elem()
					}
				}

				if err := e.emitInterfaceValue(arg, target); err != nil {
					return err
				}

				if ellipsis {
					e.write(")")
				}

				continue
			}
		}

		if err := e.emitExpr(arg); err != nil {
			return err
		}

		if ellipsis {
			e.write(")")
		}
	}

	e.write("))")
	return nil
}

func (e *emitter) typeAssertName(expr ast.Expr) string {
	// a generic instance is boxed under the name of its type without the
	// arguments, so it is asked for the same way.
	if name, ok := genericInstanceAssertName(e.analyzedType(expr)); ok {
		// the arguments are part of what is asked for: Box[int] is not Box[string]
		return name + instanceSuffix(e.analyzedType(expr))
	}

	// A function type is the same type whatever its parameters are called, so
	// it is asked for the way a value of it is named, without them.
	if signature, ok := e.analyzedType(expr).(*gotypes.Signature); ok {
		return goFuncTypeName(signature)
	}

	if name := goTypeNameFromExpr(expr); name != "" {
		return e.resolvedTypeNameFromExpr(expr, name)
	}

	return normalizeGoTypeName(e.analyzedType(expr))
}

func normalizeGoTypeName(t gotypes.Type) string {
	if t == nil {
		return ""
	}

	return strings.ReplaceAll(t.String(), "any", "interface {}")
}

// emitAssertOKArguments writes the value, target name, required methods, and
// target zero value that go2jsAssertOK needs to answer a comma-ok assertion.
// Go gives the failed form of such an assertion the zero of the named type,
// not a nil value of the interface it came from.
func (e *emitter) emitAssertOKArguments(assert *ast.TypeAssertExpr) error {
	if assert == nil || assert.Type == nil {
		return fmt.Errorf("unsupported type assertion")
	}

	if err := e.emitExpr(assert.X); err != nil {
		return err
	}

	e.write(", ")
	e.writeAssertTarget(assert.Type)
	e.write(", ")
	if param, ok := e.analyzedType(assert.Type).(*gotypes.TypeParam); ok {
		e.write(e.genericZeroExpression(param))
	} else {
		e.write(e.zeroValue(e.analyzedType(assert.Type)))
	}

	return nil
}

func (e *emitter) emitTypeAssert(x *ast.TypeAssertExpr) error {
	if x == nil || x.Type == nil {
		return fmt.Errorf("unsupported type assertion")
	}

	e.needsRuntime = true
	e.write("go2jsAssert(")

	if err := e.emitExpr(x.X); err != nil {
		return err
	}

	e.write(", ")
	name, methods := e.assertTargetParts(x.Type)
	e.write(name)
	e.write(`, "`)
	e.write(normalizeGoTypeName(e.analyzedType(x.X)))
	e.write(`", `)
	e.write(methods)
	e.write(")")

	return nil
}

// goTypeNameFromExpr writes a type out as Go names it, which is what a type
// assertion is checked against. A type living in a package carries the name of
// that package in front of it, and a type written with its arguments carries
// those too, since both are asked about by the name they were written with.
func goTypeNameFromExpr(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		if qualifier := exprString(value.X); qualifier != "" {
			return qualifier + "." + value.Sel.Name
		}

		return ""
	case *ast.StarExpr:
		if name := goTypeNameFromExpr(value.X); name != "" {
			return "*" + name
		}

		return ""
	case *ast.IndexExpr:
		if name := goTypeNameFromExpr(value.X); name != "" {
			return name + "[" + exprString(value.Index) + "]"
		}

		return ""
	case *ast.IndexListExpr:
		if name := goTypeNameFromExpr(value.X); name != "" {
			arguments := make([]string, 0, len(value.Indices))

			for _, index := range value.Indices {
				arguments = append(arguments, exprString(index))
			}

			return name + "[" + strings.Join(arguments, ",") + "]"
		}

		return ""
	default:
		return ""
	}
}

func exprString(expr ast.Expr) string {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name
	case *ast.SelectorExpr:
		if qualifier := exprString(value.X); qualifier != "" {
			return qualifier + "." + value.Sel.Name
		}

		return ""
	case *ast.StarExpr:
		if name := exprString(value.X); name != "" {
			return "*" + name
		}

		return ""
	case *ast.IndexExpr:
		if name := exprString(value.X); name != "" {
			return name + "[" + exprString(value.Index) + "]"
		}

		return ""
	default:
		return ""
	}
}

func (e *emitter) emitFmtPrintArguments(call *ast.CallExpr) error {
	e.write("(")

	for i, arg := range call.Args {
		if i > 0 {
			e.write(", ")
		}

		// a trailing ... hands the slice over as the operands it holds
		if call.Ellipsis.IsValid() && i == len(call.Args)-1 {
			e.write("...go2jsToArray(")

			if err := e.emitExpr(arg); err != nil {
				return err
			}

			e.write(")")

			continue
		}

		// Go spreads a multi-value call used as the sole argument of a
		// variadic call, so the values must be forwarded individually.
		spread := len(call.Args) == 1 && e.isVariadicCall(call) && e.isMultiValueCall(arg)

		if spread {
			if names, kinds, ok := e.tupleSpreadNames(arg); ok {
				e.needsRuntime = true
				e.write("...go2jsBoxTuple((")

				if err := e.emitCallArgument(call, i, arg); err != nil {
					return err
				}

				e.write("), [")
				for j, name := range names {
					if j > 0 {
						e.write(", ")
					}
					e.write(javaScriptStringLiteral(name))
				}
				e.write("], [")
				for j, kind := range kinds {
					if j > 0 {
						e.write(", ")
					}
					e.write(javaScriptStringLiteral(kind))
				}
				e.write("])")
				continue
			}

			e.write("...(")
		}

		if i == 0 {
			if isFormatStringPlaceholder(call) {
				if err := e.emitExpr(arg); err != nil {
					return err
				}

				if spread {
					e.write(")")
				}

				continue
			}
		}

		if emitted, err := e.emitStringerValue(arg); emitted || err != nil {
			if err != nil {
				return err
			}

			if spread {
				e.write(")")
			}

			continue
		}

		if spread || e.isMultiValueCall(arg) {
			// A spread call forwards raw values, so the runtime keeps inferring
			// their types.
			if err := e.emitCallArgument(call, i, arg); err != nil {
				return err
			}
		} else if err := e.emitTypedValue(arg); err != nil {
			return err
		}

		if spread {
			e.write(")")
		}
	}

	e.write(")")

	return nil
}

func isFormatStringPlaceholder(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return selector.Sel.Name == "Sprintf" || selector.Sel.Name == "Printf" || selector.Sel.Name == "Errorf"
}

func (e *emitter) declaresInSource(fn *gotypes.Func) bool {
	if fn == nil {
		return false
	}

	declared := func(object gotypes.Object) bool {
		other, ok := object.(*gotypes.Func)
		if !ok {
			return false
		}

		if other == fn {
			return true
		}

		// An instantiated generic method is a different object from the method
		// its declaration wrote, but it keeps that declaration's position.
		return other.Name() == fn.Name() && other.Pos().IsValid() && other.Pos() == fn.Pos()
	}

	if e.analysis != nil {
		for _, object := range e.analysis.Defs {
			if declared(object) {
				return true
			}
		}
	}

	if e.semantic != nil {
		for _, object := range e.semantic.Defs() {
			if declared(object) {
				return true
			}
		}
	}

	return methodOfCompiledPackage(fn)
}

// isEmptyInterfaceType reports whether a type is the interface with no methods,
// written as interface{} or as any, which holds a value of any type and so has
// to be told the type of what goes into it.
func isEmptyInterfaceType(t gotypes.Type) bool {
	if t == nil {
		return false
	}

	iface, ok := gotypes.Unalias(t).Underlying().(*gotypes.Interface)

	return ok && iface.NumMethods() == 0 && iface.NumEmbeddeds() == 0
}

// assertTargetParts gives the name an assertion is checked against and the
// methods it needs, as code. a type parameter has no name until the call that
// instantiated it, so its name is read off the type argument that call passed.
func (e *emitter) assertTargetParts(expr ast.Expr) (string, string) {
	if param, ok := e.analyzedType(expr).(*gotypes.TypeParam); ok {
		if descriptor, found := e.currentGenericTypeDescriptor(param); found {
			e.needsRuntime = true
			return "go2jsDescConcrete(" + descriptor + ")", "go2jsDescMethods(" + descriptor + ")"
		}
	}

	before := e.buf.Len()
	e.writeInterfaceMethodSignatures(expr)
	written := e.buf.String()[before:]
	e.buf.Truncate(before)

	if expr != nil {
		if parts, ok := e.runtimeTypeNameParts(e.analyzedType(expr)); ok {
			e.needsRuntime = true
			return parts, written
		}
	}

	return strconv.Quote(e.typeAssertName(expr)), written
}

// writeAssertTarget writes the name and the methods an assertion needs, one
// after the other, the way the comma-ok form takes them.
func (e *emitter) writeAssertTarget(expr ast.Expr) {
	name, methods := e.assertTargetParts(expr)
	e.write(name + ", " + methods)
}

func genericInstanceAssertName(t gotypes.Type) (string, bool) {
	switch value := gotypes.Unalias(t).(type) {
	case *gotypes.Named:
		if value.TypeArgs().Len() > 0 {
			return value.Obj().Name(), true
		}
	case *gotypes.Pointer:
		if name, ok := genericInstanceAssertName(value.Elem()); ok {
			return "*" + name, true
		}
	}
	return "", false
}
