package javascript

import (
	"go/ast"
	gotypesstd "go/types"
	"strconv"
	"strings"
)

var binaryVarValues = map[string]string{
	"binary.BigEndian":    "go2jsBinaryBigEndian",
	"binary.LittleEndian": "go2jsBinaryLittleEndian",
	"binary.NativeEndian": "go2jsBinaryNativeEndian",
}

func init() {
	// The byte order of the machine this runtime writes for is little endian,
	// which is the order the fixed width helpers already use. Both names reach
	// it because an import path and its short package name name the same value.
	for _, key := range []string{"binary.NativeEndian", "encoding/binary.NativeEndian"} {
		packageVarValues[key] = "go2jsBinaryNativeEndian"
		packageVarTypes[key] = "binary.ByteOrder"
	}

	for _, method := range []string{"Uint16", "Uint32", "Uint64", "PutUint16", "PutUint32", "PutUint64", "String"} {
		packageVarMethods["binary.ByteOrder."+method] = "go2jsBinaryByteOrder" + method
	}

	for short, value := range map[string]string{
		"MaxVarintLen16": "3",
		"MaxVarintLen32": "5",
		"MaxVarintLen64": "10",
	} {
		packageConstants["binary."+short] = value
		packageConstants["encoding/binary."+short] = value
	}
}

// binaryOrderValueExpression reads the helper call behind a byte order the
// source names directly. Returning the call keeps the value it makes, with its
// methods, rather than copying the helper function itself.
func (e *emitter) binaryOrderValueExpression(expr ast.Expr) (string, string, string, bool) {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", "", "", false
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return "", "", "", false
	}

	helper, ok := binaryVarValues[pkg.Name+"."+selector.Sel.Name]
	if !ok {
		return "", "", "", false
	}

	if e.analysis != nil {
		if resolved, ok := e.analysis.Uses[pkg].(*gotypesstd.PkgName); ok {
			if resolved.Imported().Path() != "encoding/binary" {
				return "", "", "", false
			}
		}
	}

	typeName := "littleEndian"
	displayName := "binary.littleEndian"

	switch selector.Sel.Name {
	case "BigEndian":
		typeName = "bigEndian"
		displayName = "binary.bigEndian"
	case "NativeEndian":
		typeName = "nativeEndian"
		displayName = "binary.nativeEndian"
	}

	return helper + "()", typeName, displayName, true
}

var binaryFunctions = map[string]string{
	"Append":        "go2jsBinaryAppend",
	"AppendUvarint": "go2jsBinaryAppendUvarint",
	"AppendVarint":  "go2jsBinaryAppendVarint",
	"Decode":        "go2jsBinaryDecode",
	"Encode":        "go2jsBinaryEncode",
	"PutUint16":     "go2jsBinaryPutUint",
	"PutUint32":     "go2jsBinaryPutUint",
	"PutUint64":     "go2jsBinaryPutUint",
	"PutUvarint":    "go2jsBinaryPutUvarint",
	"PutVarint":     "go2jsBinaryPutVarint",
	"Read":          "go2jsBinaryRead",
	"ReadUvarint":   "go2jsBinaryReadUvarint",
	"ReadVarint":    "go2jsBinaryReadVarint",
	"Size":          "go2jsBinarySize",
	"Uint16":        "go2jsBinaryUint",
	"Uint32":        "go2jsBinaryUint",
	"Uint64":        "go2jsBinaryUint",
	"Uvarint":       "go2jsBinaryUvarint",
	"Varint":        "go2jsBinaryVarint",
	"Write":         "go2jsBinaryWrite",
}

var binaryFuncs = func() map[string]string {
	functions := map[string]string{
		"BigEndian":    "go2jsBinaryBigEndian",
		"LittleEndian": "go2jsBinaryLittleEndian",
		"NativeEndian": "go2jsBinaryNativeEndian",
	}

	for name, helper := range binaryFunctions {
		functions[name] = helper
	}

	return functions
}()

// binaryOrderNames is the number of bytes each fixed width operation reads or
// writes, which is what the runtime helpers count their bytes in.
var binaryOrderNames = map[string]string{
	"Uint16":    "2",
	"Uint32":    "4",
	"Uint64":    "8",
	"PutUint16": "2",
	"PutUint32": "4",
	"PutUint64": "8",
}

func isBinaryOrderSelector(order *ast.SelectorExpr) bool {
	ident, ok := order.X.(*ast.Ident)
	if !ok {
		return false
	}

	_, known := binaryVarValues[ident.Name+"."+order.Sel.Name]

	return known
}

func (e *emitter) isBinarySelector(selector *ast.SelectorExpr) bool {
	if !e.isPackageSelector(selector) {
		return false
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}

	if e.analysis != nil {
		if resolved, ok := e.analysis.Uses[pkg].(*gotypesstd.PkgName); ok {
			return resolved.Imported().Path() == "encoding/binary"
		}
	}

	return pkg.Name == "binary"
}

func (e *emitter) emitBinaryOrderValue(selector *ast.SelectorExpr) (bool, error) {
	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return false, nil
	}

	value, ok := binaryVarValues[pkg.Name+"."+selector.Sel.Name]
	if !ok {
		return false, nil
	}

	e.needsRuntime = true
	e.write(value)
	e.write("()")

	return true, nil
}

func (e *emitter) emitBinaryCall(call *ast.CallExpr, selector *ast.SelectorExpr) (bool, error) {
	order, ok := selector.X.(*ast.SelectorExpr)
	if !ok || !e.isBinarySelector(order) {
		return false, nil
	}

	orderValue, ok := binaryVarValues[order.X.(*ast.Ident).Name+"."+order.Sel.Name]
	if !ok {
		return false, nil
	}

	helper, ok := binaryFunctions[selector.Sel.Name]
	if !ok {
		return false, nil
	}

	e.needsRuntime = true
	e.write(helper)
	e.write("(")
	e.write(orderValue)
	e.write("()")

	if width, ok := binaryOrderNames[selector.Sel.Name]; ok {
		e.write(", ")
		e.write(width)
	}

	for _, arg := range call.Args {
		e.write(", ")

		if err := e.emitExpr(arg); err != nil {
			return true, err
		}
	}

	e.write(")")

	return true, nil
}

// binaryWriteKind names the shape of a value binary.Write writes in a fixed
// number of bytes, and the count of bytes follows from the name: a scalar is
// named by its kind, and a run of scalars is named by the kind of one of them
// behind the brackets. A value of a named type is written as the type under its
// name, which is the shape Go writes it in.
func binaryWriteKind(t gotypesstd.Type) (string, bool) {
	if t == nil {
		return "", false
	}

	// The data of Decode, Read and friends is a pointer to the value that is
	// filled, while Write and Encode are handed the value itself. Both reach
	// the same description of what is read or written.
	if pointer, ok := t.Underlying().(*gotypesstd.Pointer); ok {
		t = pointer.Elem()
	}

	return binaryFixedKind(t)
}

// binaryFixedKind describes a type that has the same number of bytes whatever
// value it holds, which is the only kind of value encoding/binary accepts. A
// struct is written as its fields in braces, each as name:kind and told apart
// from the next by a comma, so that the runtime can walk the same shape the
// type has. A pointer is not fixed in size, so it is no kind at all, inside a
// struct or anywhere else past the first level that binaryWriteKind strips.
func binaryFixedKind(t gotypesstd.Type) (string, bool) {
	if basic, ok := t.Underlying().(*gotypesstd.Basic); ok {
		info := basic.Info()

		if info&gotypesstd.IsBoolean != 0 {
			return "bool", true
		}

		if info&gotypesstd.IsNumeric != 0 && info&gotypesstd.IsComplex == 0 {
			// byte and rune are other names for uint8 and int32, and the
			// runtime only knows the sizes by the names they go by
			switch basic.Kind() {
			case gotypesstd.Uint8:
				return "uint8", true
			case gotypesstd.Int32:
				return "int32", true
			}

			return basic.Name(), true
		}

		return "", false
	}

	switch underlying := t.Underlying().(type) {
	case *gotypesstd.Slice:
		if element, ok := binaryFixedKind(underlying.Elem()); ok {
			return "[]" + element, true
		}
	case *gotypesstd.Array:
		if element, ok := binaryFixedKind(underlying.Elem()); ok {
			return "[" + strconv.FormatInt(underlying.Len(), 10) + "]" + element, true
		}
	case *gotypesstd.Struct:
		fields := make([]string, 0, underlying.NumFields())

		for i := 0; i < underlying.NumFields(); i++ {
			field := underlying.Field(i)

			kind, ok := binaryFixedKind(field.Type())
			if !ok {
				return "", false
			}

			fields = append(fields, field.Name()+":"+kind)
		}

		return "{" + strings.Join(fields, ",") + "}", true
	}

	return "", false
}

var binaryDataHelpers = map[string]string{
	"Append": "go2jsBinaryAppend",
	"Decode": "go2jsBinaryDecode",
	"Encode": "go2jsBinaryEncode",
	"Read":   "go2jsBinaryRead",
	"Size":   "go2jsBinarySize",
	"Write":  "go2jsBinaryWrite",
}

// emitBinaryDataCall writes the binary calls that need to know the shape of
// the value they work on. The number alone does not say whether it was a
// uint32 or a uint64, so the shape travels with the call. A shape the runtime
// cannot read is left to the ordinary call path, which says the function is
// not there rather than writing the wrong bytes.
func (e *emitter) emitBinaryDataCall(call *ast.CallExpr, selector *ast.SelectorExpr) (bool, error) {
	helper, known := binaryDataHelpers[selector.Sel.Name]
	if !known {
		return false, nil
	}

	dataIndex := 2
	orderIndex := 1

	if selector.Sel.Name == "Size" {
		if len(call.Args) != 1 {
			return false, nil
		}

		dataIndex = 0
		orderIndex = -1
	} else if len(call.Args) != 3 {
		return false, nil
	}

	kind, ok := binaryWriteKind(e.analyzedType(call.Args[dataIndex]))
	if !ok {
		return false, nil
	}

	e.needsRuntime = true
	e.write(helper)
	e.write("(")

	for index, arg := range call.Args {
		if index > 0 {
			e.write(", ")
		}

		// The byte order names itself by reading it, which is what calling the
		// helper that stands for it does, and what the count readers and writers
		// do with the order they are handed as well.
		if orderSelector, ok := arg.(*ast.SelectorExpr); ok && index == orderIndex && isBinaryOrderSelector(orderSelector) {
			if handled, err := e.emitBinaryOrderValue(orderSelector); handled {
				if err != nil {
					return true, err
				}
				continue
			}
		}

		if err := e.emitExpr(arg); err != nil {
			return true, err
		}
	}

	e.write(", ")
	e.write(strconv.Quote(kind))
	e.write(")")

	return true, nil
}

var cryptoRandFuncs = map[string]string{
	"Reader": "go2jsCryptoRandReader",
	"Read":   "go2jsCryptoRandRead",
}

var cryptoRandValues = map[string]string{
	"rand.Reader": "go2jsCryptoRandReader",
	"rand.Read":   "go2jsCryptoRandRead",
}
