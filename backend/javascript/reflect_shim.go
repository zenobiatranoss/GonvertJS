package javascript

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"

	gotypesstd "go/types"
)

var reflectFuncs = map[string]string{
	"TypeOf":           "go2jsReflectTypeOf",
	"ValueOf":          "go2jsReflectValueOf",
	"Zero":             "go2jsReflectZero",
	"DeepEqual":        "go2jsDeepEqual",
	"New":              "go2jsReflectNew",
	"PtrTo":            "go2jsReflectPtrTo",
	"MakeSlice":        "go2jsReflectMakeSlice",
	"MakeMap":          "go2jsReflectMakeMap",
	"MakeMapWithSize":  "go2jsReflectMakeMap",
	"MakeMapWithSize2": "go2jsReflectMakeMap",
	"Indirect":         "go2jsReflectIndirect",
	"PointerTo":        "go2jsReflectPtrTo",
	"ArrayOf":          "go2jsReflectArrayOf",
	"SliceOf":          "go2jsReflectSliceOf",
	"MapOf":            "go2jsReflectMapOf",
	"Append":           "go2jsReflectAppend",
	"AppendSlice":      "go2jsReflectAppendSlice",
	"Copy":             "go2jsReflectCopy",
	"Swapper":          "go2jsReflectSwapper",
	"MakeFunc":         "go2jsReflectMakeFunc",
	"ChanOf":           "go2jsReflectChanOf",
	"MakeChan":         "go2jsReflectMakeChan",
	"FuncOf":           "go2jsReflectFuncOf",
	"TypeFor":          "go2jsReflectTypeFor",
	"VisibleFields":    "go2jsReflectVisibleFields",
	"StructOf":         "go2jsReflectStructOf",
	"Select":           "go2jsReflectSelect",
	"NewAt":            "go2jsReflectNewAt",
	"SliceAt":          "go2jsReflectSliceAt",
}

var reflectConstants = map[string]string{
	"Invalid":       `"invalid"`,
	"Bool":          `"bool"`,
	"Int":           `"int"`,
	"Int8":          `"int8"`,
	"Int16":         `"int16"`,
	"Int32":         `"int32"`,
	"Int64":         `"int64"`,
	"Uint":          `"uint"`,
	"Uint8":         `"uint8"`,
	"Uint16":        `"uint16"`,
	"Uint32":        `"uint32"`,
	"Uint64":        `"uint64"`,
	"Uintptr":       `"uintptr"`,
	"Float32":       `"float32"`,
	"Float64":       `"float64"`,
	"Complex64":     `"complex64"`,
	"Complex128":    `"complex128"`,
	"Array":         `"array"`,
	"Chan":          `"chan"`,
	"Func":          `"func"`,
	"Interface":     `"interface"`,
	"Map":           `"map"`,
	"Ptr":           `"ptr"`,
	"Pointer":       `"ptr"`,
	"UnsafePointer": `"unsafePointer"`,
	"Slice":         `"slice"`,
	"String":        `"string"`,
	"Struct":        `"struct"`,
	"BothDir":       "go2jsReflectChanDir(3)",
	"SendDir":       "go2jsReflectChanDir(2)",
	"RecvDir":       "go2jsReflectChanDir(1)",
	"SelectSend":    "1",
	"SelectRecv":    "2",
	"SelectDefault": "3",
}

var reflectTypes = map[string]string{
	"Type":         "go2jsReflectType",
	"Value":        "go2jsReflectValue",
	"Kind":         "go2jsReflectKind",
	"ChanDir":      "go2jsReflectChanDir",
	"SelectDir":    "go2jsReflectSelectDir",
	"Method":       "go2jsReflectMethod",
	"StructField":  "go2jsReflectStructField",
	"StructTag":    "go2jsReflectStructTag",
	"MapKey":       "go2jsReflectMapKey",
	"MapIter":      "go2jsReflectMapIter",
	"SelectCase":   "go2jsReflectSelectCase",
	"SliceHeader":  "go2jsReflectSliceHeader",
	"StringHeader": "go2jsReflectStringHeader",
	"ValueError":   "go2jsReflectValueError",
}

// reflectHeaderName answers with the runtime name of the two reflect header
// structs, which carry the data address of a slice or a string beside its
// length. A conversion to a pointer to either one is rewritten to build that
// header from the address the program took.
func reflectHeaderName(typ gotypesstd.Type) string {
	named, ok := gotypesstd.Unalias(typ).(*gotypesstd.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "reflect" {
		return ""
	}

	switch named.Obj().Name() {
	case "SliceHeader":
		return "slice"
	case "StringHeader":
		return "string"
	default:
		return ""
	}
}

// emitReflectKindOrder writes a question about the order of two reflect.Kind
// values, which are numbers in Go and whose order is the order of the kinds
// there: Int comes before Uint64, and a Map comes after both. The runtime holds
// a kind as its name, so each side is turned into its place in that order.
func (e *emitter) emitReflectKindOrder(x *ast.BinaryExpr) (bool, error) {
	switch x.Op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false, nil
	}

	t := e.analyzedType(x.X)

	if t == nil {
		return false, nil
	}

	named, ok := gotypesstd.Unalias(t).(*gotypesstd.Named)

	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "reflect" || named.Obj().Name() != "Kind" {
		return false, nil
	}

	e.needsRuntime = true
	e.write("(go2jsReflectKindOrder(")

	if err := e.emitExpr(x.X); err != nil {
		return true, err
	}

	e.write(") " + x.Op.String() + " go2jsReflectKindOrder(")

	if err := e.emitExpr(x.Y); err != nil {
		return true, err
	}

	e.write("))")

	return true, nil
}

// emitReflectChanDirComparison asks questions about channel directions of the
// numbers behind them. Go compares named integers by value, while two boxed
// directions would otherwise be two different objects to JavaScript.
func (e *emitter) emitReflectChanDirComparison(x *ast.BinaryExpr) (bool, error) {
	switch x.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false, nil
	}

	t := e.analyzedType(x.X)
	if t == nil {
		return false, nil
	}

	named, ok := gotypesstd.Unalias(t).(*gotypesstd.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "reflect" || named.Obj().Name() != "ChanDir" {
		return false, nil
	}

	e.needsRuntime = true
	e.write("(go2jsReflectChanDirNumber(")

	if err := e.emitExpr(x.X); err != nil {
		return true, err
	}

	e.write(") " + x.Op.String() + " go2jsReflectChanDirNumber(")

	if err := e.emitExpr(x.Y); err != nil {
		return true, err
	}

	e.write("))")

	return true, nil
}

func reflectRuntimeSource() string {
	return `// go2jsReflectKindOrder is the place a kind has among the kinds of Go, which is
// what comparing two of them asks about: reflect.Int <= k && k <= reflect.Uint64
// is how a program asks whether a kind is one of the integers.
const go2jsReflectKindPlaces = {
	"invalid": 0, "bool": 1, "int": 2, "int8": 3, "int16": 4, "int32": 5, "int64": 6,
	"uint": 7, "uint8": 8, "uint16": 9, "uint32": 10, "uint64": 11, "uintptr": 12,
	"float32": 13, "float64": 14, "complex64": 15, "complex128": 16, "array": 17,
	"chan": 18, "func": 19, "interface": 20, "map": 21, "ptr": 22, "slice": 23,
	"string": 24, "struct": 25, "unsafePointer": 26
};

function go2jsReflectKindOrder(kind) {
	const place = go2jsReflectKindPlaces[kind];

	return place === undefined ? 0 : place;
}

// An unsafe pointer here carries the value it points at and, when the address
// was taken inside a slice or a string, the run that value came from. Keeping
// the run beside the pointer is what lets reflect build a slice view or a
// header without pretending that a JavaScript value has bytes of its own.
const go2jsUnsafeAddressRegistry = new Map();
let go2jsUnsafeAddressNext = 1;

// go2jsPointerToken gives a pointer-like value a stable numeric address token
// that can round-trip through unsafe.Pointer(uintptr(...)), which is how
// go-cmp and other code compare pointer identities.
const go2jsPointerTokens = new WeakMap();

function go2jsPointerToken(value) {
	if (value === null || value === undefined) {
		return 0;
	}

	if (typeof value !== "object" && typeof value !== "function") {
		return 0;
	}

	let token = go2jsPointerTokens.get(value);

	if (token === undefined) {
		token = go2jsUnsafeAddressNext++;
		go2jsPointerTokens.set(value, token);
		go2jsUnsafeAddressRegistry.set(token, go2jsUnsafePointer(value, null, 0));
	}

	return token;
}
const go2jsUnsafeBoxes = new WeakMap();
const go2jsUnsafeTextBoxes = new Map();
const go2jsUnsafeTextBytes = new Map();

function go2jsUnsafeDataPointer(value, source, offset) {
	const run = typeof source === "function" ? source() : null;
	const at = Math.trunc(Number(offset));
	let boxes = null;

	if (run !== null && typeof run === "object") {
		boxes = go2jsUnsafeBoxes.get(run);
		if (boxes === undefined) {
			boxes = new Map();
			go2jsUnsafeBoxes.set(run, boxes);
		}
	} else if (typeof run === "string") {
		boxes = go2jsUnsafeTextBoxes;
	}

	const key = typeof run === "string" ? "text:" + run : at;
	if (boxes !== null && boxes.has(key)) {
		return boxes.get(key);
	}

	const box = go2jsUnsafePointer(value, source, at);
	if (boxes !== null) {
		boxes.set(key, box);
	}

	return box;
}

function go2jsUnsafeStringBytes(value) {
	const text = go2jsRawText(value);
	let bytes = go2jsUnsafeTextBytes.get(text);

	if (bytes === undefined) {
		bytes = go2jsStringToBytes(text);
		go2jsUnsafeTextBytes.set(text, bytes);
	}

	return bytes;
}

function go2jsUnsafePointer(value, source, offset) {
	if (value !== null && value !== undefined && value.__go2js_unsafe === true && source === null) {
		return value;
	}

	return {
		__go2js_unsafe: true,
		pointer: value,
		source: typeof source === "function" ? source : null,
		offset: Math.trunc(Number(offset)),
		container: "",
		data: null
	};
}

function go2jsUnsafeContainerPointer(value, source, container) {
	const address = go2jsUnsafePointer(value, source, 0);

	address.container = container;

	if (container === "slice" || container === "string") {
		const data = container === "slice" ? source() : go2jsUnsafeStringBytes(source());

		address.data = go2jsUnsafeDataPointer(go2jsPtr(
			() => data[0],
			next => { data[0] = next; }
		), () => data, 0);
	}

	return address;
}

function go2jsUnsafeBox(value) {
	return value !== null && value !== undefined && value.__go2js_unsafe === true ? value : null;
}

function go2jsUnsafePointerTarget(value) {
	const box = go2jsUnsafeBox(value);

	return box !== null ? box.pointer : value;
}

function go2jsUnsafeDataBox(value) {
	const box = go2jsUnsafeBox(value);

	if (box === null) {
		return null;
	}

	if (box.data !== null && box.data !== undefined && box.data.__go2js_unsafe === true) {
		return box.data;
	}

	return box;
}

function go2jsUnsafeUintptr(value) {
	const address = go2jsUnsafeBox(value) !== null ? value : go2jsUnsafePointer(value, null, 0);
	const token = go2jsUnsafeAddressNext++;

	go2jsUnsafeAddressRegistry.set(token, address);
	return token;
}

function go2jsUnsafePointerFromUintptr(value) {
	const token = Number(value);

	if (token === 0) {
		return null;
	}

	const address = go2jsUnsafeAddressRegistry.get(token);

	if (address === undefined) {
		go2jsPanic("unsafe: converting a whole number that is not an address to unsafe.Pointer");
	}

	return address;
}

function go2jsUnsafeRun(value) {
	const box = go2jsUnsafeDataBox(value);

	if (box === null || typeof box.source !== "function") {
		return null;
	}

	return box.source();
}

function go2jsUnsafeRunOffset(value) {
	const box = go2jsUnsafeDataBox(value);

	return box === null ? 0 : box.offset;
}

function go2jsUnsafeTarget(value) {
	const box = go2jsUnsafeBox(value);
	const target = box !== null ? box.pointer : value;

	if (target !== null && target !== undefined && go2jsPointerAccessor(target, go2jsPointerGet)) {
		return target[go2jsPointerGet]();
	}

	return target;
}

function go2jsUnsafeRunBytes(value) {
	const run = go2jsUnsafeRun(value);

	if (run === null || run === undefined) {
		return null;
	}

	const bytes = typeof run === "string" ? go2jsUnsafeStringBytes(run) : go2jsToArray(run);

	return bytes.slice(go2jsUnsafeRunOffset(value));
}

function go2jsUnsafeSlice(pointer, length) {
	const count = Math.max(0, Math.trunc(Number(length)));
	const run = go2jsUnsafeRunBytes(pointer);

	if (run !== null) {
		return run.slice(0, count);
	}

	const target = go2jsUnsafeTarget(pointer);
	const out = [];

	for (let index = 0; index < count; index++) {
		out.push(target);
	}

	return out;
}

function go2jsUnsafeString(pointer, length) {
	return go2jsBytesToString(go2jsUnsafeSlice(pointer, length));
}

function go2jsUnsafeSliceData(value) {
	const state = typeof go2jsSliceState === "function" ? go2jsSliceState(value) : null;
	const run = state ? state.data : go2jsToArray(value);
	const offset = state ? state.offset : 0;

	if (state ? offset >= state.capacity : run.length === 0) {
		return null;
	}

	return go2jsUnsafeDataPointer(go2jsPtr(
		() => run[offset],
		next => { run[offset] = next; }
	), () => run, offset);
}

function go2jsUnsafeStringData(value) {
	const run = go2jsUnsafeStringBytes(value);

	if (run.length === 0) {
		return null;
	}

	return go2jsUnsafeDataPointer(go2jsPtr(
		() => run[0],
		next => { run[0] = next; }
	), () => run, 0);
}

// go2jsReflectHeaderFromUnsafe builds one of the two reflect header structs
// from the address of a slice or a string. The address token lets a program
// hand the data field back to unsafe.Pointer and recover the same run.
function go2jsReflectHeaderFromUnsafe(kind, value) {
	const box = go2jsUnsafeDataBox(value);
	const run = go2jsUnsafeRun(value);
	const offset = go2jsUnsafeRunOffset(value);
	const data = go2jsUnsafeUintptr(box !== null ? box : value);

	let header;

	if (kind === "slice") {
		const length = run === null ? 0 : Math.max(0, go2jsLen(run) - offset);
		const capacity = run !== null && run !== undefined && typeof run.__go2js_cap === "number"
			? run.__go2js_cap
			: length + offset;

		header = {
			Data: data,
			Len: length,
			Cap: Math.max(0, capacity - offset)
		};
		Object.defineProperty(header, "__go2js_reflectHeader", {value: "slice"});
	} else {
		const length = Array.isArray(run)
			? run.length
			: go2jsStringByteLength(run === null || run === undefined ? "" : go2jsStringify(run));

		header = {
			Data: data,
			Len: Math.max(0, length - offset)
		};
		Object.defineProperty(header, "__go2js_reflectHeader", {value: "string"});
	}

	return go2jsPtr(() => header, next => { header = next; }, "*reflect." + (kind === "slice" ? "SliceHeader" : "StringHeader"));
}

function go2jsReflectSliceHeader(value) {
	const fields = value === null || value === undefined ? {} : value;

	const header = {
		Data: typeof fields.Data === "number" ? fields.Data : 0,
		Len: typeof fields.Len === "number" ? fields.Len : 0,
		Cap: typeof fields.Cap === "number" ? fields.Cap : 0
	};

	Object.defineProperty(header, "__go2js_reflectHeader", {value: "slice"});
	return header;
}

function go2jsReflectStringHeader(value) {
	const fields = value === null || value === undefined ? {} : value;

	const header = {
		Data: typeof fields.Data === "number" ? fields.Data : 0,
		Len: typeof fields.Len === "number" ? fields.Len : 0
	};

	Object.defineProperty(header, "__go2js_reflectHeader", {value: "string"});
	return header;
}

function go2jsReflectValueError(value) {
	const fields = value === null || value === undefined ? {} : value;

	const valueError = {
		Method: typeof fields.Method === "string" ? fields.Method : "",
		Kind: fields.Kind === undefined || fields.Kind === null ? "invalid" : String(fields.Kind)
	};

	Object.defineProperty(valueError, "__go2js_reflectValueError", {value: true});
	Object.defineProperty(valueError, "__go2js_type_name", {value: "reflect.ValueError"});
	return valueError;
}

function go2jsReflectValueErrorError(receiver) {
	let value = receiver;

	while (value !== null && value !== undefined && value.__go2js_pointer === true) {
		value = go2jsDeref(value);
	}

	const method = value !== null && value !== undefined ? String(value.Method || "") : "";
	const kind = value !== null && value !== undefined ? String(value.Kind || "invalid") : "invalid";
	const subject = kind === "invalid" ? "zero Value" : kind + " Value";

	return "reflect: call of " + method + " on " + subject;
}

// go2jsReflectChanDirString writes a channel direction the way Go does: the
// three directions have names, and anything else is written as its number.
function go2jsReflectChanDirString(receiver) {
	const value = Number(receiver);

	if (value === 1) {
		return "<-chan";
	}

	if (value === 2) {
		return "chan<-";
	}

	if (value === 3) {
		return "chan";
	}

	return "ChanDir(" + value + ")";
}

// go2jsReflectChanDir holds a channel direction as a number that carries the
// String method Go gives it. The number still compares and converts the way a
// named integer does.
function go2jsReflectChanDir(value) {
	const number = Number(value);
	const boxed = Object(Number.isFinite(number) ? number : 0);

	Object.defineProperty(boxed, "String", {
		value: function() {
			return go2jsReflectChanDirString(boxed);
		},
		writable: true,
		configurable: true
	});

	return boxed;
}

// go2jsReflectChanDirNumber reads either a direction constant or the older
// named spelling used inside the runtime, so descriptors made before the
// numeric directions were added still work.
function go2jsReflectChanDirNumber(dir) {
	if (typeof dir === "number") {
		return dir;
	}

	const text = String(dir);

	if (text === "send") {
		return 2;
	}

	if (text === "recv") {
		return 1;
	}

	if (text === "both") {
		return 3;
	}

	const value = Number(text);

	return Number.isFinite(value) ? value : 3;
}

// go2jsReflectSelectDirNumber reads a select case direction. Go's directions
// are small integers, while the runtime also understands the spelling its
// older descriptors used.
function go2jsReflectSelectDirNumber(dir) {
	if (typeof dir === "number") {
		return dir;
	}

	const text = String(dir);

	if (text === "send") {
		return 1;
	}

	if (text === "recv") {
		return 2;
	}

	if (text === "default") {
		return 3;
	}

	const value = Number(text);

	return Number.isFinite(value) ? value : -1;
}

function go2jsReflectSelectDir(value) {
	const number = Number(value);

	return Number.isFinite(number) ? number : 0;
}

function go2jsReflectStructTag(value) {
	return value === null || value === undefined ? "" : String(value);
}

// go2jsReflectMakeSlice builds a slice of a length and a capacity, the way
// reflect.MakeSlice does. The elements start at the zero value of the element
// type, and the length decides how many of them there are, so a capacity past
// the length leaves room that the slice reports but the length does not reach.
function go2jsReflectMakeSlice(type, length, capacity) {
	const element = go2jsReflectElem(type);
	const items = [];

	for (let i = 0; i < length; i++) {
		items.push(go2jsReflectUnwrap(go2jsReflectZeroOf(go2jsReflectValue(null, element))));
	}

	// A byte slice is the one a program keeps writing bytes into, and the array
	// it is written as has to stay one that can hold them.
	if (go2jsReflectIsByteType(go2jsReflectElem(type))) {
		return go2jsReflectValue(go2jsReflectKeepCap(new Uint8Array(items), capacity), type);
	}

	return go2jsReflectValue(go2jsReflectKeepCap(items, capacity), type);
}

// go2jsReflectAppend gives back a slice with the values added to its end, as
// reflect.Append does. The slice it was given is left as it was, since the
// result is what the program stores back.
function go2jsReflectAppend(slice, ...values) {
	const current = go2jsReflectRead(slice);
	const items = current === null || current === undefined ? [] : Array.from(current);

	for (const value of values) {
		items.push(go2jsReflectUnwrap(go2jsReflectRead(value)));
	}

	const type = slice !== null && slice !== undefined ? slice.t : null;

	if (current instanceof Uint8Array) {
		return go2jsReflectValue(new Uint8Array(items), type);
	}

	return go2jsReflectValue(items, type);
}

// go2jsReflectAppendSlice is Append for every element of a second slice.
function go2jsReflectAppendSlice(slice, tail) {
	const more = go2jsReflectRead(tail);

	return go2jsReflectAppend(slice, ...(more === null || more === undefined ? [] : Array.from(more)));
}

// go2jsReflectSwapper answers a function that swaps two elements of the slice,
// which is what sort.Slice is built on.
function go2jsReflectSwapper(slice) {
	const items = go2jsReflectRead(go2jsReflectValueOf(slice));

	return function*(i, j) {
		if (items === null || items === undefined || i < 0 || j < 0 || i >= items.length || j >= items.length) {
			go2jsPanic("reflect: slice index out of range");
		}

		const held = items[i];
		items[i] = items[j];
		items[j] = held;
	};
}

// go2jsReflectCopy copies as many elements as both slices have room for and
// answers how many that was.
function go2jsReflectCopy(destination, source) {
	const to = go2jsReflectRead(destination);
	const from = go2jsReflectRead(source);

	if (to === null || to === undefined || from === null || from === undefined) {
		return 0;
	}

	const count = Math.min(to.length, from.length);

	for (let i = 0; i < count; i++) {
		to[i] = from[i];
	}

	return count;
}

// go2jsReflectKeepCap records the capacity a slice was made with. A slice is a
// plain list, whose length is all it can say for itself, so a capacity past the
// length is kept beside it for Cap to report.
function go2jsReflectKeepCap(list, capacity) {
	const wanted = typeof capacity === "number" && capacity > list.length ? capacity : list.length;

	Object.defineProperty(list, "__go2js_cap", {
		value: wanted,
		writable: true,
		configurable: true,
		enumerable: false
	});

	return list;
}

// go2jsReflectIsByteType reports whether a type is a byte or a uint8, which are
// the same type in Go under two names.
function go2jsReflectIsByteType(type) {
	return type !== null && type !== undefined && (type.kind === "uint8" || type.name === "byte" || type.name === "uint8");
}

// go2jsReflectMakeMap builds a map of the type it was given, which starts out
// empty. A size is taken as a hint and does not change what the map holds.
function go2jsReflectMakeMap(type) {
	const map = new go2jsNativeMap();

	// A map built by reflect has no class to name it, so it carries the name
	// of its type itself. A program reads that name back when the map reaches
	// an interface and is asked what it is, and a map of an unnamed type would
	// otherwise be guessed from whatever happened to be put in it first.
	if (type !== null && type !== undefined) {
		const name = go2jsReflectTypeString(type);

		if (typeof name === "string" && name !== "") {
			go2jsMapTyped(name, map);
		}
	}

	return go2jsReflectValue(map, type);
}

// go2jsReflectMapZero is the zero value a missing map field reads as, which is
// an empty map rather than nothing at all.
function go2jsReflectMapZero(type) {
	return go2jsReflectValue(new go2jsNativeMap(), type);
}

// go2jsReflectArrayOf reports the array of a length over an element type, which
// is the type reflect.ArrayOf builds. The length is kept on the descriptor
// because Len is the only thing that tells one array from another.
function go2jsReflectArrayOf(length, element) {
	// An array built from an element type is never a named type, so it carries
	// no methods of its own, whatever the element carries.
	return go2jsReflectType("array", "", element, null, [], length);
}

// go2jsReflectSliceOf reports the slice of an element type, which is the type
// reflect.SliceOf builds. A slice of a byte is the same slice under the other
// name, and it is written into as bytes, so it is one here too.
function go2jsReflectSliceOf(element) {
	// A slice built from an element type is never a named type, so it carries no
	// methods of its own.
	return go2jsReflectType("slice", "", element, null, []);
}

// go2jsReflectMapOf reports the map of a key and an element type, which is the
// type reflect.MapOf builds.
function go2jsReflectMapOf(key, element) {
	// A map built from a key and an element type is never a named type, so it
	// carries no methods of its own.
	return go2jsReflectType("map", "", element, key, []);
}

// go2jsReflectTypeLen reports the length of a type, which is the one kind of
// type that has a length of its own rather than one that was handed to it. A
// type is not a value, so a slice or a string has none to report either.
function go2jsReflectTypeLen(receiver) {
	const type = go2jsReflectValueType(receiver);

	if (type.kind !== "array" || typeof type.len !== "number") {
		throw new TypeError("reflect: Len of non-array type " + go2jsReflectTypeString(type));
	}

	return type.len;
}

// go2jsReflectLazyList gives a descriptor a list it has to go and look up, and
// works it out the first time something reads it. The list is kept once it has
// been found, and a lookup that finds nothing is left to be tried again, which
// is what lets a descriptor be written out before the registrations it reads.
function go2jsReflectLazyList(target, name, lookup) {
	let value = null;
	let found = false;

	Object.defineProperty(target, name, {
		get: function() {
			if (!found) {
				const listed = lookup(target);

				if (listed !== null && listed !== undefined) {
					value = listed;
					found = true;
				}
			}

			return found ? value : null;
		},
		set: function(next) {
			value = next;
			found = true;
		},
		enumerable: true,
		configurable: true
	});
}

function go2jsReflectType(go2jsKind, go2jsName, go2jsElem, go2jsKey, go2jsMethods, go2jsLen, go2jsOuts, go2jsVariadic, go2jsIns, go2jsPkgPath, go2jsLiteral, go2jsMethodTypes, go2jsFields) {
	const type = {
		__go2js_reflectType: true,
		kind: go2jsKind,
		name: go2jsName || "",
		elem: go2jsElem || null,
		key: go2jsKey || null,
		methods: go2jsMethods || [],
		len: typeof go2jsLen === "number" ? go2jsLen : null,
		pkgPath: typeof go2jsPkgPath === "string" ? go2jsPkgPath : "",
		literal: typeof go2jsLiteral === "string" ? go2jsLiteral : "",
		methodTypes: go2jsMethodTypes !== null && go2jsMethodTypes !== undefined ? go2jsMethodTypes : null,
		// A function type carries what it takes and what it hands back as the
		// types of each, and whether it takes a trailing run of arguments,
		// because reflect has to answer for every one of them. The types are
		// descriptors of their own, so a program that asks about one gets a type
		// it can go on asking about.
		ins: Array.isArray(go2jsIns) ? go2jsIns : null,
		outs: Array.isArray(go2jsOuts) ? go2jsOuts : [],
		variadic: go2jsVariadic === true
	};

	// A descriptor is usually written out at the top of the generated program,
	// which is above the registrations that say what a named type is made of, so
	// what a descriptor needs to know about a named type is looked up when it is
	// wanted rather than when it is written. A lookup that comes back with
	// nothing is tried again rather than remembered, because the registration it
	// was looking for has yet to run.
	if (go2jsKind === "struct") {
		if (Array.isArray(go2jsFields)) {
			Object.defineProperty(type, "fields", {value: go2jsFields, writable: true, configurable: true, enumerable: true});
		} else {
			go2jsReflectLazyList(type, "fields", function(go2jsType) {
				return go2jsReflectFieldsOfName(go2jsReflectTypeLookupName(go2jsType));
			});
		}
	}

	if (!Array.isArray(go2jsMethods) || go2jsMethods.length === 0) {
		go2jsReflectLazyList(type, "methods", go2jsReflectMethodsForType);
	}

	// A type writes itself as the name it has, so a program that prints one, or
	// hands it to a verb that takes a string, is given that name rather than the
	// parts of the descriptor. It is kept out of the way of the fields the
	// descriptor is read for, which are its own.
	Object.defineProperty(type, "String", {
		value: () => go2jsReflectTypeString(type),
		enumerable: false,
		writable: true,
		configurable: true
	});

	// A program may hold a type behind an interface of its own that names one of
	// the methods of reflect.Type, so the descriptor answers a call made on it.
	Object.setPrototypeOf(type, go2jsReflectTypePrototype());

	return type;
}

let go2jsReflectTypeProtoCache = null;

function go2jsReflectTypePrototype() {
	if (go2jsReflectTypeProtoCache === null) {
		go2jsReflectTypeProtoCache = {};

		for (const name of Object.keys(go2jsReflectTypeMethods)) {
			const fn = go2jsReflectTypeMethods[name];

			Object.defineProperty(go2jsReflectTypeProtoCache, name, {
				value: function(...args) {
					return go2jsCallNow(fn, null, [this, ...args]);
				},
				enumerable: false,
				writable: true,
				configurable: true
			});
		}
	}

	return go2jsReflectTypeProtoCache;
}

// go2jsReflectMethodsOf reports the method set a type descriptor carries. It is
// what Implements compares, so a type that never went through the emitter and
// was read off a value instead has an empty set of them.
function go2jsReflectMethodsOf(type) {
	if (type === null || type === undefined || !Array.isArray(type.methods)) {
		return [];
	}

	return type.methods;
}

// go2jsReflectPtrTo reports the pointer to a type, the way reflect.PtrTo does.
// A pointer type has no name of its own, and every method of the type it points
// at is in its method set, so the methods travel across unchanged.
function go2jsReflectPtrTo(type) {
	// A pointer reaches every method of the type it points at, including the
	// ones declared with a pointer receiver, so the whole set is taken rather
	// than the value set the element may carry on its own.
	const methods = type !== null && type !== undefined && type.name !== ""
		? go2jsReflectMethodsOfName(type.name)
		: go2jsReflectMethodsOf(type);

	return go2jsReflectType("ptr", "", type, null, methods.length === 0 ? go2jsReflectMethodsOf(type) : methods);
}

// go2jsReflectTypeImplements reports whether a type carries every method an
// interface asks for, with the signature the interface asks for. A method of the
// same name that takes or returns something else does not implement it, so the
// signatures the emitter recorded are compared wherever they are known.
function go2jsReflectTypeImplements(type, iface) {
	const wanted = go2jsReflectMethodsOf(iface);

	if (wanted.length === 0) {
		// Every type answers an interface that asks for nothing.
		return true;
	}

	const have = go2jsReflectMethodsOf(type);
	const wantedTypes = iface !== null && iface !== undefined ? iface.methodTypes : null;

	return wanted.every((name) => {
		if (have.indexOf(name) < 0) {
			return false;
		}

		const expected = wantedTypes !== null && wantedTypes !== undefined && typeof wantedTypes[name] === "string"
			? wantedTypes[name]
			: "";

		if (expected === "") {
			return true;
		}

		const found = go2jsReflectFindMethod(type, name);

		if (found === null) {
			return true;
		}

		const signatures = go2jsMethodSignatures[found.key];
		const actual = signatures !== undefined && typeof signatures[0] === "string" ? signatures[0] : "";

		return actual === "" || actual === expected;
	});
}

function go2jsReflectTypeKind(value) {
	if (value === null || value === undefined) {
		return "invalid";
	}

	if (typeof value === "boolean") {
		return "bool";
	}

	if (typeof value === "string") {
		return "string";
	}

	if (typeof value === "number") {
		return Number.isInteger(value) ? "int" : "float64";
	}

	if (typeof value === "function") {
		return "func";
	}

	if (Array.isArray(value)) {
		return "slice";
	}

	// A map is checked before the pointer cell, because go2jsNativeMap builds on
	// Map and so carries the get and set methods a cell is recognised by.
	if (value instanceof go2jsNativeMap) {
		return "map";
	}

	if (go2jsPointerAccessor(value, go2jsPointerGet) && go2jsPointerAccessor(value, go2jsPointerSet)) {
		// A map or a slice that reached reflect by reference is handed over in a
		// cell so that a write reaches the storage its holder owns, and that cell
		// is not a pointer. A real one says so, and only a real one is a pointer.
		if (value.__go2js_pointer !== true) {
			const target = go2jsStripWrappers(value[go2jsPointerGet]());

			if (target instanceof go2jsNativeMap) {
				return "map";
			}

			if (Array.isArray(target)) {
				return "slice";
			}
		}

		return "ptr";
	}

	if (value.__go2js_interface === true) {
		return "interface";
	}

	if (value instanceof Error) {
		return "error";
	}

	if (typeof value === "object") {
		return "struct";
	}

	return "invalid";
}

function go2jsReflectNameOfValue(value) {
	if (value === null || value === undefined) {
		return "";
	}

	if (value instanceof Error) {
		return "error";
	}

	if (Array.isArray(value)) {
		return "";
	}

	if (typeof value === "object" && value.constructor && value.constructor.name &&
		!value.constructor.name.startsWith("go2js")) {
		// Go spells a type with the package it belongs to in front of it, and
		// the emitter recorded that spelling, so it is the one to report. The
		// constructor itself is asked first: two packages may declare a type
		// of the same name, and only the value's own constructor says which.
		return go2jsRegisteredTypeNameOf(value.constructor, value.constructor.name);
	}

	return "";
}

function go2jsReflectTypeOf(value, type) {
	if (type !== null && type !== undefined) {
		return type;
	}

	// A value that came through an interface is wrapped in the type it was
	// given there, and it is the value underneath that says what it is.
	const bare = go2jsStripWrappers(value);

	// A pointer carries the type it points at rather than a name a class can be
	// read from, and reflect has to describe the pointer rather than what it
	// happens to point at, because Elem and String both ask for more than the
	// pointed value alone can say.
	let declared = go2jsNewTypeOf(bare);

	if (declared === "") {
		// A slice or a map carries the name it was declared with, and that name
		// is the only way to know what it holds: an empty list says nothing
		// about its elements, and a sequence of interface values has to be
		// built with an element type of its own.
		declared = go2jsTypeOf(bare);
	}

	if (declared !== "" && declared !== "nil") {
		const named = go2jsReflectTypeFromName(declared);

		if (named !== null) {
			return named;
		}
	}

	const name = go2jsReflectNameOfValue(bare);
	const descriptor = go2jsReflectType(go2jsReflectTypeKind(bare), name, null, null, []);

	// A descriptor read off a value has to say which fields the value has, or
	// NumField and Field have nothing to answer with, because nothing else about
	// the descriptor names them. The emitter's list is the one to believe, and
	// the value settles it when the type is not one the emitter described.
	if (descriptor.kind === "struct" && !Array.isArray(descriptor.fields)) {
		descriptor.fields = go2jsReflectFieldDescriptorsOf(bare);
	}

	return descriptor;
}

// go2jsReflectTypeFromName builds a type descriptor from the name of a type. A
// value that reached reflect through an interface carries the name of what it
// holds, and a name written out in full says what the type is where reading it
// back off the value does not, because a pointer cell, an empty map, and an
// untyped nil all say nothing at all about what they hold. The empty interface
// says nothing either way here, because what a value passed as one turned out
// to be is said by the value and not by the interface it passed through.
function go2jsReflectTypeFromName(name) {
	if (typeof name !== "string") {
		return null;
	}

	if (go2jsIsInterfaceTypeName(name.trim())) {
		return null;
	}

	return go2jsReflectDeclaredType(name);
}

// go2jsReflectDeclaredType builds a descriptor for a type the program said out
// loud, which is the static type of a field rather than the type of a value.
// The empty interface is a type here rather than the absence of one, because a
// field of interface type is an interface whatever it happens to be holding.
function go2jsReflectDeclaredType(name) {
	if (typeof name !== "string") {
		return null;
	}

	const text = name.trim();

	if (text === "") {
		return null;
	}

	if (go2jsIsInterfaceTypeName(text)) {
		return go2jsReflectType("interface", "", null, null, []);
	}

	if (text[0] === "*") {
		const elem = go2jsReflectDeclaredType(text.slice(1));

		return elem === null ? null : go2jsReflectType("ptr", "", elem, null, go2jsReflectMethodsOfName(text));
	}

	if (text.startsWith("[]")) {
		const elem = go2jsReflectDeclaredType(text.slice(2));

		return elem === null ? null : go2jsReflectType("slice", "", elem, null, []);
	}

	if (text[0] === "[") {
		const end = text.indexOf("]");
		const length = Number(text.slice(1, end));

		if (end > 1 && Number.isInteger(length) && length >= 0) {
			const elem = go2jsReflectDeclaredType(text.slice(end + 1));

			return elem === null ? null : go2jsReflectType("array", "", elem, null, [], length);
		}
	}

	if (text.startsWith("map[")) {
		const end = text.indexOf("]");

		if (end > 4) {
			const key = go2jsReflectDeclaredType(text.slice(4, end));
			const elem = go2jsReflectDeclaredType(text.slice(end + 1));

			if (key !== null && elem !== null) {
				return go2jsReflectType("map", "", elem, key, []);
			}
		}
	}

	if (text.startsWith("chan ")) {
		const elem = go2jsReflectDeclaredType(text.slice(5));

		return elem === null ? null : go2jsReflectType("chan", "", elem, null, []);
	}

	if (text.startsWith("func(") && text.endsWith(")")) {
		return go2jsReflectType("func", "", null, null, []);
	}

	if (typeof go2jsReflectBasicTypes[text] === "string") {
		return go2jsReflectType(go2jsReflectBasicTypes[text], text, null, null, []);
	}

	// A name that is not a type written out in full is the name of a named
	// type, and what kind of type it is was recorded when the program said so.
	// The name is kept whole, package and all, because two packages may declare
	// a type of the same name and reflect spells a type with its package.
	if (/^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$/.test(text)) {
		const short = text.slice(text.lastIndexOf(".") + 1);
		const literal = text.indexOf(".") > 0 ? text : "";
		const pkgPath = typeof go2jsTypePkgPaths[text] === "string" ? go2jsTypePkgPaths[text] : "";
		return go2jsReflectType(go2jsReflectTypeKindOfName(text), short, null, null, [], null, [], false, null, pkgPath, literal, null, null);
	}

	return null;
}

// go2jsReflectFieldTypeOf builds the type a struct says one of its fields is.
// The kind is there to fall back on, because a type written out in full says
// more than the kind does and a name the emitter never described leaves the
// kind as the only thing left to go by.
function go2jsReflectFieldTypeOf(described) {
	if (described === null || described === undefined) {
		return null;
	}

	// A type built by StructOf travels as a descriptor rather than as a name,
	// because there is no declared name to look it up by.
	if (described.__reflectType !== null && described.__reflectType !== undefined &&
		described.__reflectType.__go2js_reflectType === true) {
		return described.__reflectType;
	}

	const kind = typeof described.Kind === "string" && described.Kind !== "" ? described.Kind : "";

	// A struct written out in place has no name to look its fields up by, so the
	// field carried them along.
	if (kind === "struct" && Array.isArray(described.Fields)) {
		const anonymous = go2jsReflectType("struct", "", null, null, []);

		Object.defineProperty(anonymous, "fields", {value: described.Fields, writable: true, configurable: true, enumerable: true});
		Object.defineProperty(anonymous, "literal", {value: described.Type, writable: true, configurable: true, enumerable: false});

		return anonymous;
	}

	const declared = go2jsReflectDeclaredType(described.Type);

	if (declared !== null) {
		// The kind recorded beside the type is the one the program said, and it
		// settles a name that was registered without saying what kind of type it
		// is, which is what a named interface comes down to: it has a name and a
		// method set, and nothing that says whether it is a struct or a slice.
		if (declared.kind === "invalid" && kind !== "" && kind !== "invalid") {
			declared.kind = kind;
		}

		return declared;
	}

	return kind !== "" && kind !== "invalid" ? go2jsReflectType(kind, "", null, null, []) : null;
}

// go2jsReflectMethodsOfName looks up the method set the emitter recorded for a
// named type. A type that was read off a value rather than off the program has
// to be told what it can do, because nothing else about it says.
function go2jsReflectMethodsOfName(name) {
	if (typeof name !== "string" || name === "") {
		return [];
	}

	const short = name.slice(name.lastIndexOf(".") + 1);

	for (const registered of Object.keys(go2jsMethodSets)) {
		if (registered === name || registered.slice(registered.lastIndexOf(".") + 1) === short) {
			return go2jsMethodSets[registered];
		}
	}

	return [];
}

// go2jsReflectValueMethodsOfName looks up the methods a value of a named type
// carries, which is the ones declared with a value receiver. A type that never
// registered a value set is one the emitter did not describe, so the whole set
// is the best that can be said of it.
function go2jsReflectValueMethodsOfName(name) {
	if (typeof name !== "string" || name === "") {
		return [];
	}

	const short = name.slice(name.lastIndexOf(".") + 1);

	for (const registered of Object.keys(go2jsValueMethodSets)) {
		if (registered === name || registered.slice(registered.lastIndexOf(".") + 1) === short) {
			return go2jsValueMethodSets[registered];
		}
	}

	return go2jsReflectMethodsOfName(name);
}

// go2jsReflectMethodsForType reports the method set a type descriptor carries,
// which is the whole set for a pointer and the value set for everything else,
// because a pointer reaches every method of the type it points at and a value
// reaches only the ones declared with a value receiver.
function go2jsReflectMethodsForType(type) {
	if (type === null || type === undefined) {
		return [];
	}

	const name = go2jsReflectTypeLookupName(type);
	if (type.kind === "ptr") {
		return go2jsReflectMethodsOfName(name);
	}

	return go2jsReflectValueMethodsOfName(name);
}

// go2jsReflectClassOfName reports the class a name was registered for. A name
// is looked up whole first and then by the last part of it, because a descriptor
// read off a value holds the bare name while the registry is keyed by the
// qualified one.
function go2jsReflectClassOfName(name) {
	if (typeof name !== "string" || name === "") {
		return null;
	}

	if (typeof go2jsTypeNames[name] === "function") {
		return go2jsTypeNames[name];
	}

	const short = name.slice(name.lastIndexOf(".") + 1);

	for (const registered of Object.keys(go2jsTypeNames)) {
		if (registered.slice(registered.lastIndexOf(".") + 1) === short) {
			return go2jsTypeNames[registered];
		}
	}

	return null;
}

// go2jsReflectTypeKindsOfName reports the kind a name was registered under. A
// name is looked up whole first and then by the last part of it, which is the
// same way a method set is found, so both agree on which type a name means.
function go2jsReflectTypeKindOfName(name) {
	if (typeof name !== "string" || name === "") {
		return "invalid";
	}

	if (typeof go2jsTypeKinds[name] === "string") {
		return go2jsTypeKinds[name];
	}

	const short = name.slice(name.lastIndexOf(".") + 1);

	for (const registered of Object.keys(go2jsTypeKinds)) {
		if (registered.slice(registered.lastIndexOf(".") + 1) === short) {
			return go2jsTypeKinds[registered];
		}
	}

	return "invalid";
}

// go2jsReflectTypeLookupName returns the registry key for a type descriptor.
// Registries are keyed by qualified Go name like "pkg.Type".
function go2jsReflectTypeLookupName(typeOrName) {
	if (typeOrName !== null && typeOrName !== undefined && typeof typeOrName === "object") {
		if (typeof typeOrName.literal === "string" && typeOrName.literal !== "" && typeOrName.literal.indexOf(".") > 0 && !typeOrName.literal.startsWith("*") && !typeOrName.literal.startsWith("[") && !typeOrName.literal.startsWith("map[")) {
			return typeOrName.literal;
		}
		const name = typeof typeOrName.name === "string" ? typeOrName.name : "";
		const pkgPath = typeof typeOrName.pkgPath === "string" ? typeOrName.pkgPath : "";
		if (name !== "" && pkgPath !== "") {
			const shortPkg = pkgPath.slice(pkgPath.lastIndexOf("/") + 1);
			return shortPkg + "." + name;
		}
		return name;
	}
	return typeof typeOrName === "string" ? typeOrName : "";
}

// go2jsReflectFieldsOfName reports the field names a name was registered with,
// looked up the way the method set is.
function go2jsReflectFieldsOfName(name) {
	if (typeof name !== "string" || name === "") {
		return null;
	}

	if (Array.isArray(go2jsStructFields[name])) {
		return go2jsStructFields[name];
	}

	const short = name.slice(name.lastIndexOf(".") + 1);

	for (const registered of Object.keys(go2jsStructFields)) {
		if (registered.slice(registered.lastIndexOf(".") + 1) === short) {
			return go2jsStructFields[registered];
		}
	}

	return null;
}

// go2jsReflectFieldNamesOf reduces a list of field descriptors to the names
// alone, which is what a program that only counts or indexes fields needs.
function go2jsReflectFieldNamesOf(fields) {
	return fields.map((field) => (typeof field === "string" ? field : field.Name));
}

// go2jsReflectFieldDescriptorsOf describes the fields of a value the way the
// emitter described the type they belong to, falling back on what the value
// itself carries for a type the emitter said nothing about.
function go2jsReflectFieldDescriptorsOf(value) {
	const names = go2jsReflectStructFieldNames(value);

	return names.map((name) => ({Name: name, Tag: "", PkgPath: "", Anonymous: false}));
}

// go2jsReflectBasicTypes is the set of type names that are written out the
// same way everywhere they appear, so a name is read as the kind it names.
const go2jsReflectBasicTypes = {
	bool: "bool",
	string: "string",
	int: "int",
	int8: "int8",
	int16: "int16",
	int32: "int32",
	int64: "int64",
	uint: "uint",
	uint8: "uint8",
	uint16: "uint16",
	uint32: "uint32",
	uint64: "uint64",
	uintptr: "uintptr",
	float32: "float32",
	float64: "float64",
	complex64: "complex64",
	complex128: "complex128",
	byte: "uint8",
	rune: "int32"
};

function go2jsReflectValue(value, type) {
	return {__go2js_reflectValue: true, v: value, t: type || null};
}

// go2jsReflectRead returns the current storage of a value. An addressable value
// reads through its getter, so a write made by Set is visible to the readers.
function go2jsReflectRead(receiver) {
	if (!go2jsReflectValueBox(receiver)) {
		return receiver;
	}

	// A reflect box carries its own get and set, which are plain methods on a plain
// object rather than the accessors of a pointer, so they are called by name.
	if (typeof receiver.get === "function") {
		return receiver.get();
	}

	return receiver.v;
}

// go2jsReflectAddressable wraps a New cell so that writes to it reach the
// storage the cell points at, which is how a pointer to a value behaves.
function go2jsReflectAddressable(cell, type) {
	return {
		__go2js_reflectValue: true,
		v: cell.target,
		t: type || null,
		get: function() {
			return cell.target;
		},
		set: function(next) {
			cell.target = next;
		}
	};
}

function go2jsReflectValueOf(value, type) {
	// A value that came through an interface still holds the value it was given,
	// and reflect describes that value rather than the interface it passed
	// through, which is what the type it was wrapped with says.
	if (type === null || type === undefined) {
		if (value !== null && value !== undefined && value.__go2js_interface === true && value.value !== value) {
			// The interface was given the name of what it holds, and a name
			// written out in full describes the type where the value it wraps
			// cannot: a pointer cell and a nil map both say nothing at all.
			const named = go2jsReflectTypeFromName(value.type);

			return go2jsReflectValue(value.value, named !== null ? named : go2jsReflectTypeOf(value.value));
		}
	}

	return go2jsReflectValue(value, go2jsReflectTypeOf(value, type));
}

function go2jsReflectValueBox(value) {
	return value !== null && value !== undefined && value.__go2js_reflectValue === true;
}

function go2jsReflectUnwrap(value) {
	if (!go2jsReflectValueBox(value)) {
		return value;
	}

	// A box standing over a slot holds the value as it stood when the box was
	// made, and a write through that box can have moved it since, so the getter
	// is asked when there is one. What is left is the value of a box that is not
	// standing over a slot at all, which is all a box over a plain value has.
	return typeof value.get === "function" ? value.get() : value.v;
}

function go2jsReflectValueOfBox(value) {
	return go2jsReflectValueBox(value) ? value : go2jsReflectValueOf(value);
}

function go2jsReflectKind(receiver) {
	// Kind is shared by reflect.Type and reflect.Value, and a type descriptor
	// already carries its kind.
	if (receiver !== null && receiver !== undefined && receiver.__go2js_reflectType === true) {
		return receiver.kind;
	}

	if (!go2jsReflectValueBox(receiver)) {
		return go2jsReflectTypeKind(receiver);
	}

	if (receiver.t !== null && receiver.t !== undefined) {
		return receiver.t.kind;
	}

	return go2jsReflectTypeKind(receiver.v);
}

// go2jsReflectKindName is reflect.Kind's own String, which is the kind's name.
// A kind is kept as that name, so the method has only to hand it back.
function go2jsReflectKindName(kind) {
	return String(kind);
}

function go2jsReflectValueType(receiver) {
	// A type descriptor is already a type, so deriving one from it would only
	// describe the descriptor object itself.
	if (receiver !== null && receiver !== undefined && receiver.__go2js_reflectType === true) {
		return receiver;
	}

	if (!go2jsReflectValueBox(receiver)) {
		return go2jsReflectTypeOf(receiver);
	}

	if (receiver.t !== null && receiver.t !== undefined) {
		return receiver.t;
	}

	return go2jsReflectTypeOf(receiver.v);
}



// go2jsRegisteredTypeName finds the registered spelling of a bare type name.
// The first package to register a type of that name wins, which is the only
// answer a bare name has; a caller holding the constructor asks for more.
function go2jsRegisteredTypeName(name) {
	for (const registered of Object.keys(go2jsTypeNames)) {
		const short = registered.slice(registered.lastIndexOf(".") + 1);

		if (short === name) {
			return registered;
		}
	}

	return name;
}

// go2jsRegisteredTypeNameOf is go2jsRegisteredTypeName for a value whose
// constructor is known. Two packages may each declare a type called Config,
// and the constructor says which of them the value belongs to.
function go2jsRegisteredTypeNameOf(constructor, name) {
	if (constructor !== null && constructor !== undefined) {
		const registered = go2jsTypeNamesByConstructor.get(constructor);

		if (typeof registered === "string" && registered !== "") {
			return registered;
		}
	}

	return go2jsRegisteredTypeName(name);
}

// go2jsReflectStructFieldNames lists the fields of a struct value in
// declaration order, which is the order reflect reports them in.
function go2jsReflectStructFieldNames(value) {
	if (value === null || value === undefined || typeof value !== "object") {
		return [];
	}

	if (value.__go2js_reflectValue === true) {
		return go2jsReflectStructFieldNames(value.v);
	}

	if (value.__go2js_reflectNew === true) {
		return go2jsReflectStructFieldNames(value.target);
	}

	const ctor = value.constructor;

	if (ctor && typeof ctor.name === "string") {
		// The emitter records the fields of every type it emits, which is the
		// list reflect has to report even for a value that has none of them set.
		const registered = go2jsStructFields[go2jsRegisteredTypeNameOf(ctor, ctor.name)];

		if (Array.isArray(registered)) {
			return go2jsReflectFieldNamesOf(registered);
		}

		const fields = go2jsStructFormats[go2jsRegisteredTypeNameOf(ctor, ctor.name)];

		if (Array.isArray(fields)) {
			return fields.map((field) => (typeof field === "string" ? field : field.name));
		}
	}

	return Object.keys(value);
}

function go2jsReflectFieldAt(value, index) {
	// A Value box, a New box and a bare struct all stand for the same storage,
	// so the field list is read through whichever wrapper is present.
	let target = value;

	if (target !== null && target !== undefined && target.__go2js_reflectValue === true) {
		target = target.v;
	}

	if (go2jsReflectIsNewBox(target)) {
		target = target.target;
	}

	const names = go2jsReflectStructFieldNames(target);

	if (index < 0 || index >= names.length) {
		throw new RangeError("reflect: Field index out of range");
	}

	// A field is reached through a getter and a setter so that Set on it writes
	// into the storage the caller owns, the way a Go pointer to a field does.
	const slot = names[index];
	const key = go2jsFieldKey(slot);

	return {
		name: slot,
		value: target[key],
		get: function() {
			return target[key];
		},
		set: function(next) {
			target[key] = next;
		}
	};
}

function go2jsReflectValueNumField(receiver) {
	// The wrappers a value travels through are not fields of it, so the count
	// has to be taken from the value itself, the same way the type of it is.
	return go2jsReflectStructFieldNames(go2jsStripWrappers(go2jsReflectUnwrap(receiver))).length;
}

// go2jsReflectFieldTypeAt reports the type a struct's own descriptor says one
// of its fields is, and reports nothing at all for a struct the emitter never
// described, which is a value whose type was read off it rather than off the
// program.
function go2jsReflectFieldTypeAt(receiver, index) {
	if (!go2jsReflectValueBox(receiver)) {
		return null;
	}

	const fields = receiver.t !== null && receiver.t !== undefined ? receiver.t.fields : null;

	if (!Array.isArray(fields) || index < 0 || index >= fields.length) {
		return null;
	}

	return go2jsReflectFieldTypeOf(fields[index]);
}

function go2jsReflectValueField(receiver, index) {
	// The field is one of the value's own, so the wrappers it travelled through
	// are stepped over rather than read as fields of their own.
	const field = go2jsReflectFieldAt(go2jsStripWrappers(go2jsReflectUnwrap(receiver)), index);

	// A field is the type its own struct says it is, and the value standing in
	// it says nothing at all when that value is the zero of a type that reads
	// as nothing, which is what a nil slice and a nil map both are. So the type
	// the struct declared is asked first, and the value settles it only for a
	// struct that was described by no type of its own.
	const type = go2jsReflectFieldTypeAt(receiver, index) || go2jsReflectTypeOf(field.value);
	const fields = receiver.t !== null && receiver.t !== undefined ? receiver.t.fields : null;
	const described = Array.isArray(fields) && index >= 0 && index < fields.length ? fields[index] : null;
	const unexported = described !== null && described !== undefined && typeof described === "object" &&
		typeof described.PkgPath === "string" && described.PkgPath !== "";

	// A field is addressable only when the struct it was read from is. A field
	// of a plain struct value has nowhere to write back to, so it keeps a getter
	// but no setter, which is what makes CanAddr and CanSet answer false.
	const value = {
		__go2js_reflectValue: true,
		__go2js_reflectUnexported: unexported,
		get: field.get,
		v: field.value,
		t: type
	};

	if (go2jsReflectValueCanAddr(receiver)) {
		value.set = field.set;
	}

	return value;
}

// go2jsReflectValueFieldByIndex follows a path of field indexes down through
// nested structs, which is how a field promoted from an embedded struct is
// reached. Each step keeps the getter and setter of the one before it, so a
// write to the field at the end reaches the storage the caller owns.
function go2jsReflectValueFieldByIndex(receiver, index) {
	if (!Array.isArray(index)) {
		throw new TypeError("reflect: FieldByIndex of non-slice index");
	}

	let current = receiver;

	for (const at of index) {
		current = go2jsReflectValueField(current, at);
	}

	return current;
}

// go2jsReflectValueFieldByName looks a struct field up by name on a value,
// reaching the fields of an embedded struct as Go does, which is the field as a
// value, and the zero Value when the struct carried none of that name.
function go2jsReflectValueFieldByName(receiver, name) {
	const found = go2jsReflectTypeFieldByName(go2jsReflectValueType(receiver), name);

	if (found[1] !== true) {
		return go2jsReflectValue(undefined, go2jsReflectType("invalid", "", null, null, []));
	}

	return go2jsReflectValueFieldByIndex(receiver, found[0].Index);
}

function go2jsReflectValueIndex(receiver, index) {
	const target = go2jsReflectRead(receiver);
	const at = Math.trunc(Number(index));

	// A string is indexed by bytes rather than by the code units the runtime
	// stores it as, and an element of one is the unsigned byte at that place.
	if (typeof target === "string") {
		const bytes = go2jsStringToBytes(target);

		if (at < 0 || at >= bytes.length) {
			go2jsPanic("reflect: string index out of range");
		}

		return go2jsReflectValue(bytes[at], go2jsReflectType("uint8", "uint8", null, null, []));
	}

	// An element of a slice or an array is reached by way of the container it
	// stands in, so a write to it goes back the same way. A box holding only the
	// element would be a copy, and a program could write to it all afternoon
	// without the container ever hearing of it, which is the one thing an
	// element of a slice in Go is not.
	if (target === null || target === undefined || typeof target !== "object") {
		const at2 = target !== null && target !== undefined && target[at] !== undefined ? target[at] : target.at(at);

		return go2jsReflectValue(at2, go2jsReflectTypeOf(at2));
	}

	// An element of a slice view is not a place in the array the view was cut
	// from, because the view is a run of elements handed back on its own. The
	// element is therefore written by putting the run back with the element
	// changed, which is the only way through to the storage behind it.
	if (receiver !== null && receiver !== undefined && receiver.__go2js_sliceView === true) {
		const elementOf = receiver.t !== null && receiver.t !== undefined ? go2jsReflectElem(receiver.t) : null;

		return {
			__go2js_reflectValue: true,
			get: function() {
				return go2jsReflectRead(receiver)[at];
			},
			set: function(next) {
				const whole = go2jsReflectRead(receiver).slice();

				whole[at] = next;
				receiver.set(whole);
			},
			v: target[at],
			t: elementOf !== null ? elementOf : go2jsReflectTypeOf(target[at])
		};
	}

	// The container says what its elements are, and the element says what it is
	// holding, which is nothing at all when the element is the zero of a type
	// that reads as nothing.
	const element = receiver !== null && receiver !== undefined && receiver.t !== null && receiver.t !== undefined
		? go2jsReflectElem(receiver.t)
		: null;

	return {
		__go2js_reflectValue: true,
		get: function() {
			return target[at];
		},
		set: function(next) {
			target[at] = next;
		},
		v: target[at],
		t: element !== null ? element : go2jsReflectTypeOf(target[at])
	};
}

// go2jsReflectValueNumMethod reports how many methods a value can call, which
// is the whole set for a pointer and the value set for everything else, because
// a value cannot call a method declared with a pointer receiver.
function go2jsReflectValueNumMethod(receiver) {
	return go2jsReflectMethodsOf(go2jsReflectValueType(receiver)).length;
}

// go2jsReflectValueMethod reports one method of a value by index, as a bound
// method value that can be called, which is what Go hands back rather than a
// bare name.
function go2jsReflectValueMethod(receiver, index) {
	const methods = go2jsReflectMethodsOf(go2jsReflectValueType(receiver));
	const at = Math.trunc(Number(index));

	if (at < 0 || at >= methods.length) {
		throw new RangeError("reflect: Method index out of range");
	}

	return go2jsReflectBoundMethod(receiver, methods[at]);
}

// go2jsReflectMethodKeys lists the keys a method of a value could be recorded
// under. A method declared with a pointer receiver rides under a star, and a
// pointer reaches value methods too, so both spellings are tried.
function go2jsReflectMethodKeys(type, name) {
	const owner = type !== null && type !== undefined && type.kind === "ptr" && type.elem !== null ? type.elem : type;
	const bare = owner !== null && owner !== undefined ? owner.name : "";

	if (typeof bare !== "string" || bare === "") {
		return [];
	}

	return ["*" + bare + "." + name, bare + "." + name];
}

// go2jsReflectBoundMethod binds a method to the value it was reached on, which
// is the value a program then calls. A method the table never recorded cannot
// be called, and comes back as a value that reads as invalid.
function go2jsReflectBoundMethod(receiver, name) {
	const value = go2jsReflectRead(receiver);
	const keys = go2jsReflectMethodKeys(go2jsReflectValueType(receiver), name);

	for (const key of keys) {
		const fn = go2jsMethodTable[key];

		if (typeof fn === "function") {
			const results = typeof go2jsMethodResults[key] === "number" ? go2jsMethodResults[key] : null;

			return {
				__go2js_reflectValue: true,
				v: {
					__go2js_callable: true,
					__go2js_callable_results: results,
					__go2js_callable_value: (...args) => go2jsCallNow(fn, null, [value, ...args]),
					__go2js_signature: go2jsMethodSignatures[key] !== undefined ? go2jsMethodSignatures[key][0] : null
				},
				// A method is a function, and its type carries how many results it
				// hands back so a call boxes the right number of them.
				t: go2jsReflectType("func", "", null, null, [], null, results === null ? 1 : results, false)
			};
		}
	}

	return go2jsReflectValue(undefined, go2jsReflectType("invalid", "", null, null, []));
}

// go2jsReflectBoxResults wraps what a call handed back into the slice of Values
// Go returns. A call with no results boxes nothing, a call with one result boxes
// it whole, and a call with more than one has to take them apart, because the
// runtime hands several results over as a run rather than as one value.
function go2jsReflectBoxResults(results, raw) {
	if (results === 0) {
		return [];
	}

	if (results === null || results === 1) {
		return [go2jsReflectValue(raw, go2jsReflectTypeOf(raw))];
	}

	const tuple = Array.isArray(raw) ? raw : [];

	return tuple.map((item) => go2jsReflectValue(item, go2jsReflectTypeOf(item)));
}

function go2jsReflectValueIsValid(receiver) {
	if (!go2jsReflectValueBox(receiver)) {
		return receiver !== null && receiver !== undefined;
	}

	if (receiver.v !== null && receiver.v !== undefined) {
		return true;
	}

	// A nil slice, map, pointer or interface held in a field is still a value of
	// its type, however much the zero of it reads as nothing. Only a box that
	// names no type, or the invalid one, is the zero Value.
	return receiver.v === null && receiver.t !== null && receiver.t !== undefined &&
		receiver.t.kind !== "invalid";
}

function go2jsReflectValueCanSet(receiver) {
	// Only a value that stands over storage can be written to, which is the same
	// as being able to have its address taken, and a value read out of an
	// unexported field stays read-only.
	return go2jsReflectValueCanAddr(receiver) && !go2jsReflectValueIsUnexported(receiver);
}

// go2jsReflectValueMapIndex reads an entry of a map. A key the map does not
// hold has no value to answer with, so it answers with the zero Value, which is
// what reflect gives a program that asked for one.
function go2jsReflectValueMapIndex(receiver, key) {
	const target = go2jsReflectRead(receiver);
	const element = receiver !== null && receiver !== undefined && receiver.t !== null && receiver.t !== undefined
		? go2jsReflectElem(receiver.t)
		: null;

	if (target instanceof go2jsNativeMap && go2jsReflectValueIsValid(key)) {
		const at = go2jsReflectUnwrap(go2jsReflectRead(key));
		const found = target.get(at);

		if (found !== undefined) {
			return go2jsReflectValue(found, element || go2jsReflectTypeOf(found));
		}
	}

	// A key the map has no entry for answers the zero Value, which is not valid.
	return go2jsReflectValue(null, go2jsReflectType("invalid", "", null, null, []));
}

// go2jsReflectValueMapKeys lists the keys a map holds, which is every key it
// has an entry for, in the order it holds them.
function go2jsReflectValueMapKeys(receiver) {
	const target = go2jsReflectRead(receiver);
	const element = receiver !== null && receiver !== undefined && receiver.t !== null && receiver.t !== undefined &&
		receiver.t.key !== null && receiver.t.key !== undefined
		? receiver.t.key
		: null;
	const keys = [];

	if (target instanceof go2jsNativeMap) {
		for (const key of target.keys()) {
			keys.push(go2jsReflectValue(key, element || go2jsReflectTypeOf(key)));
		}
	}

	return keys;
}

// go2jsReflectValueMapRange walks a map's entries one at a time, which is what
// MapRange hands back: an iterator whose Next moves to the next entry and whose
// Key and Value read the entry it stands on.
function go2jsReflectValueMapRange(receiver) {
	return go2jsReflectMapIterFrom(receiver);
}

// go2jsReflectMapIterFrom builds the iterator MapRange returns. The map itself
// is kept beside the keys so Reset can start over on the map it was handed.
function go2jsReflectMapIterFrom(receiver) {
	const keys = go2jsReflectValueMapKeys(receiver);
	const iter = {
		__go2js_mapIter: true,
		__go2js_map: receiver,
		__go2js_keys: keys,
		__go2js_at: 0
	};

	Object.defineProperty(iter, "Next", {
		value: function() {
			if (iter.__go2js_at >= iter.__go2js_keys.length) {
				return false;
			}

			iter.__go2js_at++;

			return true;
		},
		writable: true,
		configurable: true
	});

	Object.defineProperty(iter, "Key", {
		value: function() {
			return go2jsReflectMapIterKey(iter);
		},
		writable: true,
		configurable: true
	});

	Object.defineProperty(iter, "Value", {
		value: function() {
			return go2jsReflectMapIterValue(iter);
		},
		writable: true,
		configurable: true
	});

	Object.defineProperty(iter, "Reset", {
		value: function(value) {
			go2jsReflectMapIterReset(iter, value);
		},
		writable: true,
		configurable: true
	});

	return iter;
}

function go2jsReflectMapIterKey(iter) {
	if (iter === null || iter === undefined || iter.__go2js_mapIter !== true) {
		go2jsPanic("reflect: MapIter.Key on invalid iterator");
	}

	const at = iter.__go2js_at - 1;

	if (at < 0 || at >= iter.__go2js_keys.length) {
		go2jsPanic("reflect: MapIter.Key called before Next");
	}

	return iter.__go2js_keys[at];
}

function go2jsReflectMapIterValue(iter) {
	if (iter === null || iter === undefined || iter.__go2js_mapIter !== true) {
		go2jsPanic("reflect: MapIter.Value on invalid iterator");
	}

	return go2jsReflectValueMapIndex(iter.__go2js_map, go2jsReflectMapIterKey(iter));
}

function go2jsReflectMapIterReset(iter, receiver) {
	if (iter === null || iter === undefined || iter.__go2js_mapIter !== true) {
		go2jsPanic("reflect: MapIter.Reset on invalid iterator");
	}

	const target = go2jsReflectRead(receiver);

	if (!(target instanceof go2jsNativeMap)) {
		go2jsPanic("reflect: MapIter.Reset of non-map value");
	}

	iter.__go2js_map = receiver;
	iter.__go2js_keys = go2jsReflectValueMapKeys(receiver);
	iter.__go2js_at = 0;
}

// go2jsReflectValueSetIterKey and go2jsReflectValueSetIterValue copy the entry
// an iterator stands on into a value the program can set. They use Set so the
// same type checks apply as when the key or value was read directly.
function go2jsReflectValueSetIterKey(receiver, iter) {
	go2jsReflectValueSet(receiver, go2jsReflectMapIterKey(iter));
}

function go2jsReflectValueSetIterValue(receiver, iter) {
	go2jsReflectValueSet(receiver, go2jsReflectMapIterValue(iter));
}

// go2jsReflectValueSetMapIndex writes an entry of a map, and a value that is
// not a value at all is the way a program asks for the entry to be removed.
function go2jsReflectValueSetMapIndex(receiver, key, value) {
	// The map is read through the box rather than taken from it, because a box
	// that was handed a fresh map by Set kept the one it had, and reading it is
	// what tells a write the map it is writing into.
	const target = go2jsReflectRead(receiver);

	if (!go2jsReflectValueIsValid(key)) {
		go2jsPanic("reflect: SetMapIndex on zero key");
	}

	if (!(target instanceof go2jsNativeMap)) {
		go2jsPanic("reflect: SetMapIndex on non-map value");
	}

	const at = go2jsReflectUnwrap(go2jsReflectRead(key));

	if (go2jsReflectValueBox(value) && !go2jsReflectValueIsValid(value)) {
		go2jsMapDelete(target, at);
		return;
	}

	go2jsMapSet(target, at, go2jsReflectUnwrap(go2jsReflectRead(value)));
}

// go2jsReflectValueSlice takes a slice of a slice or an array, sharing the
// storage behind it, so a write to what it hands back is a write to the slice
// it came from.
function go2jsReflectValueSlice(receiver, low, high, max) {
	const target = go2jsReflectRead(receiver);

	if (!Array.isArray(target)) {
		go2jsPanic("reflect.Value.Slice: slice of unaddressable array or string");
	}

	const from = low === undefined ? 0 : Math.trunc(Number(low));
	const to = high === undefined ? target.length : Math.trunc(Number(high));

	if (from < 0 || to > target.length || to < from) {
		go2jsPanic("reflect.Value.Slice: slice bounds out of range");
	}

	const from_t = receiver !== null && receiver !== undefined ? receiver.t : null;
	const element = from_t !== null ? go2jsReflectElem(from_t) : null;

	// The value handed back is a slice, so it is described as one, keeping the
	// name and the type of what it was cut from where the container said them.
	// Describing it as its element type instead makes a program that asks what
	// kind of thing it now has answer with the kind of the things inside it.
	const sliced = from_t !== null && from_t.kind === "slice"
		? from_t
		: go2jsReflectType("slice", "", element, null, []);

	// A slice cut from a slice shares the storage it was cut out of, so a write
	// through it has to land in that storage. Cutting a run of elements out of an
	// array and handing the run back on its own gives a copy, and a write through
	// the copy is a write the array never hears of, which is the one thing a
	// slice in Go is not.
	return {
		__go2js_reflectValue: true,
		__go2js_sliceView: true,
		get: function() {
			return target.slice(from, to);
		},
		set: function(next) {
			const elements = Array.isArray(next) ? next : [];

			// Only the elements the slice covers are written, because a slice
			// holds its own length rather than the length of what it was cut
			// from, and the storage past that length is left as it was.
			for (let i = 0; i < elements.length && from + i < to; i++) {
				target[from + i] = elements[i];
			}
		},
		v: target.slice(from, to),
		t: sliced
	};
}

// go2jsReflectValueAppend adds values to the slice a Value stands for, which is
// how a program grows one without knowing how much room it has.
function go2jsReflectValueAppend(receiver, ...values) {
	const target = go2jsReflectRead(receiver);
	const items = Array.isArray(target) ? target.slice() : [];

	for (const value of values) {
		items.push(go2jsReflectUnwrap(go2jsReflectRead(value)));
	}

	const element = receiver !== null && receiver !== undefined && receiver.t !== null && receiver.t !== undefined
		? go2jsReflectElem(receiver.t)
		: null;

	return go2jsReflectValue(items, element !== null ? element : go2jsReflectTypeOf(items[items.length - 1]));
}

// go2jsReflectValueCopy copies values from one slice into another, which is what
// copy does, and answers with how many were copied.
function go2jsReflectValueCopy(receiver, source) {
	const target = go2jsReflectRead(receiver);
	const from = go2jsReflectUnwrap(go2jsReflectRead(source));
	const length = Math.min(Array.isArray(target) ? target.length : 0, Array.isArray(from) ? from.length : 0);

	for (let i = 0; i < length; i++) {
		target[i] = from[i];
	}

	return length;
}

// go2jsReflectValueNew allocates a zero value of the type the receiver names
// and hands back a pointer to it, which is what a program gets for New.
function go2jsReflectValueNew(receiver) {
	if (!go2jsReflectValueBox(receiver) || receiver.t === null || receiver.t === undefined) {
		go2jsPanic("reflect: New of zero Value");
	}

	return go2jsReflectNew(receiver.t);
}

// go2jsReflectIntBits reports how wide an integer kind is, and reports zero for
// a kind that is not an integer at all, which is the one width that is never
// too narrow. A width is all it takes to say whether a number fits, because
// every integer kind differs from its neighbours only in how many bits it has
// and in whether those bits read as signed.
function go2jsReflectIntBits(kind) {
	switch (kind) {
		case "int8":
		case "uint8":
			return 8;
		case "int16":
		case "uint16":
			return 16;
		case "int32":
		case "uint32":
			return 32;
		case "int64":
		case "uint64":
		case "uint":
		case "uintptr":
			return 64;
		default:
			return 0;
	}
}

// go2jsReflectIntIsSigned reports whether a width of that many bits reads as
// signed, which is the half of a kind's name after the u.
function go2jsReflectIntIsSigned(kind) {
	return kind.charAt(0) !== "u";
}

// go2jsReflectValueOverflowInt reports whether a whole number is one the type
// cannot hold, which is what a program that asks before it writes is told. A
// number of a shape the type has no answer for fits as well as anything.
function go2jsReflectValueOverflowInt(receiver, value) {
	const kind = go2jsReflectKind(receiver);
	const bits = go2jsReflectIntBits(kind);

	if (bits === 0) {
		return false;
	}

	const number = Math.trunc(Number(value));
	const top = 2 ** (bits - 1);

	return go2jsReflectIntIsSigned(kind)
		? number < -top || number > top - 1
		: number < 0 || number > 2 * top - 1;
}

// go2jsReflectValueOverflowUint reports the same for a number read as unsigned,
// which is the question a program asks when it has an unsigned number in hand
// and a signed type to put it in. That type keeps the numbers up to its own
// largest, and not the ones past it.
function go2jsReflectValueOverflowUint(receiver, value) {
	const kind = go2jsReflectKind(receiver);
	const bits = go2jsReflectIntBits(kind);

	if (bits === 0) {
		return false;
	}

	const number = Math.trunc(Number(value));
	const top = 2 ** (bits - 1);

	return go2jsReflectIntIsSigned(kind)
		? number < 0 || number > top - 1
		: number < 0 || number > 2 * top - 1;
}

// go2jsReflectNarrowInt keeps the low bits of a whole number the way a type
// narrower than the number does. A program that writes a number too wide means
// the number that fits, so the value stored is not the one that was asked for.
function go2jsReflectNarrowInt(kind, value) {
	const bits = go2jsReflectIntBits(kind);
	const number = Math.trunc(Number(value));

	if (bits === 0) {
		return number;
	}

	const top = 2 ** bits;
	const kept = ((number % top) + top) % top;

	return go2jsReflectIntIsSigned(kind) && kept > top / 2 - 1 ? kept - top : kept;
}

// go2jsReflectValueSetInt stores a whole number, narrowed to the width of the
// type it goes into.
function go2jsReflectValueSetInt(receiver, value) {
	go2jsReflectValueSet(receiver, go2jsReflectNarrowInt(go2jsReflectKind(receiver), value), "Value.SetInt");
}

// go2jsReflectValueSetUint stores an unsigned number, narrowed to the width of
// the type it goes into.
function go2jsReflectValueSetUint(receiver, value) {
	go2jsReflectValueSet(receiver, go2jsReflectNarrowInt(go2jsReflectKind(receiver), value), "Value.SetUint");
}

// go2jsReflectValueBytes reads the bytes a slice of bytes stands for, which is
// how a program reaches the storage behind a byte slice.
function go2jsReflectValueBytes(receiver) {
	if (go2jsReflectKind(receiver) !== "slice") {
		go2jsPanic("reflect.Value.Bytes of non-slice type");
	}

	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	if (value instanceof Uint8Array) {
		return value;
	}

	if (Array.isArray(value)) {
		return Uint8Array.from(value);
	}

	return new Uint8Array(0);
}

function go2jsReflectValueSetLen(receiver, length) {
	const target = go2jsReflectUnwrap(receiver);

	if (Array.isArray(target)) {
		const wanted = Math.trunc(Number(length));
		const before = target.length;

		target.length = wanted;

		// growing the list leaves holes, and an element read out of one has to
		// be the zero value of the element type, as it is in go.
		if (wanted > before && receiver !== null && typeof receiver === "object" && receiver.t) {
			const element = go2jsReflectElem(receiver.t);

			for (let i = before; i < wanted; i++) {
				target[i] = go2jsReflectUnwrap(go2jsReflectZeroOf(go2jsReflectValue(null, element)));
			}
		}
	}
}

// go2jsReflectValueGrow makes room for n more elements. a list here grows by
// itself, so there is nothing to reserve, but go panics for a negative count
// and a value that is not a slice, and so does this.
function go2jsReflectValueGrow(receiver, n) {
	if (go2jsReflectKind(receiver) !== "slice") {
		go2jsPanic("reflect: call of reflect.Value.Grow on " + go2jsReflectKind(receiver) + " Value");
	}

	if (Number(n) < 0) {
		go2jsPanic("reflect.Value.Grow: negative len");
	}

	// a nil slice has no list to add to yet, so it gets an empty one of its type.
	const current = go2jsReflectRead(receiver);

	if ((current === null || current === undefined) && receiver.t) {
		go2jsReflectValueSet(receiver, go2jsReflectMakeSlice(receiver.t, 0, Math.trunc(Number(n))));
	}
}

function go2jsReflectTypeName(receiver) {
	return receiver !== null && receiver !== undefined && receiver.name ? receiver.name : "";
}

function go2jsReflectTypeKindOf(receiver) {
	// A type descriptor already knows its kind, so it does not have to be derived
	// from a value the way go2jsReflectTypeKind has to.
	if (receiver !== null && receiver !== undefined && receiver.__go2js_reflectType === true) {
		return receiver.kind;
	}

	return go2jsReflectTypeKind(receiver);
}

function go2jsReflectTypeNumField(receiver) {
	if (Array.isArray(receiver.fields)) {
		return receiver.fields.length;
	}

	return go2jsReflectStructFieldNames(go2jsReflectZeroOf(receiver).v).length;
}

// go2jsReflectFieldWithIndex is the field at a position, carrying the index
// path reflect reports for it, which for a field of a struct is the position
// itself and for one reached through an embedded struct is the path down to it.
function go2jsReflectFieldWithIndex(field, index) {
	const described = typeof field === "string" ? {Name: field} : (field === undefined || field === null ? {Name: ""} : field);
	const described2 = Object.assign({}, described, {Index: index});

	return go2jsReflectStructField(described2);
}

// go2jsReflectTypeFieldsOf lays out a struct type's fields in the order reflect
// reports them, each with the one-element index that reaches it.
function go2jsReflectTypeFieldsOf(type) {
	// A descriptor that names its own fields answers from that list, because a
	// zero value of the type would be built without them.
	const raw = Array.isArray(type.fields)
		? type.fields
		: go2jsReflectStructFieldNames(go2jsReflectUnwrap(go2jsReflectZeroOf(type)));

	const fields = [];

	for (let index = 0; index < raw.length; index++) {
		fields.push(go2jsReflectFieldWithIndex(raw[index], [index]));
	}

	return fields;
}

function go2jsReflectTypeField(receiver, index) {
	const fields = go2jsReflectTypeFieldsOf(receiver);

	if (index < 0 || index >= fields.length) {
		throw new RangeError("reflect: Field index out of range");
	}

	return fields[index];
}

// go2jsReflectTypeFieldByIndex walks a path of field indexes down through
// embedded structs, which is how a type names a field promoted from one.
function go2jsReflectTypeFieldByIndex(receiver, index) {
	const path = Array.from(index === null || index === undefined ? [] : index, (step) => Math.trunc(Number(step)));
	let type = receiver;
	let field = null;

	for (const step of path) {
		field = go2jsReflectTypeField(type, step);

		if (field === null || field === undefined) {
			return go2jsReflectStructField({Name: ""});
		}

		type = field.Type;
	}

	return field === null ? go2jsReflectStructField({Name: ""}) : Object.assign({}, field, {Index: path});
}

// go2jsReflectTypeFieldByName looks a struct field up by name, reaching the
// fields of an embedded struct as Go does and stopping at the shallowest depth
// that names one. A name carried more than once at that depth is ambiguous, and
// a name carried by none of them is not there, both of which answer the same
// way: the field is not one the type has.
function go2jsReflectTypeFieldByName(receiver, name) {
	if (go2jsReflectTypeKindOf(receiver) !== "struct") {
		throw new TypeError("reflect: FieldByName of non-struct type " + go2jsReflectTypeString(receiver));
	}

	let level = [{type: receiver, prefix: []}];

	while (level.length > 0) {
		const next = [];
		let found = null;
		let count = 0;

		for (const entry of level) {
			const fields = go2jsReflectTypeFieldsOf(entry.type);

			for (let index = 0; index < fields.length; index++) {
				const field = fields[index];
				const path = entry.prefix.concat([index]);

				if (field.Name === name) {
					count++;

					if (count === 1) {
						found = Object.assign({}, field, {Index: path});
					}
				}

				// The fields of an embedded struct are searched a level down, so
				// a name promoted from it reads as the embedded struct's own.
				if (field.Anonymous && go2jsReflectKind(field.Type) === "struct") {
					next.push({type: field.Type, prefix: path});
				}
			}
		}

		if (count === 1) {
			return [found, true];
		}

		if (count > 1) {
			return [go2jsReflectStructField({Name: ""}), false];
		}

		level = next;
	}

	return [go2jsReflectStructField({Name: ""}), false];
}

// go2jsReflectTypeMethodByName looks a method up by name, which is the method
// and whether the type carried one of that name.
function go2jsReflectTypeMethodByName(receiver, name) {
	const methods = go2jsReflectMethodsOf(go2jsReflectValueType(receiver));
	const index = methods.indexOf(name);

	if (index < 0) {
		return [{Name: "", Type: null, Index: 0}, false];
	}

	return [go2jsReflectTypeMethod(receiver, index), true];
}

function go2jsReflectTypeElemOf(receiver) {
	return go2jsReflectElem(go2jsReflectValueType(receiver));
}

// go2jsReflectTypeLayout gives the size and the alignment of a type as Go lays
// it out on a sixty-four bit machine. An array takes the size of its element as
// many times as its length says, and a struct puts each field at the next place
// its alignment allows and ends with enough room for the widest one.
function go2jsReflectTypeLayout(type, seen) {
	if (type === null || type === undefined) {
		return [0, 1];
	}

	if (Array.isArray(seen) && seen.indexOf(type) >= 0) {
		return [0, 1];
	}

	const visited = Array.isArray(seen) ? seen.concat([type]) : [type];
	let kind = go2jsReflectTypeKindOf(type);

	if ((kind === "" || kind === "invalid") && typeof type.name === "string" && type.name !== "") {
		kind = go2jsReflectTypeKindOfName(type.name);
	}

	const widths = {
		invalid: 0,
		bool: 1, int8: 1, uint8: 1,
		int16: 2, uint16: 2,
		int32: 4, uint32: 4, float32: 4,
		int64: 8, uint64: 8, float64: 8, int: 8, uint: 8, uintptr: 8,
		complex64: 8, complex128: 16,
		ptr: 8, map: 8, chan: 8, func: 8, unsafePointer: 8,
		string: 16, slice: 24, interface: 16
	};
	const alignments = {
		invalid: 1,
		bool: 1, int8: 1, uint8: 1,
		int16: 2, uint16: 2,
		int32: 4, uint32: 4, float32: 4, complex64: 4,
		int64: 8, uint64: 8, float64: 8, int: 8, uint: 8, uintptr: 8, complex128: 8,
		ptr: 8, map: 8, chan: 8, func: 8, unsafePointer: 8,
		string: 8, slice: 8, interface: 8
	};

	if (typeof widths[kind] === "number") {
		return [widths[kind], alignments[kind]];
	}

	if (kind === "array") {
		const element = go2jsReflectTypeLayout(type.elem, visited);
		const length = typeof type.len === "number" ? type.len : 0;

		return [element[0] * length, element[1]];
	}

	if (kind === "struct") {
		const fields = go2jsReflectTypeFieldsOf(type);
		let size = 0;
		let alignment = 1;

		for (const field of fields) {
			const part = go2jsReflectTypeLayout(field.Type, visited);

			if (part[1] < 1) {
				continue;
			}

			alignment = Math.max(alignment, part[1]);
			size = Math.ceil(size / part[1]) * part[1] + part[0];
		}

		return [Math.ceil(size / alignment) * alignment, alignment];
	}

	return [0, 1];
}

function go2jsReflectTypeSize(receiver) {
	return go2jsReflectTypeLayout(go2jsReflectValueType(receiver), [])[0];
}

// go2jsReflectTypeKey reports the key type of a map, which is the only kind
// that has one.
function go2jsReflectTypeKey(receiver) {
	const type = go2jsReflectValueType(receiver);

	if (type.key === null || type.key === undefined) {
		throw new TypeError("reflect: Key of non-map type " + go2jsReflectTypeString(type));
	}

	return type.key;
}

// go2jsReflectTypeNumMethod reports how many methods a type carries.
function go2jsReflectTypeNumMethod(receiver) {
	return go2jsReflectMethodsOf(go2jsReflectValueType(receiver)).length;
}

// go2jsReflectTypeMethod reports one method by the order Go sorted the method
// set in, which is alphabetical by name. A method is a function, so its type
// is reported as one; the signature is not spelled out, because the only thing
// a program asks of a method type is that it is a function.
function go2jsReflectTypeMethod(receiver, index) {
	const methods = go2jsReflectMethodsOf(go2jsReflectValueType(receiver));

	if (index < 0 || index >= methods.length) {
		throw new RangeError("reflect: Method index out of range");
	}

	const name = methods[index];
	const type = go2jsReflectValueType(receiver);
	const found = go2jsReflectFindMethod(type, name);
	let func = go2jsReflectValue(undefined, go2jsReflectType("invalid", "", null, null, []));

	if (found !== null) {
		const signature = go2jsMethodSignatures[found.key];

		func = {
			__go2js_reflectValue: true,
			v: {
				__go2js_callable: true,
				__go2js_callable_results: found.results,
				__go2js_callable_value: (...args) => go2jsCallNow(found.fn, null, args),
				__go2js_signature: signature !== undefined ? signature[1] : null
			},
			t: go2jsReflectType("func", "", null, null, [], null, found.results === null ? 1 : found.results, false)
		};
	}

	return go2jsReflectMethod({
		Name: name,
		Type: go2jsReflectType("func", "", null, null, []),
		Func: func,
		Index: index
	});
}

const go2jsMethodSignatures = Object.create(null);

function go2jsRegisterMethodSignature(key, bare, withReceiver) {
	go2jsMethodSignatures[key] = [bare, withReceiver];
}

// go2jsReflectFindMethod finds the function a method of a type was recorded
// under, with the key it was recorded by and how many results it hands back.
function go2jsReflectFindMethod(type, name) {
	for (const key of go2jsReflectMethodKeys(type, name)) {
		const fn = go2jsMethodTable[key];

		if (typeof fn === "function") {
			return {key: key, fn: fn, results: typeof go2jsMethodResults[key] === "number" ? go2jsMethodResults[key] : null};
		}
	}

	return null;
}

// go2jsReflectTypeIsVariadic reports whether a function type takes a trailing
// run of arguments, which the emitter recorded when it wrote the type.
function go2jsReflectTypeIsVariadic(receiver) {
	const type = go2jsReflectValueType(receiver);

	return type !== null && type !== undefined && type.variadic === true;
}

// go2jsReflectFuncParts reports the argument types and the result types a
// function type was written with, which is what In, Out, NumIn and NumOut all
// read, and the number of results an older descriptor kept on its own.
function go2jsReflectFuncParts(type) {
	if (type === null || type === undefined) {
		return {ins: [], outs: []};
	}

	return {
		ins: Array.isArray(type.ins) ? type.ins : [],
		outs: Array.isArray(type.outs) ? type.outs : []
	};
}

// go2jsReflectTypePkgPath is the import path of the package a named type is
// declared in, and nothing for a type that has no name of its own.
function go2jsReflectTypePkgPath(receiver) {
	const name = go2jsReflectTypeName(receiver);
	const type = go2jsReflectValueType(receiver);

	if (typeof type.pkgPath === "string" && type.pkgPath !== "") {
		return type.pkgPath;
	}

	if (typeof name !== "string" || name === "") {
		return "";
	}

	const full = go2jsReflectTypeString(receiver);
	const cut = full.lastIndexOf(".");

	return cut > 0 && !full.startsWith("*") && !full.startsWith("[") && !full.startsWith("map[") ? full.slice(0, cut) : "";
}

// go2jsReflectTypeBits is the width in bits of a numeric type, which a decoder
// asks before it decides whether a number fits.
function go2jsReflectTypeBits(receiver) {
	const kind = go2jsReflectTypeKindOf(receiver);
	const widths = {
		int: 64, int8: 8, int16: 16, int32: 32, int64: 64,
		uint: 64, uint8: 8, uint16: 16, uint32: 32, uint64: 64, uintptr: 64,
		float32: 32, float64: 64, complex64: 64, complex128: 128,
	};

	if (widths[kind] === undefined) {
		go2jsPanic("reflect: Bits of non-arithmetic Type " + go2jsReflectTypeString(receiver));
	}

	return widths[kind];
}

function go2jsReflectTypeNumIn(receiver) {
	return go2jsReflectFuncParts(go2jsReflectValueType(receiver)).ins.length;
}

function go2jsReflectTypeIn(receiver, index) {
	const ins = go2jsReflectFuncParts(go2jsReflectValueType(receiver)).ins;
	const at = Math.trunc(Number(index));

	if (at < 0 || at >= ins.length) {
		throw new RangeError("reflect: In index out of range");
	}

	return ins[at];
}

function go2jsReflectTypeNumOut(receiver) {
	return go2jsReflectFuncParts(go2jsReflectValueType(receiver)).outs.length;
}

function go2jsReflectTypeOut(receiver, index) {
	const outs = go2jsReflectFuncParts(go2jsReflectValueType(receiver)).outs;
	const at = Math.trunc(Number(index));

	if (at < 0 || at >= outs.length) {
		throw new RangeError("reflect: Out index out of range");
	}

	return outs[at];
}

// go2jsReflectTypeComparable reports whether values of a type can be compared,
// which is false for a slice, a map and a function and true for everything
// else, down through the elements of an array and the fields of a struct.
function go2jsReflectTypeComparable(receiver) {
	return go2jsReflectComparable(go2jsReflectValueType(receiver));
}

function go2jsReflectComparable(type) {
	const kind = go2jsReflectKind(type);

	if (kind === "slice" || kind === "map" || kind === "func") {
		return false;
	}

	if (kind === "array") {
		const elem = go2jsReflectElem(type);

		return elem !== null && elem !== undefined && go2jsReflectComparable(elem);
	}

	if (kind === "struct") {
		const fields = Array.isArray(type.fields) ? type.fields : [];

		for (const field of fields) {
			const fieldType = go2jsReflectFieldTypeOf(field);

			if (fieldType !== null && fieldType !== undefined && !go2jsReflectComparable(fieldType)) {
				return false;
			}
		}
	}

	return true;
}

// go2jsReflectNumericKind reports whether a kind is one of the numeric kinds,
// which are the ones two of are always convertible to one another.
function go2jsReflectNumericKind(kind) {
	return kind === "int" || kind === "int8" || kind === "int16" || kind === "int32" || kind === "int64" ||
		kind === "uint" || kind === "uint8" || kind === "uint16" || kind === "uint32" || kind === "uint64" ||
		kind === "uintptr" || kind === "float32" || kind === "float64" ||
		kind === "complex64" || kind === "complex128";
}

// go2jsReflectIntegerKind reports whether a kind is one of the integer kinds,
// which are the numbers Go turns into a string of the rune they name.
function go2jsReflectIntegerKind(kind) {
	return kind === "int" || kind === "int8" || kind === "int16" || kind === "int32" || kind === "int64" ||
		kind === "uint" || kind === "uint8" || kind === "uint16" || kind === "uint32" || kind === "uint64" ||
		kind === "uintptr";
}

// go2jsReflectByteOrRuneSlice reports whether a type is a slice of bytes or a
function go2jsReflectByteOrRuneSlice(type) {
	if (type === null || type === undefined || type.kind !== "slice") {
		return false;
	}

	const elem = type.elem;

	return elem !== null && elem !== undefined && (elem.kind === "uint8" || elem.kind === "int32");
}

// go2jsReflectSameUnderlying reports whether two types are made of the same
// thing, which is what makes a named type and its bare form hold one another.
function go2jsReflectSameUnderlying(left, right) {
	if (left === null || left === undefined || right === null || right === undefined || left.kind !== right.kind) {
		return false;
	}

	if (left.kind === "slice" || left.kind === "ptr") {
		return go2jsReflectSameUnderlying(left.elem, right.elem);
	}

	if (left.kind === "array") {
		return left.len === right.len && go2jsReflectSameUnderlying(left.elem, right.elem);
	}

	if (left.kind === "map") {
		return go2jsReflectSameUnderlying(left.key, right.key) && go2jsReflectSameUnderlying(left.elem, right.elem);
	}

	if (left.kind === "struct") {
		const leftFields = go2jsReflectTypeFieldsOf(left);
		const rightFields = go2jsReflectTypeFieldsOf(right);

		if (leftFields.length !== rightFields.length) {
			return false;
		}

		for (let index = 0; index < leftFields.length; index++) {
			if (leftFields[index].Name !== rightFields[index].Name) {
				return false;
			}

			if (!go2jsReflectSameUnderlying(leftFields[index].Type, rightFields[index].Type)) {
				return false;
			}
		}

		return true;
	}

	if (left.kind === "func") {
		return go2jsReflectTypeString(left) === go2jsReflectTypeString(right);
	}

	return true;
}

// go2jsReflectTypeAssignableTo reports whether a value of one type may be put
// where the other is wanted: the same type, a type that carries every method of
// an interface, or a type sharing an underlying form with one that is not named.
function go2jsReflectTypeAssignableTo(receiver, target) {
	const value = go2jsReflectValueType(receiver);
	const want = go2jsReflectValueType(target);

	if (go2jsReflectTypeString(value) === go2jsReflectTypeString(want)) {
		return true;
	}

	if (want.kind === "interface") {
		return go2jsReflectTypeImplements(value, want);
	}

	if ((value.name === "" || want.name === "") && go2jsReflectSameUnderlying(value, want)) {
		return true;
	}

	return false;
}

// go2jsReflectTypeConvertibleTo reports whether a type can be turned into
// another, which every assignable pair can and so can the pairs Go names:
// numeric to numeric, string to string, and string to and from a slice of
// bytes or runes.
function go2jsReflectTypeConvertibleTo(receiver, target) {
	const value = go2jsReflectValueType(receiver);
	const want = go2jsReflectValueType(target);

	if (go2jsReflectTypeAssignableTo(value, want)) {
		return true;
	}

	if (go2jsReflectNumericKind(value.kind) && go2jsReflectNumericKind(want.kind)) {
		return true;
	}

	if (value.kind === "string" && want.kind === "string") {
		return true;
	}

	if (value.kind === "string" && go2jsReflectByteOrRuneSlice(want)) {
		return true;
	}

	if (go2jsReflectByteOrRuneSlice(value) && want.kind === "string") {
		return true;
	}

	// An integer becomes the one-rune string that names its code point, which is
	// the one conversion between a number and a string that Go allows.
	if (go2jsReflectIntegerKind(value.kind) && want.kind === "string") {
		return true;
	}

	return go2jsReflectSameUnderlying(value, want);
}

// go2jsReflectValueConvert turns a value into another type, which the pairs Go
// calls convertible are turned between. A number keeps its value under the new
// kind, a string comes and goes as a slice of bytes or runes, and everything
// else moves across unchanged.
function go2jsReflectValueConvert(receiver, target) {
	const want = go2jsReflectValueType(target);
	const source = go2jsReflectValueType(receiver);
	const value = go2jsReflectRead(receiver);

	if (want.kind === "string") {
		if (source.kind === "slice") {
			const items = go2jsReflectUnwrap(value);

			if (source.elem !== null && source.elem !== undefined && source.elem.kind === "int32") {
				return go2jsReflectValue(String.fromCodePoint.apply(null, Array.from(items, (rune) => Number(rune))), want);
			}

			return go2jsReflectValue(go2jsBytesToString(go2jsReflectUnwrap(value)), want);
		}

		if (go2jsReflectNumericKind(source.kind)) {
			return go2jsReflectValue(String.fromCodePoint(Number(value)), want);
		}
	}

	if (want.kind === "slice" && source.kind === "string" && go2jsReflectByteOrRuneSlice(want)) {
		if (want.elem.kind === "int32") {
			return go2jsReflectValue(Array.from(String(value), (ch) => ch.codePointAt(0)), want);
		}

		return go2jsReflectValue(go2jsStringToBytes(String(value)), want);
	}

	return go2jsReflectValue(value, want);
}

// go2jsReflectValueCanConvert reports whether Convert would turn a value into
// the type asked for, which is whether the two types are convertible.
function go2jsReflectValueCanConvert(receiver, target) {
	if (!go2jsReflectValueIsValid(receiver)) {
		return false;
	}

	return go2jsReflectTypeConvertibleTo(go2jsReflectValueType(receiver), target);
}

// go2jsReflectValueMethodByName looks a method up by name, which reports the
// same shape as Method does so a caller cannot tell the two apart.
function go2jsReflectValueMethodByName(receiver, name) {
	const methods = go2jsReflectMethodsOf(go2jsReflectValueType(receiver));

	if (methods.indexOf(name) < 0) {
		return go2jsReflectValue(undefined, go2jsReflectType("invalid", "", null, null, []));
	}

	return go2jsReflectBoundMethod(receiver, name);
}

// go2jsReflectStructOf describes a struct from the fields it was given. The
// descriptor carries the fields themselves, because there is no class a
// generated program declared for a struct built at run time.
function go2jsReflectStructOf(fields) {
	const list = fields === null || fields === undefined
		? []
		: (Array.isArray(fields) ? fields : [fields]);
	const stored = [];
	const written = [];

	for (let position = 0; position < list.length; position++) {
		const field = list[position];
		const name = field !== null && field !== undefined && typeof field.Name === "string" ? field.Name : "";
		const type = field !== null && field !== undefined ? go2jsReflectValueType(field.Type) : null;

		if (name === "" || type === null || type === undefined || type.__go2js_reflectType !== true) {
			throw new TypeError("reflect.StructOf: invalid struct field");
		}

		const tag = field.Tag !== null && field.Tag !== undefined ? go2jsStringify(field.Tag) : "";
		const anonymous = field.Anonymous === true;
		let part = anonymous ? go2jsReflectTypeString(type) : name + " " + go2jsReflectTypeString(type);

		if (tag !== "") {
			part += " " + JSON.stringify(tag);
		}

		written.push(part);
		stored.push({
			Name: name,
			Type: go2jsReflectTypeString(type),
			Kind: type.kind,
			Tag: tag,
			PkgPath: field.PkgPath !== null && field.PkgPath !== undefined ? go2jsStringify(field.PkgPath) : "",
			Anonymous: anonymous,
			Index: [position],
			Offset: 0,
			__reflectType: type
		});
	}

	const literal = "struct{" + written.join("; ") + "}";

	return go2jsReflectType("struct", "", null, null, [], null, null, false, null, "", literal, null, stored);
}

// go2jsReflectVisibleFields walks a struct the way reflect does: fields are
// visited in preorder, an anonymous field is followed at once by the fields it
// promotes, and a name at a shallower depth hides the same name deeper down.
function go2jsReflectVisibleFields(type) {
	if (type === null || type === undefined) {
		go2jsPanic("reflect: VisibleFields(nil)");
	}

	if (go2jsReflectKind(type) !== "struct") {
		go2jsPanic("reflect.VisibleFields of non-struct type");
	}

	const byName = new Map();
	const visiting = new Set();
	const fields = [];
	const index = [];

	function walk(current) {
		if (visiting.has(current)) {
			return;
		}

		visiting.add(current);

		const listed = go2jsReflectTypeFieldsOf(current);

		for (let position = 0; position < listed.length; position++) {
			const original = listed[position];
			index.push(position);
			let add = true;

			if (byName.has(original.Name)) {
				const old = fields[byName.get(original.Name)];

				if (index.length === old.Index.length) {
					old.Name = "";
					add = false;
				} else if (index.length < old.Index.length) {
					old.Name = "";
				} else {
					add = false;
				}
			}

			if (add) {
				const field = Object.assign({}, original, {Index: index.slice()});
				byName.set(original.Name, fields.length);
				fields.push(field);
			}

			if (original.Anonymous) {
				let fieldType = original.Type;

				if (go2jsReflectKind(fieldType) === "ptr") {
					fieldType = fieldType.elem;
				}

				if (fieldType !== null && fieldType !== undefined && go2jsReflectKind(fieldType) === "struct") {
					walk(fieldType);
				}
			}

			index.pop();
		}

		visiting.delete(current);
	}

	walk(type);

	return fields.filter((field) => field.Name !== "");
}

// go2jsReflectMakeChan allocates a channel of the type it was handed. The
// channel itself carries the buffer and the waiting list, so the reflect value
// only has to name what kind of channel it holds.
function go2jsReflectMakeChan(type, capacity) {
	if (type === null || type === undefined || type.kind !== "chan") {
		throw new TypeError("reflect: MakeChan of a non-channel type");
	}

	const literal = typeof type.literal === "string" ? type.literal : "";

	if (literal.startsWith("chan<-") || literal.startsWith("<-chan")) {
		go2jsPanic("reflect.MakeChan: unidirectional channel type");
	}

	return go2jsReflectValue(go2jsChannel(capacity), type);
}

// go2jsReflectFuncOf describes a function type from the types of its arguments
// and results. A variadic function takes its trailing run as a slice, which is
// written with an ellipsis when the type describes itself.
function go2jsReflectFuncOf(ins, outs, variadic) {
	const inList = Array.isArray(ins) ? ins : [];
	const outList = Array.isArray(outs) ? outs : [];
	const isVariadic = variadic === true;
	const written = inList.map(go2jsReflectTypeString);

	if (isVariadic) {
		if (written.length === 0 || inList[inList.length - 1].kind !== "slice") {
			throw new TypeError("reflect.FuncOf: last arg of variadic func must be slice");
		}

		const last = written[written.length - 1];
		written[written.length - 1] = "..." + last.slice(2);
	}

	let literal = "func(" + written.join(", ") + ")";

	if (outList.length === 1) {
		literal += " " + go2jsReflectTypeString(outList[0]);
	} else if (outList.length > 1) {
		literal += " (" + outList.map(go2jsReflectTypeString).join(", ") + ")";
	}

	return go2jsReflectType("func", "", null, null, [], null, outList, isVariadic, inList, "", literal);
}

// go2jsReflectSelectCase is the record a program fills in to offer one
// communication to reflect.Select. A case with no direction is the default one.
function go2jsReflectSelectCase() {
	return {Dir: 0, Chan: null, Send: null};
}

// go2jsReflectSelect mirrors a select statement whose cases were built as
// reflect.SelectCase records. It polls the same channel state the statement
// uses and parks on the same channels when no case is ready.
function* go2jsReflectSelect(cases) {
	const list = cases === null || cases === undefined
		? []
		: (Array.isArray(cases) ? cases : [cases]);

	while (true) {
		const ready = [];
		const sendChannels = [];
		const recvChannels = [];
		let fallback = -1;

		for (let index = 0; index < list.length; index++) {
			const item = list[index];
			const dir = item !== null && item !== undefined && item.Dir !== undefined
				? go2jsReflectSelectDirNumber(item.Dir)
				: -1;

			if (dir === 3 || dir < 1) {
				if (fallback < 0) {
					fallback = index;
				}

				continue;
			}

			const channel = go2jsReflectRead(item.Chan);

			if (dir === 1) {
				if (go2jsChanSendReady(channel)) {
					ready.push(index);
				}

				sendChannels.push(channel);
			} else {
				if (go2jsChanRecvReady(channel)) {
					ready.push(index);
				}

				recvChannels.push(channel);
			}
		}

		if (ready.length === 0) {
			if (fallback >= 0) {
				return [fallback, go2jsReflectValue(null, null), false];
			}

			yield* go2jsSelectWait(sendChannels, recvChannels);
			continue;
		}

		const chosen = ready[Math.floor(Math.random() * ready.length)];
		const item = list[chosen];
		const dir = go2jsReflectSelectDirNumber(item.Dir);
		const channel = go2jsReflectRead(item.Chan);

		if (dir === 1) {
			const value = go2jsReflectRead(item.Send);

			if (channel.capacity === 0 || !go2jsChanTrySend(channel, value)) {
				yield* go2jsChanSend(channel, value);
			}

			return [chosen, go2jsReflectValue(null, null), false];
		}

		const channelType = go2jsReflectValueType(item.Chan);
		const elementType = channelType !== null && channelType !== undefined && channelType.kind === "chan"
			? channelType.elem
			: null;
		const zero = go2jsReflectRead(go2jsReflectZeroOfType(elementType));
		const answer = go2jsChanTryRecv(channel, zero);

		if (answer !== null) {
			return [chosen, go2jsReflectValue(answer[0], elementType), answer[1]];
		}

		const pair = yield* go2jsChanRecvPair(channel, zero);

		return [chosen, go2jsReflectValue(pair[0], elementType), pair[1]];
	}
}

// go2jsReflectMakeFunc builds a function value whose body is a Go function that
// receives the arguments as reflect.Values and hands its results back the same
// way. The value it answers with can be called through Call or through the
// function type the program used to describe it.
function go2jsReflectMakeFunc(type, fn) {
	if (type === null || type === undefined || type.kind !== "func" || typeof fn !== "function") {
		throw new TypeError("reflect: MakeFunc of a non-function");
	}

	const ins = Array.isArray(type.ins) ? type.ins : [];
	const outs = Array.isArray(type.outs) ? type.outs : [];
	const call = function(...args) {
		let passed = args;

		// A variadic call hands its trailing arguments over one by one, while
		// the function being made reads them as a single slice, so they are
		// gathered into the slice the signature names.
		if (type.variadic === true && ins.length > 0) {
			const fixed = ins.length - 1;
			const rest = go2jsSliceTyped(go2jsReflectTypeString(ins[fixed]), args.slice(fixed));
			passed = args.slice(0, fixed).concat([rest]);
		}

		const values = passed.map((arg, index) =>
			go2jsReflectValue(arg, ins[index] !== undefined ? ins[index] : null));
		const answer = go2jsCallNow(fn, null, [values]);
		const list = Array.isArray(answer) ? answer : [answer];

		if (outs.length === 0) {
			return undefined;
		}

		const result = [];

		for (let index = 0; index < outs.length; index++) {
			const item = list[index] !== undefined ? list[index] : go2jsReflectValue(null, outs[index]);
			result.push(go2jsReflectRead(item));
		}

		return outs.length === 1 ? result[0] : result;
	};

	return go2jsReflectValue(call, type);
}

// go2jsReflectChanOf describes a channel of the direction and element type it
// was given, keeping the direction in the literal because a channel writes
// itself with an arrow when it can only send or only receive.
function go2jsReflectChanOf(dir, elem) {
	const direction = go2jsReflectChanDirNumber(dir);
	const prefix = direction === 2 ? "chan<- " : direction === 1 ? "<-chan " : "chan ";
	const literal = prefix + go2jsReflectTypeString(elem);

	return go2jsReflectType("chan", "", elem, null, [], null, null, false, null, "", literal);
}

// go2jsReflectValueCall calls a function or bound method value, handing back
// the results as the slice of Values Go returns. The arguments arrive as the
// slice Call was given, so a nil slice is no arguments at all.
function go2jsReflectValueCall(receiver, args) {
	const value = go2jsReflectRead(receiver);
	const given = args === null || args === undefined ? [] : args;
	// Call is handed a slice of Values and passes what they hold, so each one is
	// read back out before the call is made.
	const list = Array.isArray(given) ? given.map(go2jsReflectRead) : [go2jsReflectRead(given)];

	if (value !== null && value !== undefined && value.__go2js_callable === true) {
		return go2jsReflectBoxResults(value.__go2js_callable_results, value.__go2js_callable_value(...list));
	}

	if (typeof value === "function") {
		const type = go2jsReflectValueType(receiver);
		const results = type !== null && type !== undefined && Array.isArray(type.outs) ? type.outs.length : null;

		return go2jsReflectBoxResults(results, go2jsCallNow(value, null, list));
	}

	throw new TypeError("reflect: call of reflect.Value.Call on a value that is not callable");
}

// go2jsReflectValueAddr is the address of a value, which is a pointer to the
// storage the value was read from when there is any, and a new cell holding the
// value otherwise.
// go2jsReflectValueAddr is the address of a value, which is a pointer to the
// storage it lives in. The pointer it hands back still reaches that storage, so
// what it points at can be written to, and a method a program finds on the
// pointer is a method of what it points at, which is how a pointer answers for
// the interface its element type implements.
function go2jsReflectValueAddr(receiver) {
	// Only a value standing over storage has an address. A value read off
	// another value, such as one a call handed back, has no storage of its own,
	// so taking its address is refused rather than answered with a fresh cell.
	if (typeof receiver.get !== "function" || typeof receiver.set !== "function") {
		go2jsPanic("reflect: Addr of unaddressable value");
	}

	const type = go2jsReflectPtrTo(go2jsReflectValueType(receiver));
	const name = type !== null && type !== undefined && type.elem !== null && type.elem !== undefined && type.elem.name
		? "*" + type.elem.name
		: undefined;

	if (typeof receiver.get === "function" && typeof receiver.set === "function") {
		// The address keeps the storage the value lives in, so a write through
		// the pointer is a write to the value the address was taken of. A field
		// of a scalar has no storage of its own inside the value to overwrite,
		// so the write has to go back through the setter as well.
		let storage = receiver.get();

		return go2jsReflectValue(go2jsPtr(() => storage, next => {
			storage = next;
			receiver.set(next);
		}, name), type);
	}

	return go2jsReflectValue(go2jsNew(go2jsReflectRead(receiver), name), type);
}

// go2jsReflectValuePointer reports an address as a number, which for a value
// built by a translation is a number it keeps for the life of the value, the
// same way it prints a pointer.
function go2jsReflectValuePointer(receiver) {
	const value = go2jsReflectRead(receiver);

	// A function does not stand in memory the way a value does, so the program
	// counter it reports is the stable number the runtime gave the function
	// value itself, which is what runtime.FuncForPC reads back.
	if (typeof value === "function") {
		return go2jsFunctionPC(value);
	}

	const kind = go2jsReflectKind(receiver);

	if (kind === "ptr" || kind === "unsafePointer") {
		let target = value;

		try {
			if (go2jsPointerAccessor(value, go2jsPointerGet)) {
				target = value[go2jsPointerGet]();
			}
		} catch (e) {
			target = null;
		}

		if (target === null || target === undefined) {
			return 0;
		}

		return go2jsPointerToken(value);
	}

	return go2jsPointerToken(value);
}

// go2jsReflectInvoke calls a reflect.Value or reflect.Type method, which lives
// in the method table rather than on a generated class.
function go2jsReflectInvoke(owner, name, receiver, ...rest) {
	const fn = go2jsMethodTable[owner + "." + name];

	if (typeof fn !== "function") {
		throw new TypeError("reflect: call of reflect." + name + " on " + owner + " Value");
	}

	return go2jsCallNow(fn, null, [receiver, ...rest]);
}

// go2jsReflectStructField describes one field of a struct: its name, its type
// and its tag, which is what reflect.Type.Field reports.
// go2jsReflectStructField reports one field of a struct the way reflect does.
// A field is more than a name: a program reads a tag off it, a private field is
// one with a package path set, an embedded field is one that is anonymous, and
// the type of a field is what a program keys its decoding on. A bare name is
// taken to be a field that says only the name.
// go2jsReflectMethodIsExported reports whether a method's name begins with an
// upper-case letter, which is the whole of Go's rule for method visibility.
function go2jsReflectMethodIsExported(receiver) {
	const name = receiver === null || receiver === undefined ? "" : String(receiver.Name || "");

	return name !== "" && name[0] === name[0].toUpperCase() && name[0] !== name[0].toLowerCase();
}

function go2jsReflectMethod(described) {
	const method = described === null || described === undefined ? {} : described;

	return {
		__go2js_reflectMethod: true,
		Name: method.Name || "",
		Type: method.Type || null,
		Func: method.Func || null,
		Index: typeof method.Index === "number" ? method.Index : 0,
		IsExported: function() {
			return go2jsReflectMethodIsExported(method);
		}
	};
}

function go2jsReflectStructField(field) {
	const described = typeof field === "string" ? {Name: field} : (field === undefined || field === null ? {Name: ""} : field);

	return {
		__go2js_reflectStructField: true,
		Name: described.Name,
		Tag: described.Tag || "",
		PkgPath: described.PkgPath || "",
		Anonymous: described.Anonymous === true,
		Index: described.Index || [],
		Offset: described.Offset || 0,
		Type: go2jsReflectFieldTypeOf(described),
		IsExported: () => described.PkgPath === ""
	};
}

// The methods of reflect.Value and reflect.Type are reached through the method
// table, keyed by the registered type name, because those two names resolve to
// the runtime helper functions rather than to generated classes.
const go2jsReflectValueMethods = {
	Elem: go2jsReflectValueElem,
	Interface: go2jsReflectValueInterface,
	String: go2jsReflectValueString,
	Int: go2jsReflectValueInt,
	Uint: go2jsReflectValueUint,
	Float: go2jsReflectValueFloat,
	Bool: go2jsReflectValueBool,
	Len: go2jsReflectValueLen,
	Cap: go2jsReflectValueCap,
	FieldByName: go2jsReflectValueFieldByName,
	FieldByIndex: go2jsReflectValueFieldByIndex,
	Kind: go2jsReflectKind,
	Type: go2jsReflectValueType,
	Set: go2jsReflectValueSet,
	SetZero: go2jsReflectValueSetZero,
	SetString: go2jsReflectValueSet,
	SetInt: go2jsReflectValueSetInt,
	SetUint: go2jsReflectValueSetUint,
	SetFloat: go2jsReflectValueSet,
	SetBool: go2jsReflectValueSet,
	NumField: go2jsReflectValueNumField,
	Field: go2jsReflectValueField,
	Index: go2jsReflectValueIndex,
	NumMethod: go2jsReflectValueNumMethod,
	Method: go2jsReflectValueMethod,
	IsValid: go2jsReflectValueIsValid,
	IsNil: go2jsReflectValueIsNil,
	IsZero: go2jsReflectValueIsZero,
	CanSet: go2jsReflectValueCanSet,
	CanInterface: go2jsReflectValueCanInterface,
	CanAddr: go2jsReflectValueCanAddr,
	CanCompare: go2jsReflectValueCanCompare,
	Comparable: go2jsReflectValueComparable,
	Convert: go2jsReflectValueConvert,
	CanConvert: go2jsReflectValueCanConvert,
	IsExported: go2jsReflectValueIsExported,
	Addr: go2jsReflectValueAddr,
	UnsafeAddr: go2jsReflectValueAddr,
	Pointer: go2jsReflectValuePointer,
	MethodByName: go2jsReflectValueMethodByName,
	Call: go2jsReflectValueCall,
	Bytes: go2jsReflectValueBytes,
	SetLen: go2jsReflectValueSetLen,
	Grow: go2jsReflectValueGrow,
	MapIndex: go2jsReflectValueMapIndex,
	MapKeys: go2jsReflectValueMapKeys,
	MapRange: go2jsReflectValueMapRange,
	SetIterKey: go2jsReflectValueSetIterKey,
	SetIterValue: go2jsReflectValueSetIterValue,
	SetMapIndex: go2jsReflectValueSetMapIndex,
	Slice: go2jsReflectValueSlice,
	Append: go2jsReflectValueAppend,
	Copy: go2jsReflectValueCopy,
	New: go2jsReflectValueNew,
	OverflowInt: go2jsReflectValueOverflowInt,
	OverflowUint: go2jsReflectValueOverflowUint
};

// go2jsReflectStructTagLookup reads one key from a struct tag the way Go does.
// A tag is a run of names followed by a colon and a quoted value, so spaces may
// stand inside a value without ending it. The quoted value is read as a Go
// string, which is what turns an escaped quote or a backslash into the character
// the tag meant. A malformed part ends the tag rather than being skipped.
function go2jsReflectStructTagLookup(receiver, key) {
	// A tag is reached as a string most of the time and as a field descriptor
	// the rest, because a field carries one while a bare tag does not.
	let rest = typeof receiver === "string"
		? receiver
		: (receiver === null || receiver === undefined ? "" : String(receiver.Tag || ""));

	while (rest !== "") {
		let at = 0;

		while (at < rest.length && rest[at] === " ") {
			at++;
		}

		rest = rest.slice(at);

		if (rest === "") {
			break;
		}

		at = 0;
		while (at < rest.length && rest.charCodeAt(at) > 32 && rest[at] !== ":" && rest[at] !== "\"") {
			at++;
		}

		if (at === 0 || at + 1 >= rest.length || rest[at] !== ":" || rest[at + 1] !== "\"") {
			break;
		}

		const name = rest.slice(0, at);

		rest = rest.slice(at + 1);
		at = 1;

		while (at < rest.length) {
			if (rest[at] === "\\") {
				at += 2;
				continue;
			}

			if (rest[at] === "\"") {
				break;
			}

			at++;
		}

		if (at >= rest.length) {
			break;
		}

		const quoted = rest.slice(0, at + 1);

		rest = rest.slice(at + 1);

		const unquoted = go2jsStrconvUnquote(quoted);

		if (unquoted[1] !== null || typeof unquoted[0] !== "string") {
			break;
		}

		if (name === key) {
			return [unquoted[0], true];
		}
	}

	return ["", false];
}

// go2jsReflectStructTagGet reports the value of one key in a struct tag. A key
// the tag does not carry reads as the empty string, which is what Get returns
// when Lookup says there was no such key.
function go2jsReflectStructTagGet(receiver, key) {
	return go2jsReflectStructTagLookup(receiver, key)[0];
}

// go2jsReflectStructTagLookupMethod answers the two values Go hands back from
// StructTag.Lookup: what the key said and whether the key was there at all.
function go2jsReflectStructTagLookupMethod(receiver, key) {
	return go2jsReflectStructTagLookup(receiver, key);
}

const go2jsReflectTypeMethods = {
	Name: go2jsReflectTypeName,
	Kind: go2jsReflectTypeKindOf,
	NumField: go2jsReflectTypeNumField,
	Field: go2jsReflectTypeField,
	FieldByIndex: go2jsReflectTypeFieldByIndex,
	FieldByName: go2jsReflectTypeFieldByName,
	MethodByName: go2jsReflectTypeMethodByName,
	Elem: go2jsReflectTypeElemOf,
	String: go2jsReflectTypeString,
	Size: go2jsReflectTypeSize,
	Implements: go2jsReflectTypeImplements,
	Key: go2jsReflectTypeKey,
	Len: go2jsReflectTypeLen,
	NumMethod: go2jsReflectTypeNumMethod,
	Method: go2jsReflectTypeMethod,
	Comparable: go2jsReflectTypeComparable,
	AssignableTo: go2jsReflectTypeAssignableTo,
	ConvertibleTo: go2jsReflectTypeConvertibleTo,
	NumIn: go2jsReflectTypeNumIn,
	Bits: go2jsReflectTypeBits,
	PkgPath: go2jsReflectTypePkgPath,
	In: go2jsReflectTypeIn,
	NumOut: go2jsReflectTypeNumOut,
	Out: go2jsReflectTypeOut,
	IsVariadic: go2jsReflectTypeIsVariadic
};

function go2jsReflectRegisterMethods() {
	if (go2jsReflectRegistered) {
		return;
	}

	go2jsReflectRegistered = true;

	for (const [name, fn] of Object.entries(go2jsReflectValueMethods)) {
		go2jsMethodTable["reflect.Value." + name] = fn;
	}

	// The tag of a field is itself reached as a value, because reflect gives it
	// a type of its own and a program calls Get on it.
	go2jsMethodTable["reflect.StructTag.Get"] = go2jsReflectStructTagGet;
	go2jsMethodTable["reflect.StructTag.Lookup"] = go2jsReflectStructTagLookupMethod;

	// A kind is a value of a named type of its own, so its String is reached the
	// way any other method is even though the value behind it is a plain name.
	go2jsMethodTable["reflect.Kind.String"] = go2jsReflectKindName;
	go2jsMethodTable["reflect.ChanDir.String"] = go2jsReflectChanDirString;
	go2jsMethodTable["reflect.Method.IsExported"] = go2jsReflectMethodIsExported;
	go2jsMethodTable["reflect.StructField.IsExported"] = function(receiver) {
		return receiver !== null && receiver !== undefined && (receiver.PkgPath || "") === "";
	};
	go2jsMethodTable["reflect.MapIter.Next"] = function(iter) {
		return iter !== null && iter !== undefined && typeof iter.Next === "function" ? iter.Next() : false;
	};
	go2jsMethodTable["reflect.MapIter.Key"] = go2jsReflectMapIterKey;
	go2jsMethodTable["reflect.MapIter.Value"] = go2jsReflectMapIterValue;
	go2jsMethodTable["reflect.MapIter.Reset"] = function(iter, value) {
		go2jsReflectMapIterReset(iter, value);
	};
	go2jsMethodTable["reflect.ValueError.Error"] = go2jsReflectValueErrorError;
	go2jsRegisterMethod("ValueError.Error", go2jsReflectValueErrorError);
	go2jsRegisterMethod("reflect.ValueError.Error", go2jsReflectValueErrorError);

	for (const [name, fn] of Object.entries(go2jsReflectTypeMethods)) {
		go2jsMethodTable["reflect.Type." + name] = fn;
	}
}

let go2jsReflectRegistered = false;

// go2jsReflectNew allocates a zero value of the given type and returns an
// addressable Value for it, which is what a Go pointer to a fresh T provides.
function go2jsReflectNew(type) {
	// The value reflect.New hands back is a pointer to the fresh storage, so it
	// reads as a pointer and Elem of it reads back as the type that was asked
	// for.
	return go2jsReflectValue(go2jsReflectNewBox(go2jsReflectUnwrap(go2jsReflectZeroOf(type))), go2jsReflectPtrTo(type));
}

// go2jsReflectNewAt describes a pointer that already exists, using the address
// the program handed over as the storage Elem reaches and Set writes through.
function go2jsReflectNewAt(type, pointer) {
	return go2jsReflectValue(go2jsUnsafePointerTarget(pointer), go2jsReflectPtrTo(type));
}

// go2jsReflectSliceAt describes a run of elements that starts at the address
// the program handed over. The view keeps the container so reading an element
// sees what is there now and writing one reaches the same storage.
function go2jsReflectSliceAt(type, pointer, length) {
	const run = go2jsUnsafeRun(pointer);
	const offset = go2jsUnsafeRunOffset(pointer);
	const count = Math.trunc(Number(length));

	if (run === null || typeof run === "string" || (typeof run !== "object" && typeof run !== "function")) {
		go2jsPanic("reflect.SliceAt: address does not stand inside a slice or an array");
	}

	if (offset < 0 || count < 0 || offset + count > go2jsLen(run)) {
		go2jsPanic("reflect.SliceAt: slice bounds out of range");
	}

	const items = () => Array.from(run).slice(offset, offset + count);
	const sliceType = go2jsReflectSliceOf(go2jsReflectElem(type));

	return {
		__go2js_reflectValue: true,
		__go2js_sliceView: true,
		get: items,
		set: function(next) {
			const elements = Array.isArray(next) ? next : [];

			for (let i = 0; i < elements.length && offset + i < offset + count; i++) {
				run[offset + i] = elements[i];
			}
		},
		v: items(),
		t: sliceType
	};
}

// go2jsReflectNewBox holds the allocated storage so a later Set on the
// pointer target is visible through Elem, the way writing through a Go pointer
// is.
function go2jsReflectNewBox(zero) {
	return {__go2js_reflectNew: true, target: zero};
}

function go2jsReflectIsNewBox(value) {
	return value !== null && value !== undefined && value.__go2js_reflectNew === true;
}

function go2jsReflectElem(type) {
	return type !== null && type !== undefined && type.elem !== null && type.elem !== undefined ?
		type.elem :
		go2jsReflectType("invalid", "", null, null);
}

function go2jsReflectValueElem(receiver) {
	if (!go2jsReflectValueBox(receiver)) {
		return go2jsReflectValue(receiver, go2jsReflectElem(go2jsReflectTypeOf(receiver)));
	}

	// A Value copied before something was Set through it still reads the slot it
	// came from, so what it holds is asked of the slot, not of the copy.
	if (typeof receiver.get === "function" && !go2jsReflectIsNewBox(receiver.v)) {
		receiver = Object.assign({}, receiver, {v: receiver.get()});
	}

	// A value produced by New points at fresh storage, so Elem yields that
	// storage and writes through it are kept.
	if (go2jsReflectIsNewBox(receiver.v)) {
		// The box is pointed at, so the value it holds is the type the pointer
		// points at rather than the pointer itself.
		return go2jsReflectAddressable(receiver.v, go2jsReflectElem(receiver.t));
	}

	if (receiver.t === null || receiver.t === undefined) {
		return go2jsReflectValue(receiver.v, go2jsReflectElem(go2jsReflectTypeOf(receiver.v)));
	}

	// Elem of a nil pointer or a nil interface is the zero Value, which has no
	// kind to be read: a program tells a nil pointer by asking for it.
	if ((receiver.t.kind === "ptr" || receiver.t.kind === "interface") && (receiver.v === null || receiver.v === undefined)) {
		return go2jsReflectValue(null, go2jsReflectType("invalid", "", null, null, []));
	}

	if (receiver.t.kind === "interface") {
		// An interface value keeps what it holds and the name of the type it
		// holds it as, so Elem gives that value back under the type it was
		// wrapped with rather than the type of the interface variable.
		const cell = receiver.v;
		let inner = cell;
		let named = null;

		if (cell !== null && cell !== undefined && cell.__go2js_interface === true) {
			inner = cell.value;
			named = typeof cell.type === "string" ? go2jsReflectTypeFromName(cell.type) : null;
		} else if (cell !== null && cell !== undefined && typeof cell === "object" && cell.v !== undefined) {
			inner = cell.v;
		}

		return go2jsReflectValue(inner, named !== null ? named : go2jsReflectTypeOf(inner));
	}

	// A pointer that was described without saying what it points at takes the
	// type of what it points at, which is the only thing left that says. A
	// pointer that reached reflect by way of an interface is described from the
	// cell standing for it, and a cell knows how to be read and not what is
	// behind it.
	const elemType = receiver.t.kind === "ptr" && !receiver.t.elem && receiver.v !== null && receiver.v !== undefined &&
		go2jsPointerAccessor(receiver.v, go2jsPointerGet)
		? go2jsReflectTypeOf(go2jsStripWrappers(receiver.v[go2jsPointerGet]()))
		: go2jsReflectElem(receiver.t);

	// Elem of a pointer is addressable, so a write to what it points at reaches
	// the pointee the same way a Go pointer to a field does.
	if (receiver.t.kind === "ptr" && receiver.v !== null && receiver.v !== undefined &&
		go2jsPointerAccessor(receiver.v, go2jsPointerGet) && go2jsPointerAccessor(receiver.v, go2jsPointerSet)) {
		const pointer = receiver.v;

		return {
			__go2js_reflectValue: true,
			get: function() {
				return pointer[go2jsPointerGet]();
			},
			set: function(next) {
				pointer[go2jsPointerSet](next);
			},
			v: pointer[go2jsPointerGet](),
			t: elemType
		};
	}

	return go2jsReflectValue(receiver.v, elemType);
}

// go2jsReflectValueSetZero writes the zero value of a value's own type into it,
// which is what SetZero does.
function go2jsReflectValueSetZero(receiver) {
	const type = go2jsReflectValueType(receiver);

	go2jsReflectValueSet(receiver, go2jsReflectValue(go2jsReflectUnwrap(go2jsReflectZeroOf(type)), type), "Value.SetZero");
}

function go2jsReflectValueSet(receiver, value, method) {
	if (!go2jsReflectValueBox(receiver)) {
		throw new TypeError("reflect: Set using unaddressable value");
	}

	// A value read out of an unexported field is read-only in Go, however much
	// the storage behind it can be reached from JavaScript. Writes through it
	// are a fault rather than a quiet change to the field.
	if (go2jsReflectValueIsUnexported(receiver)) {
		go2jsPanic("reflect: reflect." + (method || "Value.Set") + " using value obtained using unexported field");
	}

	let next = go2jsReflectUnwrap(value);

	// A pointer made by New goes into a pointer slot as the pointer the program
	// holds: a struct stands for a pointer to itself, and any other pointer is a
	// cell that reads and writes the storage.
	if (go2jsReflectIsNewBox(next)) {
		const elementType = go2jsReflectElem(value.t);
		const box = next;

		next = box.target !== null && typeof box.target === "object" && elementType.kind === "struct" ?
			box.target :
			go2jsPtr(() => box.target, (stored) => { box.target = stored; }, "*" + go2jsReflectTypeString(elementType));
	}

	if (typeof receiver.set === "function" && typeof receiver.get === "function") {
		receiver.set(next);
		return;
	}

	// A slot reached through a wrapper keeps its setter one level down.
	if (receiver.v !== null && receiver.v !== undefined &&
		go2jsPointerAccessor(receiver.v, go2jsPointerGet) && go2jsPointerAccessor(receiver.v, go2jsPointerSet)) {
		receiver.v[go2jsPointerSet](next);
		return;
	}

	if (receiver.v !== null && receiver.v !== undefined && typeof receiver.v === "object") {
		receiver.v.__go2js_reflectValue = true;
		receiver.v.v = next;
		receiver.v.t = receiver.t;
		return;
	}

	throw new TypeError("reflect: Set using unaddressable value");
}

// go2jsReflectNamedScalar gives a scalar of a named type the box that says
// which type it is. A string or a number has nowhere on it to keep the methods
// of the type it was declared with, and reflect hands back a value of that type
// rather than the bare scalar, so a program that asks whether it implements an
// interface gets an answer. A scalar whose type the emitter did not describe is
// passed through, because there are no methods for the name to find.
function go2jsReflectNamedScalar(value, type) {
	if (type === null || type === undefined) {
		return null;
	}

	if (value === null || value === undefined || value.__go2js_typed === true) {
		return null;
	}

	if (typeof value !== "string" && typeof value !== "number" && typeof value !== "boolean" && typeof value !== "bigint") {
		return null;
	}

	const declared = go2jsReflectTypeLookupName(type);

	if (typeof declared !== "string" || declared === "") {
		return null;
	}

	const canonical = go2jsCanonicalNamedTypeName(declared);

	if (go2jsMethodSets[canonical] === undefined && go2jsValueMethodSets[canonical] === undefined) {
		return null;
	}

	return go2jsTyped(value, canonical, type.kind);
}

function go2jsReflectValueInterface(receiver) {
	// A value obtained from an unexported field may be read by some of the
	// reflect methods, but it may not be handed back as an interface value.
	if (go2jsReflectValueIsUnexported(receiver)) {
		go2jsPanic("reflect.Value.Interface: cannot return value obtained from unexported field or method");
	}

	const raw = go2jsReflectRead(receiver);

	// A pointer made by New is handed back as the pointer a program holds: the
	// struct itself for a pointer to a struct, and a cell that reads and writes
	// the storage for a pointer to anything else.
	if (go2jsReflectIsNewBox(raw)) {
		const elementType = go2jsReflectElem(receiver.t);

		if (raw.target !== null && typeof raw.target === "object" && elementType.kind === "struct") {
			return go2jsNew(raw.target);
		}

		return go2jsPtr(() => raw.target, (next) => { raw.target = next; }, "*" + go2jsReflectTypeString(elementType));
	}

	const value = go2jsReflectUnwrap(raw);

	if (value !== null && typeof value === "object" && value.__go2js_callable === true && typeof value.__go2js_callable_value === "function") {
		const call = value.__go2js_callable_value;
		const typed = function*(...args) {
			return call(...args);
		};

		if (typeof value.__go2js_signature === "string") {
			return go2jsInterface(typed, value.__go2js_signature, value.__go2js_signature);
		}

		return typed;
	}

	// A function made by MakeFunc is an ordinary JavaScript function with no
	// name of its own. Giving it the name of its Go function type lets an
	// assertion back to that type recognise it.
	if (typeof value === "function" && receiver !== null && receiver !== undefined &&
		receiver.t !== null && receiver.t !== undefined && receiver.t.kind === "func") {
		const name = go2jsReflectTypeString(receiver.t);

		return go2jsInterface(value, name, name);
	}

	const named = go2jsReflectNamedScalar(value, receiver !== null && receiver !== undefined ? receiver.t : null);

	if (named !== null) {
		return named;
	}

	return value;
}

function go2jsReflectValueString(receiver) {
	if (!go2jsReflectValueBox(receiver) || !go2jsReflectValueIsValid(receiver)) {
		return "<invalid Value>";
	}

	const kind = go2jsReflectKind(receiver);

	if (kind === "string") {
		const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

		return typeof value === "string" ? value : String(value);
	}

	// Only a string says what it holds. Every other kind is named by its type,
	// because a Value is a wrapper a program looks through rather than the number
	// or the slice the wrapper happens to carry.
	return "<" + go2jsReflectTypeString(go2jsReflectValueType(receiver)) + " Value>";
}

function go2jsReflectValueInt(receiver) {
	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	if (typeof value === "bigint") {
		return value;
	}

	return Math.trunc(Number(value) || 0);
}

function go2jsReflectValueUint(receiver) {
	return Number(go2jsReflectValueInt(receiver));
}

function go2jsReflectValueFloat(receiver) {
	return Number(go2jsReflectUnwrap(go2jsReflectRead(receiver)));
}

function go2jsReflectValueBool(receiver) {
	return Boolean(go2jsReflectUnwrap(go2jsReflectRead(receiver)));
}

function go2jsReflectValueLen(receiver) {
	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	if (go2jsReflectKind(receiver) === "chan") {
		return go2jsChanLen(value);
	}

	// A string is counted in bytes, the way Go counts it, rather than in the
	// code units the runtime happens to store it as.
	if (typeof value === "string") {
		return go2jsStringByteLength(value);
	}

	if (value === null || value === undefined) {
		return 0;
	}

	if (value instanceof go2jsNativeMap) {
		return value.size;
	}

	return value.length !== undefined ? value.length : 0;
}

// go2jsReflectValueCap reports the capacity of a slice, an array or a channel.
// A slice here is the run of its elements, so its capacity is its length.
function go2jsReflectValueCap(receiver) {
	const kind = go2jsReflectKind(receiver);

	if (kind !== "slice" && kind !== "array" && kind !== "chan") {
		throw new TypeError("reflect: Cap of non-array, non-slice value");
	}

	// A slice made with a capacity past its length carries that capacity beside
	// it, because a plain list reports only the length it happens to have.
	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	if (kind === "chan") {
		return go2jsChanCap(value);
	}

	if (value !== null && value !== undefined && typeof value === "object" && typeof value.__go2js_cap === "number") {
		return value.__go2js_cap;
	}

	return go2jsReflectValueLen(receiver);
}

function go2jsReflectValueIsNil(receiver) {
	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	return value === null || value === undefined;
}

// go2jsReflectValueIsZero reports whether a value is the zero value of its type.
// Every kind has its own zero, and a value that was never set holds it already,
// so the kinds that hold what they were given are compared against the zero of
// that kind rather than against undefined.
function go2jsReflectValueIsZero(receiver) {
	if (!go2jsReflectValueIsValid(receiver)) {
		panic("reflect: IsZero of an invalid Value");
	}

	const kind = go2jsReflectKind(receiver);
	const value = go2jsReflectUnwrap(go2jsReflectRead(receiver));

	if (value === null || value === undefined) {
		return true;
	}

	switch (kind) {
		case "bool":
			return value === false;
		case "int":
		case "int8":
		case "int16":
		case "int32":
		case "int64":
		case "uint":
		case "uint8":
		case "uint16":
		case "uint32":
		case "uint64":
		case "uintptr":
		case "float32":
		case "float64":
		case "complex64":
		case "complex128":
			return Number(value) === 0;
		case "string":
			return String(value) === "";
		case "map":
		case "slice":
			return go2jsReflectValueLen(receiver) === 0;
		case "ptr":
		case "unsafePointer":
		case "chan":
		case "func":
		case "interface":
			return value === null || value === undefined || value === false;
	}

	// A struct is the zero value while none of its fields differ from the zero
	// value of their own type, which is what a program that builds one field at
	// a time comes out as.
	if (kind === "struct") {
		for (const field of go2jsStructFieldsOf(value)) {
			if (!go2jsReflectValueIsZero(go2jsReflectValue(value[field], null))) {
				return false;
			}
		}

		return true;
	}

	if (kind === "array") {
		for (let i = 0; i < go2jsReflectValueLen(receiver); i++) {
			if (!go2jsReflectValueIsZero(receiver.Index(i))) {
				return false;
			}
		}

		return true;
	}

	return false;
}

// go2jsStructFieldsOf lists the fields of a value, whether it is a plain object
// or a value the emitter described field by field.
function go2jsStructFieldsOf(value) {
	if (value === null || typeof value !== "object") {
		return [];
	}

	if (Array.isArray(value.__go2js_fields)) {
		return value.__go2js_fields.map(name => value[name]);
	}

	return Object.keys(value).filter(name => !name.startsWith("__go2js_")).map(name => value[name]);
}

// go2jsReflectValueIsUnexported reports whether a value was reached through a
// field its package did not export. The field marker is put on the value when
// the field is read, so a value keeps the restriction wherever it is passed.
function go2jsReflectValueIsUnexported(receiver) {
	return receiver !== null && receiver !== undefined && receiver.__go2js_reflectUnexported === true;
}

// A value reached through an unexported field is read-only in Go, so it cannot
// be handed back as an interface value or written to, however plainly its
// storage can be reached from JavaScript.
function go2jsReflectValueCanInterface(receiver) {
	if (!go2jsReflectValueIsValid(receiver)) {
		go2jsPanic("reflect: call of reflect.Value.CanInterface on zero Value");
	}

	return !go2jsReflectValueIsUnexported(receiver);
}

function go2jsReflectValueCanAddr(receiver) {
	// A value can have its address taken only when it stands over storage, which
	// a box over a plain value does not, however valid the value it holds is.
	return go2jsReflectValueIsValid(receiver) &&
		typeof receiver.get === "function" && typeof receiver.set === "function";
}

// A slice, a map and a function cannot be compared in Go, and the rest can, so
// the answer follows the kind rather than the value.
function go2jsReflectValueCanCompare(receiver) {
	if (!go2jsReflectValueIsValid(receiver)) {
		return false;
	}

	const kind = go2jsReflectKind(receiver);

	return kind !== "slice" && kind !== "map" && kind !== "func";
}

// A value is comparable when its type is, which a struct with a field that is
// not comparable is not, however plainly comparable the rest of it looks.
function go2jsReflectValueComparable(receiver) {
	if (!go2jsReflectValueIsValid(receiver)) {
		return false;
	}

	return go2jsReflectComparable(go2jsReflectValueType(receiver));
}

// A value reached through an unexported field says so with its marker. A bare
// field of a struct that the emitter did not describe has no marker, so its
// name is the only thing left to settle whether it was exported.
function go2jsReflectValueIsExported(receiver) {
	if (go2jsReflectValueIsUnexported(receiver)) {
		return false;
	}

	if (receiver !== null && receiver !== undefined && receiver.__go2js_reflectStructField === true &&
		typeof receiver.PkgPath === "string" && receiver.PkgPath !== "") {
		return false;
	}

	const name = receiver && receiver.__go2js_fieldName;

	if (typeof name !== "string" || name === "") {
		return true;
	}

	const first = name[0];

	return first === first.toUpperCase() && first !== first.toLowerCase();
}

function go2jsReflectTypeString(receiver) {
	if (receiver === null || receiver === undefined) {
		return "invalid";
	}

	if (receiver.__go2js_reflectType === true) {
		if (typeof receiver.literal === "string" && receiver.literal !== "") {
			const text = receiver.literal;

			if (text.startsWith("struct{") && text !== "struct{}" && text.endsWith("}")) {
				return "struct { " + text.slice(7, -1) + " }";
			}

			return text;
		}

		if (receiver.name !== "") {
			// A named type is named after the package it was declared in, which
			// the registry knows and the descriptor does not carry.
			const lookup = go2jsReflectTypeLookupName(receiver);
			const ctor = go2jsReflectClassOfName(lookup);

			if (ctor !== null && typeof ctor.name === "string") {
				const registered = go2jsRegisteredTypeNameOf(ctor, ctor.name);

				if (typeof registered === "string" && registered !== "") {
					return registered;
				}
			}

			if (lookup !== "" && lookup.indexOf(".") > 0) {
				return lookup;
			}

			return receiver.name;
		}

		if (receiver.kind === "ptr" && receiver.elem) {
			return "*" + go2jsReflectTypeString(receiver.elem);
		}

		if (receiver.kind === "slice" && receiver.elem) {
			return "[]" + go2jsReflectTypeString(receiver.elem);
		}

		if (receiver.kind === "map" && receiver.key) {
			return "map[" + go2jsReflectTypeString(receiver.key) + "]" +
				go2jsReflectTypeString(receiver.elem);
		}

		if (receiver.kind === "array" && typeof receiver.len === "number" && receiver.elem) {
			return "[" + receiver.len + "]" + go2jsReflectTypeString(receiver.elem);
		}

		if (receiver.kind === "chan" && receiver.elem) {
			return "chan " + go2jsReflectTypeString(receiver.elem);
		}

		// The kind names are the ones a program reads them by, and an interface
		// and a channel are the two that are written out in full where a kind is
		// only a name for it.
		if (receiver.kind === "interface") {
			return "interface {}";
		}

		return receiver.kind;
	}

	return go2jsReflectTypeOf(receiver).kind;
}

function go2jsReflectZero(receiver) {
	// A zero is asked for either of a type or of a value, and a type already is
	// the description of itself, so it is used as it stands rather than read as
	// if it were a value of its own type.
	const type = receiver !== null && receiver !== undefined && receiver.__go2js_reflectType === true
		? receiver
		: go2jsReflectValueType(go2jsReflectValueOfBox(receiver));

	return go2jsReflectZeroOfType(type);
}

function go2jsReflectZeroOf(receiver) {
	return go2jsReflectZeroOfType(go2jsReflectValueType(receiver));
}

function go2jsReflectZeroOfType(type) {
	if (type === null || type === undefined) {
		return go2jsReflectValue(null, null);
	}

	switch (type.kind) {
	case "bool":
		return go2jsReflectValue(false, type)
	case "string":
		return go2jsReflectValue("", type)
	case "int":
	case "int8":
	case "int16":
	case "int32":
	case "int64":
	case "uint":
	case "uint8":
	case "uint16":
	case "uint32":
	case "uint64":
	case "uintptr":
	case "float32":
	case "float64":
		return go2jsReflectValue(0, type)
	case "slice":
		return go2jsReflectValue([], type)
	case "map":
		return go2jsReflectValue(new go2jsNativeMap(), type)
	case "func":
	case "chan":
	case "interface":
	case "struct":
		// A struct built by StructOf has no class to instantiate, so its zero
		// value is made from the fields the descriptor carries. The field list
		// is kept out of the value's own keys so printing sees only the fields.
		if (Array.isArray(type.fields) && (type.name === null || type.name === undefined || type.name === "")) {
			const object = {};

			for (const field of type.fields) {
				const fieldType = field !== null && field !== undefined && field.__reflectType !== undefined
					? field.__reflectType
					: go2jsReflectFieldTypeOf(field);

				// A map field starts nil, so writing to it has to fail until the
				// program makes one and sets it, the way Go's zero struct does.
				object[go2jsFieldKey(field)] = fieldType !== null && fieldType !== undefined && fieldType.kind === "map"
					? null
					: go2jsReflectUnwrap(go2jsReflectZeroOfType(fieldType));
			}

			Object.defineProperty(object, "__go2js_struct_fields", {
				value: type.fields,
				writable: true,
				configurable: true,
				enumerable: false
			});

			return go2jsReflectValue(object, type);
		}

		// A struct has to be a real instance of its class, otherwise reflect
		// cannot name its fields.
		return go2jsReflectValue(go2jsReflectInstanceOf(type), type)
	case "ptr":
		return go2jsReflectValue(null, type)
	default:
		return go2jsReflectValue(null, type)
	}
}

// go2jsReflectInstanceOf builds the zero value of a named type from the class
// the emitter generated for it.
function go2jsReflectInstanceOf(type) {
	if (type === null || type === undefined || !type.name) {
		return null;
	}

	// The descriptor holds the bare type name while the registry is keyed by the
	// qualified one, so the lookup has to try both spellings, and then either
	// name of the same type, because which one it was handed is not something
	// the runtime gets to choose.
	const ctor = go2jsReflectClassOfName(type.name) || go2jsTypeNames[go2jsRegisteredTypeName(type.name)];

	if (typeof ctor !== "function") {
		return null;
	}

	try {
		return new ctor();
	} catch (cause) {
		return null;
	}
}

function go2jsReflectIndirect(receiver) {
	let value = go2jsReflectValueOfBox(receiver);

	while (go2jsReflectKind(value) === "interface" || go2jsReflectKind(value) === "ptr") {
		const next = go2jsReflectValueElem(value);

		if (next.v === null || next.v === undefined) {
			return next;
		}

		value = next;
	}

	return value;
}
go2jsReflectRegisterMethods();
`
}

func init() {
	extendedStdlibFuncs()
	moreStdlibFuncs()
	reflectStdlibFuncs()

	for name, value := range reflectConstants {
		packageConstants["reflect."+name] = value
	}

	// A direction constant asked for a method is read as the number behind it,
	// since the method itself knows how to write that number out. The value a
	// program prints still comes from packageConstants, which keeps the named
	// value and its String method.
	chanDirConstants := map[string]string{
		"BothDir": "3",
		"SendDir": "2",
		"RecvDir": "1",
	}

	for name, value := range chanDirConstants {
		packageVarTypes["reflect."+name] = "reflect.ChanDir"
		packageVarValues["reflect."+name] = value
	}

	packageVarMethods["reflect.ChanDir.String"] = "go2jsReflectChanDirString"

	for name, value := range reflectTypes {
		packageTypes["reflect."+name] = value
	}

	supported := map[string]bool{}

	for name := range reflectConstants {
		supported[name] = true
	}

	for name := range reflectTypes {
		supported[name] = true
	}

	for name := range reflectFuncs {
		supported[name] = true
	}

	supportedStdlibPackages["reflect"] = supported
	reflectSupported = supported
}

var reflectSupported map[string]bool

func reflectStdlibFuncs() {
	functions := make(map[string]string, len(reflectFuncs))

	for name, value := range reflectFuncs {
		functions[name] = value
	}

	for name := range reflectConstants {
		functions[name] = ""
	}

	for name := range reflectTypes {
		functions[name] = ""
	}

	stdlibFuncMaps["reflect"] = functions
}

// reflectTypeUnits counts the emitted units, so that the type descriptors each
// one declares are told apart. The count only has to differ from one unit to the
// next, and the units are emitted one after another, so a plain number is enough
// to keep the names apart and leaves the output in the same order every time.
var reflectTypeUnits int

func nextReflectTypeUnit() int {
	reflectTypeUnits++

	return reflectTypeUnits
}

// reflectTypeTuple writes a tuple of types as a JavaScript array of the
// descriptors they were each given, which is what a function type records for
// its arguments and for its results.
func (e *emitter) reflectTypeTuple(tuple *gotypesstd.Tuple) string {
	if tuple == nil {
		return "[]"
	}

	parts := make([]string, 0, tuple.Len())

	for index := 0; index < tuple.Len(); index++ {
		described, err := e.reflectTypeDescriptor(tuple.At(index).Type())
		if err != nil {
			described = "null"
		}

		parts = append(parts, described)
	}

	return "[" + strings.Join(parts, ", ") + "]"
}

func (e *emitter) reflectTypeDescriptor(t gotypesstd.Type) (string, error) {
	if t == nil {
		return "null", nil
	}

	if key, ok := e.reflectTypeKeys[t]; ok {
		return key, nil
	}

	// A type that names itself, as a function type whose argument is of its own
	// type does, would describe itself for ever. The one already being written is
	// left out rather than followed again.
	if e.reflectTypePending == nil {
		e.reflectTypePending = map[gotypesstd.Type]bool{}
	}

	if e.reflectTypePending[t] {
		return "null", nil
	}

	e.reflectTypePending[t] = true

	defer delete(e.reflectTypePending, t)

	kind, err := reflectKindName(t)
	if err != nil {
		return "", err
	}

	// An unnamed type still has to produce a valid argument, so the name falls
	// back to the empty string rather than being left out.
	name := `""`
	elem := "null"
	key := "null"
	// A descriptor keeps an array's length beside its element, and a function's
	// arguments and results beside it as well. The places are empty for every
	// other kind, so the constructor always receives the same shape.
	length := "null"
	outs := "[]"
	variadic := "false"
	ins := "null"
	pkgPath := ""
	literal := ""
	methodTypes := "null"
	fields := "null"

	if named, ok := t.(*gotypesstd.Named); ok {
		name = strconv.Quote(named.Obj().Name())
		literal = goTypeName(t)

		if object := named.Obj(); object.Pkg() != nil {
			pkgPath = object.Pkg().Path()
		}
	}

	// unsafe.Pointer is a basic type, yet Go gives it the import path of the
	// package that declares it and spells it with that package's name.
	if basic, ok := t.(*gotypesstd.Basic); ok && basic.Kind() == gotypesstd.UnsafePointer {
		name = strconv.Quote("Pointer")
		literal = "unsafe.Pointer"
		pkgPath = "unsafe"
	}

	switch underlying := t.Underlying().(type) {
	case *gotypesstd.Pointer:
		elem, err = e.reflectTypeDescriptor(underlying.Elem())
		if err != nil {
			return "", err
		}
	case *gotypesstd.Slice:
		elem, err = e.reflectTypeDescriptor(underlying.Elem())
		if err != nil {
			return "", err
		}
	case *gotypesstd.Array:
		elem, err = e.reflectTypeDescriptor(underlying.Elem())
		if err != nil {
			return "", err
		}

		// An array is the one type that carries a length of its own, so the
		// length is written where a descriptor keeps it, beside the element.
		length = strconv.FormatInt(underlying.Len(), 10)
	case *gotypesstd.Chan:
		elem, err = e.reflectTypeDescriptor(underlying.Elem())
		if err != nil {
			return "", err
		}

		// A channel writes itself with an arrow when it can only send or only
		// receive, which is also what tells MakeChan it cannot allocate one.
		literal = goTypeName(t)
	case *gotypesstd.Map:
		elem, err = e.reflectTypeDescriptor(underlying.Elem())
		if err != nil {
			return "", err
		}
		key, err = e.reflectTypeDescriptor(underlying.Key())
		if err != nil {
			return "", err
		}
	case *gotypesstd.Signature:
		kind = "func"
		literal = goTypeName(t)
		outs = e.reflectTypeTuple(underlying.Results())
		variadic = strconv.FormatBool(underlying.Variadic())
		ins = e.reflectTypeTuple(underlying.Params())
	case *gotypesstd.Interface:
		kind = "interface"

		// An interface asks for methods with particular signatures, so its type
		// carries what each one takes and hands back. A type that only carries
		// the names would answer that a method of the same name implements it
		// whatever its signature.
		parts := make([]string, 0, underlying.NumMethods())

		for index := 0; index < underlying.NumMethods(); index++ {
			method := underlying.Method(index)
			signature, ok := method.Type().(*gotypesstd.Signature)
			if !ok {
				continue
			}

			bare := gotypesstd.NewSignatureType(nil, nil, nil, signature.Params(), signature.Results(), signature.Variadic())
			parts = append(parts, strconv.Quote(method.Name())+": "+strconv.Quote(goTypeName(bare)))
		}

		methodTypes = "{" + strings.Join(parts, ", ") + "}"

		// An unnamed interface is written out with the methods it asks for,
		// because a bare kind would answer only "interface {}".
		writtenMethods := make([]string, 0, len(parts))
		namedInterface := false

		if _, named := t.(*gotypesstd.Named); named {
			namedInterface = true
		}

		for index := 0; index < underlying.NumMethods(); index++ {
			method := underlying.Method(index)
			signature, ok := method.Type().(*gotypesstd.Signature)
			if !ok {
				continue
			}

			bare := gotypesstd.NewSignatureType(nil, nil, nil, signature.Params(), signature.Results(), signature.Variadic())
			writtenMethods = append(writtenMethods, method.Name()+strings.TrimPrefix(goTypeName(bare), "func"))
		}

		if !namedInterface {
			if len(writtenMethods) == 0 {
				literal = "interface {}"
			} else {
				literal = "interface { " + strings.Join(writtenMethods, "; ") + " }"
			}
		}
	case *gotypesstd.Struct:
		literal = goTypeName(t)
		fields = anonymousStructFields(t)
	}

	// A composite kind is reported as a bare word by the table above, while a
	// basic kind is already a quoted string, so only the former is quoted here.
	if !strings.HasPrefix(kind, `"`) {
		kind = strconv.Quote(kind)
	}

	methods := "[]"

	// A type descriptor spells out the methods a value of the type carries,
	// which is the value set for everything but a pointer; a pointer carries the
	// whole set, and reflectValueMethodNames reads a pointer as the whole set of
	// the type it points at.
	if names := reflectValueMethodNames(t); len(names) > 0 {
		quoted := make([]string, 0, len(names))

		for _, name := range names {
			quoted = append(quoted, strconv.Quote(name))
		}

		methods = "[" + strings.Join(quoted, ", ") + "]"
	}

	constant := fmt.Sprintf("go2jsReflectType(%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
		kind, name, elem, key, methods, length, outs, variadic, ins,
		strconv.Quote(pkgPath), strconv.Quote(literal), methodTypes, fields)

	if e.reflectTypeKeys == nil {
		e.reflectTypeKeys = map[gotypesstd.Type]string{}
	}

	if _, exists := e.reflectTypeKeys[t]; !exists {
		// Every file is emitted on its own and the declarations all end up at the
		// top of one program, so the name carries the unit it was declared in as
		// well as its place in it. Two files that ask about the same type
		// therefore do not both call it go2jsReflectType0.
		identifier := "go2jsReflectType" + strconv.Itoa(e.reflectTypeUnit) + "_" + strconv.Itoa(len(e.reflectTypeConsts))
		e.reflectTypeConsts = append(e.reflectTypeConsts, "const "+identifier+" = "+constant+";")
		e.reflectTypeKeys[t] = identifier
		return identifier, nil
	}

	return e.reflectTypeKeys[t], nil
}

// reflectMethodNames lists the methods a type carries, which is the set Go
// compares when one type is asked whether it implements an interface. The names
// are sorted, because Go hands the method set out in that order.
func reflectMethodNames(t gotypesstd.Type) []string {
	seen := map[string]bool{}
	collectReflectMethods(t, seen, map[gotypesstd.Type]bool{})

	names := make([]string, 0, len(seen))

	for name := range seen {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// collectReflectMethods gathers the method set of a type. A named type has the
// methods it declares plus the ones its embedded fields bring in, and an
// interface has the methods it declares plus the ones its embedded interfaces
// ask for. A pointer carries the methods of the type it points at, because
// every method of T is in the method set of *T.
func collectReflectMethods(t gotypesstd.Type, seen map[string]bool, visited map[gotypesstd.Type]bool) {
	if t == nil || visited[t] {
		return
	}

	visited[t] = true

	switch typed := t.(type) {
	case *gotypesstd.Alias:
		collectReflectMethods(gotypesstd.Unalias(t), seen, visited)
	case *gotypesstd.Pointer:
		collectReflectMethods(typed.Elem(), seen, visited)
	case *gotypesstd.Named:
		for i := 0; i < typed.NumMethods(); i++ {
			seen[typed.Method(i).Name()] = true
		}

		// A named interface keeps the methods it embeds on the interface it is
		// built from, so those are gathered from there as well.
		if underlying, isInterface := typed.Underlying().(*gotypesstd.Interface); isInterface {
			collectReflectMethods(underlying, seen, visited)
		}

		collectReflectPromotedMethods(typed, seen, visited)
	case *gotypesstd.Interface:
		for i := 0; i < typed.NumMethods(); i++ {
			seen[typed.Method(i).Name()] = true
		}

		for i := 0; i < typed.NumEmbeddeds(); i++ {
			collectReflectMethods(typed.EmbeddedType(i), seen, visited)
		}
	}
}

// collectReflectPromotedMethods adds the methods a type inherits from its
// embedded fields, which is how a struct that embeds another one answers for
// the methods of the field it embedded.
func collectReflectPromotedMethods(t gotypesstd.Type, seen map[string]bool, visited map[gotypesstd.Type]bool) {
	fields, ok := t.Underlying().(*gotypesstd.Struct)
	if !ok {
		return
	}

	for i := 0; i < fields.NumFields(); i++ {
		if field := fields.Field(i); field.Embedded() {
			collectReflectMethods(field.Type(), seen, visited)
		}
	}
}

// reflectValueMethodNames gathers the method set of a value of a named type,
// which is the methods declared with a value receiver. A pointer carries the
// whole set, and a value carries only the part of it a value can reach; a type
// that reported both for a value would say a program can call a method through
// a value that it can only call through a pointer.
func reflectValueMethodNames(t gotypesstd.Type) []string {
	seen := map[string]bool{}
	collectReflectValueMethods(t, seen, map[gotypesstd.Type]bool{})

	names := make([]string, 0, len(seen))

	for name := range seen {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// collectReflectValueMethods gathers the methods a value carries. A method
// declared with a pointer receiver is left out, because a value cannot call it.
// An embedded value brings only the methods a value of it carries, while an
// embedded pointer brings the whole method set of the type it points at.
func collectReflectValueMethods(t gotypesstd.Type, seen map[string]bool, visited map[gotypesstd.Type]bool) {
	if t == nil || visited[t] {
		return
	}

	visited[t] = true

	switch typed := t.(type) {
	case *gotypesstd.Alias:
		collectReflectValueMethods(gotypesstd.Unalias(t), seen, visited)
	case *gotypesstd.Pointer:
		// A pointer is not a value type, and its method set is the whole one.
		collectReflectMethods(typed.Elem(), seen, visited)
	case *gotypesstd.Named:
		for i := 0; i < typed.NumMethods(); i++ {
			method := typed.Method(i)

			if signature, isSignature := method.Type().(*gotypesstd.Signature); isSignature {
				if receiver := signature.Recv(); receiver != nil {
					if _, isPointer := receiver.Type().(*gotypesstd.Pointer); isPointer {
						continue
					}
				}
			}

			seen[method.Name()] = true
		}

		if underlying, isInterface := typed.Underlying().(*gotypesstd.Interface); isInterface {
			collectReflectValueMethods(underlying, seen, visited)
		}

		collectReflectValuePromotedMethods(typed, seen, visited)
	case *gotypesstd.Interface:
		for i := 0; i < typed.NumMethods(); i++ {
			seen[typed.Method(i).Name()] = true
		}
	}
}

// collectReflectValuePromotedMethods gathers the methods an embedded field
// brings into the method set of a value. An embedded value brings the methods a
// value of its type carries, and an embedded pointer brings the whole set of
// the type it points at.
func collectReflectValuePromotedMethods(t gotypesstd.Type, seen map[string]bool, visited map[gotypesstd.Type]bool) {
	underlying, isStruct := t.Underlying().(*gotypesstd.Struct)
	if !isStruct {
		return
	}

	for i := 0; i < underlying.NumFields(); i++ {
		field := underlying.Field(i)

		if !field.Embedded() {
			continue
		}

		if _, isPointer := field.Type().(*gotypesstd.Pointer); isPointer {
			collectReflectMethods(field.Type(), seen, visited)
			continue
		}

		collectReflectValueMethods(field.Type(), seen, visited)
	}
}

func reflectKindName(t gotypesstd.Type) (string, error) {
	basic, ok := t.Underlying().(*gotypesstd.Basic)
	if !ok {
		// A composite kind is reported as a bare word, because the caller quotes
		// it only when it is not already quoted.
		switch t.Underlying().(type) {
		case *gotypesstd.Pointer:
			return "ptr", nil
		case *gotypesstd.Slice:
			return "slice", nil
		case *gotypesstd.Array:
			return "array", nil
		case *gotypesstd.Map:
			return "map", nil
		case *gotypesstd.Chan:
			return "chan", nil
		case *gotypesstd.Signature:
			return "func", nil
		case *gotypesstd.Struct:
			return "struct", nil
		case *gotypesstd.Interface:
			return "interface", nil
		}

		return "", fmt.Errorf("unsupported reflect type %s", t)
	}

	switch basic.Kind() {
	case gotypesstd.Bool, gotypesstd.UntypedBool:
		return `"bool"`, nil
	case gotypesstd.String, gotypesstd.UntypedString:
		return `"string"`, nil
	case gotypesstd.Int, gotypesstd.UntypedInt:
		return `"int"`, nil
	case gotypesstd.Int8:
		return `"int8"`, nil
	case gotypesstd.Int16:
		return `"int16"`, nil
	case gotypesstd.Int32, gotypesstd.UntypedRune:
		return `"int32"`, nil
	case gotypesstd.Int64:
		return `"int64"`, nil
	case gotypesstd.Uint:
		return `"uint"`, nil
	case gotypesstd.Uint8:
		return `"uint8"`, nil
	case gotypesstd.Uint16:
		return `"uint16"`, nil
	case gotypesstd.Uint32:
		return `"uint32"`, nil
	case gotypesstd.Uint64:
		return `"uint64"`, nil
	case gotypesstd.Uintptr:
		return `"uintptr"`, nil
	case gotypesstd.Float32:
		return `"float32"`, nil
	case gotypesstd.Float64, gotypesstd.UntypedFloat:
		return `"float64"`, nil
	case gotypesstd.Complex64:
		return `"complex64"`, nil
	case gotypesstd.Complex128:
		return `"complex128"`, nil
	case gotypesstd.UnsafePointer:
		return `"unsafePointer"`, nil
	}

	return "", fmt.Errorf("unsupported reflect type %s", t)
}

func (e *emitter) isReflectCall(call *ast.CallExpr) (string, bool) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	path, resolved := e.packageImportPath(selector)
	if !resolved {
		return "", false
	}

	if path != "reflect" && path != "reflectlite" {
		return "", false
	}

	return selector.Sel.Name, true
}

func (e *emitter) emitReflectCall(call *ast.CallExpr) (bool, error) {
	// TypeFor is a generic function, so its call is written as an index
	// expression rather than as a package selector. The type argument is the
	// whole answer: reflect uses it to describe the type without needing a
	// value of it.
	if indexed, ok := call.Fun.(*ast.IndexExpr); ok {
		if selector, ok := indexed.X.(*ast.SelectorExpr); ok {
			if name, resolved := e.isReflectCall(&ast.CallExpr{Fun: selector}); resolved && name == "TypeFor" {
				args := e.genericInstanceTypeArgs(indexed)
				if len(args) != 1 {
					return false, nil
				}

				descriptor, err := e.reflectTypeDescriptor(args[0])
				if err != nil {
					return false, nil
				}

				e.needsRuntime = true
				e.write(descriptor)

				return true, nil
			}
		}
	}

	// A call whose receiver is a reflect.Value or reflect.Type is a method call
	// on the runtime helper, not a package level function, so it is recognised
	// first.
	if handled, err := e.emitReflectMethodCall(call); handled {
		return handled, err
	}

	name, ok := e.isReflectCall(call)
	if !ok {
		return false, nil
	}

	switch name {
	case "TypeOf", "ValueOf":
		if len(call.Args) != 1 {
			return false, nil
		}

		// TypeOf of a nil interface is a nil Type, which is what a program
		// compares against nil and prints, so it is written as nothing at all
		// rather than as the invalid type a value without a type would get.
		if ident, ok := call.Args[0].(*ast.Ident); ok && ident.Name == "nil" {
			e.needsRuntime = true

			if name == "TypeOf" {
				e.write("null")
			} else {
				e.write("go2jsReflectValueOf(null)")
			}

			return true, nil
		}

		argument := e.analyzedType(call.Args[0])
		if argument == nil {
			return false, nil
		}

		// A value that reaches reflect through an interface is described by the
		// type it really carries rather than by the interface it arrived in, and
		// only the value itself says which that is, so no descriptor travels
		// with the call.
		if isInterfaceLikeType(argument) {
			e.needsRuntime = true
			if name == "TypeOf" {
				e.write("go2jsReflectTypeOf")
			} else {
				e.write("go2jsReflectValueOf")
			}
			e.write("(")

			if err := e.emitExpr(call.Args[0]); err != nil {
				return true, err
			}

			e.write(")")

			return true, nil
		}

		descriptor, err := e.reflectTypeDescriptor(argument)
		if err != nil {
			return false, nil
		}

		e.needsRuntime = true
		if name == "TypeOf" {
			e.write("go2jsReflectTypeOf")
		} else {
			e.write("go2jsReflectValueOf")
		}
		e.write("(")

		if err := e.emitExpr(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")
		e.write(descriptor)
		e.write(")")

		return true, nil

	case "New":
		// The argument is a reflect.Type, so the descriptor has to travel with
		// the call for the runtime to know what to allocate.
		if len(call.Args) != 1 {
			return false, nil
		}

		// The argument is a reflect.Type value, so it is emitted as an ordinary
		// expression; going back through emitExpr here would re-enter the package
		// call path and write the type descriptor a second time.
		e.needsRuntime = true
		e.write("go2jsReflectNew(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "PtrTo":
		// The argument is a reflect.Type, and the pointer that comes back has to
		// keep the method set of the type it points at, which is what an
		// Implements call on it asks about.
		if len(call.Args) != 1 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectPtrTo(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "MakeSlice":
		// The first argument is the type of the slice, so its descriptor has to
		// travel with the call for the runtime to know what to put in it.
		if len(call.Args) != 3 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectMakeSlice(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		for _, arg := range call.Args[1:] {
			e.write(", ")

			if err := e.emitExpr(arg); err != nil {
				return true, err
			}
		}

		e.write(")")

		return true, nil

	case "MakeMap", "MakeMapWithSize", "MakeMapWithSize2":
		// A size, where there is one, is a hint that says nothing about what the
		// map will hold, so it is not passed on.
		if len(call.Args) == 0 || len(call.Args) > 2 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectMakeMap(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "ArrayOf":
		// The length comes first and the type of the elements second, which is
		// the order reflect takes them in and the order the runtime wants them.
		if len(call.Args) != 2 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectArrayOf(")

		if err := e.emitExpr(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")

		if err := e.emitReflectTypeOperand(call.Args[1]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "SliceOf":
		if len(call.Args) != 1 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectSliceOf(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "MapOf":
		// The key comes first and the elements second, the way reflect takes
		// them in, and the runtime is handed them in that same order.
		if len(call.Args) != 2 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectMapOf(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")

		if err := e.emitReflectTypeOperand(call.Args[1]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "MakeChan":
		if len(call.Args) != 2 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectMakeChan(")

		if err := e.emitReflectTypeOperand(call.Args[0]); err != nil {
			return true, err
		}

		e.write(", ")

		if err := e.emitExpr(call.Args[1]); err != nil {
			return true, err
		}

		e.write(")")

		return true, nil

	case "FuncOf":
		if len(call.Args) != 3 {
			return false, nil
		}

		e.needsRuntime = true
		e.write("go2jsReflectFuncOf(")

		for index, arg := range call.Args {
			if index > 0 {
				e.write(", ")
			}

			if index < 2 {
				if err := e.emitReflectTypeOperand(arg); err != nil {
					return true, err
				}

				continue
			}

			if err := e.emitExpr(arg); err != nil {
				return true, err
			}
		}

		e.write(")")

		return true, nil
	}

	return false, nil
}

// reflectMethodOwners names the interfaces whose methods reach the reflect
// runtime rather than a generated class. The tag of a field is one of them: it
// is a type of its own in the reflect package and its Get reads the tag the
// program wrote rather than anything a value carries.
var reflectMethodOwners = map[string]bool{
	"reflect.Type":       true,
	"reflect.Value":      true,
	"reflect.StructTag":  true,
	"reflect.Kind":       true,
	"reflect.ValueError": true,
}

// emitReflectTypeOperand writes an operand that is already known to be a
// reflect.Type value, without re-dispatching a package call.
func (e *emitter) emitReflectTypeOperand(expr ast.Expr) error {
	if selector, ok := expr.(*ast.SelectorExpr); ok {
		if name, ok := e.isReflectCall(&ast.CallExpr{Fun: selector}); ok && name == "TypeOf" {
			// A TypeOf call nested in the operand is emitted through the same
			// path, so it would otherwise duplicate its descriptor.
			return e.emitExpr(expr)
		}
	}

	return e.emitExpr(expr)
}

// emitReflectMethodCall writes a call to a reflect.Value or reflect.Type method.
// Those two names resolve to plain runtime helpers, so the call has to be
// rewritten to reach the method table explicitly.
func (e *emitter) emitReflectMethodCall(call *ast.CallExpr) (bool, error) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false, nil
	}

	// A package level call such as reflect.TypeOf has a package as its receiver,
	// which is not one of the two owner types.
	if inner, isSelector := selector.X.(*ast.SelectorExpr); isSelector && e.isPackageSelector(inner) {
		return false, nil
	}

	owner := e.analyzedType(selector.X)
	if owner == nil {
		return false, nil
	}

	key := goTypeName(owner)
	if !reflectMethodOwners[key] {
		return false, nil
	}

	e.needsRuntime = true
	e.write("go2jsReflectInvoke(")
	e.write(strconv.Quote(key))
	e.write(", ")
	e.write(strconv.Quote(selector.Sel.Name))
	e.write(", ")

	// The receiver is the operand the method was called on.
	if err := e.emitExpr(selector.X); err != nil {
		return true, err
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
