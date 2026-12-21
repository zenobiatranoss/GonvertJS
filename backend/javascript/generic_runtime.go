package javascript

func genericRuntimeSource() string {
	return `
// go2jsTypeArg reads one type argument from the value an instance keeps them
// on. A value that did not carry any gives back nothing, which is the same as
// a type parameter whose type was not settled at the call.
// go2jsTypeArgName writes a type argument the way a Go type name writes it.
// A basic type carries its own name; a named or composite one carries the name
// it was described with.
function go2jsTypeArgName(arg) {
	if (typeof arg === "string") {
		return arg;
	}

	if (arg !== null && arg !== undefined && typeof arg.name === "string") {
		return arg.name;
	}

	return "interface {}";
}

// go2jsTypeArgsStorage finds the value that keeps the type arguments of an
// instance. A slice is a view onto backing storage, so the arguments are kept
// on that storage and survive every new view an append or a slice makes.
function go2jsTypeArgsStorage(value) {
	if (value === null || value === undefined) {
		return null;
	}

	if (value.__go2js_pointer === true && typeof go2jsDeref === "function") {
		value = go2jsDeref(value);
	}

	if (value === null || value === undefined) {
		return null;
	}

	if (value.__go2js_slice === true && typeof go2jsSliceState === "function") {
		const state = go2jsSliceState(value);
		if (state !== null) {
			return state.data;
		}
	}

	return value;
}

// go2jsTypeArgsOf finds the type arguments an instance carries.
function go2jsTypeArgsOf(value) {
	const storage = go2jsTypeArgsStorage(value);
	return storage !== null && Array.isArray(storage.__go2js_type_args) ? storage.__go2js_type_args : null;
}

// go2jsGenericTypeName adds the type arguments an instance carries to the name
// of the type it was made from, which is what %T and reflect have to report.
function go2jsGenericTypeName(name, args) {
	if (!Array.isArray(args) || args.length === 0) {
		return name;
	}

	const parts = [];

	for (const arg of args) {
		parts.push(go2jsTypeArgName(arg));
	}

	return name + "[" + parts.join(",") + "]";
}

function go2jsTypeArg(value, index) {
	const args = go2jsTypeArgsOf(value);
	return args === null ? undefined : args[index];
}

// go2jsWithTypeArgs keeps the type arguments of an instance on its value
// without making them look like a field. Maps and slices carry their own
// values, so the description is written where it cannot join the elements.
function go2jsWithTypeArgs(value, args) {
	const storage = go2jsTypeArgsStorage(value);
	if (storage === null) {
		return value;
	}

	Object.defineProperty(storage, "__go2js_type_args", {
		value: args,
		writable: true,
		configurable: true,
		enumerable: false
	});

	return value;
}

function go2jsSliceArgs(value) {
	value = go2jsUnwrap(value);

	if (value === null || value === undefined) {
		return [];
	}

	if (Array.isArray(value)) {
		return value;
	}

	const state = go2jsSliceState(value);
	if (state !== null) {
		return state.data.slice(state.offset, state.offset + state.length);
	}

	return Array.from(value);
}

// go2jsTypeDesc is what a type argument that is not a plain basic type is
// known by: the kind its zero value and conversion come from, the name an
// assertion or a type switch compares against, the name %T prints, and the
// methods it has to carry when it is an interface.
function go2jsTypeDesc(kind, concrete, display, methods) {
	return {
		kind: kind,
		concrete: concrete,
		name: display,
		methods: methods,
		zero: () => go2jsZero(kind),
		convert: (value) => go2jsConvert(kind, value)
	};
}

// go2jsDescConcrete names a type argument the way a value of it is named when
// it sits in an interface.
function go2jsDescConcrete(desc) {
	if (typeof desc === "string") {
		return desc;
	}

	if (desc !== null && desc !== undefined) {
		if (typeof desc.concrete === "string") {
			return desc.concrete;
		}

		if (typeof desc.name === "string") {
			return desc.name;
		}
	}

	return "interface {}";
}

// go2jsDescName is the name a type argument has in %T and in the name of a
// slice or a pointer of it.
function go2jsDescName(desc) {
	if (typeof desc === "string") {
		return desc;
	}

	if (desc !== null && desc !== undefined && typeof desc.name === "string") {
		return desc.name;
	}

	return "interface {}";
}

// go2jsBoxTyped puts a value whose type was a type parameter into an interface
// the way a value of the real type would go in: a number of a sized or a named
// type with its name, and everything that already carries its own type as it is.
function go2jsGenericArith(op, a, b) {
	const complex = (v) => v !== null && typeof v === "object" && "re" in v && "im" in v;
	if (complex(a) || complex(b)) {
		switch (op) {
		case "+": return go2jsComplexAdd(a, b);
		case "-": return go2jsComplexSub(a, b);
		case "*": return go2jsComplexMul(a, b);
		case "/": return go2jsComplexDiv(a, b);
		case "==": return go2jsComplexEqual(a, b);
		case "!=": return !go2jsComplexEqual(a, b);
		case "neg": return go2jsComplexNeg(a);
		}
	}
	switch (op) {
	case "+": return a + b;
	case "-": return a - b;
	case "*": return a * b;
	case "/": return a / b;
	case "==": return a === b;
	case "!=": return a !== b;
	case "neg": return -a;
	}
}

// go2jsMakeStruct builds the struct a type argument stands for from the
// fields of a literal. Without a class to find the literal stays a bare object.
function go2jsMakeStruct(desc, fields) {
	const name = typeof desc === "string" ? desc : (desc !== null && desc !== undefined ? desc.name : undefined);
	const concrete = go2jsDescConcrete(desc);
	let constructor;

	for (const candidate of [name, concrete, "main." + concrete]) {
		if (typeof candidate === "string" && go2jsTypeNames[candidate] !== undefined) {
			constructor = go2jsTypeNames[candidate];
			break;
		}
	}

	if (typeof constructor !== "function") {
		return fields;
	}

	// An instance of a generic struct has to remember the type arguments it was
	// made with, or the methods called on it later cannot say what T is. The
	// descriptor knows them, since it was built where they were in scope, and
	// its zero value is made with them, so the fields go onto that one.
	if (desc !== null && typeof desc === "object" && typeof desc.zero === "function") {
		const made = desc.zero();

		if (made instanceof constructor) {
			return Object.assign(made, fields);
		}
	}

	return Object.assign(new constructor(), fields);
}

// go2jsDescIsInterface tells whether a type argument is itself an interface type.
// go2jsIndexGeneric is x[i] for a value that may be a string or a slice: a
// string gives the byte at that place, anything else is indexed as it is.
function go2jsIndexGeneric(x, i) {
	if (typeof x === "string") {
		return go2jsStringIndexByte(x, i);
	}

	return x[i];
}

function go2jsDescIsInterface(desc) {
	return desc === "interface" || (desc !== null && typeof desc === "object" && desc.kind === "interface");
}

function go2jsBoxTyped(value, desc) {
	if (value !== null && value !== undefined && value.__go2js_interface === true) {
		return value;
	}

	if (typeof desc === "string") {
		switch (desc) {
		case "int":
		case "uintptr":
		case "bool":
		case "string":
		case "pointer":
		case "interface":
		case "slice":
		case "map":
		case "chan":
		case "function":
		case "array":
		case "struct":
			return value;
		default:
			return go2jsInterface(value, desc, desc);
		}
	}

	if (desc !== null && typeof desc === "object" && typeof desc.kind === "string") {
		switch (desc.kind) {
		case "slice":
		case "map":
		case "chan":
		case "function":
		case "array":
			// a named one (type ss []int) carries methods that are found by the
			// name, which a bare array does not have
			if (typeof desc.concrete === "string" && /^[A-Za-z_][A-Za-z0-9_]*$/.test(desc.concrete)) {
				return go2jsInterface(value, desc.concrete, desc.name);
			}

			return value;
		case "pointer":
		case "interface":
		case "struct":
			return value;
		case "bool":
		case "string":
		case "int":
		default:
			if (desc.concrete === desc.kind && (desc.kind === "int" || desc.kind === "bool" || desc.kind === "string")) {
				return value;
			}

			return go2jsInterface(value, desc.concrete, desc.name);
		}
	}

	return value;
}

function go2jsDescMethods(desc) {
	return desc !== null && typeof desc === "object" && Array.isArray(desc.methods) ? desc.methods : null;
}

function go2jsZero(type) {
	if (type !== null && typeof type === "object" && typeof type.zero === "function") {
		return type.zero()
	}

	switch (type) {
	case "bool":
		return false
	case "string":
		return ""
	case "int":
	case "int8":
	case "int16":
	case "int32":
	case "rune":
	case "int64":
	case "uint":
	case "uint8":
	case "byte":
	case "uint16":
	case "uint32":
	case "uint64":
	case "uintptr":
	case "float32":
	case "float64":
		return 0
	case "complex64":
	case "complex128":
		return { re: 0, im: 0 }
	case "pointer":
	case "interface":
	case "slice":
	case "map":
	case "chan":
	case "function":
		return null
	case "array":
	case "struct":
		return {}
	default:
		return undefined
	}
}

// go2jsTypedParam tags a value of a type parameter with the type the call
// gave that parameter, so that %T has a name to print for it. A value that
// already carries its own type arguments, as an instance of Box[bool] does, is
// tagged with the bare name, because go2jsTyped adds the arguments itself.
function go2jsTypedParam(value, descriptor) {
	let name = go2jsTypeArgName(descriptor);

	if (value !== null && typeof value === "object" && Array.isArray(value.__go2js_type_args)) {
		name = name.replace(/\[[^\[\]]*(\[[^\[\]]*\][^\[\]]*)*\]$/, "");
	}

	return go2jsTyped(value, name);
}

// go2jsEqualParam is == for two values of one type parameter. Which kind of
// thing they are depends on the type the call gave the parameter: a struct, an
// array or an interface is compared by what it holds, and anything else, a
// number, a string, a pointer or a channel, by identity, where two pointers to
// equal structs are still two pointers.
function go2jsEqualParam(descriptor, a, b) {
	const kind = descriptor !== null && typeof descriptor === "object" ? descriptor.kind : undefined;

	if (kind === "struct" || kind === "array" || kind === "interface") {
		return go2jsEqual(a, b);
	}

	return a === b;
}

function go2jsConvert(type, value) {
	if (type !== null && typeof type === "object") {
		// A struct converted to a named struct type is the named type from then
		// on, with its methods, so a bare object of the same shape is moved
		// onto an instance made with the type's own arguments.
		if (type.kind === "struct" && typeof type.zero === "function" && value !== null &&
			typeof value === "object" && Object.getPrototypeOf(value) === Object.prototype) {
			const made = type.zero();

			if (made !== null && typeof made === "object" && Object.getPrototypeOf(made) !== Object.prototype) {
				return Object.assign(made, value);
			}
		}

		return typeof type.convert === "function" ? type.convert(value) : value;
	}

	switch (type) {
	case "bool":
		return Boolean(value)
	case "string":
		return String(value)
	case "int":
	case "int8":
	case "int16":
	case "int32":
	case "rune":
	case "int64":
	case "uint":
	case "uint8":
	case "byte":
	case "uint16":
	case "uint32":
	case "uint64":
	case "uintptr":
		if (typeof value === "bigint") {
			return go2jsWideWrap(value, type);
		}

		return Math.trunc(value)
	case "float32":
	case "float64":
		return Number(value)
	case "complex64":
	case "complex128":
		return value
	default:
		return value
	}
}

// append(buf, s...) where s is a string or a byte slice, decided by the value
function go2jsSpreadBytes(value) {
	if (typeof value === "string") {
		return go2jsStringToBytes(value);
	}
	return value ?? [];
}
`
}
