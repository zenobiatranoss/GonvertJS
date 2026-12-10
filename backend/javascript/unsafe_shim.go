package javascript

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	gotypesconstant "go/constant"
	gotypesstd "go/types"
)

// unsafeFuncs are the functions of the unsafe package. The layout questions are
// answered as constants, Pointer and Uintptr conversions keep the address a
// value already has in JavaScript, and the Slice and String families hand back
// the run of elements an address came from. Add alone is refused, because there
// are no bytes under a JavaScript value to step over.
var unsafeFuncs = map[string]string{
	"Sizeof":     "",
	"Alignof":    "",
	"Offsetof":   "",
	"Add":        "",
	"Pointer":    "",
	"Uintptr":    "",
	"Slice":      "",
	"SliceData":  "",
	"String":     "",
	"StringData": "",
}

// unsafeSizes is the layout a Go program of the architecture this runtime writes
// out for has: 64-bit words and eight-byte alignment, which is the same layout
// the constants in the runtime package report.
var unsafeSizes = gotypesstd.StdSizes{WordSize: 8, MaxAlign: 8}

// emitUnsafeCall writes out a call into the unsafe package. Most of what the
// package asks for is a number the Go compiler knows and so is known here, which
// is why these are answered as constants rather than as calls at all. The rest
// is arithmetic over what a value already is, which in JavaScript is a value of
// its own type already: unsafe.Pointer and uintptr are what a pointer and a
// number are here.
func (e *emitter) emitUnsafeCall(call *ast.CallExpr, selector *ast.SelectorExpr) (bool, error) {
	if !e.isPackageSelector(selector) {
		return false, nil
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok || pkg.Name != "unsafe" {
		return false, nil
	}

	if tv, known := e.analysis.Types[call]; known && tv.Value != nil && tv.Value.Kind() == gotypesconstant.Int {
		e.write(tv.Value.ExactString())
		return true, nil
	}

	switch selector.Sel.Name {
	case "Sizeof":
		return e.emitUnsafeSize(call, false)
	case "Alignof":
		return e.emitUnsafeSize(call, true)
	case "Offsetof":
		return e.emitUnsafeOffset(call)
	case "Add":
		return e.emitUnsafePointerArithmetic(call)
	case "Slice":
		return e.emitUnsafeSliceCall(call, "go2jsUnsafeSlice")
	case "String":
		return e.emitUnsafeSliceCall(call, "go2jsUnsafeString")
	case "SliceData":
		return e.emitUnsafeDataCall(call, "go2jsUnsafeSliceData")
	case "StringData":
		return e.emitUnsafeDataCall(call, "go2jsUnsafeStringData")
	}

	return false, nil
}

// emitUnsafeSliceCall writes a Slice or String built from a pointer and a
// length. The pointer keeps the run it came from, so the result reads the same
// elements the pointer was taken from.
func (e *emitter) emitUnsafeSliceCall(call *ast.CallExpr, helper string) (bool, error) {
	if len(call.Args) != 2 {
		return false, nil
	}

	e.needsRuntime = true
	e.write(helper)
	e.write("(")

	if err := e.emitUnsafePointerExpression(call.Args[0]); err != nil {
		return true, err
	}

	e.write(", ")

	if err := e.emitExpr(call.Args[1]); err != nil {
		return true, err
	}

	e.write(")")
	return true, nil
}

// emitUnsafeDataCall writes SliceData or StringData, which hand back a pointer
// to the first element of a run.
func (e *emitter) emitUnsafeDataCall(call *ast.CallExpr, helper string) (bool, error) {
	if len(call.Args) != 1 {
		return false, nil
	}

	e.needsRuntime = true
	e.write(helper)
	e.write("(")

	if err := e.emitExpr(call.Args[0]); err != nil {
		return true, err
	}

	e.write(")")
	return true, nil
}

// emitUnsafeSize answers unsafe.Sizeof and unsafe.Alignof, which are both the
// compiler's answer about one type rather than anything the program computes:
// the size an object of the type stands in takes up, and the alignment it must
// stand at. Both are constants, so the argument is looked at for what it is
// rather than for what it holds.
func (e *emitter) emitUnsafeSize(call *ast.CallExpr, align bool) (bool, error) {
	if len(call.Args) != 1 || e.analysis == nil {
		return false, nil
	}

	info, ok := e.analysis.Types[call.Args[0]]
	if !ok || info.Type == nil {
		return false, nil
	}

	// a type parameter has no layout until it is instantiated and generics are
	// erased here, so it gets one word. callers only use the answer to size a
	// buffer (internal/saferio), where a word is a fine guess.
	if _, generic := info.Type.(*gotypesstd.TypeParam); generic {
		e.write("8")
		return true, nil
	}

	size := unsafeSizes.Sizeof(info.Type)
	if align {
		size = int64(unsafeSizes.Alignof(info.Type))
	}

	e.write(strconv.FormatInt(int64(size), 10))
	return true, nil
}

// emitUnsafeOffset answers unsafe.Offsetof, which is where a field of a struct
// stands in the struct: the number of bytes between the start of the struct and
// the start of the field, which the compiler works out from the layout of the
// fields before it. The field is found through the selection, since the field of
// a struct behind a pointer is at the same place as the field of the struct.
func (e *emitter) emitUnsafeOffset(call *ast.CallExpr) (bool, error) {
	if len(call.Args) != 1 || e.analysis == nil {
		return false, nil
	}

	field, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok {
		return false, nil
	}

	selection, ok := e.analysis.Selections[field]
	if !ok {
		return false, nil
	}

	index := selection.Index()

	info, ok := e.analysis.Types[field.X]
	if !ok || info.Type == nil {
		return false, nil
	}

	structure, ok := underlyingStruct(info.Type)
	if !ok {
		return false, nil
	}

	fields := make([]*gotypesstd.Var, 0, structure.NumFields())

	for i := 0; i < structure.NumFields(); i++ {
		fields = append(fields, structure.Field(i))
	}

	offsets := unsafeSizes.Offsetsof(fields)
	if len(index) != 1 || index[0] >= len(offsets) {
		return false, nil
	}

	e.write(strconv.FormatInt(int64(offsets[index[0]]), 10))
	return true, nil
}

// emitUnsafePointerArithmetic refuses unsafe.Add. A pointer here is the value it
// stands for and carries no bytes, so stepping over bytes would have no meaning;
// writing a call for it would only produce malformed JavaScript.
func (e *emitter) emitUnsafePointerArithmetic(call *ast.CallExpr) (bool, error) {
	return true, e.unsupportedStdlibError(e.positionOf(call),
		"unsafe.Add is not available in the JavaScript standard library: JavaScript values have no bytes to step over")
}

// underlyingStruct is the structure behind a type, looking through the pointers
// and the named types a field of a struct is often reached through.
func underlyingStruct(typ gotypesstd.Type) (*gotypesstd.Struct, bool) {
	for {
		switch current := typ.(type) {
		case *gotypesstd.Pointer:
			typ = current.Elem()
		case *gotypesstd.Named:
			typ = current.Underlying()
		case *gotypesstd.Struct:
			return current, true
		default:
			return nil, false
		}
	}
}

// emitUnsafeConversion writes the conversions between an unsafe pointer and a
// whole-number address. A pointer in the runtime already stands for the value
// it points at, so taking its address is an identity, while a run of elements
// is handed over with its container so that reflect can make a slice view of
// it. A bare whole number is kept as a token by the runtime and can be handed
// back only when it came from one of those addresses.
func (e *emitter) emitUnsafeConversion(call *ast.CallExpr, target gotypesstd.Type) (bool, error) {
	if len(call.Args) != 1 {
		return false, nil
	}

	source := e.analyzedType(call.Args[0])
	if source == nil {
		return false, nil
	}

	basic, ok := gotypesstd.Unalias(target).(*gotypesstd.Basic)
	if !ok {
		return false, nil
	}

	switch basic.Kind() {
	case gotypesstd.UnsafePointer:
		if isNilLiteral(call.Args[0]) {
			e.write("null")
			return true, nil
		}

		sourceBasic, isBasic := gotypesstd.Unalias(source).(*gotypesstd.Basic)
		if isBasic && sourceBasic.Kind() == gotypesstd.UnsafePointer {
			return true, e.emitExpr(call.Args[0])
		}

		if isBasic && sourceBasic.Kind() == gotypesstd.Uintptr {
			e.needsRuntime = true
			e.write("go2jsUnsafePointerFromUintptr(")

			if err := e.emitExpr(call.Args[0]); err != nil {
				return true, err
			}

			e.write(")")
			return true, nil
		}

		if _, isPointer := source.Underlying().(*gotypesstd.Pointer); isPointer {
			return true, e.emitUnsafePointerExpression(call.Args[0])
		}

		return false, fmt.Errorf("unsafe: cannot convert %s to unsafe.Pointer", source.String())

	case gotypesstd.Uintptr:
		sourceBasic, isBasic := gotypesstd.Unalias(source).(*gotypesstd.Basic)
		if isBasic && sourceBasic.Kind() == gotypesstd.UnsafePointer {
			e.needsRuntime = true
			e.write("go2jsUnsafeUintptr(")

			if err := e.emitUnsafePointerExpression(call.Args[0]); err != nil {
				return true, err
			}

			e.write(")")
			return true, nil
		}
	}

	return false, nil
}

// unsafeStructFieldsExpression writes the field names of a struct a pointer is
// being rewritten to. An unsafe conversion keeps the bytes of the source, but
// the names those bytes are read under belong to the target, so the target's
// fields have to travel with the address.
func unsafeStructFieldsExpression(t gotypesstd.Type) string {
	if t == nil {
		return ""
	}

	structure, ok := gotypesstd.Unalias(t).Underlying().(*gotypesstd.Struct)
	if !ok {
		return ""
	}

	var builder strings.Builder
	builder.WriteString("[")

	for i := 0; i < structure.NumFields(); i++ {
		if i > 0 {
			builder.WriteString(", ")
		}

		builder.WriteString(strconv.Quote(structure.Field(i).Name()))
	}

	builder.WriteString("]")

	return builder.String()
}

// emitUnsafePointerExpression writes an operand that stands for an unsafe
// pointer. An address is given its container so a slice or a string can be
// described from it later; an unsafe pointer that is already held needs no
// more than the value it holds.
func (e *emitter) emitUnsafePointerExpression(expr ast.Expr) error {
	source := e.analyzedType(expr)
	if source != nil {
		if basic, ok := gotypesstd.Unalias(source).(*gotypesstd.Basic); ok && basic.Kind() == gotypesstd.UnsafePointer {
			return e.emitExpr(expr)
		}
	}

	return e.emitUnsafeAddress(expr)
}

// emitUnsafeAddress writes the address of a value together with the run it came
// from. An element of a slice or an array keeps the container and the position,
// which is what lets reflect.SliceAt reach the other elements beside it. A
// slice or a string itself keeps the whole container, so its data address can
// be told apart from the address of the variable that holds it.
func (e *emitter) emitUnsafeAddress(expr ast.Expr) error {
	address, ok := expr.(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		e.needsRuntime = true
		e.write("go2jsUnsafePointer(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(", null, 0)")
		return nil
	}

	e.needsRuntime = true

	if index, ok := address.X.(*ast.IndexExpr); ok {
		e.write("go2jsUnsafePointer(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(", () => ")

		if err := e.emitExpr(index.X); err != nil {
			return err
		}

		e.write(", ")

		if err := e.emitExpr(index.Index); err != nil {
			return err
		}

		e.write(")")
		return nil
	}

	if kind := e.unsafeContainerKind(address.X); kind != "" {
		e.write("go2jsUnsafeContainerPointer(")

		if err := e.emitExpr(expr); err != nil {
			return err
		}

		e.write(", () => ")

		if err := e.emitExpr(address.X); err != nil {
			return err
		}

		e.write(", ")
		e.write(strconv.Quote(kind))
		e.write(")")
		return nil
	}

	e.write("go2jsUnsafePointer(")

	if err := e.emitExpr(expr); err != nil {
		return err
	}

	e.write(", null, 0)")
	return nil
}

// unsafeContainerKind names the container whose data an address stands for,
// which is a slice or a string. A plain value has no run of elements behind it.
func (e *emitter) unsafeContainerKind(expr ast.Expr) string {
	typ := e.analyzedType(expr)
	if typ == nil {
		return ""
	}

	switch typ.Underlying().(type) {
	case *gotypesstd.Slice:
		return "slice"
	}

	if basic, ok := typ.Underlying().(*gotypesstd.Basic); ok && basic.Kind() == gotypesstd.String {
		return "string"
	}

	return ""
}

func init() {
	supportedStdlibPackages["unsafe"] = funcSet(unsafeFuncs)
}
