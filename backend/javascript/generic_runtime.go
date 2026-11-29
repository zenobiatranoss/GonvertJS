package javascript

func genericRuntimeSource() string {
	return `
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
	case "int64":
	case "uint":
	case "uint8":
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

function go2jsConvert(type, value) {
	if (type !== null && typeof type === "object") {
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
	case "int64":
	case "uint":
	case "uint8":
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
`
}
