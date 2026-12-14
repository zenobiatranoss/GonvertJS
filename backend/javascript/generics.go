package javascript

import (
	"fmt"
	"go/ast"
	gotypes "go/types"
	"strconv"
	"strings"
)

func genericTypeParams(signature *gotypes.Signature) []*gotypes.TypeParam {
	if signature == nil || signature.TypeParams() == nil {
		return nil
	}

	params := signature.TypeParams()
	result := make([]*gotypes.TypeParam, params.Len())

	for i := 0; i < params.Len(); i++ {
		result[i] = params.At(i)
	}

	return result
}

// genericReceiverTypeParams reads the type parameters a method declares on its
// receiver. A method has no parameters of its own, so these are the ones that
// give its body the meaning of a name such as T.
func genericReceiverTypeParams(signature *gotypes.Signature) []*gotypes.TypeParam {
	if signature == nil || signature.RecvTypeParams() == nil {
		return nil
	}

	params := signature.RecvTypeParams()
	result := make([]*gotypes.TypeParam, params.Len())

	for i := 0; i < params.Len(); i++ {
		result[i] = params.At(i)
	}

	return result
}

func genericTypeParamIndex(signature *gotypes.Signature, target *gotypes.TypeParam) int {
	if signature == nil || target == nil || signature.TypeParams() == nil {
		return -1
	}

	params := signature.TypeParams()

	for i := 0; i < params.Len(); i++ {
		if params.At(i) == target {
			return i
		}
	}

	return -1
}

func genericTypeDescriptorName(index int) string {
	return "__go2js_type" + strconv.Itoa(index)
}

// genericTypeSpecParams reads the type parameters a type declaration names. A
// generic type gives every instance its own set of type arguments, which the
// constructor has to keep for the methods of that instance.
func (e *emitter) genericTypeSpecParams(spec *ast.TypeSpec) []*gotypes.TypeParam {
	if spec == nil || spec.TypeParams == nil {
		return nil
	}

	var params []*gotypes.TypeParam

	for _, field := range spec.TypeParams.List {
		for _, name := range field.Names {
			var object gotypes.Object
			if e.semantic != nil && e.semantic.Valid() {
				object = e.semantic.Object(name)
			} else if e.analysis != nil {
				object = e.analysis.Defs[name]
				if object == nil {
					object = e.analysis.Uses[name]
				}
			}

			if object != nil {
				if param, ok := object.Type().(*gotypes.TypeParam); ok {
					params = append(params, param)
				}
			}
		}
	}

	return params
}

// genericNamedTypeArgsExpression writes the descriptors of a type's type
// arguments in the order the type declared them. They are passed to the class
// constructor of a struct and kept on the value of a named collection.
func (e *emitter) genericNamedTypeArgsExpression(named *gotypes.Named) string {
	if named == nil || named.TypeArgs() == nil || named.TypeArgs().Len() == 0 {
		return ""
	}

	args := named.TypeArgs()
	parts := make([]string, args.Len())

	for i := range parts {
		parts[i] = e.genericDescriptorForType(args.At(i))
	}

	return strings.Join(parts, ", ")
}

// genericReceiverPrologue declares the descriptor names a method's body needs
// from the value it was called on. A method on a generic type shares its
// JavaScript function between all instances, so the instance carries the
// descriptors and the body reads them back at the start.
func (e *emitter) genericReceiverPrologue(source string) []string {
	params := genericReceiverTypeParams(e.currentSignature)
	if len(params) == 0 {
		return nil
	}

	offset := len(genericTypeParams(e.currentSignature))
	lines := make([]string, len(params))

	for i := range params {
		name := genericTypeDescriptorName(offset + i)
		lines[i] = "const " + name + " = go2jsTypeArg(" + source + ", " + strconv.Itoa(i) + ");"
	}

	e.needsRuntime = true
	return lines
}

// genericReceiverPrologueArgs is the scalar counterpart of
// genericReceiverPrologue. A named scalar is an ordinary JavaScript value with
// nowhere to keep descriptors, so the call passes them beside the receiver.
func (e *emitter) genericReceiverPrologueArgs(param string, count int) []string {
	offset := len(genericTypeParams(e.currentSignature))
	lines := make([]string, count)

	for i := range lines {
		name := genericTypeDescriptorName(offset + i)
		lines[i] = "const " + name + " = " + param + "[" + strconv.Itoa(i) + "];"
	}

	return lines
}

// genericReceiverTypeParamCount reads how many type parameters a receiver
// declares, from the method signature when it is known and from the receiver's
// written type when the signature is not at hand.
func genericReceiverTypeParamCount(typeExpr ast.Expr, signature *gotypes.Signature) int {
	if count := len(genericReceiverTypeParams(signature)); count > 0 {
		return count
	}

	switch t := typeExpr.(type) {
	case *ast.IndexExpr:
		return 1
	case *ast.IndexListExpr:
		return len(t.Indices)
	}

	return 0
}

// genericNamedArgList writes the descriptors of a named type as a hidden call
// argument. It is empty for a type with no type arguments.
func (e *emitter) genericNamedArgList(named *gotypes.Named) string {
	if named == nil {
		return ""
	}

	if args := e.genericNamedTypeArgsExpression(named); args != "" {
		return ", [" + args + "]"
	}

	return ""
}

// genericSelectorArgList writes the hidden descriptor argument of a method call
// from the static type of its receiver. A pointer receiver gives the named type
// it points at.
func (e *emitter) genericSelectorArgList(selector *ast.SelectorExpr) string {
	if selector == nil {
		return ""
	}

	t := e.analyzedType(selector.X)
	if t == nil {
		return ""
	}

	if pointer, ok := gotypes.Unalias(t).(*gotypes.Pointer); ok {
		t = pointer.Elem()
	}

	named, ok := gotypes.Unalias(t).(*gotypes.Named)
	if !ok {
		return ""
	}

	return e.genericNamedArgList(named)
}

func isTypeParameter(t gotypes.Type) bool {
	_, ok := t.(*gotypes.TypeParam)
	return ok
}

func typeParameterConstraint(t gotypes.Type) gotypes.Type {
	param, ok := t.(*gotypes.TypeParam)
	if !ok {
		return nil
	}

	return param.Constraint()
}

func (e *emitter) currentGenericTypeDescriptor(t gotypes.Type) (string, bool) {
	param, ok := t.(*gotypes.TypeParam)
	if !ok {
		return "", false
	}

	if e.genericParams == nil {
		return "", false
	}

	name, ok := e.genericParams[param]
	return name, ok
}

func (e *emitter) genericZeroExpression(t gotypes.Type) string {
	if t == nil {
		return "null"
	}

	if param, ok := t.(*gotypes.TypeParam); ok {
		if name, found := e.currentGenericTypeDescriptor(param); found {
			e.needsRuntime = true
			return "go2jsZero(" + name + ")"
		}
	}

	return e.zeroValueAt(t, 0)
}

func (e *emitter) genericCompositeDescriptor(t gotypes.Type, kind string) string {
	e.needsRuntime = true
	zero := e.genericZeroExpression(t)
	name := gotypes.TypeString(t, func(p *gotypes.Package) string {
		if p == nil {
			return ""
		}
		return p.Name()
	})

	return `{"kind":` + strconv.Quote(kind) + `,"name":` + strconv.Quote(name) + `,"concrete":` + strconv.Quote(concreteTypeName(t)) +
		`,"zero":() => (` + zero + `),"convert":(value) => value}`
}

// genericTypeDescriptor writes what a type argument is known by at run time. a
// basic type is its own name, as it always was. every other type carries its
// kind (how a zero value and a conversion are made) together with the names a
// type assertion and a type switch ask about, so x.(T) can tell a myint from
// an int and a *S from an S.
func (e *emitter) genericTypeDescriptor(t gotypes.Type, kind string) string {
	e.needsRuntime = true

	methods := "null"

	if iface, ok := gotypes.Unalias(t).Underlying().(*gotypes.Interface); ok {
		iface.Complete()

		parts := make([]string, 0, iface.NumMethods())

		for i := 0; i < iface.NumMethods(); i++ {
			method := iface.Method(i)

			if signature, ok := method.Type().(*gotypes.Signature); ok {
				parts = append(parts, "["+strconv.Quote(method.Name())+", "+strconv.Quote(goTypeName(signature))+"]")
			}
		}

		methods = "[" + strings.Join(parts, ", ") + "]"
	}

	return "go2jsTypeDesc(" + strconv.Quote(kind) + ", " + strconv.Quote(concreteTypeName(t)) + ", " +
		strconv.Quote(goTypeName(t)) + ", " + methods + ")"
}

func (e *emitter) genericDescriptorForType(t gotypes.Type) string {
	if t == nil {
		return `"unknown"`
	}

	if name, ok := e.currentGenericTypeDescriptor(t); ok {
		return name
	}

	switch x := t.(type) {
	case *gotypes.Named, *gotypes.Alias:
		switch u := x.Underlying().(type) {
		case *gotypes.Array:
			return e.genericCompositeDescriptor(t, "array")
		case *gotypes.Struct:
			return e.genericCompositeDescriptor(t, "struct")
		case *gotypes.Basic:
			if _, isBasic := t.(*gotypes.Basic); !isBasic {
				kind := u.Name()
				if kind == "byte" {
					kind = "uint8"
				} else if kind == "rune" {
					kind = "int32"
				}

				return e.genericTypeDescriptor(t, kind)
			}
		}

		return e.genericTypeDescriptor(t, genericKindOf(x.Underlying()))

	case *gotypes.Basic:
		return strconv.Quote(x.Name())

	case *gotypes.Pointer, *gotypes.Slice, *gotypes.Map, *gotypes.Chan, *gotypes.Signature, *gotypes.Interface:
		return e.genericTypeDescriptor(t, genericKindOf(t))

	case *gotypes.Array:
		return e.genericCompositeDescriptor(t, "array")

	case *gotypes.Struct:
		return e.genericCompositeDescriptor(t, "struct")

	default:
		return strconv.Quote(gotypes.TypeString(t, func(p *gotypes.Package) string {
			if p == nil {
				return ""
			}
			return p.Name()
		}))
	}
}

// genericKindOf is the word the zero value and the conversion of a type
// argument are made from.
func genericKindOf(t gotypes.Type) string {
	switch x := t.Underlying().(type) {
	case *gotypes.Pointer:
		return "pointer"
	case *gotypes.Slice:
		return "slice"
	case *gotypes.Map:
		return "map"
	case *gotypes.Chan:
		return "chan"
	case *gotypes.Signature:
		return "function"
	case *gotypes.Interface:
		return "interface"
	case *gotypes.Array:
		return "array"
	case *gotypes.Struct:
		return "struct"
	case *gotypes.Basic:
		return x.Name()
	}

	return "interface"
}

func (e *emitter) genericInstance(expr ast.Expr) (gotypes.Instance, bool) {
	if e.analysis == nil || expr == nil {
		return gotypes.Instance{}, false
	}

	switch x := expr.(type) {
	case *ast.IndexExpr:
		return e.genericInstance(x.X)

	case *ast.IndexListExpr:
		return e.genericInstance(x.X)

	case *ast.Ident:
		instance, ok := e.analysis.Instances[x]
		return instance, ok && instance.TypeArgs != nil && instance.TypeArgs.Len() > 0

	case *ast.SelectorExpr:
		instance, ok := e.analysis.Instances[x.Sel]
		return instance, ok && instance.TypeArgs != nil && instance.TypeArgs.Len() > 0
	}

	return gotypes.Instance{}, false
}

func (e *emitter) genericInstanceTypeArgs(expr ast.Expr) []gotypes.Type {
	instance, ok := e.genericInstance(expr)
	if !ok {
		return nil
	}

	args := make([]gotypes.Type, instance.TypeArgs.Len())

	for i := 0; i < instance.TypeArgs.Len(); i++ {
		args[i] = instance.TypeArgs.At(i)
	}

	return args
}

func (e *emitter) emitGenericDescriptors(expr ast.Expr) error {
	args := e.genericInstanceTypeArgs(expr)

	for i, arg := range args {
		if i > 0 {
			e.write(", ")
		}

		e.write(e.genericDescriptorForType(arg))
	}

	return nil
}

func (e *emitter) genericFunctionTypeParams(fn *ast.FuncDecl) []*gotypes.TypeParam {
	if e.analysis == nil || fn == nil || fn.Name == nil {
		return nil
	}

	object := e.analysis.Defs[fn.Name]
	function, ok := object.(*gotypes.Func)
	if !ok {
		return nil
	}

	signature, ok := function.Type().(*gotypes.Signature)
	if !ok {
		return nil
	}

	return genericTypeParams(signature)
}

func (e *emitter) isGenericFunction(fn *ast.FuncDecl) bool {
	return len(e.genericFunctionTypeParams(fn)) > 0
}

func (e *emitter) emitGenericFunctionValue(expr ast.Expr) error {
	instance, ok := e.genericInstance(expr)
	if !ok {
		return fmt.Errorf("invalid generic function instance")
	}

	previous := e.inCallFunction
	e.inCallFunction = true
	defer func() { e.inCallFunction = previous }()

	switch x := expr.(type) {
	case *ast.IndexExpr:
		if err := e.emitExpr(x.X); err != nil {
			return err
		}
	case *ast.IndexListExpr:
		if err := e.emitExpr(x.X); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported generic function value: %T", expr)
	}

	e.write(".bind(null, ")

	for i := 0; i < instance.TypeArgs.Len(); i++ {
		if i > 0 {
			e.write(", ")
		}

		e.write(e.genericDescriptorForType(instance.TypeArgs.At(i)))
	}

	e.write(")")
	return nil
}

// inferredGenericFunctionInstance reports a bare generic function name whose
// type arguments were worked out from the value it was given to. Go keeps that
// answer on the identifier even though the source has no type arguments on it.
func (e *emitter) inferredGenericFunctionInstance(expr ast.Expr) (gotypes.Instance, bool) {
	instance, ok := e.genericInstance(expr)
	if !ok || instance.TypeArgs == nil || instance.TypeArgs.Len() == 0 {
		return gotypes.Instance{}, false
	}

	var object gotypes.Object

	switch x := expr.(type) {
	case *ast.Ident:
		object = e.objectOf(x)
	case *ast.SelectorExpr:
		if e.analysis != nil {
			object = e.analysis.Uses[x.Sel]
		}
	default:
		return gotypes.Instance{}, false
	}

	fn, ok := object.(*gotypes.Func)
	if !ok {
		return gotypes.Instance{}, false
	}

	signature, ok := fn.Type().(*gotypes.Signature)
	if !ok || signature.TypeParams() == nil || signature.TypeParams().Len() == 0 {
		return gotypes.Instance{}, false
	}

	return instance, true
}

// emitInferredGenericFunctionValue binds the descriptors a generic function
// needs when it is used as a value. A direct call writes the descriptors as
// ordinary arguments instead, so a call's function is left alone.
func (e *emitter) emitInferredGenericFunctionValue(expr ast.Expr) (bool, error) {
	if e.inCallFunction {
		return false, nil
	}

	instance, ok := e.inferredGenericFunctionInstance(expr)
	if !ok {
		return false, nil
	}

	previous := e.inCallFunction
	e.inCallFunction = true
	err := e.emitExpr(expr)
	e.inCallFunction = previous

	if err != nil {
		return true, err
	}

	e.write(".bind(null, ")

	for i := 0; i < instance.TypeArgs.Len(); i++ {
		if i > 0 {
			e.write(", ")
		}

		e.write(e.genericDescriptorForType(instance.TypeArgs.At(i)))
	}

	e.write(")")
	return true, nil
}

// runtimeTypeNameExpression is the name of a type written as a js expression.
// A type that mentions a type parameter takes the name of the argument it was
// given, which is only known when the code runs.
func (e *emitter) runtimeTypeNameExpression(t gotypes.Type, plain string) string {
	if expr, ok := e.runtimeTypeNameParts(t); ok {
		e.needsRuntime = true
		return expr
	}

	return strconv.Quote(plain)
}

func (e *emitter) runtimeTypeNameParts(t gotypes.Type) (string, bool) {
	switch value := gotypes.Unalias(t).(type) {
	case *gotypes.TypeParam:
		if descriptor, found := e.currentGenericTypeDescriptor(value); found {
			return "go2jsDescName(" + descriptor + ")", true
		}
	case *gotypes.Slice:
		if inner, ok := e.runtimeTypeNameParts(value.Elem()); ok {
			return `"[]" + ` + inner, true
		}
	case *gotypes.Pointer:
		if inner, ok := e.runtimeTypeNameParts(value.Elem()); ok {
			return `"*" + ` + inner, true
		}
	case *gotypes.Array:
		if inner, ok := e.runtimeTypeNameParts(value.Elem()); ok {
			return strconv.Quote("["+strconv.FormatInt(value.Len(), 10)+"]") + " + " + inner, true
		}
	}

	return "", false
}
